// Package pipeline é a versão Go de RegrasInitiallizer / AcoesInitiallizer.
//
// No Python, cada método de uma classe Regras/Acoes declarava na docstring em quais
// operações rodava e em que ordem:
//
//	def regra_2(self):
//	    """ use : [find_1, inactivate_1, update_1] """
//
// Em Go o mesmo vínculo é feito por registro explícito, com a mesma notação
// "<operacao>_<ordem>":
//
//	var regras = pipeline.Novo[*operacao]("UsuarioRegras").
//	    Registra(existeEAtivo, "find_1", "inactivate_1", "update_1")
//
// A semântica é a mesma: as etapas de uma operação rodam em ordem crescente e a
// execução para assim que o contexto indicar que já há resultado (handler.sucesso),
// ou quando uma etapa retornar erro (equivalente a levantar uma exceção).
package pipeline

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
)

// Contexto é o estado compartilhado pelas etapas de uma operação.
// Concluido equivale a "if self.handler.sucesso: break".
type Contexto interface {
	Concluido() bool
}

// Etapa é uma regra ou ação.
type Etapa[T Contexto] func(T) error

type etapa[T Contexto] struct {
	ordem int
	nome  string
	fn    Etapa[T]
}

type Pipeline[T Contexto] struct {
	nome     string
	operacao map[string][]etapa[T]
}

func Novo[T Contexto](nome string) *Pipeline[T] {
	return &Pipeline[T]{nome: nome, operacao: map[string][]etapa[T]{}}
}

// Registra associa fn às operações indicadas em usos, no formato "<operacao>_<ordem>"
// (ex.: "create_1", "update_999"). Entra em pânico na inicialização se o formato for
// inválido, para que erros de digitação não passem despercebidos.
func (p *Pipeline[T]) Registra(fn Etapa[T], usos ...string) *Pipeline[T] {
	if len(usos) == 0 {
		panic(fmt.Sprintf("%s: etapa registrada sem nenhum uso", p.nome))
	}
	for _, uso := range usos {
		i := strings.LastIndex(uso, "_")
		if i <= 0 {
			panic(fmt.Sprintf("%s: uso %q inválido, esperado <operacao>_<ordem>", p.nome, uso))
		}
		op := uso[:i]
		ordem, err := strconv.Atoi(uso[i+1:])
		if err != nil {
			panic(fmt.Sprintf("%s: ordem inválida em %q", p.nome, uso))
		}
		lista := append(p.operacao[op], etapa[T]{ordem: ordem, nome: uso, fn: fn})
		sort.SliceStable(lista, func(a, b int) bool { return lista[a].ordem < lista[b].ordem })
		p.operacao[op] = lista
	}
	return p
}

// Executa roda, em ordem, as etapas registradas para a operação op.
func (p *Pipeline[T]) Executa(op string, ctx T) error {
	etapas, ok := p.operacao[op]
	if !ok {
		return fmt.Errorf("%s: operação %q não registrada", p.nome, op)
	}
	for _, e := range etapas {
		if ctx.Concluido() {
			break
		}
		if err := e.fn(ctx); err != nil {
			return err
		}
	}
	return nil
}

// Operacoes lista as operações registradas e a ordem das etapas (útil para depuração
// e testes).
func (p *Pipeline[T]) Operacoes() map[string][]string {
	out := map[string][]string{}
	for op, etapas := range p.operacao {
		for _, e := range etapas {
			out[op] = append(out[op], e.nome)
		}
	}
	return out
}
