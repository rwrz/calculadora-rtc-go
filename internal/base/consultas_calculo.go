// SPDX-License-Identifier: MIT
// Origem: rr src/main/java/br/gov/serpro/rtc/domain/repository/MunicipioRepository.java@1.7.3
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

package base

import (
	"strings"

	"github.com/rwrz/calculadora-rtc-go/decimal"
	"github.com/rwrz/calculadora-rtc-go/internal/tabela"
)

// prefixoDe é o "col = SUBSTRING(:codigo, 1, LENGTH(col))" do SQLite: a coluna é prefixo do código informado.
func prefixoDe(coluna, codigo string) bool { return strings.HasPrefix(codigo, coluna) }

// Municipio é o findById de MunicipioRepository, com a sigla da UF (m.uf.sigla).
func (b *Base) Municipio(codigo int64) (siglaUf string, ok bool) {
	for _, m := range b.d.Municipio {
		if m.Cd != codigo {
			continue
		}
		for _, u := range b.d.Uf {
			if u.Cd == m.UfCd {
				return u.Sigla, true
			}
		}
		return "", true // o JOIN implícito do findById é LEFT: município sem UF não existe na base
	}
	return "", false
}

// ExisteUf é UfRepository.existeUf: u.sigla = UPPER(:sigla).
func (b *Base) ExisteUf(sigla string) bool {
	_, ok := b.UfPorSigla(sigla)
	return ok
}

// TiposDfe é TipoDfeRepository.buscarPorTipo: as linhas do tipo vigentes na data (o Optional do Spring quer uma).
func (b *Base) TiposDfe(tipo int64, em tabela.Data) []tabela.TipoDfe {
	var out []tabela.TipoDfe
	for _, t := range b.d.TipoDfe {
		if t.Tipo == tipo && vigente(t.InicioVigencia, t.FimVigencia, em) {
			out = append(out, t)
		}
	}
	return out
}

// TipoDfe é o findById de TipoDfe (tdcl.tipoDfe).
func (b *Base) TipoDfe(id int64) (tabela.TipoDfe, bool) {
	for _, t := range b.d.TipoDfe {
		if t.Id == id {
			return t, true
		}
	}
	return tabela.TipoDfe{}, false
}

// TiposDfeDaClassificacao é TipoDfeClassificacaoRepository.buscar: os vínculos vigentes da classificação.
func (b *Base) TiposDfeDaClassificacao(idClassificacao int64, em tabela.Data) []tabela.TipoDfeClassificacao {
	var out []tabela.TipoDfeClassificacao
	for _, t := range b.d.TipoDfeClassificacao {
		if t.CltrId == idClassificacao && vigente(t.InicioVigencia, t.FimVigencia, em) {
			out = append(out, t)
		}
	}
	return out
}

// RedutoresCompraGov é RedutorCompraGovernamentalRepository.buscarValorRedutor.
func (b *Base) RedutoresCompraGov(em tabela.Data) []decimal.Decimal {
	var out []decimal.Decimal
	for _, r := range b.d.RedutorCompraGovernamental {
		if vigente(r.InicioVigencia, r.FimVigencia, em) {
			out = append(out, r.Valor)
		}
	}
	return out
}

// ExisteCst é SituacaoTributariaRepository.existeCst: vínculo tributo × situação vigente, com a situação vigente.
func (b *Base) ExisteCst(cst string, idTributo int64, em tabela.Data) bool {
	for _, t := range b.d.TributoSituacaoTributaria {
		if t.TbtoId != idTributo || !vigente(t.InicioVigencia, t.FimVigencia, em) {
			continue
		}
		i, ok := b.situacao[t.SitrId]
		if !ok {
			continue
		}
		s := b.d.SituacaoTributaria[i]
		if s.Cd == cst && vigente(s.InicioVigencia, s.FimVigencia, em) {
			return true
		}
	}
	return false
}

// AliquotasReferencia é AliquotaReferenciaRepository.buscar.
func (b *Base) AliquotasReferencia(idTributo int64, em tabela.Data) []decimal.Decimal {
	var out []decimal.Decimal
	for _, i := range b.alrePorTbto[idTributo] {
		r := b.d.AliquotaReferencia[i]
		if vigente(r.InicioVigencia, r.FimVigencia, em) {
			out = append(out, r.Valor)
		}
	}
	return out
}

// AliquotasAdValoremPorClassificacao é AliquotaAdValoremServicoRepository
// .buscarAliquotaAdValoremPorClassificacaoTributaria (AADV_VALOR pode ser nulo).
func (b *Base) AliquotasAdValoremPorClassificacao(idTributo, idClassificacao int64, em tabela.Data) []*decimal.Decimal {
	var out []*decimal.Decimal
	for _, a := range b.d.AliquotaAdValorem {
		if a.TbtoId == idTributo && a.CltrId != nil && *a.CltrId == idClassificacao &&
			vigente(a.InicioVigencia, a.FimVigencia, em) {
			out = append(out, a.Valor)
		}
	}
	return out
}

func (b *Base) aliquotaAdValorem(id int64) (tabela.AliquotaAdValorem, bool) {
	for _, a := range b.d.AliquotaAdValorem {
		if a.Id == id {
			return a, true
		}
	}
	return tabela.AliquotaAdValorem{}, false
}

func (b *Base) existeNbsCodigo(nbs string) bool {
	_, ok := b.nbsPorCodigo[nbs]
	return ok
}

func (b *Base) existeNcmCodigo(ncm string) bool {
	_, ok := b.ncmPorCodigo[ncm]
	return ok
}

// servicosAdValorem são as linhas de AliquotaAdValoremServico que casam com o NBS, sem exceção vigente, na ordem
// da tabela (os dois NOT EXISTS da JPQL). idClassificacao nil é o ":id IS NULL".
func (b *Base) servicosAdValorem(nbs string, idTributo int64, idClassificacao *int64, em tabela.Data) []tabela.AliquotaAdValorem {
	if !b.existeNbsCodigo(nbs) {
		return nil
	}
	var out []tabela.AliquotaAdValorem
	for _, s := range b.d.AliquotaAdValoremServico {
		if !prefixoDe(s.NbsCd, nbs) || !vigente(s.InicioVigencia, s.FimVigencia, em) {
			continue
		}
		a, ok := b.aliquotaAdValorem(s.AadvId)
		if !ok || a.TbtoId != idTributo {
			continue
		}
		if idClassificacao != nil && (a.CltrId == nil || *a.CltrId != *idClassificacao) {
			continue
		}
		excluida := false
		for _, e := range b.d.ExcecaoAdValoremServico {
			if e.AavsId == s.Id && vigente(e.InicioVigencia, e.FimVigencia, em) &&
				(prefixoDe(e.NbsCd, nbs) || prefixoDe(e.NbsCd, s.NbsCd)) {
				excluida = true
				break
			}
		}
		if !excluida {
			out = append(out, a)
		}
	}
	return out
}

// AliquotasAdValoremServico é AliquotaAdValoremServicoRepository.buscarAliquotaAdValoremDto: todas as linhas (sem
// LIMIT; o serviço recusa mais de uma). O valor pode ser nulo.
func (b *Base) AliquotasAdValoremServico(nbs string, idTributo int64, idClassificacao *int64, em tabela.Data) []*decimal.Decimal {
	var out []*decimal.Decimal
	for _, a := range b.servicosAdValorem(nbs, idTributo, idClassificacao, em) {
		out = append(out, a.Valor)
	}
	return out
}

// ExisteNbsAdValorem é AliquotaAdValoremServicoRepository.existeNbsAdValorem.
func (b *Base) ExisteNbsAdValorem(nbs string, idTributo int64, em tabela.Data) bool {
	return len(b.servicosAdValorem(nbs, idTributo, nil, em)) > 0
}

// produtosAdValorem é o par de AliquotaAdValoremProdutoRepository: as linhas que casam, com o comprimento do NCM.
func (b *Base) produtosAdValorem(ncm string, idTributo int64, em tabela.Data) ([]tabela.AliquotaAdValorem, []int) {
	if !b.existeNcmCodigo(ncm) {
		return nil, nil
	}
	var out []tabela.AliquotaAdValorem
	var tam []int
	for _, p := range b.d.AliquotaAdValoremProduto {
		if !prefixoDe(p.NcmCd, ncm) || !vigente(p.InicioVigencia, p.FimVigencia, em) {
			continue
		}
		a, ok := b.aliquotaAdValorem(p.AadvId)
		if !ok || a.TbtoId != idTributo {
			continue
		}
		excluida := false
		for _, e := range b.d.ExcecaoAdValoremProduto {
			if e.AavpId == p.Id && vigente(e.InicioVigencia, e.FimVigencia, em) &&
				(prefixoDe(e.NcmCd, ncm) || prefixoDe(e.NcmCd, p.NcmCd)) {
				excluida = true
				break
			}
		}
		if !excluida {
			out = append(out, a)
			tam = append(tam, len(p.NcmCd))
		}
	}
	return out, tam
}

// AliquotaAdValoremProduto é AliquotaAdValoremProdutoRepository.buscarAliquotaAdValorem: o NCM mais longo que casa
// (ORDER BY LENGTH DESC LIMIT 1; no empate, o primeiro da tabela). achou false é o DTO nulo; valor nil, o DTO com
// valor nulo.
func (b *Base) AliquotaAdValoremProduto(ncm string, idTributo int64, em tabela.Data) (valor *decimal.Decimal, achou bool) {
	as, tam := b.produtosAdValorem(ncm, idTributo, em)
	melhor := -1
	for i := range as {
		if melhor < 0 || tam[i] > tam[melhor] {
			melhor = i
		}
	}
	if melhor < 0 {
		return nil, false
	}
	return as[melhor].Valor, true
}

// ExisteNcmAdValorem é AliquotaAdValoremProdutoRepository.existeNcmAdValorem.
func (b *Base) ExisteNcmAdValorem(ncm string, idTributo int64, em tabela.Data) bool {
	as, _ := b.produtosAdValorem(ncm, idTributo, em)
	return len(as) > 0
}

// AliquotaAdRemProduto é AliquotaAdRemProdutoRepository.buscarAliquotaAdRem: valor e sigla da unidade do NCM mais
// longo que casa.
func (b *Base) AliquotaAdRemProduto(ncm string, idTributo int64, em tabela.Data) (valor *decimal.Decimal, unidade string, achou bool) {
	if !b.existeNcmCodigo(ncm) {
		return nil, "", false
	}
	melhorTam := -1
	for _, p := range b.d.AliquotaAdRemProduto {
		if !prefixoDe(p.NcmCd, ncm) || !vigente(p.InicioVigencia, p.FimVigencia, em) || len(p.NcmCd) <= melhorTam {
			continue
		}
		var a *tabela.AliquotaAdRem
		for i := range b.d.AliquotaAdRem {
			if b.d.AliquotaAdRem[i].Id == p.AareId {
				a = &b.d.AliquotaAdRem[i]
			}
		}
		if a == nil || a.TbtoId != idTributo {
			continue
		}
		excluida := false
		for _, e := range b.d.ExcecaoAdRemProduto {
			if e.AarpId == p.Id && vigente(e.InicioVigencia, e.FimVigencia, em) &&
				(prefixoDe(e.NcmCd, ncm) || prefixoDe(e.NcmCd, p.NcmCd)) {
				excluida = true
				break
			}
		}
		if excluida {
			continue
		}
		sigla, temUnidade := "", false
		for _, u := range b.d.UnidadeMedida {
			if u.Id == a.UnmdId {
				sigla, temUnidade = u.Sigla, true
			}
		}
		if !temUnidade { // o JOIN implícito de a.aliquotaAdRem.unidadeMedida.sigla é INNER
			continue
		}
		valor, unidade, achou, melhorTam = a.Valor, sigla, true, len(p.NcmCd)
	}
	return valor, unidade, achou
}

// ExisteNcm é NcmRepository.existeNcm.
func (b *Base) ExisteNcm(ncm string, em tabela.Data) bool {
	for _, i := range b.ncmPorCodigo[ncm] {
		n := b.d.Ncm[i]
		if vigente(n.InicioVigencia, n.FimVigencia, em) {
			return true
		}
	}
	return false
}

// ExisteNbs é NbsRepository.existeNbs.
func (b *Base) ExisteNbs(nbs string, em tabela.Data) bool {
	for _, i := range b.nbsPorCodigo[nbs] {
		n := b.d.Nbs[i]
		if vigente(n.InicioVigencia, n.FimVigencia, em) {
			return true
		}
	}
	return false
}

// TemNcmAplicavel é NcmAplicavelRepository.tem: a classificação tem anexo de NCM vigente.
func (b *Base) TemNcmAplicavel(idClassificacao int64, em tabela.Data) bool {
	for _, n := range b.d.NcmAplicavel {
		if n.CltrId == idClassificacao && vigente(n.InicioVigencia, n.FimVigencia, em) {
			return true
		}
	}
	return false
}

// NcmAplicavel é NcmAplicavelRepository.temNcmAplicavel.
func (b *Base) NcmAplicavel(ncm string, idClassificacao int64, em tabela.Data) bool {
	for _, n := range b.d.NcmAplicavel {
		if n.CltrId == idClassificacao && prefixoDe(n.NcmCd, ncm) && vigente(n.InicioVigencia, n.FimVigencia, em) {
			return true
		}
	}
	return false
}

// ExcecaoNcmAplicavel é NcmAplicavelRepository.temExcecaoNcmAplicavel (a vigência é só a da exceção).
func (b *Base) ExcecaoNcmAplicavel(ncm string, idClassificacao int64, em tabela.Data) bool {
	for _, e := range b.d.ExcecaoNcmAplicavel {
		if !prefixoDe(e.NcmCd, ncm) || !vigente(e.InicioVigencia, e.FimVigencia, em) {
			continue
		}
		for _, n := range b.d.NcmAplicavel {
			if n.Id == e.NcmaId && n.CltrId == idClassificacao && prefixoDe(n.NcmCd, ncm) {
				return true
			}
		}
	}
	return false
}

// NcmAplicavelSemExcecao é NcmAplicavelRepository.temNcmAplicavelSemExcecao, com o LEFT JOIN como está: a exceção
// não precisa casar com o NCM informado, e basta uma linha do JOIN sem exceção vigente.
func (b *Base) NcmAplicavelSemExcecao(ncm string, idClassificacao int64, em tabela.Data) bool {
	for _, n := range b.d.NcmAplicavel {
		if n.CltrId != idClassificacao || !prefixoDe(n.NcmCd, ncm) || !vigente(n.InicioVigencia, n.FimVigencia, em) {
			continue
		}
		teve := false
		for _, e := range b.d.ExcecaoNcmAplicavel {
			if e.NcmaId != n.Id {
				continue
			}
			teve = true
			if !vigente(e.InicioVigencia, e.FimVigencia, em) {
				return true
			}
		}
		if !teve {
			return true
		}
	}
	return false
}

// TemNbsAplicavel é NbsAplicavelRepository.tem.
func (b *Base) TemNbsAplicavel(idClassificacao int64, em tabela.Data) bool {
	for _, n := range b.d.NbsAplicavel {
		if n.CltrId == idClassificacao && vigente(n.InicioVigencia, n.FimVigencia, em) {
			return true
		}
	}
	return false
}

// NbsAplicavel é NbsAplicavelRepository.temNbsAplicavel.
func (b *Base) NbsAplicavel(nbs string, idClassificacao int64, em tabela.Data) bool {
	for _, n := range b.d.NbsAplicavel {
		if n.CltrId == idClassificacao && prefixoDe(n.NbsCd, nbs) && vigente(n.InicioVigencia, n.FimVigencia, em) {
			return true
		}
	}
	return false
}

// ExcecaoNbsAplicavel é NbsAplicavelRepository.temExcecaoNbsAplicavel.
func (b *Base) ExcecaoNbsAplicavel(nbs string, idClassificacao int64, em tabela.Data) bool {
	for _, e := range b.d.ExcecaoNbsAplicavel {
		if !prefixoDe(e.NbsCd, nbs) || !vigente(e.InicioVigencia, e.FimVigencia, em) {
			continue
		}
		for _, n := range b.d.NbsAplicavel {
			if n.Id == e.NbsaId && n.CltrId == idClassificacao && prefixoDe(n.NbsCd, nbs) {
				return true
			}
		}
	}
	return false
}

// NbsAplicavelSemExcecao é NbsAplicavelRepository.temNbsAplicavelSemExcecao (o mesmo LEFT JOIN do NCM).
func (b *Base) NbsAplicavelSemExcecao(nbs string, idClassificacao int64, em tabela.Data) bool {
	for _, n := range b.d.NbsAplicavel {
		if n.CltrId != idClassificacao || !prefixoDe(n.NbsCd, nbs) || !vigente(n.InicioVigencia, n.FimVigencia, em) {
			continue
		}
		teve := false
		for _, e := range b.d.ExcecaoNbsAplicavel {
			if e.NbsaId != n.Id {
				continue
			}
			teve = true
			if !vigente(e.InicioVigencia, e.FimVigencia, em) {
				return true
			}
		}
		if !teve {
			return true
		}
	}
	return false
}
