// SPDX-License-Identifier: MIT

package main

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/rwrz/calculadora-rtc-go/ferramentas/internal/basesql"
	"github.com/rwrz/calculadora-rtc-go/ferramentas/internal/difbase"
	"github.com/rwrz/calculadora-rtc-go/ferramentas/internal/geracao"
	"github.com/rwrz/calculadora-rtc-go/ferramentas/internal/mapaporte"
)

// Passo é uma etapa da preparação, com o resultado.
type Passo struct {
	Nome  string `json:"nome"`
	OK    bool   `json:"ok"`
	Saida string `json:"saida,omitempty"` // o fim da saída, para o relatório
}

// Executor roda um comando numa pasta (os testes trocam por um falso).
type Executor func(ctx context.Context, dir string, env []string, nome string, args ...string) (string, error)

func executar(ctx context.Context, dir string, env []string, nome string, args ...string) (string, error) {
	cmd := exec.CommandContext(ctx, nome, args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), env...)
	out, err := cmd.CombinedOutput()
	return string(out), err
}

// Opcoes da preparação.
type Opcoes struct {
	Raiz      string // checkout do calculadora-rtc-go; recebe a base nova quando é só dados com tag
	Saida     string // decisao.json, issue.md, pr.md, difbase.md, mapaporte.md, base.db
	Imagem    string // imagem do oráculo construída do commit novo; vazio pula o diferencial
	SemImagem string // por que não há imagem (vai no passo do diferencial)
	Max       int    // linhas por tabela no difbase
	Exec      Executor
}

// Relatorios são os pedaços em Markdown que a preparação junta.
type Relatorios struct {
	Difbase, Mapa string
}

// PrepararDecisao faz os passos 3 a 5 do desenho §4.6 e escreve os arquivos de saída. Devolve a decisão com
// Publicar preenchido.
func PrepararDecisao(ctx context.Context, g Git, d Decisao, o Opcoes) (Decisao, error) {
	if err := os.MkdirAll(o.Saida, 0o755); err != nil {
		return d, err
	}
	// Rodar de novo na mesma pasta recomeça: passos, corpos e base de uma execução anterior não contam.
	d.Passos = nil
	for _, velho := range []string{"issue.md", "pr.md", "base.db", "difbase.md", "mapaporte.md"} {
		if err := os.Remove(filepath.Join(o.Saida, velho)); err != nil && !os.IsNotExist(err) {
			return d, err
		}
	}
	if d.Novo == nil {
		d.Publicar = "nada"
		return d, gravarDecisao(o.Saida, d)
	}
	var rel Relatorios
	origens, err := mapaporte.LerOrigens(o.Raiz)
	if err != nil {
		return d, err
	}
	excluidos, err := mapaporte.LerExcluidos(filepath.Join(o.Raiz, "porte/excluidos.txt"))
	if err != nil {
		return d, err
	}
	rel.Mapa = mapaporte.Markdown(mapaporte.Mapear(d.Calc, rotulo(d.Portado), rotulo(*d.Novo), d.Mudancas, origens, excluidos))
	escreverBase := d.Calc == "rr" && d.Acao == "so-dados" && !d.SemTag
	if d.Calc == "rr" {
		var nova *geracao.Resultado
		nova, rel.Difbase, err = compararBases(ctx, g, d, o)
		if err != nil {
			// O passo vermelho já impede o PR.
			d.Passos = append(d.Passos, Passo{Nome: "Base nova e difbase", Saida: err.Error()})
		} else {
			defer nova.DB.Close()
			d.Passos = append(d.Passos, Passo{Nome: "Base nova e difbase", OK: true, Saida: fmt.Sprintf("base %s, %d scripts, total %s", nova.Versao, nova.Scripts, basesql.Total(nova.Arquivos))})
			if escreverBase {
				if err := gravarBaseNova(ctx, o, d, nova); err != nil {
					return d, err
				}
				d.Passos = append(d.Passos, testes(ctx, o)...)
				if o.Imagem != "" {
					d.Passos = append(d.Passos, oraculo(ctx, o)...)
				} else {
					d.Passos = append(d.Passos, Passo{Nome: "Diferencial contra o Java", Saida: "não rodou: " + semImagem(o)})
				}
			}
		}
	}
	d.Publicar = "issue"
	if escreverBase && tudoVerde(d.Passos) {
		d.Publicar = "pr"
	}
	d.Assinatura = Assinatura(d)
	for nome, conteudo := range map[string]string{"difbase.md": rel.Difbase, "mapaporte.md": rel.Mapa} {
		if err := os.WriteFile(filepath.Join(o.Saida, nome), []byte(conteudo), 0o644); err != nil {
			return d, err
		}
	}
	corpo := Corpo(d, rel)
	arquivo := "issue.md"
	if d.Publicar == "pr" {
		arquivo = "pr.md"
	}
	if err := os.WriteFile(filepath.Join(o.Saida, arquivo), []byte(corpo), 0o644); err != nil {
		return d, err
	}
	return d, gravarDecisao(o.Saida, d)
}

func rotulo(v Versao) string {
	if v.Tag != "" {
		return v.Tag
	}
	return v.Curto()
}

func tudoVerde(ps []Passo) bool {
	for _, p := range ps {
		if !p.OK {
			return false
		}
	}
	return len(ps) > 0
}

// compararBases gera as duas bases com o mesmo relógio (a data do commit novo) e as compara.
func compararBases(ctx context.Context, g Git, d Decisao, o Opcoes) (*geracao.Resultado, string, error) {
	raizGerador := o.Raiz
	nova, err := geracao.GerarDoCommit(ctx, g.Dir, d.Novo.Commit, rotulo(*d.Novo), d.Novo.Data, raizGerador)
	if err != nil {
		return nil, "", fmt.Errorf("base de %s: %w", rotulo(*d.Novo), err)
	}
	velha, err := geracao.GerarDoCommit(ctx, g.Dir, d.Portado.Commit, rotulo(d.Portado), d.Novo.Data, raizGerador)
	if err != nil {
		nova.DB.Close()
		return nil, "", fmt.Errorf("base de %s: %w", rotulo(d.Portado), err)
	}
	defer velha.DB.Close()
	for _, r := range []*geracao.Resultado{velha, nova} {
		if err := difbase.ChaveNaPrimeira(r.Tabelas); err != nil {
			nova.DB.Close()
			return nil, "", err
		}
	}
	r, err := difbase.Comparar(difbase.DeArquivos(velha.Arquivos), difbase.DeArquivos(nova.Arquivos))
	if err != nil {
		nova.DB.Close()
		return nil, "", err
	}
	titulo := fmt.Sprintf("Diferença de base: %s %s (%s) → %s %s (%s)", velha.Versao, rotulo(d.Portado), d.Portado.Curto(), nova.Versao, rotulo(*d.Novo), d.Novo.Curto())
	return nova, difbase.Markdown(r, titulo, o.Max), nil
}

// gravarBaseNova põe a base nova no checkout, como o gerabase, e atualiza upstream.txt, README e CHANGELOG.
func gravarBaseNova(ctx context.Context, o Opcoes, d Decisao, nova *geracao.Resultado) error {
	if err := basesql.Gravar(filepath.Join(o.Raiz, "internal/base/dados"), nova.Arquivos, nova.Manifesto); err != nil {
		return err
	}
	gt, err := geracao.GerarTabelas(nova.Tabelas, nova.Versao)
	if err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(o.Raiz, "internal/tabela/tabelas.gen.go"), gt, 0o644); err != nil {
		return err
	}
	gl, err := geracao.GerarLeitor(nova.Tabelas, nova.Versao)
	if err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(o.Raiz, "internal/base/ler.gen.go"), gl, 0o644); err != nil {
		return err
	}
	if _, err := nova.DB.ExecContext(ctx, "VACUUM INTO ?", filepath.Join(o.Saida, "base.db")); err != nil {
		return err
	}
	if err := trocarArquivo(filepath.Join(o.Raiz, "porte/upstream.txt"), func(s string) (string, error) {
		return TrocarUpstream(s, d.Novo.Tag, d.Novo.Commit, nova.Versao)
	}); err != nil {
		return err
	}
	if err := trocarArquivo(filepath.Join(o.Raiz, "README.md"), func(s string) (string, error) {
		return reREADME.ReplaceAllString(s, "${1} "+d.Novo.Tag), nil
	}); err != nil {
		return err
	}
	return trocarArquivo(filepath.Join(o.Raiz, "CHANGELOG.md"), func(s string) (string, error) {
		return EntradaChangelog(s, fmt.Sprintf("Base %s da calculadora do regime regular %s (commit %s), trazida pela vigia: só dados, sem mudança de código.", nova.Versao, d.Novo.Tag, d.Novo.Curto()))
	})
}

var reREADME = regexp.MustCompile(`(?m)^(- \[calculadora-rtc-regime-regular\]\([^)]*\)) \S+$`)

func trocarArquivo(caminho string, f func(string) (string, error)) error {
	b, err := os.ReadFile(caminho)
	if err != nil {
		return err
	}
	s, err := f(string(b))
	if err != nil {
		return fmt.Errorf("%s: %w", caminho, err)
	}
	return os.WriteFile(caminho, []byte(s), 0o644)
}

// TrocarUpstream troca a linha rr de porte/upstream.txt.
func TrocarUpstream(s, tag, commit, base string) (string, error) {
	linhas := strings.Split(s, "\n")
	achou := false
	for i, l := range linhas {
		if strings.HasPrefix(l, "rr ") {
			linhas[i] = fmt.Sprintf("rr %s %s %s", tag, commit, base)
			achou = true
		}
	}
	if !achou {
		return "", fmt.Errorf("sem linha rr")
	}
	return strings.Join(linhas, "\n"), nil
}

// EntradaChangelog põe um item em "### Alterado" de "## Não publicado", criando a seção se faltar.
func EntradaChangelog(s, item string) (string, error) {
	const cab = "## Não publicado\n"
	i := strings.Index(s, cab)
	if i < 0 {
		return "", fmt.Errorf("sem %q", strings.TrimSpace(cab))
	}
	ini := i + len(cab)
	fim := len(s)
	if j := strings.Index(s[ini:], "\n## "); j >= 0 {
		fim = ini + j + 1
	}
	secao := s[ini:fim]
	if k := strings.Index(secao, "### Alterado\n"); k >= 0 {
		p := ini + k + len("### Alterado\n")
		return s[:p] + "- " + item + "\n" + s[p:], nil
	}
	return s[:ini] + "\n### Alterado\n- " + item + "\n" + s[ini:], nil
}

func testes(ctx context.Context, o Opcoes) []Passo {
	ferr := filepath.Join(o.Raiz, "ferramentas")
	return []Passo{
		rodar(ctx, o, "go test ./... (biblioteca)", o.Raiz, nil, "go", "test", "./..."),
		rodar(ctx, o, "go test ./... (ferramentas, paridade com a base nova)", ferr, []string{"RTC_BASE_DB=" + filepath.Join(o.Saida, "base.db")}, "go", "test", "./..."),
	}
}

func oraculo(ctx context.Context, o Opcoes) []Passo {
	ferr := filepath.Join(o.Raiz, "ferramentas")
	ps := []Passo{rodar(ctx, o, "oraculo base (base nova igual à da imagem oficial)", ferr, nil, "go", "run", "./oraculo", "base", "-imagem", o.Imagem)}
	subir := rodar(ctx, o, "oraculo subir", ferr, nil, "go", "run", "./oraculo", "subir", "-imagem", o.Imagem)
	ps = append(ps, subir)
	if !subir.OK {
		return ps
	}
	casos, _ := filepath.Glob(filepath.Join(o.Raiz, "testdata", "*", "casos", "*.json"))
	if len(casos) == 0 {
		return append(ps, Passo{Nome: "oraculo rodar", Saida: "nenhum caso em testdata/*/casos"})
	}
	return append(ps, rodar(ctx, o, fmt.Sprintf("oraculo rodar (%d casos)", len(casos)), ferr, nil, "go", append([]string{"run", "./oraculo", "rodar"}, casos...)...))
}

func rodar(ctx context.Context, o Opcoes, nome, dir string, env []string, cmd string, args ...string) Passo {
	out, err := o.Exec(ctx, dir, env, cmd, args...)
	p := Passo{Nome: nome, OK: err == nil, Saida: cauda(out, 30)}
	if err != nil {
		p.Saida = strings.TrimSpace(p.Saida + "\n" + err.Error())
	}
	return p
}

func cauda(s string, n int) string {
	ls := strings.Split(strings.TrimRight(s, "\n"), "\n")
	if len(ls) > n {
		ls = append([]string{"…"}, ls[len(ls)-n:]...)
	}
	return strings.Join(ls, "\n")
}

func semImagem(o Opcoes) string {
	if o.SemImagem != "" {
		return o.SemImagem
	}
	return "sem imagem do oráculo (-imagem)"
}
