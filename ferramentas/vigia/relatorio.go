// SPDX-License-Identifier: MIT

package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// LimiteCorpo fica abaixo dos 65.536 caracteres que o GitHub aceita no corpo de issue e PR.
const LimiteCorpo = 60000

var nomeRepo = map[string]string{"rr": "calculadora-rtc-regime-regular", "sn": "calculadora-rtc-simples-nacional"}

// Corpo monta o issue.md ou o pr.md.
func Corpo(d Decisao, rel Relatorios) string {
	var b strings.Builder
	n := *d.Novo
	repo := nomeRepo[d.Calc]
	fmt.Fprintf(&b, "<!-- vigia:%s -->\n", d.Assinatura)
	if d.Publicar == "pr" {
		fmt.Fprintf(&b, "Base nova da Receita: **%s %s** (`%s`, %s), só dados. Gerada pela vigia (desenho §4.6).\n\n", strings.ToUpper(d.Calc), n.Tag, n.Curto(), n.Data)
		b.WriteString("**Faixa vermelha:** é base oficial da Receita; o merge espera o \"sim\" do dono.\n\n")
	} else {
		fmt.Fprintf(&b, "A Receita publicou **%s %s** (`%s`, %s) no repositório [%s](https://github.com/ReceitaFederal/%s).\n\n", strings.ToUpper(d.Calc), rotuloNumero(n), n.Curto(), n.Data, repo, repo)
		b.WriteString("**Faixa vermelha:** porte de versão nova da Receita.\n\n")
	}
	fmt.Fprintf(&b, "- Portado hoje: %s `%s` (pom %s)\n", rotulo(d.Portado), d.Portado.Curto(), vazio(d.Portado.Numero))
	fmt.Fprintf(&b, "- Novo: %s `%s` (pom %s); refs: %s\n", rotulo(n), n.Commit, vazio(n.Numero), strings.Join(n.Refs, ", "))
	fmt.Fprintf(&b, "- Comparação: https://github.com/ReceitaFederal/%s/compare/%s...%s\n", repo, d.Portado.Commit, n.Commit)
	switch d.Acao {
	case "so-dados":
		b.WriteString("- Classificação: **só dados** (o diff toca só `flyway/sql`, CHANGELOG, README e o número no `pom.xml`)\n")
	default:
		fmt.Fprintf(&b, "- Classificação: **código**: %s fora de `flyway/sql`, CHANGELOG, README e número do `pom.xml` (%s)\n", nArq(len(d.Motivos)), resumo(d.Motivos, 5))
	}
	if d.SemTag {
		b.WriteString("\n> **Sem tag.** O commit está numa branch (`release/*` ou `main`), mas a Receita ainda não pôs tag. O porte espera a tag ou fixa o commit em `porte/upstream.txt`.\n")
	}
	if d.MesmoNumero {
		fmt.Fprintf(&b, "\n> **Mesmo número de versão (%s), commit diferente.** A Receita republicou a versão com outro conteúdo; a vigia compara commit, não número.\n", n.Numero)
	}
	if len(d.Outros) > 0 {
		b.WriteString("\n> **Ramos divergentes:** também há commits novos que não descendem deste: ")
		var cs []string
		for _, o := range d.Outros {
			cs = append(cs, fmt.Sprintf("`%s` (%s)", o.Curto(), strings.Join(o.Refs, ", ")))
		}
		b.WriteString(strings.Join(cs, "; ") + ".\n")
	}
	if len(d.Passos) > 0 {
		b.WriteString("\n## Passos\n\n| Passo | Resultado |\n|---|---|\n")
		for _, p := range d.Passos {
			r := "ok"
			if !p.OK {
				r = "**falhou**"
			}
			fmt.Fprintf(&b, "| %s | %s |\n", p.Nome, r)
		}
		for _, p := range d.Passos {
			if !p.OK && p.Saida != "" {
				fmt.Fprintf(&b, "\n<details><summary>%s</summary>\n\n```\n%s\n```\n\n</details>\n", p.Nome, p.Saida)
			}
		}
	}
	// Na issue o mapa vem antes: é o que o porte usa, e o corte do tamanho pega o fim.
	if d.Publicar != "pr" && rel.Mapa != "" {
		b.WriteString("\n" + rel.Mapa)
	}
	if rel.Difbase != "" {
		b.WriteString("\n" + rel.Difbase)
	}
	return Limitar(b.String(), LimiteCorpo)
}

// Limitar corta o corpo num fim de linha antes do limite e avisa onde está o resto.
func Limitar(s string, max int) string {
	if len(s) <= max {
		return s
	}
	const aviso = "\n\n_(cortado: o relatório inteiro está nos artefatos da execução do workflow `vigia`: `difbase.md` e `mapaporte.md`.)_\n"
	corte := max - len(aviso)
	if i := strings.LastIndex(s[:corte], "\n"); i > 0 {
		corte = i
	}
	return s[:corte] + aviso
}

func rotuloNumero(v Versao) string {
	if v.Tag != "" {
		return v.Tag
	}
	if v.Numero != "" {
		return v.Numero + " (sem tag)"
	}
	return "(sem tag)"
}

func vazio(s string) string {
	if s == "" {
		return "?"
	}
	return s
}

func resumo(xs []string, max int) string {
	if len(xs) <= max {
		return strings.Join(xs, "; ")
	}
	return strings.Join(xs[:max], "; ") + fmt.Sprintf("; e mais %d", len(xs)-max)
}

func gravarDecisao(dir string, d Decisao) error {
	b, err := json.MarshalIndent(d, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, "decisao.json"), append(b, '\n'), 0o644)
}

func lerDecisao(arquivo string) (Decisao, error) {
	var d Decisao
	b, err := os.ReadFile(arquivo)
	if err != nil {
		return d, err
	}
	return d, json.Unmarshal(b, &d)
}

func nArq(n int) string {
	if n == 1 {
		return "1 mudança"
	}
	return fmt.Sprintf("%d mudanças", n)
}

// Assinatura resume o que a vigia decidiu: o commit novo, a classificação, o destino e o resultado de cada passo. Vai
// num comentário HTML no topo do corpo; o publicar.sh só comenta de novo quando ela muda.
func Assinatura(d Decisao) string {
	h := sha256.New()
	fmt.Fprintf(h, "%s\n%s\n%s\n%s\n%v\n", d.Calc, d.Novo.Commit, d.Acao, d.Publicar, d.SemTag)
	for _, p := range d.Passos {
		fmt.Fprintf(h, "%s=%v\n", p.Nome, p.OK)
	}
	return hex.EncodeToString(h.Sum(nil))[:16]
}
