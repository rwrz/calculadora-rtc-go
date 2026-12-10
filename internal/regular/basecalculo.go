// SPDX-License-Identifier: MIT
// Origem: rr src/main/java/br/gov/serpro/rtc/domain/service/basecalculo/BaseCalculoUnificadaService.java@1.7.3
// Origem: rr src/main/java/br/gov/serpro/rtc/domain/model/enumeration/basecalculo/ElementoBaseCalculo.java@1.7.3
// Origem: rr src/main/java/br/gov/serpro/rtc/api/model/input/basecalculo/ComponentesBaseCalculoInput.java@1.7.3

package regular

import (
	"github.com/rwrz/calculadora-rtc-go/decimal"
	"github.com/rwrz/calculadora-rtc-go/erro"
	pub "github.com/rwrz/calculadora-rtc-go/regular"
)

// natureza é o BaseCalculoNatureza; nenhuma é o null do Java.
type natureza int

const (
	nenhuma natureza = iota
	bem
	servico
)

// bases a que um elemento se aplica (BaseCalculoBase).
const (
	baseRG = 1 << iota
	baseIS
	baseSN
)

// elemento é uma linha do ElementoBaseCalculo.
type elemento struct {
	tag        string
	subtrai    bool
	bases      int
	natureza   natureza
	desde, ate int
	so55       bool // tiposDocumentoValidos = {55}; senão {55, 65}
	valor      func(*pub.ComponentesBaseCalculo) *decimal.Decimal
}

var elementos = []elemento{
	{"vProd", false, baseRG | baseIS | baseSN, nenhuma, 2026, 2033, false, func(c *pub.ComponentesBaseCalculo) *decimal.Decimal { return c.VProd }},
	{"vFrete", false, baseRG | baseIS | baseSN, nenhuma, 2026, 2033, false, func(c *pub.ComponentesBaseCalculo) *decimal.Decimal { return c.VFrete }},
	{"vSeg", false, baseRG | baseIS | baseSN, nenhuma, 2026, 2033, false, func(c *pub.ComponentesBaseCalculo) *decimal.Decimal { return c.VSeg }},
	{"vOutro", false, baseRG | baseIS | baseSN, nenhuma, 2026, 2033, false, func(c *pub.ComponentesBaseCalculo) *decimal.Decimal { return c.VOutro }},
	{"vII", false, baseRG | baseIS, bem, 2026, 2033, true, func(c *pub.ComponentesBaseCalculo) *decimal.Decimal { return c.VII }},
	{"vIS", false, baseRG | baseSN, nenhuma, 2027, 2033, false, func(c *pub.ComponentesBaseCalculo) *decimal.Decimal { return c.VIS }},
	{"vDesc", true, baseRG | baseIS | baseSN, nenhuma, 2026, 2033, false, func(c *pub.ComponentesBaseCalculo) *decimal.Decimal { return c.VDesc }},
	{"vPIS", true, baseRG | baseIS, nenhuma, 2026, 2026, false, func(c *pub.ComponentesBaseCalculo) *decimal.Decimal { return c.VPIS }},
	{"vCOFINS", true, baseRG | baseIS, nenhuma, 2026, 2026, false, func(c *pub.ComponentesBaseCalculo) *decimal.Decimal { return c.VCOFINS }},
	{"vICMS", true, baseRG | baseIS, bem, 2026, 2032, false, func(c *pub.ComponentesBaseCalculo) *decimal.Decimal { return c.VICMS }},
	{"vICMSUFDest", true, baseRG | baseIS, bem, 2026, 2032, true, func(c *pub.ComponentesBaseCalculo) *decimal.Decimal { return c.VICMSUFDest }},
	{"vFCP", true, baseRG | baseIS, bem, 2026, 2032, false, func(c *pub.ComponentesBaseCalculo) *decimal.Decimal { return c.VFCP }},
	{"vFCPUFDest", true, baseRG | baseIS, bem, 2026, 2032, true, func(c *pub.ComponentesBaseCalculo) *decimal.Decimal { return c.VFCPUFDest }},
	{"vICMSMono", true, baseRG | baseIS, bem, 2026, 2032, false, func(c *pub.ComponentesBaseCalculo) *decimal.Decimal { return c.VICMSMono }},
	{"vISSQN", true, baseRG | baseIS, servico, 2026, 2032, false, func(c *pub.ComponentesBaseCalculo) *decimal.Decimal { return c.VISSQN }},
}

// compoe é o campoCompoeBase.
func (e elemento) compoe(ano int, n natureza, tpDoc int64) bool {
	anoValido := ano >= e.desde && ano <= e.ate
	naturezaValida := e.natureza == nenhuma || (n != nenhuma && e.natureza == n)
	modeloValido := tpDoc == 55 || (tpDoc == 65 && !e.so55)
	return anoValido && naturezaValida && modeloValido
}

// possuiComponentes é o ComponentesBaseCalculoInput.possuiComponentes.
func possuiComponentes(c *pub.ComponentesBaseCalculo) bool {
	if c == nil {
		return false
	}
	for _, e := range elementos {
		if e.valor(c) != nil {
			return true
		}
	}
	return false
}

// basesUnificadas é o BaseCalculoUnificadaService.calcular(componentes, ano, natureza, tpDoc): as bases exatas,
// sem arredondar. Os avisos não chegam ao /regime-geral.
func basesUnificadas(c *pub.ComponentesBaseCalculo, ano int, n natureza, tpDoc *int64) (rg, is decimal.Decimal, err *erro.Erro) {
	if tpDoc == nil || (*tpDoc != 55 && *tpDoc != 65) {
		return rg, is, erro.Novo(erro.CampoInvalido, "Tipo de documento deve ser 55 (NF-e) ou 65 (NFC-e)")
	}
	var rgSoma, rgSub, isSoma, isSub decimal.Decimal
	for _, e := range elementos {
		v := e.valor(c)
		if !e.compoe(ano, n, *tpDoc) || v == nil || v.Sinal() == 0 {
			continue
		}
		switch {
		case !e.subtrai && e.bases&baseRG != 0:
			rgSoma = rgSoma.Somar(*v)
		case e.subtrai && e.bases&baseRG != 0:
			rgSub = rgSub.Somar(*v)
		}
		switch {
		case !e.subtrai && e.bases&baseIS != 0:
			isSoma = isSoma.Somar(*v)
		case e.subtrai && e.bases&baseIS != 0:
			isSub = isSub.Somar(*v)
		}
	}
	return rgSoma.Subtrair(rgSub), isSoma.Subtrair(isSub), nil
}
