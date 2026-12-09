// SPDX-License-Identifier: MIT
// Origem: rr src/main/java/br/gov/serpro/rtc/config/serializer/BigDecimalTDec1302Serializer.java@1.7.3
// Origem: rr src/main/java/br/gov/serpro/rtc/config/serializer/BigDecimalTDec0302_04Serializer.java@1.7.3
// Origem: rr src/main/java/br/gov/serpro/rtc/config/serializer/BigDecimalTDec1104OpRTCSerializer.java@1.7.3
// Origem: sn src/main/java/br/gov/serpro/rtc/api/aliquotasimples/serializer/BigDecimalTextoIntegralSerializer.java@1.0.2

package decimal

import (
	"bytes"
	"errors"
	"strconv"
)

// ErrNegativo é a IllegalArgumentException dos serializadores TDec: no Java, um 500.
var ErrNegativo = errors.New("decimal: números negativos não são permitidos")

// Moeda é o TDec1302: texto com exatamente 2 casas.
type Moeda Decimal

// Aliquota é o TDec_0302_04: texto com 2 a 4 casas.
type Aliquota Decimal

// Quantidade é o TDec_1104OpRTC: inteiro ou 4 casas.
type Quantidade Decimal

// Numero é o BigDecimal sem serializador próprio: número JSON com o toString do Java.
type Numero Decimal

// TextoIntegral é o BigDecimalTextoIntegralSerializer do Simples: texto com o toPlainString, sem arredondar.
type TextoIntegral Decimal

func texto(s string) []byte { return strconv.AppendQuote(nil, s) }

// MarshalJSON do TDec1302.
func (m Moeda) MarshalJSON() ([]byte, error) {
	if Decimal(m).Sinal() < 0 {
		return nil, ErrNegativo
	}
	return texto(FormatarMoeda(Decimal(m))), nil
}

// MarshalJSON do TDec_0302_04.
func (a Aliquota) MarshalJSON() ([]byte, error) {
	if Decimal(a).Sinal() < 0 {
		return nil, ErrNegativo
	}
	return texto(FormatarAliquota(Decimal(a))), nil
}

// MarshalJSON do TDec_1104OpRTC.
func (q Quantidade) MarshalJSON() ([]byte, error) {
	if Decimal(q).Sinal() < 0 {
		return nil, ErrNegativo
	}
	return texto(FormatarQuantidade(Decimal(q))), nil
}

// MarshalJSON do BigDecimal padrão do Jackson (toString).
func (n Numero) MarshalJSON() ([]byte, error) { return []byte(Decimal(n).String()), nil }

// MarshalJSON do TextoIntegral.
func (t TextoIntegral) MarshalJSON() ([]byte, error) { return texto(Decimal(t).Simples()), nil }

// MarshalJSON de um Decimal solto: o mesmo do Numero.
func (a Decimal) MarshalJSON() ([]byte, error) { return Numero(a).MarshalJSON() }

// UnmarshalJSON aceita número JSON ou texto com número, como o Jackson para BigDecimal; recusa acima de 1.000
// caracteres antes de qualquer conta.
func (a *Decimal) UnmarshalJSON(b []byte) error {
	b = bytes.TrimSpace(b)
	if len(b) >= 2 && b[0] == '"' {
		s, err := strconv.Unquote(string(b))
		if err != nil {
			return ErrTexto
		}
		b = []byte(s)
	}
	d, err := DeTexto(string(b))
	if err != nil {
		return err
	}
	*a = d
	return nil
}
