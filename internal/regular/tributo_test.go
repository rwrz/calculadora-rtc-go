// SPDX-License-Identifier: MIT

package regular

import (
	"testing"

	"github.com/rwrz/calculadora-rtc-go/decimal"
	"github.com/rwrz/calculadora-rtc-go/internal/tabela"
	pub "github.com/rwrz/calculadora-rtc-go/regular"
)

func dec(s string) *decimal.Decimal {
	d := decimal.DeTextoOuPanico(s)
	return &d
}

// As guardas abaixo são os NullPointerException do Java quando os três tributos não chegam juntos. Com a base
// V0074 os três sempre chegam (o corpus cruza todas as classificações e nunca separa um); o teste fixa o porte.

func TestCompraGovernamentalOsTresOuNenhum(t *testing.T) {
	com := func() *saidaCbsIbs {
		return &saidaCbsIbs{compraGov: &compraGovTributo{pAliq: dec("1"), vTrib: dec("2")}}
	}
	sem := &saidaCbsIbs{}
	if g, err := compraGovernamental(com(), com(), com()); err != nil || g == nil {
		t.Fatalf("os três com compra: %v %v", g, err)
	}
	if g, err := compraGovernamental(sem, nil, sem); err != nil || g != nil {
		t.Fatalf("nenhum com compra: %v %v", g, err)
	}
	for i, trio := range [][3]*saidaCbsIbs{
		{com(), sem, sem}, {sem, com(), sem}, {sem, sem, com()},
		{com(), com(), sem}, {nil, com(), com()}, {com(), nil, com()},
	} {
		g, err := compraGovernamental(trio[0], trio[1], trio[2])
		if err == nil || err.Status != 500 || g != nil {
			t.Errorf("trio %d: quero erro de sistema, veio %v %v", i, g, err)
		}
	}
}

func TestValoresEfetivosRecusaAliquotaNula(t *testing.T) {
	ente := pub.Uniao
	c := calculoTributo{p: &processador{ano: 2027, tpEnte: &ente}}
	for i, g := range []compraGov{
		{PAliqCBS: nil, PAliqIBSUF: dec("1"), PAliqIBSMun: dec("1")},
		{PAliqCBS: dec("1"), PAliqIBSUF: nil, PAliqIBSMun: dec("1")},
		{PAliqCBS: dec("1"), PAliqIBSUF: dec("1"), PAliqIBSMun: nil},
	} {
		if _, err := c.valoresEfetivos(&g, decimal.DeInt(0), dec("100")); err == nil || err.Status != 500 {
			t.Errorf("caso %d: quero erro de sistema, veio %v", i, err)
		}
	}
}

func TestImpactoCompraGovComDiferimento(t *testing.T) {
	saida := func(pDif string) *saidaCbsIbs {
		return &saidaCbsIbs{diferimento: &diferimento{pDif: decimal.DeTextoOuPanico(pDif)}}
	}
	if err := impactoCompraGov(saida("10"), nil, nil, dec("100")); err == nil || err.Status != 500 {
		t.Errorf("sem alíquota: %v", err)
	}
	if err := impactoCompraGov(saida("10"), dec("1"), nil, nil); err == nil || err.Status != 500 {
		t.Errorf("sem base: %v", err)
	}
	for _, c := range []struct{ pDif, devido string }{
		{"10", "0.90"},  // 1,00 − 0,10
		{"100", "0.00"}, // zero da subtração, com a escala dela
		{"150", "0"},    // negativo vira o ZERO do Java (escala 0)
	} {
		s := saida(c.pDif)
		if err := impactoCompraGov(s, dec("1"), nil, dec("100")); err != nil {
			t.Fatalf("pDif %s: %v", c.pDif, err)
		}
		if quero := decimal.DeTextoOuPanico(c.devido); s.tributoDevido == nil || !s.tributoDevido.Igual(quero) {
			t.Errorf("pDif %s: tributoDevido = %v, quero %s", c.pDif, s.tributoDevido, c.devido)
		}
	}
}

type baseTransferencia struct{ Base }

func (baseTransferencia) PercentuaisTransferenciaCbs(tabela.Data) []decimal.Decimal {
	return []decimal.Decimal{decimal.DeInt(1)}
}

// TestGrupoIBSCBSComUmTributoSo: o getGIBSCBS só devolve nulo quando os três faltam; com um só, monta o grupo
// com ele (a V0074 sempre traz os três juntos, o teste fixa o porte).
func TestGrupoIBSCBSComUmTributoSo(t *testing.T) {
	c := calculoTributo{p: &processador{b: baseTransferencia{}, em: "2026-06-01", ano: 2026}}
	if g, err := c.grupoIBSCBS(nil, nil, nil); g != nil || err != nil {
		t.Fatalf("sem tributo: %v %v", g, err)
	}
	so := &saidaCbsIbs{baseCalculo: *dec("10"), tributoDevido: dec("1")}
	g, err := c.grupoIBSCBS(so, nil, nil)
	if err != nil || g == nil || g.GCBS == nil || g.GIBSUF != nil || g.GIBSMun != nil {
		t.Fatalf("só CBS: %+v %v", g, err)
	}
	g, err = c.grupoIBSCBS(nil, nil, so)
	if err != nil || g == nil || g.GIBSMun == nil || g.GCBS != nil || g.VIBS == nil || decimal.Decimal(*g.VIBS).Comparar(decimal.DeInt(1)) != 0 {
		t.Fatalf("só IBS municipal: %+v %v", g, err)
	}
}
