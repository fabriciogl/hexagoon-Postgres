package role

import (
	"net/http"

	"github.com/go-chi/chi/v5"

	"github.com/fabriciogl/hexagoon-postgres/go/internal/banco"
	"github.com/fabriciogl/hexagoon-postgres/go/internal/banco/dados"
	"github.com/fabriciogl/hexagoon-postgres/go/internal/erros"
	"github.com/fabriciogl/hexagoon-postgres/go/internal/pipeline"
	"github.com/fabriciogl/hexagoon-postgres/go/internal/web"
)

type operacao struct {
	*web.Requisicao
	id    int32
	model RoleIn
	data  dados.Role
}

// ---------- regras (RoleRegras) ----------

var Regras = pipeline.Novo[*operacao]("RoleRegras").
	Registra(camposObrigatorios, "create_1").
	Registra(siglaUnica, "create_2", "update_2").
	Registra(existe, "find_1", "update_1", "softdelete_1").
	Registra(naoAlteraSiglaRoot, "update_3").
	Registra(naoRemoveRoleRoot, "softdelete_2")

// camposObrigatorios: no Python não havia regras de create, e uma role sem sigla ou
// descrição era gravada e quebrava o response_model (500).
func camposObrigatorios(o *operacao) error {
	return web.Obrigatorios(
		web.Campo{Nome: "sigla", Valor: o.model.Sigla},
		web.Campo{Nome: "descricao", Valor: o.model.Descricao},
	)
}

// siglaUnica (nova): a autorização é feita pela sigla, então duas roles com a mesma
// sigla tornariam ambíguo quem tem acesso a quê.
func siglaUnica(o *operacao) error {
	if o.model.Sigla == nil {
		return nil
	}
	existe, err := o.Q.ExisteSigla(o.Ctx, dados.ExisteSiglaParams{Sigla: o.model.Sigla, ExcluirID: o.id})
	if err != nil {
		return err
	}
	if existe {
		return erros.Regra("Já existe uma role com a sigla " + *o.model.Sigla + ".")
	}
	return nil
}

// existe (regra_1).
func existe(o *operacao) error {
	r, err := o.Q.BuscaRole(o.Ctx, o.id)
	if banco.NaoEncontrado(err) {
		return erros.SQLFind(o.id, "Role")
	}
	o.data = r
	return err
}

// ehRoleRoot: a role carregada é a role root (settings root_role)?
func ehRoleRoot(o *operacao) bool {
	return web.Texto(o.data.Sigla) == o.Cfg.RootRole
}

// naoRemoveRoleRoot (nova): sem a role root ninguém teria acesso de superusuário,
// e a carga inicial a recriaria órfã no próximo start.
func naoRemoveRoleRoot(o *operacao) error {
	if ehRoleRoot(o) {
		return erros.Regra("Não é possível remover a role root.")
	}
	return nil
}

// naoAlteraSiglaRoot (nova): a role root é identificada pela sigla (autorização,
// carga inicial e proteção da associação do usuário root), então trocá-la equivale a
// removê-la. A descrição continua podendo ser alterada.
func naoAlteraSiglaRoot(o *operacao) error {
	if ehRoleRoot(o) && o.model.Sigla != nil && *o.model.Sigla != o.Cfg.RootRole {
		return erros.Regra("Não é possível alterar a sigla da role root.")
	}
	return nil
}

// ---------- ações (RoleAcoes) ----------

var Acoes = pipeline.Novo[*operacao]("RoleAcoes").
	Registra(cria, "create_1").
	Registra(atualiza, "update_1").
	Registra(softDelete, "softdelete_1").
	Registra(retorna, "find_1", "create_999", "update_999")

// cria (acao_2).
func cria(o *operacao) error {
	r, err := o.Q.CriaRole(o.Ctx, dados.CriaRoleParams{
		Sigla: o.model.Sigla, Descricao: o.model.Descricao, CriadorID: o.UsuarioID(),
	})
	if banco.ErroDeDados(err) {
		return erros.SQLCreate()
	}
	o.data = r
	return err
}

// atualiza (acao_3).
func atualiza(o *operacao) error {
	r, err := o.Q.AtualizaRole(o.Ctx, dados.AtualizaRoleParams{
		ID: o.id, Sigla: o.model.Sigla, Descricao: o.model.Descricao, AlteradorID: o.UsuarioID(),
	})
	if banco.ErroDeDados(err) {
		return erros.SQLCreate()
	}
	o.data = r
	return err
}

// softDelete (acao_4 + encerra_softdelete).
func softDelete(o *operacao) error {
	n, err := o.Q.SoftDeleteRole(o.Ctx, dados.SoftDeleteRoleParams{ID: o.id, DeletadorID: o.UsuarioID()})
	return o.ConcluiSoftDelete(o.id, n, err)
}

// retorna (acao_1 / encerra_create / encerra_update).
func retorna(o *operacao) error {
	o.Sucesso = Saida(o.data)
	return nil
}

// ---------- endpoints (RoleEndpoints) ----------

var escopos = []string{"root", "admin"}

// Rotas equivale ao APIRouter(prefix="/role").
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
