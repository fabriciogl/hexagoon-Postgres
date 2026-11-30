package usuario

import (
	"github.com/fabriciogl/hexagoon-postgres/go/internal/banco/dados"
	"github.com/fabriciogl/hexagoon-postgres/go/internal/role"
	"github.com/fabriciogl/hexagoon-postgres/go/internal/web"
)

// UsuarioIn equivale a usuario_model.py::UsuarioIn. Campos nil = não informados
// (Optional no Pydantic; o update só altera o que vier preenchido).
type UsuarioIn struct {
	Nome  *string `json:"nome"`
	Email *string `json:"email"`
	Senha *string `json:"senha"`
}

func (u *UsuarioIn) Valida() error { return web.ValidaEmail("email", u.Email) }

// UsuarioTokenIn equivale a usuario_model.py::UsuarioTokenIn (login).
type UsuarioTokenIn struct {
	Email *string `json:"email"`
	Senha *string `json:"senha"`
}

func (u *UsuarioTokenIn) Valida() error {
	if err := web.Obrigatorios(web.Campo{Nome: "email", Valor: u.Email}, web.Campo{Nome: "senha", Valor: u.Senha}); err != nil {
		return err
	}
	return web.ValidaEmail("email", u.Email)
}

type AsRoleOut struct {
	Role     role.RoleOut `json:"role"`
	CriadoEm web.DataHora `json:"criado_em"`
}

// UsuarioOut equivale a usuario_model.py::UsuarioOut.
type UsuarioOut struct {
	ID     int32       `json:"id"`
	Nome   string      `json:"nome"`
	Email  string      `json:"email"`
	ARoles []AsRoleOut `json:"a_roles"`
}

// UsuarioOutReduzido equivale a usuario_model.py::UsuarioOutReduzido.
type UsuarioOutReduzido struct {
	ID    int32  `json:"id"`
	Nome  string `json:"nome"`
	Email string `json:"email"`
}

func Reduzido(u dados.Usuario) UsuarioOutReduzido {
	return UsuarioOutReduzido{ID: u.ID, Nome: web.Texto(u.Nome), Email: web.Texto(u.Email)}
}
