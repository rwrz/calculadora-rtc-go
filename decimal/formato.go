// SPDX-License-Identifier: MIT
// Origem: rr src/main/java/br/gov/serpro/rtc/shared/util/ArredondamentoUtils.java@1.7.3
// Origem: rr src/main/java/br/gov/serpro/rtc/domain/service/MemoriaCalculoService.java@1.7.3
// Origem: rr src/main/java/br/gov/serpro/rtc/domain/service/calculotributo/AvaliadorExpressaoAritmetica.java@1.7.3

package decimal

import (
	"strconv"
	"strings"
)

// FormatarMoeda é o formatarMoeda: exatamente 2 casas, HALF_EVEN, sem notação científica.
func FormatarMoeda(x Decimal) string { return ValorFiscal(x).Simples() }

// FormatarAliquota é o formatarAliquota: 4 casas HALF_EVEN, sem zeros à direita, no mínimo 2 casas.
func FormatarAliquota(x Decimal) string {
	s := AliquotaPublicada(x).TirarZeros()
	if s.Escala() < EscalaAliquotaMin {
		s = s.Arredondar(EscalaAliquotaMin, MeioPar)
	}
	return s.Simples()
}

// FormatarQuantidade é o formatarQuantidade: inteiro quando possível, senão 4 casas HALF_EVEN.
func FormatarQuantidade(x Decimal) string {
	if x.TirarZeros().Escala() <= 0 {
		return x.TextoInteiro()
	}
	return x.Arredondar(escalaQuantidade, MeioPar).Simples()
}

// PtBR é o DecimalFormat("#,##0.00" ou "#,##0.00##", pt-BR) com HALF_EVEN da memória de cálculo: milhar com
// ponto, vírgula decimal, de 2 a casasMax casas.
func PtBR(x Decimal, casasMax int32) string {
	r := x.Arredondar(casasMax, MeioPar)
	if r.Sinal() != 0 {
		r = r.TirarZeros()
		if r.Escala() < 2 {
			r = r.Arredondar(2, MeioPar)
		}
	} else {
		r = Decimal{}.Arredondar(2, MeioPar)
	}
	txt := r.Abs().Simples()
	inteira, frac, _ := strings.Cut(txt, ".")
	var b strings.Builder
	if x.Sinal() < 0 {
		b.WriteByte('-')
	}
	for i, c := range inteira {
		if i > 0 && (len(inteira)-i)%3 == 0 {
			b.WriteByte('.')
		}
		b.WriteRune(c)
	}
	b.WriteByte(',')
	b.WriteString(frac)
	return b.String()
}

// LiteralJexl é o valor que um literal numérico de uma expressão vira no JEXL: inteiro vira Integer/Long/BigInteger
// (texto igual) e literal com ponto vira Double, que o avaliador passa por Double.toString antes do new BigDecimal.
func LiteralJexl(s string) (Decimal, error) {
	if !strings.ContainsAny(s, ".eE") {
		return DeTexto(s)
	}
	f, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return Decimal{}, ErrTexto
	}
	return DeTexto(doubleToString(f))
}

// doubleToString é o Double.toString do JDK 19+ (o mais curto que volta ao mesmo double): notação simples entre
// 10^-3 e 10^7, científica fora disso, sempre com ao menos uma casa ("100.0", "1.0E-4").
func doubleToString(f float64) string {
	if f == 0 {
		return "0.0"
	}
	neg := f < 0
	if neg {
		f = -f
	}
	e := strconv.FormatFloat(f, 'e', -1, 64) // d.ddde±xx
	mant, expTxt, _ := strings.Cut(e, "e")
	exp, _ := strconv.Atoi(expTxt)
	digs := strings.Replace(mant, ".", "", 1)
	var b strings.Builder
	if neg {
		b.WriteByte('-')
	}
	if f >= 1e-3 && f < 1e7 {
		if exp >= 0 {
			if len(digs) <= exp+1 {
				b.WriteString(digs + strings.Repeat("0", exp+1-len(digs)) + ".0")
			} else {
				b.WriteString(digs[:exp+1] + "." + digs[exp+1:])
			}
		} else {
			b.WriteString("0." + strings.Repeat("0", -exp-1) + digs)
		}
		return b.String()
	}
	b.WriteString(digs[:1] + ".")
	if len(digs) > 1 {
		b.WriteString(digs[1:])
	} else {
		b.WriteByte('0')
	}
	b.WriteString("E" + strconv.Itoa(exp))
	return b.String()
}
