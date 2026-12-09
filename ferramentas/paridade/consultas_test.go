// SPDX-License-Identifier: MIT
// Origem: rr src/main/java/br/gov/serpro/rtc/domain/repository/ClassificacaoTributariaRepository.java@1.7.3
// Origem: rr src/main/java/br/gov/serpro/rtc/domain/repository/SituacaoTributariaRepository.java@1.7.3
// Origem: rr src/main/java/br/gov/serpro/rtc/domain/repository/TratamentoClassificacaoRepository.java@1.7.3
// Origem: rr src/main/java/br/gov/serpro/rtc/domain/repository/AliquotaPadraoRepository.java@1.7.3
// Origem: rr src/main/java/br/gov/serpro/rtc/domain/repository/PercentualReducaoRepository.java@1.7.3
// Origem: rr src/main/java/br/gov/serpro/rtc/domain/repository/FundamentacaoClassificacaoRepository.java@1.7.3
// Origem: rr src/main/java/br/gov/serpro/rtc/domain/repository/UfRepository.java@1.7.3
// Origem: rr src/main/java/br/gov/serpro/rtc/domain/repository/TransferenciaCBSRepository.java@1.7.3

// Package paridade confere cada consulta de internal/base contra a SQL do Java na base SQLite gerada pelo gerabase
// (-db): as mesmas linhas, na mesma ordem. A ordem das consultas sem ORDER BY depende do plano do SQLite, por isso
// o teste roda a SQL de verdade. Sem RTC_BASE_DB o teste é pulado (o CI sempre informa).
package paridade

import (
	"database/sql"
	"fmt"
	"os"
	"slices"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/rwrz/calculadora-rtc-go/decimal"
	"github.com/rwrz/calculadora-rtc-go/ferramentas/internal/basesql"
	"github.com/rwrz/calculadora-rtc-go/internal/base"
	"github.com/rwrz/calculadora-rtc-go/internal/tabela"
)

func abrir(t *testing.T) (*sql.DB, *base.Base) {
	t.Helper()
	caminho := os.Getenv("RTC_BASE_DB")
	if caminho == "" {
		t.Skip("RTC_BASE_DB não informado (gerabase -db <arquivo>)")
	}
	db, err := basesql.Abrir(caminho)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	b, err := base.Carregar()
	if err != nil {
		t.Fatal(err)
	}
	return db, b
}

// strings da primeira coluna (o texto que o SQLite devolve) de cada linha.
func coluna(t *testing.T, db *sql.DB, q string, args ...any) []string {
	t.Helper()
	rs, err := db.Query(q, args...)
	if err != nil {
		t.Fatalf("%v\n%s", err, q)
	}
	defer rs.Close()
	var out []string
	for rs.Next() {
		var v sql.NullString
		var resto []any
		cols, _ := rs.Columns()
		dest := []any{&v}
		for range cols[1:] {
			var x any
			resto = append(resto, &x)
		}
		if err := rs.Scan(append(dest, resto...)...); err != nil {
			t.Fatal(err)
		}
		if !v.Valid {
			out = append(out, `\N`)
			continue
		}
		out = append(out, v.String)
	}
	if err := rs.Err(); err != nil {
		t.Fatal(err)
	}
	return out
}

// datas: cada início e fim de vigência das tabelas consultadas, ±1 dia, mais as datas fixas do desenho.
func datas(t *testing.T, db *sql.DB, tabelas ...string) []tabela.Data {
	t.Helper()
	set := map[string]bool{"2026-01-01": true, "2026-10-20": true, "2026-12-31": true, "2027-01-01": true, "2033-01-01": true, "2025-12-31": true}
	for _, tb := range tabelas {
		rs, err := db.Query(fmt.Sprintf("SELECT name FROM pragma_table_info('%s') WHERE name LIKE '%%_VIGENCIA'", tb))
		if err != nil {
			t.Fatal(err)
		}
		var cols []string
		for rs.Next() {
			var c string
			rs.Scan(&c)
			cols = append(cols, c)
		}
		rs.Close()
		for _, c := range cols {
			for _, v := range coluna(t, db, fmt.Sprintf("SELECT DISTINCT %s FROM %s WHERE %s IS NOT NULL", c, tb, c)) {
				d, err := time.Parse("2006-01-02", v[:10])
				if err != nil {
					t.Fatalf("%s.%s: %q", tb, c, v)
				}
				for _, x := range []time.Time{d.AddDate(0, 0, -1), d, d.AddDate(0, 0, 1)} {
					set[x.Format("2006-01-02")] = true
				}
			}
		}
	}
	var out []tabela.Data
	for d := range set {
		out = append(out, tabela.Data(d))
	}
	sort.Slice(out, func(i, j int) bool { return out[i] < out[j] })
	return out
}

func igual(t *testing.T, nome string, sqlRes, goRes []string) {
	t.Helper()
	if !slices.Equal(sqlRes, goRes) {
		t.Errorf("%s: SQL %v, Go %v", nome, sqlRes, goRes)
	}
}

func ids[T any](xs []T, f func(T) string) []string {
	var out []string
	for _, x := range xs {
		out = append(out, f(x))
	}
	return out
}

func TestClassificacoesCbsIbs(t *testing.T) {
	db, b := abrir(t)
	q := `SELECT ct.CLTR_ID as id, ct.CLTR_CD as codigo, ct.CLTR_NOMENCLATURA as nomenclatura, st.SITR_CD as cst
            FROM CLASSIFICACAO_TRIBUTARIA ct
            JOIN SITUACAO_TRIBUTARIA st ON ct.CLTR_SITR_ID = st.SITR_ID
            JOIN TRIBUTO_SITUACAO_TRIBUTARIA tst ON tst.TRST_SITR_ID = st.SITR_ID
            JOIN TRIBUTO tb ON tst.TRST_TBTO_ID = tb.TBTO_ID
            WHERE ct.CLTR_CD = :codigo
            AND tb.TBTO_ID = :idTributo
            AND :data BETWEEN ct.CLTR_INICIO_VIGENCIA AND COALESCE(ct.CLTR_FIM_VIGENCIA, :data)
            AND :data BETWEEN st.SITR_INICIO_VIGENCIA AND COALESCE(st.SITR_FIM_VIGENCIA, :data)
            AND :data BETWEEN tst.TRST_INICIO_VIGENCIA AND COALESCE(tst.TRST_FIM_VIGENCIA, :data)
            AND :data BETWEEN tb.TBTO_INICIO_VIGENCIA AND COALESCE(tb.TBTO_FIM_VIGENCIA, :data)`
	codigos := append(coluna(t, db, "SELECT DISTINCT CLTR_CD FROM CLASSIFICACAO_TRIBUTARIA"), "999999")
	n := 0
	for _, em := range datas(t, db, "CLASSIFICACAO_TRIBUTARIA", "SITUACAO_TRIBUTARIA", "TRIBUTO_SITUACAO_TRIBUTARIA", "TRIBUTO") {
		for _, c := range codigos {
			for tb := int64(1); tb <= 4; tb++ {
				s := coluna(t, db, q, sql.Named("codigo", c), sql.Named("idTributo", tb), sql.Named("data", string(em)))
				g := ids(b.ClassificacoesCbsIbs(c, tb, em), func(x tabela.ClassificacaoTributaria) string { return fmt.Sprint(x.Id) })
				igual(t, fmt.Sprintf("%s/%d/%s", c, tb, em), s, g)
				n++
			}
		}
	}
	t.Logf("%d consultas", n)
}

func TestSituacaoPorCodigo(t *testing.T) {
	db, b := abrir(t)
	q := `SELECT s.SITR_ID
			    FROM SITUACAO_TRIBUTARIA s
			    JOIN TRIBUTO_SITUACAO_TRIBUTARIA tst ON tst.TRST_SITR_ID = s.SITR_ID
			    JOIN TRIBUTO t ON t.TBTO_ID = tst.TRST_TBTO_ID
			    WHERE COALESCE(s.SITR_CD, '') = COALESCE(:cst, '')
			      AND COALESCE(t.TBTO_ID, 0) = COALESCE(:idTributo, 0)
			      AND COALESCE(:data, '') BETWEEN COALESCE(tst.TRST_INICIO_VIGENCIA, '') AND COALESCE(tst.TRST_FIM_VIGENCIA, :data)
			      AND COALESCE(:data, '') BETWEEN COALESCE(s.SITR_INICIO_VIGENCIA, '') AND COALESCE(s.SITR_FIM_VIGENCIA, :data)
			      AND COALESCE(:data, '') BETWEEN COALESCE(t.TBTO_INICIO_VIGENCIA, '') AND COALESCE(t.TBTO_FIM_VIGENCIA, :data)
			    LIMIT 1`
	csts := append(coluna(t, db, "SELECT DISTINCT SITR_CD FROM SITUACAO_TRIBUTARIA"), "999")
	for _, em := range datas(t, db, "SITUACAO_TRIBUTARIA", "TRIBUTO_SITUACAO_TRIBUTARIA", "TRIBUTO") {
		for _, c := range csts {
			for tb := int64(1); tb <= 4; tb++ {
				s := coluna(t, db, q, sql.Named("cst", c), sql.Named("idTributo", tb), sql.Named("data", string(em)))
				var g []string
				if st, ok := b.SituacaoPorCodigo(c, tb, em); ok {
					g = []string{fmt.Sprint(st.Id)}
				}
				igual(t, fmt.Sprintf("%s/%d/%s", c, tb, em), s, g)
			}
		}
	}
}

// As consultas JPQL viram uma SQL de uma tabela (ou de um JOIN implícito pela FK); a ordem sem ORDER BY é a do
// rowid, que é o que o Hibernate recebe do SQLite.
func TestConsultasPorClassificacao(t *testing.T) {
	db, b := abrir(t)
	cltrs := append(coluna(t, db, "SELECT CLTR_ID FROM CLASSIFICACAO_TRIBUTARIA"), "0")
	for _, em := range datas(t, db, "TRATAMENTO_CLASSIFICACAO", "PERCENTUAL_REDUCAO", "FUNDAMENTACAO_CLASSIFICACAO") {
		for _, c := range cltrs {
			var id int64
			fmt.Sscan(c, &id)
			p := []any{sql.Named("id", id), sql.Named("data", string(em))}
			igual(t, "tratamento "+c+"/"+string(em),
				coluna(t, db, `SELECT TRCL_ID FROM TRATAMENTO_CLASSIFICACAO t WHERE t.TRCL_CLTR_ID = :id
					AND (t.TRCL_INICIO_VIGENCIA <= :data AND (t.TRCL_FIM_VIGENCIA IS NULL OR t.TRCL_FIM_VIGENCIA >= :data))`, p...),
				ids(b.TratamentosDaClassificacao(id, em), func(x tabela.TratamentoClassificacao) string { return fmt.Sprint(x.Id) }))
			igual(t, "fundamentação "+c+"/"+string(em),
				coluna(t, db, `SELECT fl.FDLG_TEXTO_CURTO FROM FUNDAMENTACAO_CLASSIFICACAO fc
					JOIN FUNDAMENTACAO_LEGAL fl ON fl.FDLG_ID = fc.FDCL_FDLG_ID
					WHERE fc.FDCL_CLTR_ID = :id AND :data BETWEEN fc.FDCL_INICIO_VIGENCIA AND COALESCE(fc.FDCL_FIM_VIGENCIA, :data)`, p...),
				ids(b.FundamentacoesDaClassificacao(id, em), func(x tabela.FundamentacaoLegal) string { return x.TextoCurto }))
			for tb := int64(1); tb <= 4; tb++ {
				igual(t, fmt.Sprintf("redução %s/%d/%s", c, tb, em),
					coluna(t, db, `SELECT CAST(PERE_VALOR AS TEXT) FROM PERCENTUAL_REDUCAO WHERE PERE_CLTR_ID = :id AND PERE_TBTO_ID = :tb
						AND (PERE_INICIO_VIGENCIA <= :data AND (PERE_FIM_VIGENCIA IS NULL OR PERE_FIM_VIGENCIA >= :data))`,
						append(p, sql.Named("tb", tb))...),
					ids(b.PercentuaisReducao(id, tb, em), func(x decimal.Decimal) string { return x.String() }))
			}
		}
	}
}

func TestAliquotasPadrao(t *testing.T) {
	db, b := abrir(t)
	q := `SELECT CAST(r.ALRE_VALOR AS TEXT), p.ALPA_VALOR, p.ALPA_FORMA_APLICACAO
		FROM ALIQUOTA_REFERENCIA r
		LEFT JOIN ALIQUOTA_PADRAO p ON p.ALPA_ALRE_ID = r.ALRE_ID
			AND ((:municipio IS NULL AND p.ALPA_MUNI_CD IS NULL) OR (:municipio IS NOT NULL AND p.ALPA_MUNI_CD = :municipio))
			AND ((:uf IS NULL AND p.ALPA_UF_CD IS NULL) OR (:uf IS NOT NULL AND p.ALPA_UF_CD = :uf))
			AND p.ALPA_INICIO_VIGENCIA <= :data AND (p.ALPA_FIM_VIGENCIA IS NULL OR p.ALPA_FIM_VIGENCIA >= :data)
		WHERE r.ALRE_TBTO_ID = :tb AND r.ALRE_INICIO_VIGENCIA <= :data
			AND (r.ALRE_FIM_VIGENCIA IS NULL OR r.ALRE_FIM_VIGENCIA >= :data)`
	uf, mun := int64(35), int64(3550308)
	for _, em := range datas(t, db, "ALIQUOTA_REFERENCIA", "ALIQUOTA_PADRAO") {
		for tb := int64(1); tb <= 5; tb++ {
			for _, lugar := range []struct{ uf, mun *int64 }{{nil, nil}, {&uf, nil}, {nil, &mun}} {
				var pu, pm any
				if lugar.uf != nil {
					pu = *lugar.uf
				}
				if lugar.mun != nil {
					pm = *lugar.mun
				}
				s := coluna(t, db, q, sql.Named("tb", tb), sql.Named("uf", pu), sql.Named("municipio", pm), sql.Named("data", string(em)))
				g := ids(b.AliquotasPadrao(tb, lugar.uf, lugar.mun, em), func(x tabela.AliquotaReferenciaComPadrao) string {
					return x.Referencia.Valor.String()
				})
				igual(t, fmt.Sprintf("%d/%v/%v/%s", tb, pu, pm, em), s, g)
			}
		}
	}
}

func TestUfETransferencia(t *testing.T) {
	db, b := abrir(t)
	siglas := coluna(t, db, "SELECT UF_SIGLA FROM UF")
	for _, s := range append(siglas, "sp", "Sp", "XX", "", "ç") {
		var g []string
		if cd, ok := b.UfPorSigla(s); ok {
			g = []string{fmt.Sprint(cd)}
		}
		igual(t, "uf "+s, coluna(t, db, "SELECT u.UF_CD FROM UF u WHERE u.UF_SIGLA = UPPER(:s)", sql.Named("s", s)), g)
	}
	for _, em := range datas(t, db, "TRANSFERENCIA_CBS_ENTE_GOV") {
		igual(t, "transferência "+string(em),
			coluna(t, db, `SELECT CAST(TCEG_VALOR AS TEXT) FROM TRANSFERENCIA_CBS_ENTE_GOV WHERE TCEG_INICIO_VIGENCIA <= :data
				AND (TCEG_FIM_VIGENCIA IS NULL OR TCEG_FIM_VIGENCIA >= :data)`, sql.Named("data", string(em))),
			ids(b.PercentuaisTransferenciaCbs(em), func(x decimal.Decimal) string { return x.String() }))
	}
	v, _ := b.UltimaVersao()
	igual(t, "versão", coluna(t, db, "SELECT VRBD_ID FROM VERSAO_BASE_DADO ORDER BY VRBD_ID DESC LIMIT 1"), []string{fmt.Sprint(v.Id)})
	if !strings.HasPrefix(v.Descricao, "Ajusta") {
		t.Fatalf("última versão %+v", v)
	}
}
