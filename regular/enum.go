// SPDX-License-Identifier: MIT
// Origem: rr src/main/java/br/gov/serpro/rtc/api/model/input/calculadora/enumeration/TipoEnteGovernamental.java@1.7.3
// Origem: rr src/main/java/br/gov/serpro/rtc/api/model/input/calculadora/enumeration/TipoOperacaoGovernamental.java@1.7.3
// Origem: rr src/main/java/br/gov/serpro/rtc/domain/model/enumeration/TipoWarningDadosSimulados.java@1.7.3

package regular

import (
	"encoding/json"
	"errors"
	"strconv"
	"strings"
)

// TipoEnteGov é o TipoEnteGovernamental: o código do ente que compra (1 a 6). No JSON é o número.
type TipoEnteGov int

// Os entes governamentais.
const (
	Uniao            TipoEnteGov = 1
	Estado           TipoEnteGov = 2
	DistritoFederal  TipoEnteGov = 3
	Municipio        TipoEnteGov = 4
	ConsorcioPublico TipoEnteGov = 5
	ComiteGestorIBS  TipoEnteGov = 6
)

// equivalente é o tipoEnteEquivalente: o DF conta como Estado; consórcio e Comitê Gestor, como Município.
func (t TipoEnteGov) equivalente() TipoEnteGov {
	switch t {
	case DistritoFederal:
		return Estado
	case ConsorcioPublico, ComiteGestorIBS:
		return Municipio
	}
	return t
}

// EhUniao é o isUniao.
func (t TipoEnteGov) EhUniao() bool { return t.equivalente() == Uniao }

// EhEstado é o isEstado.
func (t TipoEnteGov) EhEstado() bool { return t.equivalente() == Estado }

// EhMunicipio é o isMunicipio.
func (t TipoEnteGov) EhMunicipio() bool { return t.equivalente() == Municipio }

// TipoOperGov é o TipoOperacaoGovernamental (1 a 5). No JSON é o número.
type TipoOperGov int

// ErrEnum é a recusa do Jackson a um valor fora do conjunto (400 de JSON ilegível no Java).
var ErrEnum = errors.New("regular: valor fora do conjunto")

// codigoEnum lê o código como o EnumDeserializer do Jackson: o número; ou o texto aparado igual ao texto do código
// (" 1 " passa, "01" não).
func codigoEnum(b []byte, max int) (int, error) {
	s := string(b) // o encoding/json entrega o valor sem espaço em volta
	if strings.HasPrefix(s, `"`) {
		_ = json.Unmarshal(b, &s) // texto JSON já validado pelo encoding/json
		s = branco(s)
	}
	n, err := strconv.Atoi(s)
	if err != nil || strconv.Itoa(n) != s || n < 1 || n > max {
		return 0, ErrEnum
	}
	return n, nil
}

// UnmarshalJSON aceita o código, como o @JsonValue do Java.
func (t *TipoEnteGov) UnmarshalJSON(b []byte) error {
	n, err := codigoEnum(b, int(ComiteGestorIBS))
	*t = TipoEnteGov(n)
	return err
}

// MarshalJSON devolve o código.
func (t TipoEnteGov) MarshalJSON() ([]byte, error) { return []byte(strconv.Itoa(int(t))), nil }

// UnmarshalJSON aceita o código, como o @JsonValue do Java.
func (t *TipoOperGov) UnmarshalJSON(b []byte) error {
	n, err := codigoEnum(b, 5)
	*t = TipoOperGov(n)
	return err
}

// MarshalJSON devolve o código.
func (t TipoOperGov) MarshalJSON() ([]byte, error) { return []byte(strconv.Itoa(int(t))), nil }

// Aviso é o TipoWarningDadosSimulados: o valor do cabeçalho x-warning-dados-simulados do Java.
type Aviso int

// Os avisos de dados simulados.
const (
	AvisoGeral                   Aviso = 1
	AvisoComprasGovernamentais   Aviso = 2
	AvisoImpostoSeletivo         Aviso = 3
	AvisoComprasGovernamentaisIS Aviso = 4
	AvisoAliquotasFicticias      Aviso = 5
	AvisoCalculosSimulados       Aviso = 6
)
