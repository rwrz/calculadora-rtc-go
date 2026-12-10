// SPDX-License-Identifier: MIT

package rtc_test

import (
	"fmt"

	rtc "github.com/rwrz/calculadora-rtc-go"
	"github.com/rwrz/calculadora-rtc-go/decimal"
	"github.com/rwrz/calculadora-rtc-go/regular"
)

// O caso T1 do teste de arredondamento da Receita: um item de R$ 25,00 numa NF-e de São Paulo em 2026.
func ExampleRegular_Calcular() {
	dh, _ := regular.NovaDataHora("2026-10-20T10:00:00-03:00")
	op := regular.Operacao{
		ID: rtc.P("arred-rg01"), Versao: rtc.P("0.0.1"), DhFatoGerador: &dh,
		Municipio: rtc.P[int64](3550308), UF: rtc.P("SP"), TpDoc: rtc.P[int64](55),
		Itens: []regular.Item{{
			Numero: rtc.P[int64](1), CST: rtc.P("000"), CClassTrib: rtc.P("000001"),
			BaseCalculo: rtc.P(decimal.DeTextoOuPanico("25.0")), NCM: rtc.P("84713012"),
		}},
	}
	roc, avisos, err := rtc.Padrao().Regular().Calcular(op)
	if err != nil {
		fmt.Println(err)
		return
	}
	g := roc.Objetos[0].TribCalc.IBSCBS.GIBSCBS
	fmt.Println("CBS", decimal.Decimal(*g.GCBS.VCBS), "IBS", decimal.Decimal(*g.VIBS), "avisos", avisos)
	// Output: CBS 0.22 IBS 0.02 avisos []
}

// A rota 7 dos dados abertos: o que a classificação tributária 000001 diz numa data.
func ExampleConsulta_ClassificacaoCbsIbs() {
	c, err := rtc.Padrao().Consulta().ClassificacaoCbsIbs("000001", "2026-10-20")
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(c.Codigo, c.TipoAliquota, len(c.TiposDfeClassificacao) > 0)
	// Output: 000001 Padrão true
}
