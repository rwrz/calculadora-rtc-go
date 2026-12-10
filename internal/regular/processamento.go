// SPDX-License-Identifier: MIT
// Origem: rr src/main/java/br/gov/serpro/rtc/domain/service/ProcessamentoItemService.java@1.7.3
// Origem: rr src/main/java/br/gov/serpro/rtc/domain/service/ClassificacaoTributariaService.java@1.7.3
// Origem: rr src/main/java/br/gov/serpro/rtc/domain/service/SituacaoTributariaService.java@1.7.3
// Origem: rr src/main/java/br/gov/serpro/rtc/domain/service/TratamentoClassificacaoService.java@1.7.3
// Origem: rr src/main/java/br/gov/serpro/rtc/domain/service/TipoDfeClassificacaoService.java@1.7.3
// Origem: rr src/main/java/br/gov/serpro/rtc/domain/service/AliquotaAdValoremProdutoService.java@1.7.3
// Origem: rr src/main/java/br/gov/serpro/rtc/domain/service/AliquotaAdRemProdutoService.java@1.7.3
// Origem: rr src/main/java/br/gov/serpro/rtc/domain/service/AliquotaAdValoremServicoService.java@1.7.3
// Origem: rr src/main/java/br/gov/serpro/rtc/api/model/input/ItemOperacaoInput.java@1.7.3

package regular

import (
	"strings"
	"unicode"

	"github.com/rwrz/calculadora-rtc-go/decimal"
	"github.com/rwrz/calculadora-rtc-go/erro"
	"github.com/rwrz/calculadora-rtc-go/internal/tabela"
	pub "github.com/rwrz/calculadora-rtc-go/regular"
)

// anoAliquotasNominais é o ANO_LIMITE_SUPERIOR_ALIQUOTAS_NOMINAIS.
const anoAliquotasNominais = 2027

// Os ids de tributo do TributoEnum.
const (
	idIS  int64 = 1
	idCBS int64 = 2
)

const (
	rotuloCbsIbs = "CBS e IBS"
	rotuloIS     = "Imposto Seletivo"
)

// impostoSeletivo é o ImpostoSeletivoInput depois da borda (o cálculo pode preencher a base).
type impostoSeletivo struct {
	cst, cClassTrib  string
	baseCalculo      *decimal.Decimal
	quantidade       *decimal.Decimal
	unidade          *string
	impostoInformado *decimal.Decimal
}

// valorInformado é o getValorImpostoSeletivoInformado: o informado, ou ZERO.
func (is *impostoSeletivo) valorInformado() decimal.Decimal {
	if is.impostoInformado == nil {
		return decimal.Decimal{}
	}
	return *is.impostoInformado
}

// item é o ItemOperacaoInput depois do @Valid: os campos obrigatórios já sem ponteiro. O Java muda o item durante
// o processamento (quantidade, unidade, NCM zerado, base derivada); aqui é uma cópia.
type item struct {
	numero          int64
	ncm, nbs        *string
	cst, cClassTrib string
	baseCalculo     *decimal.Decimal
	quantidade      decimal.Decimal
	unidade         string
	is              *impostoSeletivo
	tribRegular     *pub.TributacaoRegular
	componentes     *pub.ComponentesBaseCalculo
	nominais        *pub.AliquotasNominais
}

func novoItem(e pub.Item) item {
	it := item{numero: *e.Numero, ncm: e.NCM, nbs: e.NBS, cst: *e.CST, cClassTrib: *e.CClassTrib,
		baseCalculo: e.BaseCalculo, quantidade: decimal.DeInt(1), unidade: "UN",
		tribRegular: e.TributacaoRegular, componentes: e.GComponentesBC, nominais: e.AliquotasNominais}
	if e.Quantidade != nil {
		it.quantidade = *e.Quantidade
	}
	if e.Unidade != nil {
		it.unidade = *e.Unidade
	}
	if s := e.ImpostoSeletivo; s != nil {
		it.is = &impostoSeletivo{cst: *s.CST, cClassTrib: *s.CClassTrib, baseCalculo: s.BaseCalculo,
			quantidade: s.Quantidade, unidade: s.Unidade, impostoInformado: s.ImpostoInformado}
	}
	return it
}

// vazioOuNulo é o isNullOrEmpty do serviço: nulo, ou vazio depois do trim (caracteres <= ' ').
func vazioOuNulo(s *string) bool {
	return s == nil || strings.TrimFunc(*s, func(r rune) bool { return r <= ' ' }) == ""
}

// naoBranco é o StringUtils.isNotBlank: tem algum caractere que não é Character.isWhitespace.
func naoBranco(s *string) bool {
	if s == nil {
		return false
	}
	for _, r := range *s {
		if !espacoJava(r) {
			return true
		}
	}
	return false
}

// espacoJava é o Character.isWhitespace: espaços Unicode menos os inquebráveis, mais os controles 0x09–0x0D e 0x1C–0x1F.
func espacoJava(r rune) bool {
	switch r {
	case ' ', ' ', ' ':
		return false
	}
	return (r >= 0x09 && r <= 0x0D) || (r >= 0x1C && r <= 0x1F) || unicode.In(r, unicode.Zs, unicode.Zl, unicode.Zp)
}

// tamanho é o StringUtils.length: 0 para nulo, unidades UTF-16.
func tamanho(s *string) int {
	if s == nil {
		return 0
	}
	return tamanhoJava(*s)
}

func texto(s *string) string {
	if s == nil {
		return "null"
	}
	return *s
}

// classificacaoDTO é o ClassificacaoTributariaDTO.
type classificacaoDTO struct {
	id     int64
	codigo string
	cst    string
}

// tratamentoDTO é o TratamentoClassificacaoDTO.
type tratamentoDTO struct {
	idTratamento, idClassificacao int64
	incompativelSuspensao         bool
	exigeDesoneracao              bool
}

// aliquotaIS é o AliquotaImpostoSeletivoModel.
type aliquotaIS struct {
	adValorem, adRem *decimal.Decimal
	unidade          *string
}

// tratamentos é o TratamentoClassificacaoModel.
type tratamentos struct {
	cbsIbs, is, cbsIbsDesoneracao *tratamentoDTO
	aliquotaIS                    *aliquotaIS
	temDesoneracao                bool
}

// processador guarda o que o item usa da operação.
type processador struct {
	b         Base
	em        tabela.Data
	ano       int
	tpDoc     *int64
	tipoDfe   *tabela.TipoDfe
	uf        string
	municipio int64
	tpEnte    *pub.TipoEnteGov
}

// processarItem é o ProcessamentoItemService.processarItem.
func (p *processador) processarItem(it item) (*pub.Tributos, *erro.Erro) {
	if p.tipoDfe != nil && p.tipoDfe.BPermiteNcmZero != 0 && it.ncm != nil && (*it.ncm == "00" || *it.ncm == "00000000") {
		it.ncm = nil // ajustarNcm
	}
	if possuiComponentes(it.componentes) {
		if err := p.validarBaseComComponentes(&it); err != nil {
			return nil, err
		}
	} else if err := validarBaseLegado(&it); err != nil {
		return nil, err
	}
	if err := p.validarNcmNbs(it.ncm, it.nbs); err != nil {
		return nil, err
	}
	if err := p.validarCst(it.cst, idCBS); err != nil {
		return nil, err
	}
	if err := p.validarAliquotasNominais(it); err != nil {
		return nil, err
	}
	trats, err := p.obterTratamentos(&it)
	if err != nil {
		return nil, err
	}
	codigoUf, ok := p.b.UfPorSigla(p.uf)
	if !ok {
		return nil, falha(erro.UFNaoEncontrada, "UF de sigla %s não encontrada", p.uf)
	}
	pRedutor, err := p.valorRedutor()
	if err != nil {
		return nil, err
	}
	c := calculoTributo{p: p, it: it, trats: trats, codigoUf: codigoUf, pRedutor: pRedutor}
	return c.calcular()
}

// valorRedutor é o RedutorCompraGovernamentalService.buscarValorRedutor.
func (p *processador) valorRedutor() (decimal.Decimal, *erro.Erro) {
	if p.tpEnte == nil {
		return decimal.Decimal{}, nil
	}
	v, ok, err := unico(p.b.RedutoresCompraGov(p.em), "RedutorCompraGovernamentalRepository.buscarValorRedutor")
	if err != nil {
		return v, err
	}
	if !ok {
		return v, sistema("Redutor de compra governamental não encontrada.")
	}
	return v, nil
}

// validarBaseComComponentes é o validarBaseCalculoComComponentes.
func (p *processador) validarBaseComComponentes(it *item) *erro.Erro {
	n := nenhuma
	temNcm, temNbs := naoBranco(it.ncm), naoBranco(it.nbs)
	switch {
	case temNcm && temNbs:
	case temNcm:
		n = bem
	case temNbs:
		n = servico
	}
	rg, is, err := basesUnificadas(it.componentes, p.ano, n, p.tpDoc)
	if err != nil {
		return err
	}
	if it.is != nil {
		if is.Sinal() < 0 {
			return erro.Novo(erro.ErroGenericoValidacao, "A base de cálculo do Imposto Seletivo calculada a partir dos componentes é negativa")
		}
		if d := it.is.baseCalculo; d != nil && d.Comparar(is) != 0 {
			return falha(erro.BaseCalculoComponentesInconsistente,
				"A base de cálculo declarada (%s) diverge da base calculada a partir dos componentes informados (%s)",
				textoBase(*d), textoBase(is))
		}
		if it.is.baseCalculo == nil {
			it.is.baseCalculo = &is
		}
		return nil
	}
	if rg.Sinal() < 0 {
		return erro.Novo(erro.ErroGenericoValidacao, "A base de cálculo calculada a partir dos componentes é negativa")
	}
	if d := it.baseCalculo; d != nil && d.Comparar(rg) != 0 {
		return falha(erro.BaseCalculoComponentesInconsistente,
			"A base de cálculo declarada (%s) diverge da base calculada a partir dos componentes informados (%s)",
			textoBase(*d), textoBase(rg))
	}
	if it.baseCalculo == nil {
		it.baseCalculo = &rg
	}
	return nil
}

// textoBase é o texto() da BaseCalculoComponentesInconsistenteException.
func textoBase(v decimal.Decimal) string {
	if v.TirarZeros().Escala() <= decimal.EscalaValorFiscal {
		return decimal.FormatarMoeda(v)
	}
	return v.Simples()
}

// validarBaseLegado é o validarBaseCalculoLegado.
func validarBaseLegado(it *item) *erro.Erro {
	if it.is == nil {
		if it.baseCalculo == nil {
			return erro.Novo(erro.BaseCalculoNaoInformada,
				"A base de cálculo de CBS e IBS deve ser informada quando o grupo do Imposto Seletivo não é informado")
		}
		return nil
	}
	baseIS := it.is.baseCalculo
	if baseIS == nil {
		return erro.Novo(erro.ErroGenericoValidacao,
			"A base de cálculo do Imposto Seletivo deve ser informada quando o grupo de Imposto Seletivo é informado")
	}
	if it.baseCalculo == nil {
		b := baseIS.Somar(it.is.valorInformado())
		it.baseCalculo = &b
		return nil
	}
	if inf := it.is.impostoInformado; inf != nil {
		if it.baseCalculo.Comparar(baseIS.Somar(*inf)) != 0 {
			return falha(erro.BaseCalculoInconsistente,
				"A base de cálculo de CBS e IBS informada %s difere da soma da base de cálculo do Imposto Seletivo %s com o Imposto Seletivo informado %s",
				it.baseCalculo.String(), baseIS.String(), inf.String())
		}
	} else if it.baseCalculo.Comparar(*baseIS) < 0 {
		return falha(erro.BaseCalculoMenorBaseCalculoIS,
			"A base de cálculo de CBS e IBS informada %s é menor que a base de cálculo do Imposto Seletivo %s",
			it.baseCalculo.String(), baseIS.String())
	}
	return nil
}

// validarNcmNbs é o validarNcmNbs.
func (p *processador) validarNcmNbs(ncm, nbs *string) *erro.Erro {
	if !vazioOuNulo(ncm) && !vazioOuNulo(nbs) {
		return erro.Novo(erro.NcmENbsSimultaneas, "Não é permitido informar NCM e NBS simultaneamente para um item")
	}
	if !vazioOuNulo(ncm) && !p.b.ExisteNcm(*ncm, p.em) {
		return falha(erro.NcmNaoEncontrada, "NCM de código %s não encontrada para a data %s", *ncm, p.em)
	}
	if !vazioOuNulo(nbs) && !p.b.ExisteNbs(*nbs, p.em) {
		return falha(erro.NbsNaoEncontrada, "NBS de código %s não encontrada para a data %s", *nbs, p.em)
	}
	return nil
}

// validarCst é o SituacaoTributariaService.validarCst.
func (p *processador) validarCst(cst string, idTributo int64) *erro.Erro {
	if p.b.ExisteCst(cst, idTributo, p.em) {
		return nil
	}
	rotulo := rotuloCbsIbs
	if idTributo == idIS {
		rotulo = rotuloIS
	}
	return falha(erro.SituacaoTributariaNaoEncontrada, "Situação tributária (CST) não encontrada para código %s e data %s (%s)",
		cst, p.em, rotulo)
}

// validarAliquotasNominais é o validarAliquotasNominais.
func (p *processador) validarAliquotasNominais(it item) *erro.Erro {
	if p.ano < anoAliquotasNominais {
		if informouNominais(it.nominais) {
			return erro.Novo(erro.AliquotasNominaisInformadasIndevidamente,
				"As alíquotas nominais não podem ser informadas para operações com fato gerador anterior a 01/01/2027, pois a calculadora resolve as alíquotas vigentes")
		}
		return nil
	}
	st, ok := p.b.SituacaoPorCodigo(it.cst, idCBS, p.em)
	if !ok || st.IndGibscbs == 0 {
		return nil
	}
	a := it.nominais
	if a == nil || a.CBS == nil || a.IBSEstadual == nil || a.IBSMunicipal == nil {
		return erro.Novo(erro.AliquotasNominaisNaoInformadas,
			"As alíquotas nominais (os três campos cbs, ibsEstadual e ibsMunicipal) devem ser informadas para operações com fato gerador a partir de 01/01/2027")
	}
	return nil
}

func informouNominais(a *pub.AliquotasNominais) bool {
	if a == nil {
		return false
	}
	is := a.ImpostoSeletivo
	return a.CBS != nil || a.IBSEstadual != nil || a.IBSMunicipal != nil ||
		(is != nil && (is.AdValorem != nil || is.AdRem != nil))
}

// classificacao é o buscarClassificacaoTributaria(codigo, idTributo, data, tipo).
func (p *processador) classificacao(codigo string, idTributo int64, rotulo string) (classificacaoDTO, *erro.Erro) {
	cts, err := classificacoes(p.b, codigo, idTributo, p.em)
	if err != nil {
		return classificacaoDTO{}, err
	}
	c, ok, err := unico(cts, "ClassificacaoTributariaRepository.buscarClassificacaoTributaria")
	if err != nil {
		return c, err
	}
	if !ok {
		return c, falha(erro.ClassificacaoTributariaNaoEncontrada,
			"Classificação tributária não encontrada para código %s e data %s (%s)", codigo, p.em, rotulo)
	}
	return c, nil
}

func classificacoes(b Base, codigo string, idTributo int64, em tabela.Data) ([]classificacaoDTO, *erro.Erro) {
	var out []classificacaoDTO
	for _, ct := range b.ClassificacoesCbsIbs(codigo, idTributo, em) {
		st, ok := b.Situacao(ct.SitrId)
		if !ok {
			return nil, sistema("situação %d da classificação %s inexistente", ct.SitrId, ct.Cd)
		}
		out = append(out, classificacaoDTO{id: ct.Id, codigo: ct.Cd, cst: st.Cd})
	}
	return out, nil
}

// tratamento é o TratamentoClassificacaoService.buscarTratamentoClassificacao.
func (p *processador) tratamento(idClassificacao int64) (*tratamentoDTO, *erro.Erro) {
	var ts []tratamentoDTO
	for _, tc := range p.b.TratamentosDaClassificacao(idClassificacao, p.em) {
		tt, ok := p.b.TratamentoTributario(tc.TrtrId) // o JOIN implícito do construtor é INNER
		if !ok {
			continue
		}
		ts = append(ts, tratamentoDTO{idTratamento: tt.Id, idClassificacao: idClassificacao,
			incompativelSuspensao: tt.InIncompativelComSuspensao != 0, exigeDesoneracao: tt.InExigeGrupoDesoneracao != 0})
	}
	t, ok, err := unico(ts, "TratamentoClassificacaoRepository.buscarTratamentoClassificacao")
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, falha(erro.TratamentoClassificacaoNaoEncontrado,
			"Tratamento tributário não encontrado para classificação tributária com id %d e data %s", idClassificacao, p.em)
	}
	return &t, nil
}

// validarVinculoTipoDfe é o validarVinculoTipoDfe com o TipoDfeClassificacaoService.validarVinculo.
func (p *processador) validarVinculoTipoDfe(c classificacaoDTO) *erro.Erro {
	if p.tipoDfe == nil {
		return nil
	}
	for _, t := range p.b.TiposDfeDaClassificacao(c.id, p.em) {
		if t.TpdfId == p.tipoDfe.Id {
			return nil
		}
	}
	return falha(erro.ClassificacaoNaoVinculadaTipoDocumento,
		"Classificação Tributária de código %s não vinculada ao tipo de documento fiscal (tpDoc) %d (%s)",
		c.codigo, p.tipoDfe.Tipo, rotuloCbsIbs)
}

// validarClassificacaoCbsIbs é o validarClassificacaoTributariaCbsIbs.
func validarClassificacaoCbsIbs(c classificacaoDTO, cst string, ncm, nbs *string) *erro.Erro {
	if vazioOuNulo(ncm) && vazioOuNulo(nbs) {
		return nil
	}
	if c.cst != cst {
		return falha(erro.ClassificacaoNaoVinculadaSituacao,
			"Classificação tributária (cClassTrib) de código %s não está vinculada à situação tributária (CST) de código %s (%s)",
			c.codigo, cst, rotuloCbsIbs)
	}
	return nil
}

// obterTratamentos é o obterTratamentoClassificacao.
func (p *processador) obterTratamentos(it *item) (tratamentos, *erro.Erro) {
	var r tratamentos
	ncm, nbs := it.ncm, it.nbs
	c, err := p.classificacao(it.cClassTrib, idCBS, rotuloCbsIbs)
	if err != nil {
		return r, err
	}
	if err := validarClassificacaoCbsIbs(c, it.cst, ncm, nbs); err != nil {
		return r, err
	}
	if err := p.validarVinculoTipoDfe(c); err != nil {
		return r, err
	}
	if r.cbsIbs, err = p.tratamento(c.id); err != nil {
		return r, err
	}
	if r.cbsIbs.exigeDesoneracao {
		if it.tribRegular == nil {
			return r, falha(erro.TributacaoRegularNaoInformada,
				"Dados da tributação regular devem ser informados para cClassTrib %s e CST %s", it.cClassTrib, it.cst)
		}
		cst, cClassTrib := *it.tribRegular.CST, *it.tribRegular.CClassTrib
		r.cbsIbsDesoneracao = r.cbsIbs
		if c, err = p.classificacao(cClassTrib, idCBS, rotuloCbsIbs); err != nil {
			return r, err
		}
		if err := validarClassificacaoCbsIbs(c, cst, ncm, nbs); err != nil {
			return r, err
		}
		if err := p.validarVinculoTipoDfe(c); err != nil {
			return r, err
		}
		if r.cbsIbs, err = p.tratamento(c.id); err != nil {
			return r, err
		}
		if r.cbsIbs.incompativelSuspensao {
			return r, falha(erro.IncompatibilidadeSuspensao,
				"Classificação tributária (cClassTrib) %s e situação tributária (CST) %s incompatíveis com suspensão", cClassTrib, cst)
		}
		r.temDesoneracao = true
	} else if it.tribRegular != nil && p.tipoDfe != nil {
		reg, err := p.classificacao(*it.tribRegular.CClassTrib, idCBS, rotuloCbsIbs)
		if err != nil {
			return r, err
		}
		if err := p.validarVinculoTipoDfe(reg); err != nil {
			return r, err
		}
	}
	if err := p.validarNomenclaturaCbsIbs(c, ncm, nbs); err != nil {
		return r, err
	}
	var ctIS classificacaoDTO
	if it.is != nil {
		if err := p.validarCst(it.is.cst, idIS); err != nil {
			return r, err
		}
		if ctIS, err = p.classificacao(it.is.cClassTrib, idIS, rotuloIS); err != nil {
			return r, err
		}
		if ctIS.cst != it.is.cst {
			return r, falha(erro.ClassificacaoNaoVinculadaSituacao,
				"Classificação tributária (cClassTrib) de código %s não está vinculada à situação tributária (CST) de código %s (%s)",
				ctIS.codigo, it.is.cst, rotuloIS)
		}
	}
	aliq, err := p.analisarAliquotaIS(*it)
	if err != nil {
		return r, err
	}
	nomenclatura, codigo := "NBS", nbs
	if naoBranco(ncm) {
		nomenclatura, codigo = "NCM", ncm
	}
	if p.tipoDfe != nil && !isAplicavel(p.tipoDfe.Sigla) && aliq != nil {
		return r, falha(erro.ImpostoSeletivoNaoAdmitidoTipoDocumento,
			"O tipo de documento fiscal (tpDoc) %d não admite Imposto Seletivo, exigido para %s de código %s",
			p.tipoDfe.Tipo, nomenclatura, texto(codigo))
	}
	if aliq == nil && p.ano >= anoAliquotasNominais && p.existeIncidenciaIS(ncm, nbs) {
		if it.is == nil {
			return r, falha(erro.ImpostoSeletivoNaoInformado, "Dados do Imposto Seletivo devem ser informados para %s %s e data %s",
				nomenclatura, texto(codigo), p.em)
		}
		return r, falha(erro.AliquotaImpostoSeletivoNaoInformada,
			"A alíquota do Imposto Seletivo deve ser informada em aliquotasNominais.impostoSeletivo para %s %s e data %s, pois ainda não foi definida em lei",
			nomenclatura, texto(codigo), p.em)
	}
	if aliq != nil {
		if it.is == nil {
			return r, falha(erro.ImpostoSeletivoNaoInformado, "Dados do Imposto Seletivo devem ser informados para %s %s e data %s",
				nomenclatura, texto(codigo), p.em)
		}
		if err := validarQuantidadeEUnidade(*it, aliq); err != nil {
			return r, err
		}
		if r.is, err = p.tratamento(ctIS.id); err != nil {
			return r, err
		}
	}
	r.aliquotaIS = aliq
	return r, nil
}

// validarQuantidadeEUnidade é o validarQuantidadeEUnidade.
func validarQuantidadeEUnidade(it item, a *aliquotaIS) *erro.Erro {
	if a.adRem != nil && it.is != nil {
		switch {
		case it.is.quantidade == nil:
			return erro.Novo(erro.ErroGenericoValidacao, "A quantidade do Imposto Seletivo deve ser informada para alíquota ad rem")
		case it.is.quantidade.Sinal() <= 0:
			return erro.Novo(erro.ErroGenericoValidacao, "A quantidade do Imposto Seletivo deve ser maior do que zero para alíquota ad rem")
		case it.is.unidade == nil:
			return erro.Novo(erro.ErroGenericoValidacao, "A unidade de medida do Imposto Seletivo deve ser informada para alíquota ad rem")
		}
	}
	if it.quantidade.Sinal() <= 0 {
		return erro.Novo(erro.ErroGenericoValidacao, "A quantidade do item deve ser maior do que zero")
	}
	return nil
}

// existeIncidenciaIS é o existeIncidenciaImpostoSeletivo.
func (p *processador) existeIncidenciaIS(ncm, nbs *string) bool {
	if naoBranco(ncm) && tamanho(ncm) == 8 {
		if p.b.ExisteNcmAdValorem(*ncm, idIS, p.em) {
			return true
		}
		_, _, ok := p.b.AliquotaAdRemProduto(*ncm, idIS, p.em)
		return ok
	}
	if naoBranco(nbs) && tamanho(nbs) == 9 {
		return p.b.ExisteNbsAdValorem(*nbs, idIS, p.em)
	}
	return false
}

// analisarAliquotaIS é o analisarAliquotaImpostoSeletivo.
func (p *processador) analisarAliquotaIS(it item) (*aliquotaIS, *erro.Erro) {
	var informadas *pub.AliquotasNominaisIS
	if it.is != nil && it.nominais != nil {
		informadas = it.nominais.ImpostoSeletivo
	}
	if informadas != nil && informadas.AdRem != nil && !naoBranco(it.is.unidade) {
		return nil, erro.Novo(erro.ErroGenericoValidacao,
			"A unidade de medida do Imposto Seletivo deve ser informada quando a alíquota ad rem é informada pelo usuário")
	}
	var a aliquotaIS
	if informadas != nil {
		a.adValorem, a.adRem = informadas.AdValorem, informadas.AdRem
	}
	if a.adRem != nil {
		a.unidade = it.is.unidade
	}
	switch {
	case naoBranco(it.ncm) && tamanho(it.ncm) == 8:
		if a.adValorem == nil {
			if v, ok := p.b.AliquotaAdValoremProduto(*it.ncm, idIS, p.em); ok {
				a.adValorem = v
			}
		}
		if a.adRem == nil {
			if v, unidade, ok := p.b.AliquotaAdRemProduto(*it.ncm, idIS, p.em); ok {
				a.adRem, a.unidade = v, &unidade
			}
		}
	case naoBranco(it.nbs) && tamanho(it.nbs) == 9:
		if a.adValorem == nil {
			v, err := aliquotaAdValoremServico(p.b, *it.nbs, idIS, nil, p.em)
			if err != nil {
				return nil, err
			}
			a.adValorem = v
		}
	}
	if a.adValorem != nil || a.adRem != nil {
		return &a, nil
	}
	return nil, nil
}

// aliquotaAdValoremServico é o AliquotaAdValoremServicoService.buscarAliquotaAdValorem: mais de uma linha vira
// REG-023.
func aliquotaAdValoremServico(b Base, nbs string, idTributo int64, idClassificacao *int64, em tabela.Data) (*decimal.Decimal, *erro.Erro) {
	vs := b.AliquotasAdValoremServico(nbs, idTributo, idClassificacao, em)
	if len(vs) > 1 {
		return nil, erro.Novo(erro.ErroGenericoValidacao, "Consulta retornou múltiplos valores quando apenas um era esperado.")
	}
	if len(vs) == 0 {
		return nil, nil
	}
	return vs[0], nil
}
