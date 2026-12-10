// SPDX-License-Identifier: MIT

package main

import (
	"encoding/json"
	"fmt"
	"io"
	"math/rand/v2"
	"slices"
	"time"

	"github.com/rwrz/calculadora-rtc-go/internal/base"
	"github.com/rwrz/calculadora-rtc-go/internal/tabela"
)

// idIS é o TBTO_ID do Imposto Seletivo.
const idIS = 1

// Corpus escreve o corpus gerado da base para o /regime-geral (§4.5), em linhas {"id","rota","entrada"}: cada
// classificação × datas de fronteira × tipo de documento admitido, com o resto dos eixos (base, nomenclatura,
// compra governamental, IS, nominais, tributação regular, componentes, UF) sorteado pela semente. A mesma semente
// dá o mesmo corpus.
func Corpus(w io.Writer, semente uint64) (int, error) {
	b, err := base.Carregar()
	if err != nil {
		return 0, err
	}
	g := &gerador{d: b.Dados(), r: rand.New(rand.NewPCG(semente, semente^0x9e3779b97f4a7c15))}
	g.indexar()
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	n := 0
	for _, c := range g.d.ClassificacaoTributaria {
		for _, em := range g.datas(c) {
			for _, tp := range g.tiposDoc(c) {
				n++
				op := g.operacao(c, em, tp)
				if err := enc.Encode(LinhaCorpus{ID: fmt.Sprintf("%d-%s-%s-%v", n, c.Cd, em, tp), Rota: "regime-geral", Entrada: op}); err != nil {
					return n, err
				}
			}
		}
	}
	return n, nil
}

type gerador struct {
	d          *base.Dados
	r          *rand.Rand
	cst        map[int64]string
	ncmDe      map[int64][]string
	nbsDe      map[int64][]string
	tiposDe    map[int64][]int64
	classesIS  []tabela.ClassificacaoTributaria
	desonera   map[int64]bool // classificação cujo tratamento exige o grupo de tributação regular
	tratado    map[int64]bool // tipo de documento com tratamento na calculadora
	ncms, nbss []string
}

func (g *gerador) indexar() {
	g.cst = map[int64]string{}
	for _, s := range g.d.SituacaoTributaria {
		g.cst[s.Id] = s.Cd
	}
	g.ncmDe, g.nbsDe, g.tiposDe = map[int64][]string{}, map[int64][]string{}, map[int64][]int64{}
	for _, a := range g.d.NcmAplicavel {
		g.ncmDe[a.CltrId] = append(g.ncmDe[a.CltrId], a.NcmCd)
	}
	for _, a := range g.d.NbsAplicavel {
		g.nbsDe[a.CltrId] = append(g.nbsDe[a.CltrId], a.NbsCd)
	}
	g.tratado = map[int64]bool{}
	tipo := map[int64]int64{}
	for _, t := range g.d.TipoDfe {
		tipo[t.Id] = t.Tipo
		g.tratado[t.Tipo] = g.tratado[t.Tipo] || t.BPossuiTratamentoCalculadora != 0
	}
	for _, t := range g.d.TipoDfeClassificacao {
		if !slices.Contains(g.tiposDe[t.CltrId], tipo[t.TpdfId]) {
			g.tiposDe[t.CltrId] = append(g.tiposDe[t.CltrId], tipo[t.TpdfId])
		}
	}
	exige := map[int64]bool{}
	for _, t := range g.d.TratamentoTributario {
		exige[t.Id] = t.InExigeGrupoDesoneracao != 0
	}
	g.desonera = map[int64]bool{}
	for _, t := range g.d.TratamentoClassificacao {
		g.desonera[t.CltrId] = g.desonera[t.CltrId] || exige[t.TrtrId]
	}
	sitIS := map[int64]bool{}
	for _, t := range g.d.TributoSituacaoTributaria {
		if t.TbtoId == idIS {
			sitIS[t.SitrId] = true
		}
	}
	for _, c := range g.d.ClassificacaoTributaria {
		if sitIS[c.SitrId] {
			g.classesIS = append(g.classesIS, c)
		}
	}
	for _, n := range g.d.Ncm {
		g.ncms = append(g.ncms, n.Cd)
	}
	for _, n := range g.d.Nbs {
		g.nbss = append(g.nbss, n.Cd)
	}
}

func dia(d tabela.Data, delta int) tabela.Data {
	t, err := time.Parse(time.DateOnly, string(d))
	if err != nil {
		return d
	}
	return tabela.Data(t.AddDate(0, 0, delta).Format(time.DateOnly))
}

// datas: as fixas da §4.5 mais o início e o fim da classificação, ±1 dia.
func (g *gerador) datas(c tabela.ClassificacaoTributaria) []tabela.Data {
	ds := []tabela.Data{"2026-01-01", "2026-12-31", "2027-01-01", "2033-01-01", c.InicioVigencia, dia(c.InicioVigencia, -1)}
	if c.FimVigencia != nil {
		ds = append(ds, *c.FimVigencia, dia(*c.FimVigencia, 1))
	}
	slices.Sort(ds)
	return slices.Compact(ds)
}

func (g *gerador) tiposDoc(c tabela.ClassificacaoTributaria) []any {
	ts := []any{nil}
	for _, t := range g.tiposDe[c.Id] {
		if g.tratado[t] || g.chance(0.1) {
			ts = append(ts, t)
		}
	}
	if len(ts) == 1 {
		ts = append(ts, 55)
	}
	return ts
}

func (g *gerador) um(xs []string) string { return xs[g.r.IntN(len(xs))] }

func (g *gerador) chance(p float64) bool { return g.r.Float64() < p }

var bases = []string{"0.00", "0.01", "25.00", "100", "987654.32", "9999999999999.99", "1234.5"}

var locais = []struct {
	municipio int64
	uf        string
}{{3550308, "SP"}, {4314902, "RS"}, {5300108, "DF"}, {2927408, "BA"}, {1302603, "AM"}}

func (g *gerador) item(n int, c tabela.ClassificacaoTributaria, em tabela.Data, tp any) map[string]any {
	it := map[string]any{"numero": n, "cst": g.cst[c.SitrId], "cClassTrib": c.Cd}
	base := json.RawMessage(g.um(bases))
	switch x := g.r.IntN(20); {
	case x < 14 && len(g.ncmDe[c.Id]) > 0:
		it["ncm"] = g.um(g.ncmDe[c.Id])
	case x < 14 && len(g.nbsDe[c.Id]) > 0:
		it["nbs"] = g.um(g.nbsDe[c.Id])
	case x < 17:
		it["ncm"] = g.um(g.ncms)
	case x < 19:
		it["nbs"] = g.um(g.nbss)
	}
	if tp != nil && (tp == int64(55) || tp == int64(65) || tp == 55) && g.chance(0.15) {
		it["gComponentesBC"] = map[string]any{"vProd": base, "vFrete": json.RawMessage("1.00"), "vDesc": json.RawMessage("0.50"), "vICMS": json.RawMessage("2.00")}
	} else if !g.chance(0.03) {
		it["baseCalculo"] = base
	}
	if g.chance(0.5) {
		it["quantidade"] = json.RawMessage([]string{"1", "2.5", "10", "0.0001"}[g.r.IntN(4)])
		it["unidade"] = []string{"UN", "KG", "LT", "VN", "M3"}[g.r.IntN(5)]
	}
	if em >= "2027-01-01" && g.chance(0.2) && len(g.classesIS) > 0 {
		ci := g.classesIS[g.r.IntN(len(g.classesIS))]
		is := map[string]any{"cst": g.cst[ci.SitrId], "cClassTrib": ci.Cd, "baseCalculo": base}
		if g.chance(0.5) {
			is["quantidade"] = json.RawMessage("3")
			is["unidade"] = []string{"UN", "KG", "LT"}[g.r.IntN(3)]
		}
		if g.chance(0.2) {
			is["impostoInformado"] = json.RawMessage("1.23")
		}
		it["impostoSeletivo"] = is
	}
	if (em >= "2027-01-01" && g.chance(0.95)) || g.chance(0.03) {
		an := map[string]any{"cbs": json.RawMessage("8.8"), "ibsEstadual": json.RawMessage("10.0"), "ibsMunicipal": json.RawMessage("7.7")}
		if g.chance(0.3) {
			an["impostoSeletivo"] = map[string]any{"adValorem": json.RawMessage("2.5"), "adRem": json.RawMessage("1.10")}
		}
		it["aliquotasNominais"] = an
	}
	if g.desonera[c.Id] && g.chance(0.95) || g.chance(0.03) {
		it["tributacaoRegular"] = map[string]any{"cst": "000", "cClassTrib": "000001"}
	}
	return it
}

func (g *gerador) operacao(c tabela.ClassificacaoTributaria, em tabela.Data, tp any) json.RawMessage {
	l := locais[g.r.IntN(len(locais))]
	op := map[string]any{"id": "corpus", "versao": "1.0.0", "municipio": l.municipio}
	hora := string(em) + "T10:00:00-03:00"
	if g.chance(0.1) {
		op["dataHoraEmissao"] = hora
	} else {
		op["dhFatoGerador"] = hora
	}
	switch x := g.r.IntN(20); {
	case x == 0:
	case x == 1 && g.chance(0.4):
		op["uf"] = "RJ"
	default:
		op["uf"] = l.uf
	}
	if tp != nil {
		op["tpDoc"] = tp
	}
	if g.chance(0.2) {
		cg := map[string]any{"tpEnteGov": 1 + g.r.IntN(6)}
		if g.chance(0.8) {
			cg["tpOperGov"] = 1 + g.r.IntN(2)
		}
		op["gCompraGov"] = cg
	}
	itens := []any{g.item(1, c, em, tp)}
	if g.chance(0.1) {
		outra := g.d.ClassificacaoTributaria[g.r.IntN(len(g.d.ClassificacaoTributaria))]
		itens = append(itens, g.item(3, outra, em, tp), g.item(2, c, em, tp))
	}
	op["itens"] = itens
	b, _ := json.Marshal(op)
	return b
}
