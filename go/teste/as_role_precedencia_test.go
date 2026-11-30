package teste

import (
	"context"
	"fmt"
	"net/http"
	"testing"
	"time"
)

// Porta de testes/endpoints/test_as_role_precedencia_endpoints.py.
// Fixture: precedências 1 = root>admin, 2 = root>user, 3 = admin>user.
func TestAsRolePrecedencia(t *testing.T) {
	ctx := context.Background()
	token := login(t, "joao@hexsaturn.space", "segredodojoao")
	var novoID int32

	t.Run("find", func(t *testing.T) {
		r := requisita(t, "GET", "/as_role_precedencia/1", token, nil)
		esperaStatus(t, r, http.StatusOK)
		p, _ := r.corpo["precedencia"].(map[string]any)
		s, _ := r.corpo["sub_role"].(map[string]any)
		if p["sigla"] != "root" || s["sigla"] != "admin" || r.corpo["criado_em"] == nil {
			t.Fatalf("corpo: %s", r.bruto)
		}
	})

	t.Run("create", func(t *testing.T) {
		r := requisita(t, "POST", "/as_role_precedencia", token, map[string]int{"sub_role_id": 2, "precedencia_id": 3})
		esperaStatus(t, r, http.StatusCreated)
		novoID = int32(r.corpo["id"].(float64))
		if r.corpo["precedencia"].(map[string]any)["id"] != float64(3) || r.corpo["sub_role"].(map[string]any)["id"] != float64(2) {
			t.Fatalf("corpo: %s", r.bruto)
		}
	})

	// No Python este caso respondia 500 (AttributeError em a.role.sigla).
	t.Run("create_sub_role_duplicada", func(t *testing.T) {
		r := requisita(t, "POST", "/as_role_precedencia", token, map[string]int{"sub_role_id": 2, "precedencia_id": 1})
		esperaStatus(t, r, http.StatusUnprocessableEntity)
		if r.corpo["detail"] != "Precedencia possui a role informada." {
			t.Fatalf("detail: %v", r.corpo["detail"])
		}
	})

	t.Run("update", func(t *testing.T) {
		r := requisita(t, "PUT", fmt.Sprintf("/as_role_precedencia/%d", novoID), token, map[string]int{"sub_role_id": 3})
		esperaStatus(t, r, http.StatusOK)
		var sub int32
		_ = pool.QueryRow(ctx, `SELECT sub_role_id FROM as_role_precedencia WHERE id = $1`, novoID).Scan(&sub)
		if sub != 3 {
			t.Fatalf("sub_role_id = %d", sub)
		}
	})

	t.Run("delete", func(t *testing.T) {
		r := requisita(t, "DELETE", fmt.Sprintf("/as_role_precedencia/%d", novoID), token, nil)
		esperaStatus(t, r, http.StatusOK)
		var deletadoEm *time.Time
		var deletador *int32
		_ = pool.QueryRow(ctx, `SELECT deletado_em, deletador_id FROM as_role_precedencia WHERE id = $1`, novoID).Scan(&deletadoEm, &deletador)
		if deletadoEm == nil || deletador == nil {
			t.Fatal("soft delete não registrado")
		}
	})

	// O pytest consultava /as_usuario_role por engano; aqui a URL correta.
	t.Run("not_found", func(t *testing.T) {
		r := requisita(t, "GET", fmt.Sprintf("/as_role_precedencia/%d", novoID+100), token, nil)
		esperaStatus(t, r, http.StatusNotAcceptable)
	})

	t.Run("create_no_role", func(t *testing.T) {
		esperaStatus(t, requisita(t, "POST", "/as_role_precedencia", token, map[string]int{"sub_role_id": 20, "precedencia_id": 2}), http.StatusNotAcceptable)
	})

	t.Run("create_campos_obrigatorios", func(t *testing.T) {
		esperaStatus(t, requisita(t, "POST", "/as_role_precedencia", token, map[string]int{"sub_role_id": 2}), http.StatusUnprocessableEntity)
	})
}
