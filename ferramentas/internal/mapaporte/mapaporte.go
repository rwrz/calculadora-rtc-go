// SPDX-License-Identifier: MIT

// Package mapaporte liga os arquivos Java da Receita aos arquivos Go que os portam (desenho §2.6 e §4.6), pelas
// linhas "// Origem: <rr|sn> <caminho>@<tag>" do cabeçalho dos arquivos Go e por porte/excluidos.txt.
package mapaporte

import (
	"bufio"
	"bytes"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// Citacao é uma linha Origem: o arquivo Go (relativo à raiz) e a tag até a qual ele foi revisto.
type Citacao struct {
	Go  string
	Tag string
}

// Chave identifica um arquivo Java: a calculadora (rr ou sn) e o caminho no repositório dela.
type Chave struct {
	Calc    string
	Caminho string
}

// Origens são as citações de cada arquivo Java.
type Origens map[Chave][]Citacao

const prefixoOrigem = "// Origem: "

// LerOrigens percorre os .go da raiz (fora .git e testdata) e junta as linhas Origem do cabeçalho, isto é, as que
// vêm antes da cláusula package.
func LerOrigens(raiz string) (Origens, error) {
	o := Origens{}
	err := filepath.WalkDir(raiz, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if p != raiz && (d.Name() == ".git" || d.Name() == "testdata" || strings.HasPrefix(d.Name(), ".")) {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(p, ".go") {
			return nil
		}
		rel, err := filepath.Rel(raiz, p)
		if err != nil {
			return err
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		return lerCabecalho(o, filepath.ToSlash(rel), b)
	})
	if err != nil {
		return nil, err
	}
	for k := range o {
		sort.Slice(o[k], func(i, j int) bool { return o[k][i].Go < o[k][j].Go })
	}
	return o, nil
}

func lerCabecalho(o Origens, arquivo string, b []byte) error {
	s := bufio.NewScanner(bytes.NewReader(b))
	n := 0
	for s.Scan() {
		n++
		l := s.Text()
		if strings.HasPrefix(l, "package ") {
			return nil
		}
		resto, ok := strings.CutPrefix(l, prefixoOrigem)
		if !ok {
			continue
		}
		calc, cam, ok := strings.Cut(resto, " ")
		caminho, tag, ok2 := strings.Cut(cam, "@")
		if !ok || !ok2 || (calc != "rr" && calc != "sn") || caminho == "" || tag == "" || strings.Contains(tag, " ") {
			return fmt.Errorf("%s:%d: linha Origem malformada (esperado %q): %q", arquivo, n, prefixoOrigem+"<rr|sn> <caminho>@<tag>", l)
		}
		k := Chave{calc, caminho}
		o[k] = append(o[k], Citacao{Go: arquivo, Tag: tag})
	}
	return s.Err()
}

// Excluidos são os arquivos Java que não viram Go, com o motivo.
type Excluidos map[Chave]string

// LerExcluidos lê porte/excluidos.txt: "<rr|sn> <caminho> <motivo>", # comenta.
func LerExcluidos(arquivo string) (Excluidos, error) {
	b, err := os.ReadFile(arquivo)
	if err != nil {
		return nil, err
	}
	e := Excluidos{}
	for i, l := range strings.Split(string(b), "\n") {
		l = strings.TrimSpace(l)
		if l == "" || strings.HasPrefix(l, "#") {
			continue
		}
		campos := strings.SplitN(l, " ", 3)
		if len(campos) < 3 || (campos[0] != "rr" && campos[0] != "sn") || strings.TrimSpace(campos[2]) == "" {
			return nil, fmt.Errorf("%s:%d: esperado \"<rr|sn> <caminho> <motivo>\": %q", arquivo, i+1, l)
		}
		e[Chave{campos[0], campos[1]}] = strings.TrimSpace(campos[2])
	}
	return e, nil
}

// Mudanca é uma linha de git diff --name-status --no-renames.
type Mudanca struct {
	Status  string // A, M, D, T
	Caminho string
}

// LerNameStatus lê a saída de git diff --name-status --no-renames.
func LerNameStatus(saida string) ([]Mudanca, error) {
	var ms []Mudanca
	for _, l := range strings.Split(strings.TrimRight(saida, "\n"), "\n") {
		if l == "" {
			continue
		}
		st, cam, ok := strings.Cut(l, "\t")
		if !ok || st == "" || cam == "" || strings.Contains(cam, "\t") {
			return nil, fmt.Errorf("linha de name-status inesperada (use --no-renames): %q", l)
		}
		ms = append(ms, Mudanca{Status: st, Caminho: cam})
	}
	return ms, nil
}

// Tipo classifica um caminho do repositório da Receita.
func Tipo(caminho string) string {
	switch {
	case strings.HasPrefix(caminho, "src/main/java/") && strings.HasSuffix(caminho, ".java"):
		return "principal"
	case strings.HasPrefix(caminho, "src/test/"):
		return "teste"
	case strings.HasPrefix(caminho, "flyway/sql/"):
		return "flyway"
	}
	return "outro"
}

// Item é um arquivo mudado e o que o porte sabe dele.
type Item struct {
	Mudanca
	Citacoes []Citacao // arquivos Go que o citam
	Excluido string    // motivo, se está em excluidos.txt
}

// Mapa é o resultado do mapeamento de um diff.
type Mapa struct {
	Calc, De, Para string
	Principal      []Item // src/main/java
	Teste          []Item // src/test
	Flyway         []Mudanca
	Outros         []Mudanca
}

// Mapear cruza as mudanças com as origens e os excluídos.
func Mapear(calc, de, para string, ms []Mudanca, o Origens, e Excluidos) Mapa {
	m := Mapa{Calc: calc, De: de, Para: para}
	for _, x := range ms {
		k := Chave{calc, x.Caminho}
		it := Item{Mudanca: x, Citacoes: o[k], Excluido: e[k]}
		switch Tipo(x.Caminho) {
		case "principal":
			m.Principal = append(m.Principal, it)
		case "teste":
			m.Teste = append(m.Teste, it)
		case "flyway":
			m.Flyway = append(m.Flyway, x)
		default:
			m.Outros = append(m.Outros, x)
		}
	}
	return m
}

// SemMapa são os itens que não têm arquivo Go nem exclusão (exceto os apagados, que não há o que portar).
func SemMapa(its []Item) []Item {
	var out []Item
	for _, it := range its {
		if len(it.Citacoes) == 0 && it.Excluido == "" && it.Status != "D" {
			out = append(out, it)
		}
	}
	return out
}

// Contar devolve quantos itens há por status, como "3 novos, 2 apagados, 85 mudados".
func Contar[T interface{ status() string }](xs []T) string {
	c := map[string]int{}
	for _, x := range xs {
		c[x.status()]++
	}
	var partes []string
	for _, p := range []struct{ st, um, varios string }{{"A", "novo", "novos"}, {"D", "apagado", "apagados"}, {"M", "mudado", "mudados"}, {"T", "com tipo trocado", "com tipo trocado"}} {
		switch n := c[p.st]; n {
		case 0:
		case 1:
			partes = append(partes, "1 "+p.um)
		default:
			partes = append(partes, fmt.Sprintf("%d %s", n, p.varios))
		}
	}
	return strings.Join(partes, ", ")
}

func (m Mudanca) status() string { return m.Status }
