// SPDX-License-Identifier: MIT
// Origem: rr src/main/java/br/gov/serpro/rtc/api/model/roc/ROCDomain.java@1.7.3
// Origem: rr src/main/java/br/gov/serpro/rtc/api/model/roc/OperacaoConsumoDomain.java@1.7.3
// Origem: rr src/main/java/br/gov/serpro/rtc/api/model/roc/CompraGovernamentalDomain.java@1.7.3
// Origem: rr src/main/java/br/gov/serpro/rtc/api/model/roc/ObjetoDomain.java@1.7.3
// Origem: rr src/main/java/br/gov/serpro/rtc/api/model/roc/TributosDomain.java@1.7.3
// Origem: rr src/main/java/br/gov/serpro/rtc/api/model/roc/ImpostoSeletivoDomain.java@1.7.3
// Origem: rr src/main/java/br/gov/serpro/rtc/api/model/roc/IBSCBSDomain.java@1.7.3
// Origem: rr src/main/java/br/gov/serpro/rtc/api/model/roc/GrupoIBSCBSDomain.java@1.7.3
// Origem: rr src/main/java/br/gov/serpro/rtc/api/model/roc/IBSUFDomain.java@1.7.3
// Origem: rr src/main/java/br/gov/serpro/rtc/api/model/roc/IBSMunDomain.java@1.7.3
// Origem: rr src/main/java/br/gov/serpro/rtc/api/model/roc/CBSDomain.java@1.7.3
// Origem: rr src/main/java/br/gov/serpro/rtc/api/model/roc/DiferimentoDomain.java@1.7.3
// Origem: rr src/main/java/br/gov/serpro/rtc/api/model/roc/ReducaoAliquotaDomain.java@1.7.3
// Origem: rr src/main/java/br/gov/serpro/rtc/api/model/roc/TributacaoRegularDomain.java@1.7.3
// Origem: rr src/main/java/br/gov/serpro/rtc/api/model/roc/TributacaoCompraGovernamentalDomain.java@1.7.3
// Origem: rr src/main/java/br/gov/serpro/rtc/api/model/roc/MemoriaCalculoDomain.java@1.7.3
// Origem: rr src/main/java/br/gov/serpro/rtc/api/model/roc/ValoresTotaisDomain.java@1.7.3
// Origem: rr src/main/java/br/gov/serpro/rtc/api/model/roc/TributosTotaisDomain.java@1.7.3
// Origem: rr src/main/java/br/gov/serpro/rtc/api/model/roc/ImpostoSeletivoTotalDomain.java@1.7.3
// Origem: rr src/main/java/br/gov/serpro/rtc/api/model/roc/IBSCBSTotalDomain.java@1.7.3
// Origem: rr src/main/java/br/gov/serpro/rtc/api/model/roc/IBSTotalDomain.java@1.7.3
// Origem: rr src/main/java/br/gov/serpro/rtc/api/model/roc/IBSUFTotalDomain.java@1.7.3
// Origem: rr src/main/java/br/gov/serpro/rtc/api/model/roc/IBSMunTotalDomain.java@1.7.3
// Origem: rr src/main/java/br/gov/serpro/rtc/api/model/roc/CBSTotalDomain.java@1.7.3
// Origem: rr src/main/java/br/gov/serpro/rtc/api/model/roc/MonofasiaTotalDomain.java@1.7.3

package regular

import "github.com/rwrz/calculadora-rtc-go/decimal"

// A ordem dos campos é a do @JsonPropertyOrder; o Java omite nulos (NON_NULL), daí o omitzero nos ponteiros. O
// campo sem ponteiro é o que o Java inicializa com ZERO e que nunca fica nulo.
//
// Grupos que a 1.7.3 nunca preenche ficam de fora: gIBSCBSMono (toda monofasia dá CAL-007 antes), gTransfCred,
// gAjusteCompet, gEstornoCred, gCredPresOper, gCredPresIBSZFM, gDevTrib e indDoacao (TODO no
// CalculoTributoService). Se a Receita passar a preenchê-los, o diferencial acusa.

// ROC é o ROCDomain.
type ROC struct {
	Oper    *OperacaoConsumo `json:"oper,omitzero"`
	Objetos []Objeto         `json:"objetos,omitzero"`
	Total   *ValoresTotais   `json:"total,omitzero"`
}

// OperacaoConsumo é o OperacaoConsumoDomain: só aparece com compra governamental.
type OperacaoConsumo struct {
	GCompraGov *CompraGovernamentalSaida `json:"gCompraGov,omitzero"`
}

// CompraGovernamentalSaida é o CompraGovernamentalDomain: a entrada com o redutor vigente.
type CompraGovernamentalSaida struct {
	TpEnteGov *TipoEnteGov     `json:"tpEnteGov,omitzero"`
	PRedutor  decimal.Aliquota `json:"pRedutor"`
	TpOperGov *TipoOperGov     `json:"tpOperGov,omitzero"`
}

// Objeto é o ObjetoDomain: o resultado de um item.
type Objeto struct {
	NObj            *int64    `json:"nObj,omitzero"`
	TribCalc        *Tributos `json:"tribCalc,omitzero"`
	CalculoSimulado bool      `json:"calculoSimulado"`
}

// Tributos é o TributosDomain.
type Tributos struct {
	IS     *ImpostoSeletivoSaida `json:"IS,omitzero"`
	IBSCBS *IBSCBS               `json:"IBSCBS,omitzero"`
}

// ImpostoSeletivoSaida é o ImpostoSeletivoDomain.
type ImpostoSeletivoSaida struct {
	CSTIS          string              `json:"CSTIS"`
	CClassTribIS   string              `json:"cClassTribIS"`
	VBCIS          *decimal.Moeda      `json:"vBCIS,omitzero"`
	PIS            *decimal.Aliquota   `json:"pIS,omitzero"`
	PISEspec       *decimal.Aliquota   `json:"pISEspec,omitzero"`
	AdRemIS        *decimal.Aliquota   `json:"adRemIS,omitzero"`
	UTrib          *string             `json:"uTrib,omitzero"`
	QTrib          *decimal.Quantidade `json:"qTrib,omitzero"`
	VIS            *decimal.Moeda      `json:"vIS,omitzero"`
	MemoriaCalculo *string             `json:"memoriaCalculo,omitzero"`
}

// IBSCBS é o IBSCBSDomain.
type IBSCBS struct {
	CST            string          `json:"CST"`
	CClassTrib     string          `json:"cClassTrib"`
	GIBSCBS        *GrupoIBSCBS    `json:"gIBSCBS,omitzero"`
	MemoriaCalculo *MemoriaCalculo `json:"memoriaCalculo,omitzero"`
}

// GrupoIBSCBS é o GrupoIBSCBSDomain.
type GrupoIBSCBS struct {
	VBC            *decimal.Moeda          `json:"vBC,omitzero"`
	GIBSUF         *IBSUF                  `json:"gIBSUF,omitzero"`
	GIBSMun        *IBSMun                 `json:"gIBSMun,omitzero"`
	VIBS           *decimal.Moeda          `json:"vIBS,omitzero"`
	GCBS           *CBS                    `json:"gCBS,omitzero"`
	GTribRegular   *TributacaoRegularSaida `json:"gTribRegular,omitzero"`
	GTribCompraGov *TributacaoCompraGov    `json:"gTribCompraGov,omitzero"`
}

// IBSUF é o IBSUFDomain. pIBSUF e vIBSUF nascem ZERO, mas o cálculo pode gravar nulo neles.
type IBSUF struct {
	PIBSUF *decimal.Aliquota `json:"pIBSUF,omitzero"`
	GDif   *Diferimento      `json:"gDif,omitzero"`
	GRed   *Reducao          `json:"gRed,omitzero"`
	VIBSUF *decimal.Moeda    `json:"vIBSUF,omitzero"`
}

// IBSMun é o IBSMunDomain.
type IBSMun struct {
	PIBSMun *decimal.Aliquota `json:"pIBSMun,omitzero"`
	GDif    *Diferimento      `json:"gDif,omitzero"`
	GRed    *Reducao          `json:"gRed,omitzero"`
	VIBSMun *decimal.Moeda    `json:"vIBSMun,omitzero"`
}

// CBS é o CBSDomain.
type CBS struct {
	PCBS *decimal.Aliquota `json:"pCBS,omitzero"`
	GDif *Diferimento      `json:"gDif,omitzero"`
	GRed *Reducao          `json:"gRed,omitzero"`
	VCBS *decimal.Moeda    `json:"vCBS,omitzero"`
}

// Diferimento é o DiferimentoDomain.
type Diferimento struct {
	PDif decimal.Aliquota `json:"pDif"`
	VDif decimal.Moeda    `json:"vDif"`
}

// Reducao é o ReducaoAliquotaDomain.
type Reducao struct {
	PRedAliq  *decimal.Aliquota `json:"pRedAliq,omitzero"`
	PAliqEfet *decimal.Aliquota `json:"pAliqEfet,omitzero"`
}

// TributacaoRegularSaida é o TributacaoRegularDomain (gTribRegular).
type TributacaoRegularSaida struct {
	CSTReg             string            `json:"CSTReg"`
	CClassTribReg      string            `json:"cClassTribReg"`
	PAliqEfetRegIBSUF  *decimal.Aliquota `json:"pAliqEfetRegIBSUF,omitzero"`
	VTribRegIBSUF      *decimal.Moeda    `json:"vTribRegIBSUF,omitzero"`
	PAliqEfetRegIBSMun *decimal.Aliquota `json:"pAliqEfetRegIBSMun,omitzero"`
	VTribRegIBSMun     *decimal.Moeda    `json:"vTribRegIBSMun,omitzero"`
	PAliqEfetRegCBS    *decimal.Aliquota `json:"pAliqEfetRegCBS,omitzero"`
	VTribRegCBS        *decimal.Moeda    `json:"vTribRegCBS,omitzero"`
}

// TributacaoCompraGov é o TributacaoCompraGovernamentalDomain (gTribCompraGov).
type TributacaoCompraGov struct {
	PAliqIBSUF  *decimal.Aliquota `json:"pAliqIBSUF,omitzero"`
	VTribIBSUF  *decimal.Moeda    `json:"vTribIBSUF,omitzero"`
	PAliqIBSMun *decimal.Aliquota `json:"pAliqIBSMun,omitzero"`
	VTribIBSMun *decimal.Moeda    `json:"vTribIBSMun,omitzero"`
	PAliqCBS    *decimal.Aliquota `json:"pAliqCBS,omitzero"`
	VTribCBS    *decimal.Moeda    `json:"vTribCBS,omitzero"`
}

// MemoriaCalculo é o MemoriaCalculoDomain: o texto da memória de cálculo por tributo.
type MemoriaCalculo struct {
	CBS    *string `json:"cbs,omitzero"`
	IBSUF  *string `json:"ibsUF,omitzero"`
	IBSMun *string `json:"ibsMun,omitzero"`
}

// ValoresTotais é o ValoresTotaisDomain.
type ValoresTotais struct {
	TribCalc *TributosTotais `json:"tribCalc,omitzero"`
}

// TributosTotais é o TributosTotaisDomain.
type TributosTotais struct {
	ISTot     *ImpostoSeletivoTotal `json:"ISTot,omitzero"`
	IBSCBSTot *IBSCBSTotal          `json:"IBSCBSTot,omitzero"`
}

// ImpostoSeletivoTotal é o ImpostoSeletivoTotalDomain.
type ImpostoSeletivoTotal struct {
	VIS decimal.Moeda `json:"vIS"`
}

// IBSCBSTotal é o IBSCBSTotalDomain.
type IBSCBSTotal struct {
	VBCIBSCBS *decimal.Moeda  `json:"vBCIBSCBS,omitzero"`
	GIBS      *IBSTotal       `json:"gIBS,omitzero"`
	GCBS      *CBSTotal       `json:"gCBS,omitzero"`
	GMono     *MonofasiaTotal `json:"gMono,omitzero"`
}

// IBSTotal é o IBSTotalDomain.
type IBSTotal struct {
	GIBSUF           *IBSUFTotal    `json:"gIBSUF,omitzero"`
	GIBSMun          *IBSMunTotal   `json:"gIBSMun,omitzero"`
	VIBS             *decimal.Moeda `json:"vIBS,omitzero"`
	VCredPres        *decimal.Moeda `json:"vCredPres,omitzero"`
	VCredPresCondSus *decimal.Moeda `json:"vCredPresCondSus,omitzero"`
}

// IBSUFTotal é o IBSUFTotalDomain.
type IBSUFTotal struct {
	VDif     decimal.Moeda `json:"vDif"`
	VDevTrib decimal.Moeda `json:"vDevTrib"`
	VIBSUF   decimal.Moeda `json:"vIBSUF"`
}

// IBSMunTotal é o IBSMunTotalDomain.
type IBSMunTotal struct {
	VDif     decimal.Moeda `json:"vDif"`
	VDevTrib decimal.Moeda `json:"vDevTrib"`
	VIBSMun  decimal.Moeda `json:"vIBSMun"`
}

// CBSTotal é o CBSTotalDomain.
type CBSTotal struct {
	VDif             decimal.Moeda `json:"vDif"`
	VDevTrib         decimal.Moeda `json:"vDevTrib"`
	VCBS             decimal.Moeda `json:"vCBS"`
	VCredPres        decimal.Moeda `json:"vCredPres"`
	VCredPresCondSus decimal.Moeda `json:"vCredPresCondSus"`
}

// MonofasiaTotal é o MonofasiaTotalDomain: sai sempre (o leiaute exige), zerado na 1.7.3.
type MonofasiaTotal struct {
	VIBSMono      decimal.Moeda `json:"vIBSMono"`
	VCBSMono      decimal.Moeda `json:"vCBSMono"`
	VIBSMonoReten decimal.Moeda `json:"vIBSMonoReten"`
	VCBSMonoReten decimal.Moeda `json:"vCBSMonoReten"`
	VIBSMonoRet   decimal.Moeda `json:"vIBSMonoRet"`
	VCBSMonoRet   decimal.Moeda `json:"vCBSMonoRet"`
}
