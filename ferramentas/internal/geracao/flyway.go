// SPDX-License-Identifier: MIT
// Origem: rr flyway/flyway-pro.conf@1.7.3

package geracao

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// Script é um arquivo SQL na ordem em que o Flyway o roda.
type Script struct {
	Caminho string // relativo ao clone
	Versao  string // "B0001", "V0074", "" nos callbacks
}

var (
	reVersionado = regexp.MustCompile(`^([BV])(\d+(?:[._]\d+)*)__.+\.sql$`)
	reLocations  = regexp.MustCompile(`(?m)^\s*flyway\.locations\s*=\s*(.+?)\s*$`)
)

// OrdemFlyway lê o flyway-pro.conf e devolve os scripts na ordem do flyway:migrate numa base vazia:
// beforeMigrate.sql, a baseline B, as V em ordem numérica de versão e afterMigrate.sql.
func OrdemFlyway(clone string) ([]Script, error) {
	conf, err := os.ReadFile(filepath.Join(clone, "flyway/flyway-pro.conf"))
	if err != nil {
		return nil, err
	}
	m := reLocations.FindSubmatch(conf)
	if m == nil {
		return nil, fmt.Errorf("flyway-pro.conf sem flyway.locations")
	}
	var antes, depois *Script
	var versionados []Script
	for _, loc := range strings.Split(string(m[1]), ",") {
		dir, ok := strings.CutPrefix(strings.TrimSpace(loc), "filesystem:")
		if !ok {
			return nil, fmt.Errorf("location sem filesystem: %q", loc)
		}
		err := filepath.WalkDir(filepath.Join(clone, dir), func(p string, d os.DirEntry, err error) error {
			if err != nil || d.IsDir() {
				return err
			}
			rel, _ := filepath.Rel(clone, p)
			nome := d.Name()
			switch {
			case nome == "beforeMigrate.sql":
				antes = &Script{Caminho: rel}
			case nome == "afterMigrate.sql":
				depois = &Script{Caminho: rel}
			case reVersionado.MatchString(nome):
				mm := reVersionado.FindStringSubmatch(nome)
				versionados = append(versionados, Script{Caminho: rel, Versao: mm[1] + mm[2]})
			case strings.HasSuffix(nome, ".sql"):
				return fmt.Errorf("script fora do padrão do Flyway: %s", rel)
			}
			return nil
		})
		if err != nil {
			return nil, err
		}
	}
	var erro error
	sort.SliceStable(versionados, func(i, j int) bool {
		c, err := compararVersao(versionados[i].Versao[1:], versionados[j].Versao[1:])
		if err != nil {
			erro = err
		}
		return c < 0
	})
	if erro != nil {
		return nil, erro
	}
	for i := 1; i < len(versionados); i++ {
		if c, _ := compararVersao(versionados[i-1].Versao[1:], versionados[i].Versao[1:]); c == 0 {
			return nil, fmt.Errorf("versão repetida: %s e %s", versionados[i-1].Caminho, versionados[i].Caminho)
		}
	}
	if len(versionados) == 0 || versionados[0].Versao[0] != 'B' {
		return nil, fmt.Errorf("a primeira versão não é a baseline B")
	}
	var out []Script
	if antes != nil {
		out = append(out, *antes)
	}
	out = append(out, versionados...)
	if depois != nil {
		out = append(out, *depois)
	}
	return out, nil
}

// compararVersao compara versões do Flyway parte a parte, como números ("0074" < "0100", "1.10" > "1.9").
func compararVersao(a, b string) (int, error) {
	pa := strings.FieldsFunc(a, func(r rune) bool { return r == '.' || r == '_' })
	pb := strings.FieldsFunc(b, func(r rune) bool { return r == '.' || r == '_' })
	for i := 0; i < len(pa) || i < len(pb); i++ {
		var x, y uint64
		var err error
		if i < len(pa) {
			if x, err = strconv.ParseUint(pa[i], 10, 64); err != nil {
				return 0, err
			}
		}
		if i < len(pb) {
			if y, err = strconv.ParseUint(pb[i], 10, 64); err != nil {
				return 0, err
			}
		}
		if x != y {
			if x < y {
				return -1, nil
			}
			return 1, nil
		}
	}
	return 0, nil
}
