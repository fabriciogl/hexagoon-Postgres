// Package usuario é a versão Go de api/v1/usuario.
package usuario

import (
	"net/http"

	"github.com/go-chi/chi/v5"

	"github.com/fabriciogl/hexagoon-postgres/go/internal/web"
)

var escopos = []string{"root", "admin"}

// Rotas equivale ao APIRouter(prefix="/usuario").
func Rotas(a *web.App) http.Handler {
	r := chi.NewRouter()
	r.Get("/{id}", a.Endpoint(http.StatusOK, escopos, web.ComID(find)))
	r.Post("/", a.Endpoint(http.StatusCreated, escopos, create))
	r.Put("/{id}", a.Endpoint(http.StatusOK, escopos, web.ComID(update)))
	r.Delete("/{id}", a.Endpoint(http.StatusOK, escopos, web.ComID(softdelete)))
	r.Delete("/{id}/inactivate", a.Endpoint(http.StatusOK, escopos, web.ComID(inactivate)))
	return r
}

// executa roda as regras e depois as ações da operação — o par
// UsuarioRegras(..., regra=op) / UsuarioAcoes(..., acao=op) de cada endpoint.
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

func inactivate(rq *web.Requisicao, id int32) error {
	return executa("inactivate", &operacao{Requisicao: rq, id: id})
}
