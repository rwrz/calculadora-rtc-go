// SPDX-License-Identifier: MIT

package main

import (
	"context"
	"fmt"
	"path"
	"strings"

	"github.com/rwrz/calculadora-rtc-go/ferramentas/internal/mapaporte"
)

// Classificar diz por que a mudança é "código" (desenho §4.6, passo 2); sem motivos, é "só dados": o diff toca só
// flyway/sql/**, CHANGELOG, README e o número da versão no pom.xml. No Simples Nacional não há base: toda mudança
// é código.
func Classificar(ctx context.Context, g Git, calc, de, para string, ms []mapaporte.Mudanca) ([]string, error) {
	var motivos []string
	for _, m := range ms {
		switch {
		case calc != "rr":
			motivos = append(motivos, fmt.Sprintf("%s %s", m.Status, m.Caminho))
		case strings.HasPrefix(m.Caminho, "flyway/sql/"):
		case documentacao(m.Caminho):
		case m.Caminho == "pom.xml" && m.Status == "M":
			antes, err := g.run(ctx, "show", de+":pom.xml")
			if err != nil {
				return nil, err
			}
			depois, err := g.run(ctx, "show", para+":pom.xml")
			if err != nil {
				return nil, err
			}
			if !SoNumeroMudou([]byte(antes), []byte(depois)) {
				motivos = append(motivos, "pom.xml mudou além do número da versão")
			}
		default:
			motivos = append(motivos, fmt.Sprintf("%s %s", m.Status, m.Caminho))
		}
	}
	return motivos, nil
}

func documentacao(caminho string) bool {
	if strings.Contains(caminho, "/") {
		return false
	}
	nome := strings.ToUpper(strings.TrimSuffix(caminho, path.Ext(caminho)))
	return nome == "CHANGELOG" || nome == "README"
}

// SoNumeroMudou diz se os dois pom.xml só diferem no <version> do projeto.
func SoNumeroMudou(antes, depois []byte) bool {
	va, err1 := versaoProjeto(antes)
	vd, err2 := versaoProjeto(depois)
	if err1 != nil || err2 != nil || va == "" || vd == "" {
		return false
	}
	troca := strings.Replace(string(depois), "<version>"+vd+"</version>", "<version>"+va+"</version>", -1)
	return troca == string(antes)
}
