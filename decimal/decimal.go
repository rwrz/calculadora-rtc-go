// SPDX-License-Identifier: MIT
// Origem: rr src/main/java/br/gov/serpro/rtc/shared/util/ArredondamentoUtils.java@1.7.3
// Origem: sn src/main/java/br/gov/serpro/rtc/shared/util/ArredondamentoUtils.java@1.0.2

// Package decimal é o número da calculadora: o java.math.BigDecimal que a Receita usa, com a mesma escala, o
// mesmo texto e o mesmo arredondamento (HALF_EVEN, ADR003). É o único pacote do módulo que importa o apd.
package decimal

import (
	"errors"
	"strings"

	"github.com/cockroachdb/apd/v3"
)

// Decimal é imutável. O valor zero vale 0 com escala 0.
type Decimal struct{ p *apd.Decimal }

// Modo de arredondamento do setScale.
type Modo int

const (
	// MeioPar é o RoundingMode.HALF_EVEN, o único modo da política (ABNT NBR 5891).
	MeioPar Modo = iota
	// Baixo é o RoundingMode.DOWN, usado só no rateio (truncar no centavo).
	Baixo
)

// LimiteTexto é o maior texto numérico aceito (o limite de 1.000 caracteres do Jackson).
const LimiteTexto = 1000

// limiteEscala evita contas gigantes: o Java aceita qualquer int, mas nenhuma regra da calculadora passa de
// algumas dezenas de casas, e a validação de dígitos recusa antes qualquer número com escala maior.
const limiteEscala = 10000

// ErrTexto é o erro de DeTexto: o texto não é um número que o new BigDecimal(String) aceitaria.
var ErrTexto = errors.New("decimal: texto não é um número")

// ErrDivisaoPorZero é o ArithmeticException("Division by zero"/"Division undefined") do Java.
var ErrDivisaoPorZero = errors.New("decimal: divisão por zero")

var (
	exato     = apd.BaseContext                   // precisão 0: soma, subtração e multiplicação exatas
	contextoQ = apd.BaseContext.WithPrecision(34) // CONTEXTO_DIVISAO: 34 dígitos significativos
	zeroApd   = apd.New(0, 0)
	dezApd    = apd.NewBigInt(10)
)

func init() {
	contextoQ.Rounding = apd.RoundHalfEven
}

func (a Decimal) v() *apd.Decimal {
	if a.p == nil {
		return zeroApd
	}
	return a.p
}

// novo normaliza o sinal (o Java não tem zero negativo) e embrulha.
func novo(d *apd.Decimal) Decimal {
	if d.IsZero() {
		d.Negative = false
	}
	return Decimal{p: d}
}

// DeTexto é o new BigDecimal(String): sinal opcional, dígitos com ponto opcional e expoente opcional.
func DeTexto(s string) (Decimal, error) {
	if len(s) == 0 || len(s) > LimiteTexto {
		return Decimal{}, ErrTexto
	}
	i := 0
	neg := false
	if s[0] == '+' || s[0] == '-' {
		neg = s[0] == '-'
		i++
	}
	var coef strings.Builder
	escala := int64(0)
	digitos, ponto := 0, false
	for ; i < len(s); i++ {
		c := s[i]
		switch {
		case c >= '0' && c <= '9':
			coef.WriteByte(c)
			digitos++
			if ponto {
				escala++
			}
		case c == '.' && !ponto:
			ponto = true
		default:
			goto expoente
		}
	}
expoente:
	if digitos == 0 {
		return Decimal{}, ErrTexto
	}
	if i < len(s) {
		if s[i] != 'e' && s[i] != 'E' {
			return Decimal{}, ErrTexto
		}
		i++
		if i == len(s) {
			return Decimal{}, ErrTexto
		}
		eneg := false
		if s[i] == '+' || s[i] == '-' {
			eneg = s[i] == '-'
			i++
		}
		if i == len(s) {
			return Decimal{}, ErrTexto
		}
		e := int64(0)
		for ; i < len(s); i++ {
			c := s[i]
			if c < '0' || c > '9' {
				return Decimal{}, ErrTexto
			}
			e = e*10 + int64(c-'0')
			if e > limiteEscala*2 {
				return Decimal{}, ErrTexto
			}
		}
		if eneg {
			e = -e
		}
		escala -= e
	}
	if escala > limiteEscala || escala < -limiteEscala {
		return Decimal{}, ErrTexto
	}
	var b apd.BigInt
	if _, ok := b.SetString(coef.String(), 10); !ok {
		return Decimal{}, ErrTexto
	}
	d := apd.NewWithBigInt(&b, int32(-escala))
	d.Negative = neg
	return novo(d), nil
}

// DeTextoOuPanico é para constantes do próprio código; nunca para entrada.
func DeTextoOuPanico(s string) Decimal {
	d, err := DeTexto(s)
	if err != nil {
		panic("decimal: constante inválida " + s)
	}
	return d
}

// DeInt é o BigDecimal.valueOf(long).
func DeInt(n int64) Decimal { return novo(apd.New(n, 0)) }

// DeEscalado é o BigDecimal.valueOf(unscaled, scale).
func DeEscalado(n int64, escala int32) Decimal { return novo(apd.New(n, -escala)) }

// Somar é o add: exato, escala = a maior das duas.
func (a Decimal) Somar(b Decimal) Decimal {
	d := new(apd.Decimal)
	mustExato(exato.Add(d, a.v(), b.v()))
	return novo(d)
}

// Subtrair é o subtract: exato.
func (a Decimal) Subtrair(b Decimal) Decimal {
	d := new(apd.Decimal)
	mustExato(exato.Sub(d, a.v(), b.v()))
	return novo(d)
}

// Multiplicar é o multiply: exato, escala = soma das escalas.
func (a Decimal) Multiplicar(b Decimal) Decimal {
	d := new(apd.Decimal)
	mustExato(exato.Mul(d, a.v(), b.v()))
	return novo(d)
}

// Negar é o negate.
func (a Decimal) Negar() Decimal {
	d := new(apd.Decimal).Neg(a.v())
	return novo(d)
}

// Abs é o abs.
func (a Decimal) Abs() Decimal {
	d := new(apd.Decimal).Abs(a.v())
	return novo(d)
}

func mustExato(_ apd.Condition, err error) {
	if err != nil {
		panic("decimal: operação exata falhou: " + err.Error())
	}
}

// Dividir é o divide(divisor, CONTEXTO_DIVISAO): 34 dígitos significativos, HALF_EVEN. Quando o quociente é
// exato, volta à escala preferida (escala do dividendo − escala do divisor), como o Java.
func (a Decimal) Dividir(b Decimal) (Decimal, error) {
	if b.Sinal() == 0 {
		return Decimal{}, ErrDivisaoPorZero
	}
	preferida := int64(a.Escala()) - int64(b.Escala())
	if a.Sinal() == 0 {
		return zeroComEscala(preferida), nil
	}
	d := new(apd.Decimal)
	cond, err := contextoQ.Quo(d, a.v(), b.v())
	if err != nil {
		return Decimal{}, err
	}
	if !cond.Inexact() {
		d = tirarZerosAte(d, preferida)
	}
	return novo(d), nil
}

func zeroComEscala(escala int64) Decimal {
	if escala > limiteEscala {
		escala = limiteEscala
	}
	if escala < -limiteEscala {
		escala = -limiteEscala
	}
	return novo(apd.New(0, int32(-escala)))
}

// tirarZerosAte tira zeros à direita enquanto a escala for maior que a preferida (createAndStripZerosToMatchScale).
func tirarZerosAte(d *apd.Decimal, preferida int64) *apd.Decimal {
	var q, r apd.BigInt
	for int64(-d.Exponent) > preferida {
		q.QuoRem(&d.Coeff, dezApd, &r)
		if r.Sign() != 0 {
			break
		}
		d.Coeff.Set(&q)
		d.Exponent++
	}
	return d
}

// MoverVirgula é o movePointRight(n) (n > 0) ou movePointLeft(−n) (n < 0). A escala nunca fica negativa,
// inclusive com n = 0 (o JDK 25 não tem atalho para n = 0).
func (a Decimal) MoverVirgula(n int32) Decimal {
	d := new(apd.Decimal).Set(a.v())
	d.Exponent += n
	if d.Exponent > 0 {
		return Decimal{p: d}.Arredondar(0, MeioPar)
	}
	return novo(d)
}

// Arredondar é o setScale(escala, modo).
func (a Decimal) Arredondar(escala int32, m Modo) Decimal {
	x := a.v()
	diff := int64(-escala) - int64(x.Exponent) // casas a cortar (>0) ou a acrescentar (<0)
	d := new(apd.Decimal)
	d.Negative = x.Negative
	d.Exponent = -escala
	switch {
	case diff <= 0:
		var p apd.BigInt
		p.Exp(dezApd, apd.NewBigInt(-diff), nil)
		d.Coeff.Mul(&x.Coeff, &p)
	default:
		var p, q, r apd.BigInt
		p.Exp(dezApd, apd.NewBigInt(diff), nil)
		q.QuoRem(&x.Coeff, &p, &r)
		if m == MeioPar && r.Sign() != 0 {
			var dobro apd.BigInt
			dobro.Add(&r, &r)
			c := dobro.Cmp(&p)
			if c > 0 || (c == 0 && q.Bit(0) == 1) {
				q.Add(&q, apd.NewBigInt(1))
			}
		}
		d.Coeff.Set(&q)
	}
	return novo(d)
}

// TirarZeros é o stripTrailingZeros; o zero vira 0 com escala 0.
func (a Decimal) TirarZeros() Decimal {
	if a.Sinal() == 0 {
		return Decimal{}
	}
	d := new(apd.Decimal).Set(a.v())
	return novo(tirarZerosAte(d, -limiteEscala*4))
}

// Comparar é o compareTo: −1, 0 ou 1, sem olhar a escala.
func (a Decimal) Comparar(b Decimal) int { return a.v().Cmp(b.v()) }

// Igual é o equals do Java: mesmo valor e mesma escala.
func (a Decimal) Igual(b Decimal) bool { return a.Comparar(b) == 0 && a.Escala() == b.Escala() }

// Sinal é o signum.
func (a Decimal) Sinal() int { return a.v().Sign() }

// Escala é o scale.
func (a Decimal) Escala() int32 { return -a.v().Exponent }

// Precisao é o precision: dígitos do valor sem escala (o zero tem 1).
func (a Decimal) Precisao() int { return int(a.v().NumDigits()) }

// Inteiro devolve o valor sem escala e a escala (unscaledValue, scale) como texto do inteiro.
func (a Decimal) coeficiente() string {
	s := a.v().Coeff.String()
	return s
}

// String é o BigDecimal.toString: notação científica quando a escala é negativa ou o expoente ajustado é menor
// que −6 (por exemplo "0E-7" e "1.0E+3").
func (a Decimal) String() string {
	coef := a.coeficiente()
	escala := int64(a.Escala())
	var b strings.Builder
	if a.Sinal() < 0 {
		b.WriteByte('-')
	}
	if escala == 0 {
		b.WriteString(coef)
		return b.String()
	}
	ajustado := -escala + int64(len(coef)-1)
	if escala > 0 && ajustado >= -6 {
		pos := len(coef) - int(escala)
		if pos > 0 {
			b.WriteString(coef[:pos])
			b.WriteByte('.')
			b.WriteString(coef[pos:])
		} else {
			b.WriteString("0.")
			b.WriteString(strings.Repeat("0", -pos))
			b.WriteString(coef)
		}
		return b.String()
	}
	b.WriteByte(coef[0])
	if len(coef) > 1 {
		b.WriteByte('.')
		b.WriteString(coef[1:])
	}
	b.WriteByte('E')
	if ajustado >= 0 {
		b.WriteByte('+')
	}
	b.WriteString(itoa(ajustado))
	return b.String()
}

// Simples é o toPlainString.
func (a Decimal) Simples() string {
	coef := a.coeficiente()
	escala := int(a.Escala())
	var b strings.Builder
	if a.Sinal() < 0 {
		b.WriteByte('-')
	}
	switch {
	case escala == 0:
		b.WriteString(coef)
	case escala < 0:
		if a.Sinal() == 0 {
			return "0"
		}
		b.WriteString(coef)
		b.WriteString(strings.Repeat("0", -escala))
	default:
		pos := len(coef) - escala
		if pos > 0 {
			b.WriteString(coef[:pos])
			b.WriteByte('.')
			b.WriteString(coef[pos:])
		} else {
			b.WriteString("0.")
			b.WriteString(strings.Repeat("0", -pos))
			b.WriteString(coef)
		}
	}
	return b.String()
}

// TextoInteiro é o toBigInteger().toString(): corta a parte fracionária (em direção ao zero).
func (a Decimal) TextoInteiro() string {
	return a.Arredondar(0, Baixo).Simples()
}

// Int64Exato é o intValueExact/longValueExact; ok falso se houver fração ou não couber.
func (a Decimal) Int64Exato() (int64, bool) {
	r := a.Arredondar(0, Baixo)
	if r.Comparar(a) != 0 {
		return 0, false
	}
	n, err := r.v().Int64()
	if err != nil {
		return 0, false
	}
	return n, true
}

func itoa(n int64) string {
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	var buf [20]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	if neg {
		i--
		buf[i] = '-'
	}
	return string(buf[i:])
}
