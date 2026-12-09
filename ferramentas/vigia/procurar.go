// SPDX-License-Identifier: MIT

package main

import (
	"context"
	"encoding/xml"
	"fmt"
	"os"
	"os/exec"
	"sort"
	"strconv"
	"strings"

	"github.com/rwrz/calculadora-rtc-go/ferramentas/internal/mapaporte"
)

// Repositórios da Receita (o GitHub deles é um espelho; desenho §4.6).
var urlPadrao = map[string]string{
	"rr": "https://github.com/ReceitaFederal/calculadora-rtc-regime-regular",
	"sn": "https://github.com/ReceitaFederal/calculadora-rtc-simples-nacional",
}

// Ref é uma referência do remoto: refs/tags/X, refs/heads/main ou refs/heads/release/*.
type Ref struct {
	Nome   string `json:"nome"`
	Commit string `json:"commit"`
}

// Versao é um commit da Receita: a tag que aponta para ele (ou para um commit com a mesma árvore), o número do
// pom.xml e as referências do remoto que o mostram.
type Versao struct {
	Tag    string   `json:"tag,omitempty"`
	Commit string   `json:"commit"`
	Numero string   `json:"numero,omitempty"`
	Data   string   `json:"data,omitempty"` // data do commit, AAAA-MM-DD
	Refs   []string `json:"refs,omitempty"`
}

// Curto é o commit abreviado.
func (v Versao) Curto() string {
	if len(v.Commit) > 7 {
		return v.Commit[:7]
	}
	return v.Commit
}

// Decisao é o que a vigia achou (decisao.json).
type Decisao struct {
	Calc        string              `json:"calc"`
	Acao        string              `json:"acao"` // nada, so-dados ou codigo
	Portado     Versao              `json:"portado"`
	Novo        *Versao             `json:"novo,omitempty"`
	SemTag      bool                `json:"sem_tag,omitempty"`
	MesmoNumero bool                `json:"mesmo_numero,omitempty"`
	Motivos     []string            `json:"motivos,omitempty"` // por que é código
	Mudancas    []mapaporte.Mudanca `json:"mudancas,omitempty"`
	Outros      []Versao            `json:"outros,omitempty"`  // novidades que não descendem da escolhida
	Antigos     []Versao            `json:"antigos,omitempty"` // commits novos com número menor que o portado: ignorados
	Titulo      string              `json:"titulo,omitempty"`  // da issue
	Branch      string              `json:"branch,omitempty"`  // do PR
	Publicar    string              `json:"publicar"`          // nada, pr ou issue (o preparar decide)
	Passos      []Passo             `json:"passos,omitempty"`
	Assinatura  string              `json:"assinatura,omitempty"` // muda só quando a decisão muda; o publicar.sh não repete comentário igual
}

// LerLsRemote lê a saída de git ls-remote e devolve as refs que a vigia olha: tags (com o commit da tag anotada,
// pelo ^{}), main e release/*.
func LerLsRemote(saida string) []Ref {
	por := map[string]string{}
	for _, l := range strings.Split(saida, "\n") {
		commit, nome, ok := strings.Cut(strings.TrimSpace(l), "\t")
		if !ok {
			continue
		}
		base := strings.TrimSuffix(nome, "^{}")
		if !strings.HasPrefix(base, "refs/tags/") && base != "refs/heads/main" && !strings.HasPrefix(base, "refs/heads/release/") {
			continue
		}
		if _, ja := por[base]; ja && !strings.HasSuffix(nome, "^{}") {
			continue // a anotada já deu o commit
		}
		por[base] = commit
	}
	refs := make([]Ref, 0, len(por))
	for n, c := range por {
		refs = append(refs, Ref{Nome: n, Commit: c})
	}
	sort.Slice(refs, func(i, j int) bool { return refs[i].Nome < refs[j].Nome })
	return refs
}

// Git roda git num clone.
type Git struct{ Dir string }

func (g Git) run(ctx context.Context, args ...string) (string, error) {
	cmd := exec.CommandContext(ctx, "git", append([]string{"-C", g.Dir}, args...)...)
	cmd.Env = append(os.Environ(), "GIT_TERMINAL_PROMPT=0")
	var erro strings.Builder
	cmd.Stderr = &erro
	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("git %s: %v: %s", strings.Join(args, " "), err, strings.TrimSpace(erro.String()))
	}
	return string(out), nil
}

func (g Git) ok(ctx context.Context, args ...string) bool {
	_, err := g.run(ctx, args...)
	return err == nil
}

func (g Git) linha(ctx context.Context, args ...string) (string, error) {
	s, err := g.run(ctx, args...)
	return strings.TrimSpace(s), err
}

// Preparar clona o remoto se o clone não existe (sem blobs; o git busca os que precisar) e traz as refs que o
// ls-remote mostrou (o remoto pode não ter main, nem release/*).
func Preparar(ctx context.Context, dir, url string, refs []Ref) (Git, error) {
	g := Git{Dir: dir}
	if _, err := os.Stat(dir); os.IsNotExist(err) {
		if _, err := (Git{Dir: "."}).run(ctx, "clone", "--quiet", "--filter=blob:none", "--no-checkout", url, dir); err != nil {
			return g, err
		}
	}
	if len(refs) == 0 {
		return g, nil
	}
	args := []string{"fetch", "--quiet", "--no-tags", "--force", url}
	for _, r := range refs {
		args = append(args, "+"+r.Nome+":refs/vigia/"+strings.TrimPrefix(r.Nome, "refs/"))
	}
	_, err := g.run(ctx, args...)
	return g, err
}

// Procurar compara o remoto com o commit portado (desenho §4.6, passo 1) e classifica (passo 2).
func Procurar(ctx context.Context, g Git, e mapaporte.Espelho, refs []Ref) (Decisao, error) {
	d := Decisao{Calc: e.Calc, Acao: "nada", Publicar: "nada", Portado: Versao{Tag: e.Tag, Commit: e.Commit}}
	if !g.ok(ctx, "cat-file", "-e", e.Commit+"^{commit}") {
		return d, fmt.Errorf("o commit portado %s não está no remoto (a Receita reescreveu a história?)", e.Commit)
	}
	arvorePortada, err := g.linha(ctx, "rev-parse", e.Commit+"^{tree}")
	if err != nil {
		return d, err
	}
	d.Portado.Numero, _ = numeroPom(ctx, g, e.Commit)
	d.Portado.Data, _ = g.linha(ctx, "log", "-1", "--format=%cs", e.Commit)
	// Agrupa por commit e descarta o que já está no portado (o próprio, os ancestrais e os de mesma árvore, como o
	// merge do release na main).
	porCommit := map[string][]string{}
	for _, r := range refs {
		porCommit[r.Commit] = append(porCommit[r.Commit], r.Nome)
	}
	arvores := map[string]string{}
	var novos []string
	for c := range porCommit {
		if c == e.Commit {
			continue
		}
		arv, err := g.linha(ctx, "rev-parse", c+"^{tree}")
		if err != nil {
			return d, err
		}
		arvores[c] = arv
		if arv == arvorePortada || g.ok(ctx, "merge-base", "--is-ancestor", c, e.Commit) {
			continue
		}
		novos = append(novos, c)
	}
	if len(novos) == 0 {
		return d, nil
	}
	// Número do pom de cada um: versão menor que a portada (um ramo antigo que ganhou commit) não é novidade, senão
	// apareceria todo dia mesmo depois de portada a versão nova.
	quando := map[string]int64{}
	numeros := map[string]string{}
	var atuais []string
	for _, c := range novos {
		ct, err := g.linha(ctx, "log", "-1", "--format=%ct", c)
		if err != nil {
			return d, err
		}
		if quando[c], err = strconv.ParseInt(ct, 10, 64); err != nil {
			return d, err
		}
		if numeros[c], err = numeroPom(ctx, g, c); err != nil {
			return d, err
		}
		if d.Portado.Numero != "" && compararVersao(numeros[c], d.Portado.Numero) < 0 {
			d.Antigos = append(d.Antigos, Versao{Commit: c, Numero: numeros[c], Refs: porCommit[c]})
			continue
		}
		atuais = append(atuais, c)
	}
	sort.Slice(d.Antigos, func(i, j int) bool { return d.Antigos[i].Commit < d.Antigos[j].Commit })
	novos = atuais
	if len(novos) == 0 {
		return d, nil
	}
	ordenar(novos, numeros, quando)
	// A novidade é a que descende de todas as outras (ou tem a mesma árvore). Na ordem do número do pom (empate: data
	// do commit), cada uma que não é ancestral da atual vira a atual: numa linha fica a ponta; com ramos divergentes,
	// a de número maior, e as outras vão para Outros.
	topo := novos[0]
	for _, c := range novos[1:] {
		if !g.ok(ctx, "merge-base", "--is-ancestor", c, topo) {
			topo = c
		}
	}
	// Entre os commits com a árvore do topo, o que o porte fixa é o de tag (maior versão), senão o de release, senão
	// o da main.
	var mesmos []string
	for _, c := range novos {
		if arvores[c] == arvores[topo] {
			mesmos = append(mesmos, c)
		}
	}
	escolhido, tag := escolher(mesmos, porCommit)
	n := &Versao{Commit: escolhido, Tag: tag}
	for _, c := range mesmos {
		n.Refs = append(n.Refs, porCommit[c]...)
	}
	sort.Strings(n.Refs)
	n.Numero = numeros[escolhido]
	if n.Data, err = g.linha(ctx, "log", "-1", "--format=%cs", escolhido); err != nil {
		return d, err
	}
	for _, c := range novos {
		if arvores[c] != arvores[topo] && !g.ok(ctx, "merge-base", "--is-ancestor", c, topo) {
			d.Outros = append(d.Outros, Versao{Commit: c, Refs: porCommit[c]})
		}
	}
	d.Novo = n
	d.SemTag = tag == ""
	d.MesmoNumero = n.Numero != "" && n.Numero == d.Portado.Numero
	out, err := g.run(ctx, "diff", "--name-status", "--no-renames", e.Commit, escolhido)
	if err != nil {
		return d, err
	}
	if d.Mudancas, err = mapaporte.LerNameStatus(out); err != nil {
		return d, err
	}
	d.Motivos, err = Classificar(ctx, g, e.Calc, e.Commit, escolhido, d.Mudancas)
	if err != nil {
		return d, err
	}
	d.Acao = "so-dados"
	if len(d.Motivos) > 0 {
		d.Acao = "codigo"
	}
	rotulo := n.Numero
	if rotulo == "" {
		rotulo = n.Curto()
	}
	d.Titulo = fmt.Sprintf("%s %s: porte", strings.ToUpper(e.Calc), rotulo)
	switch {
	case d.SemTag:
		// O publicar.sh fecha esta issue quando a tag chega (o título muda).
		d.Titulo = fmt.Sprintf("%s %s (sem tag, %s): porte", strings.ToUpper(e.Calc), rotulo, n.Curto())
	case d.MesmoNumero:
		d.Titulo = fmt.Sprintf("%s %s (%s): porte", strings.ToUpper(e.Calc), rotulo, n.Curto())
	}
	d.Branch = fmt.Sprintf("vigia/%s-%s", e.Calc, rotulo)
	if d.SemTag || d.MesmoNumero {
		d.Branch += "-" + n.Curto()
	}
	return d, nil
}

func escolher(commits []string, porCommit map[string][]string) (string, string) {
	melhor, melhorTag, prioridade := "", "", 99
	for _, c := range commits {
		for _, ref := range porCommit[c] {
			p, tag := 3, ""
			switch {
			case strings.HasPrefix(ref, "refs/tags/"):
				p, tag = 0, strings.TrimPrefix(ref, "refs/tags/")
			case strings.HasPrefix(ref, "refs/heads/release/"):
				p = 1
			case ref == "refs/heads/main":
				p = 2
			}
			// Empate fora das tags fica com o primeiro: a ordem de chegada já é determinística (data, commit).
			if p < prioridade || (p == 0 && prioridade == 0 && compararVersao(tag, melhorTag) > 0) {
				melhor, melhorTag, prioridade = c, tag, p
			}
		}
	}
	return melhor, melhorTag
}

// compararVersao compara "1.7.10" e "1.7.9" parte a parte, numericamente quando dá.
func compararVersao(a, b string) int {
	pa, pb := strings.Split(a, "."), strings.Split(b, ".")
	for i := 0; i < len(pa) || i < len(pb); i++ {
		var x, y string
		if i < len(pa) {
			x = pa[i]
		}
		if i < len(pb) {
			y = pb[i]
		}
		if len(x) != len(y) && soDigitos(x) && soDigitos(y) {
			if len(x) < len(y) {
				return -1
			}
			return 1
		}
		if x != y {
			if x < y {
				return -1
			}
			return 1
		}
	}
	return 0
}

func soDigitos(s string) bool {
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return s != ""
}

// numeroPom é a versão do projeto no pom.xml (o <version> filho de <project>, não o do <parent>).
func numeroPom(ctx context.Context, g Git, commit string) (string, error) {
	b, err := g.run(ctx, "show", commit+":pom.xml")
	if err != nil {
		return "", err
	}
	return versaoProjeto([]byte(b))
}

func versaoProjeto(pom []byte) (string, error) {
	var p struct {
		Version string `xml:"version"`
	}
	if err := xml.Unmarshal(pom, &p); err != nil {
		return "", fmt.Errorf("pom.xml: %w", err)
	}
	return strings.TrimSpace(p.Version), nil
}

// ordenar põe os commits em ordem do número do pom, depois da data do commit e do hash.
func ordenar(commits []string, numeros map[string]string, quando map[string]int64) {
	sort.Slice(commits, func(i, j int) bool {
		if c := compararVersao(numeros[commits[i]], numeros[commits[j]]); c != 0 {
			return c < 0
		}
		if quando[commits[i]] != quando[commits[j]] {
			return quando[commits[i]] < quando[commits[j]]
		}
		return commits[i] < commits[j]
	})
}
