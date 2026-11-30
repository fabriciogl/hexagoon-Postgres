package teste

import (
	"context"
	"net/http"
	"testing"
	"time"

	"github.com/fabriciogl/hexagoon-postgres/go/internal/auth"
	"github.com/fabriciogl/hexagoon-postgres/go/internal/banco/dados"
)

// Porta de testes/endpoints/test_autenticacao_endpoints.py.
func TestAutenticacao(t *testing.T) {
	t.Run("token_sucesso", func(t *testing.T) {
		r := requisita(t, "POST", "/autenticacao", "", map[string]string{"email": "joao@hexsaturn.space", "senha": "segredodojoao"})
		esperaStatus(t, r, http.StatusCreated)
		if r.corpo["token"] == nil || r.corpo["exp"] == nil {
			t.Fatalf("resposta sem token/exp: %s", r.bruto)
		}
		roles, _ := r.corpo["roles"].([]any)
		if len(roles) != 1 || roles[0].(map[string]any)["sigla"] != "root" {
			t.Fatalf("roles inesperadas: %v", r.corpo["roles"])
		}
	})

	t.Run("usuario_inexistente", func(t *testing.T) {
		r := requisita(t, "POST", "/autenticacao", "", map[string]string{"email": "jorbas@hexsaturn.space", "senha": "extremo"})
		esperaStatus(t, r, http.StatusUnauthorized)
		if r.corpo["detail"] != "Usuário com email jorbas@hexsaturn.space não encontrado." {
			t.Fatalf("detail: %v", r.corpo["detail"])
		}
	})

	t.Run("senha_incorreta", func(t *testing.T) {
		r := requisita(t, "POST", "/autenticacao", "", map[string]string{"email": "joao@hexsaturn.space", "senha": "bolinho"})
		esperaStatus(t, r, http.StatusUnauthorized)
		if r.corpo["detail"] != "Falha de autenticação." {
			t.Fatalf("detail: %v", r.corpo["detail"])
		}
	})

	t.Run("email_invalido", func(t *testing.T) {
		r := requisita(t, "POST", "/autenticacao", "", map[string]string{"email": "nao-e-email", "senha": "x"})
		esperaStatus(t, r, http.StatusUnprocessableEntity)
	})

	// Maria está inativa: login recusado, e /recuperar a reativa.
	t.Run("user_inativo", func(t *testing.T) {
		r := requisita(t, "POST", "/autenticacao", "", map[string]string{"email": "maria@hexsaturn.space", "senha": "segredodamaria"})
		esperaStatus(t, r, http.StatusUnauthorized)
		if r.corpo["detail"] != "Usuário Inativo, para reativá-lo utilize recuperação de senha." {
			t.Fatalf("detail: %v", r.corpo["detail"])
		}
	})

	t.Run("recupera_usuario", func(t *testing.T) {
		r := requisita(t, "POST", "/autenticacao/recuperar", "", map[string]string{"email": "maria@hexsaturn.space", "senha": "segredodamaria"})
		esperaStatus(t, r, http.StatusAccepted)
		login(t, "maria@hexsaturn.space", "segredodamaria") // agora ativa
	})

	t.Run("recuperar_usuario_inexistente", func(t *testing.T) {
		r := requisita(t, "POST", "/autenticacao/recuperar", "", map[string]string{"email": "jorbas@hexsaturn.space", "senha": "extremo"})
		esperaStatus(t, r, http.StatusNotAcceptable)
		if r.corpo["detail"] == nil {
			t.Fatal("sem detail")
		}
	})
}

// Testes do equivalente a valida_token / valida_role (sem correspondente no pytest).
func TestSeguranca(t *testing.T) {
	t.Run("sem_token", func(t *testing.T) {
		r := requisita(t, "GET", "/usuario/1", "", nil)
		esperaStatus(t, r, http.StatusUnauthorized)
	})

	t.Run("token_adulterado", func(t *testing.T) {
		tok := login(t, "joao@hexsaturn.space", "segredodojoao")
		r := requisita(t, "GET", "/usuario/1", tok+"x", nil)
		esperaStatus(t, r, http.StatusUnauthorized)
	})

	t.Run("token_expirado", func(t *testing.T) {
		tok, _, _ := auth.Gera("hash-de-teste", "HS256", 1, "127.0.0.1", nil, time.Now().Add(-9*time.Hour))
		r := requisita(t, "GET", "/usuario/1", tok, nil)
		esperaStatus(t, r, http.StatusUnauthorized)
		if r.corpo["detail"] != "Token expirado." {
			t.Fatalf("detail: %v", r.corpo["detail"])
		}
	})

	t.Run("token_de_outro_ip", func(t *testing.T) {
		tok, _, _ := auth.Gera("hash-de-teste", "HS256", 1, "10.9.8.7", nil, time.Now())
		r := requisita(t, "GET", "/usuario/1", tok, nil)
		esperaStatus(t, r, http.StatusUnauthorized)
	})

	t.Run("token_por_query_string", func(t *testing.T) {
		tok := login(t, "joao@hexsaturn.space", "segredodojoao")
		r := requisita(t, "GET", "/usuario/1?token="+tok, "", nil)
		esperaStatus(t, r, http.StatusOK)
	})

	t.Run("role_admin_tem_acesso", func(t *testing.T) {
		tok := login(t, "ana@hexsaturn.space", "segredo")
		esperaStatus(t, requisita(t, "GET", "/usuario/1", tok, nil), http.StatusOK)
	})

	t.Run("role_user_sem_permissao", func(t *testing.T) {
		tok := login(t, "beto@hexsaturn.space", "segredo")
		r := requisita(t, "GET", "/usuario/1", tok, nil)
		esperaStatus(t, r, http.StatusUnauthorized)
		if r.corpo["detail"] != "Usuário sem permissão." {
			t.Fatalf("detail: %v", r.corpo["detail"])
		}
	})

	t.Run("sub_role_herdada_via_precedencia", func(t *testing.T) {
		id := int32(1)
		siglas, err := dados.New(pool).ListaSiglasAutorizadas(context.Background(), &id)
		if err != nil {
			t.Fatal(err)
		}
		if len(siglas) != 3 { // root direta + admin e user herdadas
			t.Fatalf("siglas do root: %d", len(siglas))
		}
	})
}
