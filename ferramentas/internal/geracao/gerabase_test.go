// SPDX-License-Identifier: MIT

package geracao

import (
	"testing"
	"time"

	"github.com/rwrz/calculadora-rtc-go/ferramentas/internal/basesql"
)

func TestNomesGo(t *testing.T) {
	for in, want := range map[string]string{"CLASSIF_NBS_INDOP_LC": "ClassifNbsIndopLc", "UF": "Uf", "A__B": "AB"} {
		if got := NomeGo(in); got != want {
			t.Errorf("NomeGo(%s) = %s", in, got)
		}
	}
	for in, want := range map[string]string{"CLTR_IN_APROPRIACAO_CREDITOS_ADQUIRENTES_CBS": "InApropriacaoCreditosAdquirentesCbs", "UF_CD": "Cd", "SEMPREFIXO": "Semprefixo"} {
		if got := CampoGo(in); got != want {
			t.Errorf("CampoGo(%s) = %s", in, got)
		}
	}
}

func TestTipoGo(t *testing.T) {
	for _, c := range []struct {
		col  basesql.Coluna
		want string
	}{
		{basesql.Coluna{Nome: "X_ID", Tipo: "INTEGER", NotNull: true}, "int64"},
		{basesql.Coluna{Nome: "X_ID", Tipo: "INTEGER"}, "*int64"},
		{basesql.Coluna{Nome: "X_VALOR", Tipo: "REAL", NotNull: true}, "decimal.Decimal"},
		{basesql.Coluna{Nome: "X_INICIO_VIGENCIA", Tipo: "TEXT", NotNull: true}, "Data"},
		{basesql.Coluna{Nome: "X_FIM_VIGENCIA", Tipo: "TEXT"}, "*Data"},
		{basesql.Coluna{Nome: "X_TEXTO", Tipo: "TEXT"}, "*string"},
	} {
		if got := tipoCampo(c.col); got != c.want {
			t.Errorf("%+v: %s, esperado %s", c.col, got, c.want)
		}
	}
}

func TestOrdemDeVersoesDoFlyway(t *testing.T) {
	for _, c := range []struct {
		a, b string
		want int
	}{{"0074", "0100", -1}, {"1.10", "1.9", 1}, {"1", "1.0", 0}, {"0011", "0011", 0}, {"2", "1_9", 1}} {
		got, err := compararVersao(c.a, c.b)
		if err != nil || got != c.want {
			t.Errorf("%s × %s: %d %v", c.a, c.b, got, err)
		}
	}
	if _, err := compararVersao("1.a", "1"); err == nil {
		t.Error("versão com letra")
	}
}

func TestTransacional(t *testing.T) {
	if Transacional("PRAGMA foreign_keys = OFF;\nUPDATE X SET Y = 1;") || !Transacional("PRAGMA defer_foreign_keys = ON;") ||
		!Transacional("INSERT INTO X VALUES (1);") {
		t.Fatal("regra do PRAGMA foreign_keys")
	}
}

func TestCarimboSoTrocaDentroDaJanela(t *testing.T) {
	inicio := time.Date(2026, 12, 9, 18, 0, 0, 0, time.UTC)
	fim := inicio.Add(time.Minute)
	relogio := time.Date(2026, 11, 26, 0, 0, 0, 0, time.UTC)
	if got, ok := carimbo("2026-12-09 18:00:30", inicio, fim, relogio); !ok || got != "2026-11-26 00:00:00" {
		t.Fatalf("%q %v", got, ok)
	}
	if _, ok := carimbo("2026-11-04 00:00:00", inicio, fim, relogio); ok {
		t.Fatal("data fora da janela não é relógio")
	}
	if _, ok := carimbo("texto", inicio, fim, relogio); ok {
		t.Fatal("texto não é relógio")
	}
}

func TestVigencia(t *testing.T) {
	if !Vigencia("NCM_INICIO_VIGENCIA") || !Vigencia("X_FIM_VIGENCIA") || Vigencia("VRBD_DATA") {
		t.Fatal("Vigencia")
	}
}
