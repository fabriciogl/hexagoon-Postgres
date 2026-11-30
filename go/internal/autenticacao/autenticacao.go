// Package autenticacao é a versão Go de api/v1/autenticacao
// (+ check_password de recursos/validations/password_validation.py).
package autenticacao

import (
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"golang.org/x/crypto/bcrypt"

	"github.com/fabriciogl/hexagoon-postgres/go/internal/auth"
	"github.com/fabriciogl/hexagoon-postgres/go/internal/banco"
	"github.com/fabriciogl/hexagoon-postgres/go/internal/banco/dados"
	"github.com/fabriciogl/hexagoon-postgres/go/internal/erros"
	"github.com/fabriciogl/hexagoon-postgres/go/internal/pipeline"
	"github.com/fabriciogl/hexagoon-postgres/go/internal/role"
	"github.com/fabriciogl/hexagoon-postgres/go/internal/usuario"
	"github.com/fabriciogl/hexagoon-postgres/go/internal/web"
)

// AutenticacaoOut equivale a autenticacao_model.py::AutenticacaoOut.
type AutenticacaoOut struct {
	Token string         `json:"token"`
	Exp   web.DataHora   `json:"exp"`
	Roles []role.RoleOut `json:"roles"`
}

type operacao struct {
	*web.Requisicao
	model   usuario.UsuarioTokenIn
	usuario dados.Usuario
}

// Regras equivale a AutenticacaoRegras (login_1 é o antigo check_password).
var Regras = pipeline.Novo[*operacao]("AutenticacaoRegras").
	Registra(verificaCredenciais, "login_1").
	Registra(usuarioExiste, "recuperar_1")

// Acoes equivale a AutenticacaoAcoes.
var Acoes = pipeline.Novo[*operacao]("AutenticacaoAcoes").
	Registra(geraToken, "login_1").
	Registra(recuperaConta, "recuperar_1")

// Rotas equivale ao APIRouter(prefix="/autenticacao"). Endpoints públicos.
func Rotas(a *web.App) http.Handler {
	r := chi.NewRouter()
	r.Post("/", a.Endpoint(http.StatusCreated, nil, handler("login")))
	r.Post("/recuperar", a.Endpoint(http.StatusAccepted, nil, handler("recuperar")))
	return r
}

func handler(op string) func(*web.Requisicao) error {
	return func(rq *web.Requisicao) error {
		o := &operacao{Requisicao: rq}
		if err := rq.LeJSON(&o.model); err != nil {
			return err
		}
		if err := Regras.Executa(op, o); err != nil {
			return err
		}
		return Acoes.Executa(op, o)
	}
}

// verificaCredenciais equivale a check_password (LoginException ordens 1, 2 e 3).
func verificaCredenciais(o *operacao) error {
	email, ip := *o.model.Email, o.IP()

	u, err := o.Q.BuscaUsuarioPorEmail(o.Ctx, o.model.Email)
	if banco.NaoEncontrado(err) {
		o.Log.Warn("Email inexistente", "email", email, "ip", ip)
		return erros.NaoAutorizado("Usuário com email " + email + " não encontrado.")
	}
	if err != nil {
		return err
	}
	if u.Ativo == nil || !*u.Ativo {
		o.Log.Warn("Tentativa de acesso de usuário inativo", "email", email, "ip", ip)
		return erros.NaoAutorizado("Usuário Inativo, para reativá-lo utilize recuperação de senha.")
	}
	if bcrypt.CompareHashAndPassword([]byte(web.Texto(u.Senha)), []byte(*o.model.Senha)) != nil {
		o.Log.Warn("Senha incorreta", "email", email, "ip", ip)
		return erros.NaoAutorizado("Falha de autenticação.")
	}
	o.usuario = u
	return nil
}

// geraToken (acao_1): token válido por 8h, amarrado ao IP do cliente.
func geraToken(o *operacao) error {
	linhas, err := o.Q.ListaRolesDoUsuario(o.Ctx, &o.usuario.ID)
	if err != nil {
		return err
	}
	siglas := []string{}
	roles := []role.RoleOut{}
	for _, r := range linhas {
		siglas = append(siglas, web.Texto(r.Sigla))
		roles = append(roles, role.RoleOut{ID: r.RoleID, Sigla: web.Texto(r.Sigla), Descricao: web.Texto(r.Descricao)})
	}

	token, exp, err := auth.Gera(o.Cfg.JWTHash, o.Cfg.JWTAlgo, o.usuario.ID, o.IP(), siglas, time.Now())
	if err != nil {
		return err
	}
	o.Sucesso = AutenticacaoOut{Token: token, Exp: web.DataHora(exp), Roles: roles}
	return nil
}

// usuarioExiste (regra_1 de recuperar).
func usuarioExiste(o *operacao) error {
	u, err := o.Q.BuscaUsuarioPorEmail(o.Ctx, o.model.Email)
	if banco.NaoEncontrado(err) {
		return erros.SQLFind(*o.model.Email, "usuário")
	}
	o.usuario = u
	return err
}

// recuperaConta (acao_2). TODO (herdado do Python): enviar o link por email em
// background. Por ora, como no original, apenas reativa o usuário.
func recuperaConta(o *operacao) error {
	if err := o.Q.ReativaUsuario(o.Ctx, o.usuario.ID); err != nil {
		return err
	}
	o.Sucesso = map[string]string{"detail": "Link enviado por email, verifique sua conta."}
	return nil
}
