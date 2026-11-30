package web

import (
	"errors"
	"slices"
	"strings"

	"github.com/fabriciogl/hexagoon-postgres/go/internal/auth"
	"github.com/fabriciogl/hexagoon-postgres/go/internal/banco"
	"github.com/fabriciogl/hexagoon-postgres/go/internal/erros"
)

// validaToken equivale a valida_token: lê o token do header Authorization
// (ou do parâmetro ?token=), valida assinatura, expiração e IP, e carrega o usuário.
func validaToken(rq *Requisicao) error {
	r := rq.HTTP
	ip := rq.IP()

	token := ""
	if h := r.Header.Get("Authorization"); h != "" {
		token = strings.Replace(h, "Bearer ", "", 1)
	} else {
		token = r.URL.Query().Get("token")
	}
	if token == "" {
		rq.Log.Warn("Header sem token", "ip", ip)
		return erros.NaoAutorizado("Token inválido.")
	}

	claims, err := auth.Valida(rq.Cfg.JWTHash, rq.Cfg.JWTAlgo, token)
	switch {
	case errors.Is(err, auth.ErrExpirado):
		rq.Log.Warn("Token expirado", "ip", ip)
		return erros.NaoAutorizado("Token expirado.")
	case errors.Is(err, auth.ErrInvalido):
		rq.Log.Warn("Token não integro", "ip", ip)
		return erros.NaoAutorizado("Token inválido.")
	case err != nil:
		return err
	}

	if claims.IP != ip {
		rq.Log.Error("Token com IP divergente", "ip", ip, "ip_token", claims.IP)
		return erros.NaoAutorizado("Token inválido.")
	}

	usuario, err := rq.Q.BuscaUsuario(rq.Ctx, claims.UsuarioID)
	if banco.NaoEncontrado(err) {
		rq.Log.Error("Usuário do token inexistente", "ip", ip)
		return erros.NaoAutorizado("Token inválido")
	}
	if err != nil {
		return err
	}
	rq.Usuario = &usuario
	return nil
}

// validaRole equivale a valida_role: o usuário precisa ter, diretamente ou via
// as_role_precedencia, ao menos uma das roles exigidas pelo endpoint.
func validaRole(rq *Requisicao, escopos []string) error {
	if err := validaToken(rq); err != nil {
		return err
	}
	siglas, err := rq.Q.ListaSiglasAutorizadas(rq.Ctx, &rq.Usuario.ID)
	if err != nil {
		return err
	}
	for _, s := range siglas {
		if s != nil && slices.Contains(escopos, *s) {
			return nil
		}
	}
	email := ""
	if rq.Usuario.Email != nil {
		email = *rq.Usuario.Email
	}
	rq.Log.Error("Usuário tentou acessar recurso sem permissão",
		"email", email, "url", rq.HTTP.URL.String(), "metodo", rq.HTTP.Method)
	return erros.NaoAutorizado("Usuário sem permissão.")
}
