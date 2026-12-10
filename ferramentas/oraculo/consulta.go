// SPDX-License-Identifier: MIT

package main

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"slices"

	rtc "github.com/rwrz/calculadora-rtc-go"
	"github.com/rwrz/calculadora-rtc-go/internal/base"
	"github.com/rwrz/calculadora-rtc-go/internal/tabela"
)

// PedirJavaGet faz o GET de uma consulta de dados abertos no contêiner.
func PedirJavaGet(porta int, caminho string) (RespostaJava, error) {
	r, err := http.Get(fmt.Sprintf("http://127.0.0.1:%d/api/calculadora/dados-abertos/%s", porta, caminho))
	if err != nil {
		return RespostaJava{}, err
	}
	defer r.Body.Close()
	corpo, err := io.ReadAll(r.Body)
	return RespostaJava{Status: r.StatusCode, Corpo: corpo, Bytes: len(corpo)}, err
}

// Rota7 confere Consulta().ClassificacaoCbsIbs contra a rota 7 para todo cClassTrib da base (e dois que não
// existem), em todas as datas de fronteira das tabelas que a consulta lê (início e fim de vigência, ±1 dia), mais
// datas sem formato.
func Rota7(porta int, saida string) error {
	var gravadas bytes.Buffer
	b, err := base.Carregar()
	if err != nil {
		return err
	}
	d := b.Dados()
	var datas []tabela.Data
	fronteira := func(ini tabela.Data, fim *tabela.Data) {
		datas = append(datas, ini, dia(ini, -1))
		if fim != nil {
			datas = append(datas, *fim, dia(*fim, 1))
		}
	}
	for _, x := range d.ClassificacaoTributaria {
		fronteira(x.InicioVigencia, x.FimVigencia)
	}
	for _, x := range d.TratamentoClassificacao {
		fronteira(x.InicioVigencia, x.FimVigencia)
	}
	for _, x := range d.TratamentoTributario {
		fronteira(x.InicioVigencia, x.FimVigencia)
	}
	for _, x := range d.TributoSituacaoTributaria {
		fronteira(x.InicioVigencia, x.FimVigencia)
	}
	for _, x := range d.PercentualReducao {
		fronteira(x.InicioVigencia, x.FimVigencia)
	}
	for _, x := range d.TipoDfeClassificacao {
		fronteira(x.InicioVigencia, x.FimVigencia)
	}
	datas = append(datas, "2026-01-01", "2026-12-31", "2027-01-01", "2033-01-01")
	slices.Sort(datas)
	datas = slices.Compact(datas)
	codigos := []string{"999999", " 000001", "00001"}
	for _, c := range d.ClassificacaoTributaria {
		if !slices.Contains(codigos, c.Cd) {
			codigos = append(codigos, c.Cd)
		}
	}
	textos := []string{}
	for _, x := range datas {
		textos = append(textos, string(x))
	}
	textos = append(textos, "", "2026-13-01", "2026-02-30", "2026-6-1", "abc")
	total, ruins := 0, 0
	for _, c := range codigos {
		for _, em := range textos {
			total++
			q := url.Values{}
			if em != "" {
				q.Set("data", em)
			}
			java, err := PedirJavaGet(porta, "classificacoes-tributarias/cbs-ibs/class-trib/"+url.PathEscape(c)+"?"+q.Encode())
			if err != nil {
				return err
			}
			porStatus[java.Status]++
			if err := gravar(&gravadas, c, em, java); err != nil {
				return err
			}
			r, goErr := rtc.Padrao().Consulta().ClassificacaoCbsIbs(c, em)
			var difs []string
			if java.Status != 200 {
				difs = compararErro(java, goErr)
			} else if goErr != nil {
				difs = []string{fmt.Sprintf("java 200, Go: %v", goErr)}
			} else if corpo, err := rtc.JSON(r); err != nil || !bytes.Equal(corpo, java.Corpo) {
				difs = []string{fmt.Sprintf("corpo\n  java %s\n  go   %s %v", java.Corpo, corpo, err)}
			}
			if len(difs) > 0 {
				ruins++
				for _, x := range difs {
					fmt.Printf("DIVERGE %q %q: %s\n", c, em, x)
				}
			}
		}
	}
	fmt.Printf("rota7: %d pedidos (%d códigos × %d datas), %d iguais; Java por status %v\n", total, len(codigos), len(textos), total-ruins, porStatus)
	if ruins > 0 {
		return fmt.Errorf("%d pedidos divergem", ruins)
	}
	if saida == "" {
		return nil
	}
	return gravarGzip(saida, gravadas.Bytes())
}

// gravar escreve a linha {"codigo","data","status","corpo"} da resposta, sem o timestamp (muda a cada pedido).
func gravar(w *bytes.Buffer, codigo, data string, java RespostaJava) error {
	var corpo map[string]json.RawMessage
	if err := json.Unmarshal(java.Corpo, &corpo); err != nil {
		return fmt.Errorf("corpo do Java ilegível: %s", java.Corpo)
	}
	if java.Status != 200 {
		delete(corpo, "timestamp")
	}
	c, err := json.Marshal(corpo)
	if java.Status == 200 {
		c = java.Corpo // o corpo do 200 vai byte a byte
	}
	if err != nil {
		return err
	}
	l, err := json.Marshal(struct {
		Codigo string          `json:"codigo"`
		Data   string          `json:"data"`
		Status int             `json:"status"`
		Corpo  json.RawMessage `json:"corpo"`
	}{codigo, data, java.Status, c})
	w.Write(append(l, '\n'))
	return err
}

func gravarGzip(arq string, b []byte) error {
	f, err := os.Create(arq)
	if err != nil {
		return err
	}
	z := gzip.NewWriter(f)
	if _, err := z.Write(b); err != nil {
		return err
	}
	if err := z.Close(); err != nil {
		return err
	}
	return f.Close()
}
