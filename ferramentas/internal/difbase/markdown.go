// SPDX-License-Identifier: MIT

package difbase

import (
	"fmt"
	"sort"
	"strings"
)

// Grupo é uma mesma troca (coluna, antes, depois) repetida em várias linhas: a forma comum de uma migração de
// vigência ("fim 2026-11-30 → 2026-12-06 em 3.280 linhas").
type Grupo struct {
	Troca
	Linhas int
}

// Agrupar conta as trocas iguais, das mais frequentes para as menos (empate: coluna, antes, depois).
func (t Tabela) Agrupar() []Grupo {
	cont := map[Troca]int{}
	for _, a := range t.Alteradas {
		for _, tr := range a.Trocas {
			cont[tr]++
		}
	}
	out := make([]Grupo, 0, len(cont))
	for tr, n := range cont {
		out = append(out, Grupo{Troca: tr, Linhas: n})
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Linhas != out[j].Linhas {
			return out[i].Linhas > out[j].Linhas
		}
		if out[i].Coluna != out[j].Coluna {
			return out[i].Coluna < out[j].Coluna
		}
		if out[i].Antes != out[j].Antes {
			return out[i].Antes < out[j].Antes
		}
		return out[i].Depois < out[j].Depois
	})
	return out
}

// Markdown escreve o relatório. max limita as linhas listadas por tabela em cada parte (novas, removidas,
// alteradas e grupos de troca); a contagem é sempre a inteira.
func Markdown(r Relatorio, titulo string, max int) string {
	var b strings.Builder
	fmt.Fprintf(&b, "## %s\n\n", titulo)
	if !r.Mudou() {
		b.WriteString("Nenhuma diferença: as bases são iguais.\n")
		return b.String()
	}
	if len(r.TabelasNovas) > 0 {
		fmt.Fprintf(&b, "Tabelas novas: %s.\n\n", codigos(r.TabelasNovas))
	}
	if len(r.TabelasRemovidas) > 0 {
		fmt.Fprintf(&b, "Tabelas removidas: %s.\n\n", codigos(r.TabelasRemovidas))
	}
	var mudaram []Tabela
	iguais := 0
	for _, t := range r.Tabelas {
		if t.Mudou() {
			mudaram = append(mudaram, t)
		} else {
			iguais++
		}
	}
	if len(mudaram) > 0 {
		b.WriteString("| Tabela | Linhas antes | Linhas depois | Novas | Removidas | Alteradas |\n|---|---:|---:|---:|---:|---:|\n")
		for _, t := range mudaram {
			fmt.Fprintf(&b, "| `%s` | %d | %d | %d | %d | %d |\n", t.Nome, t.LinhasA, t.LinhasB, len(t.Novas), len(t.Removidas), len(t.Alteradas))
		}
		b.WriteString("\n")
	}
	fmt.Fprintf(&b, "Tabelas sem mudança: %d.\n", iguais)
	for _, t := range mudaram {
		escreverTabela(&b, t, max)
	}
	return b.String()
}

func escreverTabela(b *strings.Builder, t Tabela, max int) {
	fmt.Fprintf(b, "\n### `%s`\n\n", t.Nome)
	if len(t.ChavesRepetidas) > 0 {
		fmt.Fprintf(b, "**Atenção:** chave repetida (%s); a comparação desta tabela não é confiável.\n\n", codigos(t.ChavesRepetidas))
	}
	if len(t.ColunasNovas) > 0 {
		fmt.Fprintf(b, "Colunas novas: %s.\n\n", codigos(t.ColunasNovas))
	}
	if len(t.ColunasRemovidas) > 0 {
		fmt.Fprintf(b, "Colunas removidas: %s.\n\n", codigos(t.ColunasRemovidas))
	}
	if len(t.Alteradas) > 0 {
		grupos := t.Agrupar()
		fmt.Fprintf(b, "Alteradas: %s. Trocas, da mais frequente:\n\n| Coluna | Antes | Depois | Linhas |\n|---|---|---|---:|\n", nLinhas(len(t.Alteradas)))
		for i, g := range grupos {
			if i == max {
				fmt.Fprintf(b, "| … | | | mais %d trocas diferentes |\n", len(grupos)-max)
				break
			}
			fmt.Fprintf(b, "| `%s` | %s | %s | %d |\n", g.Coluna, celula(g.Antes), celula(g.Depois), g.Linhas)
		}
		b.WriteString("\n")
		fmt.Fprintf(b, "Chaves alteradas%s: %s\n\n", parcial(len(t.Alteradas), max), listarChaves(t.Alteradas, max))
	}
	escreverLinhas(b, "Novas", t.CabecalhoB, t.Novas, max)
	escreverLinhas(b, "Removidas", t.CabecalhoA, t.Removidas, max)
}

func escreverLinhas(b *strings.Builder, rotulo string, cab []string, linhas [][]string, max int) {
	if len(linhas) == 0 {
		return
	}
	fmt.Fprintf(b, "%s: %s%s.\n\n", rotulo, nLinhas(len(linhas)), parcial(len(linhas), max))
	b.WriteString("| " + strings.Join(cab, " | ") + " |\n|" + strings.Repeat("---|", len(cab)) + "\n")
	for i, l := range linhas {
		if i == max {
			break
		}
		cel := make([]string, len(l))
		for j, c := range l {
			cel[j] = celula(c)
		}
		b.WriteString("| " + strings.Join(cel, " | ") + " |\n")
	}
	b.WriteString("\n")
}

func parcial(n, max int) string {
	if n > max {
		return fmt.Sprintf(" (as primeiras %d)", max)
	}
	return ""
}

func listarChaves(alts []Alterada, max int) string {
	var cs []string
	for i, a := range alts {
		if i == max {
			cs = append(cs, "…")
			break
		}
		cs = append(cs, a.Chave)
	}
	return strings.Join(cs, ", ")
}

func codigos(nomes []string) string {
	out := make([]string, len(nomes))
	for i, n := range nomes {
		out[i] = "`" + n + "`"
	}
	return strings.Join(out, ", ")
}

// celula escreve um valor do TSV numa célula de tabela Markdown: NULL vira _nulo_, vazio vira _vazio_ e a barra
// vertical é escapada.
func celula(s string) string {
	switch s {
	case `\N`:
		return "_nulo_"
	case "":
		return "_vazio_"
	}
	return strings.ReplaceAll(s, "|", `\|`)
}

func nLinhas(n int) string {
	if n == 1 {
		return "1 linha"
	}
	return fmt.Sprintf("%d linhas", n)
}
