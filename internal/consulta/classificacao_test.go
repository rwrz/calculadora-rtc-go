// SPDX-License-Identifier: MIT

package consulta

import (
	"testing"

	"github.com/rwrz/calculadora-rtc-go/decimal"
)

// TestDataLocal é o parseToLocalDate: só AAAA-MM-DD de uma data que existe; o resto vira nulo.
func TestDataLocal(t *testing.T) {
	for s, ok := range map[string]bool{
		"2026-02-01": true, "2026-02-30": false, "2026-2-01": false, "2026-02-01T00:00": false,
		" 2026-02-01": false, "": false, "x": false,
	} {
		got := dataLocal(&s)
		if (got != nil) != ok || (ok && *got != s) {
			t.Errorf("dataLocal(%q) = %v", s, got)
		}
	}
	if dataLocal(nil) != nil {
		t.Error("dataLocal(nil)")
	}
}

// TestComoDouble: o Double.toString dos percentuais (ao menos uma casa, sem zeros à direita).
func TestComoDouble(t *testing.T) {
	for in, quero := range map[string]string{"60": "60.0", "60.00": "60.0", "0": "0.0", "0.3650": "0.365", "60.5": "60.5", "1E+2": "100.0"} {
		x := decimal.DeTextoOuPanico(in)
		if got := comoDouble(&x); got == nil || decimal.Decimal(*got).String() != quero {
			t.Errorf("comoDouble(%s) = %v, quero %s", in, got, quero)
		}
	}
	if comoDouble(nil) != nil {
		t.Error("comoDouble(nil)")
	}
}
