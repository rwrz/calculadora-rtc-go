// SPDX-License-Identifier: MIT
// Origem: rr src/test/java/br/gov/serpro/rtc/testesintegracao/arredondamento/Teste_CasosFixosArredondamento.java@1.7.3

package rtc

import (
	"bytes"
	"encoding/json"
	"os"
	"strconv"
	"strings"
	"testing"

	pub "github.com/rwrz/calculadora-rtc-go/regular"
)

// caso é o formato de testdata/rr-1.7.3/casos (desenho §2.5).
type caso struct {
	Rota    string          `json:"rota"`
	Entrada json.RawMessage `json:"entrada"`
	Java    struct {
		Status  int               `json:"status"`
		Avisos  []int             `json:"avisos"`
		Versoes map[string]string `json:"versoes"`
		Bytes   int               `json:"bytes"`
		Corpo   json.RawMessage   `json:"corpo"`
	} `json:"java"`
	Asserts []struct {
		Caminho  string `json:"caminho"`
		Esperado string `json:"esperado"`
	} `json:"asserts"`
}

func lerCaso(t *testing.T, nome string) caso {
	t.Helper()
	b, err := os.ReadFile("testdata/rr-1.7.3/casos/" + nome)
	if err != nil {
		t.Fatal(err)
	}
	var c caso
	if err := json.Unmarshal(b, &c); err != nil {
		t.Fatal(err)
	}
	return c
}

// T1: base 25,00 em 2026, empate exato vai para o par. O corpo do Go é o do Java, byte a byte, nas duas
// execuções; e as 8 asserções do teste Java passam.
func TestT1IgualAoJava(t *testing.T) {
	c := lerCaso(t, "Teste_CasosFixosArredondamento.T1.json")
	var java bytes.Buffer
	if err := json.Compact(&java, c.Java.Corpo); err != nil {
		t.Fatal(err)
	}
	if java.Len() != c.Java.Bytes || c.Java.Bytes != 1318 || len(c.Java.Avisos) != 0 {
		t.Fatalf("dourado: %d bytes (gravado %d), avisos %v", java.Len(), c.Java.Bytes, c.Java.Avisos)
	}
	for range 2 {
		var op pub.Operacao
		if err := json.Unmarshal(c.Entrada, &op); err != nil {
			t.Fatal(err)
		}
		roc, avisos, err := Padrao().Regular().Calcular(op)
		if err != nil {
			t.Fatal(err)
		}
		if len(avisos) != 0 {
			t.Fatalf("avisos %v", avisos)
		}
		corpo, err := JSON(roc)
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(corpo, java.Bytes()) {
			t.Fatalf("corpo diferente\n java %s\n go   %s", java.Bytes(), corpo)
		}
		var doc any
		if err := json.Unmarshal(corpo, &doc); err != nil {
			t.Fatal(err)
		}
		if len(c.Asserts) != 8 {
			t.Fatalf("%d asserções, o teste Java tem 8", len(c.Asserts))
		}
		for _, a := range c.Asserts {
			if got := ponteiro(doc, a.Caminho); got != a.Esperado {
				t.Errorf("%s: %v, esperado %q", a.Caminho, got, a.Esperado)
			}
		}
	}
}

// A versão é a de porte/upstream.txt e, quando o caso foi capturado na mesma versão do Java, a dos cabeçalhos
// X-CALC-*. Uma base nova trazida pela vigia (só dados) muda a versão sem recapturar os casos: aí vale o upstream.txt.
func TestVersaoIgualAosCabecalhosDoJava(t *testing.T) {
	c := lerCaso(t, "Teste_CasosFixosArredondamento.T1.json")
	v := Versao()
	if v.RegimeRegular == c.Java.Versoes["X-CALC-APP-VERSION"] && v.Base != c.Java.Versoes["X-CALC-DB-VERSION"] {
		t.Fatalf("versão %+v, Java %v", v, c.Java.Versoes)
	}
	if len(v.CommitRR) != 40 || len(v.CommitSN) != 40 || len(v.SHA256Base) != 64 || len(v.DataBase) != 10 || v.Biblioteca == "" {
		t.Fatalf("versão %+v", v)
	}
	upstream, err := os.ReadFile("porte/upstream.txt")
	if err != nil {
		t.Fatal(err)
	}
	for _, linha := range []string{"rr " + v.RegimeRegular + " " + v.CommitRR + " " + v.Base, "sn " + v.SimplesNacional + " " + v.CommitSN} {
		if !strings.Contains(string(upstream), linha) {
			t.Errorf("porte/upstream.txt sem %q", linha)
		}
	}
}

func TestJSONSemEscapeHTMLESemQuebraFinal(t *testing.T) {
	b, err := JSON(map[string]string{"a": "<b>&"})
	if err != nil {
		t.Fatal(err)
	}
	if string(b) != `{"a":"<b>&"}` {
		t.Fatalf("%s", b)
	}
	if _, err := JSON(make(chan int)); err == nil {
		t.Fatal("canal não serializa")
	}
}

func TestP(t *testing.T) {
	if p := P(3); *p != 3 {
		t.Fatal(*p)
	}
}

func ponteiro(doc any, caminho string) any {
	cur := doc
	for _, p := range strings.Split(strings.TrimPrefix(caminho, "/"), "/") {
		switch x := cur.(type) {
		case map[string]any:
			cur = x[p]
		case []any:
			i, err := strconv.Atoi(p)
			if err != nil || i >= len(x) {
				return nil
			}
			cur = x[i]
		default:
			return nil
		}
	}
	return cur
}
