// SPDX-License-Identifier: MIT

package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

// Selecionar grava como casos (dourado do Java, sem asserções) uma amostra das entradas: as que têm uma forma de
// resposta ainda não vista (os caminhos do JSON e os avisos, com 200; o tipo do erro, nos outros), até porForma
// por forma. Erro de operação com vários itens fica de fora: no Java o item que falha primeiro varia (§1.13, 9).
func Selecionar(porta int, dir, prefixo string, porForma int, arquivos []string) error {
	vistos := map[string]int{}
	gravados := 0
	for _, arq := range arquivos {
		entradas, err := lerEntradas(arq)
		if err != nil {
			return fmt.Errorf("%s: %w", arq, err)
		}
		for _, e := range entradas {
			resp, err := PedirJava(porta, "regime-geral", e.Entrada)
			if err != nil {
				return err
			}
			if resp.Status != 200 && strings.Count(string(e.Entrada), `"numero"`) > 1 {
				continue
			}
			f := forma(resp)
			if vistos[f] >= porForma {
				continue
			}
			vistos[f]++
			nome := e.ID
			if nome == "-" {
				nome = strings.TrimSuffix(filepath.Base(arq), ".json")
				if d := filepath.Base(filepath.Dir(arq)); d != "." {
					nome = d + "." + nome
				}
			}
			var compacta bytes.Buffer
			if err := json.Compact(&compacta, e.Entrada); err != nil {
				return err
			}
			c := Caso{Rota: "regime-geral", Entrada: compacta.Bytes(), Java: resp}
			var out bytes.Buffer
			enc := json.NewEncoder(&out)
			enc.SetEscapeHTML(false)
			enc.SetIndent("", "  ")
			if err := enc.Encode(c); err != nil {
				return err
			}
			saida := filepath.Join(dir, prefixo+"."+limparNome(nome)+".json")
			if err := os.WriteFile(saida, out.Bytes(), 0o644); err != nil {
				return err
			}
			gravados++
		}
	}
	fmt.Printf("selecionar: %d casos, %d formas\n", gravados, len(vistos))
	return nil
}

var foraDoNome = regexp.MustCompile(`[^A-Za-z0-9_.-]+`)

func limparNome(s string) string { return foraDoNome.ReplaceAllString(s, "_") }

// forma resume a resposta: status e tipo do erro, ou os caminhos do JSON (sem os índices) e os avisos.
func forma(r RespostaJava) string {
	if r.Status != 200 {
		var p problema
		_ = json.Unmarshal(r.Corpo, &p)
		return fmt.Sprintf("%d %s", r.Status, p.Type[strings.LastIndexByte(p.Type, '/')+1:])
	}
	var doc any
	_ = json.Unmarshal(r.Corpo, &doc)
	var cs []string
	caminhos(doc, "", &cs)
	slices.Sort(cs)
	cs = slices.Compact(cs)
	return fmt.Sprintf("%v %s", r.Avisos, strings.Join(cs, ","))
}

func caminhos(v any, p string, cs *[]string) {
	switch x := v.(type) {
	case map[string]any:
		for k, f := range x {
			caminhos(f, p+"/"+k, cs)
		}
	case []any:
		for _, f := range x {
			caminhos(f, p+"/*", cs)
		}
	default:
		*cs = append(*cs, p)
	}
}
