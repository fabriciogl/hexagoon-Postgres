// Package role é a versão Go de api/v1/role.
package role

import (
	"github.com/fabriciogl/hexagoon-postgres/go/internal/banco/dados"
	"github.com/fabriciogl/hexagoon-postgres/go/internal/web"
)

// RoleIn equivale a role_model.py::RoleIn. O campo "id" do Python é aceito mas
// ignorado: o id é sempre gerado pelo banco.
type RoleIn struct {
	Sigla     *string `json:"sigla"`
	Descricao *string `json:"descricao"`
	ID        *int32  `json:"id,omitempty"`
}

// RoleOut equivale a role_model.py::RoleOut.
type RoleOut struct {
	ID        int32  `json:"id"`
	Sigla     string `json:"sigla"`
	Descricao string `json:"descricao"`
}

func Saida(r dados.Role) RoleOut {
	return RoleOut{ID: r.ID, Sigla: web.Texto(r.Sigla), Descricao: web.Texto(r.Descricao)}
}

// NovaSaida monta um RoleOut a partir de colunas avulsas (linhas de JOIN).
func NovaSaida(id int32, sigla, descricao *string) RoleOut {
	return RoleOut{ID: id, Sigla: web.Texto(sigla), Descricao: web.Texto(descricao)}
}
