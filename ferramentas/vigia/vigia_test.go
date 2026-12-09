// SPDX-License-Identifier: MIT

package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/rwrz/calculadora-rtc-go/ferramentas/internal/mapaporte"
)

// Os testes montam um "repositório da Receita" sintético com git de verdade, em pastas locais: nada de rede. O gh
// não é chamado pelo programa; o publicar.sh, que o chama, tem o seu teste com gh e git falsos no PATH.

var ambienteGit = []string{"GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@t", "GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@t",
	"GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_NOSYSTEM=1"}

func gitT(t *testing.T, dir string, data string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
	cmd.Env = append(append(os.Environ(), ambienteGit...), "GIT_AUTHOR_DATE="+data+"T12:00:00Z", "GIT_COMMITTER_DATE="+data+"T12:00:00Z")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
	return strings.TrimSpace(string(out))
}

func gravar(t *testing.T, dir, nome, conteudo string) {
	t.Helper()
	p := filepath.Join(dir, nome)
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(conteudo), 0o644); err != nil {
		t.Fatal(err)
	}
}

func pom(versao string) string {
	return "<project>\n  <parent>\n    <version>4.1.2</version>\n  </parent>\n  <version>" + versao + "</version>\n  <dependencies><dependency><version>9</version></dependency></dependencies>\n</project>\n"
}

// receita monta a história:
//
//	c100 (tag 1.0.0) ── c101 (tag 1.0.1, só dados) ── c102 (tag 1.0.2, código)
//	   │                   └── merge101 (main, mesma árvore de c101)
//	   ├── c100b (pom 1.0.0 de novo, flyway mudado: mesmo número, commit novo)
//	   └── c103 (release/1.0.3, só dados, sem tag)
type receita struct {
	dir                                     string
	c100, c101, c102, c100b, c103, merge101 string
}

func montarReceita(t *testing.T) receita {
	t.Helper()
	r := receita{dir: t.TempDir()}
	gitT(t, r.dir, "2026-01-01", "init", "-q", "-b", "main")
	gravar(t, r.dir, "pom.xml", pom("1.0.0"))
	gravar(t, r.dir, "flyway/flyway-pro.conf", "flyway.locations=filesystem:./flyway/sql\n")
	gravar(t, r.dir, "flyway/sql/criacao/B0001__base.sql", "CREATE TABLE VERSAO_BASE_DADO (VRBD_ID INTEGER PRIMARY KEY, VRBD_VERSAO TEXT);\nINSERT INTO VERSAO_BASE_DADO VALUES (1, 'V0001');\nCREATE TABLE ALIQ (ALIQ_ID INTEGER PRIMARY KEY, ALIQ_VALOR TEXT);\nINSERT INTO ALIQ VALUES (1, '0.9'), (2, '0.1');\n")
	gravar(t, r.dir, "src/main/java/br/A.java", "class A {}\n")
	gravar(t, r.dir, "CHANGELOG.md", "1.0.0\n")
	gitT(t, r.dir, "2026-01-01", "add", ".")
	gitT(t, r.dir, "2026-01-01", "commit", "-q", "-m", "release 1.0.0")
	r.c100 = gitT(t, r.dir, "2026-01-01", "rev-parse", "HEAD")

	gravar(t, r.dir, "pom.xml", pom("1.0.1"))
	gravar(t, r.dir, "flyway/sql/manutencao/V0002__ajuste.sql", "UPDATE ALIQ SET ALIQ_VALOR = '0.8' WHERE ALIQ_ID = 1;\nINSERT INTO VERSAO_BASE_DADO VALUES (2, 'V0002');\n")
	gravar(t, r.dir, "CHANGELOG.md", "1.0.1\n1.0.0\n")
	gitT(t, r.dir, "2026-02-01", "add", ".")
	gitT(t, r.dir, "2026-02-01", "commit", "-q", "-m", "release 1.0.1")
	r.c101 = gitT(t, r.dir, "2026-02-01", "rev-parse", "HEAD")

	gravar(t, r.dir, "pom.xml", pom("1.0.2"))
	gravar(t, r.dir, "src/main/java/br/A.java", "class A { int x; }\n")
	gravar(t, r.dir, "src/main/java/br/Nova.java", "class Nova {}\n")
	gravar(t, r.dir, "src/test/java/br/ATest.java", "class ATest {}\n")
	gitT(t, r.dir, "2026-03-01", "add", ".")
	gitT(t, r.dir, "2026-03-01", "commit", "-q", "-m", "release 1.0.2")
	r.c102 = gitT(t, r.dir, "2026-03-01", "rev-parse", "HEAD")

	arvore101 := gitT(t, r.dir, "2026-02-02", "rev-parse", r.c101+"^{tree}")
	r.merge101 = gitT(t, r.dir, "2026-02-02", "commit-tree", arvore101, "-p", r.c100, "-p", r.c101, "-m", "merge release 1.0.1")

	gitT(t, r.dir, "2026-01-15", "checkout", "-q", "-b", "outro", r.c100)
	gravar(t, r.dir, "flyway/sql/manutencao/V0002__ajuste.sql", "UPDATE ALIQ SET ALIQ_VALOR = '0.7' WHERE ALIQ_ID = 2;\n")
	gitT(t, r.dir, "2026-01-15", "add", ".")
	gitT(t, r.dir, "2026-01-15", "commit", "-q", "-m", "release 1.0.0 de novo")
	r.c100b = gitT(t, r.dir, "2026-01-15", "rev-parse", "HEAD")

	gitT(t, r.dir, "2026-04-01", "checkout", "-q", "-b", "rel103", r.c102)
	gravar(t, r.dir, "pom.xml", pom("1.0.3"))
	gravar(t, r.dir, "flyway/sql/manutencao/V0003__mais.sql", "INSERT INTO ALIQ VALUES (3, '0.3');\n")
	gitT(t, r.dir, "2026-04-01", "add", ".")
	gitT(t, r.dir, "2026-04-01", "commit", "-q", "-m", "release 1.0.3")
	r.c103 = gitT(t, r.dir, "2026-04-01", "rev-parse", "HEAD")
	return r
}

// remoto publica só as refs pedidas (nome → commit) num repositório nu: o estado do GitHub da Receita num dia.
func (r receita) remoto(t *testing.T, refs map[string]string) string {
	t.Helper()
	nu := filepath.Join(t.TempDir(), "remoto.git")
	gitT(t, r.dir, "2026-01-01", "init", "-q", "--bare", nu)
	var specs []string
	for nome, c := range refs {
		specs = append(specs, c+":"+nome)
	}
	gitT(t, r.dir, "2026-01-01", append([]string{"push", "-q", nu}, specs...)...)
	return nu
}

func upstream(t *testing.T, linhas ...string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "upstream.txt")
	gravar(t, filepath.Dir(p), "upstream.txt", "# teste\n"+strings.Join(linhas, "\n")+"\n")
	return p
}

func procurarT(t *testing.T, url, up string) Decisao {
	t.Helper()
	saida := t.TempDir()
	d, err := procurar(context.Background(), "rr", ".", filepath.Join(t.TempDir(), "clone"), saida, url, up)
	if err != nil {
		t.Fatal(err)
	}
	lida, err := lerDecisao(filepath.Join(saida, "decisao.json"))
	if err != nil {
		t.Fatal(err)
	}
	a, _ := json.Marshal(d)
	b, _ := json.Marshal(lida)
	if string(a) != string(b) {
		t.Fatalf("decisao.json difere:\n%s\n%s", a, b)
	}
	return d
}

func TestNadaAFazer(t *testing.T) {
	r := montarReceita(t)
	// A main é o merge do release (outro commit, mesma árvore); a tag antiga é ancestral do portado.
	url := r.remoto(t, map[string]string{"refs/heads/main": r.merge101, "refs/tags/1.0.0": r.c100, "refs/tags/1.0.1": r.c101,
		"refs/heads/release/1.0.1": r.c101, "refs/pull/9/head": r.c102})
	d := procurarT(t, url, upstream(t, "rr 1.0.1 "+r.c101+" V0002"))
	if d.Acao != "nada" || d.Publicar != "nada" || d.Novo != nil || d.Portado.Numero != "1.0.1" || d.Portado.Data != "2026-02-01" {
		t.Fatalf("%+v", d)
	}
	if Resumo(d) != "rr: nada a fazer (portado 1.0.1 "+r.c101[:7]+")" {
		t.Fatal(Resumo(d))
	}
	saida := t.TempDir()
	d2, err := PrepararDecisao(context.Background(), Git{}, d, Opcoes{Saida: saida})
	if err != nil || d2.Publicar != "nada" {
		t.Fatal(d2, err)
	}
	if _, err := os.Stat(filepath.Join(saida, "issue.md")); err == nil {
		t.Fatal("nada a fazer escreveu issue.md")
	}
}

func TestSoDados(t *testing.T) {
	r := montarReceita(t)
	url := r.remoto(t, map[string]string{"refs/heads/main": r.merge101, "refs/tags/1.0.0": r.c100, "refs/tags/1.0.1": r.c101, "refs/heads/release/1.0.1": r.c101})
	d := procurarT(t, url, upstream(t, "rr 1.0.0 "+r.c100+" V0001", "sn 9.9 "+strings.Repeat("f", 40)))
	if d.Acao != "so-dados" || d.Novo == nil || d.Novo.Commit != r.c101 || d.Novo.Tag != "1.0.1" || d.Novo.Numero != "1.0.1" ||
		d.Novo.Data != "2026-02-01" || d.SemTag || d.MesmoNumero || len(d.Motivos) != 0 || len(d.Outros) != 0 {
		t.Fatalf("%+v", d)
	}
	if strings.Join(d.Novo.Refs, ",") != "refs/heads/main,refs/heads/release/1.0.1,refs/tags/1.0.1" {
		t.Fatal(d.Novo.Refs)
	}
	if d.Titulo != "RR 1.0.1: porte" || d.Branch != "vigia/rr-1.0.1" || len(d.Mudancas) != 3 {
		t.Fatalf("%+v", d)
	}
	if !strings.Contains(Resumo(d), "novo 1.0.1 "+r.c101[:7]+" (pom 1.0.1), só dados, 3 arquivos") {
		t.Fatal(Resumo(d))
	}
}

func TestCodigo(t *testing.T) {
	r := montarReceita(t)
	url := r.remoto(t, map[string]string{"refs/heads/main": r.c102, "refs/tags/1.0.0": r.c100, "refs/tags/1.0.1": r.c101, "refs/tags/1.0.2": r.c102})
	d := procurarT(t, url, upstream(t, "rr 1.0.0 "+r.c100+" V0001"))
	if d.Acao != "codigo" || d.Novo.Tag != "1.0.2" || d.Novo.Commit != r.c102 || len(d.Outros) != 0 {
		t.Fatalf("%+v", d)
	}
	if strings.Contains(strings.Join(d.Motivos, "|"), "pom.xml") {
		t.Error("pom.xml só com o número não é motivo")
	}
	want := "A src/main/java/br/Nova.java|M src/main/java/br/A.java|A src/test/java/br/ATest.java"
	for _, m := range strings.Split(want, "|") {
		if !strings.Contains(strings.Join(d.Motivos, "|"), m) {
			t.Errorf("falta motivo %q em %v", m, d.Motivos)
		}
	}
}

func TestReleaseSemTag(t *testing.T) {
	r := montarReceita(t)
	url := r.remoto(t, map[string]string{"refs/heads/main": r.c102, "refs/tags/1.0.2": r.c102, "refs/heads/release/1.0.3": r.c103})
	d := procurarT(t, url, upstream(t, "rr 1.0.2 "+r.c102+" V0002"))
	if d.Acao != "so-dados" || !d.SemTag || d.MesmoNumero || d.Novo.Tag != "" || d.Novo.Commit != r.c103 || d.Novo.Numero != "1.0.3" {
		t.Fatalf("%+v", d)
	}
	curto := r.c103[:7]
	if d.Titulo != "RR 1.0.3 (sem tag, "+curto+"): porte" || d.Branch != "vigia/rr-1.0.3-"+curto || !strings.Contains(Resumo(d), "sem tag") {
		t.Fatalf("%s %s %s", d.Titulo, d.Branch, Resumo(d))
	}
}

func TestCommitNovoComNumeroJaPortado(t *testing.T) {
	r := montarReceita(t)
	// A Receita republica a 1.0.0 com outro conteúdo e move a tag: o número é o mesmo, o commit não.
	url := r.remoto(t, map[string]string{"refs/heads/main": r.c100b, "refs/tags/1.0.0": r.c100b})
	d := procurarT(t, url, upstream(t, "rr 1.0.0 "+r.c100+" V0001"))
	if d.Acao != "so-dados" || d.SemTag || !d.MesmoNumero || d.Novo.Tag != "1.0.0" || d.Novo.Commit != r.c100b {
		t.Fatalf("%+v", d)
	}
	if d.Titulo != "RR 1.0.0 ("+r.c100b[:7]+"): porte" || !strings.Contains(Resumo(d), "mesmo número") {
		t.Fatal(d.Titulo, Resumo(d))
	}
}

func TestRamosDivergentes(t *testing.T) {
	r := montarReceita(t)
	url := r.remoto(t, map[string]string{"refs/tags/1.0.0b": r.c100b, "refs/tags/1.0.1": r.c101})
	d := procurarT(t, url, upstream(t, "rr 1.0.0 "+r.c100+" V0001"))
	// c100b (15/01) e c101 (01/02) não descendem um do outro: fica o mais recente e o outro vai para Outros.
	if d.Novo.Commit != r.c101 || len(d.Outros) != 1 || d.Outros[0].Commit != r.c100b {
		t.Fatalf("%+v", d)
	}
}

func TestErrosDoProcurar(t *testing.T) {
	r := montarReceita(t)
	url := r.remoto(t, map[string]string{"refs/heads/main": r.c100})
	ctx := context.Background()
	casos := map[string]func() error{
		"commit portado sumiu": func() error {
			_, err := procurar(ctx, "rr", ".", filepath.Join(t.TempDir(), "c"), t.TempDir(), url, upstream(t, "rr 1.0.2 "+r.c102))
			return err
		},
		"sem linha": func() error {
			_, err := procurar(ctx, "sn", ".", filepath.Join(t.TempDir(), "c"), t.TempDir(), url, upstream(t, "rr 1.0.0 "+r.c100))
			return err
		},
		"calculadora": func() error {
			_, err := procurar(ctx, "xx", ".", t.TempDir(), t.TempDir(), "", upstream(t))
			return err
		},
		"upstream ruim": func() error {
			_, err := procurar(ctx, "rr", ".", t.TempDir(), t.TempDir(), url, upstream(t, "rr 1.0.0 abc"))
			return err
		},
		"upstream ausente": func() error {
			_, err := procurar(ctx, "rr", ".", t.TempDir(), t.TempDir(), url, filepath.Join(t.TempDir(), "nao"))
			return err
		},
		"remoto ausente": func() error {
			_, err := procurar(ctx, "rr", ".", filepath.Join(t.TempDir(), "c"), t.TempDir(), filepath.Join(t.TempDir(), "nao.git"), upstream(t, "rr 1.0.0 "+r.c100))
			return err
		},
	}
	for nome, f := range casos {
		if err := f(); err == nil {
			t.Errorf("%s: sem erro", nome)
		}
	}
}

func TestLerLsRemote(t *testing.T) {
	saida := "aaa\tHEAD\nbbb\trefs/heads/main\nccc\trefs/heads/release/x_1\nddd\trefs/tags/1.0\neee\trefs/tags/1.0^{}\n" +
		"fff\trefs/tags/2.0^{}\nggg\trefs/tags/2.0\nhhh\trefs/pull/1/head\niii\trefs/heads/feature\nlixo\n"
	got := LerLsRemote(saida)
	want := []Ref{{"refs/heads/main", "bbb"}, {"refs/heads/release/x_1", "ccc"}, {"refs/tags/1.0", "eee"}, {"refs/tags/2.0", "fff"}}
	if fmt.Sprint(got) != fmt.Sprint(want) {
		t.Fatalf("%v", got)
	}
}

func TestEscolherECompararVersao(t *testing.T) {
	por := map[string][]string{"c1": {"refs/heads/main"}, "c2": {"refs/heads/release/a"}, "c3": {"refs/tags/1.9"}, "c4": {"refs/tags/1.10"}, "c0": {"refs/heads/main"}}
	casos := []struct {
		commits   []string
		want, tag string
	}{
		{[]string{"c1", "c2", "c3", "c4"}, "c4", "1.10"},
		{[]string{"c4", "c3"}, "c4", "1.10"},
		{[]string{"c1", "c2"}, "c2", ""},
		{[]string{"c1", "c0"}, "c1", ""}, // empate fora das tags: o primeiro
	}
	for _, c := range casos {
		if got, tag := escolher(c.commits, por); got != c.want || tag != c.tag {
			t.Errorf("%v: %s %s", c.commits, got, tag)
		}
	}
	for _, c := range []struct {
		a, b string
		want int
	}{{"1.7.10", "1.7.9", 1}, {"1.7.9", "1.7.10", -1}, {"1.7", "1.7.0", -1}, {"1.7.3", "1.7.3", 0}, {"1.a", "1.b", -1}, {"1.b", "1.a", 1}, {"2", "10", -1}, {"1.x10", "1.x9", -1}} {
		if got := compararVersao(c.a, c.b); got != c.want {
			t.Errorf("%s vs %s: %d", c.a, c.b, got)
		}
	}
}

func TestSoNumeroMudouEVersaoProjeto(t *testing.T) {
	if v, err := versaoProjeto([]byte(pom("1.7.3"))); err != nil || v != "1.7.3" {
		t.Fatal(v, err)
	}
	if _, err := versaoProjeto([]byte("<project>")); err == nil {
		t.Fatal("pom quebrado aceito")
	}
	casos := []struct {
		a, b string
		want bool
	}{
		{pom("1.0.0"), pom("1.0.1"), true},
		{pom("1.0.0"), strings.Replace(pom("1.0.1"), "<version>9</version>", "<version>10</version>", 1), false},
		{pom("1.0.0"), strings.Replace(pom("1.0.0"), "4.1.2", "4.1.3", 1), false},
		{pom("1.0.0"), "<project>", false},
		{"<project></project>", "<project></project>", false},
	}
	for i, c := range casos {
		if got := SoNumeroMudou([]byte(c.a), []byte(c.b)); got != c.want {
			t.Errorf("caso %d: %v", i, got)
		}
	}
}

func TestClassificar(t *testing.T) {
	r := montarReceita(t)
	g := Git{Dir: r.dir}
	ctx := context.Background()
	ms := []mapaporte.Mudanca{mud("A", "flyway/sql/V9.sql"), mud("M", "CHANGELOG.md"), mud("M", "README.md"), mud("M", "readme"), mud("M", "docs/README.md"), mud("M", "pom.xml")}
	mot, err := Classificar(ctx, g, "rr", r.c100, r.c101, ms)
	if err != nil || strings.Join(mot, "|") != "M docs/README.md" {
		t.Fatal(mot, err)
	}
	mot, err = Classificar(ctx, g, "sn", r.c100, r.c101, ms[:2])
	if err != nil || strings.Join(mot, "|") != "A flyway/sql/V9.sql|M CHANGELOG.md" {
		t.Fatal(mot, err)
	}
	for _, par := range [][2]string{{"nao", r.c101}, {r.c100, "nao"}} {
		if _, err := Classificar(ctx, g, "rr", par[0], par[1], []mapaporte.Mudanca{mud("M", "pom.xml")}); err == nil {
			t.Error("commit inexistente aceito")
		}
	}
}

// checkout sintético do calculadora-rtc-go: o que a preparação lê e escreve.
func montarRaiz(t *testing.T, comCasos bool) string {
	t.Helper()
	raiz := t.TempDir()
	gravar(t, raiz, "porte/upstream.txt", "# x\nrr 1.0.0 velho V0001\nsn 1.0.2 f\n")
	gravar(t, raiz, "porte/excluidos.txt", "rr src/main/java/br/Spring.java configuração\n")
	gravar(t, raiz, "README.md", "- [calculadora-rtc-regime-regular](https://x) 1.0.0\n- [calculadora-rtc-simples-nacional](https://y) 1.0.2\n")
	gravar(t, raiz, "CHANGELOG.md", "# Changelog\n\n## Não publicado\n\n### Adicionado\n- algo\n\n## 0.1.0\n")
	gravar(t, raiz, "regular/a.go", "// Origem: rr src/main/java/br/A.java@1.0.0\npackage regular\n")
	gravar(t, raiz, "ferramentas/internal/geracao/g.go", "package geracao\n")
	gravar(t, raiz, "internal/base/dados/MANIFESTO", "velho\n")
	gravar(t, raiz, "internal/tabela/x.go", "package tabela\n")
	if comCasos {
		gravar(t, raiz, "testdata/rr-1.0.0/casos/T1.json", "{}")
	}
	return raiz
}

type chamada struct {
	dir, cmd string
	env      []string
}

func execFalso(falhar string, chamadas *[]chamada) Executor {
	return func(_ context.Context, dir string, env []string, nome string, args ...string) (string, error) {
		linha := nome + " " + strings.Join(args, " ")
		*chamadas = append(*chamadas, chamada{dir, linha, env})
		if falhar != "" && strings.Contains(linha, falhar) {
			return strings.Repeat("linha\n", 40) + "FAIL\n", errors.New("exit status 1")
		}
		return "ok\n", nil
	}
}

func decisaoSoDados(t *testing.T, r receita) Decisao {
	url := r.remoto(t, map[string]string{"refs/tags/1.0.0": r.c100, "refs/tags/1.0.1": r.c101})
	return procurarT(t, url, upstream(t, "rr 1.0.0 "+r.c100+" V0001"))
}

func TestPrepararSoDadosTudoVerdeAbrePR(t *testing.T) {
	r := montarReceita(t)
	d := decisaoSoDados(t, r)
	raiz := montarRaiz(t, true)
	saida := t.TempDir()
	var cs []chamada
	d, err := PrepararDecisao(context.Background(), Git{Dir: r.dir}, d, Opcoes{Raiz: raiz, Saida: saida, Imagem: "rfb-calc:x", Max: 5, Exec: execFalso("", &cs)})
	if err != nil {
		t.Fatal(err)
	}
	if d.Publicar != "pr" || len(d.Passos) != 6 || !tudoVerde(d.Passos) {
		t.Fatalf("%+v", d)
	}
	comandos := []string{"go test ./...", "go test ./...", "go run ./oraculo base -imagem rfb-calc:x", "go run ./oraculo subir -imagem rfb-calc:x",
		"go run ./oraculo rodar " + filepath.Join(raiz, "testdata/rr-1.0.0/casos/T1.json")}
	if len(cs) != len(comandos) {
		t.Fatalf("%v", cs)
	}
	for i, c := range comandos {
		if cs[i].cmd != c {
			t.Errorf("comando %d: %q, quero %q", i, cs[i].cmd, c)
		}
	}
	if cs[0].dir != raiz || cs[1].dir != filepath.Join(raiz, "ferramentas") || len(cs[1].env) != 1 || cs[1].env[0] != "RTC_BASE_DB="+filepath.Join(saida, "base.db") {
		t.Fatalf("%+v %+v", cs[0], cs[1])
	}
	ler := func(p string) string {
		b, err := os.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	if up := ler(filepath.Join(raiz, "porte/upstream.txt")); up != "# x\nrr 1.0.1 "+r.c101+" V0002\nsn 1.0.2 f\n" {
		t.Fatalf("%q", up)
	}
	if rd := ler(filepath.Join(raiz, "README.md")); !strings.HasPrefix(rd, "- [calculadora-rtc-regime-regular](https://x) 1.0.1\n- [calculadora-rtc-simples-nacional](https://y) 1.0.2\n") {
		t.Fatal(rd)
	}
	if cl := ler(filepath.Join(raiz, "CHANGELOG.md")); !strings.Contains(cl, "## Não publicado\n\n### Alterado\n- Base V0002 da calculadora do regime regular 1.0.1 (commit "+r.c101[:7]+"), trazida pela vigia") {
		t.Fatal(cl)
	}
	if m := ler(filepath.Join(raiz, "internal/base/dados/MANIFESTO")); !strings.Contains(m, "base\tV0002\ndata\t2026-02-01\nrr\t1.0.1 "+r.c101+"\n") {
		t.Fatal(m)
	}
	if a := ler(filepath.Join(raiz, "internal/base/dados/ALIQ.tsv")); a != "ALIQ_ID\tALIQ_VALOR\n1\t0.8\n2\t0.1\n" {
		t.Fatalf("%q", a)
	}
	for _, f := range []string{"internal/tabela/tabelas.gen.go", "internal/base/ler.gen.go"} {
		if !strings.Contains(ler(filepath.Join(raiz, f)), "V0002") {
			t.Errorf("%s sem V0002", f)
		}
	}
	pr := ler(filepath.Join(saida, "pr.md"))
	for _, w := range []string{
		"Base nova da Receita: **RR 1.0.1** (`" + r.c101[:7] + "`, 2026-02-01), só dados.",
		"o merge espera o \"sim\" do dono",
		"- Portado hoje: 1.0.0 `" + r.c100[:7] + "` (pom 1.0.0)",
		"- Classificação: **só dados**",
		"| oraculo rodar (1 casos) | ok |",
		"## Diferença de base: B0001 1.0.0 (" + r.c100[:7] + ") → V0002 1.0.1 (" + r.c101[:7] + ")",
		"| `ALIQ_VALOR` | 0.9 | 0.8 | 1 |",
	} {
		if !strings.Contains(pr, w) {
			t.Errorf("falta %q em pr.md:\n%s", w, pr)
		}
	}
	if strings.Contains(pr, "Mapa do porte") {
		t.Error("o PR de só dados não traz o mapa")
	}
	if !strings.Contains(ler(filepath.Join(saida, "mapaporte.md")), "## Mapa do porte: rr 1.0.0 → 1.0.1") || !strings.Contains(ler(filepath.Join(saida, "difbase.md")), "ALIQ") {
		t.Error("relatórios avulsos")
	}
	gravada, _ := lerDecisao(filepath.Join(saida, "decisao.json"))
	if gravada.Publicar != "pr" || len(gravada.Passos) != 6 {
		t.Fatalf("%+v", gravada)
	}
	if _, err := os.Stat(filepath.Join(saida, "base.db")); err != nil {
		t.Fatal(err)
	}
}

func TestPrepararSoDadosComFalhaAbreIssue(t *testing.T) {
	r := montarReceita(t)
	for _, c := range []struct {
		nome, falhar, imagem string
		casos                bool
		passos               int
		falhou               string
	}{
		{"teste", "go test", "img", true, 6, "go test ./... (biblioteca)"},
		{"subir", "subir", "img", true, 5, "oraculo subir"},
		{"sem casos", "", "img", false, 6, "oraculo rodar"},
		{"sem imagem", "", "", true, 4, "Diferencial contra o Java"},
	} {
		t.Run(c.nome, func(t *testing.T) {
			d := decisaoSoDados(t, r)
			saida := t.TempDir()
			var cs []chamada
			d, err := PrepararDecisao(context.Background(), Git{Dir: r.dir}, d, Opcoes{Raiz: montarRaiz(t, c.casos), Saida: saida, Imagem: c.imagem, Max: 5, Exec: execFalso(c.falhar, &cs)})
			if err != nil {
				t.Fatal(err)
			}
			if d.Publicar != "issue" || len(d.Passos) != c.passos {
				t.Fatalf("%+v", d)
			}
			b, err := os.ReadFile(filepath.Join(saida, "issue.md"))
			if err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(string(b), "| "+c.falhou+" | **falhou** |") || !strings.Contains(string(b), "## Mapa do porte") {
				t.Fatalf("%s", b)
			}
			if c.falhar != "" && !strings.Contains(string(b), "<details><summary>"+c.falhou+"</summary>\n\n```\n…\n") {
				t.Fatalf("sem a cauda da saída: %s", b)
			}
		})
	}
}

func TestPrepararCodigoNaoMexeNoCheckout(t *testing.T) {
	r := montarReceita(t)
	url := r.remoto(t, map[string]string{"refs/tags/1.0.2": r.c102})
	d := procurarT(t, url, upstream(t, "rr 1.0.0 "+r.c100+" V0001"))
	raiz := montarRaiz(t, true)
	saida := t.TempDir()
	var cs []chamada
	d, err := PrepararDecisao(context.Background(), Git{Dir: r.dir}, d, Opcoes{Raiz: raiz, Saida: saida, Imagem: "img", Max: 5, Exec: execFalso("", &cs)})
	if err != nil {
		t.Fatal(err)
	}
	if d.Publicar != "issue" || len(cs) != 0 || len(d.Passos) != 1 {
		t.Fatalf("%+v %v", d, cs)
	}
	if b, _ := os.ReadFile(filepath.Join(raiz, "porte/upstream.txt")); !strings.Contains(string(b), "rr 1.0.0 velho") {
		t.Fatal("código mexeu no checkout")
	}
	b, _ := os.ReadFile(filepath.Join(saida, "issue.md"))
	issue := string(b)
	for _, w := range []string{
		"A Receita publicou **RR 1.0.2**",
		"- Classificação: **código**: 3 mudanças fora de",
		"| M | `br/A.java` | `regular/a.go` (1.0.0) |",
		"| A | `br/Nova.java` | **sem mapeamento** |",
	} {
		if !strings.Contains(issue, w) {
			t.Errorf("falta %q em\n%s", w, issue)
		}
	}
	if strings.Index(issue, "## Mapa do porte") > strings.Index(issue, "## Diferença de base") {
		t.Error("na issue o mapa vem antes do difbase")
	}
}

func TestPrepararSemTagAbreIssue(t *testing.T) {
	r := montarReceita(t)
	url := r.remoto(t, map[string]string{"refs/tags/1.0.2": r.c102, "refs/heads/release/1.0.3": r.c103})
	d := procurarT(t, url, upstream(t, "rr 1.0.2 "+r.c102+" V0002"))
	saida := t.TempDir()
	var cs []chamada
	d, err := PrepararDecisao(context.Background(), Git{Dir: r.dir}, d, Opcoes{Raiz: montarRaiz(t, true), Saida: saida, Imagem: "img", Exec: execFalso("", &cs)})
	if err != nil || d.Publicar != "issue" || len(cs) != 0 {
		t.Fatal(d, err, cs)
	}
	b, _ := os.ReadFile(filepath.Join(saida, "issue.md"))
	if !strings.Contains(string(b), "RR 1.0.3 (sem tag)") || !strings.Contains(string(b), "> **Sem tag.**") {
		t.Fatal(string(b))
	}
}

func TestPrepararBaseQueNaoGeraAbreIssue(t *testing.T) {
	r := montarReceita(t)
	gitT(t, r.dir, "2026-05-01", "checkout", "-q", "-b", "quebrada", r.c101)
	gravar(t, r.dir, "pom.xml", pom("1.0.9"))
	gravar(t, r.dir, "flyway/sql/manutencao/V0009__ruim.sql", "ISTO NÃO É SQL;\n")
	gitT(t, r.dir, "2026-05-01", "add", ".")
	gitT(t, r.dir, "2026-05-01", "commit", "-q", "-m", "ruim")
	ruim := gitT(t, r.dir, "2026-05-01", "rev-parse", "HEAD")
	url := r.remoto(t, map[string]string{"refs/tags/1.0.9": ruim})
	d := procurarT(t, url, upstream(t, "rr 1.0.1 "+r.c101+" V0002"))
	saida := t.TempDir()
	var cs []chamada
	d, err := PrepararDecisao(context.Background(), Git{Dir: r.dir}, d, Opcoes{Raiz: montarRaiz(t, true), Saida: saida, Imagem: "img", Exec: execFalso("", &cs)})
	if err != nil || d.Publicar != "issue" || d.Passos[0].OK || !strings.Contains(d.Passos[0].Saida, "V0009__ruim.sql") || len(cs) != 0 {
		t.Fatalf("%+v %v", d, err)
	}
}

func TestPrepararSimplesNacional(t *testing.T) {
	r := montarReceita(t)
	d := Decisao{Calc: "sn", Acao: "codigo", Portado: Versao{Tag: "1.0.0", Commit: r.c100}, Novo: &Versao{Tag: "1.0.2", Commit: r.c102, Numero: "1.0.2"},
		Mudancas: []mapaporte.Mudanca{mud("M", "src/main/java/br/A.java")}, Motivos: []string{"M src/main/java/br/A.java"}}
	saida := t.TempDir()
	d, err := PrepararDecisao(context.Background(), Git{Dir: r.dir}, d, Opcoes{Raiz: montarRaiz(t, false), Saida: saida, Exec: execFalso("", new([]chamada))})
	if err != nil || d.Publicar != "issue" || len(d.Passos) != 0 {
		t.Fatal(d, err)
	}
	b, _ := os.ReadFile(filepath.Join(saida, "issue.md"))
	if !strings.Contains(string(b), "calculadora-rtc-simples-nacional") || strings.Contains(string(b), "Diferença de base") || strings.Contains(string(b), "## Passos") {
		t.Fatal(string(b))
	}
}

func TestRelatorioAuxiliares(t *testing.T) {
	if got := Limitar("abc", 10); got != "abc" {
		t.Fatal(got)
	}
	longo := strings.Repeat("linha de texto\n", 10000)
	got := Limitar(longo, LimiteCorpo)
	if len(got) > LimiteCorpo || !strings.HasSuffix(got, "`mapaporte.md`.)_\n") || !strings.Contains(got, "linha de texto\n\n_(cortado") {
		t.Fatalf("%d %q", len(got), got[len(got)-200:])
	}
	if rotuloNumero(Versao{Numero: "1"}) != "1 (sem tag)" || rotuloNumero(Versao{}) != "(sem tag)" || rotuloNumero(Versao{Tag: "2", Numero: "1"}) != "2" {
		t.Fatal("rotuloNumero")
	}
	if resumo([]string{"a", "b", "c"}, 2) != "a; b; e mais 1" || resumo([]string{"a"}, 2) != "a" {
		t.Fatal("resumo")
	}
	if nArq(1) != "1 mudança" || nArq(2) != "2 mudanças" || vazio("") != "?" || (Versao{Commit: "abc"}).Curto() != "abc" {
		t.Fatal("auxiliares")
	}
	if _, err := TrocarUpstream("sn 1 x\n", "1", "c", "V"); err == nil {
		t.Fatal("upstream sem rr aceito")
	}
	if _, err := EntradaChangelog("# x\n", "i"); err == nil {
		t.Fatal("changelog sem seção aceito")
	}
	cl, _ := EntradaChangelog("## Não publicado\n\n### Alterado\n- velho\n\n## 0.1.0\n### Alterado\n", "novo")
	if cl != "## Não publicado\n\n### Alterado\n- novo\n- velho\n\n## 0.1.0\n### Alterado\n" {
		t.Fatalf("%q", cl)
	}
	cl, _ = EntradaChangelog("## Não publicado\n\n## 0.1.0\n### Alterado\n", "novo")
	if cl != "## Não publicado\n\n### Alterado\n- novo\n\n## 0.1.0\n### Alterado\n" {
		t.Fatalf("%q", cl)
	}
	if cauda("a\nb\nc\n", 2) != "…\nb\nc" || cauda("a\n", 2) != "a" {
		t.Fatal("cauda")
	}
	if _, err := lerDecisao(filepath.Join(t.TempDir(), "nao.json")); err == nil {
		t.Fatal("decisão ausente aceita")
	}
}

func TestCopiar(t *testing.T) {
	raiz := montarRaiz(t, false)
	gravar(t, raiz, ".git/HEAD", "x")
	gravar(t, raiz, "ferramentas/target/lixo", "x")
	os.Symlink("README.md", filepath.Join(raiz, "elo"))
	dst, err := copiar(raiz)
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(dst)
	if b, err := os.ReadFile(filepath.Join(dst, "porte/upstream.txt")); err != nil || !strings.Contains(string(b), "rr 1.0.0") {
		t.Fatal(err)
	}
	for _, p := range []string{".git", "ferramentas/target", "elo"} {
		if _, err := os.Lstat(filepath.Join(dst, p)); err == nil {
			t.Errorf("%s copiado", p)
		}
	}
	if _, err := copiar(filepath.Join(raiz, "nao")); err == nil {
		t.Error("raiz ausente aceita")
	}
}

func mud(status, caminho string) mapaporte.Mudanca {
	return mapaporte.Mudanca{Status: status, Caminho: caminho}
}

func TestTudoVerde(t *testing.T) {
	if tudoVerde(nil) || !tudoVerde([]Passo{{OK: true}}) || tudoVerde([]Passo{{OK: true}, {}}) {
		t.Fatal("tudoVerde")
	}
}

func TestEntradaChangelogSemLinhaEmBranco(t *testing.T) {
	cl, _ := EntradaChangelog("## Não publicado\n### Alterado\n## 0.1.0\n", "novo")
	if cl != "## Não publicado\n### Alterado\n- novo\n## 0.1.0\n" {
		t.Fatalf("%q", cl)
	}
	if cauda("a\nb\n", 2) != "a\nb" {
		t.Fatal("cauda com n linhas exatas")
	}
}

func TestPrepararCloneBuscaNoQueJaExiste(t *testing.T) {
	r := montarReceita(t)
	ctx := context.Background()
	clone := filepath.Join(t.TempDir(), "clone")
	um := r.remoto(t, map[string]string{"refs/heads/main": r.c100})
	if _, err := Preparar(ctx, clone, um, []Ref{{"refs/heads/main", r.c100}}); err != nil {
		t.Fatal(err)
	}
	g := Git{Dir: clone}
	if g.ok(ctx, "cat-file", "-e", r.c101+"^{commit}") {
		t.Fatal("o clone já tinha o commit futuro")
	}
	// O remoto ganhou uma tag: a segunda rodada reusa o clone e busca só as refs pedidas.
	dois := r.remoto(t, map[string]string{"refs/heads/main": r.c100, "refs/tags/1.0.1": r.c101})
	if _, err := Preparar(ctx, clone, dois, []Ref{{"refs/tags/1.0.1", r.c101}}); err != nil {
		t.Fatal(err)
	}
	if !g.ok(ctx, "cat-file", "-e", r.c101+"^{commit}") {
		t.Fatal("não buscou a tag nova")
	}
	if _, err := Preparar(ctx, clone, filepath.Join(t.TempDir(), "sumiu.git"), nil); err != nil {
		t.Fatal("sem refs não busca nada:", err)
	}
	if _, err := Preparar(ctx, filepath.Join(t.TempDir(), "x"), filepath.Join(t.TempDir(), "sumiu.git"), nil); err == nil || !strings.Contains(err.Error(), "git clone") {
		t.Fatal("clone de remoto ausente:", err)
	}
}

func TestOrdenar(t *testing.T) {
	cs := []string{"a", "b", "c", "d"}
	ordenar(cs, map[string]string{"a": "1.7.3", "b": "1.7.3", "c": "1.7.3", "d": "1.7.3"}, map[string]int64{"a": 30, "b": 10, "c": 20, "d": 10})
	if strings.Join(cs, "") != "bdca" {
		t.Fatal(cs)
	}
	ordenar(cs, map[string]string{"a": "1.7.10", "b": "1.7.9", "c": "1.6.2", "d": "1.7.9"}, map[string]int64{"a": 1, "b": 30, "c": 99, "d": 10})
	if strings.Join(cs, "") != "cdba" {
		t.Fatal(cs)
	}
	if compararVersao("1.7.0", "1.7") != 1 {
		t.Fatal("compararVersao com a mais longa primeiro")
	}
}

func TestCodigoComUmArquivoSo(t *testing.T) {
	r := montarReceita(t)
	gitT(t, r.dir, "2026-05-01", "checkout", "-q", "-b", "um", r.c101)
	gravar(t, r.dir, "src/main/java/br/A.java", "class A { int y; }\n")
	gitT(t, r.dir, "2026-05-01", "add", ".")
	gitT(t, r.dir, "2026-05-01", "commit", "-q", "-m", "só A.java")
	um := gitT(t, r.dir, "2026-05-01", "rev-parse", "HEAD")
	url := r.remoto(t, map[string]string{"refs/tags/1.0.1": r.c101, "refs/heads/release/x": um})
	d := procurarT(t, url, upstream(t, "rr 1.0.1 "+r.c101+" V0002"))
	if d.Acao != "codigo" || len(d.Motivos) != 1 || d.Novo.Commit != um {
		t.Fatalf("%+v", d)
	}
}

// N2 da revisão: um ramo de versão antiga que ganha commit mais novo não esconde a versão nova nem vira novidade
// depois que ela é portada.
func TestRamoAntigoMaisRecenteNaoEscondeVersaoNova(t *testing.T) {
	r := montarReceita(t)
	gitT(t, r.dir, "2026-06-01", "checkout", "-q", "-b", "antigo", r.c100)
	gravar(t, r.dir, "pom.xml", pom("1.0.0.1"))
	gitT(t, r.dir, "2026-06-01", "add", ".")
	gitT(t, r.dir, "2026-06-01", "commit", "-q", "-m", "correção na 1.0.0")
	antigo := gitT(t, r.dir, "2026-06-01", "rev-parse", "HEAD")
	url := r.remoto(t, map[string]string{"refs/heads/main": r.c102, "refs/tags/1.0.2": r.c102, "refs/heads/release/1_0_0_1": antigo})

	d := procurarT(t, url, upstream(t, "rr 1.0.1 "+r.c101+" V0002"))
	if d.Novo == nil || d.Novo.Commit != r.c102 || len(d.Outros) != 0 || len(d.Antigos) != 1 || d.Antigos[0].Commit != antigo || d.Antigos[0].Numero != "1.0.0.1" {
		t.Fatalf("%+v", d)
	}
	d = procurarT(t, url, upstream(t, "rr 1.0.2 "+r.c102+" V0002"))
	if d.Acao != "nada" || d.Novo != nil || len(d.Antigos) != 1 {
		t.Fatalf("depois de portada a 1.0.2: %+v", d)
	}
}

// N4 da revisão: a dependência com o mesmo número do projeto que muda junto não é "só o número".
func TestSoNumeroMudouSoOProjeto(t *testing.T) {
	com := func(proj, dep string) string {
		return "<project>\n  <parent><version>4.1.2</version></parent>\n  <version>" + proj + "</version>\n  <dependencies><dependency><version>" + dep + "</version></dependency></dependencies>\n</project>\n"
	}
	if !SoNumeroMudou([]byte(com("1.7.3", "1.7.3")), []byte(com("1.7.4", "1.7.3"))) {
		t.Error("só o projeto mudou")
	}
	if SoNumeroMudou([]byte(com("1.7.3", "1.7.3")), []byte(com("1.7.4", "1.7.4"))) {
		t.Error("dependência mudou junto com o projeto")
	}
	if SoNumeroMudou([]byte("<project><version></version></project>"), []byte("<project><version></version></project>")) ||
		SoNumeroMudou([]byte("<project><version/></project>"), []byte("<project><version/></project>")) ||
		SoNumeroMudou([]byte("<project><version>1"), []byte("<project><version>1")) {
		t.Error("versão vazia ou pom quebrado")
	}
}

// N5 da revisão: preparar duas vezes na mesma pasta dá o mesmo resultado.
func TestPrepararDeNovoNaMesmaPasta(t *testing.T) {
	r := montarReceita(t)
	d := decisaoSoDados(t, r)
	saida := t.TempDir()
	ctx := context.Background()
	var cs []chamada
	primeira, err := PrepararDecisao(ctx, Git{Dir: r.dir}, d, Opcoes{Raiz: montarRaiz(t, true), Saida: saida, Exec: execFalso("", &cs)})
	if err != nil || primeira.Publicar != "issue" {
		t.Fatal(primeira, err)
	}
	segunda, err := PrepararDecisao(ctx, Git{Dir: r.dir}, primeira, Opcoes{Raiz: montarRaiz(t, true), Saida: saida, Imagem: "img", Exec: execFalso("", &cs)})
	if err != nil {
		t.Fatal(err)
	}
	if segunda.Publicar != "pr" || len(segunda.Passos) != 6 {
		t.Fatalf("passos da primeira somaram: %+v", segunda.Passos)
	}
	if _, err := os.Stat(filepath.Join(saida, "issue.md")); !os.IsNotExist(err) {
		t.Fatal("issue.md da primeira ficou")
	}
	os.Remove(filepath.Join(saida, "pr.md"))
	gravar(t, saida, "pr.md/x", "")
	if _, err := PrepararDecisao(ctx, Git{Dir: r.dir}, d, Opcoes{Raiz: montarRaiz(t, true), Saida: saida, Exec: execFalso("", &cs)}); err == nil {
		t.Fatal("não conseguir apagar a saída velha não é erro?")
	}
}

func TestAssinatura(t *testing.T) {
	base := Decisao{Calc: "rr", Acao: "so-dados", Publicar: "issue", Novo: &Versao{Commit: "c"}, Passos: []Passo{{Nome: "a", OK: true}, {Nome: "b"}}}
	a := Assinatura(base)
	if len(a) != 16 || Assinatura(base) != a {
		t.Fatal(a)
	}
	muda := []func(d *Decisao){
		func(d *Decisao) { d.Calc = "sn" },
		func(d *Decisao) { d.Novo = &Versao{Commit: "d"} },
		func(d *Decisao) { d.Acao = "codigo" },
		func(d *Decisao) { d.Publicar = "pr" },
		func(d *Decisao) { d.SemTag = true },
		func(d *Decisao) { d.Passos = []Passo{{Nome: "a", OK: true}, {Nome: "b", OK: true}} },
		func(d *Decisao) { d.Passos = []Passo{{Nome: "a", OK: true}} },
	}
	for i, f := range muda {
		d := base
		f(&d)
		if Assinatura(d) == a {
			t.Errorf("mudança %d não mudou a assinatura", i)
		}
	}
	d := base
	d.Assinatura = a
	if !strings.HasPrefix(Corpo(d, Relatorios{}), "<!-- vigia:"+a+" -->\n") {
		t.Fatal("a assinatura vai no topo do corpo, onde o corte não chega")
	}
}

// N6 da revisão: build da imagem que falha vira passo vermelho com o motivo, e a issue sai.
func TestPrepararComBuildDaImagemFalho(t *testing.T) {
	r := montarReceita(t)
	d := decisaoSoDados(t, r)
	saida := t.TempDir()
	d, err := PrepararDecisao(context.Background(), Git{Dir: r.dir}, d, Opcoes{Raiz: montarRaiz(t, true), Saida: saida, SemImagem: "o build falhou", Exec: execFalso("", new([]chamada))})
	if err != nil || d.Publicar != "issue" {
		t.Fatal(d, err)
	}
	ultimo := d.Passos[len(d.Passos)-1]
	if ultimo.OK || ultimo.Saida != "não rodou: o build falhou" {
		t.Fatalf("%+v", ultimo)
	}
	if semImagem(Opcoes{}) != "sem imagem do oráculo (-imagem)" {
		t.Fatal("motivo padrão")
	}
}
