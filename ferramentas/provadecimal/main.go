// SPDX-License-Identifier: MIT

// Command provadecimal confere o pacote decimal contra o BigDecimal e o ArredondamentoUtils da Receita: o
// Gerador.java sorteia operações (semente fixa) no JDK 25 do contêiner oficial, e cada linha é refeita no Go.
//
//	go run ./provadecimal -rr <clone do RR na tag> [-semente 20261209] [-n 2000000]
//	go run ./provadecimal -arquivo gabarito.tsv
package main

import (
	"bufio"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/rwrz/calculadora-rtc-go/decimal"
)

func main() {
	rr := flag.String("rr", "", "clone do regime regular na tag")
	arquivo := flag.String("arquivo", "", "gabarito já gerado (em vez de rodar o Java)")
	semente := flag.Int64("semente", 20261209, "semente do Java")
	n := flag.Int("n", 2_000_000, "operações")
	imagem := flag.String("imagem", "eclipse-temurin:25", "JDK do gabarito")
	flag.Parse()

	var entrada io.Reader
	var cmd *exec.Cmd
	switch {
	case *arquivo != "":
		f, err := os.Open(*arquivo)
		sair(err)
		defer f.Close()
		entrada = f
	case *rr != "":
		util, err := filepath.Abs(filepath.Join(*rr, "src/main/java/br/gov/serpro/rtc/shared/util/ArredondamentoUtils.java"))
		sair(err)
		ger, err := filepath.Abs("provadecimal/Gerador.java")
		sair(err)
		cmd = exec.Command("docker", "run", "--rm", "--cpus", "4",
			"-v", util+":/p/br/gov/serpro/rtc/shared/util/ArredondamentoUtils.java:ro",
			"-v", ger+":/p/Gerador.java:ro", *imagem, "sh", "-c",
			fmt.Sprintf("javac -d /o /p/Gerador.java /p/br/gov/serpro/rtc/shared/util/ArredondamentoUtils.java && java -cp /o Gerador %d %d", *semente, *n))
		cmd.Stderr = os.Stderr
		out, err := cmd.StdoutPipe()
		sair(err)
		sair(cmd.Start())
		entrada = out
	default:
		fmt.Fprintln(os.Stderr, "use -rr ou -arquivo")
		os.Exit(2)
	}

	total, diverg := 0, 0
	porOp := map[string]int{}
	sc := bufio.NewScanner(entrada)
	sc.Buffer(make([]byte, 1<<20), 1<<20)
	for sc.Scan() {
		campos := strings.Split(sc.Text(), "\t")
		if len(campos) != 4 {
			sair(fmt.Errorf("linha mal formada: %q", sc.Text()))
		}
		total++
		porOp[campos[0]]++
		obtido := refazer(campos[0], campos[1], campos[2])
		if obtido != campos[3] {
			diverg++
			if diverg <= 30 {
				fmt.Printf("DIVERGE %s(%s, %s): java %q, go %q\n", campos[0], campos[1], campos[2], campos[3], obtido)
			}
		}
	}
	sair(sc.Err())
	if cmd != nil {
		sair(cmd.Wait())
	}
	fmt.Printf("operações: %d; divergências: %d\n", total, diverg)
	for op, q := range porOp {
		fmt.Printf("  %s: %d\n", op, q)
	}
	if diverg > 0 || total == 0 {
		os.Exit(1)
	}
}

func refazer(op, a, b string) (res string) {
	defer func() {
		if r := recover(); r != nil {
			res = fmt.Sprintf("PANICO %v", r)
		}
	}()
	var A decimal.Decimal
	if op != "ratear" && op != "jexl" {
		A = num(a)
	}
	switch op {
	case "add":
		return A.Somar(num(b)).String()
	case "sub":
		return A.Subtrair(num(b)).String()
	case "mul":
		return A.Multiplicar(num(b)).String()
	case "div":
		q, err := A.Dividir(num(b))
		if err != nil {
			return "ERRO"
		}
		return q.String()
	case "vf":
		return decimal.ValorFiscal(A).String()
	case "ap":
		return decimal.AliquotaPublicada(A).String()
	case "al":
		c := int32(atoi(b))
		return decimal.ArredondarAliquota(&A, &c).String()
	case "down":
		return A.Arredondar(int32(atoi(b)), decimal.Baixo).String()
	case "strip":
		return A.TirarZeros().String()
	case "mpl":
		return A.MoverVirgula(-int32(atoi(b))).String()
	case "mpr":
		return A.MoverVirgula(int32(atoi(b))).String()
	case "ts":
		return A.String()
	case "plain":
		return A.Simples()
	case "fmoeda":
		return decimal.FormatarMoeda(A)
	case "faliq":
		return decimal.FormatarAliquota(A)
	case "fquant":
		return decimal.FormatarQuantidade(A)
	case "ptbr2":
		return decimal.PtBR(A, 2)
	case "ptbr4":
		return decimal.PtBR(A, 4)
	case "jexl":
		x, err := decimal.LiteralJexl(a)
		if err != nil {
			return "ERRO"
		}
		return x.String()
	case "ratear":
		var xs []decimal.Decimal
		for _, s := range strings.Fields(a) {
			xs = append(xs, num(s))
		}
		var out []string
		for _, p := range decimal.Ratear(xs) {
			out = append(out, p.String())
		}
		return strings.Join(out, " ")
	case "cmp":
		return strconv.Itoa(A.Comparar(num(b)))
	case "prec":
		return strconv.Itoa(A.Precisao())
	}
	return "OP DESCONHECIDA"
}

func num(s string) decimal.Decimal {
	d, err := decimal.DeTexto(s)
	if err != nil {
		panic("texto do Java recusado: " + s)
	}
	return d
}

func atoi(s string) int {
	n, err := strconv.Atoi(s)
	if err != nil {
		panic(err)
	}
	return n
}

func sair(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
