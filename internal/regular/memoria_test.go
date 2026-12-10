// SPDX-License-Identifier: MIT

package regular

import (
	"testing"

	"github.com/rwrz/calculadora-rtc-go/internal/tabela"
)

// TestSubstituir segue o TemplateTokenizerService.tokenize: [chave] vira o valor ("" se não houver), "[" sem "]"
// fica como texto até o fim, e a chave é tudo entre o "[" e o primeiro "]" depois dele.
func TestSubstituir(t *testing.T) {
	v := map[string]string{"a": "A", "b": "B", "": "VAZIA"}
	for _, c := range []struct{ modelo, quero string }{
		{"sem colchete", "sem colchete"},
		{"[a]", "A"},
		{"[a] e [b]", "A e B"},
		{"x[a]y[b]z", "xAyBz"},
		{"[a][b]", "AB"},
		{"[]", "VAZIA"},
		{"x[]y", "xVAZIAy"},
		{"[c]", ""},
		{"[[a]", ""},
		{"[a", "[a"},
		{"x [a", "x [a"},
		{"[a] [b", "A [b"},
		{"a]", "a]"},
		{"", ""},
	} {
		if got := substituir(c.modelo, v); got != c.quero {
			t.Errorf("substituir(%q) = %q, quero %q", c.modelo, got, c.quero)
		}
	}
}

// baseMemoria responde só o que a memória do IS consulta; o resto da Base entra em pânico se for chamado.
type baseMemoria struct {
	Base
	modelo string
}

func (b baseMemoria) FundamentacoesDaClassificacao(int64, tabela.Data) []tabela.FundamentacaoLegal {
	return []tabela.FundamentacaoLegal{{TextoCurto: "LC 214"}}
}

func (b baseMemoria) Classificacao(int64) (tabela.ClassificacaoTributaria, bool) {
	return tabela.ClassificacaoTributaria{MemoriaCalculo: b.modelo}, true
}

func (b baseMemoria) TratamentoTributario(int64) (tabela.TratamentoTributario, bool) {
	return tabela.TratamentoTributario{Descricao: "padrão"}, true
}

// TestMemoriaISQuantidadeEUnidade: nenhum modelo de IS da V0074 usa [quantidade] e [unidade], mas o Java os
// preenche (vazios quando nulos); o teste fixa isso para a base que vier a usá-los.
func TestMemoriaISQuantidadeEUnidade(t *testing.T) {
	b := baseMemoria{modelo: "[norma]|[tratamento]|[base_calculo]|[quantidade]|[unidade]"}
	un := "KG"
	for _, c := range []struct {
		s     saidaIS
		quero string
	}{
		{saidaIS{quantidade: dec("2.50"), unidade: &un, vBCIS: *dec("10")}, "LC 214|padrão|10,00|2.50|KG"},
		{saidaIS{}, "LC 214|padrão|0,00||"},
	} {
		if err := memoriaIS(b, &tratamentoDTO{}, &c.s, "2027-01-01"); err != nil {
			t.Fatal(err)
		}
		if c.s.memoria == nil || *c.s.memoria != c.quero {
			t.Errorf("memoria = %v, quero %q", c.s.memoria, c.quero)
		}
	}
	vazio := saidaIS{}
	if err := memoriaIS(baseMemoria{modelo: "  "}, &tratamentoDTO{}, &vazio, "2027-01-01"); err != nil || *vazio.memoria != memoriaNaoEncontrada {
		t.Errorf("modelo em branco: %v %v", vazio.memoria, err)
	}
}
