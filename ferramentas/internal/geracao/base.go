// SPDX-License-Identifier: MIT

// Package geracao gera a base embutida a partir dos scripts Flyway de um clone do regime regular (desenho §4.4):
// roda os scripts em ordem numa base em memória, fixa o relógio, confere e exporta em TSV com o MANIFESTO. É usado
// pelo gerabase (que também escreve os tipos Go), pelo difbase e pela vigia.
package geracao

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/rwrz/calculadora-rtc-go/ferramentas/internal/basesql"
)

// Resultado é uma base gerada.
type Resultado struct {
	DB        *sql.DB // a base em memória; feche depois de usar
	Tabelas   []basesql.Tabela
	Arquivos  []basesql.Arquivo
	Manifesto []byte
	Trocas    []Carimbo
	Versao    string // V0074
	Commit    string
	Scripts   int
}

// Gerar gera a base do clone (no commit em que está). data (AAAA-MM-DD) vira o relógio fixo; raiz é a raiz do
// repositório calculadora-rtc-go, para a versão do gerador.
func Gerar(ctx context.Context, clone, tag, data, raiz string) (*Resultado, error) {
	return gerar(ctx, clone, tag, data, raiz, gitCommit(clone))
}

func gerar(ctx context.Context, clone, tag, data, raiz, commit string) (*Resultado, error) {
	relogio, err := time.Parse("2006-01-02", data)
	if err != nil {
		return nil, err
	}
	scripts, err := OrdemFlyway(clone)
	if err != nil {
		return nil, err
	}
	db, inicio, fim, err := Executar(ctx, clone, scripts)
	if err != nil {
		return nil, err
	}
	r := &Resultado{DB: db, Versao: ultimaVersao(scripts), Commit: commit, Scripts: len(scripts)}
	falhar := func(err error) (*Resultado, error) { db.Close(); return nil, err }
	if r.Trocas, err = FixarRelogio(ctx, db, inicio, fim, relogio); err != nil {
		return falhar(err)
	}
	if r.Tabelas, r.Arquivos, err = basesql.Exportar(db); err != nil {
		return falhar(err)
	}
	if err := Conferir(ctx, db, r.Tabelas); err != nil {
		return falhar(err)
	}
	gerador, err := VersaoGerador(raiz)
	if err != nil {
		return falhar(err)
	}
	r.Manifesto = Manifesto(r.Versao, data, tag, r.Commit, relogio.Format("2006-01-02T15:04:05"), gerador, r.Arquivos)
	return r, nil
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

// VersaoGerador é o sha256 do código do gerador (geracao e basesql): muda só quando o gerador muda, então a
// geração continua reprodutível de um commit para outro.
func VersaoGerador(raiz string) (string, error) {
	var arqs []string
	for _, padrao := range []string{"ferramentas/internal/geracao/*.go", "ferramentas/internal/basesql/*.go"} {
		m, err := filepath.Glob(filepath.Join(raiz, padrao))
		if err != nil {
			return "", err
		}
		arqs = append(arqs, m...)
	}
	if len(arqs) == 0 {
		return "", fmt.Errorf("código do gerador não encontrado em %s", raiz)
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
