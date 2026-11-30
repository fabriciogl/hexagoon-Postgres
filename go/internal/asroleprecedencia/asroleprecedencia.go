// Package asroleprecedencia é a versão Go de api/v1/as_role_precedencia
// (a role "precedencia" herda o acesso da "sub_role").
package asroleprecedencia

import (
	"net/http"

	"github.com/go-chi/chi/v5"

	"github.com/fabriciogl/hexagoon-postgres/go/internal/banco"
	"github.com/fabriciogl/hexagoon-postgres/go/internal/banco/dados"
	"github.com/fabriciogl/hexagoon-postgres/go/internal/erros"
	"github.com/fabriciogl/hexagoon-postgres/go/internal/pipeline"
	"github.com/fabriciogl/hexagoon-postgres/go/internal/role"
	"github.com/fabriciogl/hexagoon-postgres/go/internal/web"
)

// ---------- models ----------

// AsRolePrecedenciaIn equivale a as_role_precedencia.py::AsRolePrecedenciaIn.
type AsRolePrecedenciaIn struct {
	SubRoleID     *int32 `json:"sub_role_id"`
	PrecedenciaID *int32 `json:"precedencia_id"`
}

// AsRolePrecedenciaOut equivale a as_role_precedencia.py::AsRolePrecedenciaOut.
type AsRolePrecedenciaOut struct {
	ID          int32        `json:"id"`
	Precedencia role.RoleOut `json:"precedencia"`
	SubRole     role.RoleOut `json:"sub_role"`
	CriadoEm    web.DataHora `json:"criado_em"`
}

type operacao struct {
	*web.Requisicao
	id    int32
	model AsRolePrecedenciaIn
	data  dados.AsRolePrecedencia
}

// ---------- regras (AsRolePrecedenciaRegras) ----------

var Regras = pipeline.Novo[*operacao]("AsRolePrecedenciaRegras").
	Registra(camposObrigatorios, "create_1").
	Registra(existe, "find_1", "update_1", "softdelete_1").
	Registra(rolesExistem, "create_2", "update_2").
	Registra(exigeRootParaSubRoleRoot, "create_3", "update_3", "softdelete_2").
	Registra(subRoleNaoDuplicada, "create_4", "update_4")

func camposObrigatorios(o *operacao) error {
	return web.Obrigatorios(
		web.Campo{Nome: "sub_role_id", Valor: o.model.SubRoleID},
		web.Campo{Nome: "precedencia_id", Valor: o.model.PrecedenciaID},
	)
}

// existe (regra_2).
func existe(o *operacao) error {
	a, err := o.Q.BuscaAsRolePrecedencia(o.Ctx, o.id)
	if banco.NaoEncontrado(err) {
		return erros.SQLFind(o.id, "AsRolePrecedencia")
	}
	o.data = a
	return err
}

// rolesExistem (regra_1, 1ª parte).
func rolesExistem(o *operacao) error {
	for _, id := range []*int32{o.model.SubRoleID, o.model.PrecedenciaID} {
		if id == nil {
			continue
		}
		if _, err := o.Q.BuscaRole(o.Ctx, *id); banco.NaoEncontrado(err) {
			return erros.SQLFind(*id, "role")
		} else if err != nil {
			return err
		}
	}
	return nil
}

// subRoleNaoDuplicada (regra_1, 2ª parte). No Python esta checagem acessava
// `a.role.sigla` em um AsRolePrecedencia (atributo inexistente) e respondia 500
// sempre que a precedência já tinha alguma sub-role.
func subRoleNaoDuplicada(o *operacao) error {
	subID, precID := o.data.SubRoleID, o.data.PrecedenciaID // valores atuais (update)
	if o.model.SubRoleID != nil {
		subID = o.model.SubRoleID
	}
	if o.model.PrecedenciaID != nil {
		precID = o.model.PrecedenciaID
	}
	if subID == nil || precID == nil {
		return nil
	}
	possui, err := o.Q.PrecedenciaPossuiSubRole(o.Ctx, dados.PrecedenciaPossuiSubRoleParams{
		PrecedenciaID: precID, SubRoleID: *subID, ExcluirID: o.data.ID,
	})
	if err != nil {
		return err
	}
	if possui {
		return erros.Regra("Precedencia possui a role informada.")
	}
	return nil
}

// exigeRootParaSubRoleRoot (nova): uma precedência com sub_role = root faz a role
// precedente herdar o acesso de root (ex.: admin > root daria root a todo admin).
// Criar, alterar ou remover esse tipo de precedência exige ser root.
func exigeRootParaSubRoleRoot(o *operacao) error {
	for _, id := range []*int32{o.model.SubRoleID, o.data.SubRoleID} {
		root, err := o.RoleEhRoot(id)
		if err != nil {
			return err
		}
		if root {
			return o.ExigeRoot("precedência com sub-role root")
		}
	}
	return nil
}

// ---------- ações (AsRolePrecedenciaAcoes) ----------

var Acoes = pipeline.Novo[*operacao]("AsRolePrecedenciaAcoes").
	Registra(cria, "create_1").
	Registra(atualiza, "update_1").
	Registra(softDelete, "softdelete_1").
	Registra(retorna, "find_1", "create_999", "update_999")

// cria (acao_2).
func cria(o *operacao) error {
	a, err := o.Q.CriaAsRolePrecedencia(o.Ctx, dados.CriaAsRolePrecedenciaParams{
		SubRoleID: o.model.SubRoleID, PrecedenciaID: o.model.PrecedenciaID, CriadorID: o.UsuarioID(),
	})
	if banco.ErroDeDados(err) {
		return erros.SQLCreate()
	}
	o.data = a
	return err
}

// atualiza (acao_4).
func atualiza(o *operacao) error {
	a, err := o.Q.AtualizaAsRolePrecedencia(o.Ctx, dados.AtualizaAsRolePrecedenciaParams{
		ID: o.id, SubRoleID: o.model.SubRoleID, PrecedenciaID: o.model.PrecedenciaID, AlteradorID: o.UsuarioID(),
	})
	if banco.ErroDeDados(err) {
		return erros.SQLCreate()
	}
	o.data = a
	return err
}

// softDelete (acao_3 + encerra_softdelete).
func softDelete(o *operacao) error {
	n, err := o.Q.SoftDeleteAsRolePrecedencia(o.Ctx, dados.SoftDeleteAsRolePrecedenciaParams{ID: o.id, DeletadorID: o.UsuarioID()})
	return o.ConcluiSoftDelete(o.id, n, err)
}

// retorna (acao_1 / encerra_create / encerra_update).
func retorna(o *operacao) error {
	d, err := o.Q.DetalhaAsRolePrecedencia(o.Ctx, o.data.ID)
	if err != nil {
		return err
	}
	o.Sucesso = AsRolePrecedenciaOut{
		ID:          d.ID,
		Precedencia: role.NovaSaida(d.PrecedenciaID, d.PrecedenciaSigla, d.PrecedenciaDescricao),
		SubRole:     role.NovaSaida(d.SubRoleID, d.SubRoleSigla, d.SubRoleDescricao),
		CriadoEm:    web.NovaDataHora(d.CriadoEm),
	}
	return nil
}

// ---------- endpoints (AsRolePrecedenciaEndpoints) ----------

var escopos = []string{"root", "admin"}

// Rotas equivale ao APIRouter(prefix="/as_role_precedencia").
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
