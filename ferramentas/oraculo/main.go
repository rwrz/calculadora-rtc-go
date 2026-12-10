// SPDX-License-Identifier: MIT

// Command oraculo confere a biblioteca contra a calculadora oficial em Java, construída do código da Receita
// (Dockerfile.rr):
//
//	oraculo subir    [-imagem rfb-calc:1.7.3] [-porta 18080]       contêiner no ar, --cpus 4
//	oraculo base     [-imagem rfb-calc:1.7.3] [-dados ../internal/base/dados]
//	oraculo capturar [-porta 18080] -rota regime-geral -entrada <json> -saida <caso.json> [-asserts <json>]
//	oraculo rodar    [-porta 18080] <caso.json>...                 pede ao Java de novo e compara com o Go
//	oraculo lote     [-lote-semente 20261117] [-notas 2000]        o lote de arredondamento em linhas de corpus
package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"github.com/rwrz/calculadora-rtc-go/ferramentas/lote"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "uso: oraculo subir|base|capturar|rodar [opções]")
		os.Exit(2)
	}
	fs := flag.NewFlagSet(os.Args[1], flag.ExitOnError)
	imagem := fs.String("imagem", "rfb-calc:1.7.3", "imagem do oráculo")
	porta := fs.Int("porta", 18080, "porta local do contêiner")
	dados := fs.String("dados", "../internal/base/dados", "TSV embutidos")
	rota := fs.String("rota", "regime-geral", "rota de cálculo")
	entrada := fs.String("entrada", "", "JSON de entrada")
	saida := fs.String("saida", "", "caso capturado")
	asserts := fs.String("asserts", "", "asserções do teste Java (JSON)")
	semente := fs.Uint64("semente", 1, "semente do corpus gerado")
	prefixo := fs.String("prefixo", "corpus", "prefixo do nome dos casos selecionados")
	porForma := fs.Int("por-forma", 1, "casos por forma de resposta")
	loteSemente := fs.Int64("lote-semente", lote.SementePadrao, "semente do lote de arredondamento")
	notas := fs.Int("notas", lote.TamanhoPadrao, "notas do lote de arredondamento")
	fs.Parse(os.Args[2:])

	switch os.Args[1] {
	case "subir":
		sair(Subir(*imagem, "rfb-oraculo", *porta))
		fmt.Printf("oráculo %s no ar em 127.0.0.1:%d\n", *imagem, *porta)
	case "base":
		tmp, err := os.MkdirTemp("", "oraculo-base-")
		sair(err)
		defer os.RemoveAll(tmp)
		db := filepath.Join(tmp, "calculadora-pro.db")
		sair(CopiarBase(*imagem, db))
		difs, err := CompararBase(db, *dados)
		sair(err)
		ruins := 0
		for _, d := range difs {
			tipo := "DIVERGE"
			if d.Relogio {
				tipo = "relógio"
			} else {
				ruins++
			}
			fmt.Printf("%s %s linha %d coluna %d: embutida %q, oficial %q\n", tipo, d.Arquivo, d.Linha, d.Coluna+1, d.Nosso, d.Java)
		}
		fmt.Printf("base: %d células diferentes, %d fora do relógio\n", len(difs), ruins)
		if ruins > 0 {
			os.Exit(1)
		}
	case "capturar":
		sair(Capturar(*porta, *rota, *entrada, *asserts, *saida))
	case "comparar":
		sair(Comparar(*porta, fs.Args()))
	case "corpus":
		n, err := Corpus(os.Stdout, *semente)
		sair(err)
		fmt.Fprintf(os.Stderr, "corpus: %d entradas, semente %d\n", n, *semente)
	case "selecionar":
		sair(Selecionar(*porta, *saida, *prefixo, *porForma, fs.Args()))
	case "lote":
		sair(Lote(os.Stdout, *loteSemente, *notas))
	case "rota7":
		sair(Rota7(*porta, *saida))
	case "rodar":
		sair(Rodar(*porta, fs.Args()))
	default:
		fmt.Fprintln(os.Stderr, "subcomando desconhecido:", os.Args[1])
		os.Exit(2)
	}
}

func sair(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, "oraculo:", err)
		os.Exit(1)
	}
}
