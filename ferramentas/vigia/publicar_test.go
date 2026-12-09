// SPDX-License-Identifier: MIT

package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// gh e git falsos: anotam a chamada num log e respondem o JSON das variáveis GH_ISSUES e GH_PRS.
const ghFalso = `#!/usr/bin/env bash
echo "gh $*" >> "$LOG"
case "$1 $2" in
"issue list") printf '%s' "${GH_ISSUES:-[]}" ;;
"pr list") printf '%s' "${GH_PRS:-[]}" ;;
esac
`

const gitFalso = `#!/usr/bin/env bash
echo "git $*" >> "$LOG"
`

func rodarPublicar(t *testing.T, decisao string, env ...string) (string, error) {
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
	chamadas := strings.ReplaceAll(string(b), saida, "SAIDA")
	t.Logf("saída:\n%s", out)
	return chamadas, err
}

const decisaoIssue = `{"calc":"rr","acao":"codigo","titulo":"RR 1.7.4: porte","publicar":"issue"}`
const decisaoPR = `{"calc":"rr","acao":"so-dados","novo":{"tag":"1.7.4","commit":"c"},"titulo":"RR 1.7.4: porte","branch":"vigia/rr-1.7.4","publicar":"pr"}`

func TestPublicarNada(t *testing.T) {
	log, err := rodarPublicar(t, `{"publicar":"nada"}`)
	if err != nil || log != "" {
		t.Fatalf("%v %q", err, log)
	}
}

func TestPublicarIssueNova(t *testing.T) {
	log, err := rodarPublicar(t, decisaoIssue, `GH_ISSUES=[{"number":3,"title":"RR 1.7.3: porte"},{"number":4,"title":"RR 1.7.4: porte (outra)"}]`)
	if err != nil {
		t.Fatal(err)
	}
	want := "gh issue list --state open --limit 200 --json number,title\ngh issue create --title RR 1.7.4: porte --body-file SAIDA/issue.md\n"
	if log != want {
		t.Fatalf("%q", log)
	}
}

func TestPublicarIssueDeNovoComenta(t *testing.T) {
	log, err := rodarPublicar(t, decisaoIssue, `GH_ISSUES=[{"number":3,"title":"RR 1.7.3: porte"},{"number":7,"title":"RR 1.7.4: porte"},{"number":9,"title":"RR 1.7.4: porte"}]`)
	if err != nil {
		t.Fatal(err)
	}
	want := "gh issue list --state open --limit 200 --json number,title\ngh issue comment 7 --body-file SAIDA/issue.md\n"
	if log != want {
		t.Fatalf("%q", log)
	}
}

func TestPublicarPRNovo(t *testing.T) {
	log, err := rodarPublicar(t, decisaoPR)
	if err != nil {
		t.Fatal(err)
	}
	want := "git checkout -B vigia/rr-1.7.4\n" +
		"git add -A internal porte README.md CHANGELOG.md\n" +
		"git -c user.name=github-actions[bot] -c user.email=41898282+github-actions[bot]@users.noreply.github.com commit -q -m RR 1.7.4: base nova (só dados) -m Gerado pela vigia (ferramentas/vigia).\n" +
		"git push --force origin vigia/rr-1.7.4\n" +
		"gh pr list --state open --head vigia/rr-1.7.4 --json number\n" +
		"gh pr create --base main --head vigia/rr-1.7.4 --title RR 1.7.4: base nova (só dados) --body-file SAIDA/pr.md\n"
	if log != want {
		t.Fatalf("%q", log)
	}
}

func TestPublicarPRDeNovoAtualiza(t *testing.T) {
	log, err := rodarPublicar(t, decisaoPR, `GH_PRS=[{"number":12}]`)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasSuffix(log, "gh pr list --state open --head vigia/rr-1.7.4 --json number\n"+
		"gh pr edit 12 --body-file SAIDA/pr.md\n"+
		"gh pr comment 12 --body A vigia rodou de novo e atualizou a branch `vigia/rr-1.7.4`.\n") || strings.Contains(log, "pr create") {
		t.Fatalf("%q", log)
	}
}

func TestPublicarDesconhecido(t *testing.T) {
	if _, err := rodarPublicar(t, `{"publicar":"talvez"}`); err == nil {
		t.Fatal("publicar desconhecido aceito")
	}
}
