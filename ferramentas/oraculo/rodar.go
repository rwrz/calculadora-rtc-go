// SPDX-License-Identifier: MIT

package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"slices"

	rtc "github.com/rwrz/calculadora-rtc-go"
	"github.com/rwrz/calculadora-rtc-go/internal/base"
	interno "github.com/rwrz/calculadora-rtc-go/internal/regular"
	"github.com/rwrz/calculadora-rtc-go/regular"
)

// Rodar pede ao Java de novo cada caso, calcula com a biblioteca e compara os três: o dourado gravado, o Java de
// agora e o Go. Política da §4.5: com 200, corpo byte a byte, avisos e versões.
func Rodar(porta int, casos []string) error {
	if len(casos) == 0 {
		return errors.New("rodar pede ao menos um caso")
	}
	ruins := 0
	for _, arq := range casos {
		difs, err := rodarUm(porta, arq)
		if err != nil {
			return fmt.Errorf("%s: %w", arq, err)
		}
		if len(difs) == 0 {
			fmt.Printf("igual   %s\n", arq)
			continue
		}
		ruins++
		for _, d := range difs {
			fmt.Printf("DIVERGE %s: %s\n", arq, d)
		}
	}
	fmt.Printf("rodar: %d casos, %d iguais\n", len(casos), len(casos)-ruins)
	if ruins > 0 {
		return fmt.Errorf("%d casos divergem", ruins)
	}
	return nil
}

func rodarUm(porta int, arq string) ([]string, error) {
	b, err := os.ReadFile(arq)
	if err != nil {
		return nil, err
	}
	var c Caso
	if err := json.Unmarshal(b, &c); err != nil {
		return nil, err
	}
	if c.Rota != "regime-geral" {
		return nil, fmt.Errorf("rota %q ainda não portada", c.Rota)
	}
	java, err := PedirJava(porta, c.Rota, c.Entrada)
	if err != nil {
		return nil, err
	}
	dourado, err := compactar(c.Java.Corpo)
	if err != nil {
		return nil, err
	}
	var difs []string
	if java.Status != c.Java.Status || !bytes.Equal(java.Corpo, dourado) {
		difs = append(difs, fmt.Sprintf("o Java mudou desde a captura: %d %s", java.Status, java.Corpo))
	}
	if java.Status != 200 {
		return append(difs, fmt.Sprintf("status %d: erros chegam na F3", java.Status)), nil
	}
	goCorpo, goAvisos, err := calcularGo(c.Entrada)
	if err != nil {
		return append(difs, "Go: "+err.Error()), nil
	}
	if !bytes.Equal(goCorpo, java.Corpo) {
		difs = append(difs, fmt.Sprintf("corpo\n  java %s\n  go   %s", java.Corpo, goCorpo))
	}
	if !slices.Equal(goAvisos, java.Avisos) {
		difs = append(difs, fmt.Sprintf("avisos: java %v, go %v", java.Avisos, goAvisos))
	}
	v := rtc.Versao()
	if java.Versoes["X-CALC-APP-VERSION"] != v.RegimeRegular || java.Versoes["X-CALC-DB-VERSION"] != v.Base {
		difs = append(difs, fmt.Sprintf("versões: java %v, go %s/%s", java.Versoes, v.RegimeRegular, v.Base))
	}
	if err := conferirAsserts(c.Asserts, goCorpo); err != nil {
		difs = append(difs, "asserções do Java no Go: "+err.Error())
	}
	return difs, nil
}

// calcularGo é o caminho do T1 (internal/regular): ainda não é público.
func calcularGo(entrada []byte) ([]byte, []int, error) {
	var op regular.Operacao
	if err := json.Unmarshal(entrada, &op); err != nil {
		return nil, nil, err
	}
	b, err := base.Carregar()
	if err != nil {
		return nil, nil, err
	}
	roc, err := interno.Calcular(b, op)
	if err != nil {
		return nil, nil, err
	}
	corpo, err := rtc.JSON(roc)
	return corpo, []int{}, err
}

func compactar(b []byte) ([]byte, error) {
	var out bytes.Buffer
	err := json.Compact(&out, b)
	return out.Bytes(), err
}
