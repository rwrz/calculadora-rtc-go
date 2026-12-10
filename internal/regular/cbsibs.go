// SPDX-License-Identifier: MIT
// Origem: rr src/main/java/br/gov/serpro/rtc/domain/service/calculotributo/CalculoCbsIbsService.java@1.7.3
// Origem: rr src/main/java/br/gov/serpro/rtc/api/model/output/CbsIbsOutput.java@1.7.3
// Origem: rr src/main/java/br/gov/serpro/rtc/domain/model/dto/AliquotaResultadoDTO.java@1.7.3
// Origem: rr src/main/java/br/gov/serpro/rtc/domain/service/AliquotaPadraoService.java@1.7.3
// Origem: rr src/main/java/br/gov/serpro/rtc/domain/service/AliquotaReferenciaService.java@1.7.3
// Origem: rr src/main/java/br/gov/serpro/rtc/domain/service/PercentualReducaoService.java@1.7.3

package regular

import (
	"regexp"
	"strings"

	"github.com/rwrz/calculadora-rtc-go/decimal"
	"github.com/rwrz/calculadora-rtc-go/erro"
	"github.com/rwrz/calculadora-rtc-go/internal/expressao"
	"github.com/rwrz/calculadora-rtc-go/internal/tabela"
	pub "github.com/rwrz/calculadora-rtc-go/regular"
)

// Os tributos do regime regular (TributoEnum): o id é o TBTO_ID da base.
type tributo int64

const (
	cbs          tributo = 2
	ibsEstadual  tributo = 3
	ibsMunicipal tributo = 4
)

// reducao é o ReducaoAliquotaDomain enquanto o cálculo ainda mexe nele.
type reducao struct{ pRedAliq, pAliqEfet *decimal.Decimal }

// diferimento é o DiferimentoDomain.
type diferimento struct{ pDif, vDif decimal.Decimal }

// tribRegular é o TributacaoRegularOutput.
type tribRegular struct {
	cst, cClassTrib string
	aliquotaEfetiva *decimal.Decimal
	tributoDevido   *decimal.Decimal
}

// compraGovTributo é o TributacaoCompraGovernamentalDomain de um tributo só (os outros ficam nulos).
type compraGovTributo struct{ pAliq, vTrib *decimal.Decimal }

// saidaCbsIbs é o CbsIbsOutput.
type saidaCbsIbs struct {
	tributoCalculado *decimal.Decimal
	tributoDevido    *decimal.Decimal
	aliquota         *decimal.Decimal // em pontos percentuais quando a alíquota foi dividida por cem
	baseCalculo      decimal.Decimal
	reducao          *reducao
	compraGov        *compraGovTributo
	regular          *tribRegular
	diferimento      *diferimento
}

// entradaCbsIbs são os argumentos de calcularCbsIbs.
type entradaCbsIbs struct {
	tributo         tributo
	uf, municipio   *int64
	it              item
	trat            *tratamentoDTO
	isCalculado     decimal.Decimal
	temTribRegular  bool
	em              tabela.Data
	tpEnte          *pub.TipoEnteGov
	pRedutorCompraG decimal.Decimal
}

// Constantes da monofasia: o porte não as usa (toda monofasia da V0074 cai no CAL-007), mas o guarda as confere.
var usaAliquota = regexp.MustCompile(`\baliquota\b`)

// expressaoUsaAliquota é o expressaoUsaAliquota: o matches(".*\\baliquota\\b.*") do Java, que não atravessa
// quebra de linha.
func expressaoUsaAliquota(e *string) bool {
	if vazia(e) {
		return false
	}
	return !strings.ContainsAny(*e, "\n\r\u0085  ") && usaAliquota.MatchString(*e)
}

// calcularCbsIbs é o CalculoCbsIbsService.calcularCbsIbs. Devolve nil quando a situação tributária não tem o
// grupo gIBSCBS.
func calcularCbsIbs(b Base, e entradaCbsIbs) (*saidaCbsIbs, *erro.Erro) {
	idTributo := int64(e.tributo)
	tt, ok := b.TratamentoTributario(e.trat.idTratamento)
	if !ok {
		return nil, falha(erro.TratamentoTributarioNaoEncontrado, "Tratamento tributário com id %d não encontrado", e.trat.idTratamento)
	}
	ct, ok := b.Classificacao(e.trat.idClassificacao)
	if !ok {
		return nil, falha(erro.ClassificacaoTributariaNaoEncontrada, "Classificação tributária não encontrada para id %d", e.trat.idClassificacao)
	}
	stCt, ok := b.Situacao(ct.SitrId)
	if !ok {
		return nil, sistema("situação %d inexistente", ct.SitrId)
	}
	st, temSt := b.SituacaoPorCodigo(e.it.cst, idTributo, e.em)
	var cst, cClassTrib string
	if e.temTribRegular {
		cst, cClassTrib = *e.it.tribRegular.CST, *e.it.tribRegular.CClassTrib
	}
	if tt.InPossuiAjuste != 0 {
		return nil, falha(erro.FaltaImplementacao,
			"A classificação tributária %s ainda não possui tratamento tributário implementado na Calculadora. Essa funcionalidade está prevista no roadmap e será disponibilizada em versão futura.",
			ct.Cd)
	}
	// Guarda: na V0074 toda monofasia tem ajuste (CAL-007 acima), e o grupo gMono só existe em classificação com
	// tratamento de ajuste. O teste de invariante da base cobra isso; se mudar, o porte para aqui em vez de inventar.
	if tt.InPossuiMonofasia != 0 || ct.IndGmonopadrao != 0 || ct.IndGmonoreten != 0 || ct.IndGmonoret != 0 || ct.IndGmonodif != 0 {
		return nil, sistema("monofasia sem ajuste: caminho não portado (classificação %s)", ct.Cd)
	}
	possuiReducao := tt.InPossuiPercentualReducao != 0
	var pctReducao *decimal.Decimal
	if possuiReducao {
		v, ok, err := unico(b.PercentuaisReducao(ct.Id, idTributo, e.em), "PercentualReducaoRepository.buscar")
		if err != nil {
			return nil, err
		}
		if !ok {
			return nil, falha(erro.PercentualReducaoNaoEncontrado,
				"Percentual de redução não encontrado para classificação tributária com id %d e data %s", ct.Id, e.em)
		}
		f := decimal.PercentualParaFracao(v)
		pctReducao = &f
	}
	tipo := ct.TipoAliquota
	if ct.Cd == "510001" {
		tipo = "Padrão"
	}
	informada := aliquotaNominal(e.tributo, e.it.nominais)
	informadaAplicada, divididaPorCem := false, false
	var valorAliquota *decimal.Decimal
	usarInformada := func() {
		f := decimal.PercentualParaFracao(*informada)
		valorAliquota, informadaAplicada = &f, true
	}
	switch tipo {
	case "Padrão":
		if informada != nil {
			usarInformada()
		} else {
			v, err := aliquotaPadrao(b, idTributo, e.uf, e.municipio, e.em)
			if err != nil {
				return nil, err
			}
			valorAliquota = &v
		}
		divididaPorCem = true
	case "Uniforme nacional (referência)":
		if informada != nil {
			usarInformada()
		} else {
			v, ok, err := unico(b.AliquotasReferencia(idTributo, e.em), "AliquotaReferenciaRepository.buscar")
			if err != nil {
				return nil, err
			}
			if !ok {
				return nil, falha(erro.AliquotaReferenciaNaoEncontrada,
					"Alíquota de referência não encontrada para o tributo com id %d e data %s", idTributo, e.em)
			}
			f := decimal.PercentualParaFracao(v)
			valorAliquota = &f
		}
		divididaPorCem = true
	case "Uniforme setorial":
		if informada != nil {
			usarInformada()
		} else {
			v, err := aliquotaUniformeSetorial(b, e.it.nbs, idTributo, ct.Id, e.em)
			if err != nil {
				return nil, err
			}
			valorAliquota = &v
		}
		divididaPorCem = true
	case "Fixa":
		if informada != nil {
			usarInformada()
		} else {
			v, err := aliquotaPorClassificacao(b, idTributo, ct.Id, e.em)
			if err != nil {
				return nil, err
			}
			if v == nil {
				return nil, falha(erro.ErroGenericoValidacao, "Alíquota fixa não encontrada em %s", e.em)
			}
			f := decimal.PercentualParaFracao(*v)
			valorAliquota = &f
		}
		divididaPorCem = true
	case "Sem alíquota":
		if informada != nil {
			usarInformada()
			divididaPorCem = true
		} else {
			valorAliquota = &decimal.Decimal{}
		}
	case "Alíquotas Combinadas (Ad Valorem e Ad Rem)":
	default:
		return nil, falha(erro.TipoAliquotaDesconhecido, "Tipo de alíquota (%s) desconhecido para cClassTrib %s e CST %s",
			tipo, nulo(cClassTrib, e.temTribRegular), nulo(cst, e.temTribRegular))
	}

	q := e.it.quantidade
	baseInformada := e.it.baseCalculo
	var isInformado *decimal.Decimal
	if e.it.is != nil {
		v := e.it.is.valorInformado()
		isInformado = &v
	}
	isCalculado := e.isCalculado
	pRed := e.pRedutorCompraG
	// as variáveis da monofasia (ajuste, redutor, ad rem, pBio…) são sempre nulas aqui: valem ZERO
	comuns := []variavel{
		{expressao.PercentualReducao, pctReducao},
		{expressao.AliquotaPadraoOuReferencia, nil}, {expressao.AliquotaReferencia, nil},
		{expressao.AliquotaAdValorem, nil}, {expressao.AliquotaAdRem, nil},
		{expressao.Ajuste, nil}, {expressao.Redutor, nil},
	}
	monofasia := []variavel{
		{expressao.AliquotaAdRemPrincipal, nil}, {expressao.AliquotaAdRemSecundaria, nil},
		{expressao.VariacaoPontoPercentual, nil}, {expressao.PercentualBiocombustivel, nil},
		{expressao.PercentualDiferimento, nil},
	}
	junta := func(vs ...[]variavel) []variavel {
		var out []variavel
		for _, v := range vs {
			out = append(out, v...)
		}
		return out
	}

	var aliquota *decimal.Decimal
	switch {
	case informadaAplicada && !expressaoUsaAliquota(tt.ExpressaoAliquota):
		aliquota = valorAliquota
	case !vazia(tt.ExpressaoAliquota):
		v, err := avaliar(*tt.ExpressaoAliquota, variaveis(junta(
			[]variavel{{expressao.Aliquota, valorAliquota}, {expressao.Quantidade, &q}}, comuns, monofasia)...))
		if err != nil {
			return nil, err
		}
		aliquota = &v
	}
	if divididaPorCem {
		aliquota = publicarAliquota(aliquota)
	}

	var efetiva *decimal.Decimal
	if !vazia(tt.ExpressaoAliquotaEfetiva) {
		v, err := avaliar(*tt.ExpressaoAliquotaEfetiva, variaveis(junta(
			[]variavel{{expressao.Quantidade, &q}, {expressao.Aliquota, aliquota}, {expressao.PercentualReducaoCompraGov, &pRed}},
			comuns, monofasia)...))
		if err != nil {
			return nil, err
		}
		efetiva = &v
		if divididaPorCem {
			efetiva = publicarAliquota(efetiva)
		}
	}

	vars2 := junta([]variavel{
		{expressao.Quantidade, &q}, {expressao.Aliquota, aliquota}, {expressao.AliquotaEfetiva, efetiva},
		{expressao.ImpostoSeletivoInformado, isInformado}, {expressao.BaseCalculoInformada, baseInformada},
		{expressao.ImpostoSeletivoCalculado, &isCalculado},
	}, comuns, monofasia)
	base, err := avaliar(tt.ExpressaoBaseCalculo, variaveis(vars2...))
	if err != nil {
		return nil, err
	}
	base = decimal.ValorFiscal(base) // sem monofasia (guardada acima)
	if base.Sinal() < 0 {
		base = decimal.Decimal{}
	}

	vars3 := junta([]variavel{
		{expressao.Quantidade, &q}, {expressao.BaseCalculo, &base}, {expressao.Aliquota, aliquota},
		{expressao.AliquotaEfetiva, efetiva}, {expressao.BaseCalculoInformada, baseInformada},
		{expressao.ImpostoSeletivoInformado, isInformado}, {expressao.ImpostoSeletivoCalculado, &isCalculado},
	}, comuns, monofasia)
	exato, err := avaliar(tt.ExpressaoTributoCalculado, variaveis(vars3...))
	if err != nil {
		return nil, err
	}
	calculado := decimal.ValorFiscal(exato)

	var devido *decimal.Decimal
	if !vazia(&tt.ExpressaoTributoDevido) {
		v, err := avaliar(tt.ExpressaoTributoDevido, variaveis(append([]variavel{{expressao.TributoCalculado, &calculado}}, vars3...)...))
		if err != nil {
			return nil, err
		}
		v = decimal.ValorFiscal(v)
		devido = &v
	}

	var dif *diferimento
	if !vazia(tt.ExpressaoPercentualDiferimento) && !vazia(tt.ExpressaoValorDiferimento) {
		vars5 := junta([]variavel{
			{expressao.TributoCalculado, &calculado}, {expressao.Quantidade, &q}, {expressao.BaseCalculo, &base},
			{expressao.Aliquota, aliquota}, {expressao.AliquotaEfetiva, efetiva},
			{expressao.BaseCalculoInformada, baseInformada}, {expressao.ImpostoSeletivoInformado, isInformado},
			{expressao.ImpostoSeletivoCalculado, &isCalculado},
		}, comuns)
		pDif, err := avaliar(*tt.ExpressaoPercentualDiferimento, variaveis(vars5...))
		if err != nil {
			return nil, err
		}
		pDif = *publicarAliquota(&pDif)
		vars6 := junta([]variavel{
			{expressao.PercentualDiferimento, &pDif}, {expressao.TributoCalculado, &exato}, {expressao.Quantidade, &q},
			{expressao.BaseCalculo, &base}, {expressao.Aliquota, aliquota}, {expressao.AliquotaEfetiva, efetiva},
			{expressao.BaseCalculoInformada, baseInformada}, {expressao.ImpostoSeletivoInformado, isInformado},
			{expressao.ImpostoSeletivoCalculado, &isCalculado},
		}, comuns)
		vDif, err := avaliar(*tt.ExpressaoValorDiferimento, variaveis(vars6...))
		if err != nil {
			return nil, err
		}
		vDif = decimal.ValorFiscal(vDif)
		d := calculado.Subtrair(vDif)
		if d.Sinal() < 0 {
			d = decimal.Decimal{}
		}
		devido = &d
		dif = &diferimento{pDif: pDif.MoverVirgula(2), vDif: vDif}
	}

	if !temSt {
		return nil, sistema("NullPointerException: situação tributária %s sem vínculo com o tributo %d", e.it.cst, idTributo)
	}
	if st.IndGibscbs == 0 {
		return nil, nil
	}
	s := &saidaCbsIbs{baseCalculo: base, diferimento: dif}
	if stCt.IndGred != 0 && !(e.temTribRegular && e.tpEnte == nil) && pctReducao != nil && efetiva != nil {
		pr := pctReducao.MoverVirgula(2)
		pe := *efetiva
		if divididaPorCem {
			pe = pe.MoverVirgula(2)
		}
		s.reducao = &reducao{pRedAliq: &pr, pAliqEfet: &pe}
	}
	if e.tpEnte != nil {
		if efetiva == nil {
			return nil, sistema("NullPointerException: alíquota efetiva nula na compra governamental")
		}
		pa := efetiva.MoverVirgula(2)
		s.compraGov = &compraGovTributo{pAliq: &pa, vTrib: devido}
	}
	if e.temTribRegular {
		red := decimal.Decimal{}
		if pctReducao != nil {
			red = *pctReducao
		}
		r, err := grupoDesoneracao(cst, cClassTrib, base, aliquota, red, divididaPorCem, possuiReducao)
		if err != nil {
			return nil, err
		}
		s.regular = r
		zero := decimal.Decimal{}
		s.tributoCalculado, s.tributoDevido, s.aliquota = &zero, &zero, &zero
		return s, nil
	}
	s.tributoCalculado, s.tributoDevido = &calculado, devido
	s.aliquota = aliquota
	if divididaPorCem && aliquota != nil {
		a := aliquota.MoverVirgula(2)
		s.aliquota = &a
	}
	return s, nil
}

// nulo imprime o null do String.format para a variável que o Java só preenche com tributação regular.
func nulo(s string, preenchido bool) string {
	if !preenchido {
		return "null"
	}
	return s
}

// grupoDesoneracao é o obterGrupoDesoneracao.
func grupoDesoneracao(cst, cClassTrib string, base decimal.Decimal, aliquota *decimal.Decimal, pctReducao decimal.Decimal,
	divididaPorCem, possuiReducao bool) (*tribRegular, *erro.Erro) {
	efetiva := aliquota
	if possuiReducao {
		if aliquota != nil {
			v := aliquota.Multiplicar(decimal.DeInt(1).Subtrair(pctReducao))
			efetiva = &v
		}
	}
	if divididaPorCem {
		efetiva = publicarAliquota(efetiva)
	}
	r := &tribRegular{cst: cst, cClassTrib: cClassTrib}
	if efetiva == nil {
		if divididaPorCem {
			return nil, sistema("NullPointerException: alíquota nula na tributação regular")
		}
		return r, nil // multiplicar e arredondar deixam o nulo passar
	}
	devido := decimal.ValorFiscal(base.Multiplicar(*efetiva))
	saida := *efetiva
	if divididaPorCem {
		saida = saida.MoverVirgula(2)
	}
	r.aliquotaEfetiva, r.tributoDevido = &saida, &devido
	return r, nil
}

// aliquotaNominal é o obterAliquotaNominal.
func aliquotaNominal(t tributo, a *pub.AliquotasNominais) *decimal.Decimal {
	if a == nil {
		return nil
	}
	switch t {
	case cbs:
		return a.CBS
	case ibsEstadual:
		return a.IBSEstadual
	case ibsMunicipal:
		return a.IBSMunicipal
	}
	return nil
}

// aliquotaPadrao é o buscarAliquotaPadrao: o AliquotaResultadoDTO da referência com a padrão (LEFT JOIN), como
// fração.
func aliquotaPadrao(b Base, idTributo int64, uf, municipio *int64, em tabela.Data) (decimal.Decimal, *erro.Erro) {
	r, ok, err := unico(b.AliquotasPadrao(idTributo, uf, municipio, em), "AliquotaPadraoRepository.buscarAliquota")
	if err != nil {
		return decimal.Decimal{}, err
	}
	if !ok {
		return decimal.Decimal{}, falha(erro.AliquotaNaoEncontrada,
			"Alíquota de referencia ou padrão não encontrada para o tributo com id %d, UF %s, município %s e data %s",
			idTributo, inteiroOuNull(uf), inteiroOuNull(municipio), em)
	}
	// o construtor do DTO roda dentro da consulta: as exceções dele chegam embrulhadas pelo Hibernate (500)
	ref := r.Referencia.Valor
	if ref.Sinal() < 0 {
		return decimal.Decimal{}, sistema("Alíquota de referência não pode ter valor negativo")
	}
	aplicavel := ref
	if p := r.Padrao; p != nil {
		v := p.Valor
		if v.Sinal() < 0 {
			return decimal.Decimal{}, sistema("Alíquota padrão não pode ter valor negativo")
		}
		switch p.FormaAplicacao {
		case "":
			return decimal.Decimal{}, sistema("Forma de aplicação da alíquota própria não definida")
		case "ACRESCIMO":
			v = ref.Somar(v)
		case "DECRESCIMO":
			v = ref.Subtrair(v)
		case "SUBSTITUICAO":
		default:
			return decimal.Decimal{}, sistema("forma de aplicação %q desconhecida", p.FormaAplicacao)
		}
		if v.Sinal() < 0 {
			return decimal.Decimal{}, sistema("Alíquota aplicável resultante não pode ter valor negativo")
		}
		aplicavel = v
	}
	return decimal.PercentualParaFracao(aplicavel), nil
}

func inteiroOuNull(x *int64) string {
	if x == nil {
		return "null"
	}
	return decimal.DeInt(*x).String()
}

// aliquotaPorClassificacao é o buscarAliquotaAdValoremPorClassificacaoTributaria (um só resultado).
func aliquotaPorClassificacao(b Base, idTributo, idClassificacao int64, em tabela.Data) (*decimal.Decimal, *erro.Erro) {
	vs := b.AliquotasAdValoremPorClassificacao(idTributo, idClassificacao, em)
	if len(vs) > 1 {
		return nil, erro.Novo(erro.ErroGenericoValidacao, "Consulta retornou múltiplos valores quando apenas um era esperado.")
	}
	if len(vs) == 0 {
		return nil, nil
	}
	return vs[0], nil
}

// aliquotaUniformeSetorial é o buscarAliquotaUniformeSetorial.
func aliquotaUniformeSetorial(b Base, nbs *string, idTributo, idClassificacao int64, em tabela.Data) (decimal.Decimal, *erro.Erro) {
	var v *decimal.Decimal
	if nbs != nil {
		var err *erro.Erro
		id := idClassificacao
		if v, err = aliquotaAdValoremServico(b, *nbs, idTributo, &id, em); err != nil {
			return decimal.Decimal{}, err
		}
	}
	if v == nil {
		var err *erro.Erro
		if v, err = aliquotaPorClassificacao(b, idTributo, idClassificacao, em); err != nil {
			return decimal.Decimal{}, err
		}
		if v == nil {
			return decimal.Decimal{}, falha(erro.ErroGenericoValidacao, "Alíquota uniforme setorial não encontrada em %s", em)
		}
	}
	return decimal.PercentualParaFracao(*v), nil
}

// publicarAliquota leva a fração a pontos percentuais, arredonda a 4 casas e volta à fração; nulo fica nulo.
func publicarAliquota(fracao *decimal.Decimal) *decimal.Decimal {
	if fracao == nil {
		return nil
	}
	v := decimal.PercentualParaFracao(decimal.AliquotaPublicada(decimal.FracaoParaPercentual(*fracao)))
	return &v
}

// vazia é o isBlank do commons-lang.
func vazia(s *string) bool { return !naoBranco(s) }
