// SPDX-License-Identifier: MIT
// Origem: rr src/main/java/br/gov/serpro/rtc/config/serializer/OffsetDateTimeCustomDeserializer.java@1.7.3

package regular

import (
	"encoding/json"
	"errors"
	"regexp"
	"time"
)

// padraoDataHora é o PATTERN do OffsetDateTimeCustomDeserializer: sem fração de segundo, com deslocamento ou Z.
var padraoDataHora = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}([+-]\d{2}:\d{2}|Z)$`)

// ErrDataHora é a recusa do desserializador de data e hora do Java.
var ErrDataHora = errors.New("regular: data e hora fora do formato 2026-01-05T13:45:00-03:00 ou 2026-05-22T10:57:23Z")

// DataHora é um OffsetDateTime do Java: o texto recebido, já conferido.
type DataHora struct{ texto string }

// NovaDataHora confere o texto como o Java (regex e ISO_OFFSET_DATE_TIME, com o deslocamento de no máximo
// ±18:00 do ZoneOffset).
func NovaDataHora(s string) (DataHora, error) {
	if !padraoDataHora.MatchString(s) {
		return DataHora{}, ErrDataHora
	}
	if _, err := time.Parse(time.RFC3339, s); err != nil {
		return DataHora{}, ErrDataHora
	}
	if s[len(s)-1] != 'Z' && (s[len(s)-5:] > "18:00" || s[len(s)-2:] > "59") {
		return DataHora{}, ErrDataHora // ZoneOffset: no máximo ±18:00, minuto até 59
	}
	return DataHora{texto: s}, nil
}

// Texto é o texto recebido.
func (d DataHora) Texto() string { return d.texto }

// Data é o toLocalDate(): a data no próprio deslocamento, que é a data escrita ("AAAA-MM-DD").
func (d DataHora) Data() string {
	if len(d.texto) < 10 {
		return ""
	}
	return d.texto[:10]
}

// Zero diz se a data não foi informada.
func (d DataHora) Zero() bool { return d.texto == "" }

// MarshalJSON devolve o texto recebido.
func (d DataHora) MarshalJSON() ([]byte, error) { return json.Marshal(d.texto) }

// UnmarshalJSON aplica a regra do Java.
func (d *DataHora) UnmarshalJSON(b []byte) error {
	var s string
	if err := json.Unmarshal(b, &s); err != nil {
		return ErrDataHora
	}
	v, err := NovaDataHora(s)
	if err != nil {
		return err
	}
	*d = v
	return nil
}
