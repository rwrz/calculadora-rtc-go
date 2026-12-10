// SPDX-License-Identifier: MIT

package regular

import (
	"encoding/json"
	"testing"
)

// A coerção do Jackson nos campos de entrada (N1 da revisão da F1 e o resto da coerção padrão), conferida no
// oráculo 1.7.3 (casos coercao.* em testdata).
func TestCoercaoDoJackson(t *testing.T) {
	var op Operacao
	err := json.Unmarshal([]byte(`{"id":7,"versao":true,"municipio":" 3550308 ","tpDoc":"+55","uf":"SP",
		"itens":[{"numero":1.9999,"cst":0,"cClassTrib":"000001","baseCalculo":" 25.10 ","quantidade":"  ",
		"ncm":84713012,"unidade":"UN",
		"impostoSeletivo":{"cst":"000","cClassTrib":1,"baseCalculo":"","quantidade":"\t2\n","impostoInformado":" "},
		"tributacaoRegular":{"cst":0,"cClassTrib":false},
		"gComponentesBC":{"vProd":" 1 ","vFrete":""},
		"aliquotasNominais":{"cbs":" ","ibsEstadual":"10","ibsMunicipal":7.7,"impostoSeletivo":{"adValorem":"","adRem":" 1 "}}}]}`), &op)
	if err != nil {
		t.Fatal(err)
	}
	it := op.Itens[0]
	is := it.ImpostoSeletivo
	n := it.AliquotasNominais
	for nome, ok := range map[string]bool{
		"id":              *op.ID == "7",
		"versao":          *op.Versao == "true",
		"municipio":       *op.Municipio == 3550308,
		"tpDoc":           *op.TpDoc == 55,
		"numero":          *it.Numero == 1,
		"cst":             *it.CST == "0",
		"ncm":             *it.NCM == "84713012",
		"baseCalculo":     it.BaseCalculo.String() == "25.10",
		"quantidade nula": it.Quantidade == nil,
		"is cClassTrib":   *is.CClassTrib == "1",
		"is base nula":    is.BaseCalculo == nil,
		"is quantidade":   is.Quantidade.String() == "2",
		"is informado":    is.ImpostoInformado == nil,
		"regular cst":     *it.TributacaoRegular.CST == "0",
		"regular cClass":  *it.TributacaoRegular.CClassTrib == "false",
		"vProd":           it.GComponentesBC.VProd.String() == "1",
		"vFrete nulo":     it.GComponentesBC.VFrete == nil,
		"cbs nula":        n.CBS == nil,
		"ibsEstadual":     n.IBSEstadual.String() == "10",
		"ibsMunicipal":    n.IBSMunicipal.String() == "7.7",
		"adValorem nula":  n.ImpostoSeletivo.AdValorem == nil,
		"adRem":           n.ImpostoSeletivo.AdRem.String() == "1",
	} {
		if !ok {
			t.Errorf("%s: %+v", nome, op)
		}
	}
}

func TestCoercaoTruncaEmDirecaoAoZeroEDeixaOResto(t *testing.T) {
	for entrada, esperado := range map[string]int64{`-0.5`: 0, `-1.5`: -1, `2e0`: 2, `"-3"`: -3, `" 4 "`: 4} {
		var it Item
		if err := json.Unmarshal([]byte(`{"numero":`+entrada+`}`), &it); err != nil {
			t.Fatalf("%s: %v", entrada, err)
		}
		if *it.Numero != esperado {
			t.Errorf("%s: %d", entrada, *it.Numero)
		}
	}
	for _, entrada := range []string{`"1.5"`, `"1e0"`, `true`, `"x"`} {
		var it Item
		if err := json.Unmarshal([]byte(`{"numero":`+entrada+`}`), &it); err == nil {
			t.Errorf("%s aceito: %d", entrada, *it.Numero)
		}
	}
	var it Item
	if err := json.Unmarshal([]byte(`{"numero":" ","baseCalculo":null,"cst":null,"ncm":{"a":1}}`), &it); err == nil {
		t.Fatal("objeto num texto aceito")
	}
	if err := json.Unmarshal([]byte(`{"numero":" ","baseCalculo":null,"cst":null}`), &it); err != nil || it.Numero != nil {
		t.Fatalf("%v %+v", err, it)
	}
	for _, x := range []string{`null`, `[]`, `"a"`} {
		var o Operacao
		if err := json.Unmarshal([]byte(x), &o); x != `null` && err == nil {
			t.Errorf("%s aceito", x)
		}
	}
}

// N1 da revisão da F3: inteiro em texto com zero à esquerda é o número (parseLong do Jackson).
func TestCoercaoInteiroComZeroAEsquerda(t *testing.T) {
	for _, c := range []struct {
		texto string
		n     int64
	}{{`"007"`, 7}, {`"+007"`, 7}, {`"-01"`, -1}, {`" 0 "`, 0}, {`"03550308"`, 3550308}} {
		var it Item
		if err := json.Unmarshal([]byte(`{"numero":`+c.texto+`}`), &it); err != nil || int64(*it.Numero) != c.n {
			t.Errorf("numero %s: %v %v", c.texto, it.Numero, err)
		}
	}
	var op Operacao
	if err := json.Unmarshal([]byte(`{"municipio":"03550308","tpDoc":"00055"}`), &op); err != nil ||
		*op.Municipio != 3550308 || *op.TpDoc != 55 {
		t.Errorf("%+v %v", op, err)
	}
	// número sem fração segue como está; texto em branco é null
	var it Item
	if err := json.Unmarshal([]byte(`{"numero":7}`), &it); err != nil || *it.Numero != 7 {
		t.Errorf("numero 7: %v %v", it.Numero, err)
	}
	if err := json.Unmarshal([]byte(`{"numero":" \t"}`), &it); err != nil || it.Numero != nil {
		t.Errorf("numero em branco: %v %v", it.Numero, err)
	}
	// fora do long: a leitura falha, como no Java
	if err := json.Unmarshal([]byte(`{"municipio":"99999999999999999999"}`), &op); err == nil {
		t.Error("municipio fora do long passou")
	}
}

// N5 da revisão da F3: o null da lista de itens fica marcado, para o Calcular dar o 500 do Java.
func TestItemNulo(t *testing.T) {
	var op Operacao
	if err := json.Unmarshal([]byte(`{"itens":[null,{"numero":1}, null ]}`), &op); err != nil {
		t.Fatal(err)
	}
	if len(op.Itens) != 3 || !op.Itens[0].Nulo() || op.Itens[1].Nulo() || !op.Itens[2].Nulo() {
		t.Fatalf("%+v", op.Itens)
	}
}
