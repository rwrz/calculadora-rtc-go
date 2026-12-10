// SPDX-License-Identifier: MIT
// Origem: rr src/main/java/br/gov/serpro/rtc/domain/service/calculotributo/CalculoTributoService.java@1.7.3
// Origem: rr src/main/java/br/gov/serpro/rtc/domain/service/TransferenciaCBSService.java@1.7.3
// Origem: rr src/main/java/br/gov/serpro/rtc/api/model/roc/TributacaoCompraGovernamentalDomain.java@1.7.3

package regular

import (
	"github.com/rwrz/calculadora-rtc-go/decimal"
	"github.com/rwrz/calculadora-rtc-go/erro"
	pub "github.com/rwrz/calculadora-rtc-go/regular"
)

// calculoTributo é o OperacaoModel com o CalculoTributoService.calcular.
type calculoTributo struct {
	p        *processador
	it       item
	trats    tratamentos
	codigoUf int64
	pRedutor decimal.Decimal
}

// calcular é o CalculoTributoService.calcular (IBS habilitado e memória habilitada, como no perfil offline).
func (c calculoTributo) calcular() (*pub.Tributos, *erro.Erro) {
	b, it := c.p.b, c.it
	tratMemoria := c.trats.cbsIbs
	if c.trats.temDesoneracao {
		tratMemoria = c.trats.cbsIbsDesoneracao
	}
	var is *saidaIS
	if c.trats.is != nil {
		var err *erro.Erro
		if is, err = calcularIS(b, it, c.trats.is, c.trats.aliquotaIS); err != nil {
			return nil, err
		}
		if err := memoriaIS(b, c.trats.is, is, c.p.em); err != nil {
			return nil, err
		}
	}
	var saidas [3]*saidaCbsIbs
	var memoria *pub.MemoriaCalculo
	if c.trats.cbsIbs != nil {
		isCalculado := decimal.Decimal{}
		if is != nil {
			isCalculado = is.valorIS()
		}
		municipio := c.p.municipio
		uf := c.codigoUf
		args := []struct {
			t             tributo
			uf, municipio *int64
		}{{cbs, nil, nil}, {ibsEstadual, &uf, nil}, {ibsMunicipal, nil, &municipio}}
		// o Java roda os três em paralelo; o primeiro erro, na ordem CBS, UF, município, é o que sai aqui
		for i, a := range args {
			s, err := calcularCbsIbs(b, entradaCbsIbs{tributo: a.t, uf: a.uf, municipio: a.municipio, it: it,
				trat: c.trats.cbsIbs, isCalculado: isCalculado, temTribRegular: c.trats.temDesoneracao, em: c.p.em,
				tpEnte: c.p.tpEnte, pRedutorCompraG: c.pRedutor})
			if err != nil {
				return nil, err
			}
			saidas[i] = s
		}
		memoria = &pub.MemoriaCalculo{}
		for i, destino := range []**string{&memoria.CBS, &memoria.IBSUF, &memoria.IBSMun} {
			texto, err := memoriaCbsIbs(b, tratMemoria, saidas[i], it, c.p.em)
			if err != nil {
				return nil, err
			}
			*destino = &texto
		}
	}
	grupo, err := c.grupoIBSCBS(saidas[0], saidas[1], saidas[2])
	if err != nil {
		return nil, err
	}
	t := &pub.Tributos{IBSCBS: &pub.IBSCBS{CST: it.cst, CClassTrib: it.cClassTrib, GIBSCBS: grupo, MemoriaCalculo: memoria}}
	if is != nil {
		if is.unidade != nil && (*is.unidade == "" || tamanhoJava(*is.unidade) > 6) {
			return nil, sistema("uTrib deve ter entre 1 e 6 caracteres")
		}
		t.IS = is.publicar()
	}
	return t, nil
}

// grupoIBSCBS é o getGIBSCBS.
func (c calculoTributo) grupoIBSCBS(cb, uf, mun *saidaCbsIbs) (*pub.GrupoIBSCBS, *erro.Erro) {
	if cb == nil && uf == nil && mun == nil {
		return nil, nil
	}
	var vBC *decimal.Decimal
	for _, s := range []*saidaCbsIbs{mun, uf, cb} { // getVBC(mun, getVBC(uf, getVBC(cbs, null)))
		if s != nil {
			v := s.baseCalculo
			vBC = &v
		}
	}
	pTransf, ok, err := unico(c.p.b.PercentuaisTransferenciaCbs(c.p.em), "TransferenciaCBSRepository.getPercentualTransferencia")
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, sistema("Percentual de transferência de CBS para ente federativo não encontrada.")
	}
	compra, err := compraGovernamental(cb, uf, mun)
	if err != nil {
		return nil, err
	}
	if compra != nil {
		efetiva, err := c.valoresEfetivos(compra, pTransf, vBC)
		if err != nil {
			return nil, err
		}
		if efetiva != nil {
			if err := impactoCompraGov(cb, efetiva.PAliqCBS, efetiva.VTribCBS, vBC); err != nil {
				return nil, err
			}
			if err := impactoCompraGov(uf, efetiva.PAliqIBSUF, efetiva.VTribIBSUF, vBC); err != nil {
				return nil, err
			}
			if err := impactoCompraGov(mun, efetiva.PAliqIBSMun, efetiva.VTribIBSMun, vBC); err != nil {
				return nil, err
			}
		}
	}
	g := &pub.GrupoIBSCBS{VBC: (*decimal.Moeda)(vBC)}
	vIBS := decimal.Decimal{}
	if uf != nil {
		g.GIBSUF = &pub.IBSUF{PIBSUF: (*decimal.Aliquota)(uf.aliquota), GDif: uf.diferimento.publicar(),
			GRed: uf.reducao.publicar(), VIBSUF: (*decimal.Moeda)(uf.tributoDevido)}
		if uf.tributoDevido == nil {
			return nil, sistema("NullPointerException: vIBSUF nulo na soma do vIBS")
		}
		vIBS = vIBS.Somar(*uf.tributoDevido)
	}
	if mun != nil {
		g.GIBSMun = &pub.IBSMun{PIBSMun: (*decimal.Aliquota)(mun.aliquota), GDif: mun.diferimento.publicar(),
			GRed: mun.reducao.publicar(), VIBSMun: (*decimal.Moeda)(mun.tributoDevido)}
		if mun.tributoDevido == nil {
			return nil, sistema("NullPointerException: vIBSMun nulo na soma do vIBS")
		}
		vIBS = vIBS.Somar(*mun.tributoDevido)
	}
	g.VIBS = (*decimal.Moeda)(&vIBS)
	if cb != nil {
		g.GCBS = &pub.CBS{PCBS: (*decimal.Aliquota)(cb.aliquota), GDif: cb.diferimento.publicar(),
			GRed: cb.reducao.publicar(), VCBS: (*decimal.Moeda)(cb.tributoDevido)}
	}
	g.GTribRegular = tributacaoRegular(cb, uf, mun)
	if g.GTribRegular != nil && compra != nil {
		z := decimal.Decimal{} // zerarValores
		*compra = compraGov{PAliqIBSUF: &z, VTribIBSUF: &z, PAliqIBSMun: &z, VTribIBSMun: &z, PAliqCBS: &z, VTribCBS: &z}
	}
	if compra != nil {
		g.GTribCompraGov = compra.publicar()
	}
	return g, nil
}

func (d *diferimento) publicar() *pub.Diferimento {
	if d == nil {
		return nil
	}
	return &pub.Diferimento{PDif: decimal.Aliquota(d.pDif), VDif: decimal.Moeda(d.vDif)}
}

func (r *reducao) publicar() *pub.Reducao {
	if r == nil {
		return nil
	}
	return &pub.Reducao{PRedAliq: (*decimal.Aliquota)(r.pRedAliq), PAliqEfet: (*decimal.Aliquota)(r.pAliqEfet)}
}

// compraGov é o TributacaoCompraGovernamentalDomain consolidado; nulo é o null do Java.
type compraGov struct {
	PAliqIBSUF, VTribIBSUF, PAliqIBSMun, VTribIBSMun, PAliqCBS, VTribCBS *decimal.Decimal
}

func (c *compraGov) publicar() *pub.TributacaoCompraGov {
	return &pub.TributacaoCompraGov{PAliqIBSUF: (*decimal.Aliquota)(c.PAliqIBSUF), VTribIBSUF: (*decimal.Moeda)(c.VTribIBSUF),
		PAliqIBSMun: (*decimal.Aliquota)(c.PAliqIBSMun), VTribIBSMun: (*decimal.Moeda)(c.VTribIBSMun),
		PAliqCBS: (*decimal.Aliquota)(c.PAliqCBS), VTribCBS: (*decimal.Moeda)(c.VTribCBS)}
}

// compraGovernamental é o getCompraGovernamental: os três tributos com compra, ou nenhum.
func compraGovernamental(cb, uf, mun *saidaCbsIbs) (*compraGov, *erro.Erro) {
	tem := func(s *saidaCbsIbs) bool { return s != nil && s.compraGov != nil }
	if tem(cb) && tem(uf) && tem(mun) {
		return &compraGov{PAliqCBS: cb.compraGov.pAliq, VTribCBS: cb.compraGov.vTrib,
			PAliqIBSUF: uf.compraGov.pAliq, VTribIBSUF: uf.compraGov.vTrib,
			PAliqIBSMun: mun.compraGov.pAliq, VTribIBSMun: mun.compraGov.vTrib}, nil
	}
	if tem(cb) || tem(uf) || tem(mun) {
		return nil, sistema("Erro ao consolidar valores de compras governamentais. Algum dos tributos não calculou compra governamental.")
	}
	return nil, nil
}

// valoresEfetivos é o TributacaoCompraGovernamentalDomain.getValoresEfetivos.
func (c calculoTributo) valoresEfetivos(g *compraGov, pTransf decimal.Decimal, vBC *decimal.Decimal) (*compraGov, *erro.Erro) {
	if c.p.tpEnte == nil {
		return nil, nil
	}
	if c.p.ano < 2027 {
		return g, nil
	}
	if g.PAliqCBS == nil || g.PAliqIBSUF == nil || g.PAliqIBSMun == nil {
		return nil, sistema("NullPointerException: alíquota nula na compra governamental")
	}
	soma := g.PAliqCBS.Somar(*g.PAliqIBSUF).Somar(*g.PAliqIBSMun)
	zero := decimal.Decimal{}
	ente := *c.p.tpEnte
	if ente.EhUniao() {
		return comAliquotas(soma, zero, zero, vBC)
	}
	cbsFinal := decimal.AliquotaPublicada(g.PAliqCBS.Subtrair(g.PAliqCBS.Multiplicar(decimal.PercentualParaFracao(pTransf))))
	recebedor := soma.Subtrair(cbsFinal)
	switch {
	case ente.EhEstado():
		return comAliquotas(cbsFinal, recebedor, zero, vBC)
	case ente.EhMunicipio():
		return comAliquotas(cbsFinal, zero, recebedor, vBC)
	}
	return comAliquotas(cbsFinal, zero, zero, vBC)
}

func comAliquotas(pCBS, pUF, pMun decimal.Decimal, vBC *decimal.Decimal) (*compraGov, *erro.Erro) {
	if vBC == nil {
		return nil, sistema("NullPointerException: vBC nulo na compra governamental")
	}
	valor := func(a decimal.Decimal) *decimal.Decimal {
		v := decimal.ValorFiscal(vBC.Multiplicar(decimal.PercentualParaFracao(a)))
		return &v
	}
	return &compraGov{PAliqCBS: &pCBS, VTribCBS: valor(pCBS), PAliqIBSUF: &pUF, VTribIBSUF: valor(pUF),
		PAliqIBSMun: &pMun, VTribIBSMun: valor(pMun)}, nil
}

// impactoCompraGov é o trataImpactoCompraGov.
func impactoCompraGov(s *saidaCbsIbs, efetiva, valor, vBC *decimal.Decimal) *erro.Erro {
	if s == nil {
		return nil
	}
	zero := decimal.Decimal{}
	if s.reducao == nil {
		s.reducao = &reducao{pRedAliq: &zero}
	}
	if s.regular != nil {
		s.reducao.pRedAliq, s.reducao.pAliqEfet = &zero, &zero
		s.tributoDevido = &zero
		s.regular.aliquotaEfetiva, s.regular.tributoDevido = efetiva, valor
		return nil
	}
	s.reducao.pAliqEfet = efetiva
	if s.diferimento == nil {
		s.tributoDevido = valor
		return nil
	}
	if vBC == nil || efetiva == nil {
		return sistema("NullPointerException: diferimento na compra governamental sem base ou alíquota")
	}
	bruto := decimal.ValorFiscal(vBC.Multiplicar(decimal.PercentualParaFracao(*efetiva)))
	vDif := decimal.ValorFiscal(vBC.Multiplicar(decimal.PercentualParaFracao(*efetiva)).Multiplicar(decimal.PercentualParaFracao(s.diferimento.pDif)))
	s.diferimento.vDif = vDif
	d := bruto.Subtrair(vDif)
	if d.Sinal() < 0 {
		d = zero
	}
	s.tributoDevido = &d
	return nil
}

// tributacaoRegular é o getTributacaoRegular: o builder nasce no primeiro tributo com grupo e se perde se o
// seguinte não tiver (o Java devolve null nesse caso, e o porte também).
func tributacaoRegular(cb, uf, mun *saidaCbsIbs) *pub.TributacaoRegularSaida {
	var r *pub.TributacaoRegularSaida
	passo := func(s *saidaCbsIbs, poe func(*pub.TributacaoRegularSaida, *tribRegular)) {
		if s == nil || s.regular == nil {
			r = nil
			return
		}
		if r == nil {
			r = &pub.TributacaoRegularSaida{CSTReg: s.regular.cst, CClassTribReg: s.regular.cClassTrib}
		}
		poe(r, s.regular)
	}
	passo(cb, func(r *pub.TributacaoRegularSaida, t *tribRegular) {
		r.PAliqEfetRegCBS, r.VTribRegCBS = (*decimal.Aliquota)(t.aliquotaEfetiva), (*decimal.Moeda)(t.tributoDevido)
	})
	passo(uf, func(r *pub.TributacaoRegularSaida, t *tribRegular) {
		r.PAliqEfetRegIBSUF, r.VTribRegIBSUF = (*decimal.Aliquota)(t.aliquotaEfetiva), (*decimal.Moeda)(t.tributoDevido)
	})
	passo(mun, func(r *pub.TributacaoRegularSaida, t *tribRegular) {
		r.PAliqEfetRegIBSMun, r.VTribRegIBSMun = (*decimal.Aliquota)(t.aliquotaEfetiva), (*decimal.Moeda)(t.tributoDevido)
	})
	return r
}
