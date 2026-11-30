// Package web substitui o ResponseHandler, a sessão por requisição
// (SQLSincrono.create_session) e as dependências valida_token/valida_role.
//
// Cada endpoint é embrulhado por App.Endpoint, que:
//  1. abre uma transação;
//  2. se houver escopos, valida o token JWT e as roles (valida_role);
//  3. executa o endpoint;
//  4. faz commit se o endpoint terminou sem erro e com Sucesso preenchido, senão
//     rollback — a mesma regra do finally de create_session, porém feita antes de
//     enviar a resposta, para que uma falha no commit não passe despercebida.
package web

import (
	"context"
	"encoding/json"
	"log/slog"
	"net"
	"net/http"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/fabriciogl/hexagoon-postgres/go/internal/banco"
	"github.com/fabriciogl/hexagoon-postgres/go/internal/banco/dados"
	"github.com/fabriciogl/hexagoon-postgres/go/internal/config"
	"github.com/fabriciogl/hexagoon-postgres/go/internal/erros"
)

type App struct {
	Pool *pgxpool.Pool
	Cfg  *config.Config
	Log  *slog.Logger
}

// Requisicao é o equivalente ao ResponseHandler: carrega a transação (sessao),
// a requisição HTTP, o usuário autenticado e o resultado (sucesso).
type Requisicao struct {
	Ctx     context.Context
	HTTP    *http.Request
	Q       *dados.Queries // consultas ligadas à transação da requisição
	Cfg     *config.Config
	Log     *slog.Logger
	Usuario *dados.Usuario // usuário do token; nil em endpoints sem escopo
	Sucesso any
}

// Concluido implementa pipeline.Contexto.
func (r *Requisicao) Concluido() bool { return r.Sucesso != nil }

// UsuarioID devolve o id do usuário autenticado, para os campos de auditoria
// (criador_id, alterador_id, deletador_id) — antes preenchidos pelos listeners
// blame_insert/blame_update do SQLAlchemy.
func (r *Requisicao) UsuarioID() *int32 {
	if r.Usuario == nil {
		return nil
	}
	id := r.Usuario.ID
	return &id
}

// IP equivale a request.client.host.
func (r *Requisicao) IP() string { return IPCliente(r.HTTP) }

func IPCliente(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}

// Endpoint monta um http.HandlerFunc. escopos nil = endpoint público
// (equivalente a usar Depends(create_session) sem Security(valida_role)).
func (a *App) Endpoint(status int, escopos []string, fn func(*Requisicao) error) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		tx, err := a.Pool.Begin(ctx)
		if err != nil {
			a.EscreveErro(w, r, err)
			return
		}
		defer tx.Rollback(context.WithoutCancel(ctx)) //nolint:errcheck // no-op após commit

		rq := &Requisicao{Ctx: ctx, HTTP: r, Q: dados.New(tx), Cfg: a.Cfg, Log: a.Log}

		if escopos != nil {
			if err := validaRole(rq, escopos); err != nil {
				a.EscreveErro(w, r, err)
				return
			}
		}
		if err := fn(rq); err != nil {
			a.EscreveErro(w, r, err)
			return
		}
		if rq.Sucesso != nil {
			if err := tx.Commit(ctx); err != nil {
				a.EscreveErro(w, r, err)
				return
			}
		}
		EscreveJSON(w, status, rq.Sucesso)
	}
}

func EscreveJSON(w http.ResponseWriter, status int, corpo any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(corpo)
}

// EscreveErro serializa *erros.Erro como {"detail": ...}; qualquer outro erro vira 500,
// como uma exceção não tratada no FastAPI.
func (a *App) EscreveErro(w http.ResponseWriter, r *http.Request, err error) {
	if e, ok := erros.Como(err); ok {
		EscreveJSON(w, e.Status, map[string]any{"detail": e.Detail})
		return
	}
	a.Log.Error("erro não tratado", "metodo", r.Method, "url", r.URL.String(), "erro", err)
	EscreveJSON(w, http.StatusInternalServerError, map[string]any{"detail": "Internal Server Error"})
}

// ConcluiSoftDelete trata o resultado de um UPDATE de soft delete (equivalente a
// encerra_softdelete): erro de dados ou nenhuma linha afetada vira SQLDeleteException.
func (r *Requisicao) ConcluiSoftDelete(id int32, linhas int64, err error) error {
	if banco.ErroDeDados(err) || (err == nil && linhas == 0) {
		return erros.SQLDelete(id)
	}
	if err != nil {
		return err
	}
	r.Sucesso = map[string]string{"resultado": "Conteúdo deletado."}
	return nil
}
