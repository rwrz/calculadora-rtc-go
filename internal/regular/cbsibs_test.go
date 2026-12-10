// SPDX-License-Identifier: MIT

package regular

import (
	"testing"

	"github.com/rwrz/calculadora-rtc-go/decimal"
	"github.com/rwrz/calculadora-rtc-go/internal/tabela"
	pub "github.com/rwrz/calculadora-rtc-go/regular"
)

func TestExpressaoUsaAliquota(t *testing.T) {
	for e, quero := range map[string]bool{
		"aliquota":                       true,
		"aliquota*(1-percentualReducao)": true,
		"0":                              false,
		"":                               false,
		"  ":                             false,
		"aliquotaAdRemPrincipal":         false,
		"aliquota\n":                     false, // o matches(".*...") do Java não atravessa a quebra de linha
		"x\raliquota":                    false,
	} {
		if got := expressaoUsaAliquota(&e); got != quero {
			t.Errorf("expressaoUsaAliquota(%q) = %v, quero %v", e, got, quero)
		}
	}
	if expressaoUsaAliquota(nil) {
		t.Error("nil usa alíquota")
	}
}

// baseCbsIbs serve o calcularCbsIbs de uma classificação "Sem alíquota" (que não consulta alíquota na base), com o
// tratamento e os indicadores de monofasia escolhidos pelo teste. A V0074 não tem essas combinações; os testes
// fixam o comportamento do Java para a base que vier a tê-las.
type baseCbsIbs struct {
	Base
	tt tabela.TratamentoTributario
	ct tabela.ClassificacaoTributaria
}

func (b baseCbsIbs) TratamentoTributario(int64) (tabela.TratamentoTributario, bool) { return b.tt, true }
func (b baseCbsIbs) Classificacao(int64) (tabela.ClassificacaoTributaria, bool)       { return b.ct, true }
func (b baseCbsIbs) Situacao(int64) (tabela.SituacaoTributaria, bool) {
	return tabela.SituacaoTributaria{}, true
}
func (b baseCbsIbs) SituacaoPorCodigo(string, int64, tabela.Data) (tabela.SituacaoTributaria, bool) {
	return tabela.SituacaoTributaria{IndGibscbs: 1}, true
}

func ptr(s string) *string { return &s }

func tratamento(aliquota, base, calculado string) tabela.TratamentoTributario {
	return tabela.TratamentoTributario{ExpressaoAliquota: ptr(aliquota), ExpressaoBaseCalculo: base,
		ExpressaoTributoCalculado: calculado, ExpressaoTributoDevido: "tributoCalculado"}
}

func calcularSemAliquota(t *testing.T, tt tabela.TratamentoTributario, nominal string) *saidaCbsIbs {
	t.Helper()
	b := baseCbsIbs{tt: tt, ct: tabela.ClassificacaoTributaria{Cd: "999999", TipoAliquota: "Sem alíquota"}}
	it := item{cst: "000", baseCalculo: dec("100"), quantidade: decimal.DeInt(1)}
	if nominal != "" {
		it.nominais = &pub.AliquotasNominais{CBS: dec(nominal)}
	}
	s, err := calcularCbsIbs(b, entradaCbsIbs{tributo: cbs, it: it, trat: &tratamentoDTO{}, em: "2027-01-01"})
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func igual(t *testing.T, nome string, got *decimal.Decimal, quero string) {
	t.Helper()
	if q := decimal.DeTextoOuPanico(quero); got == nil || !got.Igual(q) {
		t.Errorf("%s = %v, quero %s", nome, got, quero)
	}
}

func TestCalcularCbsIbsSemAliquota(t *testing.T) {
	// Alíquota informada com expressão que não usa "aliquota": vale a informada, em pontos percentuais.
	s := calcularSemAliquota(t, tratamento("0", "baseCalculoInformada", "baseCalculo*aliquota"), "8.8")
	igual(t, "alíquota informada", s.aliquota, "8.8000")
	igual(t, "calculado com a informada", s.tributoCalculado, "8.80")

	// Sem informada: a expressão manda, e a alíquota não é dividida por cem.
	s = calcularSemAliquota(t, tratamento("1", "baseCalculoInformada", "baseCalculo*aliquota"), "")
	igual(t, "alíquota da expressão", s.aliquota, "1")
	igual(t, "calculado pela expressão", s.tributoCalculado, "100.00")

	// Base zero guarda a escala do ValorFiscal; negativa vira o ZERO do Java.
	s = calcularSemAliquota(t, tratamento("0", "0", "0"), "")
	igual(t, "base zero", &s.baseCalculo, "0.00")
	s = calcularSemAliquota(t, tratamento("0", "0-1", "0"), "")
	igual(t, "base negativa", &s.baseCalculo, "0")
}

func TestCalcularCbsIbsDiferimento(t *testing.T) {
	com := func(pDif, vDif *string) tabela.TratamentoTributario {
		tt := tratamento("1", "baseCalculoInformada", "baseCalculo*aliquota/100")
		tt.ExpressaoPercentualDiferimento, tt.ExpressaoValorDiferimento = pDif, vDif
		return tt
	}
	// Só uma das duas expressões: sem diferimento.
	if s := calcularSemAliquota(t, com(ptr("1"), nil), ""); s.diferimento != nil {
		t.Errorf("só o percentual: diferimento %+v", s.diferimento)
	}
	if s := calcularSemAliquota(t, com(nil, ptr("1")), ""); s.diferimento != nil {
		t.Errorf("só o valor: diferimento %+v", s.diferimento)
	}
	// Diferimento total: devido zero com a escala da subtração; acima do calculado, o ZERO do Java.
	s := calcularSemAliquota(t, com(ptr("1"), ptr("tributoCalculado")), "")
	igual(t, "devido com diferimento total", s.tributoDevido, "0.00")
	s = calcularSemAliquota(t, com(ptr("1"), ptr("tributoCalculado+1")), "")
	igual(t, "devido com diferimento acima", s.tributoDevido, "0")
}

func TestCalcularCbsIbsMonofasiaSemAjustePara(t *testing.T) {
	tt := tratamento("0", "0", "0")
	for nome, ct := range map[string]tabela.ClassificacaoTributaria{
		"gMonoPadrao": {IndGmonopadrao: 1}, "gMonoReten": {IndGmonoreten: 1},
		"gMonoRet": {IndGmonoret: 1}, "gMonoDif": {IndGmonodif: 1},
	} {
		ct.TipoAliquota = "Sem alíquota"
		_, err := calcularCbsIbs(baseCbsIbs{tt: tt, ct: ct}, entradaCbsIbs{tributo: cbs, it: item{cst: "000"}, trat: &tratamentoDTO{}})
		if err == nil || err.Status != 500 {
			t.Errorf("%s: quero erro de sistema, veio %v", nome, err)
		}
	}
	tt.InPossuiMonofasia = 1
	if _, err := calcularCbsIbs(baseCbsIbs{tt: tt, ct: tabela.ClassificacaoTributaria{TipoAliquota: "Sem alíquota"}},
		entradaCbsIbs{tributo: cbs, it: item{cst: "000"}, trat: &tratamentoDTO{}}); err == nil || err.Status != 500 {
		t.Errorf("tratamento com monofasia: quero erro de sistema, veio %v", err)
	}
}

type basePadrao struct {
	Base
	linhas []tabela.AliquotaReferenciaComPadrao
}

func (b basePadrao) AliquotasPadrao(int64, *int64, *int64, tabela.Data) []tabela.AliquotaReferenciaComPadrao {
	return b.linhas
}

// TestAliquotaPadrao segue o construtor do AliquotaResultadoDTO. A V0074 não tem linha em ALIQUOTA_PADRAO: só a
// referência chega ao cálculo; o resto fica fixado aqui.
func TestAliquotaPadrao(t *testing.T) {
	linha := func(ref string, forma, padrao string) tabela.AliquotaReferenciaComPadrao {
		l := tabela.AliquotaReferenciaComPadrao{Referencia: tabela.AliquotaReferencia{Valor: *dec(ref)}}
		if padrao != "" {
			l.Padrao = &tabela.AliquotaPadrao{Valor: *dec(padrao), FormaAplicacao: forma}
		}
		return l
	}
	for _, c := range []struct {
		nome  string
		l     tabela.AliquotaReferenciaComPadrao
		quero string // "" = erro de sistema
	}{
		{"só referência", linha("8.8", "", ""), "0.088"},
		{"referência zero", linha("0", "", ""), "0.00"},
		{"referência negativa", linha("-0.01", "", ""), ""},
		{"acréscimo", linha("8.8", "ACRESCIMO", "1"), "0.098"},
		{"decréscimo", linha("8.8", "DECRESCIMO", "1"), "0.078"},
		{"decréscimo até zero", linha("1", "DECRESCIMO", "1"), "0.00"},
		{"decréscimo abaixo de zero", linha("1", "DECRESCIMO", "1.01"), ""},
		{"substituição", linha("8.8", "SUBSTITUICAO", "2"), "0.02"},
		{"substituição por zero", linha("8.8", "SUBSTITUICAO", "0"), "0.00"},
		{"padrão negativa", linha("8.8", "SUBSTITUICAO", "-1"), ""},
		{"forma vazia", linha("8.8", "", "1"), ""},
		{"forma desconhecida", linha("8.8", "OUTRA", "1"), ""},
	} {
		v, err := aliquotaPadrao(basePadrao{linhas: []tabela.AliquotaReferenciaComPadrao{c.l}}, 2, nil, nil, "2027-01-01")
		if c.quero == "" {
			if err == nil || err.Status != 500 {
				t.Errorf("%s: quero erro de sistema, veio %v %v", c.nome, v, err)
			}
			continue
		}
		if err != nil || v.Comparar(*dec(c.quero)) != 0 {
			t.Errorf("%s: %v %v, quero %s", c.nome, v, err, c.quero)
		}
	}
	uf, mun := int64(35), int64(3550308)
	_, err := aliquotaPadrao(basePadrao{}, 2, nil, nil, "2027-01-01")
	if err == nil || err.Detalhe != "Alíquota de referencia ou padrão não encontrada para o tributo com id 2, UF null, município null e data 2027-01-01" {
		t.Errorf("sem linha e sem UF: %v", err)
	}
	_, err = aliquotaPadrao(basePadrao{}, 2, &uf, &mun, "2027-01-01")
	if err == nil || err.Detalhe != "Alíquota de referencia ou padrão não encontrada para o tributo com id 2, UF 35, município 3550308 e data 2027-01-01" {
		t.Errorf("sem linha: %v", err)
	}
}
