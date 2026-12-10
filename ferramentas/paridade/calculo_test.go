// SPDX-License-Identifier: MIT
// Origem: rr src/main/java/br/gov/serpro/rtc/domain/repository/MunicipioRepository.java@1.7.3
// Origem: rr src/main/java/br/gov/serpro/rtc/domain/repository/UfRepository.java@1.7.3
// Origem: rr src/main/java/br/gov/serpro/rtc/domain/repository/TipoDfeRepository.java@1.7.3
// Origem: rr src/main/java/br/gov/serpro/rtc/domain/repository/TipoDfeClassificacaoRepository.java@1.7.3
// Origem: rr src/main/java/br/gov/serpro/rtc/domain/repository/RedutorCompraGovernamentalRepository.java@1.7.3
// Origem: rr src/main/java/br/gov/serpro/rtc/domain/repository/SituacaoTributariaRepository.java@1.7.3
// Origem: rr src/main/java/br/gov/serpro/rtc/domain/repository/AliquotaReferenciaRepository.java@1.7.3
// Origem: rr src/main/java/br/gov/serpro/rtc/domain/repository/AliquotaAdValoremServicoRepository.java@1.7.3
// Origem: rr src/main/java/br/gov/serpro/rtc/domain/repository/AliquotaAdValoremProdutoRepository.java@1.7.3
// Origem: rr src/main/java/br/gov/serpro/rtc/domain/repository/AliquotaAdRemProdutoRepository.java@1.7.3
// Origem: rr src/main/java/br/gov/serpro/rtc/domain/repository/NcmRepository.java@1.7.3
// Origem: rr src/main/java/br/gov/serpro/rtc/domain/repository/NbsRepository.java@1.7.3
// Origem: rr src/main/java/br/gov/serpro/rtc/domain/repository/NcmAplicavelRepository.java@1.7.3
// Origem: rr src/main/java/br/gov/serpro/rtc/domain/repository/NbsAplicavelRepository.java@1.7.3

package paridade

import (
	"database/sql"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/rwrz/calculadora-rtc-go/decimal"
	"github.com/rwrz/calculadora-rtc-go/internal/base"
	"github.com/rwrz/calculadora-rtc-go/internal/tabela"
)

// As consultas do /regime-geral (F3). A SQL é a JPQL do repositório traduzida à mão para as tabelas (os nomes das
// entidades viram as colunas do mapeamento); onde a JPQL pede um resultado só, o teste compara todas as linhas.

func sim(b bool) []string {
	if b {
		return []string{"1"}
	}
	return []string{"0"}
}

func texto(x *decimal.Decimal) string {
	if x == nil {
		return `\N`
	}
	return x.String()
}

// codigos junta os códigos das colunas, cada um como está e completado até n dígitos com 0 e com 9 (o prefixo da
// tabela casa com o código mais longo informado), mais os de controle.
func codigos(t *testing.T, db *sql.DB, n int, consultas ...string) []string {
	t.Helper()
	set := map[string]bool{"": true, "x": true, strings.Repeat("0", n): true, strings.Repeat("9", n): true}
	for _, q := range consultas {
		for _, c := range coluna(t, db, q) {
			set[c] = true
			if len(c) < n {
				set[c+strings.Repeat("0", n-len(c))] = true
				set[c+strings.Repeat("9", n-len(c))] = true
			}
		}
	}
	out := make([]string, 0, len(set))
	for c := range set {
		out = append(out, c)
	}
	slices.Sort(out)
	return out
}

func TestMunicipioUfTipoDfe(t *testing.T) {
	db, b := abrir(t)
	for _, c := range append(coluna(t, db, "SELECT MUNI_CD FROM MUNICIPIO"), "0", "9999999", "35") {
		var cd int64
		fmt.Sscan(c, &cd)
		var g []string
		if s, ok := b.Municipio(cd); ok {
			g = []string{s}
		}
		igual(t, "município "+c, coluna(t, db, `SELECT u.UF_SIGLA FROM MUNICIPIO m LEFT JOIN UF u ON u.UF_CD = m.MUNI_UF_CD
			WHERE m.MUNI_CD = :c`, sql.Named("c", cd)), g)
	}
	for _, s := range append(coluna(t, db, "SELECT UF_SIGLA FROM UF"), "sp", "Sp", "XX", "", "ç") {
		igual(t, "existeUf "+s, coluna(t, db, "SELECT EXISTS (SELECT 1 FROM UF u WHERE u.UF_SIGLA = UPPER(:s))", sql.Named("s", s)),
			sim(b.ExisteUf(s)))
	}
	tipos := append(coluna(t, db, "SELECT DISTINCT TPDF_TIPO FROM TIPO_DFE"), "0", "999")
	ids := append(coluna(t, db, "SELECT TPDF_ID FROM TIPO_DFE"), "0", "999")
	for _, id := range ids {
		var n int64
		fmt.Sscan(id, &n)
		var g []string
		if td, ok := b.TipoDfe(n); ok {
			g = []string{td.Sigla}
		}
		igual(t, "tipoDfe "+id, coluna(t, db, "SELECT TPDF_SIGLA FROM TIPO_DFE WHERE TPDF_ID = :id", sql.Named("id", n)), g)
	}
	cltrs := append(coluna(t, db, "SELECT CLTR_ID FROM CLASSIFICACAO_TRIBUTARIA"), "0")
	for _, em := range datas(t, db, "TIPO_DFE", "TIPO_DFE_CLASSIFICACAO", "REDUTOR_COMPRA_GOVERNAMENTAL", "ALIQUOTA_REFERENCIA") {
		d := sql.Named("data", string(em))
		for _, tp := range tipos {
			var n int64
			fmt.Sscan(tp, &n)
			igual(t, "tiposDfe "+tp+"/"+string(em),
				coluna(t, db, `SELECT TPDF_ID FROM TIPO_DFE WHERE TPDF_TIPO = :tipo
					AND :data BETWEEN TPDF_INICIO_VIGENCIA AND COALESCE(TPDF_FIM_VIGENCIA, :data)`, sql.Named("tipo", n), d),
				ids2(b.TiposDfe(n, em), func(x tabela.TipoDfe) string { return fmt.Sprint(x.Id) }))
		}
		for _, c := range cltrs {
			var id int64
			fmt.Sscan(c, &id)
			igual(t, "tiposDfeDaClassificacao "+c+"/"+string(em),
				coluna(t, db, `SELECT TDCL_ID FROM TIPO_DFE_CLASSIFICACAO WHERE TDCL_CLTR_ID = :id
					AND (TDCL_INICIO_VIGENCIA <= :data AND (TDCL_FIM_VIGENCIA IS NULL OR TDCL_FIM_VIGENCIA >= :data))`,
					sql.Named("id", id), d),
				ids2(b.TiposDfeDaClassificacao(id, em), func(x tabela.TipoDfeClassificacao) string { return fmt.Sprint(x.Id) }))
		}
		igual(t, "redutor "+string(em),
			coluna(t, db, `SELECT CAST(RCGO_VALOR AS TEXT) FROM REDUTOR_COMPRA_GOVERNAMENTAL WHERE RCGO_INICIO_VIGENCIA <= :data
				AND (RCGO_FIM_VIGENCIA IS NULL OR RCGO_FIM_VIGENCIA >= :data)`, d),
			ids2(b.RedutoresCompraGov(em), func(x decimal.Decimal) string { return x.String() }))
		for tb := int64(0); tb <= 5; tb++ {
			igual(t, fmt.Sprintf("referência %d/%s", tb, em),
				coluna(t, db, `SELECT CAST(ar.ALRE_VALOR AS TEXT) FROM ALIQUOTA_REFERENCIA ar WHERE ar.ALRE_TBTO_ID = :tb
					AND :data BETWEEN ar.ALRE_INICIO_VIGENCIA AND COALESCE(ar.ALRE_FIM_VIGENCIA, :data)`, sql.Named("tb", tb), d),
				ids2(b.AliquotasReferencia(tb, em), func(x decimal.Decimal) string { return x.String() }))
		}
	}
}

func ids2[T any](xs []T, f func(T) string) []string { return ids(xs, f) }

func TestExisteCst(t *testing.T) {
	db, b := abrir(t)
	csts := append(coluna(t, db, "SELECT DISTINCT SITR_CD FROM SITUACAO_TRIBUTARIA"), "", "999", "00")
	for _, em := range datas(t, db, "TRIBUTO_SITUACAO_TRIBUTARIA", "SITUACAO_TRIBUTARIA") {
		for _, cst := range csts {
			for tb := int64(0); tb <= 5; tb++ {
				igual(t, fmt.Sprintf("existeCst %s/%d/%s", cst, tb, em),
					coluna(t, db, `SELECT EXISTS (SELECT 1 FROM TRIBUTO_SITUACAO_TRIBUTARIA t
						JOIN SITUACAO_TRIBUTARIA s ON s.SITR_ID = t.TRST_SITR_ID
						WHERE t.TRST_TBTO_ID = :tb AND s.SITR_CD = :cst
						AND :data BETWEEN t.TRST_INICIO_VIGENCIA AND COALESCE(t.TRST_FIM_VIGENCIA, :data)
						AND :data BETWEEN s.SITR_INICIO_VIGENCIA AND COALESCE(s.SITR_FIM_VIGENCIA, :data))`,
						sql.Named("tb", tb), sql.Named("cst", cst), sql.Named("data", string(em))),
					sim(b.ExisteCst(cst, tb, em)))
			}
		}
	}
}

func TestAliquotasAdValoremEAdRem(t *testing.T) {
	db, b := abrir(t)
	conferirAdValoremEAdRem(t, db, b)
}

// conferirAdValoremEAdRem compara as consultas ad valorem e ad rem com a SQL em todos os códigos das tabelas (e os
// completados), tributos 1 a 4 e datas de fronteira.
func conferirAdValoremEAdRem(t *testing.T, db *sql.DB, b *base.Base) {
	t.Helper()
	ncms := codigos(t, db, 8, "SELECT AAVP_NCM_CD FROM ALIQUOTA_AD_VALOREM_PRODUTO", "SELECT EAVP_NCM_CD FROM EXCECAO_AD_VALOREM_PRODUTO",
		"SELECT AARP_NCM_CD FROM ALIQUOTA_AD_REM_PRODUTO", "SELECT EARP_NCM_CD FROM EXCECAO_AD_REM_PRODUTO")
	nbss := codigos(t, db, 9, "SELECT AAVS_NBS_CD FROM ALIQUOTA_AD_VALOREM_SERVICO", "SELECT EAVS_NBS_CD FROM EXCECAO_AD_VALOREM_SERVICO",
		"SELECT NBS_CD FROM NBS WHERE LENGTH(NBS_CD) = 9 ORDER BY NBS_CD LIMIT 20")
	cltrs := append(coluna(t, db, "SELECT DISTINCT AADV_CLTR_ID FROM ALIQUOTA_AD_VALOREM WHERE AADV_CLTR_ID IS NOT NULL"), "0")
	const produto = `FROM ALIQUOTA_AD_VALOREM_PRODUTO a JOIN ALIQUOTA_AD_VALOREM v ON v.AADV_ID = a.AAVP_AADV_ID
		WHERE EXISTS (SELECT 1 FROM NCM n WHERE n.NCM_CD = :ncm)
		AND a.AAVP_NCM_CD = SUBSTR(:ncm, 1, LENGTH(a.AAVP_NCM_CD))
		AND v.AADV_TBTO_ID = :tb
		AND :data BETWEEN a.AAVP_INICIO_VIGENCIA AND COALESCE(a.AAVP_FIM_VIGENCIA, :data)
		AND NOT EXISTS (SELECT 1 FROM EXCECAO_AD_VALOREM_PRODUTO e WHERE e.EAVP_NCM_CD = SUBSTR(:ncm, 1, LENGTH(e.EAVP_NCM_CD))
			AND e.EAVP_AAVP_ID = a.AAVP_ID AND :data BETWEEN e.EAVP_INICIO_VIGENCIA AND COALESCE(e.EAVP_FIM_VIGENCIA, :data))
		AND NOT EXISTS (SELECT 1 FROM EXCECAO_AD_VALOREM_PRODUTO e WHERE e.EAVP_NCM_CD = SUBSTR(a.AAVP_NCM_CD, 1, LENGTH(e.EAVP_NCM_CD))
			AND e.EAVP_AAVP_ID = a.AAVP_ID AND :data BETWEEN e.EAVP_INICIO_VIGENCIA AND COALESCE(e.EAVP_FIM_VIGENCIA, :data))`
	const adRem = `FROM ALIQUOTA_AD_REM_PRODUTO a JOIN ALIQUOTA_AD_REM r ON r.AARE_ID = a.AARP_AARE_ID
		JOIN UNIDADE_MEDIDA u ON u.UNMD_ID = r.AARE_UNMD_ID -- a.aliquotaAdRem.unidadeMedida.sigla: junção implícita, INNER
		WHERE EXISTS (SELECT 1 FROM NCM n WHERE n.NCM_CD = :ncm)
		AND r.AARE_TBTO_ID = :tb
		AND a.AARP_NCM_CD = SUBSTR(:ncm, 1, LENGTH(a.AARP_NCM_CD))
		AND :data BETWEEN a.AARP_INICIO_VIGENCIA AND COALESCE(a.AARP_FIM_VIGENCIA, :data)
		AND NOT EXISTS (SELECT 1 FROM EXCECAO_AD_REM_PRODUTO e WHERE e.EARP_NCM_CD = SUBSTR(:ncm, 1, LENGTH(e.EARP_NCM_CD))
			AND e.EARP_AARP_ID = a.AARP_ID AND :data BETWEEN e.EARP_INICIO_VIGENCIA AND COALESCE(e.EARP_FIM_VIGENCIA, :data))
		AND NOT EXISTS (SELECT 1 FROM EXCECAO_AD_REM_PRODUTO e WHERE e.EARP_NCM_CD = SUBSTR(a.AARP_NCM_CD, 1, LENGTH(e.EARP_NCM_CD))
			AND e.EARP_AARP_ID = a.AARP_ID AND :data BETWEEN e.EARP_INICIO_VIGENCIA AND COALESCE(e.EARP_FIM_VIGENCIA, :data))`
	const servico = `FROM ALIQUOTA_AD_VALOREM_SERVICO a JOIN ALIQUOTA_AD_VALOREM v ON v.AADV_ID = a.AAVS_AADV_ID
		WHERE EXISTS (SELECT 1 FROM NBS n WHERE n.NBS_CD = :nbs)
		AND a.AAVS_NBS_CD = SUBSTR(:nbs, 1, LENGTH(a.AAVS_NBS_CD))
		AND v.AADV_TBTO_ID = :tb
		AND (:cltr IS NULL OR v.AADV_CLTR_ID = :cltr)
		AND :data BETWEEN a.AAVS_INICIO_VIGENCIA AND COALESCE(a.AAVS_FIM_VIGENCIA, :data)
		AND NOT EXISTS (SELECT 1 FROM EXCECAO_AD_VALOREM_SERVICO e WHERE e.EAVS_NBS_CD = SUBSTR(:nbs, 1, LENGTH(e.EAVS_NBS_CD))
			AND e.EAVS_AAVS_ID = a.AAVS_ID AND :data BETWEEN e.EAVS_INICIO_VIGENCIA AND COALESCE(e.EAVS_FIM_VIGENCIA, :data))
		AND NOT EXISTS (SELECT 1 FROM EXCECAO_AD_VALOREM_SERVICO e WHERE e.EAVS_NBS_CD = SUBSTR(a.AAVS_NBS_CD, 1, LENGTH(e.EAVS_NBS_CD))
			AND e.EAVS_AAVS_ID = a.AAVS_ID AND :data BETWEEN e.EAVS_INICIO_VIGENCIA AND COALESCE(e.EAVS_FIM_VIGENCIA, :data))`
	for _, em := range datas(t, db, "ALIQUOTA_AD_VALOREM", "ALIQUOTA_AD_VALOREM_PRODUTO", "EXCECAO_AD_VALOREM_PRODUTO",
		"ALIQUOTA_AD_REM_PRODUTO", "EXCECAO_AD_REM_PRODUTO", "ALIQUOTA_AD_VALOREM_SERVICO", "EXCECAO_AD_VALOREM_SERVICO") {
		d := sql.Named("data", string(em))
		for tb := int64(1); tb <= 4; tb++ {
			ptb := sql.Named("tb", tb)
			for _, ncm := range ncms {
				p := []any{sql.Named("ncm", ncm), ptb, d}
				nome := fmt.Sprintf("%s/%d/%s", ncm, tb, em)
				var g []string
				if v, ok := b.AliquotaAdValoremProduto(ncm, tb, em); ok {
					g = []string{texto(v)}
				}
				igual(t, "adValorem produto "+nome,
					coluna(t, db, "SELECT CAST(v.AADV_VALOR AS TEXT) "+produto+" ORDER BY LENGTH(a.AAVP_NCM_CD) DESC LIMIT 1", p...), g)
				igual(t, "existe adValorem produto "+nome, coluna(t, db, "SELECT count(1) > 0 "+produto, p...),
					sim(b.ExisteNcmAdValorem(ncm, tb, em)))
				g = nil
				if v, u, ok := b.AliquotaAdRemProduto(ncm, tb, em); ok {
					g = []string{texto(v) + "|" + u}
				}
				igual(t, "adRem "+nome, coluna(t, db, "SELECT COALESCE(CAST(r.AARE_VALOR AS TEXT), '\\N') || '|' || COALESCE(u.UNMD_SIGLA, '') "+adRem+
					" ORDER BY LENGTH(a.AARP_NCM_CD) DESC LIMIT 1", p...), g)
			}
			for _, nbs := range nbss {
				p := []any{sql.Named("nbs", nbs), ptb, d}
				nome := fmt.Sprintf("%s/%d/%s", nbs, tb, em)
				igual(t, "adValorem serviço "+nome,
					ordenadas(coluna(t, db, "SELECT CAST(v.AADV_VALOR AS TEXT) "+servico, append(p, sql.Named("cltr", nil))...)),
					ordenadas(ids(b.AliquotasAdValoremServico(nbs, tb, nil, em), texto)))
				igual(t, "existe adValorem serviço "+nome, coluna(t, db, "SELECT count(1) > 0 "+servico, append(p, sql.Named("cltr", nil))...),
					sim(b.ExisteNbsAdValorem(nbs, tb, em)))
				for _, c := range cltrs {
					var id int64
					fmt.Sscan(c, &id)
					igual(t, "adValorem serviço "+nome+"/"+c,
						ordenadas(coluna(t, db, "SELECT CAST(v.AADV_VALOR AS TEXT) "+servico, append(p, sql.Named("cltr", id))...)),
						ordenadas(ids(b.AliquotasAdValoremServico(nbs, tb, &id, em), texto)))
				}
			}
			for _, c := range cltrs {
				var id int64
				fmt.Sscan(c, &id)
				igual(t, fmt.Sprintf("adValorem da classificação %s/%d/%s", c, tb, em),
					coluna(t, db, `SELECT CAST(aadv.AADV_VALOR AS TEXT) FROM ALIQUOTA_AD_VALOREM aadv WHERE aadv.AADV_TBTO_ID = :tb
						AND aadv.AADV_CLTR_ID = :id AND :data BETWEEN aadv.AADV_INICIO_VIGENCIA AND COALESCE(aadv.AADV_FIM_VIGENCIA, :data)`,
						ptb, sql.Named("id", id), d),
					ids(b.AliquotasAdValoremPorClassificacao(tb, id, em), texto))
			}
		}
	}
}

func TestNomenclaturaExisteEAplicavel(t *testing.T) {
	db, b := abrir(t)
	for _, n := range []struct {
		tabela, prefixo string
		digitos         int
		existe          func(string, tabela.Data) bool
		tem             func(int64, tabela.Data) bool
		aplicavel       func(string, int64, tabela.Data) bool
		excecao         func(string, int64, tabela.Data) bool
		semExcecao      func(string, int64, tabela.Data) bool
	}{
		{"NCM", "NCMA", 8, b.ExisteNcm, b.TemNcmAplicavel, b.NcmAplicavel, b.ExcecaoNcmAplicavel, b.NcmAplicavelSemExcecao},
		{"NBS", "NBSA", 9, b.ExisteNbs, b.TemNbsAplicavel, b.NbsAplicavel, b.ExcecaoNbsAplicavel, b.NbsAplicavelSemExcecao},
	} {
		apl, exc := n.tabela+"_APLICAVEL", "EXCECAO_"+n.tabela+"_APLICAVEL"
		e := map[string]string{"NCM": "ENCM", "NBS": "ENBS"}[n.tabela]
		cltrs := append(coluna(t, db, fmt.Sprintf("SELECT DISTINCT %s_CLTR_ID FROM %s", n.prefixo, apl)), "0")
		// os códigos de cada classificação, os das exceções e os de outra classificação (para recusar)
		cods := codigos(t, db, n.digitos, fmt.Sprintf("SELECT %[1]s_%[2]s_CD FROM %[3]s WHERE %[1]s_ID %% 7 = 0", n.prefixo, n.tabela, apl),
			fmt.Sprintf("SELECT %[1]s_%[2]s_CD FROM %[3]s", e, n.tabela, exc),
			fmt.Sprintf("SELECT %[1]s_CD FROM %[1]s WHERE LENGTH(%[1]s_CD) = %[2]d ORDER BY %[1]s_CD LIMIT 15", n.tabela, n.digitos))
		porClasse := map[string][]string{}
		for _, c := range cltrs {
			porClasse[c] = codigos(t, db, n.digitos, fmt.Sprintf(`SELECT %[1]s_%[2]s_CD FROM %[3]s WHERE %[1]s_CLTR_ID = %[4]s
				UNION SELECT x.%[5]s_%[2]s_CD FROM %[6]s x JOIN %[3]s a ON a.%[1]s_ID = x.%[5]s_%[1]s_ID WHERE a.%[1]s_CLTR_ID = %[4]s`,
				n.prefixo, n.tabela, apl, c, e, exc))
		}
		for _, em := range datas(t, db, n.tabela, apl, exc) {
			d := sql.Named("data", string(em))
			for _, cod := range cods {
				igual(t, fmt.Sprintf("existe %s %s/%s", n.tabela, cod, em),
					coluna(t, db, fmt.Sprintf(`SELECT EXISTS (SELECT 1 FROM %[1]s n WHERE n.%[1]s_CD = :c
						AND :data BETWEEN n.%[1]s_INICIO_VIGENCIA AND COALESCE(n.%[1]s_FIM_VIGENCIA, :data))`, n.tabela), sql.Named("c", cod), d),
					sim(n.existe(cod, em)))
			}
			for _, c := range cltrs {
				var id int64
				fmt.Sscan(c, &id)
				pid := sql.Named("id", id)
				igual(t, fmt.Sprintf("tem %s %s/%s", n.tabela, c, em),
					coluna(t, db, fmt.Sprintf(`SELECT EXISTS (SELECT 1 FROM %[2]s n WHERE n.%[1]s_CLTR_ID = :id
						AND :data BETWEEN n.%[1]s_INICIO_VIGENCIA AND COALESCE(n.%[1]s_FIM_VIGENCIA, :data))`, n.prefixo, apl), pid, d),
					sim(n.tem(id, em)))
				for _, cod := range append(porClasse[c], cods[:min(len(cods), 12)]...) {
					p := []any{pid, d, sql.Named("c", cod)}
					nome := fmt.Sprintf("%s %s/%s/%s", n.tabela, c, cod, em)
					igual(t, "aplicável "+nome,
						coluna(t, db, fmt.Sprintf(`SELECT EXISTS (SELECT 1 FROM %[2]s n WHERE n.%[1]s_%[3]s_CD = SUBSTR(:c, 1, LENGTH(n.%[1]s_%[3]s_CD))
							AND n.%[1]s_CLTR_ID = :id AND :data BETWEEN n.%[1]s_INICIO_VIGENCIA AND COALESCE(n.%[1]s_FIM_VIGENCIA, :data))`,
							n.prefixo, apl, n.tabela), p...),
						sim(n.aplicavel(cod, id, em)))
					igual(t, "exceção "+nome,
						coluna(t, db, fmt.Sprintf(`SELECT EXISTS (SELECT 1 FROM %[4]s e JOIN %[2]s n ON n.%[1]s_ID = e.%[5]s_%[1]s_ID
							WHERE n.%[1]s_%[3]s_CD = SUBSTR(:c, 1, LENGTH(n.%[1]s_%[3]s_CD))
							AND e.%[5]s_%[3]s_CD = SUBSTR(:c, 1, LENGTH(e.%[5]s_%[3]s_CD))
							AND n.%[1]s_CLTR_ID = :id AND :data BETWEEN e.%[5]s_INICIO_VIGENCIA AND COALESCE(e.%[5]s_FIM_VIGENCIA, :data))`,
							n.prefixo, apl, n.tabela, exc, e), p...),
						sim(n.excecao(cod, id, em)))
					igual(t, "sem exceção "+nome,
						coluna(t, db, fmt.Sprintf(`SELECT EXISTS (SELECT 1 FROM %[2]s n LEFT JOIN %[4]s e ON e.%[5]s_%[1]s_ID = n.%[1]s_ID
							WHERE n.%[1]s_%[3]s_CD = SUBSTR(:c, 1, LENGTH(n.%[1]s_%[3]s_CD))
							AND n.%[1]s_CLTR_ID = :id AND :data BETWEEN n.%[1]s_INICIO_VIGENCIA AND COALESCE(n.%[1]s_FIM_VIGENCIA, :data)
							AND (e.%[5]s_ID IS NULL OR :data NOT BETWEEN e.%[5]s_INICIO_VIGENCIA AND COALESCE(e.%[5]s_FIM_VIGENCIA, :data)))`,
							n.prefixo, apl, n.tabela, exc, e), p...),
						sim(n.semExcecao(cod, id, em)))
				}
			}
		}
	}
}

// ordenadas: o buscarAliquotaAdValoremDto recusa mais de uma linha (IncorrectResultSizeDataAccessException), então a
// ordem das linhas nunca chega à resposta; compara-se o conjunto.
func ordenadas(xs []string) []string {
	slices.Sort(xs)
	return xs
}
