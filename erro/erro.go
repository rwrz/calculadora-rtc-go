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
	tipo1    Tipo // a entrada do catálogo mais um (zero: nenhuma)
}

// Campo é uma violação de Bean Validation: o campo, a regra e a mensagem do Hibernate Validator.
type Campo struct {
	Nome, Regra, Mensagem string
}

// Sistema é o ERRO_SISTEMA do ProblemType: o 500 de uma exceção não prevista (o catch (Exception) do Java).
// O detalhe é a mensagem da causa, como o getMessage() do Java quando o porte a conhece.
func Sistema(causa error) *Erro {
	e := Novo(ErroSistema, mensagemDe(causa))
	e.causa = causa
	return e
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
	if e.causa != nil && e.causa.Error() != e.Detalhe {
		b.WriteString(" (")
		b.WriteString(e.causa.Error())
		b.WriteString(")")
	}
	return b.String()
}

// Unwrap devolve a causa interna, quando houver.
func (e *Erro) Unwrap() error { return e.causa }

func mensagemDe(causa error) string {
	if causa == nil {
		return ""
	}
	return causa.Error()
}

// Campos é o 400 da Bean Validation ("Campos inválidos."): o handler do Java põe o título fixo e deixa o tipo do
// ProblemType.from, que para a MethodArgumentNotValidException é o erro de sistema (defeito 2 da §1.13). O detalhe
// junta as violações na ordem dada; no Java a ordem não é fixa.
func CamposInvalidos(cs []Campo) *Erro {
	e := Novo(ErroSistema, "")
	e.Titulo, e.Status, e.Estado, e.Campos = "Campos inválidos.", 400, "", cs
	var b strings.Builder
	b.WriteString("Um ou mais campos são inválidos - ")
	for _, c := range cs {
		b.WriteString("[" + c.Nome + ": " + c.Mensagem + "] ")
	}
	e.Detalhe = b.String()
	return e
}

// Leitura é o 400 do JSON que o Jackson não leu (HttpMessageNotReadableException): tipo de erro de sistema, com a
// mensagem do leitor. O texto do Jackson não é reproduzido.
func Leitura(causa error) *Erro {
	e := Sistema(causa)
	e.Status, e.Estado = 400, ""
	return e
}
