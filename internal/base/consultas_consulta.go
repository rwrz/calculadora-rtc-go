// SPDX-License-Identifier: MIT
// Origem: rr src/main/java/br/gov/serpro/rtc/domain/repository/TratamentoClassificacaoRepository.java@1.7.3
// Origem: rr src/main/java/br/gov/serpro/rtc/domain/repository/TipoDfeClassificacaoRepository.java@1.7.3

package base

import (
	"github.com/rwrz/calculadora-rtc-go/decimal"
	"github.com/rwrz/calculadora-rtc-go/internal/tabela"
)

const (
	tributoCbs    = 2
	tributoIbsUf  = 3
	tributoIbsMun = 4
)

// ClassificacoesCbsIbsComTratamento é o TratamentoClassificacaoRepository.consultarTratamentoClassificacaoCbsIbs
// com o código informado: TRATAMENTO_CLASSIFICACAO × CLASSIFICACAO × SITUACAO (sem vigência) × TRATAMENTO ×
// TRIBUTO_SITUACAO (CBS), cada um vigente na data, e os três LEFT JOIN de PERCENTUAL_REDUCAO. Linhas na ordem das
// tabelas (o ORDER BY CLTR_CD não desempata um código só); o teste de paridade confere contra a SQL.
func (b *Base) ClassificacoesCbsIbsComTratamento(codigo string, em tabela.Data) []tabela.LinhaClassificacaoCbsIbs {
	var out []tabela.LinhaClassificacaoCbsIbs
	for _, tc := range b.d.TratamentoClassificacao {
		if !vigente(tc.InicioVigencia, tc.FimVigencia, em) {
			continue
		}
		for _, ct := range b.d.ClassificacaoTributaria {
			if ct.Id != tc.CltrId || ct.Cd != codigo || !vigente(ct.InicioVigencia, ct.FimVigencia, em) {
				continue
			}
			for _, st := range b.d.SituacaoTributaria {
				if st.Id != ct.SitrId {
					continue
				}
				for _, tt := range b.d.TratamentoTributario {
					if tt.Id != tc.TrtrId || !vigente(tt.InicioVigencia, tt.FimVigencia, em) {
						continue
					}
					for _, tst := range b.d.TributoSituacaoTributaria {
						if tst.SitrId != ct.SitrId || tst.TbtoId != tributoCbs || !vigente(tst.InicioVigencia, tst.FimVigencia, em) {
							continue
						}
						for _, cbs := range b.reducoesOuNulo(ct.Id, tributoCbs, em) {
							for _, uf := range b.reducoesOuNulo(ct.Id, tributoIbsUf, em) {
								for _, mun := range b.reducoesOuNulo(ct.Id, tributoIbsMun, em) {
									out = append(out, tabela.LinhaClassificacaoCbsIbs{Classificacao: ct, Situacao: st, Tratamento: tt,
										ReducaoCbs: cbs, ReducaoIbsUf: uf, ReducaoIbsMun: mun})
								}
							}
						}
					}
				}
			}
		}
	}
	return out
}

// reducoesOuNulo é um LEFT JOIN de PERCENTUAL_REDUCAO: os valores vigentes, ou um nulo quando não há nenhum.
func (b *Base) reducoesOuNulo(idClassificacao, idTributo int64, em tabela.Data) []*decimal.Decimal {
	var out []*decimal.Decimal
	for _, p := range b.d.PercentualReducao {
		if p.CltrId == idClassificacao && p.TbtoId == idTributo && vigente(p.InicioVigencia, p.FimVigencia, em) {
			v := p.Valor
			out = append(out, &v)
		}
	}
	if out == nil {
		return []*decimal.Decimal{nil}
	}
	return out
}

// TiposDfeVigentesDaClassificacao é o TipoDfeClassificacaoRepository.buscar com o TipoDfe de cada vínculo
// (t.getTipoDfe(), sem vigência).
func (b *Base) TiposDfeVigentesDaClassificacao(idClassificacao int64, em tabela.Data) []tabela.TipoDfe {
	var out []tabela.TipoDfe
	for _, v := range b.TiposDfeDaClassificacao(idClassificacao, em) {
		if t, ok := b.TipoDfe(v.TpdfId); ok {
			out = append(out, t)
		}
	}
	return out
}
