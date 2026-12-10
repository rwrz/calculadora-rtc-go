// SPDX-License-Identifier: MIT
// Origem: rr src/main/java/br/gov/serpro/rtc/domain/repository/AliquotaPadraoRepository.java@1.7.3
// Origem: rr src/main/java/br/gov/serpro/rtc/domain/repository/TratamentoClassificacaoRepository.java@1.7.3

package tabela

import "github.com/rwrz/calculadora-rtc-go/decimal"

// AliquotaReferenciaComPadrao é a linha do LEFT JOIN de AliquotaPadraoRepository.buscarAliquota: a alíquota de
// referência e, se houver, a padrão que aponta para ela. Escrito à mão (não sai do gerabase): é o formato de uma
// consulta, não de uma tabela.
type AliquotaReferenciaComPadrao struct {
	Referencia AliquotaReferencia
	Padrao     *AliquotaPadrao
}

// LinhaClassificacaoCbsIbs é uma linha do TratamentoClassificacaoRepository.consultarTratamentoClassificacaoCbsIbs:
// a classificação, a situação, o tratamento e os três percentuais de redução (LEFT JOIN: nulo quando não há).
type LinhaClassificacaoCbsIbs struct {
	Classificacao            ClassificacaoTributaria
	Situacao                 SituacaoTributaria
	Tratamento               TratamentoTributario
	ReducaoCbs, ReducaoIbsUf *decimal.Decimal
	ReducaoIbsMun            *decimal.Decimal
}
