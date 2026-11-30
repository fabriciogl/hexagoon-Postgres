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

// TemRoot informa se o usuário tem a role root (direta ou herdada via precedência).
func (rq *Requisicao) TemRoot(usuarioID int32) (bool, error) {
	siglas, err := rq.Q.ListaSiglasAutorizadas(rq.Ctx, &usuarioID)
	if err != nil {
		return false, err
	}
	for _, s := range siglas {
		if s != nil && *s == rq.Cfg.RootRole {
			return true, nil
		}
	}
	return false, nil
}

// RoleEhRoot informa se a role de id informado é a role root. nil = false.
func (rq *Requisicao) RoleEhRoot(roleID *int32) (bool, error) {
	if roleID == nil {
		return false, nil
	}
	r, err := rq.Q.BuscaRole(rq.Ctx, *roleID)
	if banco.NaoEncontrado(err) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return r.Sigla != nil && *r.Sigla == rq.Cfg.RootRole, nil
}

// ExigeRoot é usado pelas regras quando a operação envolve a role root: só quem já é
// root pode executá-la, para que um admin não consiga se promover a superusuário.
// Responde como valida_role ("Usuário sem permissão.", 401).
func (rq *Requisicao) ExigeRoot(motivo string) error {
	ok, err := rq.TemRoot(rq.Usuario.ID)
	if err != nil || ok {
		return err
	}
	rq.Log.Error("Operação restrita ao root negada", "motivo", motivo,
		"email", Texto(rq.Usuario.Email), "url", rq.HTTP.URL.String(), "metodo", rq.HTTP.Method)
	return erros.NaoAutorizado("Usuário sem permissão.")
}
