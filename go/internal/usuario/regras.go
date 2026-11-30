package usuario

import (
	"github.com/fabriciogl/hexagoon-postgres/go/internal/banco"
	"github.com/fabriciogl/hexagoon-postgres/go/internal/banco/dados"
	"github.com/fabriciogl/hexagoon-postgres/go/internal/erros"
	"github.com/fabriciogl/hexagoon-postgres/go/internal/pipeline"
	"github.com/fabriciogl/hexagoon-postgres/go/internal/web"
)

// operacao é o estado compartilhado por regras e ações (self._id, self.model,
// self.data e self.handler no Python). Como regras e ações usam o mesmo estado,
// o registro carregado por uma regra é reaproveitado pelas ações, sem a segunda
// consulta que o Python fazia em acao_0.
type operacao struct {
	*web.Requisicao
	id    int32
	model UsuarioIn
	data  dados.Usuario
}

// Regras equivale a UsuarioRegras.
var Regras = pipeline.Novo[*operacao]("UsuarioRegras").
	Registra(camposObrigatorios, "create_0").
	Registra(emailNaoCadastrado, "create_1").
	Registra(existeEAtivo, "find_1", "inactivate_1", "update_1").
	Registra(exigeRootParaAlterarRoot, "update_2", "inactivate_3", "softdelete_3").
	Registra(emailInalterado, "update_3").
	Registra(existe, "softdelete_1").
	Registra(naoAfetaUsuarioRoot, "inactivate_2", "softdelete_2")

// camposObrigatorios: no Python os campos eram Optional também no create, e um
// usuário sem nome/email/senha era gravado e depois quebrava o response_model (500).
func camposObrigatorios(o *operacao) error {
	return web.Obrigatorios(
		web.Campo{Nome: "nome", Valor: o.model.Nome},
		web.Campo{Nome: "email", Valor: o.model.Email},
		web.Campo{Nome: "senha", Valor: o.model.Senha},
	)
}

// emailNaoCadastrado (regra_1): considera também usuários deletados.
func emailNaoCadastrado(o *operacao) error {
	existe, err := o.Q.ExisteEmail(o.Ctx, o.model.Email)
	if err != nil {
		return err
	}
	if existe {
		return erros.Regra("Email informado possui cadastro. Utilize opção de recuperação de senha.")
	}
	return nil
}

// existeEAtivo (regra_2): verifica se o id existe e se está ativo.
func existeEAtivo(o *operacao) error {
	u, err := o.Q.BuscaUsuarioAtivo(o.Ctx, o.id)
	if banco.NaoEncontrado(err) {
		return erros.SQLFind(o.id, "Usuário")
	}
	o.data = u
	return err
}

// emailInalterado (regra_3): não é permitido alterar o email de cadastro.
func emailInalterado(o *operacao) error {
	if o.model.Email != nil && web.Texto(o.data.Email) != *o.model.Email {
		return erros.Regra("Não é possível alterar o email de cadastro.")
	}
	return nil
}

// existe (regra_4): verifica se o id existe (ativo ou não).
func existe(o *operacao) error {
	u, err := o.Q.BuscaUsuario(o.Ctx, o.id)
	if banco.NaoEncontrado(err) {
		return erros.SQLFind(o.id, "Usuário")
	}
	o.data = u
	return err
}

// naoAfetaUsuarioRoot (nova): o usuário root (settings root_email) não pode ser
// inativado nem deletado; se fosse o único com a role root, o sistema ficaria sem
// superusuário. Alterar nome e senha continua permitido (o email já é imutável).
func naoAfetaUsuarioRoot(o *operacao) error {
	if web.Texto(o.data.Email) == o.Cfg.RootEmail {
		return erros.Regra("Não é possível inativar ou remover o usuário root.")
	}
	return nil
}

// exigeRootParaAlterarRoot (nova): alterar, inativar ou remover um usuário que tem a
// role root exige ser root. Sem isso um admin poderia trocar a senha do root e entrar
// como ele.
func exigeRootParaAlterarRoot(o *operacao) error {
	alvoRoot, err := o.TemRoot(o.data.ID)
	if err != nil || !alvoRoot {
		return err
	}
	return o.ExigeRoot("alteração de usuário root")
}
