// SPDX-License-Identifier: MIT

package main

import (
	"encoding/json"
	"testing"
)

func TestConferirAsserts(t *testing.T) {
	corpo := []byte(`{"objetos":[{"g":{"v":"0.22","n":1}}]}`)
	if err := conferirAsserts([]Assert{{"/objetos/0/g/v", "0.22"}}, corpo); err != nil {
		t.Fatal(err)
	}
	for _, a := range []Assert{{"/objetos/0/g/v", "0.23"}, {"/objetos/1/g/v", "0.22"}, {"/objetos/0/g/n", "1"}, {"/objetos/x", "1"}, {"/objetos/0/g/v/z", "1"}} {
		if err := conferirAsserts([]Assert{a}, corpo); err == nil {
			t.Errorf("%+v deveria falhar", a)
		}
	}
	if err := conferirAsserts(nil, []byte("{")); err == nil {
		t.Error("JSON inválido")
	}
}

func TestCalcularGoT1(t *testing.T) {
	corpo, avisos, err := calcularGo([]byte(`{"id":"arred-rg01","versao":"0.0.1","dhFatoGerador":"2026-10-20T10:00:00-03:00","municipio":3550308,"uf":"SP","itens":[{"numero":1,"cst":"000","cClassTrib":"000001","baseCalculo":25.0}]}`))
	if err != nil || len(avisos) != 0 || !json.Valid(corpo) || len(corpo) != 1318 {
		t.Fatalf("%d bytes, %v, %v", len(corpo), avisos, err)
	}
}
