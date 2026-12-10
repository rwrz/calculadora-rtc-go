// SPDX-License-Identifier: MIT
// Origem: rr src/main/java/br/gov/serpro/rtc/api/model/output/dadosabertos/ClassificacaoTributariaDadosAbertosOutput.java@1.7.3
// Origem: rr src/main/java/br/gov/serpro/rtc/api/model/output/dadosabertos/TipoDfeClassificacaoDadosAbertosOutput.java@1.7.3

// Package consulta tem os tipos de saída das consultas de dados abertos da calculadora (o GET
// /calculadora/dados-abertos/...), com o JSON do Java: campos em ordem alfabética e nulos omitidos.
package consulta

import "github.com/rwrz/calculadora-rtc-go/decimal"

// ClassificacaoCbsIbs é a classificação tributária de CBS e IBS como a rota
// /dados-abertos/classificacoes-tributarias/cbs-ibs/class-trib/{cClassTrib} a devolve.
type ClassificacaoCbsIbs struct {
	Codigo                                string                 `json:"codigo"`
	CreditoOperacaoAntecedente            *string                `json:"creditoOperacaoAntecedente,omitzero"`
	DataAtualizacao                       *string                `json:"dataAtualizacao,omitzero"` // AAAA-MM-DD
	Descricao                             string                 `json:"descricao"`
	DescricaoTratamentoTributario         string                 `json:"descricaoTratamentoTributario"`
	ExigeGrupoDesoneracao                 bool                   `json:"exigeGrupoDesoneracao"`
	IncompativelComSuspensao              bool                   `json:"incompativelComSuspensao"`
	IndicaApropriacaoCreditoAdquirenteCbs bool                   `json:"indicaApropriacaoCreditoAdquirenteCbs"`
	IndicaApropriacaoCreditoAdquirenteIbs bool                   `json:"indicaApropriacaoCreditoAdquirenteIbs"`
	IndicaCreditoPresumidoAdquirente      bool                   `json:"indicaCreditoPresumidoAdquirente"`
	IndicaCreditoPresumidoFornecedor      bool                   `json:"indicaCreditoPresumidoFornecedor"`
	Nomenclatura                          *string                `json:"nomenclatura,omitzero"`
	PercentualReducaoCbs                  *decimal.Numero        `json:"percentualReducaoCbs,omitzero"`
	PercentualReducaoIbsMun               *decimal.Numero        `json:"percentualReducaoIbsMun,omitzero"`
	PercentualReducaoIbsUf                *decimal.Numero        `json:"percentualReducaoIbsUf,omitzero"`
	PossuiPercentualReducao               bool                   `json:"possuiPercentualReducao"`
	TipoAliquota                          string                 `json:"tipoAliquota"`
	TipoReceitaBrutaSimplesNacional       *int64                 `json:"tipoReceitaBrutaSimplesNacional,omitzero"`
	TiposDfeClassificacao                 []TipoDfeClassificacao `json:"tiposDfeClassificacao"`
}

// TipoDfeClassificacao é um tipo de documento em que a classificação vale na data.
type TipoDfeClassificacao struct {
	Descricao string `json:"descricao"`
	Sigla     string `json:"sigla"`
	Tipo      int64  `json:"tipo"`
}
