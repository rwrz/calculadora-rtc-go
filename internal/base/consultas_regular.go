// SPDX-License-Identifier: MIT
// Origem: rr src/main/java/br/gov/serpro/rtc/domain/repository/ClassificacaoTributariaRepository.java@1.7.3
// Origem: rr src/main/java/br/gov/serpro/rtc/domain/repository/SituacaoTributariaRepository.java@1.7.3
// Origem: rr src/main/java/br/gov/serpro/rtc/domain/repository/TratamentoClassificacaoRepository.java@1.7.3
// Origem: rr src/main/java/br/gov/serpro/rtc/domain/repository/TratamentoTributarioRepository.java@1.7.3
// Origem: rr src/main/java/br/gov/serpro/rtc/domain/repository/AliquotaPadraoRepository.java@1.7.3
// Origem: rr src/main/java/br/gov/serpro/rtc/domain/repository/PercentualReducaoRepository.java@1.7.3
// Origem: rr src/main/java/br/gov/serpro/rtc/domain/repository/FundamentacaoClassificacaoRepository.java@1.7.3
// Origem: rr src/main/java/br/gov/serpro/rtc/domain/repository/UfRepository.java@1.7.3
// Origem: rr src/main/java/br/gov/serpro/rtc/domain/repository/TransferenciaCBSRepository.java@1.7.3
// Origem: rr src/main/java/br/gov/serpro/rtc/domain/repository/VersaoBaseDadosRepository.java@1.7.3

package base

import (
	"strings"

	"github.com/rwrz/calculadora-rtc-go/decimal"
	"github.com/rwrz/calculadora-rtc-go/internal/tabela"
)

// Cada função abaixo é um método de repositório Java. As que devolvem lista devolvem todas as linhas que a SQL
// devolveria, na ordem em que o SQLite as devolve (a paridade é conferida em ferramentas/paridade); o "um só
// resultado" do Spring fica com quem chama.

// ClassificacoesCbsIbs é ClassificacaoTributariaRepository.buscarClassificacaoTributaria: CLTR_CD = :codigo, o
// tributo informado vinculado à situação da classificação, e as quatro linhas vigentes na data.
// Uma linha por vínculo tributo × situação (o JOIN repete a classificação).
func (b *Base) ClassificacoesCbsIbs(codigo string, idTributo int64, em tabela.Data) []tabela.ClassificacaoTributaria {
	var out []tabela.ClassificacaoTributaria
	for _, i := range b.cltrPorCodigo[codigo] {
		ct := b.d.ClassificacaoTributaria[i]
		if !vigente(ct.InicioVigencia, ct.FimVigencia, em) {
			continue
		}
		si, ok := b.situacao[ct.SitrId]
		if !ok {
			continue
		}
		st := b.d.SituacaoTributaria[si]
		if !vigente(st.InicioVigencia, st.FimVigencia, em) {
			continue
		}
		for _, j := range b.trstPorSitr[st.Id] {
			tst := b.d.TributoSituacaoTributaria[j]
			if tst.TbtoId != idTributo || !vigente(tst.InicioVigencia, tst.FimVigencia, em) {
				continue
			}
			ti, ok := b.tributo[tst.TbtoId]
			if !ok {
				continue
			}
			tb := b.d.Tributo[ti]
			if !vigente(tb.InicioVigencia, tb.FimVigencia, em) {
				continue
			}
			out = append(out, ct)
		}
	}
	return out
}

// Classificacao é o findById de ClassificacaoTributaria, base de buscarClassificacaoTributariaCalculo.
func (b *Base) Classificacao(id int64) (tabela.ClassificacaoTributaria, bool) {
	i, ok := b.classificacao[id]
	if !ok {
		return tabela.ClassificacaoTributaria{}, false
	}
	return b.d.ClassificacaoTributaria[i], true
}

// Situacao é o findById de SituacaoTributaria (o ct.situacaoTributaria do JPQL).
func (b *Base) Situacao(id int64) (tabela.SituacaoTributaria, bool) {
	i, ok := b.situacao[id]
	if !ok {
		return tabela.SituacaoTributaria{}, false
	}
	return b.d.SituacaoTributaria[i], true
}

// SituacaoPorCodigo é SituacaoTributariaRepository.consultarSituacaoTributariaPorCodigo (LIMIT 1): SITR_CD = :cst,
// o tributo vinculado e as três linhas vigentes na data.
func (b *Base) SituacaoPorCodigo(cst string, idTributo int64, em tabela.Data) (tabela.SituacaoTributaria, bool) {
	for _, s := range b.d.SituacaoTributaria {
		if s.Cd != cst || !vigente(s.InicioVigencia, s.FimVigencia, em) {
			continue
		}
		for _, j := range b.trstPorSitr[s.Id] {
			tst := b.d.TributoSituacaoTributaria[j]
			if tst.TbtoId != idTributo || !vigente(tst.InicioVigencia, tst.FimVigencia, em) {
				continue
			}
			ti, ok := b.tributo[tst.TbtoId]
			if ok && vigente(b.d.Tributo[ti].InicioVigencia, b.d.Tributo[ti].FimVigencia, em) {
				return s, true
			}
		}
	}
	return tabela.SituacaoTributaria{}, false
}

// TratamentosDaClassificacao é TratamentoClassificacaoRepository.buscarTratamentoClassificacao.
func (b *Base) TratamentosDaClassificacao(idClassificacao int64, em tabela.Data) []tabela.TratamentoClassificacao {
	var out []tabela.TratamentoClassificacao
	for _, i := range b.trclPorCltr[idClassificacao] {
		t := b.d.TratamentoClassificacao[i]
		if vigente(t.InicioVigencia, t.FimVigencia, em) {
			out = append(out, t)
		}
	}
	return out
}

// TratamentoTributario é o findById de TratamentoTributarioRepository (TratamentoTributarioService.buscar).
func (b *Base) TratamentoTributario(id int64) (tabela.TratamentoTributario, bool) {
	i, ok := b.tratamento[id]
	if !ok {
		return tabela.TratamentoTributario{}, false
	}
	return b.d.TratamentoTributario[i], true
}

// AliquotasPadrao é AliquotaPadraoRepository.buscarAliquota: cada referência vigente do tributo, com a padrão
// vigente da mesma UF e município (nulo casa com nulo), se houver (LEFT JOIN).
func (b *Base) AliquotasPadrao(idTributo int64, uf, municipio *int64, em tabela.Data) []tabela.AliquotaReferenciaComPadrao {
	var out []tabela.AliquotaReferenciaComPadrao
	for _, i := range b.alrePorTbto[idTributo] {
		r := b.d.AliquotaReferencia[i]
		if !vigente(r.InicioVigencia, r.FimVigencia, em) {
			continue
		}
		casou := false
		if r.Id != nil {
			for _, j := range b.alpaPorAlre[*r.Id] {
				p := b.d.AliquotaPadrao[j]
				if mesmoOuNulo(municipio, p.MuniCd) && mesmoOuNulo(uf, p.UfCd) && vigente(p.InicioVigencia, p.FimVigencia, em) {
					out = append(out, tabela.AliquotaReferenciaComPadrao{Referencia: r, Padrao: &p})
					casou = true
				}
			}
		}
		if !casou {
			out = append(out, tabela.AliquotaReferenciaComPadrao{Referencia: r})
		}
	}
	return out
}

// mesmoOuNulo é o "(:x IS NULL AND col IS NULL) OR (:x IS NOT NULL AND col = :x)".
func mesmoOuNulo(param, coluna *int64) bool {
	if param == nil {
		return coluna == nil
	}
	return coluna != nil && *coluna == *param
}

// PercentuaisReducao é PercentualReducaoRepository.buscar.
func (b *Base) PercentuaisReducao(idClassificacao, idTributo int64, em tabela.Data) []decimal.Decimal {
	var out []decimal.Decimal
	for _, i := range b.perePorCltrTbto[[2]int64{idClassificacao, idTributo}] {
		p := b.d.PercentualReducao[i]
		if vigente(p.InicioVigencia, p.FimVigencia, em) {
			out = append(out, p.Valor)
		}
	}
	return out
}

// FundamentacoesDaClassificacao é FundamentacaoClassificacaoRepository.buscar: a fundamentação legal de cada
// vínculo vigente (o modelo de memória de cálculo vem da classificação, por Classificacao).
func (b *Base) FundamentacoesDaClassificacao(idClassificacao int64, em tabela.Data) []tabela.FundamentacaoLegal {
	var out []tabela.FundamentacaoLegal
	for _, i := range b.fdclPorCltr[idClassificacao] {
		f := b.d.FundamentacaoClassificacao[i]
		if !vigente(f.InicioVigencia, f.FimVigencia, em) {
			continue
		}
		if j, ok := b.fundamentacao[f.FdlgId]; ok {
			out = append(out, b.d.FundamentacaoLegal[j])
		}
	}
	return out
}

// UfPorSigla é UfRepository.consultarPorSigla: u.sigla = UPPER(:sigla).
func (b *Base) UfPorSigla(sigla string) (int64, bool) {
	s := maiusculasASCII(sigla)
	for _, u := range b.d.Uf {
		if u.Sigla == s {
			return u.Cd, true
		}
	}
	return 0, false
}

// maiusculasASCII é o UPPER do SQLite: só a-z mudam.
func maiusculasASCII(s string) string {
	return strings.Map(func(r rune) rune {
		if r >= 'a' && r <= 'z' {
			return r - 32
		}
		return r
	}, s)
}

// PercentuaisTransferenciaCbs é TransferenciaCBSRepository.getPercentualTransferencia.
func (b *Base) PercentuaisTransferenciaCbs(em tabela.Data) []decimal.Decimal {
	var out []decimal.Decimal
	for _, t := range b.d.TransferenciaCbsEnteGov {
		if vigente(t.InicioVigencia, t.FimVigencia, em) {
			out = append(out, t.Valor)
		}
	}
	return out
}

// UltimaVersao é VersaoBaseDadosRepository.findTopByOrderByIdDesc.
func (b *Base) UltimaVersao() (tabela.VersaoBaseDado, bool) {
	var v tabela.VersaoBaseDado
	achou := false
	for _, r := range b.d.VersaoBaseDado {
		if !achou || r.Id > v.Id {
			v, achou = r, true
		}
	}
	return v, achou
}
