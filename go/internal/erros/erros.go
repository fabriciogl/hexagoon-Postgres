// Package erros reúne as exceções HTTP do projeto Python
// (api/v1/recursos/basic_exceptions e excecoes de cada domínio).
//
// Um *Erro carrega o status HTTP e a mensagem; a camada web o serializa como
// {"detail": "..."}, o mesmo formato do HTTPException do FastAPI.
package erros

import (
	"errors"
	"fmt"
	"net/http"
)

type Erro struct {
	Status int
	Detail any
}

func (e *Erro) Error() string { return fmt.Sprintf("%d: %v", e.Status, e.Detail) }

func Novo(status int, detail any) *Erro { return &Erro{Status: status, Detail: detail} }

// Como extrai um *Erro de err (inclusive embrulhado).
func Como(err error) (*Erro, bool) {
	var e *Erro
	ok := errors.As(err, &e)
	return e, ok
}

// --- sql_exceptions.py ---

// SQLFind equivale a SQLFindException (406).
func SQLFind(id any, classe string) *Erro {
	return Novo(http.StatusNotAcceptable, fmt.Sprintf("Objeto %s sob id %v não encontrado.", classe, id))
}

// SQLCreate equivale a SQLCreateException (406).
func SQLCreate() *Erro {
	return Novo(http.StatusNotAcceptable, "Não foi possível criar o objeto.")
}

// SQLDelete equivale a SQLDeleteException (422).
func SQLDelete(id any) *Erro {
	return Novo(http.StatusUnprocessableEntity, fmt.Sprintf("Erro ao deletar Objeto sob id %v.", id))
}

// --- exceções de regra de negócio (UsuarioCreateException, AsUsuarioRoleRegrasException...) ---

// Regra equivale às exceções 422 de regras de cada domínio.
func Regra(msg string) *Erro { return Novo(http.StatusUnprocessableEntity, msg) }

// --- token_exceptions.py / login_exceptions.py ---

func NaoAutorizado(msg string) *Erro { return Novo(http.StatusUnauthorized, msg) }

// --- validação de entrada (equivalente ao 422 do Pydantic) ---

type DetalheValidacao struct {
	Loc  []any  `json:"loc"`
	Msg  string `json:"msg"`
	Type string `json:"type"`
}

func Validacao(detalhes ...DetalheValidacao) *Erro {
	return Novo(http.StatusUnprocessableEntity, detalhes)
}

func CampoInvalido(campo, msg, tipo string) *Erro {
	return Validacao(DetalheValidacao{Loc: []any{"body", campo}, Msg: msg, Type: tipo})
}
