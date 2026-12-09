// SPDX-License-Identifier: MIT

package mapaporte

import (
	"fmt"
	"sort"
	"strings"
)

// Espelho é uma calculadora espelhada em porte/upstream.txt.
type Espelho struct {
	Calc, Tag, Commit, Base string
}

// LerUpstream lê porte/upstream.txt: "<calc> <tag> <commit> [base]", # comenta.
func LerUpstream(conteudo string) ([]Espelho, error) {
	var es []Espelho
	for i, l := range strings.Split(conteudo, "\n") {
		l = strings.TrimSpace(l)
		if l == "" || strings.HasPrefix(l, "#") {
			continue
		}
		c := strings.Fields(l)
		if len(c) < 3 || len(c) > 4 || (c[0] != "rr" && c[0] != "sn") || len(c[2]) != 40 {
			return nil, fmt.Errorf("upstream.txt:%d: esperado \"<rr|sn> <tag> <commit de 40> [base]\": %q", i+1, l)
		}
		e := Espelho{Calc: c[0], Tag: c[1], Commit: c[2]}
		if len(c) == 4 {
			e.Base = c[3]
		}
		es = append(es, e)
	}
	return es, nil
}

// Cobertura é o relatório da §2.6 para uma calculadora.
type Cobertura struct {
	Espelho
	Java          int      // .java de src/main e src/test na tag
	Portados      int      // citados em alguma Origem
	Excluidos     int      // em excluidos.txt
	SemMapa       []string // nem um nem outro
	Inexistentes  []string // "arquivo.go: caminho@tag" citado que não existe na tag citada
	Atrasados     []string // "arquivo.go: caminho@tag" revisto numa tag diferente da espelhada
	ExcluidoSobra []string // em excluidos.txt mas não existe na tag espelhada
}

// ListarArquivos devolve os caminhos de um commit ou tag (git ls-tree -r --name-only).
type ListarArquivos func(ref string) ([]string, error)

// Cobrir faz o relatório de cobertura de uma calculadora.
func Cobrir(e Espelho, o Origens, ex Excluidos, listar ListarArquivos) (Cobertura, error) {
	c := Cobertura{Espelho: e}
	naTag, err := listar(e.Commit)
	if err != nil {
		return c, err
	}
	existe := conjunto(naTag)
	for _, p := range naTag {
		if !strings.HasSuffix(p, ".java") || (!strings.HasPrefix(p, "src/main/") && !strings.HasPrefix(p, "src/test/")) {
			continue
		}
		c.Java++
		k := Chave{e.Calc, p}
		switch {
		case len(o[k]) > 0:
			c.Portados++
		case ex[k] != "":
			c.Excluidos++
		default:
			c.SemMapa = append(c.SemMapa, p)
		}
	}
	porTag := map[string]map[string]bool{e.Tag: existe}
	for _, k := range chaves(o) {
		if k.Calc != e.Calc {
			continue
		}
		for _, cit := range o[k] {
			arqs, ok := porTag[cit.Tag]
			if !ok {
				lista, err := listar(cit.Tag)
				if err != nil {
					return c, fmt.Errorf("%s cita %s@%s: %w", cit.Go, k.Caminho, cit.Tag, err)
				}
				arqs = conjunto(lista)
				porTag[cit.Tag] = arqs
			}
			ref := fmt.Sprintf("%s: %s@%s", cit.Go, k.Caminho, cit.Tag)
			if !arqs[k.Caminho] {
				c.Inexistentes = append(c.Inexistentes, ref)
			}
			if cit.Tag != e.Tag {
				c.Atrasados = append(c.Atrasados, ref)
			}
		}
	}
	for k := range ex {
		if k.Calc == e.Calc && !existe[k.Caminho] {
			c.ExcluidoSobra = append(c.ExcluidoSobra, k.Caminho)
		}
	}
	sort.Strings(c.Inexistentes)
	sort.Strings(c.Atrasados)
	sort.Strings(c.ExcluidoSobra)
	return c, nil
}

// Limpa diz se não há nada a corrigir (o critério que reprova a partir da F8).
func (c Cobertura) Limpa() bool {
	return len(c.SemMapa)+len(c.Inexistentes)+len(c.Atrasados)+len(c.ExcluidoSobra) == 0
}

// MarkdownCobertura escreve o relatório. max limita cada lista.
func MarkdownCobertura(cs []Cobertura, max int) string {
	var b strings.Builder
	b.WriteString("## Cobertura do porte\n\n| Calculadora | Tag | Java | Portados | Excluídos | Sem mapeamento | Citação inexistente | Revistos em outra tag | Exclusão sem arquivo |\n|---|---|---:|---:|---:|---:|---:|---:|---:|\n")
	for _, c := range cs {
		fmt.Fprintf(&b, "| %s | %s | %d | %d | %d | %d | %d | %d | %d |\n", c.Calc, c.Tag, c.Java, c.Portados, c.Excluidos, len(c.SemMapa), len(c.Inexistentes), len(c.Atrasados), len(c.ExcluidoSobra))
	}
	for _, c := range cs {
		lista(&b, c.Calc+": citação de arquivo que não existe na tag citada", c.Inexistentes, max)
		lista(&b, c.Calc+": revistos numa tag diferente da espelhada", c.Atrasados, max)
		lista(&b, c.Calc+": em excluidos.txt, mas não existe na tag espelhada", c.ExcluidoSobra, max)
		lista(&b, c.Calc+": sem mapeamento", c.SemMapa, max)
	}
	return b.String()
}

func lista(b *strings.Builder, titulo string, xs []string, max int) {
	if len(xs) == 0 {
		return
	}
	fmt.Fprintf(b, "\n### %s (%d)\n\n", titulo, len(xs))
	for i, x := range xs {
		if i == max {
			fmt.Fprintf(b, "- … mais %d\n", len(xs)-max)
			break
		}
		fmt.Fprintf(b, "- `%s`\n", x)
	}
}

func conjunto(xs []string) map[string]bool {
	m := make(map[string]bool, len(xs))
	for _, x := range xs {
		m[x] = true
	}
	return m
}

func chaves(o Origens) []Chave {
	ks := make([]Chave, 0, len(o))
	for k := range o {
		ks = append(ks, k)
	}
	sort.Slice(ks, func(i, j int) bool {
		if ks[i].Calc != ks[j].Calc {
			return ks[i].Calc < ks[j].Calc
		}
		return ks[i].Caminho < ks[j].Caminho
	})
	return ks
}
