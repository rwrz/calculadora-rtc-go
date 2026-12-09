// SPDX-License-Identifier: MIT

package geracao

import (
	"bytes"
	"context"
	"database/sql"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/rwrz/calculadora-rtc-go/ferramentas/internal/basesql"
)

// baseT monta uma base em memória com o esquema mínimo e o SQL do caso, e roda o Conferir. Cada caso ruim prova que
// a conferência recusa: é ela que barra a base nova "só dados" antes do PR automático da vigia.
func conferirSQL(t *testing.T, extra string) error {
	t.Helper()
	db, err := sql.Open("sqlite", "file::memory:?_pragma=foreign_keys(1)")
	if err != nil {
		t.Fatal(err)
	}
	db.SetMaxOpenConns(1)
	defer db.Close()
	esquema := `
CREATE TABLE PAI (PAI_ID INTEGER PRIMARY KEY, PAI_ORDEM INTEGER, PAI_VALOR REAL, PAI_INICIO_VIGENCIA TEXT, PAI_FIM_VIGENCIA TEXT);
CREATE TABLE FILHO (FIL_ID INTEGER PRIMARY KEY, FIL_PAI_ID INTEGER REFERENCES PAI (PAI_ID), FIL_NOME TEXT NOT NULL);
CREATE TABLE NCM (NCM_ID INTEGER PRIMARY KEY, NCM_INICIO_VIGENCIA TEXT);
CREATE TABLE TRATAMENTO_TRIBUTARIO (TRTR_ID INTEGER PRIMARY KEY, TRTR_EXPRESSAO_ALIQUOTA TEXT, TRTR_DESCRICAO TEXT);
INSERT INTO PAI VALUES (1, 7, 0.265, '2026-01-01', '2026-12-31');
INSERT INTO FILHO VALUES (1, 1, 'a');
INSERT INTO NCM VALUES (1, '2026-01-01T00:00:00');
INSERT INTO TRATAMENTO_TRIBUTARIO VALUES (1, '1 + 0.5 * 2', '1 +'), (2, '', NULL), (3, NULL, NULL);
`
	if _, err := db.Exec(esquema + extra); err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	tabelas, err := basesql.Esquema(db)
	if err != nil {
		t.Fatal(err)
	}
	return Conferir(ctx, db, tabelas)
}

func TestConferirAceitaBaseBoa(t *testing.T) {
	// Expressão vazia ou NULL e texto fora das colunas de expressão (TRTR_DESCRICAO) não são avaliados.
	if err := conferirSQL(t, ""); err != nil {
		t.Fatal(err)
	}
}

func TestConferirRecusa(t *testing.T) {
	casos := map[string]struct{ sql, erro string }{
		"expressão fora da gramática":               {"UPDATE TRATAMENTO_TRIBUTARIO SET TRTR_EXPRESSAO_ALIQUOTA = '1 +' WHERE TRTR_ID = 2;", "TRATAMENTO_TRIBUTARIO linha 2 TRTR_EXPRESSAO_ALIQUOTA"},
		"literal com 16 dígitos":                    {"UPDATE TRATAMENTO_TRIBUTARIO SET TRTR_EXPRESSAO_ALIQUOTA = '0.1234567890123456' WHERE TRTR_ID = 1;", "muda de valor no Double"},
		"vigência em formato novo":                  {"UPDATE PAI SET PAI_FIM_VIGENCIA = '31/12/2026';", "PAI linha 1 PAI_FIM_VIGENCIA: vigência em formato novo"},
		"vigência com hora fora de NCM e MUNICIPIO": {"UPDATE PAI SET PAI_INICIO_VIGENCIA = '2026-01-01T00:00:00';", "vigência em formato novo"},
		"vigência com hora não zero no NCM":         {"UPDATE NCM SET NCM_INICIO_VIGENCIA = '2026-01-01T10:00:00';", "vigência em formato novo"},
		"texto em coluna inteira":                   {"UPDATE PAI SET PAI_ORDEM = 'x';", "classe text em coluna inteira"},
		"texto em coluna REAL":                      {"UPDATE PAI SET PAI_VALOR = 'abc';", "classe text em coluna REAL"},
		"REAL com 16 dígitos":                       {"UPDATE PAI SET PAI_VALOR = 0.1234567890123456;", "mais de 15 dígitos"},
		"FK quebrada":                               {"PRAGMA foreign_keys = OFF; INSERT INTO FILHO VALUES (2, 99, 'c');", "foreign_key_check"},
	}
	for nome, c := range casos {
		err := conferirSQL(t, c.sql)
		if err == nil || !strings.Contains(err.Error(), c.erro) {
			t.Errorf("%s: %v (esperado %q)", nome, err, c.erro)
		}
	}
}

func TestConferirCelula(t *testing.T) {
	texto := basesql.Coluna{Nome: "X", Tipo: "TEXT", NotNull: true}
	if err := conferirCelula("T", texto, basesql.Celula{Nulo: true}); err == nil || !strings.Contains(err.Error(), "NOT NULL") {
		t.Fatal("NULL em NOT NULL", err)
	}
	if err := conferirCelula("T", basesql.Coluna{Nome: "X", Tipo: "TEXT"}, basesql.Celula{Nulo: true}); err != nil {
		t.Fatal(err)
	}
	real := basesql.Coluna{Nome: "V", Tipo: "REAL"}
	if err := conferirCelula("T", real, basesql.Celula{Classe: "real", Texto: "1e"}); err == nil || !strings.Contains(err.Error(), "não é BigDecimal") {
		t.Fatal("REAL ilegível", err)
	}
	if err := conferirCelula("T", real, basesql.Celula{Classe: "real", Texto: "123456789012345"}); err != nil {
		t.Fatal("15 dígitos cabem", err)
	}
	if err := conferirCelula("MUNICIPIO", basesql.Coluna{Nome: "M_FIM_VIGENCIA", Tipo: "TEXT"}, basesql.Celula{Classe: "text", Texto: "2026-01-01T00:00:00"}); err != nil {
		t.Fatal("MUNICIPIO guarda hora", err)
	}
	if err := conferirCelula("T", basesql.Coluna{Nome: "X", Tipo: "TEXT"}, basesql.Celula{Classe: "integer", Texto: "12"}); err == nil || !strings.Contains(err.Error(), "classe integer em coluna de texto") {
		t.Fatal("número em coluna de texto", err)
	}
	if err := conferirExpressao("0.123456789012345"); err != nil {
		t.Fatal("literal de 15 dígitos cabe", err)
	}
}

func TestConferirBaseFechada(t *testing.T) {
	db, _ := sql.Open("sqlite", "file::memory:")
	db.Close()
	if err := Conferir(context.Background(), db, nil); err == nil || !strings.Contains(err.Error(), "integrity_check") {
		t.Fatal(err)
	}
}

func TestConferirBaseCorrompida(t *testing.T) {
	arq := filepath.Join(t.TempDir(), "b.db")
	db, err := sql.Open("sqlite", "file:"+arq)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec("CREATE TABLE T (ID INTEGER PRIMARY KEY, V TEXT); CREATE INDEX T_V ON T (V);" +
		"WITH RECURSIVE n(i) AS (SELECT 1 UNION ALL SELECT i+1 FROM n WHERE i < 2000) INSERT INTO T SELECT i, 'valor ' || i FROM n;"); err != nil {
		t.Fatal(err)
	}
	db.Close()
	// Troca as linhas do índice por lixo plausível: a tabela continua legível, o integrity_check reclama.
	b, err := os.ReadFile(arq)
	if err != nil {
		t.Fatal(err)
	}
	b = bytes.ReplaceAll(b, []byte("valor 1999"), []byte("valor 0000"))
	if err := os.WriteFile(arq, b, 0o644); err != nil {
		t.Fatal(err)
	}
	db, err = sql.Open("sqlite", "file:"+arq)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	err = Conferir(context.Background(), db, nil)
	if err == nil || !strings.Contains(err.Error(), "integrity_check") || !strings.HasSuffix(err.Error(), "<nil>") {
		t.Fatal(err)
	}
}
