// SPDX-License-Identifier: MIT

package main

import (
	"bytes"
	"context"
	"encoding/xml"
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

// SoNumeroMudou diz se os dois pom.xml só diferem no <version> filho de <project> (o de uma dependência que mude
// junto, mesmo com o mesmo número, é código).
func SoNumeroMudou(antes, depois []byte) bool {
	sa, ok1 := semVersaoProjeto(antes)
	sd, ok2 := semVersaoProjeto(depois)
	return ok1 && ok2 && sa == sd
}

// semVersaoProjeto devolve o pom com o texto do <version> filho de <project> apagado.
func semVersaoProjeto(pom []byte) (string, bool) {
	dec := xml.NewDecoder(bytes.NewReader(pom))
	prof := 0
	for {
		tok, err := dec.Token()
		if err != nil {
			return "", false
		}
		switch tk := tok.(type) {
		case xml.StartElement:
			prof++
			if prof == 2 && tk.Name.Local == "version" {
				ini := dec.InputOffset()
				if err := dec.Skip(); err != nil {
					return "", false
				}
				fim := bytes.LastIndex(pom[:dec.InputOffset()], []byte("</"))
				if fim <= int(ini) {
					return "", false
				}
				return string(pom[:ini]) + string(pom[fim:]), true
			}
		case xml.EndElement:
			prof--
		}
	}
}
