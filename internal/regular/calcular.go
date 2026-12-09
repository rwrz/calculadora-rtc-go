// SPDX-License-Identifier: MIT
// Origem: rr src/main/java/br/gov/serpro/rtc/domain/service/CalculadoraService.java@1.7.3
// Origem: rr src/main/java/br/gov/serpro/rtc/domain/service/ProcessamentoItemService.java@1.7.3
// Origem: rr src/main/java/br/gov/serpro/rtc/domain/service/calculotributo/CalculoTributoService.java@1.7.3
// Origem: rr src/main/java/br/gov/serpro/rtc/domain/service/UfService.java@1.7.3
// Origem: rr src/main/java/br/gov/serpro/rtc/domain/service/TransferenciaCBSService.java@1.7.3

package regular

import (
	"sort"

	"github.com/rwrz/calculadora-rtc-go/decimal"
	"github.com/rwrz/calculadora-rtc-go/internal/tabela"
	pub "github.com/rwrz/calculadora-rtc-go/regular"
)

// item é o ItemOperacaoInput depois da borda: sem ponteiro.
type item struct {
	numero      int64
	cst         string
	cClassTrib  string
	baseCalculo decimal.Decimal
	quantidade  decimal.Decimal
	unidade     string
}

// Calcular é o CalculadoraService.calcularTributos no caminho do T1. Não valida a entrada (F3): o que faltar ou
// sair do caminho dá ErrNaoPortado.
func Calcular(b Base, op pub.Operacao) (pub.ROC, error) {
	if op.DhFatoGerador == nil || op.DhFatoGerador.Zero() {
		return pub.ROC{}, naoPortado("sem dhFatoGerador")
	}
	if op.UF == nil || op.Municipio == nil {
		return pub.ROC{}, naoPortado("sem UF ou município")
	}
	em := tabela.Data(op.DhFatoGerador.Data())
	uf, ok := b.UfPorSigla(*op.UF)
	if !ok {
		return pub.ROC{}, naoPortado("UF %q inexistente", *op.UF)
	}
	if len(op.Itens) == 0 {
		return pub.ROC{}, naoPortado("sem itens")
	}
	objetos := make([]pub.Objeto, 0, len(op.Itens))
	for _, entrada := range op.Itens {
		it, err := converterItem(entrada)
		if err != nil {
			return pub.ROC{}, err
		}
		ibscbs, err := processarItem(b, it, uf, *op.Municipio, em)
		if err != nil {
			return pub.ROC{}, err
		}
		n := it.numero
		objetos = append(objetos, pub.Objeto{NObj: &n, TribCalc: &pub.Tributos{IBSCBS: ibscbs}})
	}
	sort.SliceStable(objetos, func(i, j int) bool { return *objetos[i].NObj < *objetos[j].NObj })
	return pub.ROC{Objetos: objetos, Total: totalizar(objetos)}, nil
}

func converterItem(e pub.Item) (item, error) {
	if e.Numero == nil || e.CST == nil || e.CClassTrib == nil || e.BaseCalculo == nil {
		return item{}, naoPortado("item sem numero, cst, cClassTrib ou baseCalculo")
	}
	it := item{numero: *e.Numero, cst: *e.CST, cClassTrib: *e.CClassTrib, baseCalculo: *e.BaseCalculo,
		quantidade: decimal.DeInt(1), unidade: "UN"}
	if e.Quantidade != nil {
		it.quantidade = *e.Quantidade
	}
	if e.Unidade != nil {
		it.unidade = *e.Unidade
	}
	return it, nil
}

// processarItem é o ProcessamentoItemService.processarItem mais o CalculoTributoService.calcular, sem as
// validações (F3), sem IS e sem compra governamental.
func processarItem(b Base, it item, uf, municipio int64, em tabela.Data) (*pub.IBSCBS, error) {
	cs := b.ClassificacoesCbsIbs(it.cClassTrib, int64(cbs), em)
	if len(cs) != 1 {
		return nil, naoPortado("%d classificações %s", len(cs), it.cClassTrib)
	}
	ct := cs[0]
	sit, ok := b.Situacao(ct.SitrId)
	if !ok || sit.Cd != it.cst {
		return nil, naoPortado("CST %s não é o da classificação %s", it.cst, it.cClassTrib)
	}
	trs := b.TratamentosDaClassificacao(ct.Id, em)
	if len(trs) != 1 {
		return nil, naoPortado("%d tratamentos da classificação %s", len(trs), it.cClassTrib)
	}
	tr := trs[0]
	tt, ok := b.TratamentoTributario(tr.TrtrId)
	if !ok {
		return nil, naoPortado("tratamento %d inexistente", tr.TrtrId)
	}
	if tt.InExigeGrupoDesoneracao != 0 {
		return nil, naoPortado("tributação regular (desoneração)")
	}

	saidas := map[tributo]*saidaCbsIbs{}
	for _, t := range []struct {
		tributo       tributo
		uf, municipio *int64
	}{{cbs, nil, nil}, {ibsEstadual, &uf, nil}, {ibsMunicipal, nil, &municipio}} {
		s, err := calcularCbsIbs(b, entradaCbsIbs{
			tributo: t.tributo, uf: t.uf, municipio: t.municipio, item: it,
			idTratamento: tr.TrtrId, idClassificacao: ct.Id, em: em,
		})
		if err != nil {
			return nil, err
		}
		saidas[t.tributo] = s
	}

	memoria := pub.MemoriaCalculo{}
	for _, m := range []struct {
		tributo tributo
		destino **string
	}{{cbs, &memoria.CBS}, {ibsEstadual, &memoria.IBSUF}, {ibsMunicipal, &memoria.IBSMun}} {
		texto, err := memoriaCbsIbs(b, ct.Id, tr.TrtrId, saidas[m.tributo], it, em)
		if err != nil {
			return nil, err
		}
		*m.destino = &texto
	}

	grupo, err := grupoIBSCBS(b, saidas[cbs], saidas[ibsEstadual], saidas[ibsMunicipal], em)
	if err != nil {
		return nil, err
	}
	return &pub.IBSCBS{CST: it.cst, CClassTrib: it.cClassTrib, GIBSCBS: grupo, MemoriaCalculo: &memoria}, nil
}

// grupoIBSCBS é o getGIBSCBS sem compra governamental nem tributação regular.
func grupoIBSCBS(b Base, c, uf, mun *saidaCbsIbs, em tabela.Data) (*pub.GrupoIBSCBS, error) {
	if c == nil && uf == nil && mun == nil {
		return nil, nil
	}
	var vBC *decimal.Decimal
	for _, s := range []*saidaCbsIbs{c, uf, mun} {
		if vBC == nil && s != nil {
			v := s.baseCalculo
			vBC = &v
		}
	}
	// getPercentualTransferencia: chamado sempre; sem linha vigente o Java falha.
	if ps := b.PercentuaisTransferenciaCbs(em); len(ps) != 1 {
		return nil, naoPortado("%d percentuais de transferência da CBS", len(ps))
	}
	g := &pub.GrupoIBSCBS{VBC: (*decimal.Moeda)(vBC)}
	vIBS := decimal.Decimal{}
	if uf != nil {
		g.GIBSUF = &pub.IBSUF{PIBSUF: aliquotaDe(uf), VIBSUF: decimal.Moeda(uf.tributoDevido)}
		vIBS = vIBS.Somar(uf.tributoDevido)
	}
	if mun != nil {
		g.GIBSMun = &pub.IBSMun{PIBSMun: aliquotaDe(mun), VIBSMun: decimal.Moeda(mun.tributoDevido)}
		vIBS = vIBS.Somar(mun.tributoDevido)
	}
	g.VIBS = (*decimal.Moeda)(&vIBS)
	if c != nil {
		g.GCBS = &pub.CBS{PCBS: aliquotaDe(c), VCBS: decimal.Moeda(c.tributoDevido)}
	}
	return g, nil
}

func aliquotaDe(s *saidaCbsIbs) decimal.Aliquota {
	if s.aliquota == nil {
		return decimal.Aliquota{}
	}
	return decimal.Aliquota(*s.aliquota)
}

// totalizar é o ValoresTotaisDomain.create no caminho do T1: soma dos valores publicados, sem novo
// arredondamento; os grupos de IBS, CBS e monofasia saem mesmo zerados (o leiaute exige).
func totalizar(objetos []pub.Objeto) *pub.ValoresTotais {
	if len(objetos) == 0 {
		return &pub.ValoresTotais{TribCalc: &pub.TributosTotais{}}
	}
	var vBC, vIBS, vIBSUF, vIBSMun, vCBS decimal.Decimal
	for _, o := range objetos {
		g := grupoDe(o)
		if g == nil {
			continue
		}
		if g.VBC != nil {
			vBC = vBC.Somar(decimal.Decimal(*g.VBC))
		}
		if g.VIBS != nil {
			vIBS = vIBS.Somar(decimal.Decimal(*g.VIBS))
		}
		if g.GIBSUF != nil {
			vIBSUF = vIBSUF.Somar(decimal.Decimal(g.GIBSUF.VIBSUF))
		}
		if g.GIBSMun != nil {
			vIBSMun = vIBSMun.Somar(decimal.Decimal(g.GIBSMun.VIBSMun))
		}
		if g.GCBS != nil {
			vCBS = vCBS.Somar(decimal.Decimal(g.GCBS.VCBS))
		}
	}
	zero := decimal.Moeda{}
	return &pub.ValoresTotais{TribCalc: &pub.TributosTotais{IBSCBSTot: &pub.IBSCBSTotal{
		VBCIBSCBS: (*decimal.Moeda)(&vBC),
		GIBS: &pub.IBSTotal{
			GIBSUF:           &pub.IBSUFTotal{VIBSUF: decimal.Moeda(vIBSUF)},
			GIBSMun:          &pub.IBSMunTotal{VIBSMun: decimal.Moeda(vIBSMun)},
			VIBS:             (*decimal.Moeda)(&vIBS),
			VCredPres:        &zero,
			VCredPresCondSus: &zero,
		},
		GCBS:  &pub.CBSTotal{VCBS: decimal.Moeda(vCBS)},
		GMono: &pub.MonofasiaTotal{},
	}}}
}

func grupoDe(o pub.Objeto) *pub.GrupoIBSCBS {
	if o.TribCalc == nil || o.TribCalc.IBSCBS == nil {
		return nil
	}
	return o.TribCalc.IBSCBS.GIBSCBS
}
