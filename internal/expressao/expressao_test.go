// SPDX-License-Identifier: MIT
// Origem: rr src/test/java/br/gov/serpro/rtc/testesunitarios/service/Teste_AvaliadorExpressaoAritmetica.java@1.7.3

package expressao

import (
	"errors"
	"testing"

	"github.com/rwrz/calculadora-rtc-go/decimal"
)

func v(s string) *decimal.Decimal {
	d := decimal.DeTextoOuPanico(s)
	return &d
}

func avaliarTexto(t *testing.T, expr string, vars Variaveis) decimal.Decimal {
	t.Helper()
	e, err := Compilar(expr)
	if err != nil {
		t.Fatalf("%s: %v", expr, err)
	}
	r, err := e.Avaliar(vars)
	if err != nil {
		t.Fatalf("%s: %v", expr, err)
	}
	return r
}

func mesmoValor(t *testing.T, esperado string, obtido decimal.Decimal) {
	t.Helper()
	if obtido.Comparar(*v(esperado)) != 0 {
		t.Fatalf("esperado %s, obtido %s", esperado, obtido)
	}
}

func TestJava_DivisaoInteiros_DevolveFracao(t *testing.T) {
	mesmoValor(t, "0.05", avaliarTexto(t, "5/100", nil))
}

func TestJava_ExpressaoComVariaveis(t *testing.T) {
	r := avaliarTexto(t, "(5/100)*quantidade*0.4285714*aliquotaAdRemSecundaria",
		Variaveis{"quantidade": v("7720"), "aliquotaAdRemSecundaria": v("0.1922")})
	mesmoValor(t, "31.79536930888", r)
}

func TestJava_DivisaoDecimaisExplicitos(t *testing.T) {
	r := avaliarTexto(t, "0.05*quantidade*0.4285714*aliquotaAdRemSecundaria",
		Variaveis{"quantidade": v("7720"), "aliquotaAdRemSecundaria": v("0.1922")})
	mesmoValor(t, "31.79536930888", r)
}

func TestJava_DivisaoSimples(t *testing.T) {
	mesmoValor(t, "0.5", avaliarTexto(t, "1/2", nil))
}

func TestJava_DivisaoComplexaComVariaveis(t *testing.T) {
	mesmoValor(t, "75", avaliarTexto(t, "valor * (3/4)", Variaveis{"valor": v("100")}))
}

func TestJava_DivisaoQueNaoTermina_Usa34DigitosSignificativos(t *testing.T) {
	if p := avaliarTexto(t, "1/3", nil).Precisao(); p != 34 {
		t.Fatalf("precisão %d", p)
	}
}

func TestJava_MultiplicacaoNaoArredonda(t *testing.T) {
	r := avaliarTexto(t, "a*b", Variaveis{"a": v("0.12345678901"), "b": v("0.10987654321")})
	if r.String() != "0.0135650052122251181221" {
		t.Fatalf("%s", r)
	}
}

func TestJava_AliquotaEfetiva_ContaExata(t *testing.T) {
	r := avaliarTexto(t, "aliquota*(1-percentualReducao)*(1-pRedutorCompraGov/100)",
		Variaveis{"aliquota": v("0.088123"), "percentualReducao": v("0.60"), "pRedutorCompraGov": v("0")})
	mesmoValor(t, "0.0352492", r)
}

// O literal com ponto passa pelo Double do JEXL: 1.00 vale 1.0, e a escala do produto muda por isso.
func TestLiteralComPontoViraDouble(t *testing.T) {
	r := avaliarTexto(t, "tributoCalculado*1.00", Variaveis{"tributoCalculado": v("0.225")})
	if r.String() != "0.2250" {
		t.Fatalf("%s", r)
	}
	if r := avaliarTexto(t, "1.00", nil); r.String() != "1.0" {
		t.Fatalf("%s", r)
	}
	if r := avaliarTexto(t, "0", nil); r.String() != "0" {
		t.Fatalf("%s", r)
	}
}

func TestAtalhoNomeDeVariavel(t *testing.T) {
	if r := avaliarTexto(t, " aliquota ", Variaveis{"aliquota": v("0.90")}); r.String() != "0.90" {
		t.Fatalf("%s", r)
	}
	e, _ := Compilar("aliquota")
	if _, err := e.Avaliar(Variaveis{"aliquota": nil}); !errors.Is(err, ErrValor) {
		t.Fatalf("nulo: %v", err)
	}
	e, _ = Compilar("aliquota*2")
	if _, err := e.Avaliar(Variaveis{}); !errors.Is(err, ErrValor) {
		t.Fatalf("ausente: %v", err)
	}
	if _, err := e.Avaliar(Variaveis{"aliquota": nil}); !errors.Is(err, ErrValor) {
		t.Fatalf("nulo na conta: %v", err)
	}
	e, _ = Compilar("1/x")
	if _, err := e.Avaliar(Variaveis{"x": v("0.00")}); !errors.Is(err, ErrDivisaoPorZero) {
		t.Fatalf("divisão por zero: %v", err)
	}
}

func TestPrecedenciaEAssociatividade(t *testing.T) {
	casos := [][2]string{
		{"1-2-3", "-4"}, {"8/4/2", "1"}, {"2+3*4", "14"}, {"(2+3)*4", "20"}, {"10-4/2", "8"}, {"2*3-4*5", "-14"},
		{"(1-100/100)", "0"},
	}
	for _, c := range casos {
		if r := avaliarTexto(t, c[0], nil); r.String() != c[1] {
			t.Fatalf("%s: %s", c[0], r)
		}
	}
}

func TestForaDaGramatica(t *testing.T) {
	for _, s := range []string{"", " ", "-1", "a+", "(a", "a)", "a b", "1.", "1.2.3", "a==b", "f(x)", "a%b", "1e5", "2x", "a.b", "'1'"} {
		if _, err := Compilar(s); !errors.Is(err, ErrSintaxe) {
			t.Fatalf("%q compilou (%v)", s, err)
		}
	}
}

func TestVariaveis(t *testing.T) {
	e, _ := Compilar("(pBio/(1-pBio))*quantidade*aliquotaAdRemSecundaria")
	got := e.Variaveis()
	want := []string{"pBio", "quantidade", "aliquotaAdRemSecundaria"}
	if len(got) != len(want) {
		t.Fatalf("%v", got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("%v", got)
		}
	}
	if e.Texto() != "(pBio/(1-pBio))*quantidade*aliquotaAdRemSecundaria" {
		t.Fatal("texto")
	}
}

// As 21 expressões distintas da base V0074 compilam e só usam nomes da VariavelExpressao.
func TestExpressoesDaBaseV0074(t *testing.T) {
	conhecidas := map[string]bool{}
	for _, n := range []string{BaseCalculo, ImpostoSeletivoCalculado, BaseCalculoInformada, ImpostoSeletivoInformado,
		AliquotaEfetiva, Redutor, Ajuste, AliquotaAdRem, AliquotaAdValorem, AliquotaReferencia, AliquotaPadraoOuReferencia,
		PercentualReducao, PercentualReducaoCompraGov, Aliquota, Quantidade, TributoCalculado, PercentualDiferimento,
		AliquotaAdRemPrincipal, AliquotaAdRemSecundaria, VariacaoPontoPercentual, PercentualBiocombustivel} {
		conhecidas[n] = true
	}
	for _, s := range ExpressoesV0074 {
		e, err := Compilar(s)
		if err != nil {
			t.Fatalf("%s: %v", s, err)
		}
		for _, n := range e.Variaveis() {
			if !conhecidas[n] {
				t.Fatalf("%s: variável %s fora da VariavelExpressao", s, n)
			}
		}
	}
	if len(ExpressoesV0074) != 21 {
		t.Fatalf("%d expressões", len(ExpressoesV0074))
	}
}

func FuzzCompilar(f *testing.F) {
	for _, s := range ExpressoesV0074 {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		e, err := Compilar(s)
		if err != nil {
			return
		}
		vars := Variaveis{}
		for _, n := range e.Variaveis() {
			vars[n] = v("3")
		}
		_, _ = e.Avaliar(vars)
	})
}

// Fronteiras do léxico: a, z, A, Z, _ em nomes; 0 e 9 em números e nomes.
func TestLexicoFronteiras(t *testing.T) {
	vars := Variaveis{"az": v("1"), "AZ": v("2"), "_a9": v("3"), "z0": v("4"), "Za": v("5")}
	mesmoValor(t, "1104", avaliarTexto(t, "az+AZ+_a9+z0+Za+90+999", vars))
	for _, s := range []string{"{", "`", "@", "[", "/a", ":"} {
		if _, err := Compilar(s); !errors.Is(err, ErrSintaxe) {
			t.Errorf("%q compilou", s)
		}
	}
}

// Espaço, tab, quebra de linha e retorno separam tokens, como no JEXL.
func TestEspacosEntreTokens(t *testing.T) {
	mesmoValor(t, "3", avaliarTexto(t, " a\t+\nb\r", Variaveis{"a": v("1"), "b": v("2")}))
}
