// SPDX-License-Identifier: MIT

package regular

import (
	"testing"

	"github.com/rwrz/calculadora-rtc-go/decimal"
	"github.com/rwrz/calculadora-rtc-go/internal/tabela"
	pub "github.com/rwrz/calculadora-rtc-go/regular"
)

// TestEspacoJava confere as fronteiras do Character.isWhitespace.
func TestEspacoJava(t *testing.T) {
	for r, quero := range map[rune]bool{
		0x08: false, 0x09: true, 0x0D: true, 0x0E: false,
		0x1B: false, 0x1C: true, 0x1F: true, ' ': true, '!': false,
		' ': false, ' ': false, ' ': false, // inquebráveis
		' ': true, ' ': true, '　': true, '\u0085': false, 'a': false,
	} {
		if got := espacoJava(r); got != quero {
			t.Errorf("espacoJava(%U) = %v, quero %v", r, got, quero)
		}
	}
}

func TestTamanhoEVazio(t *testing.T) {
	if tamanho(nil) != 0 || tamanho(ptr("")) != 0 || tamanho(ptr("😀a")) != 3 {
		t.Error("tamanho")
	}
	for s, quero := range map[string]bool{"": true, " \t\n": true, "\x00 ": true, " a ": false, " ": false} {
		if got := vazioOuNulo(&s); got != quero {
			t.Errorf("vazioOuNulo(%q) = %v", s, got)
		}
	}
	if !vazioOuNulo(nil) {
		t.Error("vazioOuNulo(nil)")
	}
}

func TestTextoBase(t *testing.T) {
	for v, quero := range map[string]string{
		"25.5": "25.50", "25.50": "25.50", "25": "25.00", "25.005": "25.005", "25.0050": "25.0050", "25.550": "25.55", "-0.001": "-0.001",
	} {
		if got := textoBase(decimal.DeTextoOuPanico(v)); got != quero {
			t.Errorf("textoBase(%s) = %q, quero %q", v, got, quero)
		}
	}
}

func TestValidarQuantidadeEUnidade(t *testing.T) {
	um := decimal.DeInt(1)
	un := "KG"
	adValorem := &aliquotaIS{adValorem: dec("1")}
	adRem := &aliquotaIS{adRem: dec("1")}
	for _, c := range []struct {
		nome string
		it   item
		a    *aliquotaIS
		erro string
	}{
		{"ad valorem sem quantidade do IS", item{quantidade: um, is: &impostoSeletivo{}}, adValorem, ""},
		{"ad rem sem IS", item{quantidade: um}, adRem, ""},
		{"ad rem sem quantidade", item{quantidade: um, is: &impostoSeletivo{unidade: &un}}, adRem,
			"A quantidade do Imposto Seletivo deve ser informada para alíquota ad rem"},
		{"ad rem com quantidade zero", item{quantidade: um, is: &impostoSeletivo{quantidade: dec("0"), unidade: &un}}, adRem,
			"A quantidade do Imposto Seletivo deve ser maior do que zero para alíquota ad rem"},
		{"ad rem sem unidade", item{quantidade: um, is: &impostoSeletivo{quantidade: dec("0.0001")}}, adRem,
			"A unidade de medida do Imposto Seletivo deve ser informada para alíquota ad rem"},
		{"ad rem completo", item{quantidade: um, is: &impostoSeletivo{quantidade: dec("1"), unidade: &un}}, adRem, ""},
		{"quantidade do item zero", item{quantidade: decimal.DeInt(0)}, adValorem, "A quantidade do item deve ser maior do que zero"},
	} {
		err := validarQuantidadeEUnidade(c.it, c.a)
		switch {
		case c.erro == "" && err != nil:
			t.Errorf("%s: %v", c.nome, err)
		case c.erro != "" && (err == nil || err.Detalhe != c.erro || err.Status != 422):
			t.Errorf("%s: %v, quero %q", c.nome, err, c.erro)
		}
	}
}

// baseAliqIS responde as consultas de alíquota do IS por NCM e NBS; o resto da Base entra em pânico.
type baseAliqIS struct {
	Base
	ncmAdValorem, ncmAdRem bool
	servico                []*decimal.Decimal
	redutores              []decimal.Decimal
}

func (b baseAliqIS) ExisteNcmAdValorem(string, int64, tabela.Data) bool { return b.ncmAdValorem }
func (b baseAliqIS) AliquotaAdRemProduto(string, int64, tabela.Data) (*decimal.Decimal, string, bool) {
	return dec("2"), "LT", b.ncmAdRem
}
func (b baseAliqIS) AliquotaAdValoremProduto(string, int64, tabela.Data) (*decimal.Decimal, bool) {
	return dec("3"), b.ncmAdValorem
}
func (b baseAliqIS) ExisteNbsAdValorem(string, int64, tabela.Data) bool { return len(b.servico) > 0 }
func (b baseAliqIS) AliquotasAdValoremServico(string, int64, *int64, tabela.Data) []*decimal.Decimal {
	return b.servico
}
func (b baseAliqIS) RedutoresCompraGov(tabela.Data) []decimal.Decimal { return b.redutores }

func TestExisteIncidenciaIS(t *testing.T) {
	tudo := &processador{b: baseAliqIS{ncmAdValorem: true, servico: []*decimal.Decimal{dec("1")}}}
	soAdRem := &processador{b: baseAliqIS{ncmAdRem: true}}
	nada := &processador{b: baseAliqIS{}}
	for _, c := range []struct {
		nome     string
		p        *processador
		ncm, nbs *string
		quero    bool
	}{
		{"ncm ad valorem", tudo, ptr("73051900"), nil, true},
		{"ncm ad rem", soAdRem, ptr("73051900"), nil, true},
		{"ncm sem alíquota", nada, ptr("73051900"), nil, false},
		{"ncm de 7", tudo, ptr("7305190"), nil, false},
		{"ncm em branco de 8", tudo, ptr("        "), nil, false},
		{"nbs", tudo, nil, ptr("123022200"), true},
		{"nbs sem alíquota", nada, nil, ptr("123022200"), false},
		{"nbs de 8", tudo, nil, ptr("12302220"), false},
		{"nbs em branco de 9", tudo, nil, ptr("         "), false},
		{"ncm de 7 cai na nbs", tudo, ptr("7305190"), ptr("123022200"), true},
	} {
		if got := c.p.existeIncidenciaIS(c.ncm, c.nbs); got != c.quero {
			t.Errorf("%s: %v", c.nome, got)
		}
	}
}

func TestAnalisarAliquotaISPorServico(t *testing.T) {
	p := &processador{b: baseAliqIS{servico: []*decimal.Decimal{dec("4")}}}
	a, err := p.analisarAliquotaIS(item{nbs: ptr("123022200")})
	if err != nil || a == nil || a.adValorem == nil || a.adValorem.Comparar(*dec("4")) != 0 {
		t.Fatalf("da base: %+v %v", a, err)
	}
	it := item{nbs: ptr("123022200"), is: &impostoSeletivo{},
		nominais: &pub.AliquotasNominais{ImpostoSeletivo: &pub.AliquotasNominaisIS{AdValorem: dec("7")}}}
	a, err = p.analisarAliquotaIS(it)
	if err != nil || a == nil || a.adValorem.Comparar(*dec("7")) != 0 {
		t.Fatalf("informada vence: %+v %v", a, err)
	}
	dois := &processador{b: baseAliqIS{servico: []*decimal.Decimal{dec("4"), dec("5")}}}
	if _, err := dois.analisarAliquotaIS(item{nbs: ptr("123022200")}); err == nil || err.Status != 422 {
		t.Fatalf("duas linhas: %v", err)
	}
	if a, err := (&processador{b: baseAliqIS{}}).analisarAliquotaIS(item{nbs: ptr("123022200")}); a != nil || err != nil {
		t.Fatalf("sem linha: %+v %v", a, err)
	}
}

func TestValorRedutor(t *testing.T) {
	if v, err := (&processador{}).valorRedutor(); err != nil || v.Sinal() != 0 {
		t.Fatalf("sem ente: %v %v", v, err)
	}
	ente := pub.Uniao
	for _, c := range []struct {
		linhas []decimal.Decimal
		quero  string
	}{
		{[]decimal.Decimal{*dec("60")}, "60"},
		{nil, ""},
		{[]decimal.Decimal{*dec("60"), *dec("50")}, ""},
	} {
		v, err := (&processador{b: baseAliqIS{redutores: c.linhas}, tpEnte: &ente}).valorRedutor()
		if c.quero == "" {
			if err == nil || err.Status != 500 {
				t.Errorf("%v: quero erro de sistema, veio %v %v", c.linhas, v, err)
			}
			continue
		}
		if err != nil || v.Comparar(*dec(c.quero)) != 0 {
			t.Errorf("%v: %v %v", c.linhas, v, err)
		}
	}
}

// TestBaseDoISVemDosComponentes: sem base declarada no IS, vale a dos componentes (pela API o @NotNull do IS
// recusa antes; o serviço do Java a preenche mesmo assim).
func TestBaseDoISVemDosComponentes(t *testing.T) {
	it := item{ncm: ptr("73051900"), is: &impostoSeletivo{},
		componentes: &pub.ComponentesBaseCalculo{VProd: dec("25")}}
	tp := int64(55)
	if err := (&processador{ano: 2027, tpDoc: &tp}).validarBaseComComponentes(&it); err != nil {
		t.Fatal(err)
	}
	if it.is.baseCalculo == nil || it.is.baseCalculo.Comparar(*dec("25")) != 0 {
		t.Fatalf("base do IS = %v", it.is.baseCalculo)
	}
	declarada := dec("30")
	it.is.baseCalculo = declarada
	if err := (&processador{ano: 2027, tpDoc: &tp}).validarBaseComComponentes(&it); err == nil || it.is.baseCalculo != declarada {
		t.Fatalf("declarada divergente: %v", err)
	}
}

func TestAnalisarAliquotaISPorProduto(t *testing.T) {
	p := &processador{b: baseAliqIS{ncmAdValorem: true, ncmAdRem: true, servico: []*decimal.Decimal{dec("4")}}}
	a, err := p.analisarAliquotaIS(item{ncm: ptr("73051900")})
	if err != nil || a == nil || a.adValorem.Comparar(*dec("3")) != 0 || a.adRem.Comparar(*dec("2")) != 0 || *a.unidade != "LT" {
		t.Fatalf("produto: %+v %v", a, err)
	}
	for nome, it := range map[string]item{
		"ncm de 7":         {ncm: ptr("7305190")},
		"ncm em branco":    {ncm: ptr("        ")},
		"nbs em branco":    {nbs: ptr("         ")},
		"nbs de 8":         {nbs: ptr("12302220")},
		"sem nomenclatura": {},
	} {
		if a, err := p.analisarAliquotaIS(it); a != nil || err != nil {
			t.Errorf("%s: %+v %v", nome, a, err)
		}
	}
	a, err = p.analisarAliquotaIS(item{ncm: ptr("7305190"), nbs: ptr("123022200")})
	if err != nil || a == nil || a.adValorem.Comparar(*dec("4")) != 0 || a.adRem != nil {
		t.Fatalf("ncm de 7 cai na nbs: %+v %v", a, err)
	}
}
