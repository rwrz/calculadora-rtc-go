// SPDX-License-Identifier: MIT

package erro

import (
	"errors"
	"testing"
)

func TestErro(t *testing.T) {
	causa := errors.New("nil pointer")
	e := Sistema(causa)
	if e.Status != 500 || e.Problema != "erro-de-sistema-nao-previsto" || !errors.Is(e, causa) {
		t.Fatalf("%+v", e)
	}
	if got := e.Error(); got != "Erro de sistema não previsto (nil pointer)" {
		t.Fatalf("%q", got)
	}
	e2 := &Erro{Codigo: "REG-002", Titulo: "UF não encontrada", Detalhe: "UF XX"}
	if got := e2.Error(); got != "REG-002: UF não encontrada: UF XX" {
		t.Fatalf("%q", got)
	}
	var alvo *Erro
	if !errors.As(error(e2), &alvo) || alvo.Unwrap() != nil {
		t.Fatal("errors.As")
	}
}
