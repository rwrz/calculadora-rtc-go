// SPDX-License-Identifier: MIT

// Package regular é o cálculo do regime regular (CBS e IBS). Na F1 só o caminho do caso T1 está portado
// (classificação "Padrão", tributação integral, sem IS, compra governamental, redução, diferimento, tributação
// regular, monofasia nem alíquotas nominais); fora dele o cálculo devolve ErrNaoPortado em vez de um número.
package regular

import (
	"errors"
	"fmt"

	"github.com/rwrz/calculadora-rtc-go/decimal"
	"github.com/rwrz/calculadora-rtc-go/internal/tabela"
)

// Base é a porta para a base oficial; internal/base a implementa por assinatura.
type Base interface {
	ClassificacoesCbsIbs(codigo string, idTributo int64, em tabela.Data) []tabela.ClassificacaoTributaria
	Classificacao(id int64) (tabela.ClassificacaoTributaria, bool)
	Situacao(id int64) (tabela.SituacaoTributaria, bool)
	SituacaoPorCodigo(cst string, idTributo int64, em tabela.Data) (tabela.SituacaoTributaria, bool)
	TratamentosDaClassificacao(idClassificacao int64, em tabela.Data) []tabela.TratamentoClassificacao
	TratamentoTributario(id int64) (tabela.TratamentoTributario, bool)
	AliquotasPadrao(idTributo int64, uf, municipio *int64, em tabela.Data) []tabela.AliquotaReferenciaComPadrao
	PercentuaisReducao(idClassificacao, idTributo int64, em tabela.Data) []decimal.Decimal
	FundamentacoesDaClassificacao(idClassificacao int64, em tabela.Data) []tabela.FundamentacaoLegal
	UfPorSigla(sigla string) (int64, bool)
	PercentuaisTransferenciaCbs(em tabela.Data) []decimal.Decimal
}

// ErrNaoPortado marca entrada fora do caminho já portado. Nunca sai um número de um caminho não conferido.
var ErrNaoPortado = errors.New("regular: caminho ainda não portado")

func naoPortado(formato string, args ...any) error {
	return fmt.Errorf("%w: "+formato, append([]any{ErrNaoPortado}, args...)...)
}
