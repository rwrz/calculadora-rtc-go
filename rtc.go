// SPDX-License-Identifier: MIT

// Package rtc é a calculadora oficial da Reforma Tributária do Consumo (CBS, IBS e IS) da Receita Federal,
// portada para Go: a mesma base, a mesma política de arredondamento e o mesmo JSON, conferidos contra o Java.
//
// Em desenvolvimento (F1): o cálculo ainda não é público. Hoje a biblioteca entrega a versão (Versao), o JSON
// igual ao do Jackson (JSON) e a base embutida carregada (Padrao).
package rtc

import (
	"sync"

	"github.com/rwrz/calculadora-rtc-go/internal/base"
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
