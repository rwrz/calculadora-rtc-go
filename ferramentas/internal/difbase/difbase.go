// SPDX-License-Identifier: MIT

// Package difbase compara duas bases exportadas em TSV (desenho §4.6), tabela a tabela, pela chave: linhas novas,
// removidas e alteradas, coluna a coluna. A chave é a primeira coluna: nas 56 tabelas da V0074 a chave primária é
// simples e é a primeira coluna (o gerabase as exporta na ordem do esquema). Quem tem o esquema confere isso com
// ChaveNaPrimeira antes de comparar.
package difbase

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/rwrz/calculadora-rtc-go/ferramentas/internal/basesql"
)

// Base é um conjunto de TSV pelo nome da tabela (sem .tsv).
type Base map[string][]byte

// LerPasta lê os *.tsv de uma pasta (o MANIFESTO fica de fora).
func LerPasta(dir string) (Base, error) {
	arqs, err := filepath.Glob(filepath.Join(dir, "*.tsv"))
	if err != nil {
		return nil, err
	}
	if len(arqs) == 0 {
		return nil, fmt.Errorf("nenhum .tsv em %s", dir)
	}
	b := Base{}
	for _, a := range arqs {
		conteudo, err := os.ReadFile(a)
		if err != nil {
			return nil, err
		}
		b[strings.TrimSuffix(filepath.Base(a), ".tsv")] = conteudo
	}
	return b, nil
}

// DeArquivos monta a Base com os arquivos exportados pela geração.
func DeArquivos(arqs []basesql.Arquivo) Base {
	b := Base{}
	for _, a := range arqs {
		b[strings.TrimSuffix(a.Nome, ".tsv")] = a.Bytes
	}
	return b
}

// ChaveNaPrimeira devolve erro se alguma tabela não tem chave primária simples na primeira coluna.
func ChaveNaPrimeira(tabelas []basesql.Tabela) error {
	var ruins []string
	for _, t := range tabelas {
		n := 0
		for _, c := range t.Colunas {
			if c.PK {
				n++
			}
		}
		if n != 1 || len(t.Colunas) == 0 || !t.Colunas[0].PK {
			ruins = append(ruins, t.Nome)
		}
	}
	if len(ruins) > 0 {
		return fmt.Errorf("chave primária fora da primeira coluna (o difbase compara pela primeira): %s", strings.Join(ruins, ", "))
	}
	return nil
}

// Troca é uma coluna alterada numa linha.
type Troca struct {
	Coluna, Antes, Depois string
}

// Alterada é uma linha que existe nas duas bases com conteúdo diferente.
type Alterada struct {
	Chave  string
	Trocas []Troca
}

// Tabela é a diferença de uma tabela presente nas duas bases.
type Tabela struct {
	Nome                   string
	LinhasA, LinhasB       int
	CabecalhoA, CabecalhoB []string
	ColunasNovas           []string
	ColunasRemovidas       []string
	Novas, Removidas       [][]string // linhas inteiras (texto do TSV, ainda escapado)
	Alteradas              []Alterada
	ChavesRepetidas        []string // chave que aparece mais de uma vez num dos lados: comparação não confiável
}

// Mudou diz se a tabela tem alguma diferença.
func (t Tabela) Mudou() bool {
	return len(t.ColunasNovas)+len(t.ColunasRemovidas)+len(t.Novas)+len(t.Removidas)+len(t.Alteradas)+len(t.ChavesRepetidas) > 0
}

// Relatorio é a diferença entre duas bases.
type Relatorio struct {
	TabelasNovas, TabelasRemovidas []string
	Tabelas                        []Tabela // as presentes nos dois lados, em ordem de nome
}

// Mudou diz se as bases diferem.
func (r Relatorio) Mudou() bool {
	if len(r.TabelasNovas)+len(r.TabelasRemovidas) > 0 {
		return true
	}
	for _, t := range r.Tabelas {
		if t.Mudou() {
			return true
		}
	}
	return false
}

// Comparar compara a com b (a é a base antiga).
func Comparar(a, b Base) (Relatorio, error) {
	var r Relatorio
	for _, nome := range nomes(a) {
		if _, ok := b[nome]; !ok {
			r.TabelasRemovidas = append(r.TabelasRemovidas, nome)
		}
	}
	for _, nome := range nomes(b) {
		ta, ok := a[nome]
		if !ok {
			r.TabelasNovas = append(r.TabelasNovas, nome)
			continue
		}
		t, err := compararTabela(nome, ta, b[nome])
		if err != nil {
			return Relatorio{}, err
		}
		r.Tabelas = append(r.Tabelas, t)
	}
	return r, nil
}

func nomes(b Base) []string {
	out := make([]string, 0, len(b))
	for n := range b {
		out = append(out, n)
	}
	sort.Strings(out)
	return out
}

type tsv struct {
	cabecalho []string
	linhas    [][]string
}

func lerTSV(nome string, conteudo []byte) (tsv, error) {
	texto := strings.TrimSuffix(string(conteudo), "\n")
	if texto == "" {
		return tsv{}, fmt.Errorf("%s: arquivo vazio, sem cabeçalho", nome)
	}
	linhas := strings.Split(texto, "\n")
	t := tsv{cabecalho: strings.Split(linhas[0], "\t")}
	for i, l := range linhas[1:] {
		campos := strings.Split(l, "\t")
		if len(campos) != len(t.cabecalho) {
			return tsv{}, fmt.Errorf("%s: linha %d tem %d campos, o cabeçalho tem %d", nome, i+2, len(campos), len(t.cabecalho))
		}
		t.linhas = append(t.linhas, campos)
	}
	return t, nil
}

func compararTabela(nome string, ca, cb []byte) (Tabela, error) {
	t := Tabela{Nome: nome}
	if bytes.Equal(ca, cb) {
		n := bytes.Count(ca, []byte("\n")) - 1
		t.LinhasA, t.LinhasB = n, n
		return t, nil
	}
	a, err := lerTSV(nome+" (antes)", ca)
	if err != nil {
		return t, err
	}
	b, err := lerTSV(nome+" (depois)", cb)
	if err != nil {
		return t, err
	}
	t.LinhasA, t.LinhasB = len(a.linhas), len(b.linhas)
	t.CabecalhoA, t.CabecalhoB = a.cabecalho, b.cabecalho
	if a.cabecalho[0] != b.cabecalho[0] {
		return t, fmt.Errorf("%s: a chave mudou de coluna (%s → %s)", nome, a.cabecalho[0], b.cabecalho[0])
	}
	posA := posicoes(a.cabecalho)
	posB := posicoes(b.cabecalho)
	for _, c := range b.cabecalho {
		if _, ok := posA[c]; !ok {
			t.ColunasNovas = append(t.ColunasNovas, c)
		}
	}
	for _, c := range a.cabecalho {
		if _, ok := posB[c]; !ok {
			t.ColunasRemovidas = append(t.ColunasRemovidas, c)
		}
	}
	ia, repA := indice(a.linhas)
	ib, repB := indice(b.linhas)
	t.ChavesRepetidas = unir(repA, repB)
	for _, l := range b.linhas {
		la, ok := ia[l[0]]
		if !ok {
			t.Novas = append(t.Novas, l)
			continue
		}
		var trocas []Troca
		for j, c := range b.cabecalho {
			k, ok := posA[c]
			if !ok || la[k] == l[j] {
				continue
			}
			trocas = append(trocas, Troca{Coluna: c, Antes: la[k], Depois: l[j]})
		}
		if len(trocas) > 0 {
			t.Alteradas = append(t.Alteradas, Alterada{Chave: l[0], Trocas: trocas})
		}
	}
	for _, l := range a.linhas {
		if _, ok := ib[l[0]]; !ok {
			t.Removidas = append(t.Removidas, l)
		}
	}
	return t, nil
}

func posicoes(cab []string) map[string]int {
	m := make(map[string]int, len(cab))
	for i, c := range cab {
		m[c] = i
	}
	return m
}

func indice(linhas [][]string) (map[string][]string, []string) {
	m := make(map[string][]string, len(linhas))
	var rep []string
	for _, l := range linhas {
		if _, ok := m[l[0]]; ok {
			rep = append(rep, l[0])
		}
		m[l[0]] = l
	}
	return m, rep
}

func unir(a, b []string) []string {
	vistos := map[string]bool{}
	var out []string
	for _, s := range append(a, b...) {
		if !vistos[s] {
			vistos[s] = true
			out = append(out, s)
		}
	}
	sort.Strings(out)
	return out
}
