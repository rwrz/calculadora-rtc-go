// SPDX-License-Identifier: MIT

// Command provaexpressao confere o internal/expressao contra o AvaliadorExpressaoAritmetica do jar oficial: o
// Prova.java avalia cada expressão da base com variáveis sorteadas (semente fixa) e o Go refaz cada linha.
//
//	go run ./provaexpressao [-imagem rfb-calc:1.7.3] [-semente 20261209] [-n 10000]
package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/rwrz/calculadora-rtc-go/decimal"
	"github.com/rwrz/calculadora-rtc-go/internal/expressao"
)

func main() {
	imagem := flag.String("imagem", "rfb-calc:1.7.3", "imagem do oráculo (ferramentas/oraculo/Dockerfile.rr)")
	jdk := flag.String("jdk", "maven:3.9-eclipse-temurin-25", "imagem com javac 25")
	semente := flag.Int64("semente", 20261209, "semente do Java")
	n := flag.Int("n", 10000, "conjuntos de variáveis por expressão")
	flag.Parse()

	tmp, err := os.MkdirTemp("", "provaexpressao-")
	sair(err)
	defer os.RemoveAll(tmp)
	sair(os.WriteFile(filepath.Join(tmp, "expressoes.txt"), []byte(strings.Join(expressao.ExpressoesV0074, "\n")+"\n"), 0o644))
	src, err := os.ReadFile("provaexpressao/Prova.java")
	sair(err)
	sair(os.WriteFile(filepath.Join(tmp, "Prova.java"), src, 0o644))
	id, err := exec.Command("docker", "create", *imagem).Output()
	sair(err)
	cid := strings.TrimSpace(string(id))
	defer exec.Command("docker", "rm", cid).Run()
	sair(exec.Command("docker", "cp", cid+":/app/app.jar", filepath.Join(tmp, "app.jar")).Run())

	cmd := exec.Command("docker", "run", "--rm", "--cpus", "4", "-v", tmp+":/w", "-w", "/w", *jdk, "sh", "-c",
		fmt.Sprintf("mkdir -p x && cd x && jar xf ../app.jar && cd .. && CP='x/BOOT-INF/classes:x/BOOT-INF/lib/*' && "+
			"javac -cp \"$CP\" -d o Prova.java && java -cp \"o:$CP\" Prova expressoes.txt %d %d", *semente, *n))
	cmd.Stderr = os.Stderr
	out, err := cmd.StdoutPipe()
	sair(err)
	sair(cmd.Start())

	total, diverg := 0, 0
	compiladas := map[string]*expressao.Expressao{}
	sc := bufio.NewScanner(out)
	sc.Buffer(make([]byte, 1<<20), 1<<20)
	for sc.Scan() {
		c := strings.Split(sc.Text(), "\t")
		if len(c) != 3 {
			sair(fmt.Errorf("linha mal formada: %q", sc.Text()))
		}
		total++
		e := compiladas[c[0]]
		if e == nil {
			e, err = expressao.Compilar(c[0])
			sair(err)
			compiladas[c[0]] = e
		}
		vars := expressao.Variaveis{}
		for _, kv := range strings.Split(c[1], ";") {
			if kv == "" {
				continue
			}
			k, val, _ := strings.Cut(kv, "=")
			d, err := decimal.DeTexto(val)
			sair(err)
			vars[k] = &d
		}
		obtido := "ERRO"
		if r, err := e.Avaliar(vars); err == nil {
			obtido = r.String()
		}
		if obtido != c[2] {
			diverg++
			if diverg <= 30 {
				fmt.Printf("DIVERGE %s [%s]: java %s, go %s\n", c[0], c[1], c[2], obtido)
			}
		}
	}
	sair(sc.Err())
	sair(cmd.Wait())
	fmt.Printf("expressões: %d; avaliações: %d; divergências: %d\n", len(compiladas), total, diverg)
	if diverg > 0 || total == 0 {
		os.Exit(1)
	}
}

func sair(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
