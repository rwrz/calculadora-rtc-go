// SPDX-License-Identifier: MIT

package main

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"slices"
	"strings"

	rtc "github.com/rwrz/calculadora-rtc-go"
	"github.com/rwrz/calculadora-rtc-go/erro"
	"github.com/rwrz/calculadora-rtc-go/regular"
)

// Rodar pede ao Java de novo cada caso, calcula com a biblioteca e compara os três: o dourado gravado, o Java de
// agora e o Go. Política da §4.5: com 200, corpo byte a byte, avisos e versões.
func Rodar(porta int, casos []string) error {
	if len(casos) == 0 {
		return errors.New("rodar pede ao menos um caso")
	}
	ruins := 0
	for _, arq := range casos {
		difs, err := rodarUm(porta, arq)
		if err != nil {
			return fmt.Errorf("%s: %w", arq, err)
		}
		if len(difs) == 0 {
			fmt.Printf("igual   %s\n", arq)
			continue
		}
		ruins++
		for _, d := range difs {
			fmt.Printf("DIVERGE %s: %s\n", arq, d)
		}
	}
	fmt.Printf("rodar: %d casos, %d iguais\n", len(casos), len(casos)-ruins)
	if ruins > 0 {
		return fmt.Errorf("%d casos divergem", ruins)
	}
	return nil
}

func rodarUm(porta int, arq string) ([]string, error) {
	b, err := os.ReadFile(arq)
	if err != nil {
		return nil, err
	}
	var c Caso
	if err := json.Unmarshal(b, &c); err != nil {
		return nil, err
	}
	if c.Rota != "regime-geral" {
		return nil, fmt.Errorf("rota %q ainda não portada", c.Rota)
	}
	java, err := PedirJava(porta, c.Rota, c.Entrada)
	if err != nil {
		return nil, err
	}
	dourado, err := compactar(c.Java.Corpo)
	if err != nil {
		return nil, err
	}
	var difs []string
	if java.Status != c.Java.Status || !bytes.Equal(java.Corpo, dourado) && java.Status == 200 {
		difs = append(difs, fmt.Sprintf("o Java mudou desde a captura: %d %s", java.Status, java.Corpo))
	}
	goCorpo, goAvisos, goErr := calcularGo(c.Entrada)
	if java.Status != 200 {
		return append(difs, compararErro(java, goErr)...), nil
	}
	if goErr != nil {
		return append(difs, "Go: "+goErr.Error()), nil
	}
	if !bytes.Equal(goCorpo, java.Corpo) {
		difs = append(difs, fmt.Sprintf("corpo\n  java %s\n  go   %s", java.Corpo, goCorpo))
	}
	if !slices.Equal(goAvisos, java.Avisos) {
		difs = append(difs, fmt.Sprintf("avisos: java %v, go %v", java.Avisos, goAvisos))
	}
	v := rtc.Versao()
	if java.Versoes["X-CALC-APP-VERSION"] != v.RegimeRegular || java.Versoes["X-CALC-DB-VERSION"] != v.Base {
		difs = append(difs, fmt.Sprintf("versões: java %v, go %s/%s", java.Versoes, v.RegimeRegular, v.Base))
	}
	if err := conferirAsserts(c.Asserts, goCorpo); err != nil {
		difs = append(difs, "asserções do Java no Go: "+err.Error())
	}
	return difs, nil
}

// problema é o corpo de erro do Java (RFC 7807 do Spring), sem timestamp e instance.
type problema struct {
	Status int    `json:"status"`
	Title  string `json:"title"`
	Type   string `json:"type"`
	Detail string `json:"detail"`
}

const (
	tituloCampos  = "Campos inválidos."
	prefixoCampos = "Um ou mais campos são inválidos - "
	slugSistema   = "erro-de-sistema-nao-previsto"
)

// compararErro aplica a política da §4.5 a uma resposta de erro do Java: 500 e JSON ilegível, só o status; Bean
// Validation, status, título, tipo e o conjunto de [campo: mensagem]; o resto, status, título, tipo e detalhe.
func compararErro(java RespostaJava, goErr error) []string {
	var j problema
	if err := json.Unmarshal(java.Corpo, &j); err != nil {
		return []string{fmt.Sprintf("corpo de erro do Java ilegível: %s", java.Corpo)}
	}
	var e *erro.Erro
	if goErr == nil {
		return []string{fmt.Sprintf("java %d %s; go 200", java.Status, java.Corpo)}
	}
	if !errors.As(goErr, &e) {
		return []string{fmt.Sprintf("Go devolveu erro sem *erro.Erro: %v", goErr)}
	}
	if e.Status != j.Status {
		return []string{fmt.Sprintf("status java %d %s; go %d %s", j.Status, java.Corpo, e.Status, e.Error())}
	}
	slug := j.Type[strings.LastIndexByte(j.Type, '/')+1:]
	switch {
	case j.Status == 500:
		return nil
	case j.Title == tituloCampos:
		if e.Titulo != j.Title || e.Problema != slug || !slices.Equal(violacoes(j.Detail), violacoes(e.Detalhe)) {
			return []string{fmt.Sprintf("Bean Validation\n  java %s | %s\n  go   %s | %s", j.Title, j.Detail, e.Titulo, e.Detalhe)}
		}
		return nil
	case slug == slugSistema:
		return nil // JSON ilegível (§1.12): só o status
	}
	if e.Titulo != j.Title || e.Problema != slug || e.Detalhe != j.Detail {
		return []string{fmt.Sprintf("erro\n  java %s | %s | %s\n  go   %s | %s | %s", slug, j.Title, j.Detail, e.Problema, e.Titulo, e.Detalhe)}
	}
	return nil
}

// violacoes separa o detalhe da Bean Validation em "[campo: mensagem]", ordenados.
func violacoes(detalhe string) []string {
	s := strings.TrimSpace(strings.TrimPrefix(detalhe, prefixoCampos))
	partes := strings.Split(s, "] [")
	for i, p := range partes {
		partes[i] = strings.Trim(p, "[]")
	}
	slices.Sort(partes)
	return partes
}

// calcularGo lê a entrada como um usuário da biblioteca e chama a API pública. JSON que o Go não lê é o 400 de
// leitura do Java.
func calcularGo(entrada []byte) ([]byte, []int, error) {
	var op regular.Operacao
	if err := json.Unmarshal(entrada, &op); err != nil {
		return nil, nil, erro.Leitura(err)
	}
	roc, avisos, err := rtc.Padrao().Regular().Calcular(op)
	if err != nil {
		return nil, nil, err
	}
	corpo, err := rtc.JSON(roc)
	ns := make([]int, len(avisos))
	for i, a := range avisos {
		ns[i] = int(a)
	}
	return corpo, ns, err
}

func compactar(b []byte) ([]byte, error) {
	var out bytes.Buffer
	err := json.Compact(&out, b)
	return out.Bytes(), err
}

// Comparar manda cada entrada ao Java e à biblioteca, sem dourado gravado: é o diferencial de um corpus (§4.5).
// Cada arquivo é um JSON de entrada ou um arquivo de linhas {"id","rota","entrada"}.
func Comparar(porta int, arquivos []string) error {
	total, ruins := 0, 0
	for _, arq := range arquivos {
		entradas, err := lerEntradas(arq)
		if err != nil {
			return fmt.Errorf("%s: %w", arq, err)
		}
		for _, e := range entradas {
			total++
			difs, err := compararUm(porta, e.Entrada)
			if err != nil {
				return fmt.Errorf("%s %s: %w", arq, e.ID, err)
			}
			if len(difs) == 0 {
				continue
			}
			ruins++
			for _, d := range difs {
				fmt.Printf("DIVERGE %s %s: %s\n", arq, e.ID, d)
			}
		}
	}
	fmt.Printf("comparar: %d entradas, %d iguais (%d com o erro de outro item no Java, defeito 9)\n", total, total-ruins, naoDeterministicos)
	fmt.Printf("respostas do Java por status: %v\n", porStatus)
	fmt.Printf("erros do Java por tipo: %v\n", porProblema)
	if ruins > 0 {
		return fmt.Errorf("%d entradas divergem", ruins)
	}
	return nil
}

// LinhaCorpus é uma linha do corpus gerado.
type LinhaCorpus struct {
	ID      string          `json:"id"`
	Rota    string          `json:"rota"`
	Entrada json.RawMessage `json:"entrada"`
}

func lerEntradas(arq string) ([]LinhaCorpus, error) {
	b, err := os.ReadFile(arq)
	if err != nil {
		return nil, err
	}
	if strings.HasSuffix(arq, ".gz") {
		z, err := gzip.NewReader(bytes.NewReader(b))
		if err != nil {
			return nil, err
		}
		if b, err = io.ReadAll(z); err != nil {
			return nil, err
		}
		arq = strings.TrimSuffix(arq, ".gz")
	}
	if !strings.HasSuffix(arq, ".jsonl") {
		return []LinhaCorpus{{ID: "-", Rota: "regime-geral", Entrada: b}}, nil
	}
	var out []LinhaCorpus
	for _, l := range bytes.Split(b, []byte{'\n'}) {
		if len(bytes.TrimSpace(l)) == 0 {
			continue
		}
		var c LinhaCorpus
		if err := json.Unmarshal(l, &c); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, nil
}

func compararUm(porta int, entrada []byte) ([]string, error) {
	java, err := PedirJava(porta, "regime-geral", entrada)
	if err != nil {
		return nil, err
	}
	porStatus[java.Status]++
	if java.Status != 200 {
		var p problema
		_ = json.Unmarshal(java.Corpo, &p)
		porProblema[p.Type[strings.LastIndexByte(p.Type, '/')+1:]]++
	}
	goCorpo, goAvisos, goErr := calcularGo(entrada)
	if java.Status != 200 {
		difs := compararErro(java, goErr)
		if len(difs) > 0 && erroDeAlgumItem(java, entrada) {
			naoDeterministicos++
			return nil, nil
		}
		return difs, nil
	}
	if goErr != nil {
		return []string{fmt.Sprintf("java 200, Go: %v", goErr)}, nil
	}
	var difs []string
	if !bytes.Equal(goCorpo, java.Corpo) {
		difs = append(difs, fmt.Sprintf("corpo\n  java %s\n  go   %s", java.Corpo, goCorpo))
	}
	if !slices.Equal(goAvisos, java.Avisos) {
		difs = append(difs, fmt.Sprintf("avisos: java %v, go %v", java.Avisos, goAvisos))
	}
	return difs, nil
}

// naoDeterministicos conta as operações de vários itens em que o Java devolveu o erro de outro item que não o
// primeiro: os itens rodam num parallelStream e vale o erro de quem falhar antes (§1.13, defeito 9).
var naoDeterministicos int

// erroDeAlgumItem diz se o erro do Java é o que a biblioteca dá para algum dos itens sozinho.
func erroDeAlgumItem(java RespostaJava, entrada []byte) bool {
	var op map[string]json.RawMessage
	if json.Unmarshal(entrada, &op) != nil {
		return false
	}
	var itens []json.RawMessage
	if json.Unmarshal(op["itens"], &itens) != nil || len(itens) < 2 {
		return false
	}
	for _, it := range itens {
		op["itens"] = json.RawMessage("[" + string(it) + "]")
		sozinho, err := json.Marshal(op)
		if err != nil {
			return false
		}
		_, _, goErr := calcularGo(sozinho)
		if goErr != nil && len(compararErro(java, goErr)) == 0 {
			return true
		}
	}
	return false
}

// porStatus conta as respostas do Java por status, para o relatório.
var porStatus = map[int]int{}

// porProblema conta os erros do Java por tipo.
var porProblema = map[string]int{}
