// SPDX-License-Identifier: MIT
// Origem: rr src/main/java/br/gov/serpro/rtc/api/exceptionhandler/enumeration/ProblemType.java@1.7.3
// Origem: rr src/main/java/br/gov/serpro/rtc/api/exceptionhandler/ApiExceptionHandler.java@1.7.3
// Origem: rr src/main/java/br/gov/serpro/rtc/api/exceptionhandler/dto/CodigoErro.java@1.7.3
// Origem: rr src/main/java/br/gov/serpro/rtc/domain/model/enumeration/EstadoItemEnum.java@1.7.3
// Origem: rr src/main/java/br/gov/serpro/rtc/domain/service/exception/ValidacaoException.java@1.7.3
// Origem: rr src/main/java/br/gov/serpro/rtc/domain/service/exception/EntidadeNaoEncontradaException.java@1.7.3
// Origem: rr src/main/java/br/gov/serpro/rtc/domain/service/exception/NegocioException.java@1.7.3
// Origem: rr src/main/java/br/gov/serpro/rtc/domain/service/exception/EstruturaInconsistenteException.java@1.7.3

package erro

// Tipo é uma entrada do ProblemType do regime regular. A ordem é a do enum Java (o fromCodigo devolve a primeira).
type Tipo int

// As entradas do ProblemType, com o nome Java em português de Go.
const (
	CampoInvalido Tipo = iota
	NcmENbsSimultaneas
	NcmNaoEncontrada
	NbsNaoEncontrada
	SituacaoTributariaNaoEncontrada
	ClassificacaoTributariaNaoEncontrada
	ClassificacaoNaoVinculadaSituacao
	ErroNomenclatura
	TratamentoClassificacaoNaoEncontrado
	TributacaoRegularNaoInformada
	IncompatibilidadeSuspensao
	NcmNaoVinculada
	NbsNaoVinculada
	ImpostoSeletivoNaoInformado
	ImpostoSeletivoInformadoIndevidamente
	NcmCompletoNaoInformado
	NbsCompletoNaoInformado
	MunicipioNaoPertenceUF
	MunicipioNaoEncontrado
	UFNaoEncontrada
	DataFatoGeradorNaoInformada
	TributacaoRegularInformadaIndevidamente
	ErroGenericoValidacao
	BaseCalculoNaoInformada
	BaseCalculoInconsistente
	BaseCalculoMenorBaseCalculoIS
	TipoDocumentoNaoEncontrado
	ClassificacaoNaoVinculadaTipoDocumento
	NomenclaturaIncompativelTipoDocumento
	NomenclaturaNaoPermitidaTipoDocumento
	ImpostoSeletivoNaoAdmitidoTipoDocumento
	NomenclaturaObrigatoriaNaoInformada
	BaseCalculoComponentesInconsistente
	AliquotaImpostoSeletivoNaoInformada
	AliquotasNominaisInformadasIndevidamente
	AliquotasNominaisNaoInformadas
	TipoDfeNaoTratado
	AliquotaNaoEncontrada
	AliquotaPadraoNaoEncontrada
	AliquotaReferenciaNaoEncontrada
	AliquotaAdRemNaoEncontrada
	AliquotaNegativa
	TipoAliquotaDesconhecido
	FaltaImplementacao
	ErroAvaliadorExpressao
	TratamentoTributarioNaoEncontrado
	PercentualReducaoNaoEncontrado
	FundamentacaoNaoEncontrada
	TributoSituacaoNaoEncontrado
	ErroInternoSistema
	FormaAplicacaoNaoDefinida
	ErroXML
	ErroNegocio
	TipoArgumentoInvalido
	SiglaDFeNaoReconhecida
	PlataformaDownloadNaoEncontrada
	ErroSistema
)

// Os estados do item na observabilidade (EstadoItemEnum).
const (
	EstadoInconsistenciaEntrada = "INCONSISTENCIA_ENTRADA"
	EstadoNaoImplementado       = "NAO_IMPLEMENTADO"
	EstadoFalhaTecnica          = "FALHA_TECNICA"
)

// Descricao é uma entrada do catálogo: o que o GET …/observabilidade/erros devolve, mais o HTTP do cálculo.
type Descricao struct {
	Codigo    string // "" nas entradas sem código
	Titulo    string
	Problema  string // slug da URL do type
	Campo     string // campo padrão do ponteiro ("" quando o Java tem null)
	Estado    string // estadoItem; "" nas entradas sem código
	Descricao string // descrição longa; "" nas entradas sem código
	// Status é o HTTP que o /regime-geral devolve: quem decide no Java é a classe base da exceção
	// (ValidacaoException 422, EntidadeNaoEncontradaException 404, CampoInvalido e EstruturaInconsistente 400,
	// demais 500).
	Status int
}

const (
	s400 = 400
	s404 = 404
	s422 = 422
	s500 = 500
)

var catalogoRR = [...]Descricao{
	CampoInvalido: {"REG-024", "Campo inválido", "campo-invalido", "", EstadoInconsistenciaEntrada,
		"O valor informado para o campo não é válido conforme as regras de negócio.", s400},
	NcmENbsSimultaneas: {"REG-001", "NCM e NBS informadas simultaneamente", "ncm-nbs-simultaneas", "", EstadoInconsistenciaEntrada,
		"Apenas uma nomenclatura (NCM ou NBS) deve ser informada por item. A presença simultânea impede a classificação.", s422},
	NcmNaoEncontrada: {"REG-002", "NCM não encontrada", "ncm-nao-encontrada", "ncm", EstadoInconsistenciaEntrada,
		"O código NCM informado não foi localizado na base de nomenclaturas vigente para a data do fato gerador.", s404},
	NbsNaoEncontrada: {"REG-003", "NBS não encontrada", "nbs-nao-encontrada", "nbs", EstadoInconsistenciaEntrada,
		"O código NBS informado não foi localizado na base de nomenclaturas vigente para a data do fato gerador.", s404},
	SituacaoTributariaNaoEncontrada: {"REG-004", "Situação tributária não encontrada", "situacao-tributaria-nao-encontrada", "cst", EstadoInconsistenciaEntrada,
		"A situação tributária (CST) informada não existe na base de dados para o tributo e data do fato gerador.", s404},
	ClassificacaoTributariaNaoEncontrada: {"REG-005", "Classificação tributária não encontrada", "classificacao-tributaria-nao-encontrada", "cClassTrib", EstadoInconsistenciaEntrada,
		"A classificação tributária informada não foi localizada na base vigente para a data do fato gerador.", s404},
	ClassificacaoNaoVinculadaSituacao: {"REG-006", "Classificação tributária não vinculada à situação tributária", "classificacao-tributaria-nao-vinculada-situacao-tributaria", "cClassTrib", EstadoInconsistenciaEntrada,
		"A classificação tributária informada não está vinculada à situação tributária selecionada.", s422},
	ErroNomenclatura: {"REG-007", "Erro de nomenclatura", "erro-nomenclatura", "ncm", EstadoInconsistenciaEntrada,
		"A nomenclatura informada apresenta inconsistência com as regras de classificação tributária vigentes.", s422},
	TratamentoClassificacaoNaoEncontrado: {"REG-008", "Tratamento de classificação não encontrado", "tratamento-classificacao-nao-encontrado", "cClassTrib", EstadoInconsistenciaEntrada,
		"Não foi encontrado tratamento de classificação tributária para os parâmetros informados.", s404},
	TributacaoRegularNaoInformada: {"REG-009", "Grupo de tributação regular não informado", "grupo-tributacao-regular-nao-informado", "tributacaoRegular", EstadoInconsistenciaEntrada,
		"O grupo de tributação regular é obrigatório para a situação tributária selecionada e não foi informado.", s422},
	IncompatibilidadeSuspensao: {"REG-010", "Incompatibilidade com suspensão", "incompatibilidade-suspensao", "tributacaoRegular/cClassTrib", EstadoInconsistenciaEntrada,
		"A classificação tributária informada é incompatível com a situação de suspensão aplicada ao item.", s422},
	NcmNaoVinculada: {"REG-011", "NCM não vinculada", "ncm-nao-vinculada", "ncm", EstadoInconsistenciaEntrada,
		"O código NCM informado não está vinculado a nenhuma classificação tributária vigente.", s422},
	NbsNaoVinculada: {"REG-012", "NBS não vinculada", "nbs-nao-vinculada", "nbs", EstadoInconsistenciaEntrada,
		"O código NBS informado não está vinculado a nenhuma classificação tributária vigente.", s422},
	ImpostoSeletivoNaoInformado: {"REG-013", "Dados do Imposto Seletivo não informados", "dados-imposto-seletivo-nao-informados", "impostoSeletivo", EstadoInconsistenciaEntrada,
		"Os dados do Imposto Seletivo são obrigatórios para a classificação tributária selecionada e não foram informados.", s422},
	ImpostoSeletivoInformadoIndevidamente: {"REG-014", "Dados do Imposto Seletivo informados indevidamente", "dados-imposto-seletivo-informados-indevidamente", "impostoSeletivo", EstadoInconsistenciaEntrada,
		"Os dados do Imposto Seletivo foram informados, mas a classificação tributária selecionada não prevê incidência.", s422},
	NcmCompletoNaoInformado: {"REG-015", "NCM completo não informado", "ncm-completo-nao-informado", "ncm", EstadoInconsistenciaEntrada,
		"O código NCM deve ser informado com todos os dígitos (completo) para a operação solicitada.", s422},
	NbsCompletoNaoInformado: {"REG-016", "NBS completo não informado", "nbs-completo-nao-informado", "nbs", EstadoInconsistenciaEntrada,
		"O código NBS deve ser informado com todos os dígitos (completo) para a operação solicitada.", s422},
	MunicipioNaoPertenceUF: {"REG-018", "Município não pertencente à UF", "municipio-nao-pertencente-uf", "", EstadoInconsistenciaEntrada,
		"O município informado não pertence à UF indicada na operação.", s422},
	MunicipioNaoEncontrado: {"REG-019", "Município não encontrado", "municipio-nao-encontrado", "", EstadoInconsistenciaEntrada,
		"O código do município informado não foi localizado na base de dados.", s404},
	UFNaoEncontrada: {"REG-020", "UF não encontrada", "uf-nao-encontrada", "", EstadoInconsistenciaEntrada,
		"A UF informada para a operação não foi encontrada na base de dados.", s404},
	DataFatoGeradorNaoInformada: {"REG-021", "Data do fato gerador não informada", "fato-gerador-nao-informada", "", EstadoInconsistenciaEntrada,
		"A data do fato gerador é obrigatória e não foi informada na requisição.", s400},
	TributacaoRegularInformadaIndevidamente: {"REG-022", "Grupo de tributação regular informado indevidamente", "grupo-tributacao-regular-informado-indevidamente", "tributacaoRegular", EstadoInconsistenciaEntrada,
		"O grupo de tributação regular foi informado, mas a situação tributária selecionada não o exige.", s422},
	ErroGenericoValidacao: {"REG-023", "Erro genérico de validação", "erro-generico-validacao", "", EstadoInconsistenciaEntrada,
		"Erro de validação que não se enquadra em nenhuma categoria específica.", s422},
	BaseCalculoNaoInformada: {"REG-025", "Base de cálculo não informada", "base-calculo-nao-informada", "baseCalculo", EstadoInconsistenciaEntrada,
		"A base de cálculo de CBS e IBS é obrigatória quando o grupo do Imposto Seletivo não é informado.", s422},
	BaseCalculoInconsistente: {"REG-026", "Base de cálculo inconsistente", "base-calculo-inconsistente", "baseCalculo", EstadoInconsistenciaEntrada,
		"A base de cálculo de CBS e IBS informada difere da soma da base de cálculo do Imposto Seletivo com o Imposto Seletivo informado.", s422},
	BaseCalculoMenorBaseCalculoIS: {"REG-027", "Base de cálculo menor que a base de cálculo do Imposto Seletivo", "base-calculo-menor-base-calculo-imposto-seletivo", "baseCalculo", EstadoInconsistenciaEntrada,
		"A base de cálculo de CBS e IBS informada é menor que a base de cálculo do Imposto Seletivo.", s422},
	TipoDocumentoNaoEncontrado: {"REG-028", "Tipo de documento fiscal não encontrado", "tipo-documento-fiscal-nao-encontrado", "tpDoc", EstadoInconsistenciaEntrada,
		"O tipo de documento fiscal (tpDoc) informado na operação não existe ou está fora de vigência na data do fato gerador.", s422},
	ClassificacaoNaoVinculadaTipoDocumento: {"REG-029", "Classificação tributária não vinculada ao tipo de documento", "classificacao-tributaria-nao-vinculada-tipo-documento", "cClassTrib", EstadoInconsistenciaEntrada,
		"A classificação tributária informada não possui vínculo vigente com o tipo de documento fiscal (tpDoc) da operação.", s422},
	NomenclaturaIncompativelTipoDocumento: {"REG-030", "Nomenclatura incompatível com o tipo de documento", "nomenclatura-incompativel-tipo-documento", "", EstadoInconsistenciaEntrada,
		"A nomenclatura informada (NCM ou NBS) não é aceita para a classificação tributária no tipo de documento fiscal (tpDoc) da operação.", s422},
	NomenclaturaNaoPermitidaTipoDocumento: {"REG-031", "Nomenclatura não permitida para o tipo de documento", "nomenclatura-nao-permitida-tipo-documento", "", EstadoInconsistenciaEntrada,
		"O tipo de documento fiscal (tpDoc) da operação não admite o preenchimento de NCM ou NBS.", s422},
	ImpostoSeletivoNaoAdmitidoTipoDocumento: {"REG-032", "Imposto Seletivo não admitido pelo tipo de documento", "imposto-seletivo-nao-admitido-tipo-documento", "impostoSeletivo", EstadoInconsistenciaEntrada,
		"O NCM/NBS informado é tributado pelo Imposto Seletivo, mas o tipo de documento fiscal (tpDoc) da operação não admite Imposto Seletivo.", s422},
	NomenclaturaObrigatoriaNaoInformada: {"REG-033", "Nomenclatura obrigatória não informada", "nomenclatura-obrigatoria-nao-informada", "", EstadoInconsistenciaEntrada,
		"A classificação tributária possui anexo com NCM e NBS aplicáveis e exige o preenchimento de um deles, completo, para o tipo de documento fiscal (tpDoc) da operação.", s422},
	BaseCalculoComponentesInconsistente: {"REG-034", "Base de cálculo inconsistente", "base-calculo-inconsistente", "baseCalculo", EstadoInconsistenciaEntrada,
		"A base de cálculo declarada no item diverge da base calculada a partir dos componentes informados", s422},
	AliquotaImpostoSeletivoNaoInformada: {"REG-035", "Alíquota do Imposto Seletivo não informada", "aliquota-imposto-seletivo-nao-informada", "aliquotasNominais/impostoSeletivo", EstadoInconsistenciaEntrada,
		"A NCM/NBS possui incidência do Imposto Seletivo, mas a alíquota ainda não foi definida em lei e não foi informada pelo usuário.", s422},
	AliquotasNominaisInformadasIndevidamente: {"REG-036", "Alíquotas nominais informadas indevidamente", "aliquotas-nominais-informadas-indevidamente", "aliquotasNominais", EstadoInconsistenciaEntrada,
		"As alíquotas nominais não podem ser informadas para fato gerador anterior a 01/01/2027, pois a calculadora resolve as alíquotas vigentes.", s422},
	AliquotasNominaisNaoInformadas: {"REG-037", "Alíquotas nominais não informadas", "aliquotas-nominais-nao-informadas", "aliquotasNominais", EstadoInconsistenciaEntrada,
		"As alíquotas nominais (cbs, ibsEstadual e ibsMunicipal) devem ser informadas para fato gerador a partir de 01/01/2027.", s422},
	TipoDfeNaoTratado: {"REG-038", "Tipo de documento fiscal não tratado", "tipo-dfe-nao-tratado", "tpDoc", EstadoInconsistenciaEntrada,
		"O tipo de documento fiscal (tpDoc) informado na operação não possui tratamento implementado na calculadora.", s422},
	AliquotaNaoEncontrada: {"CAL-001", "Alíquota não encontrada", "aliquota-nao-encontrada", "", EstadoFalhaTecnica,
		"Não foi possível localizar a alíquota aplicável para os parâmetros tributários informados.", s404},
	AliquotaPadraoNaoEncontrada: {"CAL-002", "Alíquota padrão não encontrada", "aliquota-padrao-nao-encontrada", "", EstadoFalhaTecnica,
		"A alíquota padrão (de referência) não foi encontrada na base para o tributo e período informados.", s404},
	AliquotaReferenciaNaoEncontrada: {"CAL-003", "Alíquota de referência não encontrada", "aliquota-referencia-nao-encontrada", "", EstadoFalhaTecnica,
		"A alíquota de referência necessária para o cálculo não está disponível na base de dados.", s404},
	AliquotaAdRemNaoEncontrada: {"CAL-004", "Alíquota ad rem não encontrada", "aliquota-ad-rem-nao-encontrada", "", EstadoFalhaTecnica,
		"A alíquota ad rem (valor fixo por unidade) não foi localizada para o produto e período informados.", s404},
	AliquotaNegativa: {"CAL-005", "Alíquota negativa", "aliquota-negativa", "", EstadoFalhaTecnica,
		"O cálculo resultou em uma alíquota negativa, o que indica inconsistência nos parâmetros tributários.", s422},
	TipoAliquotaDesconhecido: {"CAL-006", "Tipo de alíquota desconhecido", "tipo-aliquota-desconhecido", "", EstadoFalhaTecnica,
		"O tipo de alíquota retornado pela base de dados não é reconhecido pelo sistema.", s422},
	FaltaImplementacao: {"CAL-007", "Classificação tributária em desenvolvimento", "erro-falta-implementacao", "cClassTrib", EstadoNaoImplementado,
		"A classificação tributária informada ainda não possui implementação completa no sistema.", s422},
	ErroAvaliadorExpressao: {"CAL-008", "Erro no avaliador de expressão aritmética", "erro-avaliador-expressao", "", EstadoFalhaTecnica,
		"Ocorreu um erro ao avaliar a expressão aritmética utilizada no cálculo do tributo.", s422},
	TratamentoTributarioNaoEncontrado: {"CAL-009", "Tratamento tributário não encontrado", "tratamento-tributario-nao-encontrado", "", EstadoFalhaTecnica,
		"O tratamento tributário aplicável não foi localizado para a combinação de parâmetros informada.", s404},
	PercentualReducaoNaoEncontrado: {"CAL-010", "Percentual de redução não encontrado", "percentual-reducao-nao-encontrado", "", EstadoFalhaTecnica,
		"O percentual de redução de alíquota previsto para a classificação não foi encontrado na base.", s404},
	FundamentacaoNaoEncontrada: {"CAL-011", "Fundamentação não encontrada", "fundamentacao-nao-encontrada", "", EstadoFalhaTecnica,
		"A fundamentação legal para a classificação tributária não foi localizada na base de dados.", s404},
	TributoSituacaoNaoEncontrado: {"CAL-012", "Tributo/situação tributária não encontrado", "tributo-situacao-tributaria-nao-encontrado", "", EstadoFalhaTecnica,
		"A combinação de tributo e situação tributária informada não foi localizada na base.", s404},
	ErroInternoSistema: {"CAL-999", "Erro interno do sistema", "erro-interno-de-sistema", "", EstadoFalhaTecnica,
		"Erro interno inesperado durante o processamento do cálculo. Contate o suporte se o problema persistir.", s500},
	FormaAplicacaoNaoDefinida:       {Titulo: "Forma de Aplicação de Percentual não definida", Problema: "forma-aplicacao-percentual-nao-definida", Status: s500},
	ErroXML:                         {Titulo: "Erro de validação de XML", Problema: "erro-xml", Status: s422},
	ErroNegocio:                     {Titulo: "Violação de regra de negócio", Problema: "erro-negocio", Status: s500},
	TipoArgumentoInvalido:           {Titulo: "Tipo de argumento inválido", Problema: "tipo-argumento-invalido", Status: s400},
	SiglaDFeNaoReconhecida:          {Titulo: "Sigla DFe não reconhecida", Problema: "sigla-dfe-nao-reconhecida", Status: s422},
	PlataformaDownloadNaoEncontrada: {Titulo: "Plataforma de download não encontrada", Problema: "plataforma-download-nao-encontrada", Status: s404},
	ErroSistema:                     {Titulo: "Erro de sistema não previsto", Problema: "erro-de-sistema-nao-previsto", Status: s500},
}

// Catalogo devolve a entrada de um tipo.
func Catalogo(t Tipo) Descricao { return catalogoRR[t] }

// Descrever é o ProblemType.fromCodigo: a primeira entrada com o código (REG, CAL). Código desconhecido dá false.
func Descrever(codigo string) (Descricao, bool) {
	if codigo == "" {
		return Descricao{}, false
	}
	for _, d := range catalogoRR {
		if d.Codigo == codigo {
			return d, true
		}
	}
	return Descricao{}, false
}

// Novo é a exceção Java do tipo t com a mensagem já formatada (getMessage): o corpo do erro do /regime-geral.
func Novo(t Tipo, detalhe string) *Erro {
	d := catalogoRR[t]
	return &Erro{Codigo: d.Codigo, Problema: d.Problema, Titulo: d.Titulo, Detalhe: detalhe, Status: d.Status,
		Estado: d.Estado, tipo1: t + 1}
}

// TipoDe diz de que entrada do catálogo o erro veio (ErroSistema quando não veio de nenhuma).
func (e *Erro) TipoDe() Tipo {
	if e.tipo1 == 0 {
		return ErroSistema
	}
	return e.tipo1 - 1
}
