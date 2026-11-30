package web

import (
	"encoding/json"
	"errors"
	"io"
	"net/mail"
	"reflect"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/fabriciogl/hexagoon-postgres/go/internal/erros"
)

// Validavel é implementado pelos models de entrada (o papel do Pydantic).
type Validavel interface {
	Valida() error
}

// LeJSON decodifica o corpo da requisição em v e, se v implementar Validavel, valida.
// Erros viram 422 no mesmo formato do FastAPI ({"detail": [{loc, msg, type}]}).
func (r *Requisicao) LeJSON(v any) error {
	err := json.NewDecoder(r.HTTP.Body).Decode(v)
	var tipo *json.UnmarshalTypeError
	switch {
	case errors.Is(err, io.EOF):
		return erros.Validacao(erros.DetalheValidacao{Loc: []any{"body"}, Msg: "field required", Type: "value_error.missing"})
	case errors.As(err, &tipo):
		return erros.CampoInvalido(tipo.Field, "tipo inválido, esperado "+tipo.Type.String(), "type_error")
	case err != nil:
		return erros.Validacao(erros.DetalheValidacao{Loc: []any{"body"}, Msg: err.Error(), Type: "value_error.jsondecode"})
	}
	if val, ok := v.(Validavel); ok {
		return val.Valida()
	}
	return nil
}

// PathInt lê um parâmetro de rota inteiro (equivalente a `_id: int` no FastAPI).
func (r *Requisicao) PathInt(nome string) (int32, error) {
	v, err := strconv.ParseInt(chi.URLParam(r.HTTP, nome), 10, 32)
	if err != nil {
		return 0, erros.Validacao(erros.DetalheValidacao{
			Loc: []any{"path", nome}, Msg: "value is not a valid integer", Type: "type_error.integer",
		})
	}
	return int32(v), nil
}

// ValidaEmail equivale ao EmailStr do Pydantic. nil é aceito (campo opcional).
func ValidaEmail(campo string, v *string) error {
	if v == nil {
		return nil
	}
	end, err := mail.ParseAddress(*v)
	if err != nil || end.Address != *v {
		return erros.CampoInvalido(campo, "value is not a valid email address", "value_error.email")
	}
	return nil
}

// Campo é um par nome/valor para Obrigatorios. Valor deve ser um ponteiro
// (*string, *int32, ...); nil significa "não informado".
type Campo struct {
	Nome  string
	Valor any
}

// Obrigatorios devolve 422 listando os campos nil (equivalente a "field required").
func Obrigatorios(campos ...Campo) error {
	var det []erros.DetalheValidacao
	for _, c := range campos {
		if c.Valor == nil || reflect.ValueOf(c.Valor).IsNil() {
			det = append(det, erros.DetalheValidacao{Loc: []any{"body", c.Nome}, Msg: "field required", Type: "value_error.missing"})
		}
	}
	if len(det) > 0 {
		return erros.Validacao(det...)
	}
	return nil
}

// DataHora serializa datas como o Pydantic serializa um datetime sem fuso
// (as colunas são TIMESTAMP sem time zone): "2006-01-02T15:04:05.999999".
type DataHora time.Time

func (d DataHora) MarshalJSON() ([]byte, error) {
	return json.Marshal(time.Time(d).Format("2006-01-02T15:04:05.999999"))
}

// NovaDataHora converte um *time.Time vindo do banco (nil vira data zero).
func NovaDataHora(t *time.Time) DataHora {
	if t == nil {
		return DataHora{}
	}
	return DataHora(*t)
}

// Texto desreferencia um *string vindo do banco.
func Texto(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

// ComID adapta um endpoint que recebe o parâmetro de rota {id}.
func ComID(fn func(rq *Requisicao, id int32) error) func(*Requisicao) error {
	return func(rq *Requisicao) error {
		id, err := rq.PathInt("id")
		if err != nil {
			return err
		}
		return fn(rq, id)
	}
}
