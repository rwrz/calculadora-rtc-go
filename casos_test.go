// SPDX-License-Identifier: MIT

package rtc

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/rwrz/calculadora-rtc-go/erro"
	pub "github.com/rwrz/calculadora-rtc-go/regular"
)

// problemaJava é o corpo de erro do Java, sem timestamp e instance.
type problemaJava struct {
	Status int    `json:"status"`
	Title  string `json:"title"`
	Type   string `json:"type"`
	Detail string `json:"detail"`
}

// TestCasosDoJava refaz, sem o Java, todos os casos capturados (testes Java portados, entradas dos testes e a
// amostra do corpus gerado) com a política da §4.5: com 200, o corpo byte a byte, os avisos e as asserções do teste
// Java; com erro, status, título, tipo e detalhe (Bean Validation: o conjunto de violações; 500 e JSON ilegível: só
// o status).
func TestCasosDoJava(t *testing.T) {
	arqs, err := filepath.Glob("testdata/rr-1.7.3/casos/*.json")
	if err != nil {
		t.Fatal(err)
	}
	if len(arqs) < 150 {
		t.Fatalf("%d casos: faltam casos capturados", len(arqs))
	}
	for _, arq := range arqs {
		t.Run(strings.TrimSuffix(filepath.Base(arq), ".json"), func(t *testing.T) {
			c := lerCaso(t, filepath.Base(arq))
			var op pub.Operacao
			errLeitura := json.Unmarshal(c.Entrada, &op)
			var roc pub.ROC
			var avisos []pub.Aviso
			err := error(nil)
			if errLeitura != nil {
				err = erro.Leitura(errLeitura)
			} else {
				roc, avisos, err = Padrao().Regular().Calcular(op)
			}
			if c.Java.Status != 200 {
				conferirErro(t, c.Java.Status, c.Java.Corpo, err)
				return
			}
			if err != nil {
				t.Fatalf("Java 200, Go %v", err)
			}
			corpo, err := JSON(roc)
			if err != nil {
				t.Fatal(err)
			}
			var java bytes.Buffer
			if err := json.Compact(&java, c.Java.Corpo); err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(corpo, java.Bytes()) {
				t.Fatalf("corpo diferente\n java %s\n go   %s", java.Bytes(), corpo)
			}
			ns := make([]int, len(avisos))
			for i, a := range avisos {
				ns[i] = int(a)
			}
			if !slices.Equal(ns, c.Java.Avisos) {
				t.Fatalf("avisos: java %v, go %v", c.Java.Avisos, ns)
			}
			var doc any
			if err := json.Unmarshal(corpo, &doc); err != nil {
				t.Fatal(err)
			}
			for _, a := range c.Asserts {
				if got := ponteiro(doc, a.Caminho); got != a.Esperado {
					t.Errorf("%s: %v, esperado %q", a.Caminho, got, a.Esperado)
				}
			}
		})
	}
}

func conferirErro(t *testing.T, status int, corpo []byte, err error) {
	t.Helper()
	var j problemaJava
	if e := json.Unmarshal(corpo, &j); e != nil {
		t.Fatal(e)
	}
	var e *erro.Erro
	if !errors.As(err, &e) {
		t.Fatalf("Java %d %s; Go %v", status, corpo, err)
	}
	if e.Status != status || j.Status != status {
		t.Fatalf("status: Java %d %s; Go %d %v", status, corpo, e.Status, e)
	}
	slug := j.Type[strings.LastIndexByte(j.Type, '/')+1:]
	switch {
	case status == 500:
		return
	case j.Title == "Campos inválidos.":
		if e.Titulo != j.Title || e.Problema != slug || !slices.Equal(violacoes(j.Detail), violacoes(e.Detalhe)) {
			t.Fatalf("Bean Validation\n java %s\n go   %s", j.Detail, e.Detalhe)
		}
		return
	case slug == "erro-de-sistema-nao-previsto":
		return // JSON ilegível (§1.12)
	}
	if e.Titulo != j.Title || e.Problema != slug || e.Detalhe != j.Detail {
		t.Fatalf("erro\n java %s | %s | %s\n go   %s | %s | %s", slug, j.Title, j.Detail, e.Problema, e.Titulo, e.Detalhe)
	}
}

func violacoes(detalhe string) []string {
	s := strings.TrimSpace(strings.TrimPrefix(detalhe, "Um ou mais campos são inválidos - "))
	partes := strings.Split(s, "] [")
	for i, p := range partes {
		partes[i] = strings.Trim(p, "[]")
	}
	slices.Sort(partes)
	return partes
}

// Mesmo caso calculado de novo dá o mesmo resultado (a base é só leitura e o cálculo não guarda estado).
func TestCalcularNaoGuardaEstado(t *testing.T) {
	b, err := os.ReadFile("testdata/rr-1.7.3/casos/Teste_CasosFixosArredondamento.T5.json")
	if err != nil {
		t.Fatal(err)
	}
	var c caso
	if err := json.Unmarshal(b, &c); err != nil {
		t.Fatal(err)
	}
	var primeiro []byte
	for range 3 {
		var op pub.Operacao
		if err := json.Unmarshal(c.Entrada, &op); err != nil {
			t.Fatal(err)
		}
		roc, _, err := Padrao().Regular().Calcular(op)
		if err != nil {
			t.Fatal(err)
		}
		corpo, _ := JSON(roc)
		if primeiro != nil && !bytes.Equal(corpo, primeiro) {
			t.Fatalf("mudou\n%s\n%s", primeiro, corpo)
		}
		primeiro = corpo
	}
}
