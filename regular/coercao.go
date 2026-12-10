// SPDX-License-Identifier: MIT
// Origem: rr src/main/java/br/gov/serpro/rtc/api/model/input/OperacaoInput.java@1.7.3
// Origem: rr src/main/java/br/gov/serpro/rtc/api/model/input/ItemOperacaoInput.java@1.7.3

package regular

import (
	"bytes"
	"encoding/json"
	"regexp"
	"strconv"
	"strings"

	"github.com/rwrz/calculadora-rtc-go/decimal"
)

// inteiroJava é o texto que o NumberInput.parseInt/parseLong do Jackson aceita.
var inteiroJava = regexp.MustCompile(`^[+-]?[0-9]+$`)

// branco é o trim() do Java chegando a vazio.
func branco(s string) string { return strings.TrimFunc(s, func(r rune) bool { return r <= ' ' }) }

// coagir reescreve um objeto JSON como o Jackson o leria nos campos numéricos (coerção padrão do Jackson 2):
//   - BigDecimal: texto em branco vira null (o resto o decimal.Decimal lê, aparado);
//   - String: número e booleano viram o próprio texto ("cst": 0 é "0");
//   - Integer e Long: texto em branco vira null; texto com dígitos ("+1", " 7 ") vira o número; número com fração
//     ou expoente é truncado em direção ao zero (ACCEPT_FLOAT_AS_INT). O que sobra (texto com fração, booleano)
//     segue como está e a leitura falha, como no Java (400).
//
// O nome do campo casa sem diferenciar maiúsculas, como o encoding/json. Algo que não é objeto volta igual.
func coagir(b []byte, decimais, inteiros, textos []string) ([]byte, error) {
	var m map[string]json.RawMessage
	if json.Unmarshal(b, &m) != nil {
		return b, nil
	}
	for k, v := range m {
		v = bytes.TrimSpace(v) // o RawMessage de um objeto válido nunca é vazio
		switch {
		case contemSemCaixa(decimais, k):
			if s, ok := textoJSON(v); ok && branco(s) == "" {
				m[k] = json.RawMessage("null")
			}
		case contemSemCaixa(inteiros, k):
			if n, ok := inteiroCoagido(v); ok {
				m[k] = n
			}
		case contemSemCaixa(textos, k):
			if v[0] != '"' && v[0] != '{' && v[0] != '[' && string(v) != "null" {
				t, _ := json.Marshal(string(v))
				m[k] = t
			}
		}
	}
	return json.Marshal(m)
}

func contemSemCaixa(xs []string, k string) bool {
	for _, x := range xs {
		if strings.EqualFold(x, k) {
			return true
		}
	}
	return false
}

func textoJSON(v json.RawMessage) (string, bool) {
	var s string
	if v[0] != '"' {
		return s, false
	}
	err := json.Unmarshal(v, &s) // já validado com o objeto
	return s, err == nil
}

// inteiroCoagido devolve o número que o Jackson leria num Integer/Long, quando há coerção a fazer.
func inteiroCoagido(v json.RawMessage) (json.RawMessage, bool) {
	if s, ok := textoJSON(v); ok {
		s = branco(s)
		switch {
		case s == "":
			return json.RawMessage("null"), true
		case inteiroJava.MatchString(s):
			// o número canônico: "007" e "+007" são 7 e "-01" é -1 (o Min recusa depois), como no parseLong
			if n, err := strconv.ParseInt(s, 10, 64); err == nil {
				return json.RawMessage(strconv.FormatInt(n, 10)), true
			}
		}
		return nil, false
	}
	if !bytes.ContainsAny(v, ".eE") {
		return nil, false
	}
	d, err := decimal.DeTexto(string(v))
	if err != nil {
		return nil, false
	}
	return json.RawMessage(d.TextoInteiro()), true
}

// lerCoagido é o UnmarshalJSON comum: coage e lê no tipo sem método (o alias), para não voltar aqui.
func lerCoagido[T any](b []byte, destino *T, decimais, inteiros, textos []string) error {
	c, err := coagir(b, decimais, inteiros, textos)
	if err != nil {
		return err
	}
	return json.Unmarshal(c, destino)
}

// UnmarshalJSON lê a operação com a coerção do Jackson em municipio (Long) e tpDoc (Integer).
func (o *Operacao) UnmarshalJSON(b []byte) error {
	type semMetodo Operacao
	return lerCoagido(b, (*semMetodo)(o), nil, []string{"municipio", "tpDoc"}, []string{"id", "versao", "uf"})
}

// UnmarshalJSON lê o item com a coerção do Jackson em numero (Integer), baseCalculo e quantidade (BigDecimal); o null
// da lista fica marcado (Nulo).
func (i *Item) UnmarshalJSON(b []byte) error {
	if string(bytes.TrimSpace(b)) == "null" {
		*i = Item{nulo: true}
		return nil
	}
	type semMetodo Item
	return lerCoagido(b, (*semMetodo)(i), []string{"baseCalculo", "quantidade"}, []string{"numero"},
		[]string{"ncm", "nbs", "cst", "cClassTrib", "unidade"})
}

// UnmarshalJSON lê o grupo do IS com a coerção do Jackson nos BigDecimal.
func (s *ImpostoSeletivo) UnmarshalJSON(b []byte) error {
	type semMetodo ImpostoSeletivo
	return lerCoagido(b, (*semMetodo)(s), []string{"baseCalculo", "quantidade", "impostoInformado"}, nil,
		[]string{"cst", "cClassTrib", "unidade"})
}

// UnmarshalJSON lê as alíquotas nominais com a coerção do Jackson nos BigDecimal.
func (a *AliquotasNominais) UnmarshalJSON(b []byte) error {
	type semMetodo AliquotasNominais
	return lerCoagido(b, (*semMetodo)(a), []string{"cbs", "ibsEstadual", "ibsMunicipal"}, nil, nil)
}

// UnmarshalJSON lê as alíquotas nominais do IS com a coerção do Jackson nos BigDecimal.
func (a *AliquotasNominaisIS) UnmarshalJSON(b []byte) error {
	type semMetodo AliquotasNominaisIS
	return lerCoagido(b, (*semMetodo)(a), []string{"adValorem", "adRem"}, nil, nil)
}

// UnmarshalJSON lê os componentes da base com a coerção do Jackson nos BigDecimal.
func (c *ComponentesBaseCalculo) UnmarshalJSON(b []byte) error {
	type semMetodo ComponentesBaseCalculo
	return lerCoagido(b, (*semMetodo)(c), camposComponentes, nil, nil)
}

var camposComponentes = []string{"vProd", "vFrete", "vSeg", "vOutro", "vII", "vIS", "vDesc", "vPIS", "vCOFINS",
	"vICMS", "vICMSUFDest", "vFCP", "vFCPUFDest", "vICMSMono", "vISSQN"}

// UnmarshalJSON lê o grupo de tributação regular com a coerção do Jackson nos textos.
func (t *TributacaoRegular) UnmarshalJSON(b []byte) error {
	type semMetodo TributacaoRegular
	return lerCoagido(b, (*semMetodo)(t), nil, nil, []string{"cst", "cClassTrib"})
}
