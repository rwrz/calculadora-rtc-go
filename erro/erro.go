// SPDX-License-Identifier: MIT
// Origem: rr src/main/java/br/gov/serpro/rtc/api/exceptionhandler/ProblemType.java@1.7.3

// Package erro é o erro público da biblioteca: o que a calculadora oficial devolveria, com código, título,
// detalhe e o HTTP equivalente. Toda falha pública é um *Erro, pego com errors.As. O catálogo chega na F3.
package erro

import "strings"

// Erro é uma falha da calculadora.
type Erro struct {
	Codigo   string  // "REG-002", "CAL-999", "VAL-001", "VSN-014"; "" nas entradas do catálogo sem código
	Problema string  // slug do ProblemType ("ncm-nao-encontrada")
	Titulo   string  // título do Problem
	Detalhe  string  // mensagem formatada como no Java
	Ponteiro string  // JSON Pointer do campo ("#/itens/0/ncm")
	Status   int     // HTTP que o Java devolveria (422, 404, 400, 500)
	Estado   string  // estadoItem na observabilidade
	Campos   []Campo // Bean Validation
	Lista    []*Erro // erro global com errors[]
	causa    error
}

// Campo é uma violação de Bean Validation: o campo, a regra e a mensagem do Hibernate Validator.
type Campo struct {
	Nome, Regra, Mensagem string
}

// Sistema é o ERRO_SISTEMA do ProblemType: o 500 de uma exceção não prevista (o catch (Exception) do Java).
// O detalhe do Java vem com o catálogo, na F3.
func Sistema(causa error) *Erro {
	return &Erro{Titulo: "Erro de sistema não previsto", Problema: "erro-de-sistema-nao-previsto", Status: 500,
		Estado: "FALHA_TECNICA", causa: causa}
}

func (e *Erro) Error() string {
	var b strings.Builder
	if e.Codigo != "" {
		b.WriteString(e.Codigo)
		b.WriteString(": ")
	}
	b.WriteString(e.Titulo)
	if e.Detalhe != "" {
		b.WriteString(": ")
		b.WriteString(e.Detalhe)
	}
	if e.causa != nil {
		b.WriteString(" (")
		b.WriteString(e.causa.Error())
		b.WriteString(")")
	}
	return b.String()
}

// Unwrap devolve a causa interna, quando houver.
func (e *Erro) Unwrap() error { return e.causa }
