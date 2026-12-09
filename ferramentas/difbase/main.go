// SPDX-License-Identifier: MIT

// Command difbase compara duas bases, tabela a tabela, pela chave (desenho §4.6), e escreve Markdown.
//
//	go run ./difbase -a <pasta de TSV> -b <pasta de TSV>
//	go run ./difbase -rr <clone do RR> -de 1.7.2 -para 1.7.3 [-data AAAA-MM-DD] [-raiz ..]
//
// Com -rr, gera as duas bases dos scripts Flyway de cada commit (sem mexer no clone) com o mesmo relógio, para que
// as células carimbadas pela hora da execução não apareçam como diferença. -data vazio usa a data do commit -para.
// Sai com 0 se as bases são iguais, 1 se diferem e 2 em erro.
package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"strings"

	"github.com/rwrz/calculadora-rtc-go/ferramentas/internal/difbase"
	"github.com/rwrz/calculadora-rtc-go/ferramentas/internal/geracao"
)

func main() {
	a := flag.String("a", "", "pasta com os TSV da base antiga")
	b := flag.String("b", "", "pasta com os TSV da base nova")
	rr := flag.String("rr", "", "clone do regime regular (com -de e -para)")
	de := flag.String("de", "", "commit ou tag antigo")
	para := flag.String("para", "", "commit ou tag novo")
	data := flag.String("data", "", "relógio fixo das duas gerações, AAAA-MM-DD (vazio: data do commit -para)")
	raiz := flag.String("raiz", "..", "raiz do repositório calculadora-rtc-go")
	max := flag.Int("max", 20, "linhas listadas por tabela em cada parte")
	flag.Parse()
	ctx := context.Background()
	var ba, bb difbase.Base
	var titulo string
	var err error
	switch {
	case *a != "" && *b != "" && *rr == "":
		ba, err = difbase.LerPasta(*a)
		sair(err)
		bb, err = difbase.LerPasta(*b)
		sair(err)
		titulo = fmt.Sprintf("Diferença de base: %s → %s", *a, *b)
	case *rr != "" && *de != "" && *para != "" && *a == "" && *b == "":
		ba, bb, titulo, err = doClone(ctx, *rr, *de, *para, *data, *raiz)
		sair(err)
	default:
		flag.Usage()
		os.Exit(2)
	}
	r, err := difbase.Comparar(ba, bb)
	sair(err)
	fmt.Print(difbase.Markdown(r, titulo, *max))
	if r.Mudou() {
		os.Exit(1)
	}
}

func doClone(ctx context.Context, clone, de, para, data, raiz string) (difbase.Base, difbase.Base, string, error) {
	rp, err := geracao.GerarDoCommit(ctx, clone, para, para, data, raiz)
	if err != nil {
		return nil, nil, "", err
	}
	defer rp.DB.Close()
	if data == "" {
		data = dataDoManifesto(rp.Manifesto)
	}
	ra, err := geracao.GerarDoCommit(ctx, clone, de, de, data, raiz)
	if err != nil {
		return nil, nil, "", err
	}
	defer ra.DB.Close()
	for _, r := range []*geracao.Resultado{ra, rp} {
		if err := difbase.ChaveNaPrimeira(r.Tabelas); err != nil {
			return nil, nil, "", err
		}
	}
	titulo := fmt.Sprintf("Diferença de base: %s %s (%.7s) → %s %s (%.7s)", ra.Versao, de, ra.Commit, rp.Versao, para, rp.Commit)
	return difbase.DeArquivos(ra.Arquivos), difbase.DeArquivos(rp.Arquivos), titulo, nil
}

func dataDoManifesto(m []byte) string {
	var d string
	for _, l := range strings.Split(string(m), "\n") {
		if v, ok := strings.CutPrefix(l, "data\t"); ok {
			d = v
		}
	}
	return d
}

func sair(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, "difbase:", err)
		os.Exit(2)
	}
}
