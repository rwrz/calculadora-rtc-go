// SPDX-License-Identifier: MIT
// Origem: rr src/test/java/br/gov/serpro/rtc/testesunitarios/shared/Teste_ArredondamentoUtils.java@1.7.3
// Origem: rr src/test/java/br/gov/serpro/rtc/config/serializer/BigDecimalTDec1104OpRTCSerializerTest.java@1.7.3

package decimal

import (
	"testing"
)

// d monta um BigDecimal de texto; o teste compara com o equals do Java (valor e escala), pelo toString.
func d(s string) Decimal { return DeTextoOuPanico(s) }

func igual(t *testing.T, esperado string, obtido Decimal) {
	t.Helper()
	if obtido.String() != d(esperado).String() {
		t.Fatalf("esperado %s, obtido %s", esperado, obtido.String())
	}
}

var cbsIntegral = d("1.6839379378389463610262954")

func TestJava_multiplicarESubtrair_saoExatos_semEscalaFixa(t *testing.T) {
	igual(t, "1.51554414405505172492366586", d("0.9").Multiplicar(cbsIntegral))
	igual(t, "0.90", DeInt(1).Subtrair(d("0.10")))
}

func TestJava_conversaoPercentualFracao_eExataNosDoisSentidos(t *testing.T) {
	f := PercentualParaFracao(cbsIntegral)
	igual(t, "0.016839379378389463610262954", f)
	igual(t, cbsIntegral.String(), FracaoParaPercentual(f))
}

func TestJava_valorFiscal_arredondaUmaVezA2Casas_halfEven(t *testing.T) {
	igual(t, "2.00", ValorFiscal(d("2.005")))
	igual(t, "2.02", ValorFiscal(d("2.015")))
	igual(t, "16631.49", ValorFiscal(d("987654.32").Multiplicar(PercentualParaFracao(cbsIntegral))))
}

func TestJava_valorFiscal_contaExataNaoSobeQuaseEmpate(t *testing.T) {
	exato := d("32902.73").Multiplicar(d("0.5")).Multiplicar(PercentualParaFracao(d("1.3663")))
	igual(t, "224.774999995", exato)
	igual(t, "224.77", ValorFiscal(exato))
}

func TestJava_aliquotaPublicada_arredondaUmaVezA4Casas_halfEven(t *testing.T) {
	igual(t, "3.5249", AliquotaPublicada(d("8.8123").Multiplicar(d("0.4"))))
	igual(t, "0.1234", AliquotaPublicada(d("0.12345")))
	igual(t, "0.1236", AliquotaPublicada(d("0.12355")))
	igual(t, "8.8000", AliquotaPublicada(d("8.8")))
}

func TestJava_aliquotaDoLeiaute_arredondaNasCasasDoDocumento(t *testing.T) {
	dois := int32(2)
	igual(t, "1.68", *ArredondarAliquota(&cbsIntegral, &dois))
	igual(t, cbsIntegral.String(), *ArredondarAliquota(&cbsIntegral, nil))
	if ArredondarAliquota(nil, &dois) != nil {
		t.Fatal("nulo entra, nulo sai")
	}
}

func TestJava_totalizar_somaExata(t *testing.T) {
	igual(t, "6.41", Totalizar(d("2.00"), d("4.41")))
	igual(t, "0", Totalizar())
}

func TestJava_dividir_usa34DigitosSignificativos(t *testing.T) {
	terco, err := DeInt(1).Dividir(d("3"))
	if err != nil || terco.Precisao() != 34 {
		t.Fatalf("1/3: %v %v", terco, err)
	}
	q, _ := d("0.0001").Dividir(d("3"))
	if q.Precisao() != 34 {
		t.Fatalf("0.0001/3: precisão %d", q.Precisao())
	}
	if _, err := DeInt(1).Dividir(Decimal{}); err != ErrDivisaoPorZero {
		t.Fatalf("divisão por zero: %v", err)
	}
}

func lista(t *testing.T, esperado []string, obtido []Decimal) {
	t.Helper()
	if len(esperado) != len(obtido) {
		t.Fatalf("tamanho: esperado %v, obtido %v", esperado, obtido)
	}
	for i := range esperado {
		igual(t, esperado[i], obtido[i])
	}
}

func TestJava_ratear_parcelasSomamOTotal_centavosAoMaiorResto(t *testing.T) {
	exatas := func(total string) []Decimal {
		var xs []Decimal
		for _, e := range []string{"10", "13", "10"} {
			q, _ := d(total).Multiplicar(d(e)).Dividir(d("33"))
			xs = append(xs, q)
		}
		return xs
	}
	lista(t, []string{"0.55", "0.71", "0.54"}, Ratear(exatas("1.80")))
	lista(t, []string{"0.06", "0.08", "0.06"}, Ratear(exatas("0.20")))
}

func TestJava_ratear_casosDeBorda(t *testing.T) {
	lista(t, nil, Ratear(nil))
	lista(t, []string{"0.00", "0.00"}, Ratear([]Decimal{{}, {}}))
	lista(t, []string{"2.00"}, Ratear([]Decimal{d("2.005")}))
	terco := d("0.0033333333")
	lista(t, []string{"0.01", "0.00", "0.00"}, Ratear([]Decimal{terco, terco, terco}))
}

func TestJava_ratear_propriedade_somaIgualAoTotalEParcelaAMenosDeUmCentavoDaExata(t *testing.T) {
	r := novoJavaRandom(20261117)
	centavo := d("0.01")
	for caso := 0; caso < 2000; caso++ {
		n := 1 + int(r.nextInt(12))
		exatas := make([]Decimal, n)
		for i := range exatas {
			exatas[i] = DeEscalado(int64(r.nextInt(5_000_000)), 6)
		}
		parcelas := Ratear(exatas)
		igual(t, ValorFiscal(Totalizar(exatas...)).String(), Totalizar(parcelas...))
		for i := range parcelas {
			if parcelas[i].Escala() != 2 || parcelas[i].Subtrair(exatas[i]).Abs().Comparar(centavo) != -1 {
				t.Fatalf("caso %d parcela %d: %v de %v", caso, i, parcelas[i], exatas[i])
			}
		}
	}
}

func TestJava_formatarMoeda_naoAlteraValorFiscalJaArredondado(t *testing.T) {
	r := novoJavaRandom(20261117)
	for caso := 0; caso < 2000; caso++ {
		n := r.nextLong() % 1_000_000_000_000
		if n < 0 {
			n = -n
		}
		v := ValorFiscal(DeEscalado(n, 5))
		if v.Comparar(d(FormatarMoeda(v))) != 0 {
			t.Fatalf("%v", v)
		}
	}
	for _, c := range [][2]string{{"804.37", "804.37"}, {"0", "0.00"}, {"0E-8", "0.00"}} {
		if g := FormatarMoeda(d(c[0])); g != c[1] {
			t.Fatalf("%s: %s", c[0], g)
		}
	}
}

func TestJava_formatarAliquota_apresentaDe2a4Casas(t *testing.T) {
	for _, c := range [][2]string{
		{cbsIntegral.String(), "1.6839"}, {"0.01867380622521988789135487", "0.0187"}, {"2.8780", "2.878"},
		{"0", "0.00"}, {"60.0000", "60.00"},
	} {
		if g := FormatarAliquota(d(c[0])); g != c[1] {
			t.Fatalf("%s: %s", c[0], g)
		}
	}
}

func TestJava_formatarAliquota_naoAlteraAliquotaPublicada(t *testing.T) {
	r := novoJavaRandom(20261117)
	for caso := 0; caso < 2000; caso++ {
		a := AliquotaPublicada(DeEscalado(int64(r.nextInt(100_000_000)), 6))
		if a.Comparar(d(FormatarAliquota(a))) != 0 {
			t.Fatalf("%v", a)
		}
	}
}

func TestJava_formatarQuantidade_inteiroOu4Casas(t *testing.T) {
	// Teste_ArredondamentoUtils e BigDecimalTDec1104OpRTCSerializerTest
	for _, c := range [][2]string{
		{"1000.000", "1000"}, {"55.55", "55.5500"}, {"0.0001", "0.0001"}, {"1000", "1000"}, {"1", "1"},
		{"55.5555", "55.5555"}, {"55.550", "55.5500"}, {"55.5500", "55.5500"}, {"0.1", "0.1000"}, {"0", "0"},
	} {
		if g := FormatarQuantidade(d(c[0])); g != c[1] {
			t.Fatalf("%s: %s", c[0], g)
		}
	}
}

func TestJSON_serializadoresTDec(t *testing.T) {
	casos := []struct {
		v    any
		json string
	}{
		{Moeda(d("0.225")), `"0.22"`},
		{Aliquota(d("0.9000")), `"0.90"`},
		{Quantidade(d("55.55")), `"55.5500"`},
		{Numero(d("0E-7")), `0E-7`},
		{TextoIntegral(d("1.0E-3")), `"0.0010"`},
	}
	for _, c := range casos {
		b, err := c.v.(interface{ MarshalJSON() ([]byte, error) }).MarshalJSON()
		if err != nil || string(b) != c.json {
			t.Fatalf("%T: %s %v", c.v, b, err)
		}
	}
	for _, v := range []interface{ MarshalJSON() ([]byte, error) }{Moeda(d("-1")), Aliquota(d("-0.01")), Quantidade(d("-1"))} {
		if _, err := v.MarshalJSON(); err != ErrNegativo {
			t.Fatalf("%T negativo: %v", v, err)
		}
	}
	var x Decimal
	if err := x.UnmarshalJSON([]byte(`25.0`)); err != nil || x.String() != "25.0" {
		t.Fatalf("unmarshal: %v %v", x, err)
	}
	if err := x.UnmarshalJSON([]byte(`"1.50"`)); err != nil || x.String() != "1.50" {
		t.Fatalf("unmarshal texto: %v %v", x, err)
	}
	if err := x.UnmarshalJSON([]byte(`"abc"`)); err == nil {
		t.Fatal("unmarshal aceitou texto")
	}
	// N1 da revisão da F1: o Jackson apara o texto (trim, caracteres <= ' ') antes de ler o BigDecimal.
	for _, s := range []string{`" 100 "`, `"\t100\n"`, `"\u0001100\u001f"`} {
		if err := x.UnmarshalJSON([]byte(s)); err != nil || x.String() != "100" {
			t.Fatalf("unmarshal %s: %v %v", s, x, err)
		}
	}
	for _, s := range []string{`""`, `"  "`, `"\u00a0100"`, `"1 0"`, `"\x"`} {
		if err := x.UnmarshalJSON([]byte(s)); err == nil {
			t.Fatalf("unmarshal aceitou %s", s)
		}
	}
}
