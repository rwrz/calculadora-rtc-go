// SPDX-License-Identifier: MIT

package regular

import (
	"encoding/json"
	"errors"
	"testing"
)

// N3 da revisão da F3: o EnumDeserializer do Jackson aceita o número ou o texto aparado igual ao código.
func TestCodigoEnumComoOJackson(t *testing.T) {
	for _, c := range []struct {
		json string
		n    int
	}{{`1`, 1}, {`6`, 6}, {`"1"`, 1}, {`" 1 "`, 1}, {`"6 "`, 6}, {` 2 `, 2}} {
		var e TipoEnteGov
		if err := json.Unmarshal([]byte(c.json), &e); err != nil || int(e) != c.n {
			t.Errorf("tpEnteGov %s: %d %v", c.json, e, err)
		}
	}
	for _, ruim := range []string{`"01"`, `"+1"`, `"7"`, `7`, `0`, `-1`, `"0"`, `""`, `"x"`, `1.0`, `true`, `"1.0"`} {
		var e TipoEnteGov
		if err := json.Unmarshal([]byte(ruim), &e); !errors.Is(err, ErrEnum) || e != 0 {
			t.Errorf("tpEnteGov %s: %d %v", ruim, e, err)
		}
	}
	var o TipoOperGov
	if err := json.Unmarshal([]byte(`" 5 "`), &o); err != nil || o != 5 {
		t.Errorf("tpOperGov: %d %v", o, err)
	}
	for _, ruim := range []string{`"02"`, `6`} {
		if err := json.Unmarshal([]byte(ruim), &o); !errors.Is(err, ErrEnum) {
			t.Errorf("tpOperGov %s: %v", ruim, err)
		}
	}
}

func TestEnteEquivalente(t *testing.T) {
	for _, c := range []struct {
		e                    TipoEnteGov
		uniao, estado, munic bool
	}{
		{Uniao, true, false, false}, {Estado, false, true, false}, {DistritoFederal, false, true, false},
		{Municipio, false, false, true}, {ConsorcioPublico, false, false, true}, {ComiteGestorIBS, false, false, true},
	} {
		if c.e.EhUniao() != c.uniao || c.e.EhEstado() != c.estado || c.e.EhMunicipio() != c.munic {
			t.Errorf("ente %d", c.e)
		}
	}
}
