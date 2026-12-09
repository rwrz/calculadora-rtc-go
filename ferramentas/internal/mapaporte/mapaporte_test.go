// SPDX-License-Identifier: MIT

package mapaporte

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func escrever(t *testing.T, dir, nome, conteudo string) {
	t.Helper()
	p := filepath.Join(dir, nome)
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(conteudo), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestLerOrigens(t *testing.T) {
	dir := t.TempDir()
	escrever(t, dir, "b/b.go", "// SPDX-License-Identifier: MIT\n// Origem: rr src/main/java/X.java@1.7.3\n// Origem: sn src/main/java/Y.java@1.0.2\n\npackage b\n// Origem: rr src/main/java/DEPOIS.java@1.7.3\n")
	escrever(t, dir, "a/a_test.go", "// Origem: rr src/main/java/X.java@1.7.2\npackage a\n")
	escrever(t, dir, "testdata/t.go", "// Origem: rr src/main/java/T.java@1\npackage t\n")
	escrever(t, dir, ".oculta/o.go", "// Origem: rr src/main/java/O.java@1\npackage o\n")
	escrever(t, dir, "c/leia.txt", "// Origem: rr src/main/java/L.java@1\n")
	escrever(t, dir, "c/sem.go", "// Origem: rr src/main/java/S.java@1")
	o, err := LerOrigens(dir)
	if err != nil {
		t.Fatal(err)
	}
	want := Origens{
		{"rr", "src/main/java/X.java"}: {{"a/a_test.go", "1.7.2"}, {"b/b.go", "1.7.3"}},
		{"sn", "src/main/java/Y.java"}: {{"b/b.go", "1.0.2"}},
		{"rr", "src/main/java/S.java"}: {{"c/sem.go", "1"}},
	}
	if !reflect.DeepEqual(o, want) {
		t.Fatalf("%v", o)
	}
}

func TestLerOrigensMalformada(t *testing.T) {
	for _, l := range []string{"xx a.java@1", "rr a.java", "rr @1", "rr a.java@", "rr", "rr a.java@1 x"} {
		dir := t.TempDir()
		escrever(t, dir, "a.go", "// Origem: "+l+"\npackage a\n")
		if _, err := LerOrigens(dir); err == nil || !strings.Contains(err.Error(), "a.go:1") {
			t.Errorf("%q: %v", l, err)
		}
	}
	if _, err := LerOrigens(filepath.Join(t.TempDir(), "nao")); err == nil {
		t.Error("raiz inexistente aceita")
	}
}

func TestLerExcluidos(t *testing.T) {
	dir := t.TempDir()
	escrever(t, dir, "e.txt", "# comentário\n\nrr src/A.java motivo com espaços \nsn src/B.java outro\n")
	e, err := LerExcluidos(filepath.Join(dir, "e.txt"))
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(e, Excluidos{{"rr", "src/A.java"}: "motivo com espaços", {"sn", "src/B.java"}: "outro"}) {
		t.Fatal(e)
	}
	for _, l := range []string{"rr src/A.java", "xx src/A.java m", "rr src/A.java  "} {
		escrever(t, dir, "r.txt", l+"\n")
		if _, err := LerExcluidos(filepath.Join(dir, "r.txt")); err == nil || !strings.Contains(err.Error(), ":1:") {
			t.Errorf("%q: %v", l, err)
		}
	}
	if _, err := LerExcluidos(filepath.Join(dir, "nao.txt")); err == nil {
		t.Error("arquivo inexistente aceito")
	}
}

func TestLerNameStatus(t *testing.T) {
	ms, err := LerNameStatus("M\tpom.xml\nA\tflyway/sql/V1.sql\n\n")
	if err != nil || !reflect.DeepEqual(ms, []Mudanca{{"M", "pom.xml"}, {"A", "flyway/sql/V1.sql"}}) {
		t.Fatal(ms, err)
	}
	if ms, err := LerNameStatus(""); err != nil || ms != nil {
		t.Fatal(ms, err)
	}
	for _, l := range []string{"R100\ta\tb", "M", "\tx", "M\t"} {
		if _, err := LerNameStatus(l); err == nil {
			t.Errorf("%q aceito", l)
		}
	}
}

func TestTipo(t *testing.T) {
	casos := map[string]string{
		"src/main/java/a/B.java":          "principal",
		"src/main/java/a/b.properties":    "outro",
		"src/main/resources/x.yml":        "outro",
		"src/test/java/a/BTest.java":      "teste",
		"src/test/resources/f.json":       "teste",
		"flyway/sql/manutencao/V0074.sql": "flyway",
		"flyway/flyway-pro.conf":          "outro",
		"pom.xml":                         "outro",
		"x/src/main/java/a/B.java":        "outro",
	}
	for p, want := range casos {
		if got := Tipo(p); got != want {
			t.Errorf("%s: %s, quero %s", p, got, want)
		}
	}
}

func TestMapearEMarkdown(t *testing.T) {
	o := Origens{
		{"rr", "src/main/java/br/A.java"}:     {{"internal/a.go", "1.7.3"}, {"x/b.go", "1.7.2"}},
		{"sn", "src/main/java/br/N.java"}:     {{"sn.go", "1.0.2"}},
		{"rr", "src/test/java/br/ATest.java"}: {{"a_test.go", "1.7.3"}},
	}
	e := Excluidos{{"rr", "src/main/java/br/Spring.java"}: "config | do Spring"}
	ms := []Mudanca{
		{"M", "src/main/java/br/A.java"}, {"A", "src/main/java/br/Nova.java"}, {"D", "src/main/java/br/Velha.java"},
		{"M", "src/main/java/br/Spring.java"}, {"M", "src/main/java/br/N.java"},
		{"M", "src/test/java/br/ATest.java"}, {"A", "src/test/resources/f.json"},
		{"A", "flyway/sql/V2.sql"}, {"M", "pom.xml"}, {"T", "README.md"},
	}
	m := Mapear("rr", "1.6.1", "1.7.3", ms, o, e)
	if len(m.Principal) != 5 || len(m.Teste) != 2 || len(m.Flyway) != 1 || len(m.Outros) != 2 {
		t.Fatalf("%+v", m)
	}
	sem := SemMapa(m.Principal)
	if len(sem) != 2 || sem[0].Caminho != "src/main/java/br/Nova.java" || sem[1].Caminho != "src/main/java/br/N.java" {
		t.Fatalf("sem mapa %+v", sem)
	}
	md := Markdown(m)
	for _, w := range []string{
		"## Mapa do porte: rr 1.6.1 → 1.7.3\n",
		"### Código Java (`src/main/java`): 5 arquivos (1 novo, 1 apagado, 3 mudados)\n\nSem mapeamento (nem `Origem` nem `porte/excluidos.txt`): 2.\n",
		"| M | `br/A.java` | `internal/a.go` (1.7.3)<br>`x/b.go` (1.7.2) |",
		"| A | `br/Nova.java` | **sem mapeamento** |",
		"| D | `br/Velha.java` | — |",
		"| M | `br/Spring.java` | excluído: config \\| do Spring |",
		"| M | `br/N.java` | **sem mapeamento** |",
		"### Testes Java (`src/test`): 2 arquivos (1 novo, 1 mudado)\n\nSem mapeamento (nem `Origem` nem `porte/excluidos.txt`): 1.\n",
		"| M | `java/br/ATest.java` | `a_test.go` (1.7.3) |",
		"### Scripts Flyway (`flyway/sql`): 1 arquivo (1 novo)\n\n- A `flyway/sql/V2.sql`\n",
		"### Outros arquivos: 2 arquivos (1 mudado, 1 com tipo trocado)\n\n- M `pom.xml`\n- T `README.md`\n",
	} {
		if !strings.Contains(md, w) {
			t.Errorf("falta %q em\n%s", w, md)
		}
	}
	vazio := Markdown(Mapear("sn", "a", "b", nil, o, e))
	if vazio != "## Mapa do porte: sn a → b\n\nNenhum arquivo mudou.\n" {
		t.Fatal(vazio)
	}
	so := Markdown(Mapear("rr", "a", "b", []Mudanca{{"M", "src/main/java/br/A.java"}, {"T", "x"}, {"T", "y"}}, o, e))
	if strings.Contains(so, "Sem mapeamento") || strings.Contains(so, "Testes") || strings.Contains(so, "Flyway") || !strings.Contains(so, "2 arquivos (2 com tipo trocado)") {
		t.Fatal(so)
	}
}

func TestLerUpstream(t *testing.T) {
	c40 := strings.Repeat("a", 40)
	es, err := LerUpstream("# x\nrr 1.7.3 " + c40 + " V0074\n\nsn 1.0.2 " + c40 + "\n")
	if err != nil || !reflect.DeepEqual(es, []Espelho{{"rr", "1.7.3", c40, "V0074"}, {"sn", "1.0.2", c40, ""}}) {
		t.Fatal(es, err)
	}
	for _, l := range []string{"rr 1.7.3", "xx 1 " + c40, "rr 1 abc", "rr 1 " + c40 + " V1 extra"} {
		if _, err := LerUpstream(l); err == nil || !strings.Contains(err.Error(), ":1:") {
			t.Errorf("%q: %v", l, err)
		}
	}
}

func TestCobrir(t *testing.T) {
	arvores := map[string][]string{
		"c173":  {"src/main/java/A.java", "src/main/java/B.java", "src/main/java/C.java", "src/test/java/ATest.java", "src/main/resources/x.yml", "pom.xml", "outro/Z.java"},
		"1.7.3": {"src/main/java/A.java", "src/test/java/ATest.java"},
		"1.7.2": {"src/main/java/Velha.java"},
	}
	listar := func(ref string) ([]string, error) {
		if a, ok := arvores[ref]; ok {
			return a, nil
		}
		return nil, errors.New("ref desconhecido " + ref)
	}
	o := Origens{
		{"rr", "src/main/java/A.java"}:     {{"a.go", "1.7.3"}},
		{"rr", "src/test/java/ATest.java"}: {{"a_test.go", "1.7.3"}},
		{"rr", "src/main/java/Velha.java"}: {{"v.go", "1.7.2"}},
		{"rr", "src/main/java/Sumiu.java"}: {{"s.go", "1.7.3"}},
		{"sn", "src/main/java/A.java"}:     {{"sn.go", "9.9"}},
	}
	ex := Excluidos{{"rr", "src/main/java/B.java"}: "m", {"rr", "src/main/java/Fora.java"}: "m", {"sn", "x"}: "m"}
	c, err := Cobrir(Espelho{"rr", "1.7.3", "c173", "V0074"}, o, ex, listar)
	if err != nil {
		t.Fatal(err)
	}
	want := Cobertura{
		Espelho: Espelho{"rr", "1.7.3", "c173", "V0074"}, Java: 4, Portados: 2, Excluidos: 1,
		SemMapa:       []string{"src/main/java/C.java"},
		Inexistentes:  []string{"s.go: src/main/java/Sumiu.java@1.7.3"},
		Atrasados:     []string{"v.go: src/main/java/Velha.java@1.7.2"},
		ExcluidoSobra: []string{"src/main/java/Fora.java"},
	}
	if !reflect.DeepEqual(c, want) {
		t.Fatalf("%+v", c)
	}
	if c.Limpa() || !(Cobertura{}).Limpa() {
		t.Fatal("Limpa")
	}
	md := MarkdownCobertura([]Cobertura{c}, 0)
	for _, w := range []string{
		"| rr | 1.7.3 | 4 | 2 | 1 | 1 | 1 | 1 | 1 |",
		"### rr: citação de arquivo que não existe na tag citada (1)\n\n- … mais 1\n",
		"### rr: sem mapeamento (1)",
	} {
		if !strings.Contains(md, w) {
			t.Errorf("falta %q em\n%s", w, md)
		}
	}
	if md := MarkdownCobertura([]Cobertura{c}, 5); !strings.Contains(md, "- `s.go: src/main/java/Sumiu.java@1.7.3`\n") {
		t.Error(md)
	}
	if _, err := Cobrir(Espelho{"rr", "1.7.3", "nada", ""}, o, ex, listar); err == nil {
		t.Error("commit desconhecido aceito")
	}
	if _, err := Cobrir(Espelho{"sn", "1.0.2", "c173", ""}, o, ex, listar); err == nil || !strings.Contains(err.Error(), "sn.go cita") {
		t.Errorf("tag citada desconhecida: %v", err)
	}
}

func TestMarkdownUmaParteSo(t *testing.T) {
	// Cada par de partes não vazias (o resto vazio) ainda é "mudou".
	partes := []Mapa{
		{Principal: []Item{{Mudanca: Mudanca{"M", "a"}}}, Teste: []Item{{Mudanca: Mudanca{"M", "b"}}}},
		{Teste: []Item{{Mudanca: Mudanca{"M", "b"}}}, Flyway: []Mudanca{{"A", "c"}}},
		{Flyway: []Mudanca{{"A", "c"}}, Outros: []Mudanca{{"M", "d"}}},
	}
	for i, m := range partes {
		if strings.Contains(Markdown(m), "Nenhum arquivo mudou") {
			t.Errorf("caso %d", i)
		}
	}
}

func TestLimpaComUmaListaSo(t *testing.T) {
	for i, c := range []Cobertura{
		{SemMapa: []string{"a"}, Inexistentes: []string{"b"}},
		{Inexistentes: []string{"b"}, Atrasados: []string{"c"}},
		{Atrasados: []string{"c"}, ExcluidoSobra: []string{"d"}},
	} {
		if c.Limpa() {
			t.Errorf("caso %d limpo", i)
		}
	}
}

func TestListaCortaComMaisUm(t *testing.T) {
	md := MarkdownCobertura([]Cobertura{{Espelho: Espelho{Calc: "rr"}, SemMapa: []string{"a", "b", "c"}}}, 1)
	if !strings.Contains(md, "- `a`\n- … mais 2\n") {
		t.Fatal(md)
	}
}
