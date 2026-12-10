// SPDX-License-Identifier: MIT

package regular

import (
	"encoding/json"
	"fmt"
	"testing"

	"github.com/rwrz/calculadora-rtc-go/decimal"
	pub "github.com/rwrz/calculadora-rtc-go/regular"
)

// gabaritoElementos é o ElementoBaseCalculo do Java 1.7.3, transcrito do enum (tag, subtrai, RG, IS, natureza,
// de, até, só NF-e).
var gabaritoElementos = []struct {
	tag             string
	subtrai, rg, is bool
	natureza        natureza
	de, ate         int
	so55            bool
}{
	{"vProd", false, true, true, nenhuma, 2026, 2033, false},
	{"vFrete", false, true, true, nenhuma, 2026, 2033, false},
	{"vSeg", false, true, true, nenhuma, 2026, 2033, false},
	{"vOutro", false, true, true, nenhuma, 2026, 2033, false},
	{"vII", false, true, true, bem, 2026, 2033, true},
	{"vIS", false, true, false, nenhuma, 2027, 2033, false},
	{"vDesc", true, true, true, nenhuma, 2026, 2033, false},
	{"vPIS", true, true, true, nenhuma, 2026, 2026, false},
	{"vCOFINS", true, true, true, nenhuma, 2026, 2026, false},
	{"vICMS", true, true, true, bem, 2026, 2032, false},
	{"vICMSUFDest", true, true, true, bem, 2026, 2032, true},
	{"vFCP", true, true, true, bem, 2026, 2032, false},
	{"vFCPUFDest", true, true, true, bem, 2026, 2032, true},
	{"vICMSMono", true, true, true, bem, 2026, 2032, false},
	{"vISSQN", true, true, true, servico, 2026, 2032, false},
}

func componente(t *testing.T, tag, valor string) *pub.ComponentesBaseCalculo {
	t.Helper()
	var c pub.ComponentesBaseCalculo
	if err := json.Unmarshal([]byte(fmt.Sprintf(`{%q:%s}`, tag, valor)), &c); err != nil {
		t.Fatal(err)
	}
	return &c
}

// TestBasesUnificadasPorElemento passa cada elemento, sozinho, por todo ano, natureza e modelo.
func TestBasesUnificadasPorElemento(t *testing.T) {
	if len(gabaritoElementos) != len(elementos) {
		t.Fatalf("%d elementos no porte, %d no Java", len(elementos), len(gabaritoElementos))
	}
	for _, g := range gabaritoElementos {
		c := componente(t, g.tag, "1")
		if !possuiComponentes(c) {
			t.Errorf("%s: possuiComponentes = false", g.tag)
		}
		for ano := 2025; ano <= 2034; ano++ {
			for _, n := range []natureza{nenhuma, bem, servico} {
				for _, tp := range []int64{55, 65} {
					compoe := ano >= g.de && ano <= g.ate && (g.natureza == nenhuma || g.natureza == n) &&
						(tp == 55 || !g.so55)
					quero := func(entra bool) string {
						switch {
						case !compoe || !entra:
							return "0"
						case g.subtrai:
							return "-1"
						}
						return "1"
					}
					rg, is, err := basesUnificadas(c, ano, n, &tp)
					if err != nil {
						t.Fatal(err)
					}
					if rg.Comparar(decimal.DeTextoOuPanico(quero(g.rg))) != 0 || is.Comparar(decimal.DeTextoOuPanico(quero(g.is))) != 0 {
						t.Errorf("%s %d natureza %d modelo %d: rg %s is %s, quero %s e %s", g.tag, ano, n, tp, rg, is, quero(g.rg), quero(g.is))
					}
				}
			}
		}
	}
}

func TestBasesUnificadasSomaESubtrai(t *testing.T) {
	var c pub.ComponentesBaseCalculo
	if err := json.Unmarshal([]byte(`{"vProd":100,"vFrete":10,"vIS":5,"vDesc":3,"vICMS":7,"vII":0}`), &c); err != nil {
		t.Fatal(err)
	}
	tp := int64(55)
	rg, is, err := basesUnificadas(&c, 2027, bem, &tp)
	if err != nil || rg.Comparar(*dec("105")) != 0 || is.Comparar(*dec("100")) != 0 {
		t.Fatalf("rg %s is %s %v", rg, is, err)
	}
	for _, tp := range []*int64{nil, ptrInt(57), ptrInt(0)} {
		if _, _, err := basesUnificadas(&c, 2027, bem, tp); err == nil || err.Status != 400 {
			t.Errorf("modelo %v: %v", tp, err)
		}
	}
	if possuiComponentes(nil) || possuiComponentes(&pub.ComponentesBaseCalculo{}) {
		t.Error("possuiComponentes vazio")
	}
	if !possuiComponentes(componente(t, "vISSQN", "0")) {
		t.Error("possuiComponentes com zero informado")
	}
}

func ptrInt(n int64) *int64 { return &n }
