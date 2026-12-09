// SPDX-License-Identifier: MIT
// Origem: rr src/main/java/br/gov/serpro/rtc/domain/repository/AliquotaPadraoRepository.java@1.7.3

package tabela

// AliquotaReferenciaComPadrao é a linha do LEFT JOIN de AliquotaPadraoRepository.buscarAliquota: a alíquota de
// referência e, se houver, a padrão que aponta para ela. Escrito à mão (não sai do gerabase): é o formato de uma
// consulta, não de uma tabela.
type AliquotaReferenciaComPadrao struct {
	Referencia AliquotaReferencia
	Padrao     *AliquotaPadrao
}
