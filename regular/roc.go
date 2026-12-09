// SPDX-License-Identifier: MIT
// Origem: rr src/main/java/br/gov/serpro/rtc/api/model/roc/ROCDomain.java@1.7.3
// Origem: rr src/main/java/br/gov/serpro/rtc/api/model/roc/ObjetoDomain.java@1.7.3
// Origem: rr src/main/java/br/gov/serpro/rtc/api/model/roc/TributosDomain.java@1.7.3
// Origem: rr src/main/java/br/gov/serpro/rtc/api/model/roc/IBSCBSDomain.java@1.7.3
// Origem: rr src/main/java/br/gov/serpro/rtc/api/model/roc/GrupoIBSCBSDomain.java@1.7.3
// Origem: rr src/main/java/br/gov/serpro/rtc/api/model/roc/IBSUFDomain.java@1.7.3
// Origem: rr src/main/java/br/gov/serpro/rtc/api/model/roc/IBSMunDomain.java@1.7.3
// Origem: rr src/main/java/br/gov/serpro/rtc/api/model/roc/CBSDomain.java@1.7.3
// Origem: rr src/main/java/br/gov/serpro/rtc/api/model/roc/MemoriaCalculoDomain.java@1.7.3
// Origem: rr src/main/java/br/gov/serpro/rtc/api/model/roc/ValoresTotaisDomain.java@1.7.3
// Origem: rr src/main/java/br/gov/serpro/rtc/api/model/roc/TributosTotaisDomain.java@1.7.3
// Origem: rr src/main/java/br/gov/serpro/rtc/api/model/roc/IBSCBSTotalDomain.java@1.7.3
// Origem: rr src/main/java/br/gov/serpro/rtc/api/model/roc/IBSTotalDomain.java@1.7.3
// Origem: rr src/main/java/br/gov/serpro/rtc/api/model/roc/IBSUFTotalDomain.java@1.7.3
// Origem: rr src/main/java/br/gov/serpro/rtc/api/model/roc/IBSMunTotalDomain.java@1.7.3
// Origem: rr src/main/java/br/gov/serpro/rtc/api/model/roc/CBSTotalDomain.java@1.7.3
// Origem: rr src/main/java/br/gov/serpro/rtc/api/model/roc/MonofasiaTotalDomain.java@1.7.3

package regular

import "github.com/rwrz/calculadora-rtc-go/decimal"

// A ordem dos campos é a do @JsonPropertyOrder; o Java omite nulos (default-property-inclusion: NON_NULL), daí o
// omitzero nos ponteiros. Na F1 só os grupos do caso T1 existem.

// ROC é o ROCDomain.
type ROC struct {
	Objetos []Objeto       `json:"objetos,omitzero"`
	Total   *ValoresTotais `json:"total,omitzero"`
}

// Objeto é o ObjetoDomain: o resultado de um item.
type Objeto struct {
	NObj            *int64    `json:"nObj,omitzero"`
	TribCalc        *Tributos `json:"tribCalc,omitzero"`
	CalculoSimulado bool      `json:"calculoSimulado"`
}

// Tributos é o TributosDomain.
type Tributos struct {
	IBSCBS *IBSCBS `json:"IBSCBS,omitzero"`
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
	VBC     *decimal.Moeda `json:"vBC,omitzero"`
	GIBSUF  *IBSUF         `json:"gIBSUF,omitzero"`
	GIBSMun *IBSMun        `json:"gIBSMun,omitzero"`
	VIBS    *decimal.Moeda `json:"vIBS,omitzero"`
	GCBS    *CBS           `json:"gCBS,omitzero"`
}

// IBSUF é o IBSUFDomain.
type IBSUF struct {
	PIBSUF decimal.Aliquota `json:"pIBSUF"`
	VIBSUF decimal.Moeda    `json:"vIBSUF"`
}

// IBSMun é o IBSMunDomain.
type IBSMun struct {
	PIBSMun decimal.Aliquota `json:"pIBSMun"`
	VIBSMun decimal.Moeda    `json:"vIBSMun"`
}

// CBS é o CBSDomain.
type CBS struct {
	PCBS decimal.Aliquota `json:"pCBS"`
	VCBS decimal.Moeda    `json:"vCBS"`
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
	IBSCBSTot *IBSCBSTotal `json:"IBSCBSTot,omitzero"`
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

// MonofasiaTotal é o MonofasiaTotalDomain.
type MonofasiaTotal struct {
	VIBSMono      decimal.Moeda `json:"vIBSMono"`
	VCBSMono      decimal.Moeda `json:"vCBSMono"`
	VIBSMonoReten decimal.Moeda `json:"vIBSMonoReten"`
	VCBSMonoReten decimal.Moeda `json:"vCBSMonoReten"`
	VIBSMonoRet   decimal.Moeda `json:"vIBSMonoRet"`
	VCBSMonoRet   decimal.Moeda `json:"vCBSMonoRet"`
}
