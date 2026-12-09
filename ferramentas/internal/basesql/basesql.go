// SPDX-License-Identifier: MIT

// Package basesql lê uma base SQLite da calculadora (gerada pelo gerabase ou copiada da imagem oficial) e a
// exporta em TSV, sempre do mesmo jeito: é o exportador único que o gerabase e o oraculo base usam.
package basesql

import (
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	_ "modernc.org/sqlite" // driver Go puro
)

// Coluna é uma linha do PRAGMA table_info.
type Coluna struct {
	Nome    string
	Tipo    string // INTEGER, REAL, TEXT (como declarado, em maiúsculas)
	NotNull bool
	PK      bool
}

// Tabela é o esquema de uma tabela exportada.
type Tabela struct {
	Nome    string
	Colunas []Coluna
}

// Celula é o valor exportado de uma célula: Nulo, ou o texto do SQLite com a classe de armazenamento.
type Celula struct {
	Nulo   bool
	Classe string // integer, real, text, blob
	Texto  string
}

// Abrir abre a base em modo leitura.
func Abrir(caminho string) (*sql.DB, error) {
	return sql.Open("sqlite", "file:"+caminho+"?mode=ro")
}

// ignorada diz quais tabelas não fazem parte da base da calculadora (controle do Flyway e estatísticas do ANALYZE).
func ignorada(nome string) bool {
	return nome == "flyway_schema_history" || strings.HasPrefix(nome, "sqlite_")
}

// Esquema lista as tabelas (em ordem de nome) e as colunas de cada uma.
func Esquema(db *sql.DB) ([]Tabela, error) {
	rows, err := db.Query(`SELECT name FROM sqlite_master WHERE type = 'table' ORDER BY name`)
	if err != nil {
		return nil, err
	}
	var nomes []string
	for rows.Next() {
		var n string
		if err := rows.Scan(&n); err != nil {
			return nil, err
		}
		if !ignorada(n) {
			nomes = append(nomes, n)
		}
	}
	rows.Close()
	var tabelas []Tabela
	for _, n := range nomes {
		cr, err := db.Query(`SELECT name, type, "notnull", pk FROM pragma_table_info(?) ORDER BY cid`, n)
		if err != nil {
			return nil, err
		}
		t := Tabela{Nome: n}
		for cr.Next() {
			var c Coluna
			var nn, pk int
			if err := cr.Scan(&c.Nome, &c.Tipo, &nn, &pk); err != nil {
				return nil, err
			}
			c.Tipo = strings.ToUpper(c.Tipo)
			c.NotNull, c.PK = nn == 1, pk > 0
			t.Colunas = append(t.Colunas, c)
		}
		cr.Close()
		tabelas = append(tabelas, t)
	}
	return tabelas, nil
}

// Linhas lê a tabela inteira na ordem física (rowid), com a classe e o texto de cada célula.
func Linhas(db *sql.DB, t Tabela) ([][]Celula, error) {
	var sel []string
	for _, c := range t.Colunas {
		sel = append(sel, fmt.Sprintf(`typeof("%s"), CAST("%s" AS TEXT)`, c.Nome, c.Nome))
	}
	rows, err := db.Query(fmt.Sprintf(`SELECT %s FROM "%s" ORDER BY rowid`, strings.Join(sel, ", "), t.Nome))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out [][]Celula
	for rows.Next() {
		classes := make([]string, len(t.Colunas))
		textos := make([]sql.NullString, len(t.Colunas))
		dest := make([]any, 0, 2*len(t.Colunas))
		for i := range t.Colunas {
			dest = append(dest, &classes[i], &textos[i])
		}
		if err := rows.Scan(dest...); err != nil {
			return nil, err
		}
		linha := make([]Celula, len(t.Colunas))
		for i := range linha {
			linha[i] = Celula{Nulo: classes[i] == "null", Classe: classes[i], Texto: textos[i].String}
		}
		out = append(out, linha)
	}
	return out, rows.Err()
}

// Escapar escreve um texto no TSV: \t, \n, \r e \\ escapados; NULL é \N.
func Escapar(c Celula) string {
	if c.Nulo {
		return `\N`
	}
	r := strings.NewReplacer(`\`, `\\`, "\t", `\t`, "\n", `\n`, "\r", `\r`)
	return r.Replace(c.Texto)
}

// TSV monta o arquivo de uma tabela: cabeçalho com os nomes das colunas e uma linha por registro.
func TSV(t Tabela, linhas [][]Celula) []byte {
	var b strings.Builder
	for i, c := range t.Colunas {
		if i > 0 {
			b.WriteByte('\t')
		}
		b.WriteString(c.Nome)
	}
	b.WriteByte('\n')
	for _, l := range linhas {
		for i, c := range l {
			if i > 0 {
				b.WriteByte('\t')
			}
			b.WriteString(Escapar(c))
		}
		b.WriteByte('\n')
	}
	return []byte(b.String())
}

// Arquivo é um TSV exportado.
type Arquivo struct {
	Nome   string // TABELA.tsv
	Linhas int
	SHA256 string
	Bytes  []byte
}

// Exportar lê todas as tabelas e devolve os TSV em ordem de nome.
func Exportar(db *sql.DB) ([]Tabela, []Arquivo, error) {
	tabelas, err := Esquema(db)
	if err != nil {
		return nil, nil, err
	}
	var arqs []Arquivo
	for _, t := range tabelas {
		linhas, err := Linhas(db, t)
		if err != nil {
			return nil, nil, fmt.Errorf("%s: %w", t.Nome, err)
		}
		b := TSV(t, linhas)
		h := sha256.Sum256(b)
		arqs = append(arqs, Arquivo{Nome: t.Nome + ".tsv", Linhas: len(linhas), SHA256: hex.EncodeToString(h[:]), Bytes: b})
	}
	sort.Slice(arqs, func(i, j int) bool { return arqs[i].Nome < arqs[j].Nome })
	return tabelas, arqs, nil
}

// Total é o sha256 dos sha256 dos arquivos, em ordem de nome, um por linha.
func Total(arqs []Arquivo) string {
	var b strings.Builder
	for _, a := range arqs {
		b.WriteString(a.SHA256)
		b.WriteByte('\n')
	}
	h := sha256.Sum256([]byte(b.String()))
	return hex.EncodeToString(h[:])
}

// Gravar escreve os TSV num diretório temporário ao lado de dir e troca no fim: cair no meio não deixa estado.
func Gravar(dir string, arqs []Arquivo, manifesto []byte) error {
	tmp, err := os.MkdirTemp(filepath.Dir(dir), ".dados-*")
	if err != nil {
		return err
	}
	for _, a := range arqs {
		if err := os.WriteFile(filepath.Join(tmp, a.Nome), a.Bytes, 0o644); err != nil {
			return err
		}
	}
	if err := os.WriteFile(filepath.Join(tmp, "MANIFESTO"), manifesto, 0o644); err != nil {
		return err
	}
	if err := os.RemoveAll(dir); err != nil {
		return err
	}
	return os.Rename(tmp, dir)
}
