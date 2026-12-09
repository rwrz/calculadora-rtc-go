// SPDX-License-Identifier: MIT
// Origem: rr src/main/java/br/gov/serpro/rtc/domain/service/calculotributo/CalculoCbsIbsService.java@1.7.3
// Origem: rr src/main/java/br/gov/serpro/rtc/domain/model/dto/AliquotaResultadoDTO.java@1.7.3

package regular

import (
	"strings"

	"github.com/rwrz/calculadora-rtc-go/decimal"
	"github.com/rwrz/calculadora-rtc-go/internal/expressao"
	"github.com/rwrz/calculadora-rtc-go/internal/tabela"
)

// Os tributos do regime regular (TributoEnum): o id é o TBTO_ID da base.
type tributo int64

const (
	cbs          tributo = 2
	ibsEstadual  tributo = 3
	ibsMunicipal tributo = 4
)

// saidaCbsIbs é o CbsIbsOutput do caminho portado.
type saidaCbsIbs struct {
	tributoCalculado decimal.Decimal
	tributoDevido    decimal.Decimal
	aliquota         *decimal.Decimal // em pontos percentuais
	baseCalculo      decimal.Decimal
	quantidade       decimal.Decimal
}

// entradaCbsIbs são os argumentos de calcularCbsIbs.
type entradaCbsIbs struct {
	tributo          tributo
	uf, municipio    *int64
	item             item
	idTratamento     int64
	idClassificacao  int64
	impostoSeletivo  decimal.Decimal // impostoSeletivoCalculado
	pRedutorCompraGv decimal.Decimal
	em               tabela.Data
}

// calcularCbsIbs é o CalculoCbsIbsService.calcularCbsIbs. Devolve nil quando a situação tributária não tem o
// grupo gIBSCBS.
func calcularCbsIbs(b Base, e entradaCbsIbs) (*saidaCbsIbs, error) {
	tt, ok := b.TratamentoTributario(e.idTratamento)
	if !ok {
		return nil, naoPortado("tratamento tributário %d inexistente", e.idTratamento)
	}
	ct, ok := b.Classificacao(e.idClassificacao)
	if !ok {
		return nil, naoPortado("classificação %d inexistente", e.idClassificacao)
	}
	situacaoDaClassificacao, ok := b.Situacao(ct.SitrId)
	if !ok {
		return nil, naoPortado("situação %d inexistente", ct.SitrId)
	}
	st, ok := b.SituacaoPorCodigo(e.item.cst, int64(e.tributo), e.em)
	if !ok {
		return nil, naoPortado("CST %s sem situação para o tributo %d", e.item.cst, e.tributo)
	}
	if tt.InPossuiAjuste != 0 {
		return nil, naoPortado("tratamento com ajuste (ErroFaltaImplementacao)")
	}
	if tt.InPossuiMonofasia != 0 {
		return nil, naoPortado("monofasia")
	}
	if !vazia(tt.ExpressaoPercentualDiferimento) && !vazia(tt.ExpressaoValorDiferimento) {
		return nil, naoPortado("diferimento")
	}
	if ct.IndGmonopadrao != 0 || ct.IndGmonoreten != 0 || ct.IndGmonoret != 0 || ct.IndGmonodif != 0 {
		return nil, naoPortado("grupo de monofasia")
	}

	var percentualReducao *decimal.Decimal
	if tt.InPossuiPercentualReducao != 0 {
		ps := b.PercentuaisReducao(ct.Id, int64(e.tributo), e.em)
		if len(ps) != 1 {
			return nil, naoPortado("%d percentuais de redução", len(ps))
		}
		f := decimal.PercentualParaFracao(ps[0])
		percentualReducao = &f
	}

	tipoAliquota := ct.TipoAliquota
	if ct.Cd == "510001" {
		tipoAliquota = "Padrão"
	}
	if tipoAliquota != "Padrão" {
		return nil, naoPortado("tipo de alíquota %q", tipoAliquota)
	}
	valorAliquota, err := aliquotaPadrao(b, e)
	if err != nil {
		return nil, err
	}

	// A alíquota informada não existe na F1: a expressão da alíquota sempre é avaliada.
	if vazia(tt.ExpressaoAliquota) {
		return nil, naoPortado("tratamento sem expressão de alíquota")
	}
	q := e.item.quantidade
	aliquota, err := avaliar(*tt.ExpressaoAliquota, variaveis(
		variavel{expressao.Aliquota, &valorAliquota},
		variavel{expressao.Quantidade, &q},
		variavel{expressao.PercentualReducao, percentualReducao},
		variavel{expressao.AliquotaPadraoOuReferencia, nil},
		variavel{expressao.AliquotaReferencia, nil},
		variavel{expressao.AliquotaAdValorem, nil},
		variavel{expressao.AliquotaAdRem, nil},
		variavel{expressao.Ajuste, nil},
		variavel{expressao.Redutor, nil},
		variavel{expressao.AliquotaAdRemPrincipal, nil},
		variavel{expressao.AliquotaAdRemSecundaria, nil},
		variavel{expressao.VariacaoPontoPercentual, nil},
		variavel{expressao.PercentualBiocombustivel, nil},
		variavel{expressao.PercentualDiferimento, nil},
	))
	if err != nil {
		return nil, err
	}
	// a alíquota vai ao documento com até 4 casas e é ela que segue na conta
	aliquota = publicarAliquota(aliquota)

	var aliquotaEfetiva *decimal.Decimal
	if !vazia(tt.ExpressaoAliquotaEfetiva) {
		pRed := e.pRedutorCompraGv
		v, err := avaliar(*tt.ExpressaoAliquotaEfetiva, variaveis(
			variavel{expressao.Quantidade, &q},
			variavel{expressao.Aliquota, &aliquota},
			variavel{expressao.PercentualReducao, percentualReducao},
			variavel{expressao.PercentualReducaoCompraGov, &pRed},
			variavel{expressao.AliquotaPadraoOuReferencia, nil},
			variavel{expressao.AliquotaReferencia, nil},
			variavel{expressao.AliquotaAdValorem, nil},
			variavel{expressao.AliquotaAdRem, nil},
			variavel{expressao.Ajuste, nil},
			variavel{expressao.Redutor, nil},
			variavel{expressao.AliquotaAdRemPrincipal, nil},
			variavel{expressao.AliquotaAdRemSecundaria, nil},
			variavel{expressao.VariacaoPontoPercentual, nil},
			variavel{expressao.PercentualBiocombustivel, nil},
			variavel{expressao.PercentualDiferimento, nil},
		))
		if err != nil {
			return nil, err
		}
		v = publicarAliquota(v)
		aliquotaEfetiva = &v
	}

	baseInformada := e.item.baseCalculo
	is := e.impostoSeletivo
	comuns := []variavel{
		{expressao.PercentualReducao, percentualReducao},
		{expressao.AliquotaPadraoOuReferencia, nil},
		{expressao.AliquotaReferencia, nil},
		{expressao.AliquotaAdValorem, nil},
		{expressao.AliquotaAdRem, nil},
		{expressao.Ajuste, nil},
		{expressao.Redutor, nil},
		{expressao.AliquotaAdRemPrincipal, nil},
		{expressao.AliquotaAdRemSecundaria, nil},
		{expressao.VariacaoPontoPercentual, nil},
		{expressao.PercentualBiocombustivel, nil},
		{expressao.PercentualDiferimento, nil},
	}
	vars2 := append([]variavel{
		{expressao.Quantidade, &q},
		{expressao.Aliquota, &aliquota},
		{expressao.AliquotaEfetiva, aliquotaEfetiva},
		{expressao.ImpostoSeletivoInformado, nil},
		{expressao.BaseCalculoInformada, &baseInformada},
		{expressao.ImpostoSeletivoCalculado, &is},
	}, comuns...)
	base, err := avaliar(tt.ExpressaoBaseCalculo, variaveis(vars2...))
	if err != nil {
		return nil, err
	}
	// a base é arredondada a 2 casas antes de multiplicar
	base = decimal.ValorFiscal(base)
	if base.Sinal() < 0 {
		base = decimal.Decimal{}
	}

	vars3 := append([]variavel{
		{expressao.Quantidade, &q},
		{expressao.BaseCalculo, &base},
		{expressao.Aliquota, &aliquota},
		{expressao.AliquotaEfetiva, aliquotaEfetiva},
		{expressao.BaseCalculoInformada, &baseInformada},
		{expressao.ImpostoSeletivoInformado, nil},
		{expressao.ImpostoSeletivoCalculado, &is},
	}, comuns...)
	exato, err := avaliar(tt.ExpressaoTributoCalculado, variaveis(vars3...))
	if err != nil {
		return nil, err
	}
	calculado := decimal.ValorFiscal(exato)

	var devido *decimal.Decimal
	if strings.TrimSpace(tt.ExpressaoTributoDevido) != "" {
		vars4 := append([]variavel{{expressao.TributoCalculado, &calculado}}, vars3...)
		v, err := avaliar(tt.ExpressaoTributoDevido, variaveis(vars4...))
		if err != nil {
			return nil, err
		}
		v = decimal.ValorFiscal(v)
		devido = &v
	}

	if st.IndGibscbs == 0 {
		return nil, nil
	}
	if situacaoDaClassificacao.IndGred != 0 {
		return nil, naoPortado("grupo de redução (gRed)")
	}
	if devido == nil {
		return nil, naoPortado("tratamento sem expressão de tributo devido")
	}
	publicada := aliquota.MoverVirgula(2)
	return &saidaCbsIbs{
		tributoCalculado: calculado,
		tributoDevido:    *devido,
		aliquota:         &publicada,
		baseCalculo:      base,
		quantidade:       q,
	}, nil
}

// aliquotaPadrao é o buscarAliquotaPadrao: a referência vigente do tributo, como fração. Com alíquota padrão
// cadastrada (acréscimo, decréscimo ou substituição) o caminho ainda não está portado.
func aliquotaPadrao(b Base, e entradaCbsIbs) (decimal.Decimal, error) {
	as := b.AliquotasPadrao(int64(e.tributo), e.uf, e.municipio, e.em)
	if len(as) != 1 {
		return decimal.Decimal{}, naoPortado("%d alíquotas de referência para o tributo %d", len(as), e.tributo)
	}
	if as[0].Padrao != nil {
		return decimal.Decimal{}, naoPortado("alíquota padrão cadastrada")
	}
	ref := as[0].Referencia.Valor
	if ref.Sinal() < 0 {
		return decimal.Decimal{}, naoPortado("alíquota de referência negativa")
	}
	return decimal.PercentualParaFracao(ref), nil
}

// publicarAliquota leva a fração a pontos percentuais, arredonda a 4 casas e volta a fração.
func publicarAliquota(fracao decimal.Decimal) decimal.Decimal {
	return decimal.PercentualParaFracao(decimal.AliquotaPublicada(decimal.FracaoParaPercentual(fracao)))
}

// vazia é o isBlank do commons-lang.
func vazia(s *string) bool { return s == nil || strings.TrimSpace(*s) == "" }
