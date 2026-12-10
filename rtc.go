// SPDX-License-Identifier: MIT

// Package rtc é a calculadora oficial da Reforma Tributária do Consumo (CBS, IBS e IS) da Receita Federal,
// portada para Go: a mesma base, a mesma política de arredondamento e o mesmo JSON, conferidos contra o Java.
//
// Padrao().Regular().Calcular é o POST /regime-geral do regime regular e Padrao().Consulta().ClassificacaoCbsIbs, a
// rota 7 dos dados abertos; JSON dá o corpo igual ao do Jackson e Versao, as versões da calculadora e da base. O
// Simples Nacional, o pedágio, o XML e as outras consultas vêm nas versões seguintes.
package rtc

import (
	"fmt"
	"sync"

	"github.com/rwrz/calculadora-rtc-go/consulta"
	"github.com/rwrz/calculadora-rtc-go/erro"
	"github.com/rwrz/calculadora-rtc-go/internal/base"
	consultaint "github.com/rwrz/calculadora-rtc-go/internal/consulta"
	interno "github.com/rwrz/calculadora-rtc-go/internal/regular"
	"github.com/rwrz/calculadora-rtc-go/regular"
)

// Calculadora é a calculadora sobre a base embutida. É segura para uso concorrente.
type Calculadora struct {
	b *base.Base
}

var (
	padraoUma sync.Once
	padrao    *Calculadora
)

// Padrao devolve a calculadora com a base embutida, carregada uma vez. Entra em pânico só se o binário trouxer
// base corrompida (o CI impede).
func Padrao() *Calculadora {
	padraoUma.Do(func() {
		b, err := base.Carregar()
		if err != nil {
			panic("rtc: base embutida inválida: " + err.Error())
		}
		padrao = &Calculadora{b: b}
	})
	return padrao
}

// P devolve um ponteiro para v: ajuda a montar as entradas, que usam ponteiro onde o Java aceita nulo.
func P[T any](v T) *T { return &v }

// Regular é o regime regular (CBS, IBS e IS) da calculadora: o POST /calculadora/regime-geral.
type Regular struct {
	b *base.Base
}

// Regular devolve o regime regular sobre a base da calculadora.
func (c *Calculadora) Regular() *Regular { return &Regular{b: c.b} }

// Calcular é o POST /calculadora/regime-geral: o ROC que o Java devolveria com 200, e os avisos do cabeçalho
// x-warning-dados-simulados (zero ou um). Toda falha é um *erro.Erro com o status que o Java daria; um ROC que o
// Jackson não serializaria (número negativo num campo TDec) também é falha, um 500, como no Java.
func (r *Regular) Calcular(op regular.Operacao) (roc regular.ROC, avisos []regular.Aviso, err error) {
	defer func() {
		if p := recover(); p != nil {
			roc, avisos, err = regular.ROC{}, nil, erro.Sistema(fmt.Errorf("pânico: %v", p))
		}
	}()
	roc, avisos, e := interno.Calcular(r.b, op)
	if e != nil {
		return regular.ROC{}, nil, e
	}
	if _, errJSON := JSON(roc); errJSON != nil {
		return regular.ROC{}, nil, erro.Sistema(errJSON)
	}
	return roc, avisos, nil
}

// Consulta são as consultas de dados abertos da calculadora (GET /calculadora/dados-abertos/...).
type Consulta struct {
	b *base.Base
}

// Consulta devolve as consultas sobre a base da calculadora.
func (c *Calculadora) Consulta() *Consulta { return &Consulta{b: c.b} }

// ClassificacaoCbsIbs é a rota /classificacoes-tributarias/cbs-ibs/class-trib/{cClassTrib}?data=AAAA-MM-DD: a
// classificação de CBS e IBS vigente na data, com o tratamento, os percentuais de redução e os tipos de documento.
// Código sem classificação vigente dá o 404 REG-005; data fora do formato, o 400 do Spring.
func (q *Consulta) ClassificacaoCbsIbs(cClassTrib, data string) (consulta.ClassificacaoCbsIbs, error) {
	c, err := consultaint.ClassificacaoCbsIbs(q.b, cClassTrib, data)
	if err != nil {
		return consulta.ClassificacaoCbsIbs{}, err
	}
	return c, nil
}
