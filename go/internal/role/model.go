// Package role: por enquanto só o model de saída, usado por usuario e autenticacao.
// Os endpoints /role serão portados na próxima etapa.
package role

import (
	"github.com/fabriciogl/hexagoon-postgres/go/internal/banco/dados"
	"github.com/fabriciogl/hexagoon-postgres/go/internal/web"
)

// RoleOut equivale a api/v1/role/model/role_model.py::RoleOut.
type RoleOut struct {
	ID        int32  `json:"id"`
	Sigla     string `json:"sigla"`
	Descricao string `json:"descricao"`
}

func Saida(r dados.Role) RoleOut {
	return RoleOut{ID: r.ID, Sigla: web.Texto(r.Sigla), Descricao: web.Texto(r.Descricao)}
}
