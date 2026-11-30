package teste

import (
	"fmt"
	"net/http"
	"testing"
)

// TestEscaladaDePrivilegio: um admin não pode se tornar root (nem agir sobre quem é
// root); quem já é root pode. Fixture: joão (1) root, ana (3) admin, beto (4) user.
func TestEscaladaDePrivilegio(t *testing.T) {
	root := login(t, "joao@hexsaturn.space", "segredodojoao")
	admin := login(t, "ana@hexsaturn.space", "segredo")

	semPermissao := func(t *testing.T, r resposta) {
		t.Helper()
		esperaStatus(t, r, http.StatusUnauthorized)
		if r.corpo["detail"] != "Usuário sem permissão." {
			t.Fatalf("detail: %v", r.corpo["detail"])
		}
	}

	t.Run("admin_nao_troca_senha_do_root", func(t *testing.T) {
		semPermissao(t, requisita(t, "PUT", "/usuario/1", admin, map[string]string{"senha": "invadido"}))
		login(t, "joao@hexsaturn.space", "segredodojoao") // senha original intacta
	})

	t.Run("admin_altera_usuario_comum", func(t *testing.T) {
		esperaStatus(t, requisita(t, "PUT", "/usuario/4", admin, map[string]string{"nome": "Beto Alterado"}), http.StatusOK)
	})

	t.Run("admin_nao_se_atribui_root", func(t *testing.T) {
		semPermissao(t, requisita(t, "POST", "/as_usuario_role", admin, map[string]int{"usuario_id": 3, "role_id": 1}))
	})

	t.Run("admin_nao_remove_associacao_root", func(t *testing.T) {
		// 401 antes do 422 de "root do root": a permissão é checada primeiro.
		semPermissao(t, requisita(t, "DELETE", "/as_usuario_role/1", admin, nil))
	})

	t.Run("admin_nao_troca_associacao_para_root", func(t *testing.T) {
		// associação 2 = ana/admin
		semPermissao(t, requisita(t, "PUT", "/as_usuario_role/2", admin, map[string]int{"role_id": 1}))
	})

	t.Run("admin_atribui_role_comum", func(t *testing.T) {
		r := requisita(t, "POST", "/as_usuario_role", admin, map[string]int{"usuario_id": 2, "role_id": 3})
		esperaStatus(t, r, http.StatusCreated)
		esperaStatus(t, requisita(t, "DELETE", fmt.Sprintf("/as_usuario_role/%v", r.corpo["id"]), admin, nil), http.StatusOK)
	})

	t.Run("admin_nao_herda_root_por_precedencia", func(t *testing.T) {
		semPermissao(t, requisita(t, "POST", "/as_role_precedencia", admin, map[string]int{"sub_role_id": 1, "precedencia_id": 2}))
		// precedência 1 = root > admin; trocar a sub-role para root também é barrado
		semPermissao(t, requisita(t, "PUT", "/as_role_precedencia/1", admin, map[string]int{"sub_role_id": 1}))
	})

	t.Run("root_promove_e_rebaixa_admin", func(t *testing.T) {
		r := requisita(t, "POST", "/as_usuario_role", root, map[string]int{"usuario_id": 3, "role_id": 1})
		esperaStatus(t, r, http.StatusCreated)
		assoc := r.corpo["id"]

		// agora ana é root e pode alterar o usuário root
		esperaStatus(t, requisita(t, "PUT", "/usuario/1", admin, map[string]string{"nome": "João (por Ana)"}), http.StatusOK)

		esperaStatus(t, requisita(t, "DELETE", fmt.Sprintf("/as_usuario_role/%v", assoc), root, nil), http.StatusOK)

		// de volta a admin: barrada de novo
		semPermissao(t, requisita(t, "PUT", "/usuario/1", admin, map[string]string{"nome": "x"}))
	})
}
