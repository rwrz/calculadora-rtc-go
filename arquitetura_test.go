// SPDX-License-Identifier: MIT
// Origem: rr src/test/java/br/gov/serpro/rtc/testesunitarios/shared/Teste_ArquiteturaArredondamento.java@1.7.3

package rtc

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// Regra de import do desenho §3.1. Cada pacote da biblioteca cai numa camada; a camada diz o que ele pode importar.
const modulo = "github.com/rwrz/calculadora-rtc-go"

type camada int

const (
	valor camada = iota
	contrato
	formato
	dominio
	adaptador
	composicao
)

func camadaDe(pacote string) (camada, bool) {
	switch {
	case pacote == "":
		return composicao, true
	case pacote == "decimal":
		return valor, true
	case slices.Contains([]string{"erro", "regular", "simples", "consulta", "xml"}, pacote):
		return contrato, true
	case pacote == "internal/tabela":
		return formato, true
	case slices.Contains([]string{"internal/expressao", "internal/nomenclatura", "internal/regular", "internal/simples", "internal/consulta"}, pacote):
		return dominio, true
	case pacote == "internal/base":
		return adaptador, true
	}
	return 0, false
}

const apd = "github.com/cockroachdb/apd/v3"

// proibidoNoDominio são pacotes da stdlib que o domínio não usa: ele não lê disco, rede nem embed.
var proibidoNoDominio = []string{"embed", "os", "io/fs"}

// verificarImport devolve a violação ("" se nenhuma) de pacote importar caminho.
func verificarImport(pacote, caminho string) string {
	c, ok := camadaDe(pacote)
	if !ok {
		return "pacote " + pacote + " fora das camadas do desenho §3.1"
	}
	interno, doModulo := strings.CutPrefix(caminho, modulo+"/")
	if caminho == modulo {
		interno, doModulo = "", true
	}
	stdlib := !strings.Contains(strings.SplitN(caminho, "/", 2)[0], ".")
	switch c {
	case composicao:
		return ""
	case valor:
		if stdlib || caminho == apd {
			return ""
		}
	case contrato:
		if stdlib || interno == "decimal" || interno == "erro" ||
			(interno == "regular" && slices.Contains([]string{"simples", "consulta", "xml"}, pacote)) {
			return ""
		}
	case formato:
		if stdlib || interno == "decimal" {
			return ""
		}
	case dominio:
		if stdlib {
			if slices.Contains(proibidoNoDominio, caminho) || caminho == "net" || strings.HasPrefix(caminho, "net/") {
				return pacote + " (domínio) não lê disco, rede nem embed: " + caminho
			}
			return ""
		}
		if doModulo {
			if cd, ok := camadaDe(interno); ok && (cd == valor || cd == contrato || cd == formato) {
				return ""
			}
			if interno == "internal/expressao" || interno == "internal/nomenclatura" {
				return ""
			}
		}
	case adaptador:
		if stdlib || interno == "decimal" || interno == "internal/tabela" {
			return ""
		}
	}
	return pacote + " não pode importar " + caminho
}

// verificarArquivo confere os imports, float32/float64 fora de decimal e time.Now em toda a biblioteca.
func verificarArquivo(pacote string, f *ast.File) []string {
	var v []string
	for _, im := range f.Imports {
		caminho, _ := strconv.Unquote(im.Path.Value)
		if msg := verificarImport(pacote, caminho); msg != "" {
			v = append(v, msg)
		}
	}
	ast.Inspect(f, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.Ident:
			if (x.Name == "float32" || x.Name == "float64") && pacote != "decimal" {
				v = append(v, pacote+": "+x.Name+" fora de decimal")
			}
		case *ast.SelectorExpr:
			if id, ok := x.X.(*ast.Ident); ok && id.Name == "time" && x.Sel.Name == "Now" {
				v = append(v, pacote+": time.Now na biblioteca (o relógio é de quem chama)")
			}
		}
		return true
	})
	return v
}

func TestArquitetura(t *testing.T) {
	fset := token.NewFileSet()
	n := 0
	err := filepath.WalkDir(".", func(caminho string, e fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if e.IsDir() && (caminho == "ferramentas" || caminho == "testdata" || strings.HasPrefix(e.Name(), ".")) && caminho != "." {
			return filepath.SkipDir
		}
		if e.IsDir() || !strings.HasSuffix(caminho, ".go") {
			return nil
		}
		f, err := parser.ParseFile(fset, caminho, nil, parser.SkipObjectResolution)
		if err != nil {
			return err
		}
		pacote := filepath.ToSlash(filepath.Dir(caminho))
		if pacote == "." {
			pacote = ""
		}
		n++
		for _, msg := range verificarArquivo(pacote, f) {
			t.Errorf("%s: %s", caminho, msg)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if n < 20 {
		t.Fatalf("só %d arquivos lidos", n)
	}
}

// Um teste por regra: cada uma reprova o que deve.
func TestArquiteturaRegras(t *testing.T) {
	ruins := []struct{ pacote, caminho string }{
		{"decimal", modulo + "/erro"},
		{"decimal", "golang.org/x/text"},
		{"regular", modulo + "/internal/regular"},
		{"regular", apd},
		{"erro", modulo + "/regular"},
		{"regular", modulo},
		{"internal/tabela", modulo + "/regular"},
		{"internal/regular", modulo + "/internal/base"},
		{"internal/regular", modulo},
		{"internal/regular", apd},
		{"internal/regular", "embed"},
		{"internal/regular", "os"},
		{"internal/regular", "net/http"},
		{"internal/regular", "io/fs"},
		{"internal/base", modulo + "/internal/regular"},
		{"internal/base", modulo + "/regular"},
		{"internal/novo", "fmt"},
	}
	for _, r := range ruins {
		if verificarImport(r.pacote, r.caminho) == "" {
			t.Errorf("%s importando %s deveria reprovar", r.pacote, r.caminho)
		}
	}
	bons := []struct{ pacote, caminho string }{
		{"decimal", apd},
		{"decimal", "math/big"},
		{"simples", modulo + "/regular"},
		{"regular", modulo + "/decimal"},
		{"internal/regular", modulo + "/internal/expressao"},
		{"internal/regular", modulo + "/internal/tabela"},
		{"internal/regular", modulo + "/regular"},
		{"internal/base", "embed"},
		{"internal/base", modulo + "/internal/tabela"},
		{"", modulo + "/internal/base"},
	}
	for _, b := range bons {
		if msg := verificarImport(b.pacote, b.caminho); msg != "" {
			t.Errorf("%s importando %s deveria passar: %s", b.pacote, b.caminho, msg)
		}
	}
	fset := token.NewFileSet()
	for _, c := range []struct{ pacote, fonte string }{
		{"regular", "package regular\nvar x float64"},
		{"internal/regular", "package regular\nfunc f() float32 { return 0 }"},
		{"decimal", "package decimal\nimport \"time\"\nvar t = time.Now()"},
	} {
		f, err := parser.ParseFile(fset, "x.go", c.fonte, 0)
		if err != nil {
			t.Fatal(err)
		}
		if len(verificarArquivo(c.pacote, f)) == 0 {
			t.Errorf("%q deveria reprovar", c.fonte)
		}
	}
	f, _ := parser.ParseFile(fset, "x.go", "package decimal\nvar x float64", 0)
	if v := verificarArquivo("decimal", f); len(v) != 0 {
		t.Errorf("float64 em decimal é permitido: %v", v)
	}
}
