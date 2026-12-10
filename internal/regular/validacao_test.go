// SPDX-License-Identifier: MIT

package regular

import (
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"testing"

	pub "github.com/rwrz/calculadora-rtc-go/regular"
)

// entrada monta uma operação válida e troca os campos pedidos: op recebe pares do nível de cima (sem chaves),
// item pares do único item. Um par vazio deixa o padrão.
func entrada(t *testing.T, op, item string) pub.Operacao {
	t.Helper()
	padraoOp := map[string]string{
		"id": `"1"`, "versao": `"1"`, "municipio": "3550308", "tpDoc": "1",
	}
	padraoItem := map[string]string{
		"numero": "1", "cst": `"000"`, "cClassTrib": `"000001"`, "baseCalculo": "100",
	}
	trocar := func(m map[string]string, pares string) {
		if pares == "" {
			return
		}
		var extra map[string]json.RawMessage
		if err := json.Unmarshal([]byte("{"+pares+"}"), &extra); err != nil {
			t.Fatalf("pares %q: %v", pares, err)
		}
		for k, v := range extra {
			if string(v) == `"<fora>"` {
				delete(m, k)
				continue
			}
			m[k] = string(v)
		}
	}
	trocar(padraoOp, op)
	trocar(padraoItem, item)
	if _, ok := padraoOp["itens"]; !ok {
		padraoOp["itens"] = "[" + objeto(padraoItem) + "]"
	}
	var o pub.Operacao
	if err := json.Unmarshal([]byte(objeto(padraoOp)), &o); err != nil {
		t.Fatalf("entrada: %v", err)
	}
	return o
}

func objeto(m map[string]string) string {
	var b strings.Builder
	b.WriteString("{")
	for i, k := range slices.Sorted(func(yield func(string) bool) {
		for k := range m {
			if !yield(k) {
				return
			}
		}
	}) {
		if i > 0 {
			b.WriteString(",")
		}
		b.WriteString(`"` + k + `":` + m[k])
	}
	b.WriteString("}")
	return b.String()
}

func violacoes(t *testing.T, op pub.Operacao) []string {
	t.Helper()
	e := Validar(op)
	if e == nil {
		return nil
	}
	if e.Status != 400 || len(e.Campos) == 0 || !strings.HasPrefix(e.Detalhe, "Um ou mais campos são inválidos - ") {
		t.Fatalf("Validar = %d %q, quero 400 com violações", e.Status, e.Detalhe)
	}
	var vs []string
	for _, c := range e.Campos {
		vs = append(vs, c.Nome+":"+c.Regra+":"+c.Mensagem)
	}
	slices.Sort(vs)
	return vs
}

// TestValidarLimites passa por cada fronteira das anotações do OperacaoInput: o último valor aceito e o primeiro
// recusado, com a mensagem do Hibernate Validator.
func TestValidarLimites(t *testing.T) {
	const (
		min0   = "must be greater than or equal to 0"
		min1   = "must be greater than or equal to 1"
		max7   = "must be less than or equal to 9999999"
		max999 = "must be less than or equal to 999"
		pos    = "must be greater than or equal to 0"
		dig132 = "numeric value out of bounds (<13 digits>.<2 digits> expected)"
		dig114 = "numeric value out of bounds (<11 digits>.<4 digits> expected)"
		dig34  = "numeric value out of bounds (<3 digits>.<4 digits> expected)"
		cemMax = "must be less than or equal to 100.00"
		nulo   = "must not be null"
	)
	casos := []struct {
		nome, op, item string
		quero          []string
	}{
		{"válida", "", "", nil},
		{"municipio 0", `"municipio":0`, "", nil},
		{"municipio -1", `"municipio":-1`, "", []string{"municipio:Min:" + min0}},
		{"municipio 9999999", `"municipio":9999999`, "", nil},
		{"municipio 10000000", `"municipio":10000000`, "", []string{"municipio:Max:" + max7}},
		{"municipio ausente", `"municipio":"<fora>"`, "", []string{"municipio:NotNull:" + nulo}},
		{"id e versao ausentes", `"id":"<fora>","versao":"<fora>"`, "", []string{"id:NotNull:" + nulo, "versao:NotNull:" + nulo}},
		{"tpDoc 0", `"tpDoc":0`, "", []string{"tpDoc:Min:" + min1}},
		{"tpDoc 999", `"tpDoc":999`, "", nil},
		{"tpDoc 1000", `"tpDoc":1000`, "", []string{"tpDoc:Max:" + max999}},
		{"tpDoc ausente", `"tpDoc":"<fora>"`, "", nil},
		{"tpDoc no teto do Integer", `"tpDoc":2147483647`, "", []string{"tpDoc:Max:" + max999}},
		{"tpDoc no piso do Integer", `"tpDoc":-2147483648`, "", []string{"tpDoc:Min:" + min1}},
		{"uf com 2", `"uf":"SP"`, "", nil},
		{"uf com 1", `"uf":"S"`, "", []string{"uf:Size:size must be between 2 and 2"}},
		{"uf com 3", `"uf":"SPX"`, "", []string{"uf:Size:size must be between 2 and 2"}},
		{"uf com 1 emoji (2 unidades UTF-16)", `"uf":"😀"`, "", nil},
		{"gCompraGov sem ente", `"gCompraGov":{}`, "", []string{"gCompraGov.tpEnteGov:NotNull:" + nulo}},
		{"itens vazios", `"itens":[]`, "", []string{"itens:NotEmpty:must not be empty"}},
		{"numero 0", "", `"numero":0`, []string{"itens[0].numero:Min:" + min1}},
		{"numero 9999999", "", `"numero":9999999`, nil},
		{"numero 10000000", "", `"numero":10000000`, []string{"itens[0].numero:Max:" + max7}},
		{"numero ausente", "", `"numero":"<fora>"`, []string{"itens[0].numero:NotNull:" + nulo}},
		{"cst com letra no fim", "", `"cst":"00a"`, []string{"itens[0].cst:Pattern:Informar somente dígitos"}},
		{"cst com letra no início", "", `"cst":"a00"`, []string{"itens[0].cst:Pattern:Informar somente dígitos"}},
		{"cst com dígito não ASCII", "", `"cst":"00٣"`, []string{"itens[0].cst:Pattern:Informar somente dígitos"}},
		{"cst vazio", "", `"cst":""`, []string{"itens[0].cst:Pattern:Informar somente dígitos", "itens[0].cst:Size:size must be between 3 and 3"}},
		{"cst curto", "", `"cst":"00"`, []string{"itens[0].cst:Size:size must be between 3 and 3"}},
		{"cClassTrib longo", "", `"cClassTrib":"0000010"`, []string{"itens[0].cClassTrib:Size:size must be between 6 and 6"}},
		{"cst ausente", "", `"cst":"<fora>"`, []string{"itens[0].cst:NotNull:" + nulo}},
		{"base no limite", "", `"baseCalculo":9999999999999.99`, nil},
		{"base com 14 inteiros", "", `"baseCalculo":10000000000000`, []string{"itens[0].baseCalculo:Digits:" + dig132}},
		{"base com 3 casas", "", `"baseCalculo":1.001`, []string{"itens[0].baseCalculo:Digits:" + dig132}},
		{"base com zeros contam", "", `"baseCalculo":1.000`, []string{"itens[0].baseCalculo:Digits:" + dig132}},
		{"base em notação 1E+12", "", `"baseCalculo":1E+12`, nil},
		{"base em notação 1E+13", "", `"baseCalculo":1E+13`, []string{"itens[0].baseCalculo:Digits:" + dig132}},
		{"base negativa", "", `"baseCalculo":-0.01`, []string{"itens[0].baseCalculo:PositiveOrZero:" + pos}},
		{"base zero", "", `"baseCalculo":0`, nil},
		{"quantidade no limite", "", `"quantidade":99999999999.9999`, nil},
		{"quantidade com 5 casas", "", `"quantidade":1.00001`, []string{"itens[0].quantidade:Digits:" + dig114}},
		{"quantidade negativa passa", "", `"quantidade":-1`, nil},
		{"IS completo", "", `"impostoSeletivo":{"cst":"000","cClassTrib":"000001","baseCalculo":1,"quantidade":1,"impostoInformado":1}`, nil},
		{"IS vazio", "", `"impostoSeletivo":{}`, []string{
			"itens[0].impostoSeletivo.baseCalculo:NotNull:" + nulo,
			"itens[0].impostoSeletivo.cClassTrib:NotNull:" + nulo,
			"itens[0].impostoSeletivo.cst:NotNull:" + nulo,
		}},
		{"IS negativos", "", `"impostoSeletivo":{"cst":"000","cClassTrib":"000001","baseCalculo":-1,"quantidade":-1,"impostoInformado":-1}`, []string{
			"itens[0].impostoSeletivo.baseCalculo:PositiveOrZero:" + pos,
			"itens[0].impostoSeletivo.impostoInformado:PositiveOrZero:" + pos,
			"itens[0].impostoSeletivo.quantidade:PositiveOrZero:" + pos,
		}},
		{"IS dígitos", "", `"impostoSeletivo":{"cst":"000","cClassTrib":"000001","baseCalculo":0.001,"quantidade":0.00001,"impostoInformado":0.001}`, []string{
			"itens[0].impostoSeletivo.baseCalculo:Digits:" + dig132,
			"itens[0].impostoSeletivo.impostoInformado:Digits:" + dig132,
			"itens[0].impostoSeletivo.quantidade:Digits:" + dig114,
		}},
		{"tributação regular vazia", "", `"tributacaoRegular":{}`, []string{
			"itens[0].tributacaoRegular.cClassTrib:NotNull:" + nulo,
			"itens[0].tributacaoRegular.cst:NotNull:" + nulo,
		}},
		{"componentes negativos", "", `"gComponentesBC":{"vProd":-1,"vISSQN":-1,"vFrete":0}`, []string{
			"itens[0].gComponentesBC.vISSQN:PositiveOrZero:" + pos,
			"itens[0].gComponentesBC.vProd:PositiveOrZero:" + pos,
		}},
		{"alíquota 100.00", "", `"aliquotasNominais":{"cbs":100.00,"ibsEstadual":0,"ibsMunicipal":100}`, nil},
		{"alíquota 100.0001", "", `"aliquotasNominais":{"cbs":100.0001}`, []string{"itens[0].aliquotasNominais.cbs:DecimalMax:" + cemMax}},
		{"alíquota negativa", "", `"aliquotasNominais":{"ibsEstadual":-0.0001}`, []string{"itens[0].aliquotasNominais.ibsEstadual:PositiveOrZero:" + pos}},
		{"alíquota com 5 casas", "", `"aliquotasNominais":{"ibsMunicipal":1.00001}`, []string{"itens[0].aliquotasNominais.ibsMunicipal:Digits:" + dig34}},
		{"alíquota 1000", "", `"aliquotasNominais":{"cbs":1000}`, []string{
			"itens[0].aliquotasNominais.cbs:DecimalMax:" + cemMax,
			"itens[0].aliquotasNominais.cbs:Digits:" + dig34,
		}},
		{"IS nominal", "", `"aliquotasNominais":{"impostoSeletivo":{"adValorem":100.01,"adRem":-0.01}}`, []string{
			"itens[0].aliquotasNominais.impostoSeletivo.adRem:DecimalMin:must be greater than or equal to 0.00",
			"itens[0].aliquotasNominais.impostoSeletivo.adValorem:DecimalMax:" + cemMax,
		}},
		{"IS nominal zero", "", `"aliquotasNominais":{"impostoSeletivo":{"adValorem":0,"adRem":0}}`, nil},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			got := violacoes(t, entrada(t, c.op, c.item))
			if !slices.Equal(got, c.quero) {
				t.Errorf("violações\n got %q\nquero %q", got, c.quero)
			}
		})
	}
}

// TestValidarIntegerForaDaFaixa: o Jackson recusa Integer fora de 32 bits antes da validação (400 de leitura).
func TestValidarIntegerForaDaFaixa(t *testing.T) {
	for _, c := range []struct{ op, item string }{
		{`"tpDoc":2147483648`, ""},
		{`"tpDoc":-2147483649`, ""},
		{"", `"numero":2147483648`},
		{"", `"numero":-2147483649`},
	} {
		e := Validar(entrada(t, c.op, c.item))
		if e == nil || e.Status != 400 || !errors.Is(e, ErrInteiro) {
			t.Errorf("%s%s: Validar = %v, quero leitura com ErrInteiro", c.op, c.item, e)
		}
	}
	if e := Validar(entrada(t, "", `"numero":2147483647`)); e == nil || errors.Is(e, ErrInteiro) {
		t.Errorf("numero no teto do Integer: quero violação Max, não erro de leitura (%v)", e)
	}
}

// TestValidarItensJuntaTodasAsViolacoes: cada item tem o seu prefixo e todos entram.
func TestValidarItensJuntaTodasAsViolacoes(t *testing.T) {
	op := entrada(t, `"itens":[{"numero":1,"cst":"000","cClassTrib":"000001"},{"numero":0,"cst":"000","cClassTrib":"000001"}]`, "")
	got := violacoes(t, op)
	quero := []string{"itens[1].numero:Min:must be greater than or equal to 1"}
	if !slices.Equal(got, quero) {
		t.Errorf("got %q quero %q", got, quero)
	}
}
