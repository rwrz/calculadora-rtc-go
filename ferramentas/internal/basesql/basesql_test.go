// SPDX-License-Identifier: MIT

package basesql

import (
	"crypto/sha256"
	"encoding/hex"
	"testing"
)

func TestEscaparETSV(t *testing.T) {
	tb := Tabela{Nome: "X", Colunas: []Coluna{{Nome: "X_ID"}, {Nome: "X_TEXTO"}}}
	got := string(TSV(tb, [][]Celula{
		{{Classe: "integer", Texto: "1"}, {Classe: "text", Texto: "a\tb\nc\rd\\e"}},
		{{Classe: "integer", Texto: "2"}, {Nulo: true}},
	}))
	if want := "X_ID\tX_TEXTO\n1\ta\\tb\\nc\\rd\\\\e\n2\t\\N\n"; got != want {
		t.Fatalf("%q", got)
	}
}

func TestTotalEhOSha256DasSomasEmOrdem(t *testing.T) {
	arqs := []Arquivo{{SHA256: "aa"}, {SHA256: "bb"}}
	h := sha256.Sum256([]byte("aa\nbb\n"))
	if Total(arqs) != hex.EncodeToString(h[:]) {
		t.Fatal(Total(arqs))
	}
	if Total(arqs) == Total([]Arquivo{{SHA256: "bb"}, {SHA256: "aa"}}) {
		t.Fatal("a ordem tem de mudar o total")
	}
}

func TestIgnorada(t *testing.T) {
	for nome, ign := range map[string]bool{"flyway_schema_history": true, "sqlite_stat1": true, "NCM": false} {
		if ignorada(nome) != ign {
			t.Errorf("%s", nome)
		}
	}
}
