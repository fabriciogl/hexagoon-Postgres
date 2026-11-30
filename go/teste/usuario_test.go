package teste

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"

	"golang.org/x/crypto/bcrypt"
)

// Porta de testes/endpoints/test_usuario_endpoints.py. Os subtestes rodam em ordem
// e compartilham token e novoID, como os atributos de classe do pytest.
func TestUsuario(t *testing.T) {
	ctx := context.Background()
	var token string
	var novoID int32

	t.Run("find", func(t *testing.T) {
		token = login(t, "joao@hexsaturn.space", "segredodojoao")
		r := requisita(t, "GET", "/usuario/1", token, nil)
		esperaStatus(t, r, http.StatusOK)
		if r.corpo["id"] != float64(1) {
			t.Fatalf("id: %v", r.corpo["id"])
		}
		aRoles := r.corpo["a_roles"].([]any)
		if aRoles[0].(map[string]any)["role"].(map[string]any)["sigla"] != "root" {
			t.Fatalf("a_roles: %v", aRoles)
		}
	})

	t.Run("create", func(t *testing.T) {
		r := requisita(t, "POST", "/usuario", token,
			map[string]string{"nome": "Erick Hobsbawn", "email": "eric@hexsaturn.space", "senha": "extremo"})
		esperaStatus(t, r, http.StatusCreated)

		var criador *int32
		var senha string
		err := pool.QueryRow(ctx, `SELECT id, criador_id, senha FROM usuario WHERE email = 'eric@hexsaturn.space'`).
			Scan(&novoID, &criador, &senha)
		if err != nil {
			t.Fatal(err)
		}
		if r.corpo["id"] != float64(novoID) {
			t.Fatalf("id %v, no banco %d", r.corpo["id"], novoID)
		}
		if a, ok := r.corpo["a_roles"].([]any); !ok || len(a) != 0 {
			t.Fatalf("a_roles deveria ser []: %s", r.bruto)
		}
		if criador == nil || *criador != 1 {
			t.Fatalf("criador_id não registrado: %v", criador)
		}
		if bcrypt.CompareHashAndPassword([]byte(senha), []byte("extremo")) != nil {
			t.Fatal("senha não foi gravada com bcrypt")
		}
	})

	t.Run("create_campos_obrigatorios", func(t *testing.T) {
		r := requisita(t, "POST", "/usuario", token, map[string]string{"nome": "Sem Email"})
		esperaStatus(t, r, http.StatusUnprocessableEntity)
	})

	t.Run("update", func(t *testing.T) {
		r := requisita(t, "PUT", "/usuario/1", token, map[string]string{"nome": "João do Pulo"})
		esperaStatus(t, r, http.StatusOK)

		var nome string
		var alterador *int32
		var alteradoEm *time.Time
		_ = pool.QueryRow(ctx, `SELECT nome, alterador_id, alterado_em FROM usuario WHERE id = 1`).Scan(&nome, &alterador, &alteradoEm)
		if nome != "João do Pulo" || r.corpo["nome"] != "João do Pulo" {
			t.Fatalf("nome não alterado: %q / %v", nome, r.corpo["nome"])
		}
		if alterador == nil || *alterador != 1 || alteradoEm == nil {
			t.Fatal("auditoria de update não registrada")
		}
	})

	t.Run("update_senha_e_codificada", func(t *testing.T) {
		esperaStatus(t, requisita(t, "PUT", fmt.Sprintf("/usuario/%d", novoID), token, map[string]string{"senha": "nova"}), http.StatusOK)
		login(t, "eric@hexsaturn.space", "nova")
	})

	t.Run("inactivate", func(t *testing.T) {
		r := requisita(t, "DELETE", fmt.Sprintf("/usuario/%d/inactivate", novoID), token, nil)
		esperaStatus(t, r, http.StatusOK)
		if r.corpo["resultado"] != "usuário inativado." {
			t.Fatalf("resultado: %v", r.corpo["resultado"])
		}
		var ativo bool
		_ = pool.QueryRow(ctx, `SELECT ativo FROM usuario WHERE id = $1`, novoID).Scan(&ativo)
		if ativo {
			t.Fatal("usuário continua ativo")
		}
	})

	t.Run("delete", func(t *testing.T) {
		r := requisita(t, "DELETE", fmt.Sprintf("/usuario/%d", novoID), token, nil)
		esperaStatus(t, r, http.StatusOK)

		var deletadoEm *time.Time
		var deletador *int32
		_ = pool.QueryRow(ctx, `SELECT deletado_em, deletador_id FROM usuario WHERE id = $1`, novoID).Scan(&deletadoEm, &deletador)
		if deletadoEm == nil || deletador == nil {
			t.Fatal("soft delete não registrado")
		}
	})

	t.Run("deletado_nao_e_encontrado", func(t *testing.T) {
		esperaStatus(t, requisita(t, "GET", fmt.Sprintf("/usuario/%d", novoID), token, nil), http.StatusNotAcceptable)
	})

	t.Run("usuario_not_found", func(t *testing.T) {
		r := requisita(t, "GET", fmt.Sprintf("/usuario/%d", novoID+100), token, nil)
		esperaStatus(t, r, http.StatusNotAcceptable)
		if r.corpo["detail"] != fmt.Sprintf("Objeto Usuário sob id %d não encontrado.", novoID+100) {
			t.Fatalf("detail: %v", r.corpo["detail"])
		}
	})

	t.Run("update_email", func(t *testing.T) {
		r := requisita(t, "PUT", "/usuario/1", token, map[string]string{"email": "joao@hexjupiter.space"})
		esperaStatus(t, r, http.StatusUnprocessableEntity)
		var email string
		_ = pool.QueryRow(ctx, `SELECT email FROM usuario WHERE id = 1`).Scan(&email)
		if email != "joao@hexsaturn.space" {
			t.Fatalf("email alterado: %s", email)
		}
	})

	// O email continua reservado mesmo com o usuário deletado.
	t.Run("create_email_utilizado", func(t *testing.T) {
		r := requisita(t, "POST", "/usuario", token,
			map[string]string{"nome": "Erick Hobsbawn", "email": "eric@hexsaturn.space", "senha": "extremo"})
		esperaStatus(t, r, http.StatusUnprocessableEntity)
	})

	t.Run("delete_inexistente", func(t *testing.T) {
		esperaStatus(t, requisita(t, "DELETE", fmt.Sprintf("/usuario/%d", novoID+100), token, nil), http.StatusNotAcceptable)
	})

	t.Run("id_nao_numerico", func(t *testing.T) {
		esperaStatus(t, requisita(t, "GET", "/usuario/abc", token, nil), http.StatusUnprocessableEntity)
	})

	t.Run("nao_inativa_usuario_root", func(t *testing.T) {
		r := requisita(t, "DELETE", "/usuario/1/inactivate", token, nil)
		esperaStatus(t, r, http.StatusUnprocessableEntity)
		if r.corpo["detail"] != "Não é possível inativar ou remover o usuário root." {
			t.Fatalf("detail: %v", r.corpo["detail"])
		}
		var ativo bool
		_ = pool.QueryRow(ctx, `SELECT ativo FROM usuario WHERE id = 1`).Scan(&ativo)
		if !ativo {
			t.Fatal("usuário root foi inativado")
		}
	})

	t.Run("nao_remove_usuario_root", func(t *testing.T) {
		r := requisita(t, "DELETE", "/usuario/1", token, nil)
		esperaStatus(t, r, http.StatusUnprocessableEntity)
		var deletadoEm *time.Time
		_ = pool.QueryRow(ctx, `SELECT deletado_em FROM usuario WHERE id = 1`).Scan(&deletadoEm)
		if deletadoEm != nil {
			t.Fatal("usuário root foi deletado")
		}
		// o token do root continua válido
		esperaStatus(t, requisita(t, "GET", "/usuario/1", token, nil), http.StatusOK)
	})

	// Erro do banco (DataError no SQLAlchemy) vira 406 e nada é gravado.
	t.Run("nome_maior_que_coluna", func(t *testing.T) {
		longo := strings.Repeat("x", 151)
		r := requisita(t, "POST", "/usuario", token,
			map[string]string{"nome": longo, "email": "longo@hexsaturn.space", "senha": "x"})
		esperaStatus(t, r, http.StatusNotAcceptable)
		var n int
		_ = pool.QueryRow(ctx, `SELECT count(*) FROM usuario WHERE email = 'longo@hexsaturn.space'`).Scan(&n)
		if n != 0 {
			t.Fatal("registro gravado apesar do erro")
		}
	})
}

func TestRaiz(t *testing.T) {
	r := requisita(t, "GET", "/", "", nil)
	esperaStatus(t, r, http.StatusOK)
	if r.corpo["resultado"] != "Hello World" {
		t.Fatalf("corpo: %s", r.bruto)
	}
	esperaStatus(t, requisita(t, "GET", "/nao-existe", "", nil), http.StatusNotFound)
}
