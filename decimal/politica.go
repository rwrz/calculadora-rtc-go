// SPDX-License-Identifier: MIT
// Origem: rr src/main/java/br/gov/serpro/rtc/shared/util/ArredondamentoUtils.java@1.7.3
// Origem: sn src/main/java/br/gov/serpro/rtc/shared/util/ArredondamentoUtils.java@1.0.2

package decimal

import "sort"

// Parâmetros da política (ADR003). Alterá-los é mudar a política da Receita.
const (
	EscalaValorFiscal              = 2
	EscalaAliquotaMin              = 2
	EscalaAliquotaMax              = 4
	DigitosContextoDivisao         = 34
	DigitosInteirosAliquotaEntrada = 3
	CasasAliquotaEntrada           = 34
	DigitosInteirosValorEntrada    = 13
	escalaQuantidade               = 4
)

// Cem é o 100 das conversões entre percentual e fração.
var Cem = DeInt(100)

// ValorFiscal é o arredondarValorFiscal: 2 casas, HALF_EVEN, uma vez, no cálculo.
func ValorFiscal(x Decimal) Decimal { return x.Arredondar(EscalaValorFiscal, MeioPar) }

// AliquotaPublicada é o arredondarAliquotaPublicada: 4 casas, HALF_EVEN.
func AliquotaPublicada(x Decimal) Decimal { return x.Arredondar(EscalaAliquotaMax, MeioPar) }

// ArredondarAliquota é o arredondarAliquota(aliquota, casas): nulo entra, nulo sai; casas nulo = sem mudança.
func ArredondarAliquota(x *Decimal, casas *int32) *Decimal {
	if x == nil || casas == nil {
		return x
	}
	r := x.Arredondar(*casas, MeioPar)
	return &r
}

// PercentualParaFracao é o percentualParaFracao (movePointLeft(2)), exato.
func PercentualParaFracao(x Decimal) Decimal { return x.MoverVirgula(-2) }

// FracaoParaPercentual é o fracaoParaPercentual (movePointRight(2)), exato.
func FracaoParaPercentual(x Decimal) Decimal { return x.MoverVirgula(2) }

// Totalizar é o totalizar: soma exata a partir de BigDecimal.ZERO.
func Totalizar(xs ...Decimal) Decimal {
	t := Decimal{}
	for _, x := range xs {
		t = t.Somar(x)
	}
	return t
}

// Ratear é o ratearValorFiscal: o total (soma exata arredondada uma vez) repartido em parcelas truncadas no
// centavo; os centavos que faltam vão às parcelas de maior resto, e o empate fica com a de menor posição.
func Ratear(exatas []Decimal) []Decimal {
	total := ValorFiscal(Totalizar(exatas...))
	parcelas := make([]Decimal, len(exatas))
	restos := make([]Decimal, len(exatas))
	ordem := make([]int, len(exatas))
	distribuido := Decimal{}
	for i, e := range exatas {
		t := e.Arredondar(EscalaValorFiscal, Baixo)
		parcelas[i] = t
		restos[i] = e.Subtrair(t)
		ordem[i] = i
		distribuido = distribuido.Somar(t)
	}
	sort.SliceStable(ordem, func(a, b int) bool { return restos[ordem[a]].Comparar(restos[ordem[b]]) > 0 })
	centavo := DeInt(1).MoverVirgula(-EscalaValorFiscal)
	faltam, _ := total.Subtrair(distribuido).MoverVirgula(EscalaValorFiscal).Int64Exato()
	for k := int64(0); k < faltam; k++ {
		p := ordem[k%int64(len(ordem))]
		parcelas[p] = parcelas[p].Somar(centavo)
	}
	return parcelas
}
