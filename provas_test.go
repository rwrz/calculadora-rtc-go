// SPDX-License-Identifier: MIT

package rtc

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"slices"
	"testing"

	"github.com/rwrz/calculadora-rtc-go/erro"
	"github.com/rwrz/calculadora-rtc-go/internal/tabela"
	pub "github.com/rwrz/calculadora-rtc-go/regular"
)

// operacaoDe monta uma operação de um item de 100,00 em SP para a classificação, com a nomenclatura aplicável
// (a primeira NCM ou NBS da classificação, quando ela exige uma).
func operacaoDe(t *testing.T, d tabela.ClassificacaoTributaria, em string, extra string) pub.Operacao {
	t.Helper()
	dados := Padrao().b.Dados()
	cst := ""
	for _, s := range dados.SituacaoTributaria {
		if s.Id == d.SitrId {
			cst = s.Cd
		}
	}
	nomenclatura := ""
	for _, a := range dados.NcmAplicavel {
		if a.CltrId == d.Id {
			nomenclatura = fmt.Sprintf(`,"ncm":%q`, a.NcmCd)
			break
		}
	}
	if nomenclatura == "" {
		for _, a := range dados.NbsAplicavel {
			if a.CltrId == d.Id {
				nomenclatura = fmt.Sprintf(`,"nbs":%q`, a.NbsCd)
				break
			}
		}
	}
	var op pub.Operacao
	texto := fmt.Sprintf(`{"id":"p","versao":"1","dhFatoGerador":"%sT10:00:00-03:00","municipio":3550308,"uf":"SP",
		"itens":[{"numero":1,"cst":%q,"cClassTrib":%q,"baseCalculo":100%s%s}]}`, em, cst, d.Cd, nomenclatura, extra)
	if err := json.Unmarshal([]byte(texto), &op); err != nil {
		t.Fatal(err)
	}
	return op
}

// emJSONL imprime as entradas da prova 4 em linhas de corpus, para o oraculo comparar.
var emJSONL = os.Getenv("PROVA_JSONL") != ""

// Prova 4 da F3: das 21 classificações cujo tratamento tem ajuste, 20 dão CAL-007 (422), como o oráculo mostrou
// para o 620001: o Java recusa antes de calcular, e o porte também. A 550023 exige o grupo de tributação regular e
// calcula pelo tratamento dele (o oráculo devolve 200 para a mesma entrada).
func TestClassificacoesComAjusteDaoCAL007(t *testing.T) {
	dados := Padrao().b.Dados()
	ajuste, desonera := map[int64]bool{}, map[int64]bool{}
	for _, tt := range dados.TratamentoTributario {
		ajuste[tt.Id] = tt.InPossuiAjuste != 0
		desonera[tt.Id] = tt.InExigeGrupoDesoneracao != 0
	}
	var codigos []string
	cal007 := 0
	for _, tc := range dados.TratamentoClassificacao {
		if !ajuste[tc.TrtrId] {
			continue
		}
		for _, c := range dados.ClassificacaoTributaria {
			if c.Id != tc.CltrId || slices.Contains(codigos, c.Cd) {
				continue
			}
			codigos = append(codigos, c.Cd)
			em, extra := max(string(c.InicioVigencia), "2026-01-01"), ""
			if desonera[tc.TrtrId] {
				extra = `,"tributacaoRegular":{"cst":"000","cClassTrib":"000001"}`
			}
			if em >= "2027-01-01" {
				extra += `,"aliquotasNominais":{"cbs":8.8,"ibsEstadual":10,"ibsMunicipal":7.7}`
			}
			op := operacaoDe(t, c, em, extra)
			if emJSONL {
				b, _ := json.Marshal(op)
				fmt.Printf("{\"id\":%q,\"rota\":\"regime-geral\",\"entrada\":%s}\n", c.Cd, b)
			}
			_, _, err := Padrao().Regular().Calcular(op)
			if desonera[tc.TrtrId] {
				// o cálculo usa o tratamento da tributação regular informada, que não tem ajuste (o Java também)
				if err != nil {
					t.Errorf("%s: %v", c.Cd, err)
				}
				continue
			}
			var e *erro.Erro
			if !errors.As(err, &e) || e.Codigo != "CAL-007" || e.Status != 422 {
				t.Errorf("%s: %v", c.Cd, err)
			}
			cal007++
		}
	}
	if len(codigos) != 21 || cal007 != 20 {
		t.Fatalf("%d classificações com ajuste, esperado 21 (20 com CAL-007): %v, %d", len(codigos), codigos, cal007)
	}
}

// Prova 5 da F3: a NCM 29309051 só passa a existir em 02/02/2026 (REG-002, 404, no dia anterior).
func TestNcm29309051ComecaEm02022026(t *testing.T) {
	op := func(em string) pub.Operacao {
		var o pub.Operacao
		texto := fmt.Sprintf(`{"id":"p","versao":"1","dhFatoGerador":"%sT10:00:00-03:00","municipio":3550308,"uf":"SP",
			"itens":[{"numero":1,"cst":"000","cClassTrib":"000001","baseCalculo":100,"ncm":"29309051"}]}`, em)
		if err := json.Unmarshal([]byte(texto), &o); err != nil {
			t.Fatal(err)
		}
		return o
	}
	_, _, err := Padrao().Regular().Calcular(op("2026-02-01"))
	var e *erro.Erro
	if !errors.As(err, &e) || e.Codigo != "REG-002" || e.Status != 404 ||
		e.Detalhe != "NCM de código 29309051 não encontrada para a data 2026-02-01" {
		t.Fatalf("01/02/2026: %v", err)
	}
	if _, _, err := Padrao().Regular().Calcular(op("2026-02-02")); err != nil {
		t.Fatalf("02/02/2026: %v", err)
	}
}
