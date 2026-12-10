// SPDX-License-Identifier: MIT
// Origem: rr src/test/java/br/gov/serpro/rtc/config/serializer/OffsetDateTimeCustomDeserializerTest.java@1.7.3

package regular

import (
	"encoding/json"
	"errors"
	"testing"
)

func TestDataHora(t *testing.T) {
	for _, c := range []struct{ texto, data string }{
		{"2026-10-20T10:00:00-03:00", "2026-10-20"},
		{"2026-10-20T23:30:00-03:00", "2026-10-20"}, // a data local, não a UTC
		{"2026-05-22T10:57:23Z", "2026-05-22"},
		{"2026-01-01T00:00:00+14:00", "2026-01-01"},
		{"2026-01-15T13:45:00-03:00", "2026-01-15"},
		{"2026-01-15T13:45:00+18:00", "2026-01-15"}, // N2: o ZoneOffset vai até ±18:00
		{"2026-01-15T13:45:00-18:00", "2026-01-15"},
		{"2026-01-15T13:45:00-03:59", "2026-01-15"},
	} {
		var d DataHora
		if err := json.Unmarshal([]byte(`"`+c.texto+`"`), &d); err != nil {
			t.Fatalf("%s: %v", c.texto, err)
		}
		if d.Data() != c.data || d.Texto() != c.texto || d.Zero() {
			t.Fatalf("%s: %s", c.texto, d.Data())
		}
		b, err := json.Marshal(d)
		if err != nil || string(b) != `"`+c.texto+`"` {
			t.Fatalf("%s: %s %v", c.texto, b, err)
		}
	}
	for _, ruim := range []string{`"2026-10-20T10:00:00.123-03:00"`, `"2026-10-20"`, `"2026-10-20T10:00:00"`,
		`"2026-13-20T10:00:00Z"`, `"2026-02-30T10:00:00Z"`, `"2026-10-20t10:00:00Z"`, `20261020`, `"2026-10-20T10:00:00-0300"`,
		`"2026-01-15T13:45:00+0300"`, `"2026-01-15T13:45:00+03"`, `"2026-01-15T13:45:00.000-03:00"`,
		`"2026-01-15T13:45:00.123456-03:00"`, `"2026-01-15T13:45:00+03:00[Europe/Moscow]"`, `"2026-01-15T13:45:00"`,
		`"2026-01-15 13:45:00"`, `"2026-02-28T25:45:00.000-03:00"`, `"2026-02-28T25:45:00.000Z"`, `"2026-02-28T25:45-03:00"`,
		`"2026-02-30T13:45:00-03:00"`, `"2026-02-28T25:45:00-03:00"`, `"QUALQUERCOISAQUENAOSEJAUMADATAHORA"`,
		`"2026-01-15T13:45:00+18:01"`, `"2026-01-15T13:45:00-19:00"`, `"2026-01-15T13:45:00-23:59"`,
		`"2026-10-20T10:00:00-03:60"`, `"2026-10-20T10:00:00+05:60"`, `"2026-10-20T10:00:00-00:60"`, // N2 da F3
		`"2026-10-20T10:00:00-03:99"`} {
		var d DataHora
		if err := json.Unmarshal([]byte(ruim), &d); !errors.Is(err, ErrDataHora) {
			t.Errorf("%s: esperava ErrDataHora, veio %v", ruim, err)
		}
	}
	if (DataHora{}).Data() != "" || !(DataHora{}).Zero() {
		t.Fatal("zero")
	}
}
