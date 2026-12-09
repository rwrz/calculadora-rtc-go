// SPDX-License-Identifier: MIT

package decimal

import (
	"strings"
	"testing"
)

// Casos do toString, toPlainString, stripTrailingZeros, movePoint e divide do BigDecimal (gabarito: JDK 25,
// conferido também em massa pela ferramentas/provadecimal).
func TestTextoComoOJava(t *testing.T) {
	casos := []struct{ entrada, toString, plain string }{
		{"0", "0", "0"},
		{"0.0000000", "0E-7", "0.0000000"},
		{"0.000001", "0.000001", "0.000001"},
		{"0.0000001", "1E-7", "0.0000001"},
		{"0.00000012", "1.2E-7", "0.00000012"},
		{"1E+3", "1E+3", "1000"},
		{"0E+3", "0E+3", "0"},
		{"-1.50", "-1.50", "-1.50"},
		{"+25.0", "25.0", "25.0"},
		{".5", "0.5", "0.5"},
		{"5.", "5", "5"},
		{"1.23E-2", "0.0123", "0.0123"},
		{"-0.00", "0.00", "0.00"},
		{"123.456e1", "1234.56", "1234.56"},
	}
	for _, c := range casos {
		x, err := DeTexto(c.entrada)
		if err != nil {
			t.Fatalf("%s: %v", c.entrada, err)
		}
		if x.String() != c.toString || x.Simples() != c.plain {
			t.Fatalf("%s: toString %s plain %s", c.entrada, x.String(), x.Simples())
		}
	}
	for _, ruim := range []string{"", "-", ".", "1e", "1e+", "1..2", "abc", "1,5", "Infinity", "NaN", "1e99999999", strings.Repeat("1", 1001), "1 "} {
		if _, err := DeTexto(ruim); err == nil {
			t.Fatalf("aceitou %q", ruim)
		}
	}
}

func TestDividirVoltaAEscalaPreferida(t *testing.T) {
	casos := [][3]string{
		{"1.00", "1", "1.00"},
		{"100", "0.5", "2.0E+2"},
		{"0.00", "3", "0.00"},
		{"25.00", "100", "0.25"},
		{"10", "4", "2.5"},
		{"2", "3", "0.6666666666666666666666666666666667"},
		{"-2", "3", "-0.6666666666666666666666666666666667"},
	}
	for _, c := range casos {
		q, err := d(c[0]).Dividir(d(c[1]))
		if err != nil || q.String() != c[2] {
			t.Fatalf("%s/%s: %s %v", c[0], c[1], q, err)
		}
	}
}

func TestMoverVirgulaEArredondar(t *testing.T) {
	igual(t, "0.0025", d("0.25").MoverVirgula(-2))
	igual(t, "2500", d("25").MoverVirgula(2))
	igual(t, "25", d("0.25").MoverVirgula(2))
	if x := d("1E+3").MoverVirgula(0); x.String() != "1000" {
		t.Fatalf("n=0 também tira a escala negativa (JDK 25): %s", x)
	}
	igual(t, "2.4", d("2.45").Arredondar(1, MeioPar))
	igual(t, "2.6", d("2.55").Arredondar(1, MeioPar))
	igual(t, "-2.6", d("-2.55").Arredondar(1, MeioPar))
	igual(t, "2.5", d("2.59").Arredondar(1, Baixo))
	igual(t, "-2.5", d("-2.59").Arredondar(1, Baixo))
	igual(t, "2.500", d("2.5").Arredondar(3, MeioPar))
	if x := d("1251").Arredondar(-1, MeioPar); x.String() != "1.25E+3" {
		t.Fatalf("escala negativa: %s", x)
	}
	if x := d("0.004").Arredondar(2, MeioPar); x.String() != "0.00" || x.Sinal() != 0 {
		t.Fatalf("zero: %s", x)
	}
	if x := d("-0.004").Arredondar(2, MeioPar); x.String() != "0.00" {
		t.Fatalf("sem zero negativo: %s", x)
	}
}

func TestTirarZerosPrecisaoEInteiro(t *testing.T) {
	igual(t, "0", d("0.000").TirarZeros())
	if x := d("100").TirarZeros(); x.String() != "1E+2" {
		t.Fatalf("%s", x)
	}
	if d("0").Precisao() != 1 || d("123.45").Precisao() != 5 {
		t.Fatal("precisão")
	}
	if d("-12.9").TextoInteiro() != "-12" {
		t.Fatal("toBigInteger")
	}
	if n, ok := d("3.00").Int64Exato(); !ok || n != 3 {
		t.Fatal("intValueExact")
	}
	if _, ok := d("3.01").Int64Exato(); ok {
		t.Fatal("intValueExact com fração")
	}
	if d("1.0").Igual(d("1.00")) || !d("1.0").Igual(d("1.0")) || d("1.0").Comparar(d("1.00")) != 0 {
		t.Fatal("equals × compareTo")
	}
	igual(t, "-3", DeInt(3).Negar())
}

func TestPtBRComoODecimalFormat(t *testing.T) {
	casos := []struct {
		v     string
		casas int32
		txt   string
	}{
		{"25.00", 2, "25,00"},
		{"0.90", 4, "0,90"},
		{"0", 4, "0,00"},
		{"1234567.891", 2, "1.234.567,89"},
		{"3.52490", 4, "3,5249"},
		{"0.125", 2, "0,12"},
		{"999.995", 2, "1.000,00"},
		{"100", 4, "100,00"},
		{"-1234.5", 2, "-1.234,50"},
	}
	for _, c := range casos {
		if g := PtBR(d(c.v), c.casas); g != c.txt {
			t.Fatalf("%s/%d: %s", c.v, c.casas, g)
		}
	}
}

func TestLiteralJexlPassaPeloDouble(t *testing.T) {
	casos := [][2]string{
		{"100", "100"}, {"0.10", "0.1"}, {"100.0", "100.0"}, {"0.0001", "0.00010"}, {"12345678.5", "12345678.5"},
		{"0.001", "0.001"}, {"1.0", "1.0"}, {"0.06", "0.06"},
	}
	for _, c := range casos {
		x, err := LiteralJexl(c[0])
		if err != nil || x.String() != d(c[1]).String() {
			t.Fatalf("%s: %s %v", c[0], x, err)
		}
	}
}

func FuzzDeTexto(f *testing.F) {
	for _, s := range []string{"0", "1.5", "-0.00", "1E+3", "0E-7", ".5", "9999999999999.99"} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		x, err := DeTexto(s)
		if err != nil {
			return
		}
		y, err := DeTexto(x.String())
		if err != nil || !x.Igual(y) {
			t.Fatalf("%q: toString %q não volta (%v)", s, x.String(), err)
		}
		if len(x.Simples()) > LimiteTexto {
			return
		}
		z, err := DeTexto(x.Simples())
		if err != nil || z.Comparar(x) != 0 {
			t.Fatalf("%q: plain %q muda o valor", s, x.Simples())
		}
	})
}
