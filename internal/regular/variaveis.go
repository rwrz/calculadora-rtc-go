// SPDX-License-Identifier: MIT
// Origem: rr src/main/java/br/gov/serpro/rtc/domain/service/calculotributo/CalculoCbsIbsService.java@1.7.3

package regular

import (
	"github.com/rwrz/calculadora-rtc-go/decimal"
	"github.com/rwrz/calculadora-rtc-go/erro"
	"github.com/rwrz/calculadora-rtc-go/internal/expressao"
)

// variavel é um entry(VariavelExpressao, BigDecimal) do Java.
type variavel struct {
	nome  string
	valor *decimal.Decimal
}

// variaveis monta o Map.ofEntries do Java: valor nulo vira ZERO (o entry() faz requireNonNullElse(v, ZERO)).
// Variável que não está no mapa fica sem valor, e a expressão que a usar falha, como no JEXL.
func variaveis(vs ...variavel) expressao.Variaveis {
	m := make(expressao.Variaveis, len(vs))
	for _, v := range vs {
		x := decimal.Decimal{}
		if v.valor != nil {
			x = *v.valor
		}
		m[v.nome] = &x
	}
	return m
}

// avaliar compila e avalia uma expressão da base. No Java toda falha do avaliador é RuntimeException (o
// ErroAvaliadorExpressaoAritmeticaException, CAL-008, existe mas ninguém o lança): erro de sistema, 500.
func avaliar(texto string, vars expressao.Variaveis) (decimal.Decimal, *erro.Erro) {
	e, err := expressao.Compilar(texto)
	if err != nil {
		return decimal.Decimal{}, erro.Sistema(err)
	}
	v, err := e.Avaliar(vars)
	if err != nil {
		return decimal.Decimal{}, erro.Sistema(err)
	}
	return v, nil
}
