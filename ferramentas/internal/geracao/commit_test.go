// SPDX-License-Identifier: MIT

package geracao

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func gitT(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
	cmd.Env = append(os.Environ(), "GIT_AUTHOR_DATE=2026-03-04T10:00:00Z", "GIT_COMMITTER_DATE=2026-03-04T10:00:00Z",
		"GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@t", "GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@t", "GIT_CONFIG_GLOBAL=/dev/null")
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

func TestGerarDoCommit(t *testing.T) {
	clone := t.TempDir()
	gitT(t, clone, "init", "-q")
	gravar(t, clone, "README.md", "x\n")
	gitT(t, clone, "add", ".")
	gitT(t, clone, "commit", "-q", "-m", "sem flyway")
	gravar(t, clone, "flyway/flyway-pro.conf", "flyway.locations=filesystem:./flyway/sql\n")
	gravar(t, clone, "flyway/sql/B0001__t.sql", "CREATE TABLE T (ID INTEGER PRIMARY KEY, V TEXT);\nINSERT INTO T VALUES (1, 'a');\n")
	gitT(t, clone, "add", ".")
	gitT(t, clone, "commit", "-q", "-m", "um")
	gitT(t, clone, "tag", "1.0")
	gravar(t, clone, "flyway/sql/V0002__t.sql", "INSERT INTO T VALUES (2, 'b');\n")
	gitT(t, clone, "add", ".")
	gitT(t, clone, "commit", "-q", "-m", "dois")
	gravar(t, clone, "flyway/sql/V0003__sujo.sql", "isto não é SQL;\n") // fora do commit: não pode entrar
	cabeca := gitT(t, clone, "rev-parse", "HEAD")
	raiz := "../../.."
	ctx := context.Background()

	r, err := GerarDoCommit(ctx, clone, "1.0", "1.0", "2026-01-02", raiz)
	if err != nil {
		t.Fatal(err)
	}
	r.DB.Close()
	if r.Versao != "B0001" || r.Scripts != 1 || r.Commit != gitT(t, clone, "rev-parse", "1.0") || len(r.Arquivos) != 1 || r.Arquivos[0].Linhas != 1 {
		t.Fatalf("%+v", r)
	}
	if !strings.Contains(string(r.Manifesto), "data\t2026-01-02\nrr\t1.0 "+r.Commit+"\n") {
		t.Fatalf("%s", r.Manifesto)
	}

	r, err = GerarDoCommit(ctx, clone, "HEAD", "ponta", "", raiz)
	if err != nil {
		t.Fatal(err)
	}
	r.DB.Close()
	if r.Versao != "V0002" || r.Commit != cabeca || string(r.Arquivos[0].Bytes) != "ID\tV\n1\ta\n2\tb\n" {
		t.Fatalf("%+v %q", r, r.Arquivos[0].Bytes)
	}
	if !strings.Contains(string(r.Manifesto), "data\t2026-03-04\nrr\tponta "+cabeca+"\n") {
		t.Fatalf("sem -data usa a data do commit: %s", r.Manifesto)
	}
	if st := gitT(t, clone, "status", "--porcelain"); st != "?? flyway/sql/V0003__sujo.sql" || gitT(t, clone, "rev-parse", "HEAD") != cabeca {
		t.Fatalf("o clone mudou: %q", st)
	}

	for _, ref := range []string{"nao-existe", "HEAD~2"} {
		if _, err := GerarDoCommit(ctx, clone, ref, ref, "2026-01-01", raiz); err == nil {
			t.Errorf("%s: sem erro", ref)
		}
	}
	if _, err := GerarDoCommit(ctx, t.TempDir(), "HEAD", "x", "", raiz); err == nil {
		t.Error("pasta sem git aceita")
	}
	if _, err := GerarDoCommit(ctx, clone, "HEAD", "x", "ontem", raiz); err == nil {
		t.Error("data ruim aceita")
	}
}
