// SPDX-License-Identifier: MIT

// Package regular é o cálculo do regime regular (CBS, IBS e Imposto Seletivo): o CalculadoraService do Java e tudo
// o que ele chama, na mesma ordem, com as mesmas exceções. A base entra pela porta Base; internal/base a implementa.
package regular

import (
	"fmt"

	"github.com/rwrz/calculadora-rtc-go/decimal"
	"github.com/rwrz/calculadora-rtc-go/erro"
	"github.com/rwrz/calculadora-rtc-go/internal/tabela"
)

// Base é a porta para a base oficial: um método por método de repositório Java. Os que devolvem lista devolvem
// todas as linhas; o "um só resultado" do Spring fica aqui (unico).
type Base interface {
	Municipio(codigo int64) (siglaUf string, ok bool)
	ExisteUf(sigla string) bool
	UfPorSigla(sigla string) (int64, bool)
	TiposDfe(tipo int64, em tabela.Data) []tabela.TipoDfe
	TipoDfe(id int64) (tabela.TipoDfe, bool)
	TiposDfeDaClassificacao(idClassificacao int64, em tabela.Data) []tabela.TipoDfeClassificacao
	RedutoresCompraGov(em tabela.Data) []decimal.Decimal
	PercentuaisTransferenciaCbs(em tabela.Data) []decimal.Decimal

	ExisteCst(cst string, idTributo int64, em tabela.Data) bool
	SituacaoPorCodigo(cst string, idTributo int64, em tabela.Data) (tabela.SituacaoTributaria, bool)
	Situacao(id int64) (tabela.SituacaoTributaria, bool)
	ClassificacoesCbsIbs(codigo string, idTributo int64, em tabela.Data) []tabela.ClassificacaoTributaria
	Classificacao(id int64) (tabela.ClassificacaoTributaria, bool)
	TratamentosDaClassificacao(idClassificacao int64, em tabela.Data) []tabela.TratamentoClassificacao
	TratamentoTributario(id int64) (tabela.TratamentoTributario, bool)
	FundamentacoesDaClassificacao(idClassificacao int64, em tabela.Data) []tabela.FundamentacaoLegal

	AliquotasPadrao(idTributo int64, uf, municipio *int64, em tabela.Data) []tabela.AliquotaReferenciaComPadrao
	AliquotasReferencia(idTributo int64, em tabela.Data) []decimal.Decimal
	PercentuaisReducao(idClassificacao, idTributo int64, em tabela.Data) []decimal.Decimal
	AliquotasAdValoremPorClassificacao(idTributo, idClassificacao int64, em tabela.Data) []*decimal.Decimal
	AliquotasAdValoremServico(nbs string, idTributo int64, idClassificacao *int64, em tabela.Data) []*decimal.Decimal
	ExisteNbsAdValorem(nbs string, idTributo int64, em tabela.Data) bool
	AliquotaAdValoremProduto(ncm string, idTributo int64, em tabela.Data) (*decimal.Decimal, bool)
	ExisteNcmAdValorem(ncm string, idTributo int64, em tabela.Data) bool
	AliquotaAdRemProduto(ncm string, idTributo int64, em tabela.Data) (*decimal.Decimal, string, bool)

	ExisteNcm(ncm string, em tabela.Data) bool
	ExisteNbs(nbs string, em tabela.Data) bool
	TemNcmAplicavel(idClassificacao int64, em tabela.Data) bool
	NcmAplicavel(ncm string, idClassificacao int64, em tabela.Data) bool
	ExcecaoNcmAplicavel(ncm string, idClassificacao int64, em tabela.Data) bool
	NcmAplicavelSemExcecao(ncm string, idClassificacao int64, em tabela.Data) bool
	TemNbsAplicavel(idClassificacao int64, em tabela.Data) bool
	NbsAplicavel(nbs string, idClassificacao int64, em tabela.Data) bool
	ExcecaoNbsAplicavel(nbs string, idClassificacao int64, em tabela.Data) bool
	NbsAplicavelSemExcecao(nbs string, idClassificacao int64, em tabela.Data) bool
}

// falha é a exceção Java do tipo t com a mensagem do String.format.
func falha(t erro.Tipo, formato string, args ...any) *erro.Erro {
	return erro.Novo(t, fmt.Sprintf(formato, args...))
}

// sistema é uma exceção sem handler próprio (NPE, RuntimeException, IncorrectResultSize): 500.
func sistema(formato string, args ...any) *erro.Erro {
	return erro.Sistema(fmt.Errorf(formato, args...))
}

// unico é o getSingleResult do Spring: nenhum dá (zero, false), mais de um dá a IncorrectResultSizeDataAccessException
// (500).
func unico[T any](xs []T, consulta string) (T, bool, *erro.Erro) {
	var zero T
	switch len(xs) {
	case 0:
		return zero, false, nil
	case 1:
		return xs[0], true, nil
	}
	return zero, false, sistema("query did not return a unique result: %d (%s)", len(xs), consulta)
}
