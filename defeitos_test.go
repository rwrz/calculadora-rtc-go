// SPDX-License-Identifier: MIT

package rtc

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/rwrz/calculadora-rtc-go/erro"
	pub "github.com/rwrz/calculadora-rtc-go/regular"
)

// Os defeitos do Java da §1.13 que tocam o /regime-geral e a rota 7. O porte os reproduz (o diferencial depende
// disso); cada teste mostra o defeito, e o README os lista em "Paridade com defeitos do Java".

func calcularTexto(t *testing.T, entrada string) (pub.ROC, error) {
	t.Helper()
	var op pub.Operacao
	if err := json.Unmarshal([]byte(entrada), &op); err != nil {
		t.Fatal(err)
	}
	roc, _, err := Padrao().Regular().Calcular(op)
	return roc, err
}

func itemNcm(data, ncm string) string {
	return `{"id":"d","versao":"1","dhFatoGerador":"` + data + `T10:00:00-03:00","municipio":3550308,"uf":"SP",
		"itens":[{"numero":1,"cst":"000","cClassTrib":"000001","baseCalculo":10,"ncm":"` + ncm + `"}]}`
}

// Defeito 1: a vigência compara texto. Sete NCM têm início "AAAA-MM-DDT00:00:00"; o texto da data do fato gerador
// ("AAAA-MM-DD") é menor que ele no próprio dia, e a NCM só vale do dia seguinte em diante.
func TestJava_VigenciaComparaTexto(t *testing.T) {
	for _, c := range []struct{ ncm, inicio, seguinte string }{
		{"29309051", "2026-02-01", "2026-02-02"},
		{"85181020", "2026-10-01", "2026-10-02"},
	} {
		_, err := calcularTexto(t, itemNcm(c.inicio, c.ncm))
		var e *erro.Erro
		if !errors.As(err, &e) || e.Codigo != "REG-002" {
			t.Errorf("%s em %s: %v", c.ncm, c.inicio, err)
		}
		if _, err := calcularTexto(t, itemNcm(c.seguinte, c.ncm)); err != nil {
			t.Errorf("%s em %s: %v", c.ncm, c.seguinte, err)
		}
	}
}

// Defeito 2: o 400 da Bean Validation sai com o tipo do erro de sistema não previsto.
func TestJava_BeanValidationComTipoDeErroDeSistema(t *testing.T) {
	_, err := calcularTexto(t, `{"municipio":3550308,"itens":[{}]}`)
	var e *erro.Erro
	if !errors.As(err, &e) || e.Status != 400 || e.Titulo != "Campos inválidos." ||
		e.Problema != "erro-de-sistema-nao-previsto" || !strings.Contains(e.Detalhe, "[id: must not be null]") {
		t.Fatalf("%+v", err)
	}
}

// Defeito 9: com vários itens inválidos o Java devolve o erro de quem falhar antes no parallelStream. Divergência
// escolhida: o Go devolve sempre o do primeiro item na ordem da entrada.
func TestJava_VariosItensInvalidosDaOErroDoPrimeiro(t *testing.T) {
	entrada := `{"id":"d","versao":"1","dhFatoGerador":"2026-06-01T10:00:00-03:00","municipio":3550308,"uf":"SP","itens":[
		{"numero":2,"cst":"000","cClassTrib":"000001","baseCalculo":10,"ncm":"11111111"},
		{"numero":1,"cst":"000","cClassTrib":"000001","baseCalculo":10,"ncm":"22222222"}]}`
	for range 20 {
		_, err := calcularTexto(t, entrada)
		var e *erro.Erro
		if !errors.As(err, &e) || !strings.Contains(e.Detalhe, "11111111") {
			t.Fatalf("%v", err)
		}
	}
}

// Defeito 15 (divergência aceita): o encoding/json casa as chaves sem diferenciar maiúsculas; no Java "CST" não é
// "cst" e o item fica sem CST (400).
func TestJava_ChavesSemDiferenciarMaiusculas(t *testing.T) {
	entrada := strings.Replace(itemNcm("2026-06-01", "84713012"), `"cst"`, `"CST"`, 1)
	if _, err := calcularTexto(t, entrada); err != nil {
		t.Fatalf("o Go lê \"CST\" como \"cst\": %v", err)
	}
}

// Defeito 5 (rota 7): possuiPercentualReducao vem do SITR_IND_GRED da situação, não da existência de percentual.
// A 000001 tem percentuais (zero) e o indicador da situação 000 é 0; a 200034 (CST 200) tem os dois.
func TestJava_PossuiPercentualReducaoVemDaSituacao(t *testing.T) {
	for codigo, esperado := range map[string]bool{"000001": false, "200034": true} {
		c, err := Padrao().Consulta().ClassificacaoCbsIbs(codigo, "2026-06-01")
		if err != nil {
			t.Fatal(err)
		}
		if c.PossuiPercentualReducao != esperado || c.PercentualReducaoCbs == nil {
			t.Errorf("%s: %+v", codigo, c)
		}
	}
}

// Defeito 8: um valor que o serializador do ROC recusa (negativo num TDec, uTrib com mais de 6 caracteres) faz o Jackson
// falhar ao escrever a resposta: 500 "Failed to write request", depois de calculado. Aqui, a unidade "ABCDEFG" do IS
// (caso is-unidade.isun3); o negativo, no decimal.ErrNegativo (decimal/politica_test.go).
func TestJava_SerializacaoRecusadaDa500(t *testing.T) {
	_, err := calcularTexto(t, `{"id":"d","versao":"1","dhFatoGerador":"2027-01-01T10:00:00-03:00","municipio":4314902,
		"uf":"RS","tpDoc":55,"itens":[{"numero":1,"cst":"410","cClassTrib":"410001","baseCalculo":25.00,"ncm":"73051900",
		"quantidade":2.5,"unidade":"VN","impostoSeletivo":{"cst":"100","cClassTrib":"100001","baseCalculo":25.00,
		"quantidade":3,"unidade":"ABCDEFG"},"aliquotasNominais":{"cbs":8.8,"ibsEstadual":10.0,"ibsMunicipal":7.7,
		"impostoSeletivo":{"adValorem":2.5,"adRem":1.10}}}]}`)
	var e *erro.Erro
	if !errors.As(err, &e) || e.Status != 500 || !strings.Contains(e.Detalhe, "uTrib") {
		t.Fatalf("esperava 500 da serialização, veio %v", err)
	}
}

// N5 da revisão da F3: "itens":[null] passa pelo @Valid (que não desce num elemento nulo) e cai num
// NullPointerException no getDetalhesImposto, depois de conferidos UF, município e tpDoc.
func TestJava_ItemNuloDa500(t *testing.T) {
	base := `{"id":"d","versao":"1","dhFatoGerador":"2026-10-20T10:00:00-03:00","municipio":%s,"uf":"SP","itens":[null]}`
	_, err := calcularTexto(t, strings.Replace(base, "%s", "3550308", 1))
	var e *erro.Erro
	if !errors.As(err, &e) || e.Status != 500 || !strings.Contains(e.Detalhe, `because "item" is null`) {
		t.Fatalf("esperava o 500 do NullPointerException, veio %v", err)
	}
	if _, err = calcularTexto(t, strings.Replace(base, "%s", "4314902", 1)); !errors.As(err, &e) || e.Status != 422 {
		t.Fatalf("município de outra UF vem antes: %v", err)
	}
}
