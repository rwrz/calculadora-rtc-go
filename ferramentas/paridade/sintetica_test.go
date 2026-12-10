// SPDX-License-Identifier: MIT

package paridade

import (
	"database/sql"
	"fmt"
	"path/filepath"
	"testing"

	"github.com/rwrz/calculadora-rtc-go/ferramentas/internal/basesql"
	"github.com/rwrz/calculadora-rtc-go/internal/base"
)

// sintetica copia a base SQLite, aplica as linhas dadas e monta a base Go com os TSV exportados da cópia: a SQL e o Go
// consultam os mesmos dados.
func sintetica(t *testing.T, db *sql.DB, linhas []string) (*sql.DB, *base.Base) {
	t.Helper()
	caminho := filepath.Join(t.TempDir(), "sintetica.db")
	if _, err := db.Exec("VACUUM INTO ?", caminho); err != nil {
		t.Fatal(err)
	}
	s, err := sql.Open("sqlite", "file:"+caminho) // a cópia aceita escrita
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	for _, l := range linhas {
		if _, err := s.Exec(l); err != nil {
			t.Fatalf("%s: %v", l, err)
		}
	}
	_, arqs, err := basesql.Exportar(s)
	if err != nil {
		t.Fatal(err)
	}
	porNome := map[string][]byte{}
	for _, a := range arqs {
		porNome[a.Nome] = a.Bytes
	}
	b, err := base.DeTabelas(func(nome string) ([]byte, error) {
		x, ok := porNome[nome]
		if !ok {
			return nil, fmt.Errorf("%s fora da exportação", nome)
		}
		return x, nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return s, b
}

// TestAliquotasAdValoremEAdRemSintetica: a V0074 quase não tem exceção ad valorem/ad rem nem empate de NCM (N6 da
// revisão da F3), e esses ramos ficariam equivalentes pelos dados. A base sintética põe, sobre NCM (família 0101) e
// NBS que existem: empate de comprimento, o mais longo ganhando, exceção pelo código pedido e pelo da linha, exceção
// fora de vigência, outro tributo, classificação nula e diferente, valor nulo e unidade de medida que não existe.
func TestAliquotasAdValoremEAdRemSintetica(t *testing.T) {
	db, _ := abrir(t)
	const (
		ini  = "'2027-01-01'"
		nulo = "NULL"
	)
	linha := func(tabela string, campos ...any) string {
		s := "INSERT INTO " + tabela + " VALUES ("
		for i, c := range campos {
			if i > 0 {
				s += ", "
			}
			s += fmt.Sprint(c)
		}
		return s + ")"
	}
	const (
		aadv = "ALIQUOTA_AD_VALOREM"
		aavp = "ALIQUOTA_AD_VALOREM_PRODUTO"
		eavp = "EXCECAO_AD_VALOREM_PRODUTO"
		aavs = "ALIQUOTA_AD_VALOREM_SERVICO"
		eavs = "EXCECAO_AD_VALOREM_SERVICO"
		aare = "ALIQUOTA_AD_REM"
		aarp = "ALIQUOTA_AD_REM_PRODUTO"
		earp = "EXCECAO_AD_REM_PRODUTO"
	)
	s, b := sintetica(t, db, []string{
		// alíquotas ad valorem: id, valor, tributo, início, fim, classificação
		linha(aadv, 9001, 1.5, 1, ini, nulo, nulo),
		linha(aadv, 9002, 2.5, 1, ini, nulo, nulo),
		linha(aadv, 9003, 3.5, 1, ini, "'2028-12-31'", 1),
		linha(aadv, 9004, 4.5, 2, ini, nulo, 1),
		linha(aadv, 9005, nulo, 1, ini, nulo, 2),
		// produto: id, NCM, alíquota, início, fim
		linha(aavp, 9101, "'0101'", 9001, ini, nulo), // empata com a 9102
		linha(aavp, 9102, "'0101'", 9002, ini, nulo),
		linha(aavp, 9103, "'010121'", 9003, ini, nulo), // mais longo para 01012100
		linha(aavp, 9104, "'01012900'", 9004, ini, nulo),
		linha(aavp, 9105, "'010190'", 9005, "'2027-06-01'", nulo),
		// exceção do produto: id, NCM, linha do produto, início, fim
		linha(eavp, 9201, "'01012'", 9103, ini, "'2027-12-31'"),             // prefixo do pedido e da linha
		linha(eavp, 9202, "'010129'", 9101, ini, nulo),                      // prefixo só do pedido 01012900
		linha(eavp, 9203, "'01'", 9102, "'2028-01-01'", nulo),               // prefixo da linha: tira a 9102 de 2028 em diante
		linha(eavp, 9204, "'010121'", 9103, "'2026-01-01'", "'2026-12-31'"), // fora de vigência
		// serviço: id, NBS, alíquota, início, fim
		linha(aavs, 9301, "'10101'", 9001, ini, nulo),
		linha(aavs, 9302, "'1010111'", 9003, ini, nulo),
		linha(aavs, 9303, "'101011100'", 9005, ini, nulo),
		linha(aavs, 9304, "'10101'", 9004, ini, nulo),
		linha(aavs, 9305, "'10101'", 9002, ini, "'2027-06-30'"),
		// exceção do serviço: id, NBS, linha do serviço, início, fim
		linha(eavs, 9401, "'101011100'", 9301, "'2028-01-01'", nulo),
		linha(eavs, 9402, "'101'", 9302, "'2029-01-01'", nulo),
		linha(eavs, 9403, "'1010111'", 9305, "'2026-01-01'", "'2026-06-30'"),
		// ad rem: id, valor, unidade, tributo, início, fim
		linha(aare, 9501, 0.25, 2, 1, ini, nulo),
		linha(aare, 9502, 0.5, 1, 1, ini, nulo),
		linha(aare, 9503, 0.75, 999, 1, ini, nulo), // unidade que não existe
		linha(aare, 9504, 1, 2, 2, ini, nulo),
		linha(aare, 9505, nulo, 3, 1, ini, nulo),
		// produto ad rem: id, NCM, alíquota, início, fim
		linha(aarp, 9601, "'0101'", 9501, ini, nulo), // empata com a 9602
		linha(aarp, 9602, "'0101'", 9502, ini, nulo),
		linha(aarp, 9603, "'01012100'", 9503, ini, nulo), // a mais longa, sem unidade
		linha(aarp, 9604, "'010129'", 9504, ini, nulo),
		linha(aarp, 9605, "'010190'", 9505, "'2028-01-01'", nulo),
		linha(aarp, 9606, "'01013'", 9502, ini, nulo),
		// exceção ad rem: id, NCM, linha do produto, início, fim
		linha(earp, 9701, "'0101290'", 9601, ini, nulo),
		linha(earp, 9702, "'01'", 9602, "'2030-01-01'", nulo),
		linha(earp, 9703, "'01019'", 9605, "'2026-01-01'", "'2026-12-31'"),
		linha(earp, 9704, "'010130'", 9606, "'2029-01-01'", nulo),
	})
	conferirAdValoremEAdRem(t, s, b)
}
