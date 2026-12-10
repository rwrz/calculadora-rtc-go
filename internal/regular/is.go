// SPDX-License-Identifier: MIT
// Origem: rr src/main/java/br/gov/serpro/rtc/domain/service/calculotributo/CalculoImpostoSeletivoService.java@1.7.3
// Origem: rr src/main/java/br/gov/serpro/rtc/api/model/roc/ImpostoSeletivoDomain.java@1.7.3

package regular

import (
	"github.com/rwrz/calculadora-rtc-go/decimal"
	"github.com/rwrz/calculadora-rtc-go/erro"
	"github.com/rwrz/calculadora-rtc-go/internal/expressao"
	pub "github.com/rwrz/calculadora-rtc-go/regular"
)

// saidaIS é o ImpostoSeletivoDomain antes de ir ao JSON.
type saidaIS struct {
	cst, cClassTrib string
	quantidade      *decimal.Decimal
	unidade         *string
	vIS             *decimal.Decimal
	pIS             *decimal.Decimal // pontos percentuais
	adRem           *decimal.Decimal
	vBCIS           decimal.Decimal
	memoria         *string
}

// valorIS é o getValorImpostoSeletivo: vIS ou ZERO.
func (s *saidaIS) valorIS() decimal.Decimal {
	if s.vIS == nil {
		return decimal.Decimal{}
	}
	return *s.vIS
}

// calcularIS é o CalculoImpostoSeletivoService.calcularImpostoSeletivo.
func calcularIS(b Base, it item, trat *tratamentoDTO, a *aliquotaIS) (*saidaIS, *erro.Erro) {
	tt, ok := b.TratamentoTributario(trat.idTratamento)
	if !ok {
		return nil, falha(erro.TratamentoTributarioNaoEncontrado, "Tratamento tributário com id %d não encontrado", trat.idTratamento)
	}
	is := it.is
	baseInformada := is.baseCalculo
	q := is.quantidade
	informado := is.valorInformado()
	calculadoAntes := decimal.Decimal{}

	var adValorem, adRem *decimal.Decimal
	if a.adValorem != nil {
		v := decimal.PercentualParaFracao(decimal.AliquotaPublicada(*a.adValorem))
		adValorem = &v
	}
	if a.adRem != nil {
		v := decimal.AliquotaPublicada(*a.adRem)
		adRem = &v
	}
	vars := []variavel{
		{expressao.Quantidade, q}, {expressao.Aliquota, nil}, {expressao.AliquotaEfetiva, nil},
		{expressao.BaseCalculoInformada, baseInformada}, {expressao.ImpostoSeletivoInformado, &informado},
		{expressao.ImpostoSeletivoCalculado, &calculadoAntes}, {expressao.PercentualReducao, nil},
		{expressao.AliquotaPadraoOuReferencia, nil}, {expressao.AliquotaReferencia, nil},
		{expressao.AliquotaAdValorem, adValorem}, {expressao.AliquotaAdRem, adRem},
		{expressao.Ajuste, nil}, {expressao.Redutor, nil},
	}
	base, err := avaliar(tt.ExpressaoBaseCalculo, variaveis(vars...))
	if err != nil {
		return nil, err
	}
	base = decimal.ValorFiscal(base)
	vars3 := append([]variavel{{expressao.BaseCalculo, &base}}, vars...)
	calc, err := avaliar(tt.ExpressaoTributoCalculado, variaveis(vars3...))
	if err != nil {
		return nil, err
	}
	calc = decimal.ValorFiscal(calc)
	s := &saidaIS{cst: is.cst, cClassTrib: is.cClassTrib, quantidade: q, unidade: is.unidade, adRem: adRem, vBCIS: base}
	if !vazia(&tt.ExpressaoTributoDevido) {
		v, err := avaliar(tt.ExpressaoTributoDevido, variaveis(append([]variavel{{expressao.TributoCalculado, &calc}}, vars3...)...))
		if err != nil {
			return nil, err
		}
		v = decimal.ValorFiscal(v)
		s.vIS = &v
	}
	if adValorem != nil {
		v := decimal.FracaoParaPercentual(*adValorem)
		s.pIS = &v
	}
	return s, nil
}

// publicar é o ImpostoSeletivoDomain na ordem do JSON.
func (s *saidaIS) publicar() *pub.ImpostoSeletivoSaida {
	vbc := decimal.Moeda(s.vBCIS)
	return &pub.ImpostoSeletivoSaida{
		CSTIS: s.cst, CClassTribIS: s.cClassTrib, VBCIS: &vbc,
		PIS: (*decimal.Aliquota)(s.pIS), PISEspec: (*decimal.Aliquota)(s.adRem), AdRemIS: (*decimal.Aliquota)(s.adRem),
		UTrib: s.unidade, QTrib: (*decimal.Quantidade)(s.quantidade), VIS: (*decimal.Moeda)(s.vIS),
		MemoriaCalculo: s.memoria,
	}
}
