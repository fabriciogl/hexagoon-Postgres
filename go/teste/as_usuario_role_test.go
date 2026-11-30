package teste

import (
	"context"
	"fmt"
	"net/http"
	"testing"
	"time"
)

// Porta de testes/endpoints/test_as_usuario_role_endpoints.py.
// Fixture: associações 1 = joão/root, 2 = ana/admin, 3 = beto/user.
func TestAsUsuarioRole(t *testing.T) {
	ctx := context.Background()
	token := login(t, "joao@hexsaturn.space", "segredodojoao")
	var novoID int32

	t.Run("find", func(t *testing.T) {
		r := requisita(t, "GET", "/as_usuario_role/1", token, nil)
		esperaStatus(t, r, http.StatusOK)
		u, _ := r.corpo["usuario"].(map[string]any)
		ro, _ := r.corpo["role"].(map[string]any)
		if r.corpo["id"] == nil || u["id"] != float64(1) || ro["sigla"] != "root" || r.corpo["criado_em"] == nil {
			t.Fatalf("corpo: %s", r.bruto)
		}
	})

	t.Run("create", func(t *testing.T) {
		r := requisita(t, "POST", "/as_usuario_role", token, map[string]int{"usuario_id": 2, "role_id": 2})
		esperaStatus(t, r, http.StatusCreated)
		novoID = int32(r.corpo["id"].(float64))
		if r.corpo["usuario"].(map[string]any)["id"] != float64(2) || r.corpo["role"].(map[string]any)["id"] != float64(2) {
			t.Fatalf("corpo: %s", r.bruto)
		}
		var n int
		_ = pool.QueryRow(ctx, `SELECT count(*) FROM as_usuario_role WHERE id = $1 AND criador_id = 1`, novoID).Scan(&n)
		if n != 1 {
			t.Fatal("associação não gravada com criador_id")
		}
	})

	t.Run("create_campos_obrigatorios", func(t *testing.T) {
		esperaStatus(t, requisita(t, "POST", "/as_usuario_role", token, map[string]int{"usuario_id": 2}), http.StatusUnprocessableEntity)
	})

	t.Run("update", func(t *testing.T) {
		r := requisita(t, "PUT", fmt.Sprintf("/as_usuario_role/%d", novoID), token, map[string]int{"role_id": 3})
		esperaStatus(t, r, http.StatusOK)
		var roleID int32
		_ = pool.QueryRow(ctx, `SELECT role_id FROM as_usuario_role WHERE id = $1`, novoID).Scan(&roleID)
		if roleID != 3 {
			t.Fatalf("role_id = %d", roleID)
		}
	})

	t.Run("delete", func(t *testing.T) {
		r := requisita(t, "DELETE", fmt.Sprintf("/as_usuario_role/%d", novoID), token, nil)
		esperaStatus(t, r, http.StatusOK)
		var deletadoEm *time.Time
		var deletador *int32
		_ = pool.QueryRow(ctx, `SELECT deletado_em, deletador_id FROM as_usuario_role WHERE id = $1`, novoID).Scan(&deletadoEm, &deletador)
		if deletadoEm == nil || deletador == nil {
			t.Fatal("soft delete não registrado")
		}
	})

	t.Run("not_found", func(t *testing.T) {
		esperaStatus(t, requisita(t, "GET", fmt.Sprintf("/as_usuario_role/%d", novoID+100), token, nil), http.StatusNotAcceptable)
	})

	t.Run("create_no_user", func(t *testing.T) {
		r := requisita(t, "POST", "/as_usuario_role", token, map[string]int{"usuario_id": 20, "role_id": 2})
		esperaStatus(t, r, http.StatusNotAcceptable)
		if r.corpo["detail"] != "Objeto usuário sob id 20 não encontrado." {
			t.Fatalf("detail: %v", r.corpo["detail"])
		}
	})

	t.Run("create_no_role", func(t *testing.T) {
		esperaStatus(t, requisita(t, "POST", "/as_usuario_role", token, map[string]int{"usuario_id": 2, "role_id": 20}), http.StatusNotAcceptable)
	})

	t.Run("create_role_existente", func(t *testing.T) {
		r := requisita(t, "POST", "/as_usuario_role", token, map[string]int{"usuario_id": 1, "role_id": 1})
		esperaStatus(t, r, http.StatusUnprocessableEntity)
		if r.corpo["detail"] != "Usuário possui a role informada." {
			t.Fatalf("detail: %v", r.corpo["detail"])
		}
	})

	t.Run("update_para_role_existente", func(t *testing.T) {
		// ana (assoc. 2, admin) já tem admin; criar user e tentar mudar para admin.
		r := requisita(t, "POST", "/as_usuario_role", token, map[string]int{"usuario_id": 3, "role_id": 3})
		esperaStatus(t, r, http.StatusCreated)
		id := int(r.corpo["id"].(float64))
		r = requisita(t, "PUT", fmt.Sprintf("/as_usuario_role/%d", id), token, map[string]int{"role_id": 2})
		esperaStatus(t, r, http.StatusUnprocessableEntity)
	})

	t.Run("nao_remove_root_do_root", func(t *testing.T) {
		r := requisita(t, "DELETE", "/as_usuario_role/1", token, nil)
		esperaStatus(t, r, http.StatusUnprocessableEntity)
		if r.corpo["detail"] != "Não é possível remover a role do usuário root." {
			t.Fatalf("detail: %v", r.corpo["detail"])
		}
	})

	t.Run("nao_altera_root_do_root", func(t *testing.T) {
		esperaStatus(t, requisita(t, "PUT", "/as_usuario_role/1", token, map[string]int{"role_id": 2}), http.StatusUnprocessableEntity)
		esperaStatus(t, requisita(t, "PUT", "/as_usuario_role/1", token, map[string]int{"usuario_id": 3}), http.StatusUnprocessableEntity)
		// sem mudança efetiva: permitido
		esperaStatus(t, requisita(t, "PUT", "/as_usuario_role/1", token, map[string]int{"role_id": 1}), http.StatusOK)
	})
}
