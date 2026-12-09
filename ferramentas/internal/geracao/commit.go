// SPDX-License-Identifier: MIT

package geracao

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"strings"
)

// GerarDoCommit gera a base de um commit (ou tag) do clone sem mexer nele: extrai só a pasta flyway/ daquele commit
// com git archive numa pasta temporária. rotulo vai na linha "rr" do MANIFESTO (a tag ou o próprio ref). Se data
// é vazia, usa a data do commit.
func GerarDoCommit(ctx context.Context, clone, ref, rotulo, data, raiz string) (*Resultado, error) {
	commit, err := git(ctx, clone, "rev-parse", "--verify", ref+"^{commit}")
	if err != nil {
		return nil, err
	}
	if data == "" {
		if data, err = git(ctx, clone, "log", "-1", "--format=%cs", commit); err != nil {
			return nil, err
		}
	}
	tmp, err := os.MkdirTemp("", "geracao-*")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(tmp)
	arquivo := exec.CommandContext(ctx, "git", "-C", clone, "archive", "--format=tar", commit, "flyway")
	tar := exec.CommandContext(ctx, "tar", "-x", "-C", tmp)
	var erroGit, erroTar bytes.Buffer
	arquivo.Stderr, tar.Stderr = &erroGit, &erroTar
	if tar.Stdin, err = arquivo.StdoutPipe(); err != nil {
		return nil, err
	}
	if err := tar.Start(); err != nil {
		return nil, err
	}
	errArq := arquivo.Run()
	errTar := tar.Wait()
	if errArq != nil {
		return nil, fmt.Errorf("git archive %s: %v: %s", ref, errArq, strings.TrimSpace(erroGit.String()))
	}
	if errTar != nil {
		return nil, fmt.Errorf("tar: %v: %s", errTar, strings.TrimSpace(erroTar.String()))
	}
	return gerar(ctx, tmp, rotulo, data, raiz, commit)
}

func git(ctx context.Context, dir string, args ...string) (string, error) {
	var erro bytes.Buffer
	cmd := exec.CommandContext(ctx, "git", append([]string{"-C", dir}, args...)...)
	cmd.Stderr = &erro
	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("git %s: %v: %s", strings.Join(args, " "), err, strings.TrimSpace(erro.String()))
	}
	return strings.TrimSpace(string(out)), nil
}
