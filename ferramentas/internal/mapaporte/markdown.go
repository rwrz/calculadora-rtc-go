// SPDX-License-Identifier: MIT

package mapaporte

import (
	"fmt"
	"strings"
)

// Markdown escreve o mapa para a issue de porte.
func Markdown(m Mapa) string {
	var b strings.Builder
	fmt.Fprintf(&b, "## Mapa do porte: %s %s → %s\n\n", m.Calc, m.De, m.Para)
	if len(m.Principal)+len(m.Teste)+len(m.Flyway)+len(m.Outros) == 0 {
		b.WriteString("Nenhum arquivo mudou.\n")
		return b.String()
	}
	escreverItens(&b, "Código Java (`src/main/java`)", "src/main/java/", m.Principal)
	escreverItens(&b, "Testes Java (`src/test`)", "src/test/", m.Teste)
	escreverMudancas(&b, "Scripts Flyway (`flyway/sql`)", m.Flyway)
	escreverMudancas(&b, "Outros arquivos", m.Outros)
	return b.String()
}

func escreverItens(b *strings.Builder, titulo, prefixo string, its []Item) {
	if len(its) == 0 {
		return
	}
	sem := SemMapa(its)
	fmt.Fprintf(b, "### %s: %s (%s)\n\n", titulo, nArquivos(len(its)), Contar(its))
	if len(sem) > 0 {
		fmt.Fprintf(b, "Sem mapeamento (nem `Origem` nem `porte/excluidos.txt`): %d.\n\n", len(sem))
	}
	b.WriteString("| | Arquivo | Go que o porta |\n|---|---|---|\n")
	for _, it := range its {
		fmt.Fprintf(b, "| %s | `%s` | %s |\n", it.Status, strings.TrimPrefix(it.Caminho, prefixo), destino(it))
	}
	b.WriteString("\n")
}

func destino(it Item) string {
	var partes []string
	for _, c := range it.Citacoes {
		partes = append(partes, fmt.Sprintf("`%s` (%s)", c.Go, c.Tag))
	}
	if it.Excluido != "" {
		partes = append(partes, "excluído: "+strings.ReplaceAll(it.Excluido, "|", `\|`))
	}
	if len(partes) == 0 {
		if it.Status == "D" {
			return "—"
		}
		return "**sem mapeamento**"
	}
	return strings.Join(partes, "<br>")
}

func escreverMudancas(b *strings.Builder, titulo string, ms []Mudanca) {
	if len(ms) == 0 {
		return
	}
	fmt.Fprintf(b, "### %s: %s (%s)\n\n", titulo, nArquivos(len(ms)), Contar(ms))
	for _, x := range ms {
		fmt.Fprintf(b, "- %s `%s`\n", x.Status, x.Caminho)
	}
	b.WriteString("\n")
}

func nArquivos(n int) string {
	if n == 1 {
		return "1 arquivo"
	}
	return fmt.Sprintf("%d arquivos", n)
}
