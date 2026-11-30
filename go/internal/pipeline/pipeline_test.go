package pipeline

import (
	"errors"
	"reflect"
	"testing"
)

type ctx struct {
	trilha  []string
	sucesso any
}

func (c *ctx) Concluido() bool { return c.sucesso != nil }

func passo(nome string) Etapa[*ctx] {
	return func(c *ctx) error { c.trilha = append(c.trilha, nome); return nil }
}

func TestOrdemEUsosMultiplos(t *testing.T) {
	p := Novo[*ctx]("teste").
		Registra(passo("c"), "create_999").
		Registra(passo("a"), "create_1", "update_2").
		Registra(passo("b"), "create_2", "update_1")

	c := &ctx{}
	if err := p.Executa("create", c); err != nil {
		t.Fatal(err)
	}
	if want := []string{"a", "b", "c"}; !reflect.DeepEqual(c.trilha, want) {
		t.Fatalf("create: %v, quer %v", c.trilha, want)
	}

	c = &ctx{}
	_ = p.Executa("update", c)
	if want := []string{"b", "a"}; !reflect.DeepEqual(c.trilha, want) {
		t.Fatalf("update: %v, quer %v", c.trilha, want)
	}
}

func TestParaQuandoConcluido(t *testing.T) {
	p := Novo[*ctx]("teste").
		Registra(func(c *ctx) error { c.sucesso = "ok"; return nil }, "find_1").
		Registra(passo("nunca"), "find_2")

	c := &ctx{}
	_ = p.Executa("find", c)
	if len(c.trilha) != 0 {
		t.Fatalf("etapa após sucesso foi executada: %v", c.trilha)
	}
}

func TestParaNoErro(t *testing.T) {
	falha := errors.New("falha")
	p := Novo[*ctx]("teste").
		Registra(func(*ctx) error { return falha }, "x_1").
		Registra(passo("nunca"), "x_2")

	c := &ctx{}
	if err := p.Executa("x", c); !errors.Is(err, falha) {
		t.Fatalf("err = %v", err)
	}
	if len(c.trilha) != 0 {
		t.Fatal("etapa após erro foi executada")
	}
}

func TestOperacaoNaoRegistrada(t *testing.T) {
	if err := Novo[*ctx]("teste").Executa("nada", &ctx{}); err == nil {
		t.Fatal("esperava erro")
	}
}

func TestUsoInvalidoEntraEmPanico(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("esperava pânico")
		}
	}()
	Novo[*ctx]("teste").Registra(passo("x"), "create")
}
