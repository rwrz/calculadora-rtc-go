// SPDX-License-Identifier: MIT

package main

import (
	"bufio"
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/rwrz/calculadora-rtc-go/ferramentas/internal/basesql"
)

// reRelogio é o valor que o gerabase grava no lugar da hora da geração (a data da tag às 00:00:00).
var reRelogio = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}[ T]\d{2}:\d{2}:\d{2}`)

// DiferencaBase é uma célula diferente entre a base embutida e a do Flyway oficial.
type DiferencaBase struct {
	Arquivo       string
	Linha, Coluna int
	Nosso, Java   string
	Relogio       bool // a única diferença admitida: carimbo da hora da geração
}

// CompararBase exporta o .db oficial com o mesmo exportador do gerabase e compara TSV a TSV com os embutidos.
func CompararBase(dbOficial, dados string) ([]DiferencaBase, error) {
	db, err := basesql.Abrir(dbOficial)
	if err != nil {
		return nil, err
	}
	defer db.Close()
	_, oficiais, err := basesql.Exportar(db)
	if err != nil {
		return nil, err
	}
	relogio, err := relogioDoManifesto(filepath.Join(dados, "MANIFESTO"))
	if err != nil {
		return nil, err
	}
	nossos, err := filepath.Glob(filepath.Join(dados, "*.tsv"))
	if err != nil {
		return nil, err
	}
	if len(nossos) != len(oficiais) {
		return nil, fmt.Errorf("%d tabelas embutidas, %d na base oficial", len(nossos), len(oficiais))
	}
	var difs []DiferencaBase
	for _, o := range oficiais {
		b, err := os.ReadFile(filepath.Join(dados, o.Nome))
		if err != nil {
			return nil, fmt.Errorf("tabela %s não está embutida: %w", o.Nome, err)
		}
		if bytes.Equal(b, o.Bytes) {
			continue
		}
		ln := strings.Split(string(b), "\n")
		lo := strings.Split(string(o.Bytes), "\n")
		if len(ln) != len(lo) {
			return nil, fmt.Errorf("%s: %d linhas embutidas, %d na oficial", o.Nome, len(ln)-2, len(lo)-2)
		}
		for i := range ln {
			if ln[i] == lo[i] {
				continue
			}
			cn, co := strings.Split(ln[i], "\t"), strings.Split(lo[i], "\t")
			if len(cn) != len(co) {
				return nil, fmt.Errorf("%s linha %d: colunas diferentes", o.Nome, i)
			}
			for j := range cn {
				if cn[j] != co[j] {
					rel := strings.HasPrefix(cn[j], relogio) && reRelogio.MatchString(co[j])
					difs = append(difs, DiferencaBase{Arquivo: o.Nome, Linha: i, Coluna: j, Nosso: cn[j], Java: co[j], Relogio: rel})
				}
			}
		}
	}
	return difs, nil
}

func relogioDoManifesto(caminho string) (string, error) {
	f, err := os.Open(caminho)
	if err != nil {
		return "", err
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		if k, v, ok := strings.Cut(sc.Text(), "\t"); ok && k == "relogio" {
			return strings.Replace(v[:10], "T", " ", 1), nil
		}
	}
	return "", fmt.Errorf("MANIFESTO sem relogio")
}
