// SPDX-License-Identifier: MIT

// Command gerabase gera a base embutida a partir dos scripts Flyway de uma tag do regime regular (desenho §4.4) e
// escreve os TSV, o MANIFESTO, internal/tabela/tabelas.gen.go e internal/base/ler.gen.go.
//
//	go run ./gerabase -rr <clone do RR na tag> -tag 1.7.3 -data 2026-11-26 [-raiz ..] [-db base.db] [-dados dir]
//
// Com -dados, escreve só os TSV e o MANIFESTO naquela pasta e não toca nos tipos Go (difbase, vigia).
package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"github.com/rwrz/calculadora-rtc-go/ferramentas/internal/basesql"
	"github.com/rwrz/calculadora-rtc-go/ferramentas/internal/geracao"
)

func main() {
	rr := flag.String("rr", "", "clone do regime regular na tag")
	tag := flag.String("tag", "", "tag do regime regular (ex.: 1.7.3)")
	data := flag.String("data", "", "data da tag, AAAA-MM-DD: vira o relógio fixo")
	raiz := flag.String("raiz", "..", "raiz do repositório calculadora-rtc-go")
	saidaDB := flag.String("db", "", "se informado, grava ali a base SQLite gerada (para ferramentas/paridade)")
	soDados := flag.String("dados", "", "se informado, grava só os TSV e o MANIFESTO nesta pasta")
	flag.Parse()
	if *rr == "" || *tag == "" || *data == "" {
		flag.Usage()
		os.Exit(2)
	}
	ctx := context.Background()
	r, err := geracao.Gerar(ctx, *rr, *tag, *data, *raiz)
	sair(err)
	defer r.DB.Close()
	if *saidaDB != "" {
		os.Remove(*saidaDB)
		_, err := r.DB.ExecContext(ctx, "VACUUM INTO ?", *saidaDB)
		sair(err)
	}
	if *soDados != "" {
		sair(basesql.Gravar(*soDados, r.Arquivos, r.Manifesto))
	} else {
		sair(basesql.Gravar(filepath.Join(*raiz, "internal/base/dados"), r.Arquivos, r.Manifesto))
		gt, err := geracao.GerarTabelas(r.Tabelas, r.Versao)
		sair(err)
		sair(os.WriteFile(filepath.Join(*raiz, "internal/tabela/tabelas.gen.go"), gt, 0o644))
		gl, err := geracao.GerarLeitor(r.Tabelas, r.Versao)
		sair(err)
		sair(os.WriteFile(filepath.Join(*raiz, "internal/base/ler.gen.go"), gl, 0o644))
	}
	fmt.Printf("base %s (rr %s %s): %d scripts, %d tabelas, total %s\n", r.Versao, *tag, r.Commit, r.Scripts, len(r.Arquivos), basesql.Total(r.Arquivos))
	for _, t := range r.Trocas {
		fmt.Printf("relógio: %s.%s rowid %d: %q → %q\n", t.Tabela, t.Coluna, t.RowID, t.Antes, t.Depois)
	}
}

func sair(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, "gerabase:", err)
		os.Exit(1)
	}
}
