// Package asusuariorole é a versão Go de api/v1/as_usuario_role
// (associação entre usuário e role).
package asusuariorole

import (
	"net/http"

	"github.com/go-chi/chi/v5"

	"github.com/fabriciogl/hexagoon-postgres/go/internal/banco"
	"github.com/fabriciogl/hexagoon-postgres/go/internal/banco/dados"
	"github.com/fabriciogl/hexagoon-postgres/go/internal/erros"
	"github.com/fabriciogl/hexagoon-postgres/go/internal/pipeline"
	"github.com/fabriciogl/hexagoon-postgres/go/internal/role"
	"github.com/fabriciogl/hexagoon-postgres/go/internal/usuario"
	"github.com/fabriciogl/hexagoon-postgres/go/internal/web"
)

// ---------- models ----------

// AsUsuarioRoleIn equivale a as_usuario_role_model.py::AsUsuarioRoleIn.
type AsUsuarioRoleIn struct {
	UsuarioID *int32 `json:"usuario_id"`
	RoleID    *int32 `json:"role_id"`
}

// AsUsuarioRoleOut equivale a as_usuario_role_model.py::AsUsuarioRoleOut.
type AsUsuarioRoleOut struct {
	ID       int32                      `json:"id"`
	Usuario  usuario.UsuarioOutReduzido `json:"usuario"`
	Role     role.RoleOut               `json:"role"`
	CriadoEm web.DataHora               `json:"criado_em"`
}

type operacao struct {
	*web.Requisicao
	id    int32
	model AsUsuarioRoleIn
	data  dados.AsUsuarioRole
}

// ---------- regras (AsUsuarioRoleRegras) ----------

var Regras = pipeline.Novo[*operacao]("AsUsuarioRoleRegras").
	Registra(camposObrigatorios, "create_1").
	Registra(existe, "find_1", "update_1", "softdelete_1").
	Registra(referenciasExistem, "create_2", "update_2").
	Registra(exigeRootParaRoleRoot, "create_3", "update_3", "softdelete_2").
	Registra(roleNaoDuplicada, "create_4", "update_4").
	Registra(naoAlteraRootDoRoot, "update_5").
	Registra(naoRemoveRootDoRoot, "softdelete_3")

func camposObrigatorios(o *operacao) error {
	return web.Obrigatorios(
		web.Campo{Nome: "usuario_id", Valor: o.model.UsuarioID},
		web.Campo{Nome: "role_id", Valor: o.model.RoleID},
	)
}

// existe (regra_2).
func existe(o *operacao) error {
	a, err := o.Q.BuscaAsUsuarioRole(o.Ctx, o.id)
	if banco.NaoEncontrado(err) {
		return erros.SQLFind(o.id, "AsUsuarioRole")
	}
	o.data = a
	return err
}

// referenciasExistem (regra_1, 1ª parte): usuário e role informados existem.
// No update o Python não verificava e o erro de chave estrangeira virava 406 genérico.
func referenciasExistem(o *operacao) error {
	if id := o.model.UsuarioID; id != nil {
		if _, err := o.Q.BuscaUsuario(o.Ctx, *id); banco.NaoEncontrado(err) {
			return erros.SQLFind(*id, "usuário")
		} else if err != nil {
			return err
		}
	}
	if id := o.model.RoleID; id != nil {
		if _, err := o.Q.BuscaRole(o.Ctx, *id); banco.NaoEncontrado(err) {
			return erros.SQLFind(*id, "role")
		} else if err != nil {
			return err
		}
	}
	return nil
}

// roleNaoDuplicada (regra_1, 2ª parte): o usuário ainda não possui a role.
func roleNaoDuplicada(o *operacao) error {
	usuarioID, roleID := o.data.UsuarioID, o.data.RoleID // valores atuais (update)
	if o.model.UsuarioID != nil {
		usuarioID = o.model.UsuarioID
	}
	if o.model.RoleID != nil {
		roleID = o.model.RoleID
	}
	if usuarioID == nil || roleID == nil {
		return nil
	}
	possui, err := o.Q.UsuarioPossuiSigla(o.Ctx, dados.UsuarioPossuiSiglaParams{
		UsuarioID: usuarioID, RoleID: *roleID, ExcluirID: o.data.ID,
	})
	if err != nil {
		return err
	}
	if possui {
		return erros.Regra("Usuário possui a role informada.")
	}
	return nil
}

// ehRootDoRoot: a associação é a role root do usuário root (settings root_role/root_email)?
func ehRootDoRoot(o *operacao) (bool, dados.DetalhaAsUsuarioRoleRow, error) {
	d, err := o.Q.DetalhaAsUsuarioRole(o.Ctx, o.data.ID)
	if err != nil {
		return false, d, err
	}
	return web.Texto(d.RoleSigla) == o.Cfg.RootRole && web.Texto(d.UsuarioEmail) == o.Cfg.RootEmail, d, nil
}

// naoRemoveRootDoRoot (regra_3): a role root do usuário root não pode ser removida.
func naoRemoveRootDoRoot(o *operacao) error {
	root, _, err := ehRootDoRoot(o)
	if err != nil {
		return err
	}
	if root {
		return erros.Regra("Não é possível remover a role do usuário root.")
	}
	return nil
}

// naoAlteraRootDoRoot (nova): trocar o usuário ou a role dessa associação teria o
// mesmo efeito que removê-la, então vale a mesma proteção no update.
func naoAlteraRootDoRoot(o *operacao) error {
	root, d, err := ehRootDoRoot(o)
	if err != nil || !root {
		return err
	}
	mudaUsuario := o.model.UsuarioID != nil && *o.model.UsuarioID != d.UsuarioID
	mudaRole := o.model.RoleID != nil && *o.model.RoleID != d.RoleID
	if mudaUsuario || mudaRole {
		return erros.Regra("Não é possível remover a role do usuário root.")
	}
	return nil
}

// exigeRootParaRoleRoot (nova): atribuir, alterar ou remover a role root de alguém
// exige ser root. Vale para a role nova (create/update) e para a atual (update/delete).
func exigeRootParaRoleRoot(o *operacao) error {
	for _, id := range []*int32{o.model.RoleID, o.data.RoleID} {
		root, err := o.RoleEhRoot(id)
		if err != nil {
			return err
		}
		if root {
			return o.ExigeRoot("associação com a role root")
		}
	}
	return nil
}

// ---------- ações (AsUsuarioRoleAcoes) ----------

var Acoes = pipeline.Novo[*operacao]("AsUsuarioRoleAcoes").
	Registra(cria, "create_1").
	Registra(atualiza, "update_1").
	Registra(softDelete, "softdelete_1").
	Registra(retorna, "find_1", "create_999", "update_999")

// cria (acao_2).
func cria(o *operacao) error {
	a, err := o.Q.CriaAsUsuarioRole(o.Ctx, dados.CriaAsUsuarioRoleParams{
		UsuarioID: o.model.UsuarioID, RoleID: o.model.RoleID, CriadorID: o.UsuarioID(),
	})
	if banco.ErroDeDados(err) {
		return erros.SQLCreate()
	}
	o.data = a
	return err
}

// atualiza (acao_4).
func atualiza(o *operacao) error {
	a, err := o.Q.AtualizaAsUsuarioRole(o.Ctx, dados.AtualizaAsUsuarioRoleParams{
		ID: o.id, UsuarioID: o.model.UsuarioID, RoleID: o.model.RoleID, AlteradorID: o.UsuarioID(),
	})
	if banco.ErroDeDados(err) {
		return erros.SQLCreate()
	}
	o.data = a
	return err
}

// softDelete (acao_3 + encerra_softdelete).
func softDelete(o *operacao) error {
	n, err := o.Q.SoftDeleteAsUsuarioRole(o.Ctx, dados.SoftDeleteAsUsuarioRoleParams{ID: o.id, DeletadorID: o.UsuarioID()})
	return o.ConcluiSoftDelete(o.id, n, err)
}

// retorna (acao_1 / encerra_create / encerra_update).
func retorna(o *operacao) error {
	d, err := o.Q.DetalhaAsUsuarioRole(o.Ctx, o.data.ID)
	if err != nil {
		return err
	}
	o.Sucesso = AsUsuarioRoleOut{
		ID:       d.ID,
		Usuario:  usuario.UsuarioOutReduzido{ID: d.UsuarioID, Nome: web.Texto(d.UsuarioNome), Email: web.Texto(d.UsuarioEmail)},
		Role:     role.NovaSaida(d.RoleID, d.RoleSigla, d.RoleDescricao),
		CriadoEm: web.NovaDataHora(d.CriadoEm),
	}
	return nil
}

// ---------- endpoints (AsUsuarioRoleEndpoints) ----------

var escopos = []string{"root", "admin"}

// Rotas equivale ao APIRouter(prefix="/as_usuario_role").
func Rotas(a *web.App) http.Handler {
	r := chi.NewRouter()
	r.Get("/{id}", a.Endpoint(http.StatusOK, escopos, web.ComID(find)))
	r.Post("/", a.Endpoint(http.StatusCreated, escopos, create))
	r.Put("/{id}", a.Endpoint(http.StatusOK, escopos, web.ComID(update)))
	r.Delete("/{id}", a.Endpoint(http.StatusOK, escopos, web.ComID(softdelete)))
	return r
}

func executa(op string, o *operacao) error {
	if err := Regras.Executa(op, o); err != nil {
		return err
	}
	return Acoes.Executa(op, o)
}

func find(rq *web.Requisicao, id int32) error {
	return executa("find", &operacao{Requisicao: rq, id: id})
}

func create(rq *web.Requisicao) error {
	o := &operacao{Requisicao: rq}
	if err := rq.LeJSON(&o.model); err != nil {
		return err
	}
	return executa("create", o)
}

func update(rq *web.Requisicao, id int32) error {
	o := &operacao{Requisicao: rq, id: id}
	if err := rq.LeJSON(&o.model); err != nil {
		return err
	}
	return executa("update", o)
}

func softdelete(rq *web.Requisicao, id int32) error {
	return executa("softdelete", &operacao{Requisicao: rq, id: id})
}
