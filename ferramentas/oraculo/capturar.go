// SPDX-License-Identifier: MIT

package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"sort"
	"strconv"
	"strings"
)

// Caso é um teste Java portado (desenho §2.5): a entrada, a resposta do contêiner (dourado) e as asserções do
// teste Java (gabarito).
type Caso struct {
	Rota    string          `json:"rota"`
	Entrada json.RawMessage `json:"entrada"`
	Java    RespostaJava    `json:"java"`
	Asserts []Assert        `json:"asserts,omitempty"`
}

// RespostaJava é o que o contêiner devolveu.
type RespostaJava struct {
	Status  int               `json:"status"`
	Avisos  []int             `json:"avisos"`
	Versoes map[string]string `json:"versoes"`
	Bytes   int               `json:"bytes"`
	Corpo   json.RawMessage   `json:"corpo"`
}

// Assert é uma asserção do teste Java: o texto esperado num JSON Pointer da resposta.
type Assert struct {
	Caminho  string `json:"caminho"`
	Esperado string `json:"esperado"`
}

// PedirJava faz o POST na rota de cálculo do contêiner.
func PedirJava(porta int, rota string, entrada []byte) (RespostaJava, error) {
	url := fmt.Sprintf("http://127.0.0.1:%d/api/calculadora/%s", porta, rota)
	r, err := http.Post(url, "application/json", bytes.NewReader(entrada))
	if err != nil {
		return RespostaJava{}, err
	}
	defer r.Body.Close()
	corpo, err := io.ReadAll(r.Body)
	if err != nil {
		return RespostaJava{}, err
	}
	resp := RespostaJava{Status: r.StatusCode, Avisos: []int{}, Bytes: len(corpo), Corpo: corpo,
		Versoes: map[string]string{"X-CALC-APP-VERSION": r.Header.Get("X-CALC-APP-VERSION"), "X-CALC-DB-VERSION": r.Header.Get("X-CALC-DB-VERSION")}}
	for _, h := range r.Header.Values("x-warning-dados-simulados") {
		for _, p := range strings.Split(h, ",") {
			n, err := strconv.Atoi(strings.TrimSpace(p))
			if err != nil {
				return RespostaJava{}, fmt.Errorf("aviso %q", p)
			}
			resp.Avisos = append(resp.Avisos, n)
		}
	}
	sort.Ints(resp.Avisos)
	return resp, nil
}

// Capturar pede ao Java e grava o caso (entrada, dourado e asserções).
func Capturar(porta int, rota, entrada, asserts, saida string) error {
	if entrada == "" || saida == "" {
		return fmt.Errorf("capturar pede -entrada e -saida")
	}
	in, err := os.ReadFile(entrada)
	if err != nil {
		return err
	}
	var compacta bytes.Buffer
	if err := json.Compact(&compacta, in); err != nil {
		return fmt.Errorf("entrada: %w", err)
	}
	resp, err := PedirJava(porta, rota, in)
	if err != nil {
		return err
	}
	c := Caso{Rota: rota, Entrada: compacta.Bytes(), Java: resp}
	if asserts != "" {
		a, err := os.ReadFile(asserts)
		if err != nil {
			return err
		}
		if err := json.Unmarshal(a, &c.Asserts); err != nil {
			return fmt.Errorf("asserts: %w", err)
		}
	}
	if err := conferirAsserts(c.Asserts, resp.Corpo); err != nil {
		return fmt.Errorf("o Java não passa nas próprias asserções: %w", err)
	}
	var out bytes.Buffer
	enc := json.NewEncoder(&out)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(c); err != nil {
		return err
	}
	fmt.Printf("%s: %d, %d bytes, avisos %v\n", saida, resp.Status, resp.Bytes, resp.Avisos)
	return os.WriteFile(saida, out.Bytes(), 0o644)
}

// conferirAsserts confere cada asserção no corpo (JSON Pointer → texto).
func conferirAsserts(as []Assert, corpo []byte) error {
	var doc any
	if err := json.Unmarshal(corpo, &doc); err != nil {
		return err
	}
	for _, a := range as {
		v, ok := ponteiro(doc, a.Caminho)
		if !ok {
			return fmt.Errorf("%s ausente", a.Caminho)
		}
		s, ok := v.(string)
		if !ok || s != a.Esperado {
			return fmt.Errorf("%s: %v, esperado %q", a.Caminho, v, a.Esperado)
		}
	}
	return nil
}

func ponteiro(doc any, caminho string) (any, bool) {
	cur := doc
	for _, p := range strings.Split(strings.TrimPrefix(caminho, "/"), "/") {
		switch x := cur.(type) {
		case map[string]any:
			v, ok := x[p]
			if !ok {
				return nil, false
			}
			cur = v
		case []any:
			i, err := strconv.Atoi(p)
			if err != nil || i < 0 || i >= len(x) {
				return nil, false
			}
			cur = x[i]
		default:
			return nil, false
		}
	}
	return cur, true
}
