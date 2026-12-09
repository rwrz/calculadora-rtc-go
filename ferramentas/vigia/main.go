// SPDX-License-Identifier: MIT

// Command vigia procura versão nova da Receita e prepara o porte (desenho §4.6). Não fala com o GitHub: escreve
// decisao.json, issue.md ou pr.md, e o workflow vigia.yml publica com gh (publicar.sh).
//
//	go run ./vigia procurar -calc rr -clone <pasta> -saida <pasta> [-raiz ..] [-url URL] [-upstream arquivo]
//	go run ./vigia preparar -clone <pasta> -saida <pasta> [-raiz ..] [-imagem rfb-calc:<commit>] [-seco]
//
// procurar: git ls-remote do repositório da Receita (tags, main e release/*), compara com o commit de
// porte/upstream.txt e classifica em nada, só dados ou código. Sai com 0 e grava decisao.json.
// preparar: lê a decisão, gera as duas bases e o difbase, faz o mapaporte e, se é só dados com tag, põe a base nova
// no checkout (-raiz), roda os testes e o diferencial contra a imagem do Java, e escreve pr.md (tudo verde) ou
// issue.md. Com -seco, trabalha numa cópia do checkout e não mexe nele.
package main

import (
	"context"
	"flag"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/rwrz/calculadora-rtc-go/ferramentas/internal/mapaporte"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "uso: vigia procurar|preparar [opções]")
		os.Exit(2)
	}
	fs := flag.NewFlagSet(os.Args[1], flag.ExitOnError)
	calc := fs.String("calc", "rr", "rr ou sn")
	raiz := fs.String("raiz", "..", "checkout do calculadora-rtc-go")
	clone := fs.String("clone", "", "clone de trabalho do repositório da Receita (criado se não existe)")
	saida := fs.String("saida", "", "pasta dos arquivos de saída")
	url := fs.String("url", "", "remoto da Receita (padrão: o GitHub da Receita)")
	upstream := fs.String("upstream", "", "upstream.txt a usar (padrão: <raiz>/porte/upstream.txt)")
	imagem := fs.String("imagem", "", "imagem do oráculo construída do commit novo")
	semImagem := fs.String("sem-imagem", "", "por que não há imagem (ex.: o build do Java falhou); vai para o relatório")
	seco := fs.Bool("seco", false, "preparar numa cópia do checkout")
	max := fs.Int("max", 20, "linhas por tabela no difbase")
	fs.Parse(os.Args[2:])
	if *clone == "" || *saida == "" {
		fs.Usage()
		os.Exit(2)
	}
	ctx := context.Background()
	switch os.Args[1] {
	case "procurar":
		d, err := procurar(ctx, *calc, *raiz, *clone, *saida, *url, *upstream)
		sair(err)
		fmt.Println(Resumo(d))
	case "preparar":
		d, err := lerDecisao(filepath.Join(*saida, "decisao.json"))
		sair(err)
		r := *raiz
		if *seco {
			r, err = copiar(*raiz)
			sair(err)
			fmt.Fprintln(os.Stderr, "vigia: -seco, trabalhando em", r)
		}
		d, err = PrepararDecisao(ctx, Git{Dir: *clone}, d, Opcoes{Raiz: r, Saida: *saida, Imagem: *imagem, SemImagem: *semImagem, Max: *max, Exec: executar})
		sair(err)
		fmt.Printf("%s\npublicar: %s\n", Resumo(d), d.Publicar)
		for _, p := range d.Passos {
			fmt.Printf("passo %s: %v\n", p.Nome, map[bool]string{true: "ok", false: "FALHOU"}[p.OK])
		}
	default:
		fmt.Fprintln(os.Stderr, "subcomando desconhecido:", os.Args[1])
		os.Exit(2)
	}
}

func procurar(ctx context.Context, calc, raiz, clone, saida, url, upstream string) (Decisao, error) {
	if url == "" {
		url = urlPadrao[calc]
	}
	if url == "" {
		return Decisao{}, fmt.Errorf("calculadora desconhecida: %q", calc)
	}
	if upstream == "" {
		upstream = filepath.Join(raiz, "porte/upstream.txt")
	}
	b, err := os.ReadFile(upstream)
	if err != nil {
		return Decisao{}, err
	}
	es, err := mapaporte.LerUpstream(string(b))
	if err != nil {
		return Decisao{}, err
	}
	var e *mapaporte.Espelho
	for i := range es {
		if es[i].Calc == calc {
			e = &es[i]
		}
	}
	if e == nil {
		return Decisao{}, fmt.Errorf("%s sem linha %s", upstream, calc)
	}
	ls, err := (Git{Dir: "."}).run(ctx, "ls-remote", url)
	if err != nil {
		return Decisao{}, err
	}
	refs := LerLsRemote(ls)
	g, err := Preparar(ctx, clone, url, refs)
	if err != nil {
		return Decisao{}, err
	}
	d, err := Procurar(ctx, g, *e, refs)
	if err != nil {
		return d, err
	}
	if err := os.MkdirAll(saida, 0o755); err != nil {
		return d, err
	}
	return d, gravarDecisao(saida, d)
}

// Resumo é a linha que a vigia escreve no log.
func Resumo(d Decisao) string {
	if d.Novo == nil {
		return fmt.Sprintf("%s: nada a fazer (portado %s %s)", d.Calc, rotulo(d.Portado), d.Portado.Curto())
	}
	extra := ""
	if d.MesmoNumero {
		extra += ", mesmo número"
	}
	return fmt.Sprintf("%s: novo %s %s (pom %s%s), %s, %d arquivos mudados", d.Calc, rotuloNumero(*d.Novo), d.Novo.Curto(), vazio(d.Novo.Numero), extra, map[string]string{"so-dados": "só dados", "codigo": "código"}[d.Acao], len(d.Mudancas))
}

// copiar copia o checkout (sem .git) para uma pasta temporária.
func copiar(raiz string) (string, error) {
	dst, err := os.MkdirTemp("", "vigia-seco-*")
	if err != nil {
		return "", err
	}
	err = filepath.WalkDir(raiz, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(raiz, p)
		if d.IsDir() && (d.Name() == ".git" || strings.HasPrefix(rel, "ferramentas/target")) {
			return filepath.SkipDir
		}
		alvo := filepath.Join(dst, rel)
		if d.IsDir() {
			return os.MkdirAll(alvo, 0o755)
		}
		if !d.Type().IsRegular() {
			return nil
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		return os.WriteFile(alvo, b, 0o644)
	})
	return dst, err
}

func sair(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, "vigia:", err)
		os.Exit(1)
	}
}
