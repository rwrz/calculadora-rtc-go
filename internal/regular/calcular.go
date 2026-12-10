// SPDX-License-Identifier: MIT
// Origem: rr src/main/java/br/gov/serpro/rtc/domain/service/CalculadoraService.java@1.7.3
// Origem: rr src/main/java/br/gov/serpro/rtc/domain/service/MunicipioService.java@1.7.3
// Origem: rr src/main/java/br/gov/serpro/rtc/domain/service/UfService.java@1.7.3
// Origem: rr src/main/java/br/gov/serpro/rtc/domain/service/TipoDfeService.java@1.7.3
// Origem: rr src/main/java/br/gov/serpro/rtc/domain/service/AvisoDadosSimuladosService.java@1.7.3
// Origem: rr src/main/java/br/gov/serpro/rtc/api/model/input/OperacaoInput.java@1.7.3
// Origem: rr src/main/java/br/gov/serpro/rtc/api/model/roc/ValoresTotaisDomain.java@1.7.3
// Origem: rr src/main/java/br/gov/serpro/rtc/api/model/roc/TributosTotaisDomain.java@1.7.3
// Origem: rr src/main/java/br/gov/serpro/rtc/api/model/roc/ImpostoSeletivoTotalDomain.java@1.7.3
// Origem: rr src/main/java/br/gov/serpro/rtc/api/model/roc/IBSCBSTotalDomain.java@1.7.3
// Origem: rr src/main/java/br/gov/serpro/rtc/api/model/roc/IBSTotalDomain.java@1.7.3
// Origem: rr src/main/java/br/gov/serpro/rtc/api/model/roc/reduce/IBSUFTotalAccumulator.java@1.7.3
// Origem: rr src/main/java/br/gov/serpro/rtc/api/model/roc/reduce/IBSMunTotalAccumulator.java@1.7.3
// Origem: rr src/main/java/br/gov/serpro/rtc/api/model/roc/reduce/CBSTotalAccumulator.java@1.7.3

package regular

import (
	"errors"
	"sort"
	"strconv"
	"strings"

	"github.com/rwrz/calculadora-rtc-go/decimal"
	"github.com/rwrz/calculadora-rtc-go/erro"
	"github.com/rwrz/calculadora-rtc-go/internal/tabela"
	pub "github.com/rwrz/calculadora-rtc-go/regular"
)

// errItemNulo é o NullPointerException do getDetalhesImposto com "itens":[null].
var errItemNulo = errors.New(`Cannot invoke "br.gov.serpro.rtc.api.model.input.ItemOperacaoInput.getNumero()" because "item" is null`)

// Calcular é o POST /calculadora/regime-geral: o @Valid, o CalculadoraService.calcularTributos e o aviso do
// cabeçalho x-warning-dados-simulados (zero ou um aviso).
//
// Os itens rodam em ordem; no Java rodam em paralelo e, com mais de um item com erro, o erro devolvido depende da
// corrida (§1.13). Aqui é sempre o do primeiro item na ordem da entrada.
func Calcular(b Base, op pub.Operacao) (pub.ROC, []pub.Aviso, *erro.Erro) {
	if err := Validar(op); err != nil {
		return pub.ROC{}, nil, err
	}
	uf := ""
	if op.UF != nil {
		uf = *op.UF
	} else {
		sigla, ok := b.Municipio(*op.Municipio)
		if !ok {
			return pub.ROC{}, nil, municipioNaoEncontrado(*op.Municipio)
		}
		uf = sigla
	}
	if !b.ExisteUf(uf) {
		return pub.ROC{}, nil, falha(erro.UFNaoEncontrada, "UF de sigla %s não encontrada", uf)
	}
	if err := validarMunicipio(b, *op.Municipio, uf); err != nil {
		return pub.ROC{}, nil, err
	}
	em, err := fatoGeradorAplicavel(op)
	if err != nil {
		return pub.ROC{}, nil, err
	}
	tipoDfe, err := buscarTipoDfe(b, op.TpDoc, em)
	if err != nil {
		return pub.ROC{}, nil, err
	}

	p := &processador{b: b, em: em, ano: ano(em), tpDoc: op.TpDoc, tipoDfe: tipoDfe, uf: uf, municipio: *op.Municipio}
	if op.GCompraGov != nil {
		p.tpEnte = op.GCompraGov.TpEnteGov
	}
	objetos := make([]pub.Objeto, 0, len(op.Itens))
	for _, entrada := range op.Itens {
		if entrada.Nulo() {
			return pub.ROC{}, nil, erro.Sistema(errItemNulo)
		}
		trib, err := p.processarItem(novoItem(entrada))
		if err != nil {
			return pub.ROC{}, nil, err
		}
		n := *entrada.Numero
		objetos = append(objetos, pub.Objeto{NObj: &n, TribCalc: trib, CalculoSimulado: entrada.AliquotasNominais != nil})
	}
	sort.SliceStable(objetos, func(i, j int) bool { return *objetos[i].NObj < *objetos[j].NObj }) // Stream.sorted: estável

	roc := pub.ROC{Objetos: objetos, Total: totalizar(objetos)}
	if op.GCompraGov != nil {
		pRedutor, err := p.valorRedutor()
		if err != nil {
			return pub.ROC{}, nil, err
		}
		roc.Oper = &pub.OperacaoConsumo{GCompraGov: &pub.CompraGovernamentalSaida{
			TpEnteGov: op.GCompraGov.TpEnteGov, PRedutor: decimal.Aliquota(pRedutor), TpOperGov: op.GCompraGov.TpOperGov,
		}}
	}
	return roc, avisos(op, em), nil
}

func municipioNaoEncontrado(codigo int64) *erro.Erro {
	return falha(erro.MunicipioNaoEncontrado, "Município de código %d não encontrado", codigo)
}

// validarMunicipio é o MunicipioRepository.validarMunicipio: o JOIN com a UF é interno e a sigla se compara com LOWER.
func validarMunicipio(b Base, codigo int64, uf string) *erro.Erro {
	sigla, ok := b.Municipio(codigo)
	if !ok {
		return municipioNaoEncontrado(codigo)
	}
	if strings.ToLower(sigla) != strings.ToLower(uf) {
		return falha(erro.MunicipioNaoPertenceUF, "Município de código %d não pertence à UF de sigla %s", codigo, uf)
	}
	return nil
}

// fatoGeradorAplicavel é o OperacaoInput.getFatoGeradorAplicavel: dhFatoGerador, senão dataHoraEmissao.
func fatoGeradorAplicavel(op pub.Operacao) (tabela.Data, *erro.Erro) {
	switch {
	case op.DhFatoGerador != nil && !op.DhFatoGerador.Zero():
		return tabela.Data(op.DhFatoGerador.Data()), nil
	case op.DataHoraEmissao != nil && !op.DataHoraEmissao.Zero():
		return tabela.Data(op.DataHoraEmissao.Data()), nil
	}
	return "", falha(erro.DataFatoGeradorNaoInformada, "A data do fato gerador não foi informada.")
}

// ano é o getYear da data ISO (AAAA-MM-DD; a DataHora já conferiu os quatro dígitos).
func ano(em tabela.Data) int {
	n, _ := strconv.Atoi(string(em)[:4])
	return n
}

// buscarTipoDfe é o TipoDfeService.buscarPorTipo.
func buscarTipoDfe(b Base, tpDoc *int64, em tabela.Data) (*tabela.TipoDfe, *erro.Erro) {
	if tpDoc == nil {
		return nil, nil
	}
	t, ok, err := unico(b.TiposDfe(*tpDoc, em), "TipoDfeRepository.buscarPorTipo")
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, falha(erro.TipoDocumentoNaoEncontrado,
			"Tipo de documento fiscal (tpDoc) de código %d não encontrado ou fora de vigência na data %s", *tpDoc, em)
	}
	if t.BPossuiTratamentoCalculadora == 0 {
		return nil, falha(erro.TipoDfeNaoTratado,
			"Tipo de documento fiscal (tpDoc) de código %d (%s) não possui tratamento implementado na calculadora", t.Tipo, t.Sigla)
	}
	return &t, nil
}

// avisos é o AvisoDadosSimuladosService.getWarningDadosSimulados. Depois de 31/12/2026 é sempre o 6 (cálculos
// simulados); antes, o 5 (alíquotas fictícias) quando algum item tem CST 010, 220 ou 221 a partir de 01/01/2026, e
// nenhum no resto. Os avisos 1 a 4 do Java só seriam alcançados com data a partir de 01/01/2027, que já saiu no 6:
// nunca aparecem (e a detecção de compras governamentais é um TODO no Java).
func avisos(op pub.Operacao, em tabela.Data) []pub.Aviso {
	if em > "2026-12-31" {
		return []pub.Aviso{pub.AvisoCalculosSimulados}
	}
	if em < "2026-01-01" {
		return nil
	}
	for _, it := range op.Itens {
		switch *it.CST {
		case "010", "220", "221":
			return []pub.Aviso{pub.AvisoAliquotasFicticias}
		}
	}
	return nil
}

func somar(total *decimal.Decimal, x *decimal.Moeda) {
	if x != nil {
		*total = total.Somar(decimal.Decimal(*x))
	}
}

func valorDif(g *pub.Diferimento) *decimal.Moeda {
	if g == nil {
		return nil
	}
	return &g.VDif
}

// totalizar é o ValoresTotaisDomain.create: soma dos valores publicados, sem novo arredondamento. O ISTot só sai com
// algum IS; gIBSUF, gIBSMun, gCBS e gMono saem mesmo zerados (o leiaute exige). Devolução de tributos, crédito
// presumido, monofasia e estorno de crédito não são calculados no regime geral: os totais deles ficam zero.
func totalizar(objetos []pub.Objeto) *pub.ValoresTotais {
	tot := &pub.TributosTotais{}
	var vIS decimal.Decimal
	temIS := false
	for _, o := range objetos {
		if o.TribCalc != nil && o.TribCalc.IS != nil {
			temIS = true
			somar(&vIS, o.TribCalc.IS.VIS)
		}
	}
	if temIS {
		tot.ISTot = &pub.ImpostoSeletivoTotal{VIS: decimal.Moeda(vIS)}
	}
	if len(objetos) == 0 {
		return &pub.ValoresTotais{TribCalc: tot}
	}
	var vBC, vIBS, ufDif, ufValor, munDif, munValor, cbsDif, cbsValor decimal.Decimal
	for _, o := range objetos {
		g := o.TribCalc.IBSCBS.GIBSCBS // todo objeto tem tribCalc e IBSCBS
		if g == nil {
			continue
		}
		somar(&vBC, g.VBC)
		somar(&vIBS, g.VIBS)
		if g.GIBSUF != nil {
			somar(&ufDif, valorDif(g.GIBSUF.GDif))
			somar(&ufValor, g.GIBSUF.VIBSUF)
		}
		if g.GIBSMun != nil {
			somar(&munDif, valorDif(g.GIBSMun.GDif))
			somar(&munValor, g.GIBSMun.VIBSMun)
		}
		if g.GCBS != nil {
			somar(&cbsDif, valorDif(g.GCBS.GDif))
			somar(&cbsValor, g.GCBS.VCBS)
		}
	}
	zero := decimal.Moeda{}
	vBCm, vIBSm := decimal.Moeda(vBC), decimal.Moeda(vIBS)
	tot.IBSCBSTot = &pub.IBSCBSTotal{
		VBCIBSCBS: &vBCm,
		GIBS: &pub.IBSTotal{
			GIBSUF:           &pub.IBSUFTotal{VDif: decimal.Moeda(ufDif), VIBSUF: decimal.Moeda(ufValor)},
			GIBSMun:          &pub.IBSMunTotal{VDif: decimal.Moeda(munDif), VIBSMun: decimal.Moeda(munValor)},
			VIBS:             &vIBSm,
			VCredPres:        &zero,
			VCredPresCondSus: &zero,
		},
		GCBS:  &pub.CBSTotal{VDif: decimal.Moeda(cbsDif), VCBS: decimal.Moeda(cbsValor)},
		GMono: &pub.MonofasiaTotal{},
	}
	return &pub.ValoresTotais{TribCalc: tot}
}
