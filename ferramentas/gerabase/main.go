// SPDX-License-Identifier: MIT

// Command gerabase gera a base embutida a partir dos scripts Flyway de uma tag do regime regular: roda os
// scripts em ordem numa base em memória, fixa o relógio, confere (§2.2 do desenho) e escreve os TSV, o MANIFESTO,
// internal/tabela/tabelas.gen.go e internal/base/ler.gen.go.
//
//	go run ./gerabase -rr <clone do RR na tag> -tag 1.7.3 -data 2026-11-26 [-raiz ..]
//	go run ./gerabase -db <arquivo .db> -exportar <dir>   (só exporta, para o oraculo base)
package main

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/rwrz/calculadora-rtc-go/ferramentas/internal/basesql"
)

func main() {
	rr := flag.String("rr", "", "clone do regime regular na tag")
	tag := flag.String("tag", "", "tag do regime regular (ex.: 1.7.3)")
	data := flag.String("data", "", "data da tag, AAAA-MM-DD: vira o relógio fixo")
	raiz := flag.String("raiz", "..", "raiz do repositório calculadora-rtc-go")
	saidaDB := flag.String("db", "", "se informado, grava ali a base SQLite gerada (para ferramentas/paridade)")
	flag.Parse()
	if *rr == "" || *tag == "" || *data == "" {
		flag.Usage()
		os.Exit(2)
	}
	relogio, err := time.Parse("2006-01-02", *data)
	sair(err)
	ctx := context.Background()

	scripts, err := OrdemFlyway(*rr)
	sair(err)
	db, inicio, fim, err := Executar(ctx, *rr, scripts)
	sair(err)
	defer db.Close()
	trocas, err := FixarRelogio(ctx, db, inicio, fim, relogio)
	sair(err)
	tabelas, arqs, err := basesql.Exportar(db)
	sair(err)
	sair(Conferir(ctx, db, tabelas))
	if *saidaDB != "" {
		os.Remove(*saidaDB)
		_, err := db.ExecContext(ctx, "VACUUM INTO ?", *saidaDB)
		sair(err)
	}

	commit := gitCommit(*rr)
	versaoBase := ultimaVersao(scripts)
	gerador, err := VersaoGerador(*raiz)
	sair(err)
	man := Manifesto(versaoBase, *data, *tag, commit, relogio.Format("2006-01-02T15:04:05"), gerador, arqs)

	sair(basesql.Gravar(filepath.Join(*raiz, "internal/base/dados"), arqs, man))
	gt, err := GerarTabelas(tabelas, versaoBase)
	sair(err)
	sair(os.WriteFile(filepath.Join(*raiz, "internal/tabela/tabelas.gen.go"), gt, 0o644))
	gl, err := GerarLeitor(tabelas, versaoBase)
	sair(err)
	sair(os.WriteFile(filepath.Join(*raiz, "internal/base/ler.gen.go"), gl, 0o644))

	fmt.Printf("base %s (rr %s %s): %d scripts, %d tabelas, total %s\n", versaoBase, *tag, commit, len(scripts), len(arqs), basesql.Total(arqs))
	for _, t := range trocas {
		fmt.Printf("relógio: %s.%s rowid %d: %q → %q\n", t.Tabela, t.Coluna, t.RowID, t.Antes, t.Depois)
	}
}

// Manifesto é o TSV de duas colunas com a origem e o sha256 de cada arquivo.
func Manifesto(base, data, tag, commit, relogio, gerador string, arqs []basesql.Arquivo) []byte {
	var b strings.Builder
	fmt.Fprintf(&b, "base\t%s\ndata\t%s\nrr\t%s %s\nrelogio\t%s\ngerador\t%s\n", base, data, tag, commit, relogio, gerador)
	for _, a := range arqs {
		fmt.Fprintf(&b, "tabela\t%s %d %s\n", a.Nome, a.Linhas, a.SHA256)
	}
	fmt.Fprintf(&b, "total\t%s\n", basesql.Total(arqs))
	return []byte(b.String())
}

func ultimaVersao(scripts []Script) string {
	v := ""
	for _, s := range scripts {
		if s.Versao != "" {
			v = s.Versao
		}
	}
	return v
}

func gitCommit(dir string) string {
	out, err := exec.Command("git", "-C", dir, "rev-parse", "HEAD").Output()
	if err != nil {
		return "desconhecido"
	}
	return strings.TrimSpace(string(out))
}

var _ *sql.DB

func sair(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, "gerabase:", err)
		os.Exit(1)
	}
}

// VersaoGerador é o sha256 do código do gerador (gerabase e basesql): muda só quando o gerador muda, então a
// geração continua reprodutível de um commit para outro.
func VersaoGerador(raiz string) (string, error) {
	var arqs []string
	for _, padrao := range []string{"ferramentas/gerabase/*.go", "ferramentas/internal/basesql/*.go"} {
		m, err := filepath.Glob(filepath.Join(raiz, padrao))
		if err != nil {
			return "", err
		}
		arqs = append(arqs, m...)
	}
	h := sha256.New()
	for _, a := range arqs {
		if strings.HasSuffix(a, "_test.go") {
			continue
		}
		b, err := os.ReadFile(a)
		if err != nil {
			return "", err
		}
		fmt.Fprintf(h, "%s\n%d\n", filepath.Base(a), len(b))
		h.Write(b)
	}
	return "sha256:" + hex.EncodeToString(h.Sum(nil))[:16], nil
}
