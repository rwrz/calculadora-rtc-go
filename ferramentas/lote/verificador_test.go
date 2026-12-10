// SPDX-License-Identifier: MIT

package lote

import (
	"bytes"
	"encoding/json"
	"math"
	"math/big"
	"sort"
	"strings"
	"testing"
)

// folha é um campo de texto numérico da resposta, com o caminho de mapas até ele.
type folha struct {
	pai  map[string]any
	nome string
}

func folhas(n any, out *[]folha) {
	switch x := n.(type) {
	case map[string]any:
		for _, k := range ordenadasAny(x) {
			if s, ok := x[k].(string); ok && (ehMonetario(k) || ehAliquota(k) || k == "qTrib") && s != "" {
				*out = append(*out, folha{x, k})
			}
			folhas(x[k], out)
		}
	case []any:
		for _, e := range x {
			folhas(e, out)
		}
	}
}

func ler(t *testing.T, b []byte) any {
	t.Helper()
	d := json.NewDecoder(bytes.NewReader(b))
	d.UseNumber()
	var r any
	if err := d.Decode(&r); err != nil {
		t.Fatal(err)
	}
	return r
}

func escrever(t *testing.T, r any) []byte {
	t.Helper()
	b, err := json.Marshal(r)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func verificar(t *testing.T, b []byte) []Violacao {
	t.Helper()
	vs, err := Verificar(b)
	if err != nil {
		t.Fatal(err)
	}
	return vs
}

// TestVerificadorPegaCampoAlterado: em respostas reais do lote, somar 0,01 a cada campo que entra numa conta
// tem de quebrar alguma invariante. Os campos que nenhuma invariante lê ficam na lista de fora, conferida.
func TestVerificadorPegaCampoAlterado(t *testing.T) {
	pegos, soltos, invariantes := map[string]bool{}, map[string]bool{}, map[string]bool{}
	vistos := map[string]int{}
	for _, n := range Gerar(SementePadrao, 300) {
		prefixo := n.Perfil[:min(len(n.Perfil), 10)]
		if vistos[prefixo] == 2 {
			continue
		}
		vistos[prefixo]++
		corpo, err := calcular(n.Corpo)
		if err != nil {
			t.Fatal(err)
		}
		if vs := verificar(t, corpo); len(vs) > 0 {
			t.Fatalf("nota %d já viola: %v", n.Indice, vs)
		}
		r := ler(t, corpo)
		var fs []folha
		folhas(r, &fs)
		for _, f := range fs {
			orig := f.pai[f.nome].(string)
			casas := 0
			if i := strings.IndexByte(orig, '.'); i >= 0 {
				casas = len(orig) - i - 1
			}
			x := rat(orig)
			x.Add(x, new(big.Rat).SetFrac64(1, int64(math.Pow10(casas))))
			f.pai[f.nome] = x.FloatString(casas)
			if vs := verificar(t, escrever(t, r)); len(vs) > 0 {
				pegos[f.nome] = true
				for _, v := range vs {
					invariantes[v.Invariante] = true
				}
			} else {
				soltos[f.nome] = true
			}
			f.pai[f.nome] = orig
		}
	}
	var nunca []string
	for k := range soltos {
		if !pegos[k] {
			nunca = append(nunca, k)
		}
	}
	sort.Strings(nunca)
	// campos publicados que nenhuma invariante do Java lê
	if got := strings.Join(nunca, " "); got != "pISEspec vCredPres vCredPresCondSus" {
		t.Errorf("campos que nenhuma invariante pega: %s", got)
	}
	if len(invariantes) != 5 {
		// I6 tolera 0,04: TestVerificadorCompraGovTolerancia; I7 é de formato: TestVerificadorFormatos
		t.Errorf("invariantes acionadas: %v, esperadas I1 a I5", invariantes)
	}
	if len(pegos) < 37 {
		t.Errorf("só %d campos pegos: %v", len(pegos), pegos)
	}
}

func TestVerificadorFormatos(t *testing.T) {
	casos := []struct{ json, esperado string }{
		{`{"x":{"vBC":"1.5"}}`, "I7 $.x.vBC: valor monetário fora do formato de 2 casas: 1.5"},
		{`{"x":[{"pCBS":"0.9"}]}`, "I7 $.x[0].pCBS: alíquota fora do formato de 2 a 4 casas: 0.9"},
		{`{"adRemIS":"1.23456"}`, "I7 $.adRemIS: alíquota fora do formato de 2 a 4 casas: 1.23456"},
		{`{"qTrib":"1.5"}`, "I7 $.qTrib: quantidade fora do formato: 1.5"},
		{`{"vBC":1.50}`, "I7 $.vBC: número publicado fora do tipo texto: 1.50"},
		{`{"pIS":2}`, "I7 $.pIS: número publicado fora do tipo texto: 2"},
		{`{"n":1e5}`, "I7 $.n: número com expoente: 1e5"},
		{`{"vBC":"1.50","pCBS":"0.90","pIBSUF":"12.1234","qTrib":"7","adRemIS":"1.00","n":15,` +
			`"valor":"x","p":"y","pr":"z","Vx":"1"}`, ""},
		{`{"qTrib":"7.0000"}`, ""},
		{`{"vB":"1.5","pX":"1"}`, "I7 $.pX: alíquota fora do formato de 2 a 4 casas: 1|I7 $.vB: valor monetário fora do formato de 2 casas: 1.5"},
	}
	for _, c := range casos {
		var got []string
		for _, v := range verificar(t, []byte(c.json)) {
			got = append(got, v.String())
		}
		if strings.Join(got, "|") != c.esperado {
			t.Errorf("%s: %v, esperado %q", c.json, got, c.esperado)
		}
	}
}

func TestVerificadorTotalAusente(t *testing.T) {
	item := `{"tribCalc":{"IBSCBS":{"gIBSCBS":{"vBC":"10.00","vIBS":"0.00","gCBS":{"pCBS":"1.00","vCBS":"0.10"}}},` +
		`"IS":{"vBCIS":"10.00","pIS":"1.00","qTrib":"0","adRemIS":"0.00","vIS":"0.10"}}}`
	r := `{"objetos":[` + item + `],"total":{"tribCalc":{"IBSCBSTot":{"vBCIBSCBS":"10.00","gIBS":{"vIBS":"0.00"},` +
		`"gCBS":{}},"ISTot":{"vIS":"0.20"}}}}`
	var got []string
	for _, v := range verificar(t, []byte(r)) {
		got = append(got, v.String())
	}
	esperado := "I4 $.total.tribCalc.IBSCBSTot.gCBS.vCBS: total ausente, soma dos itens 0.1000|" +
		"I4 $.total.tribCalc.ISTot.vIS: total 0.2000, soma dos itens 0.1000"
	if strings.Join(got, "|") != esperado {
		t.Errorf("%v", got)
	}
	if _, err := Verificar([]byte("{")); err == nil {
		t.Error("JSON quebrado sem erro")
	}
}

func TestArredMeioPar(t *testing.T) {
	for _, c := range [][3]string{
		{"0.125", "2", "0.12"}, {"0.135", "2", "0.14"}, {"0.1251", "2", "0.13"}, {"-0.125", "2", "-0.12"},
		{"-0.135", "2", "-0.14"}, {"-0.1349", "2", "-0.13"}, {"1.00005", "4", "1.0000"}, {"1.00015", "4", "1.0002"},
		{"2.5", "0", "2"}, {"3.5", "0", "4"},
	} {
		casas := int(c[1][0] - '0')
		if got := arred(rat(c[0]), casas).FloatString(casas); got != c[2] {
			t.Errorf("arred(%s, %d) = %s, esperado %s", c[0], casas, got, c[2])
		}
	}
}

// TestVerificadorCompraGovTolerancia: o detalhe da compra governamental pode se afastar do grupo principal até
// 0,04 (I6); 0,05 já é violação.
func TestVerificadorCompraGovTolerancia(t *testing.T) {
	var corpo []byte
	for i := 0; corpo == nil; i++ {
		if n := GerarNota(SementePadrao, i); strings.HasPrefix(n.Perfil, "compra-gov") {
			c, err := calcular(n.Corpo)
			if err != nil {
				t.Fatal(err)
			}
			corpo = c
		}
	}
	for _, c := range []struct {
		delta string
		i6    bool
	}{{"0.04", false}, {"0.05", true}} {
		r := ler(t, corpo)
		g := campo(campo(r, "objetos").([]any)[0], "tribCalc", "IBSCBS", "gIBSCBS", "gTribCompraGov").(map[string]any)
		g["vTribCBS"] = mais(rat(g["vTribCBS"].(string)), rat(c.delta)).FloatString(2)
		i6 := false
		for _, v := range verificar(t, escrever(t, r)) {
			i6 = i6 || v.Invariante == "I6"
		}
		if i6 != c.i6 {
			t.Errorf("delta %s: I6 = %v", c.delta, i6)
		}
	}
}

// TestVerificadorCaminhos: a violação diz onde está, no item e no total.
func TestVerificadorCaminhos(t *testing.T) {
	corpo, err := calcular(GerarNota(SementePadrao, 0).Corpo)
	if err != nil {
		t.Fatal(err)
	}
	r := ler(t, corpo)
	g := campo(campo(r, "objetos").([]any)[0], "tribCalc", "IBSCBS", "gIBSCBS", "gCBS").(map[string]any)
	g["vCBS"] = mais(rat(g["vCBS"].(string)), big.NewRat(1, 100)).FloatString(2)
	tot := campo(r, "total", "tribCalc", "IBSCBSTot", "gIBS", "gIBSUF").(map[string]any)
	tot["vDif"] = mais(rat(tot["vDif"].(string)), big.NewRat(1, 100)).FloatString(2)
	var got []string
	for _, v := range verificar(t, escrever(t, r)) {
		got = append(got, v.Invariante+" "+v.Caminho)
	}
	esperado := "I2 $.objetos[0].tribCalc.IBSCBS.gIBSCBS.gCBS.vCBS|I4 $.total.tribCalc.IBSCBSTot.gIBS.gIBSUF.vDif|" +
		"I4 $.total.tribCalc.IBSCBSTot.gCBS.vCBS"
	if strings.Join(got, "|") != esperado {
		t.Errorf("%v", got)
	}
}
