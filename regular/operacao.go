// SPDX-License-Identifier: MIT
// Origem: rr src/main/java/br/gov/serpro/rtc/api/model/input/OperacaoInput.java@1.7.3
// Origem: rr src/main/java/br/gov/serpro/rtc/api/model/input/ItemOperacaoInput.java@1.7.3

// Package regular tem os tipos de entrada e de saída do regime regular (CBS e IBS), com o JSON da calculadora
// oficial. Na F1 só os campos do caso T1 existem; os outros chegam com o Calcular completo (F3).
package regular

import "github.com/rwrz/calculadora-rtc-go/decimal"

// Operacao é o OperacaoInput: uma operação de consumo com seus itens.
type Operacao struct {
	ID            *string   `json:"id,omitzero"`
	Versao        *string   `json:"versao,omitzero"`
	DhFatoGerador *DataHora `json:"dhFatoGerador,omitzero"`
	Municipio     *int64    `json:"municipio,omitzero"`
	UF            *string   `json:"uf,omitzero"`
	TpDoc         *int64    `json:"tpDoc,omitzero"`
	Itens         []Item    `json:"itens,omitzero"`
}

// Item é o ItemOperacaoInput.
type Item struct {
	Numero      *int64           `json:"numero,omitzero"`
	NCM         *string          `json:"ncm,omitzero"`
	CST         *string          `json:"cst,omitzero"`
	CClassTrib  *string          `json:"cClassTrib,omitzero"`
	BaseCalculo *decimal.Decimal `json:"baseCalculo,omitzero"`
	Quantidade  *decimal.Decimal `json:"quantidade,omitzero"`
	Unidade     *string          `json:"unidade,omitzero"`
}
