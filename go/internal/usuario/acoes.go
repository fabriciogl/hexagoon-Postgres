package usuario

import (
	"golang.org/x/crypto/bcrypt"

	"github.com/fabriciogl/hexagoon-postgres/go/internal/banco"
	"github.com/fabriciogl/hexagoon-postgres/go/internal/banco/dados"
	"github.com/fabriciogl/hexagoon-postgres/go/internal/erros"
	"github.com/fabriciogl/hexagoon-postgres/go/internal/pipeline"
	"github.com/fabriciogl/hexagoon-postgres/go/internal/role"
	"github.com/fabriciogl/hexagoon-postgres/go/internal/web"
)

// Acoes equivale a UsuarioAcoes (+ os encerra_* de AcoesInitiallizer).
var Acoes = pipeline.Novo[*operacao]("UsuarioAcoes").
	Registra(cria, "create_1").
	Registra(atualiza, "update_1").
	Registra(inativa, "inactivate_1").
	Registra(softDelete, "softdelete_1").
	Registra(retornaUsuario, "find_1", "create_999", "update_999")

// cria (acao_2): codifica a senha e persiste o usuário.
func cria(o *operacao) error {
	senha, err := hashSenha(*o.model.Senha)
	if err != nil {
		return err
	}
	u, err := o.Q.CriaUsuario(o.Ctx, dados.CriaUsuarioParams{
		Nome: o.model.Nome, Email: o.model.Email, Senha: &senha, CriadorID: o.UsuarioID(),
	})
	if banco.ErroDeDados(err) {
		return erros.SQLCreate()
	}
	o.data = u
	return err
}

// atualiza (acao_4): altera apenas os campos informados.
// Diferente do Python, que gravava a senha nova em texto puro, a senha é codificada.
func atualiza(o *operacao) error {
	p := dados.AtualizaUsuarioParams{
		ID: o.id, Nome: o.model.Nome, Email: o.model.Email, AlteradorID: o.UsuarioID(),
	}
	if o.model.Senha != nil {
		senha, err := hashSenha(*o.model.Senha)
		if err != nil {
			return err
		}
		p.Senha = &senha
	}
	u, err := o.Q.AtualizaUsuario(o.Ctx, p)
	if banco.ErroDeDados(err) {
		return erros.SQLCreate()
	}
	o.data = u
	return err
}

// inativa (acao_3).
func inativa(o *operacao) error {
	if err := o.Q.InativaUsuario(o.Ctx, dados.InativaUsuarioParams{ID: o.id, AlteradorID: o.UsuarioID()}); err != nil {
		return err
	}
	o.Sucesso = map[string]string{"resultado": "usuário inativado."}
	return nil
}

// softDelete (acao_5 + encerra_softdelete).
func softDelete(o *operacao) error {
	n, err := o.Q.SoftDeleteUsuario(o.Ctx, dados.SoftDeleteUsuarioParams{ID: o.id, DeletadorID: o.UsuarioID()})
	if banco.ErroDeDados(err) || (err == nil && n == 0) {
		return erros.SQLDelete(o.id)
	}
	if err != nil {
		return err
	}
	o.Sucesso = map[string]string{"resultado": "Conteúdo deletado."}
	return nil
}

// retornaUsuario (acao_1 / encerra_create / encerra_update): monta o UsuarioOut.
func retornaUsuario(o *operacao) error {
	roles, err := o.Q.ListaRolesDoUsuario(o.Ctx, &o.data.ID)
	if err != nil {
		return err
	}
	out := UsuarioOut{ID: o.data.ID, Nome: web.Texto(o.data.Nome), Email: web.Texto(o.data.Email), ARoles: []AsRoleOut{}}
	for _, r := range roles {
		out.ARoles = append(out.ARoles, AsRoleOut{
			Role:     role.RoleOut{ID: r.RoleID, Sigla: web.Texto(r.Sigla), Descricao: web.Texto(r.Descricao)},
			CriadoEm: web.NovaDataHora(r.CriadoEm),
		})
	}
	o.Sucesso = out
	return nil
}

func hashSenha(senha string) (string, error) {
	h, err := bcrypt.GenerateFromPassword([]byte(senha), banco.CustoBcrypt)
	if err != nil {
		return "", erros.Regra("Senha inválida.") // ex.: mais de 72 bytes
	}
	return string(h), nil
}
