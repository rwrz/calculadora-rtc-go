// SPDX-License-Identifier: MIT

// Command mapaporte liga as mudanças da Receita aos arquivos Go que as portam (desenho §2.6 e §4.6).
//
//	go run ./mapaporte -rr <clone> -de 1.6.1 -para 1.7.3 [-raiz ..]   # diff entre dois commits do RR
//	go run ./mapaporte -sn <clone> -de 0.0.6 -para 1.0.2 [-raiz ..]   # o mesmo no Simples Nacional
//	go run ./mapaporte -cobertura -rr <clone> [-sn <clone>] [-raiz ..] # relatório de cobertura da §2.6
//
// Até a F8 a cobertura é só relatório: sai com 0 mesmo com pendências. Com -estrito, sai com 1 se houver.
package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/rwrz/calculadora-rtc-go/ferramentas/internal/mapaporte"
)

func main() {
	rr := flag.String("rr", "", "clone do regime regular")
	sn := flag.String("sn", "", "clone do Simples Nacional")
	de := flag.String("de", "", "commit ou tag antigo")
	para := flag.String("para", "", "commit ou tag novo")
	raiz := flag.String("raiz", "..", "raiz do repositório calculadora-rtc-go")
	cobertura := flag.Bool("cobertura", false, "relatório de cobertura das tags de porte/upstream.txt")
	estrito := flag.Bool("estrito", false, "com -cobertura, sai com 1 se houver pendência")
	max := flag.Int("max", 50, "itens por lista no relatório de cobertura")
	flag.Parse()
	ctx := context.Background()
	o, err := mapaporte.LerOrigens(*raiz)
	sair(err)
	ex, err := mapaporte.LerExcluidos(filepath.Join(*raiz, "porte/excluidos.txt"))
	sair(err)
	clones := map[string]string{"rr": *rr, "sn": *sn}
	if *cobertura {
		up, err := os.ReadFile(filepath.Join(*raiz, "porte/upstream.txt"))
		sair(err)
		es, err := mapaporte.LerUpstream(string(up))
		sair(err)
		var cs []mapaporte.Cobertura
		for _, e := range es {
			clone := clones[e.Calc]
			if clone == "" {
				fmt.Fprintf(os.Stderr, "mapaporte: sem clone de %s (-%s); fica de fora\n", e.Calc, e.Calc)
				continue
			}
			c, err := mapaporte.Cobrir(e, o, ex, func(ref string) ([]string, error) { return Arquivos(ctx, clone, ref) })
			sair(err)
			cs = append(cs, c)
		}
		fmt.Print(mapaporte.MarkdownCobertura(cs, *max))
		for _, c := range cs {
			if *estrito && !c.Limpa() {
				os.Exit(1)
			}
		}
		return
	}
	calc, clone := "rr", *rr
	if *sn != "" {
		calc, clone = "sn", *sn
	}
	if clone == "" || *de == "" || *para == "" || (*rr != "" && *sn != "") {
		flag.Usage()
		os.Exit(2)
	}
	m, err := Mapa(ctx, calc, clone, *de, *para, o, ex)
	sair(err)
	fmt.Print(mapaporte.Markdown(m))
}

// Mapa faz o git diff entre de e para no clone e o cruza com as origens.
func Mapa(ctx context.Context, calc, clone, de, para string, o mapaporte.Origens, ex mapaporte.Excluidos) (mapaporte.Mapa, error) {
	out, err := git(ctx, clone, "diff", "--name-status", "--no-renames", de, para)
	if err != nil {
		return mapaporte.Mapa{}, err
	}
	ms, err := mapaporte.LerNameStatus(out)
	if err != nil {
		return mapaporte.Mapa{}, err
	}
	return mapaporte.Mapear(calc, de, para, ms, o, ex), nil
}

// Arquivos lista os caminhos de um commit ou tag do clone.
func Arquivos(ctx context.Context, clone, ref string) ([]string, error) {
	out, err := git(ctx, clone, "ls-tree", "-r", "--name-only", ref)
	if err != nil {
		return nil, err
	}
	return strings.Split(strings.TrimRight(out, "\n"), "\n"), nil
}

func git(ctx context.Context, dir string, args ...string) (string, error) {
	cmd := exec.CommandContext(ctx, "git", append([]string{"-C", dir}, args...)...)
	var erro strings.Builder
	cmd.Stderr = &erro
	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("git %s: %v: %s", strings.Join(args, " "), err, strings.TrimSpace(erro.String()))
	}
	return string(out), nil
}

func sair(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, "mapaporte:", err)
		os.Exit(2)
	}
}
