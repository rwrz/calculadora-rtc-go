// SPDX-License-Identifier: MIT

package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// gh e git falsos: anotam a chamada num log e respondem o JSON das variáveis de ambiente.
const ghFalso = `#!/usr/bin/env bash
echo "gh $*" >> "$LOG"
case "$1 $2" in
"issue list") if [[ "$*" == *"--state open"* ]]; then printf '%s' "${GH_ABERTAS:-[]}"; else printf '%s' "${GH_ISSUES:-[]}"; fi ;;
"issue view"|"pr view") if [ -n "${GH_VIEW_ARQ:-}" ]; then cat "$GH_VIEW_ARQ"; else printf '%s' "${GH_VIEW:-{\"body\":\"\",\"comments\":[]\}}"; fi ;;
"issue create") echo "https://github.com/x/y/issues/42" ;;
"pr list") printf '%s' "${GH_PRS:-[]}" ;;
esac
`

const gitFalso = `#!/usr/bin/env bash
echo "git $*" >> "$LOG"
`

func rodarPublicar(t *testing.T, decisao string, env ...string) (string, string, error) {
	t.Helper()
	if _, err := exec.LookPath("jq"); err != nil {
		t.Skip("sem jq")
	}
	bin, saida := t.TempDir(), t.TempDir()
	gravar(t, bin, "gh", ghFalso)
	gravar(t, bin, "git", gitFalso)
	os.Chmod(filepath.Join(bin, "gh"), 0o755)
	os.Chmod(filepath.Join(bin, "git"), 0o755)
	gravar(t, saida, "decisao.json", decisao)
	log := filepath.Join(t.TempDir(), "log")
	cmd := exec.Command("bash", "publicar.sh", saida)
	cmd.Env = append(append(os.Environ(), "PATH="+bin+":"+os.Getenv("PATH"), "LOG="+log), env...)
	out, err := cmd.CombinedOutput()
	b, _ := os.ReadFile(log)
	return strings.ReplaceAll(string(b), saida, "SAIDA"), string(out), err
}

const decisaoIssue = `{"calc":"rr","acao":"codigo","novo":{"tag":"1.7.4","numero":"1.7.4","commit":"c"},"titulo":"RR 1.7.4: porte","publicar":"issue","assinatura":"abc"}`
const decisaoSemTag = `{"calc":"rr","acao":"codigo","novo":{"numero":"1.7.4","commit":"c"},"sem_tag":true,"titulo":"RR 1.7.4 (sem tag, c): porte","publicar":"issue","assinatura":"abc"}`
const decisaoPR = `{"calc":"rr","acao":"so-dados","novo":{"tag":"1.7.4","numero":"1.7.4","commit":"c"},"titulo":"RR 1.7.4: porte","branch":"vigia/rr-1.7.4","publicar":"pr","assinatura":"abc"}`

const listaIssue = "gh issue list --state all --limit 500 --json number,title,state\n"
const listaAbertas = "gh issue list --state open --limit 500 --json number,title\n"
const passosGit = "git checkout -B vigia/rr-1.7.4\n" +
	"git add -A internal porte README.md CHANGELOG.md\n" +
	"git -c user.name=github-actions[bot] -c user.email=41898282+github-actions[bot]@users.noreply.github.com commit -q -m RR 1.7.4: base nova (só dados) -m Gerado pela vigia (ferramentas/vigia).\n" +
	"git push --force origin vigia/rr-1.7.4\n"
const listaPR = "gh pr list --state all --head vigia/rr-1.7.4 --json number,state\n"

func conferirLog(t *testing.T, log, want string) {
	t.Helper()
	if log != want {
		t.Fatalf("chamadas:\n%s\nquero:\n%s", log, want)
	}
}

func TestPublicarNada(t *testing.T) {
	log, _, err := rodarPublicar(t, `{"publicar":"nada"}`)
	if err != nil || log != "" {
		t.Fatalf("%v %q", err, log)
	}
}

func TestPublicarIssueNova(t *testing.T) {
	log, _, err := rodarPublicar(t, decisaoIssue, `GH_ISSUES=[{"number":3,"title":"RR 1.7.3: porte","state":"OPEN"},{"number":4,"title":"RR 1.7.4: porte (outra)","state":"OPEN"}]`)
	if err != nil {
		t.Fatal(err)
	}
	conferirLog(t, log, listaIssue+"gh issue create --title RR 1.7.4: porte --body-file SAIDA/issue.md\n"+listaAbertas)
}

func TestPublicarIssueComDecisaoNovaComenta(t *testing.T) {
	log, _, err := rodarPublicar(t, decisaoIssue, `GH_ISSUES=[{"number":7,"title":"RR 1.7.4: porte","state":"OPEN"},{"number":9,"title":"RR 1.7.4: porte","state":"OPEN"}]`,
		`GH_VIEW={"body":"<!-- vigia:velha -->","comments":[{"body":"outra coisa"}]}`)
	if err != nil {
		t.Fatal(err)
	}
	conferirLog(t, log, listaIssue+"gh issue view 7 --json body,comments\ngh issue comment 7 --body-file SAIDA/issue.md\n"+listaAbertas)
}

func TestPublicarIssueSemMudancaNaoComenta(t *testing.T) {
	log, out, err := rodarPublicar(t, decisaoIssue, `GH_ISSUES=[{"number":7,"title":"RR 1.7.4: porte","state":"OPEN"}]`,
		`GH_VIEW={"body":"<!-- vigia:velha -->","comments":[{"body":"<!-- vigia:abc -->\nA Receita..."}]}`)
	if err != nil {
		t.Fatal(err)
	}
	conferirLog(t, log, listaIssue+"gh issue view 7 --json body,comments\n"+listaAbertas)
	if !strings.Contains(out, "já diz isto") {
		t.Fatal(out)
	}
}

func TestPublicarIssueFechadaNaoVolta(t *testing.T) {
	log, out, err := rodarPublicar(t, decisaoIssue, `GH_ISSUES=[{"number":5,"title":"RR 1.7.4: porte","state":"CLOSED"}]`)
	if err != nil {
		t.Fatal(err)
	}
	conferirLog(t, log, listaIssue+listaAbertas)
	if !strings.Contains(out, "#5") || !strings.Contains(out, "decisão do dono") {
		t.Fatal(out)
	}
}

func TestPublicarTagChegouFechaIssueSemTag(t *testing.T) {
	abertas := `GH_ABERTAS=[{"number":11,"title":"RR 1.7.4 (sem tag, abc1234): porte"},{"number":12,"title":"RR 1.7.5 (sem tag, def): porte"},{"number":13,"title":"RR 1.7.4 (sem tag, x): outra"},{"number":14,"title":"SN 1.7.4 (sem tag, y): porte"}]`
	log, _, err := rodarPublicar(t, decisaoIssue, abertas)
	if err != nil {
		t.Fatal(err)
	}
	conferirLog(t, log, listaIssue+"gh issue create --title RR 1.7.4: porte --body-file SAIDA/issue.md\n"+listaAbertas+
		"gh issue close 11 --comment A tag 1.7.4 chegou; o porte segue em https://github.com/x/y/issues/42.\n")
	// Ainda sem tag: não fecha nada (nem a si mesma).
	log, _, err = rodarPublicar(t, decisaoSemTag, abertas)
	if err != nil {
		t.Fatal(err)
	}
	conferirLog(t, log, listaIssue+"gh issue create --title RR 1.7.4 (sem tag, c): porte --body-file SAIDA/issue.md\n")
}

func TestPublicarPRNovo(t *testing.T) {
	log, _, err := rodarPublicar(t, decisaoPR, `GH_ABERTAS=[{"number":11,"title":"RR 1.7.4 (sem tag, abc1234): porte"}]`)
	if err != nil {
		t.Fatal(err)
	}
	conferirLog(t, log, listaPR+passosGit+
		"gh pr create --base main --head vigia/rr-1.7.4 --title RR 1.7.4: base nova (só dados) --body-file SAIDA/pr.md\n"+
		listaAbertas+"gh issue close 11 --comment A tag 1.7.4 chegou; o porte segue em o PR da branch `vigia/rr-1.7.4`.\n")
}

func TestPublicarPRComDecisaoNovaAtualiza(t *testing.T) {
	log, _, err := rodarPublicar(t, decisaoPR, `GH_PRS=[{"number":12,"state":"OPEN"}]`, `GH_VIEW={"body":"<!-- vigia:velha -->","comments":[]}`)
	if err != nil {
		t.Fatal(err)
	}
	conferirLog(t, log, listaPR+"gh pr view 12 --json body,comments\n"+passosGit+
		"gh pr edit 12 --body-file SAIDA/pr.md\n"+
		"gh pr comment 12 --body A vigia rodou de novo, a decisão mudou e a branch `vigia/rr-1.7.4` foi atualizada.\n"+listaAbertas)
}

func TestPublicarPRSemMudancaNaoMexe(t *testing.T) {
	log, _, err := rodarPublicar(t, decisaoPR, `GH_PRS=[{"number":12,"state":"OPEN"}]`, `GH_VIEW={"body":"<!-- vigia:abc -->\nBase nova","comments":[]}`)
	if err != nil {
		t.Fatal(err)
	}
	conferirLog(t, log, listaPR+"gh pr view 12 --json body,comments\n"+listaAbertas)
}

func TestPublicarPRFechadoNaoVolta(t *testing.T) {
	log, out, err := rodarPublicar(t, decisaoPR, `GH_PRS=[{"number":8,"state":"CLOSED"}]`)
	if err != nil {
		t.Fatal(err)
	}
	conferirLog(t, log, listaPR+listaAbertas)
	if !strings.Contains(out, "#8") {
		t.Fatal(out)
	}
	// Fechado e depois reaberto em outro PR da mesma branch: o aberto manda.
	log, _, err = rodarPublicar(t, decisaoPR, `GH_PRS=[{"number":8,"state":"CLOSED"},{"number":9,"state":"OPEN"}]`, `GH_VIEW={"body":"x","comments":[]}`)
	if err != nil || !strings.Contains(log, "gh pr edit 9") {
		t.Fatal(log, err)
	}
}

func TestPublicarDesconhecido(t *testing.T) {
	if _, _, err := rodarPublicar(t, `{"publicar":"talvez"}`); err == nil {
		t.Fatal("publicar desconhecido aceito")
	}
}

// N3a da 2ª revisão: issue grande (corpo e comentários longos) com a assinatura no começo. Um grep -q saía cedo, o
// jq levava SIGPIPE e, com pipefail, a vigia comentava de novo.
func TestPublicarIssueGrandeSemMudancaNaoComenta(t *testing.T) {
	longo := strings.Repeat("linha da tabela do difbase | x | y |\\n", 30000)
	var b strings.Builder
	b.WriteString(`{"body":"<!-- vigia:abc -->\n` + longo + `","comments":[`)
	for i := range 50 {
		if i > 0 {
			b.WriteString(",")
		}
		b.WriteString(`{"body":"` + longo + `"}`)
	}
	b.WriteString("]}")
	arq := filepath.Join(t.TempDir(), "view.json")
	if err := os.WriteFile(arq, []byte(b.String()), 0o644); err != nil {
		t.Fatal(err)
	}
	for i := range 3 {
		log, out, err := rodarPublicar(t, decisaoIssue, `GH_ISSUES=[{"number":7,"title":"RR 1.7.4: porte","state":"OPEN"}]`, "GH_VIEW_ARQ="+arq)
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(log, "issue comment") || !strings.Contains(out, "já diz isto") {
			t.Fatalf("rodada %d comentou de novo:\n%s", i, log)
		}
	}
}
