package teste

import (
	"context"
	"fmt"
	"net/http"
	"testing"
	"time"
)

// Porta de testes/endpoints/test_role_endpoints.py.
func TestRole(t *testing.T) {
	ctx := context.Background()
	token := login(t, "joao@hexsaturn.space", "segredodojoao")
	var novoID int32

	t.Run("find", func(t *testing.T) {
		r := requisita(t, "GET", "/role/1", token, nil)
		esperaStatus(t, r, http.StatusOK)
		if r.corpo["id"] != float64(1) || r.corpo["sigla"] != "root" || r.corpo["descricao"] == "" {
			t.Fatalf("corpo: %s", r.bruto)
		}
	})

	t.Run("create", func(t *testing.T) {
		r := requisita(t, "POST", "/role", token, map[string]string{"sigla": "pro", "descricao": "acesso de conta paga"})
		esperaStatus(t, r, http.StatusCreated)
		var criador *int32
		if err := pool.QueryRow(ctx, `SELECT id, criador_id FROM role WHERE sigla = 'pro'`).Scan(&novoID, &criador); err != nil {
			t.Fatal(err)
		}
		if r.corpo["id"] != float64(novoID) {
			t.Fatalf("id %v, no banco %d", r.corpo["id"], novoID)
		}
		if criador == nil || *criador != 1 {
			t.Fatal("criador_id não registrado")
		}
	})

	t.Run("create_campos_obrigatorios", func(t *testing.T) {
		esperaStatus(t, requisita(t, "POST", "/role", token, map[string]string{"sigla": "x"}), http.StatusUnprocessableEntity)
	})

	t.Run("create_sigla_duplicada", func(t *testing.T) {
		r := requisita(t, "POST", "/role", token, map[string]string{"sigla": "admin", "descricao": "outra"})
		esperaStatus(t, r, http.StatusUnprocessableEntity)
	})

	t.Run("create_sigla_maior_que_coluna", func(t *testing.T) {
		r := requisita(t, "POST", "/role", token, map[string]string{"sigla": "sigla-longa-demais", "descricao": "x"})
		esperaStatus(t, r, http.StatusNotAcceptable)
	})

	t.Run("update", func(t *testing.T) {
		r := requisita(t, "PUT", fmt.Sprintf("/role/%d", novoID), token, map[string]string{"sigla": "paid"})
		esperaStatus(t, r, http.StatusOK)
		var sigla, descricao string
		_ = pool.QueryRow(ctx, `SELECT sigla, descricao FROM role WHERE id = $1`, novoID).Scan(&sigla, &descricao)
		if sigla != "paid" || descricao != "acesso de conta paga" {
			t.Fatalf("sigla=%q descricao=%q", sigla, descricao)
		}
		if r.corpo["sigla"] != "paid" {
			t.Fatalf("resposta: %s", r.bruto)
		}
	})

	t.Run("update_para_sigla_existente", func(t *testing.T) {
		r := requisita(t, "PUT", fmt.Sprintf("/role/%d", novoID), token, map[string]string{"sigla": "root"})
		esperaStatus(t, r, http.StatusUnprocessableEntity)
	})

	t.Run("delete", func(t *testing.T) {
		r := requisita(t, "DELETE", fmt.Sprintf("/role/%d", novoID), token, nil)
		esperaStatus(t, r, http.StatusOK)
		var deletadoEm *time.Time
		var deletador *int32
		_ = pool.QueryRow(ctx, `SELECT deletado_em, deletador_id FROM role WHERE id = $1`, novoID).Scan(&deletadoEm, &deletador)
		if deletadoEm == nil || deletador == nil {
			t.Fatal("soft delete não registrado")
		}
	})

	t.Run("deletada_nao_e_encontrada", func(t *testing.T) {
		esperaStatus(t, requisita(t, "GET", fmt.Sprintf("/role/%d", novoID), token, nil), http.StatusNotAcceptable)
	})

	t.Run("not_found", func(t *testing.T) {
		r := requisita(t, "GET", fmt.Sprintf("/role/%d", novoID+100), token, nil)
		esperaStatus(t, r, http.StatusNotAcceptable)
		if r.corpo["detail"] != fmt.Sprintf("Objeto Role sob id %d não encontrado.", novoID+100) {
			t.Fatalf("detail: %v", r.corpo["detail"])
		}
	})

	t.Run("nao_remove_role_root", func(t *testing.T) {
		r := requisita(t, "DELETE", "/role/1", token, nil)
		esperaStatus(t, r, http.StatusUnprocessableEntity)
		if r.corpo["detail"] != "Não é possível remover a role root." {
			t.Fatalf("detail: %v", r.corpo["detail"])
		}
		var deletadoEm *time.Time
		_ = pool.QueryRow(ctx, `SELECT deletado_em FROM role WHERE id = 1`).Scan(&deletadoEm)
		if deletadoEm != nil {
			t.Fatal("role root foi deletada")
		}
	})

	t.Run("nao_altera_sigla_root", func(t *testing.T) {
		r := requisita(t, "PUT", "/role/1", token, map[string]string{"sigla": "super"})
		esperaStatus(t, r, http.StatusUnprocessableEntity)
		if r.corpo["detail"] != "Não é possível alterar a sigla da role root." {
			t.Fatalf("detail: %v", r.corpo["detail"])
		}
	})

	t.Run("root_ainda_aceita_descricao_e_mesma_sigla", func(t *testing.T) {
		r := requisita(t, "PUT", "/role/1", token, map[string]string{"sigla": "root", "descricao": "superusuário"})
		esperaStatus(t, r, http.StatusOK)
		if r.corpo["descricao"] != "superusuário" {
			t.Fatalf("corpo: %s", r.bruto)
		}
	})

	t.Run("outras_roles_continuam_deletaveis", func(t *testing.T) {
		r := requisita(t, "POST", "/role", token, map[string]string{"sigla": "temp", "descricao": "temporária"})
		esperaStatus(t, r, http.StatusCreated)
		esperaStatus(t, requisita(t, "DELETE", fmt.Sprintf("/role/%v", r.corpo["id"]), token, nil), http.StatusOK)
	})
}
