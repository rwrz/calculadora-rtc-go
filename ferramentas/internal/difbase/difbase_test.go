// SPDX-License-Identifier: MIT

package difbase

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/rwrz/calculadora-rtc-go/ferramentas/internal/basesql"
)

func base(pares ...string) Base {
	b := Base{}
	for i := 0; i < len(pares); i += 2 {
		b[pares[i]] = []byte(pares[i+1])
	}
	return b
}

func TestCompararIguais(t *testing.T) {
	a := base("T", "ID\tV\n1\tx\n2\ty\n")
	r, err := Comparar(a, a)
	if err != nil {
		t.Fatal(err)
	}
	if r.Mudou() || len(r.Tabelas) != 1 || r.Tabelas[0].LinhasA != 2 || r.Tabelas[0].LinhasB != 2 {
		t.Fatalf("%+v", r)
	}
	if md := Markdown(r, "X", 5); !strings.Contains(md, "Nenhuma diferença") {
		t.Fatal(md)
	}
}

func TestCompararTabelasNovasERemovidas(t *testing.T) {
	r, err := Comparar(base("A", "ID\n1\n", "B", "ID\n"), base("B", "ID\n", "C", "ID\n"))
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(r.TabelasNovas, []string{"C"}) || !reflect.DeepEqual(r.TabelasRemovidas, []string{"A"}) || !r.Mudou() {
		t.Fatalf("%+v", r)
	}
	if len(r.Tabelas) != 1 || r.Tabelas[0].Mudou() || r.Tabelas[0].LinhasA != 0 {
		t.Fatalf("%+v", r.Tabelas)
	}
	md := Markdown(r, "X", 5)
	for _, w := range []string{"Tabelas novas: `C`.", "Tabelas removidas: `A`.", "Tabelas sem mudança: 1."} {
		if !strings.Contains(md, w) {
			t.Errorf("falta %q em\n%s", w, md)
		}
	}
}

func TestCompararLinhas(t *testing.T) {
	a := base("T", "ID\tINI\tFIM\tVELHA\n1\t2026-12-01\t2026-12-31\ta\n2\t2026-01-01\t2026-11-30\tb\n3\tx\ty\tc\n4\tp\tq\td\n")
	b := base("T", "ID\tINI\tFIM\tNOVA\n1\t2026-12-07\t2026-12-31\tn\n2\t2026-01-01\t2026-12-06\tn\n4\tp\tq\tn\n5\t\\N\t\tn\n")
	r, err := Comparar(a, b)
	if err != nil {
		t.Fatal(err)
	}
	tb := r.Tabelas[0]
	if !tb.Mudou() || tb.LinhasA != 4 || tb.LinhasB != 4 {
		t.Fatalf("%+v", tb)
	}
	if !reflect.DeepEqual(tb.ColunasNovas, []string{"NOVA"}) || !reflect.DeepEqual(tb.ColunasRemovidas, []string{"VELHA"}) {
		t.Fatalf("colunas %v %v", tb.ColunasNovas, tb.ColunasRemovidas)
	}
	if !reflect.DeepEqual(tb.Novas, [][]string{{"5", `\N`, "", "n"}}) || !reflect.DeepEqual(tb.Removidas, [][]string{{"3", "x", "y", "c"}}) {
		t.Fatalf("novas %v removidas %v", tb.Novas, tb.Removidas)
	}
	want := []Alterada{
		{Chave: "1", Trocas: []Troca{{"INI", "2026-12-01", "2026-12-07"}}},
		{Chave: "2", Trocas: []Troca{{"FIM", "2026-11-30", "2026-12-06"}}},
	}
	if !reflect.DeepEqual(tb.Alteradas, want) {
		t.Fatalf("alteradas %+v", tb.Alteradas)
	}
	md := Markdown(r, "Título", 20)
	for _, w := range []string{
		"## Título\n",
		"| `T` | 4 | 4 | 1 | 1 | 2 |",
		"Colunas novas: `NOVA`.", "Colunas removidas: `VELHA`.",
		"Alteradas: 2 linhas.",
		"| `FIM` | 2026-11-30 | 2026-12-06 | 1 |",
		"Chaves alteradas: 1, 2\n",
		"Novas: 1 linha.\n\n| ID | INI | FIM | NOVA |\n|---|---|---|---|\n| 5 | _nulo_ | _vazio_ | n |",
		"Removidas: 1 linha.\n\n| ID | INI | FIM | VELHA |\n|---|---|---|---|\n| 3 | x | y | c |",
		"Tabelas sem mudança: 0.",
	} {
		if !strings.Contains(md, w) {
			t.Errorf("falta %q em\n%s", w, md)
		}
	}
}

func TestAgruparOrdem(t *testing.T) {
	tb := Tabela{Alteradas: []Alterada{
		{Chave: "1", Trocas: []Troca{{"B", "x", "y"}, {"A", "1", "2"}}},
		{Chave: "2", Trocas: []Troca{{"B", "x", "y"}}},
		{Chave: "3", Trocas: []Troca{{"A", "0", "2"}}},
		{Chave: "4", Trocas: []Troca{{"A", "1", "1b"}}},
		{Chave: "5", Trocas: []Troca{{"A", "1", "0"}}},
	}}
	got := tb.Agrupar()
	want := []Grupo{{Troca{"B", "x", "y"}, 2}, {Troca{"A", "0", "2"}, 1}, {Troca{"A", "1", "0"}, 1}, {Troca{"A", "1", "1b"}, 1}, {Troca{"A", "1", "2"}, 1}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("%v", got)
	}
}

func TestMarkdownLimita(t *testing.T) {
	var sa, sb strings.Builder
	sa.WriteString("ID\tV\n")
	sb.WriteString("ID\tV\n")
	for i := range 5 {
		c := string(rune('a' + i))
		sa.WriteString(c + "\tv" + c + "\n")
		sb.WriteString(c + "\tw" + c + "\n")
		sb.WriteString("n" + c + "\t|\n")
	}
	r, err := Comparar(base("T", sa.String()), base("T", sb.String()))
	if err != nil {
		t.Fatal(err)
	}
	md := Markdown(r, "X", 2)
	for _, w := range []string{
		"| `V` | va | wa | 1 |\n| `V` | vb | wb | 1 |\n| … | | | mais 3 trocas diferentes |",
		"Chaves alteradas (as primeiras 2): a, b, …",
		"Novas: 5 linhas (as primeiras 2).",
		"| na | \\| |\n| nb | \\| |\n\n",
	} {
		if !strings.Contains(md, w) {
			t.Errorf("falta %q em\n%s", w, md)
		}
	}
	if md2 := Markdown(r, "X", 5); strings.Contains(md2, "trocas diferentes") || strings.Contains(md2, "primeiras") || strings.Contains(md2, "…") {
		t.Errorf("com max igual ao total não corta:\n%s", md2)
	}
}

func TestChavesRepetidas(t *testing.T) {
	r, err := Comparar(base("T", "ID\n1\n1\n2\n"), base("T", "ID\n1\n2\n2\n"))
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(r.Tabelas[0].ChavesRepetidas, []string{"1", "2"}) || !r.Mudou() {
		t.Fatalf("%+v", r.Tabelas[0])
	}
	if md := Markdown(r, "X", 5); !strings.Contains(md, "chave repetida (`1`, `2`)") {
		t.Fatal(md)
	}
}

func TestErros(t *testing.T) {
	casos := map[string][2]string{
		"vazio":         {"", "ID\n"},
		"campos":        {"ID\tV\n1\n", "ID\tV\n"},
		"campos depois": {"ID\n", "ID\n1\t2\n"},
		"chave mudou":   {"ID\n1\n", "OUTRO\n1\n"},
	}
	for nome, c := range casos {
		if _, err := Comparar(base("T", c[0]), base("T", c[1])); err == nil {
			t.Errorf("%s: sem erro", nome)
		}
	}
}

func TestLerPastaEDeArquivos(t *testing.T) {
	dir := t.TempDir()
	if _, err := LerPasta(dir); err == nil {
		t.Fatal("pasta sem tsv aceita")
	}
	os.WriteFile(filepath.Join(dir, "T.tsv"), []byte("ID\n1\n"), 0o644)
	os.WriteFile(filepath.Join(dir, "MANIFESTO"), []byte("x"), 0o644)
	b, err := LerPasta(dir)
	if err != nil || !reflect.DeepEqual(b, base("T", "ID\n1\n")) {
		t.Fatalf("%v %v", b, err)
	}
	if _, err := LerPasta(filepath.Join(dir, "[")); err == nil {
		t.Fatal("padrão ruim aceito")
	}
	if d := DeArquivos([]basesql.Arquivo{{Nome: "T.tsv", Bytes: []byte("ID\n1\n")}}); !reflect.DeepEqual(d, b) {
		t.Fatal(d)
	}
}

func TestChaveNaPrimeira(t *testing.T) {
	ok := []basesql.Tabela{{Nome: "A", Colunas: []basesql.Coluna{{Nome: "ID", PK: true}, {Nome: "V"}}}}
	if err := ChaveNaPrimeira(ok); err != nil {
		t.Fatal(err)
	}
	ruins := []basesql.Tabela{
		{Nome: "SEGUNDA", Colunas: []basesql.Coluna{{Nome: "V"}, {Nome: "ID", PK: true}}},
		{Nome: "COMPOSTA", Colunas: []basesql.Coluna{{Nome: "A", PK: true}, {Nome: "B", PK: true}}},
		{Nome: "SEM", Colunas: []basesql.Coluna{{Nome: "A"}}},
		{Nome: "VAZIA"},
	}
	err := ChaveNaPrimeira(append(ok, ruins...))
	if err == nil || !strings.Contains(err.Error(), "SEGUNDA, COMPOSTA, SEM, VAZIA") {
		t.Fatal(err)
	}
}

func TestUmaMudancaSoJaMuda(t *testing.T) {
	a := "ID\tV\n1\tx\n"
	casos := map[string]string{
		"coluna nova":    "ID\tV\tW\n1\tx\ty\n",
		"coluna trocada": "ID\tW\n1\tx\n",
		"linha nova":     a + "2\ty\n",
		"linha removida": "ID\tV\n",
		"linha alterada": "ID\tV\n1\tz\n",
		"chave repetida": a + "1\tx\n",
	}
	for nome, b := range casos {
		r, err := Comparar(base("T", a), base("T", b))
		if err != nil {
			t.Fatal(nome, err)
		}
		if !r.Tabelas[0].Mudou() || !r.Mudou() {
			t.Errorf("%s: não mudou", nome)
		}
	}
	r, _ := Comparar(base("T", a), base("T", a, "U", a))
	if !r.Mudou() {
		t.Error("uma tabela nova só")
	}
	r, _ = Comparar(base("T", a, "U", a), base("T", a))
	if !r.Mudou() {
		t.Error("uma tabela removida só")
	}
}

func TestMarkdownNaoEscreveParteVazia(t *testing.T) {
	r, err := Comparar(base("T", "ID\tV\n1\tx\n", "U", "ID\n1\n"), base("T", "ID\tV\n1\ty\n", "U", "ID\n1\n"))
	if err != nil {
		t.Fatal(err)
	}
	md := Markdown(r, "X", 5)
	for _, nao := range []string{"Tabelas novas", "Tabelas removidas", "Atenção", "Colunas novas", "Colunas removidas", "Novas:", "Removidas:", "| `U` |"} {
		if strings.Contains(md, nao) {
			t.Errorf("%q em\n%s", nao, md)
		}
	}
	r, _ = Comparar(base("T", "ID\n1\n"), base("T", "ID\n1\n"))
	if md := Markdown(r, "X", 5); strings.Contains(md, "| Tabela |") {
		t.Errorf("tabela de resumo sem mudança:\n%s", md)
	}
}

func TestUmaChaveRepetidaNosDoisLados(t *testing.T) {
	r, err := Comparar(base("T", "ID\n1\n1\n"), base("T", "ID\n1\n1\n2\n"))
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(r.Tabelas[0].ChavesRepetidas, []string{"1"}) {
		t.Fatal(r.Tabelas[0].ChavesRepetidas)
	}
	if md := Markdown(r, "X", 5); !strings.Contains(md, "chave repetida (`1`)") {
		t.Fatal(md)
	}
}

func TestErroDizALinha(t *testing.T) {
	_, err := Comparar(base("T", "ID\tV\n1\tx\n2\n"), base("T", "ID\tV\n"))
	if err == nil || !strings.Contains(err.Error(), "linha 3 tem 1 campos") {
		t.Fatal(err)
	}
}

func TestChaveNaPrimeiraUmaRuimSo(t *testing.T) {
	so := []basesql.Tabela{{Nome: "UMA", Colunas: []basesql.Coluna{{Nome: "ID", PK: true}}}}
	if err := ChaveNaPrimeira(so); err != nil {
		t.Fatal(err)
	}
	if err := ChaveNaPrimeira([]basesql.Tabela{{Nome: "SEM", Colunas: []basesql.Coluna{{Nome: "A"}}}}); err == nil {
		t.Fatal("uma tabela ruim só passou")
	}
}

func TestMarkdownSoTabelaNovaOuSoLinhaNova(t *testing.T) {
	r, _ := Comparar(base("T", "ID\n1\n"), base("T", "ID\n1\n", "U", "ID\n"))
	if md := Markdown(r, "X", 5); strings.Contains(md, "| Tabela |") || !strings.Contains(md, "Tabelas novas: `U`.") {
		t.Errorf("só tabela nova:\n%s", md)
	}
	r, _ = Comparar(base("T", "ID\n1\n"), base("T", "ID\n1\n2\n"))
	if md := Markdown(r, "X", 5); strings.Contains(md, "Alteradas:") || strings.Contains(md, "Chaves alteradas") || !strings.Contains(md, "Novas: 1 linha.") {
		t.Errorf("só linha nova:\n%s", md)
	}
}

func TestMarkdownUmaLinhaAlterada(t *testing.T) {
	r, _ := Comparar(base("T", "ID\tV\n1\tx\n"), base("T", "ID\tV\n1\ty\n"))
	if md := Markdown(r, "X", 5); !strings.Contains(md, "Alteradas: 1 linha.") || !strings.Contains(md, "| `V` | x | y | 1 |") {
		t.Errorf("%s", md)
	}
}
