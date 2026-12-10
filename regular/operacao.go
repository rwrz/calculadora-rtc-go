// SPDX-License-Identifier: MIT
// Origem: rr src/main/java/br/gov/serpro/rtc/api/model/input/OperacaoInput.java@1.7.3
// Origem: rr src/main/java/br/gov/serpro/rtc/api/model/input/ItemOperacaoInput.java@1.7.3
// Origem: rr src/main/java/br/gov/serpro/rtc/api/model/input/ImpostoSeletivoInput.java@1.7.3
// Origem: rr src/main/java/br/gov/serpro/rtc/api/model/input/TributacaoRegularInput.java@1.7.3
// Origem: rr src/main/java/br/gov/serpro/rtc/api/model/input/CompraGovernamentalInput.java@1.7.3
// Origem: rr src/main/java/br/gov/serpro/rtc/api/model/input/AliquotasNominaisInput.java@1.7.3
// Origem: rr src/main/java/br/gov/serpro/rtc/api/model/input/AliquotasNominaisImpostoSeletivo.java@1.7.3
// Origem: rr src/main/java/br/gov/serpro/rtc/api/model/input/basecalculo/ComponentesBaseCalculoInput.java@1.7.3
// Origem: rr src/main/java/br/gov/serpro/rtc/api/model/SerializationVisibility.java@1.7.3

// Package regular tem os tipos de entrada e de saída do regime regular (CBS, IBS e Imposto Seletivo), com o JSON
// da calculadora oficial.
//
// A entrada espelha o JSON do Java campo a campo, com ponteiro onde o Java aceita nulo: a entrada pode ser
// inválida de propósito, e a biblioteca devolve o mesmo erro que o Java devolveria.
package regular

import "github.com/rwrz/calculadora-rtc-go/decimal"

// Operacao é o OperacaoInput: uma operação de consumo com seus itens.
type Operacao struct {
	ID            *string   `json:"id,omitzero"`
	Versao        *string   `json:"versao,omitzero"`
	DhFatoGerador *DataHora `json:"dhFatoGerador,omitzero"`
	// DataHoraEmissao é obsoleto no Java (forRemoval): vale só quando dhFatoGerador não vem.
	DataHoraEmissao *DataHora            `json:"dataHoraEmissao,omitzero"`
	Municipio       *int64               `json:"municipio,omitzero"`
	UF              *string              `json:"uf,omitzero"`
	TpDoc           *int64               `json:"tpDoc,omitzero"`
	GCompraGov      *CompraGovernamental `json:"gCompraGov,omitzero"`
	Itens           []Item               `json:"itens,omitzero"`
}

// Item é o ItemOperacaoInput.
type Item struct {
	Numero      *int64           `json:"numero,omitzero"`
	NCM         *string          `json:"ncm,omitzero"`
	NBS         *string          `json:"nbs,omitzero"`
	CST         *string          `json:"cst,omitzero"`
	CClassTrib  *string          `json:"cClassTrib,omitzero"`
	BaseCalculo *decimal.Decimal `json:"baseCalculo,omitzero"`
	Quantidade  *decimal.Decimal `json:"quantidade,omitzero"`
	Unidade     *string          `json:"unidade,omitzero"`
	// ImpostoSeletivo é o grupo do Imposto Seletivo do item.
	ImpostoSeletivo *ImpostoSeletivo `json:"impostoSeletivo,omitzero"`
	// TributacaoRegular é o grupo exigido pelas classificações de suspensão (desoneração).
	TributacaoRegular *TributacaoRegular `json:"tributacaoRegular,omitzero"`
	// GComponentesBC são os componentes da base (NF-e e NFC-e): a base sai deles quando não vem pronta.
	GComponentesBC *ComponentesBaseCalculo `json:"gComponentesBC,omitzero"`
	// AliquotasNominais é proibido antes de 2027 (REG-036) e obrigatório depois (REG-037).
	AliquotasNominais *AliquotasNominais `json:"aliquotasNominais,omitzero"`

	nulo bool // veio null na lista do JSON
}

// Nulo diz se o item veio null na lista do JSON ("itens":[null]). O Java não valida um elemento nulo e cai num
// NullPointerException (500) ao processá-lo; o Calcular reproduz.
func (i Item) Nulo() bool { return i.nulo }

// ImpostoSeletivo é o ImpostoSeletivoInput.
type ImpostoSeletivo struct {
	CST              *string          `json:"cst,omitzero"`
	CClassTrib       *string          `json:"cClassTrib,omitzero"`
	BaseCalculo      *decimal.Decimal `json:"baseCalculo,omitzero"`
	Quantidade       *decimal.Decimal `json:"quantidade,omitzero"`
	Unidade          *string          `json:"unidade,omitzero"`
	ImpostoInformado *decimal.Decimal `json:"impostoInformado,omitzero"`
}

// TributacaoRegular é o TributacaoRegularInput.
type TributacaoRegular struct {
	CST        *string `json:"cst,omitzero"`
	CClassTrib *string `json:"cClassTrib,omitzero"`
}

// CompraGovernamental é o CompraGovernamentalInput.
type CompraGovernamental struct {
	TpEnteGov *TipoEnteGov `json:"tpEnteGov,omitzero"`
	TpOperGov *TipoOperGov `json:"tpOperGov,omitzero"`
}

// AliquotasNominais é o AliquotasNominaisInput, em pontos percentuais.
type AliquotasNominais struct {
	CBS             *decimal.Decimal     `json:"cbs,omitzero"`
	IBSEstadual     *decimal.Decimal     `json:"ibsEstadual,omitzero"`
	IBSMunicipal    *decimal.Decimal     `json:"ibsMunicipal,omitzero"`
	ImpostoSeletivo *AliquotasNominaisIS `json:"impostoSeletivo,omitzero"`
}

// AliquotasNominaisIS é o AliquotasNominaisImpostoSeletivo.
type AliquotasNominaisIS struct {
	AdValorem *decimal.Decimal `json:"adValorem,omitzero"`
	AdRem     *decimal.Decimal `json:"adRem,omitzero"`
}

// ComponentesBaseCalculo é o ComponentesBaseCalculoInput.
type ComponentesBaseCalculo struct {
	VProd       *decimal.Decimal `json:"vProd,omitzero"`
	VFrete      *decimal.Decimal `json:"vFrete,omitzero"`
	VSeg        *decimal.Decimal `json:"vSeg,omitzero"`
	VOutro      *decimal.Decimal `json:"vOutro,omitzero"`
	VII         *decimal.Decimal `json:"vII,omitzero"`
	VIS         *decimal.Decimal `json:"vIS,omitzero"`
	VDesc       *decimal.Decimal `json:"vDesc,omitzero"`
	VPIS        *decimal.Decimal `json:"vPIS,omitzero"`
	VCOFINS     *decimal.Decimal `json:"vCOFINS,omitzero"`
	VICMS       *decimal.Decimal `json:"vICMS,omitzero"`
	VICMSUFDest *decimal.Decimal `json:"vICMSUFDest,omitzero"`
	VFCP        *decimal.Decimal `json:"vFCP,omitzero"`
	VFCPUFDest  *decimal.Decimal `json:"vFCPUFDest,omitzero"`
	VICMSMono   *decimal.Decimal `json:"vICMSMono,omitzero"`
	VISSQN      *decimal.Decimal `json:"vISSQN,omitzero"`
}
