// SPDX-License-Identifier: MIT

package regular

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/rwrz/calculadora-rtc-go/decimal"
	"github.com/rwrz/calculadora-rtc-go/internal/expressao"
	"github.com/rwrz/calculadora-rtc-go/internal/tabela"
	pub "github.com/rwrz/calculadora-rtc-go/regular"
)

func d(s string) decimal.Decimal { return decimal.DeTextoOuPanico(s) }
func p[T any](v T) *T            { return &v }

// falsa é uma base em memória com as linhas do caminho do T1 (V0074); cada teste muda o que precisa.
type falsa struct {
	classificacoes []tabela.ClassificacaoTributaria
	situacoes      map[int64]tabela.SituacaoTributaria
	porCodigo      map[string]tabela.SituacaoTributaria
	tratamentos    []tabela.TratamentoClassificacao
	tributario     map[int64]tabela.TratamentoTributario
	aliquotas      map[int64][]tabela.AliquotaReferenciaComPadrao
	reducoes       []decimal.Decimal
	fundamentos    []tabela.FundamentacaoLegal
	transferencias []decimal.Decimal
	ufs            map[string]int64
	semGrupo       map[int64]bool // tributo cuja situação não tem gIBSCBS
}

func novaFalsa() *falsa {
	ct := tabela.ClassificacaoTributaria{Id: 1, Cd: "000001", SitrId: 1, TipoAliquota: "Padrão",
		MemoriaCalculo: "Norma [norma], [tratamento], base R$ [base_calculo], alíquota [aliquota_ad_valorem]%, [desconhecida]fim [quantidade] [unidade]"}
	st := tabela.SituacaoTributaria{Id: 1, Cd: "000", IndGibscbs: 1}
	ref := func(v string) []tabela.AliquotaReferenciaComPadrao {
		return []tabela.AliquotaReferenciaComPadrao{{Referencia: tabela.AliquotaReferencia{Valor: d(v)}}}
	}
	return &falsa{
		classificacoes: []tabela.ClassificacaoTributaria{ct},
		situacoes:      map[int64]tabela.SituacaoTributaria{1: st},
		porCodigo:      map[string]tabela.SituacaoTributaria{"000": st},
		tratamentos:    []tabela.TratamentoClassificacao{{Id: 1, CltrId: 1, TrtrId: 3}},
		tributario: map[int64]tabela.TratamentoTributario{3: {Id: 3, Descricao: "Tributação integral",
			ExpressaoAliquota:         p("aliquota"),
			ExpressaoAliquotaEfetiva:  p("aliquota*(1-percentualReducao)*(1-pRedutorCompraGov/100)"),
			ExpressaoBaseCalculo:      "baseCalculoInformada-impostoSeletivoInformado+impostoSeletivoCalculado",
			ExpressaoTributoCalculado: "baseCalculo*aliquotaEfetiva",
			ExpressaoTributoDevido:    "tributoCalculado",
			InPossuiPercentualReducao: 1}},
		aliquotas:      map[int64][]tabela.AliquotaReferenciaComPadrao{2: ref("0.9"), 3: ref("0.1"), 4: ref("0.0")},
		reducoes:       []decimal.Decimal{d("0.0")},
		fundamentos:    []tabela.FundamentacaoLegal{{Id: 1, TextoCurto: "LC 214/2025"}},
		transferencias: []decimal.Decimal{d("0.0")},
		ufs:            map[string]int64{"SP": 35},
	}
}

func (f *falsa) ClassificacoesCbsIbs(string, int64, tabela.Data) []tabela.ClassificacaoTributaria {
	return f.classificacoes
}
func (f *falsa) Classificacao(id int64) (tabela.ClassificacaoTributaria, bool) {
	for _, c := range f.classificacoes {
		if c.Id == id {
			return c, true
		}
	}
	return tabela.ClassificacaoTributaria{}, false
}
func (f *falsa) Situacao(id int64) (tabela.SituacaoTributaria, bool) {
	s, ok := f.situacoes[id]
	return s, ok
}
func (f *falsa) SituacaoPorCodigo(cst string, tributo int64, _ tabela.Data) (tabela.SituacaoTributaria, bool) {
	s, ok := f.porCodigo[cst]
	if f.semGrupo[tributo] {
		s.IndGibscbs = 0
	}
	return s, ok
}
func (f *falsa) TratamentosDaClassificacao(int64, tabela.Data) []tabela.TratamentoClassificacao {
	return f.tratamentos
}
func (f *falsa) TratamentoTributario(id int64) (tabela.TratamentoTributario, bool) {
	t, ok := f.tributario[id]
	return t, ok
}
func (f *falsa) AliquotasPadrao(tb int64, _, _ *int64, _ tabela.Data) []tabela.AliquotaReferenciaComPadrao {
	return f.aliquotas[tb]
}
func (f *falsa) PercentuaisReducao(int64, int64, tabela.Data) []decimal.Decimal { return f.reducoes }
func (f *falsa) FundamentacoesDaClassificacao(int64, tabela.Data) []tabela.FundamentacaoLegal {
	return f.fundamentos
}
func (f *falsa) UfPorSigla(s string) (int64, bool)                         { v, ok := f.ufs[s]; return v, ok }
func (f *falsa) PercentuaisTransferenciaCbs(tabela.Data) []decimal.Decimal { return f.transferencias }

func (f *falsa) tt(mudar func(*tabela.TratamentoTributario)) *falsa {
	t := f.tributario[3]
	mudar(&t)
	f.tributario[3] = t
	return f
}

func operacao(t *testing.T, json1 string) pub.Operacao {
	t.Helper()
	var op pub.Operacao
	if err := json.Unmarshal([]byte(json1), &op); err != nil {
		t.Fatal(err)
	}
	return op
}

const t1 = `{"dhFatoGerador":"2026-10-20T10:00:00-03:00","municipio":3550308,"uf":"SP","tpDoc":55,
	"itens":[{"numero":1,"cst":"000","cClassTrib":"000001","baseCalculo":25.0,"ncm":"84713012"}]}`

func corpo(t *testing.T, roc pub.ROC) string {
	t.Helper()
	b, err := json.Marshal(roc)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestCalcularT1ComBaseFalsa(t *testing.T) {
	roc, err := Calcular(novaFalsa(), operacao(t, t1))
	if err != nil {
		t.Fatal(err)
	}
	s := corpo(t, roc)
	for _, trecho := range []string{
		`"gIBSCBS":{"vBC":"25.00","gIBSUF":{"pIBSUF":"0.10","vIBSUF":"0.02"},"gIBSMun":{"pIBSMun":"0.00","vIBSMun":"0.00"},"vIBS":"0.02","gCBS":{"pCBS":"0.90","vCBS":"0.22"}}`,
		`"cbs":"Norma LC 214/2025, Tributação integral, base R$ 25,00, alíquota 0,90%, fim 1 UN"`,
		`"calculoSimulado":false`,
		`"total":{"tribCalc":{"IBSCBSTot":{"vBCIBSCBS":"25.00","gIBS":{"gIBSUF":{"vDif":"0.00","vDevTrib":"0.00","vIBSUF":"0.02"},"gIBSMun":{"vDif":"0.00","vDevTrib":"0.00","vIBSMun":"0.00"},"vIBS":"0.02","vCredPres":"0.00","vCredPresCondSus":"0.00"},"gCBS":{"vDif":"0.00","vDevTrib":"0.00","vCBS":"0.22","vCredPres":"0.00","vCredPresCondSus":"0.00"},"gMono":{`,
	} {
		if !strings.Contains(s, trecho) {
			t.Errorf("falta %s\nem %s", trecho, s)
		}
	}
}

// Vários itens: objetos em ordem de nObj e totais somados dos valores publicados.
func TestCalcularOrdenaItensESomaTotais(t *testing.T) {
	op := operacao(t, `{"dhFatoGerador":"2026-10-20T10:00:00Z","municipio":3550308,"uf":"SP","itens":[
		{"numero":2,"cst":"000","cClassTrib":"000001","baseCalculo":"14.00","quantidade":2,"unidade":"KG"},
		{"numero":1,"cst":"000","cClassTrib":"000001","baseCalculo":"14.00"}]}`)
	roc, err := Calcular(novaFalsa(), op)
	if err != nil {
		t.Fatal(err)
	}
	if *roc.Objetos[0].NObj != 1 || *roc.Objetos[1].NObj != 2 {
		t.Fatalf("ordem %d %d", *roc.Objetos[0].NObj, *roc.Objetos[1].NObj)
	}
	s := corpo(t, roc)
	for _, trecho := range []string{`"vCBS":"0.13"`, `"vBCIBSCBS":"28.00"`, `"vCBS":"0.26","vCredPres"`, `"vIBSUF":"0.02"},"gIBSMun"`, `"vIBS":"0.02","vCredPres"`} {
		if !strings.Contains(s, trecho) {
			t.Errorf("falta %s em %s", trecho, s)
		}
	}
}

// Com redução: a alíquota efetiva publicada (4 casas) multiplica a base publicada (2 casas).
func TestCalcularComReducaoUsaAliquotaEfetivaPublicada(t *testing.T) {
	f := novaFalsa()
	f.reducoes = []decimal.Decimal{d("60")}
	f.aliquotas[2] = []tabela.AliquotaReferenciaComPadrao{{Referencia: tabela.AliquotaReferencia{Valor: d("8.81234")}}}
	op := operacao(t, `{"dhFatoGerador":"2026-10-20T10:00:00Z","municipio":1,"uf":"SP","itens":[
		{"numero":1,"cst":"000","cClassTrib":"000001","baseCalculo":"1000000.004"}]}`)
	roc, err := Calcular(f, op)
	if err != nil {
		t.Fatal(err)
	}
	g := roc.Objetos[0].TribCalc.IBSCBS.GIBSCBS
	// 8,81234% → 8,8123% publicada; efetiva 8,8123 × 0,4 = 3,52492 → 3,5249%; 1.000.000,00 × 3,5249% = 35.249,00
	if got := decimal.Decimal(g.GCBS.PCBS).String(); got != "8.8123" {
		t.Fatalf("pCBS %s", got)
	}
	if got := decimal.Decimal(g.GCBS.VCBS).String(); got != "35249.00" {
		t.Fatalf("vCBS %s", got)
	}
	if got := decimal.Decimal(*g.VBC).String(); got != "1000000.00" {
		t.Fatalf("vBC %s", got)
	}
}

// Base negativa vira zero (o Java não recusa).
func TestBaseNegativaViraZero(t *testing.T) {
	op := operacao(t, `{"dhFatoGerador":"2026-10-20T10:00:00Z","municipio":1,"uf":"SP","itens":[
		{"numero":1,"cst":"000","cClassTrib":"000001","baseCalculo":"-5"}]}`)
	roc, err := Calcular(novaFalsa(), op)
	if err != nil {
		t.Fatal(err)
	}
	if got := decimal.Decimal(*roc.Objetos[0].TribCalc.IBSCBS.GIBSCBS.VBC); got.Sinal() != 0 {
		t.Fatalf("vBC %s", got)
	}
}

// CST sem gIBSCBS: nenhum grupo, memória com a base informada e alíquota zero.
func TestSituacaoSemGrupoIBSCBS(t *testing.T) {
	f := novaFalsa()
	f.porCodigo["000"] = tabela.SituacaoTributaria{Id: 1, Cd: "000"}
	roc, err := Calcular(f, operacao(t, t1))
	if err != nil {
		t.Fatal(err)
	}
	s := corpo(t, roc)
	if strings.Contains(s, `"gIBSCBS"`) || !strings.Contains(s, `base R$ 25,00, alíquota 0,00%`) ||
		!strings.Contains(s, `"vBCIBSCBS":"0.00"`) {
		t.Fatalf("%s", s)
	}
}

func TestMemoriaSemModeloOuSemColchete(t *testing.T) {
	f := novaFalsa()
	f.classificacoes[0].MemoriaCalculo = "  "
	roc, err := Calcular(f, operacao(t, t1))
	if err != nil {
		t.Fatal(err)
	}
	if got := *roc.Objetos[0].TribCalc.IBSCBS.MemoriaCalculo.IBSMun; got != memoriaNaoEncontrada {
		t.Fatalf("%q", got)
	}
	for modelo, esperado := range map[string]string{
		"sem chave":      "sem chave",
		"a [norma":       "a [norma",
		"[norma]]x[":     "N]x[",
		"[a][norma][b]":  "N",
		"x[]y":           "xy",
		"[norma] e fim.": "N e fim.",
	} {
		if got := substituir(modelo, map[string]string{"norma": "N"}); got != esperado {
			t.Errorf("substituir(%q) = %q, esperado %q", modelo, got, esperado)
		}
	}
}

func TestForaDoCaminhoDoT1(t *testing.T) {
	casos := map[string]struct {
		mudar func(*falsa)
		op    string
	}{
		"sem data":               {op: `{"municipio":1,"uf":"SP","itens":[{}]}`},
		"sem UF":                 {op: `{"dhFatoGerador":"2026-10-20T10:00:00Z","municipio":1,"itens":[{}]}`},
		"sem município":          {op: `{"dhFatoGerador":"2026-10-20T10:00:00Z","uf":"SP","itens":[{}]}`},
		"UF inexistente":         {op: `{"dhFatoGerador":"2026-10-20T10:00:00Z","municipio":1,"uf":"XX","itens":[{}]}`},
		"sem itens":              {op: `{"dhFatoGerador":"2026-10-20T10:00:00Z","municipio":1,"uf":"SP"}`},
		"item incompleto":        {op: `{"dhFatoGerador":"2026-10-20T10:00:00Z","municipio":1,"uf":"SP","itens":[{"numero":1}]}`},
		"sem classificação":      {mudar: func(f *falsa) { f.classificacoes = nil }},
		"CST de outra":           {op: strings.Replace(t1, `"cst":"000"`, `"cst":"010"`, 1)},
		"situação inexistente":   {mudar: func(f *falsa) { delete(f.situacoes, 1) }},
		"dois tratamentos":       {mudar: func(f *falsa) { f.tratamentos = append(f.tratamentos, f.tratamentos[0]) }},
		"tratamento inexistente": {mudar: func(f *falsa) { f.tratamentos[0].TrtrId = 99 }},
		"desoneração":            {mudar: func(f *falsa) { f.tt(func(t *tabela.TratamentoTributario) { t.InExigeGrupoDesoneracao = 1 }) }},
		"CST sem situação":       {mudar: func(f *falsa) { delete(f.porCodigo, "000") }},
		"ajuste":                 {mudar: func(f *falsa) { f.tt(func(t *tabela.TratamentoTributario) { t.InPossuiAjuste = 1 }) }},
		"monofasia":              {mudar: func(f *falsa) { f.tt(func(t *tabela.TratamentoTributario) { t.InPossuiMonofasia = 1 }) }},
		"diferimento": {mudar: func(f *falsa) {
			f.tt(func(t *tabela.TratamentoTributario) {
				t.ExpressaoPercentualDiferimento, t.ExpressaoValorDiferimento = p("1"), p("2")
			})
		}},
		"grupo mono padrão":   {mudar: func(f *falsa) { f.classificacoes[0].IndGmonopadrao = 1 }},
		"grupo mono reten":    {mudar: func(f *falsa) { f.classificacoes[0].IndGmonoreten = 1 }},
		"grupo mono ret":      {mudar: func(f *falsa) { f.classificacoes[0].IndGmonoret = 1 }},
		"grupo mono dif":      {mudar: func(f *falsa) { f.classificacoes[0].IndGmonodif = 1 }},
		"sem redução":         {mudar: func(f *falsa) { f.reducoes = nil }},
		"tipo referência":     {mudar: func(f *falsa) { f.classificacoes[0].TipoAliquota = "Uniforme nacional (referência)" }},
		"sem referência":      {mudar: func(f *falsa) { f.aliquotas[3] = nil }},
		"padrão cadastrada":   {mudar: func(f *falsa) { f.aliquotas[4][0].Padrao = &tabela.AliquotaPadrao{} }},
		"referência negativa": {mudar: func(f *falsa) { f.aliquotas[2][0].Referencia.Valor = d("-1") }},
		"sem expressão":       {mudar: func(f *falsa) { f.tt(func(t *tabela.TratamentoTributario) { t.ExpressaoAliquota = p(" ") }) }},
		"sem devido":          {mudar: func(f *falsa) { f.tt(func(t *tabela.TratamentoTributario) { t.ExpressaoTributoDevido = "" }) }},
		"grupo de redução":    {mudar: func(f *falsa) { s := f.situacoes[1]; s.IndGred = 1; f.situacoes[1] = s }},
		"sem fundamentação":   {mudar: func(f *falsa) { f.fundamentos = nil }},
		"sem transferência":   {mudar: func(f *falsa) { f.transferencias = nil }},
	}
	for nome, c := range casos {
		t.Run(nome, func(t *testing.T) {
			f := novaFalsa()
			if c.mudar != nil {
				c.mudar(f)
			}
			op := c.op
			if op == "" {
				op = t1
			}
			_, err := Calcular(f, operacao(t, op))
			if !errors.Is(err, ErrNaoPortado) {
				t.Fatalf("esperava ErrNaoPortado, veio %v", err)
			}
		})
	}
}

// 510001 é tratada como "Padrão" qualquer que seja o tipo na base (o ajuste do Java).
func TestClassificacao510001EhPadrao(t *testing.T) {
	f := novaFalsa()
	f.classificacoes[0].Cd, f.classificacoes[0].TipoAliquota = "510001", "Fixa"
	op := operacao(t, strings.Replace(t1, `"000001"`, `"510001"`, 1))
	if _, err := Calcular(f, op); err != nil {
		t.Fatal(err)
	}
}

// Erro do avaliador (expressão fora da gramática, divisão por zero) sobe como está.
func TestErroDaExpressaoSobe(t *testing.T) {
	for _, m := range []func(*tabela.TratamentoTributario){
		func(t *tabela.TratamentoTributario) { t.ExpressaoAliquota = p("aliquota +") },
		func(t *tabela.TratamentoTributario) { t.ExpressaoAliquotaEfetiva = p("aliquota/0") },
		func(t *tabela.TratamentoTributario) { t.ExpressaoBaseCalculo = "naoExiste" },
		func(t *tabela.TratamentoTributario) { t.ExpressaoTributoCalculado = "x(" },
		func(t *tabela.TratamentoTributario) { t.ExpressaoTributoDevido = "1/0" },
	} {
		_, err := Calcular(novaFalsa().tt(m), operacao(t, t1))
		if err == nil || errors.Is(err, ErrNaoPortado) {
			t.Fatalf("esperava erro do avaliador, veio %v", err)
		}
		if !errors.Is(err, expressao.ErrSintaxe) && !errors.Is(err, expressao.ErrValor) && !errors.Is(err, expressao.ErrDivisaoPorZero) {
			t.Fatalf("erro inesperado %v", err)
		}
	}
}

// Sem expressão de alíquota efetiva, o tributo calculado que precisar dela falha (variável nula vira zero:
// aliquotaEfetiva = 0, como o entry() do Java).
func TestSemAliquotaEfetivaUsaZero(t *testing.T) {
	f := novaFalsa().tt(func(t *tabela.TratamentoTributario) { t.ExpressaoAliquotaEfetiva = nil })
	roc, err := Calcular(f, operacao(t, t1))
	if err != nil {
		t.Fatal(err)
	}
	if v := decimal.Decimal(roc.Objetos[0].TribCalc.IBSCBS.GIBSCBS.GCBS.VCBS); v.Sinal() != 0 {
		t.Fatalf("vCBS %s", v)
	}
}

// Diferimento só fora do caminho com as duas expressões (isNoneBlank); com uma só, o cálculo segue.
func TestDiferimentoComUmaExpressaoSoSegue(t *testing.T) {
	for _, m := range []func(*tabela.TratamentoTributario){
		func(t *tabela.TratamentoTributario) { t.ExpressaoPercentualDiferimento = p("100") },
		func(t *tabela.TratamentoTributario) { t.ExpressaoValorDiferimento = p("tributoCalculado") },
	} {
		if _, err := Calcular(novaFalsa().tt(m), operacao(t, t1)); err != nil {
			t.Fatal(err)
		}
	}
}

// Itens com o mesmo número ficam na ordem de entrada (Stream.sorted é estável).
func TestMesmoNumeroMantemAOrdem(t *testing.T) {
	op := operacao(t, `{"dhFatoGerador":"2026-10-20T10:00:00Z","municipio":1,"uf":"SP","itens":[
		{"numero":1,"cst":"000","cClassTrib":"000001","baseCalculo":"10"},
		{"numero":1,"cst":"000","cClassTrib":"000001","baseCalculo":"20"},
		{"numero":1,"cst":"000","cClassTrib":"000001","baseCalculo":"30"}]}`)
	roc, err := Calcular(novaFalsa(), op)
	if err != nil {
		t.Fatal(err)
	}
	for i, want := range []string{"10.00", "20.00", "30.00"} {
		if got := decimal.Decimal(*roc.Objetos[i].TribCalc.IBSCBS.GIBSCBS.VBC).String(); got != want {
			t.Fatalf("objeto %d: vBC %s, esperado %s", i, got, want)
		}
	}
}

func TestItemSemCampoObrigatorio(t *testing.T) {
	for _, campo := range []string{`"numero":1,`, `"cst":"000",`, `"cClassTrib":"000001",`, `,"baseCalculo":25.0`} {
		op := operacao(t, strings.Replace(t1, campo, "", 1))
		if _, err := Calcular(novaFalsa(), op); !errors.Is(err, ErrNaoPortado) || !strings.Contains(err.Error(), "item sem") {
			t.Errorf("sem %s: %v", campo, err)
		}
	}
}

// A situação da classificação é conferida antes do cálculo: a mensagem diz o CST.
func TestSituacaoDaClassificacaoInexistente(t *testing.T) {
	f := novaFalsa()
	delete(f.situacoes, 1)
	if _, err := Calcular(f, operacao(t, t1)); err == nil || !strings.Contains(err.Error(), "CST 000") {
		t.Fatalf("%v", err)
	}
}

// Só a CBS sem gIBSCBS: o grupo sai com a base do IBS e sem gCBS; os totais da CBS ficam zerados.
func TestCBSSemGrupo(t *testing.T) {
	f := novaFalsa()
	f.semGrupo = map[int64]bool{2: true}
	roc, err := Calcular(f, operacao(t, t1))
	if err != nil {
		t.Fatal(err)
	}
	s := corpo(t, roc)
	for _, trecho := range []string{`"gIBSCBS":{"vBC":"25.00","gIBSUF":{"pIBSUF":"0.10","vIBSUF":"0.02"}`, `"vIBS":"0.02"}`,
		`"gCBS":{"vDif":"0.00","vDevTrib":"0.00","vCBS":"0.00"`, `"cbs":"Norma LC 214/2025, Tributação integral, base R$ 25,00, alíquota 0,00%`} {
		if !strings.Contains(s, trecho) {
			t.Errorf("falta %s em %s", trecho, s)
		}
	}
}

// Só o IBS municipal sem grupo: sem gIBSMun, e o total municipal zerado.
func TestIBSMunicipalSemGrupo(t *testing.T) {
	f := novaFalsa()
	f.semGrupo = map[int64]bool{4: true}
	roc, err := Calcular(f, operacao(t, t1))
	if err != nil {
		t.Fatal(err)
	}
	s := corpo(t, roc)
	if strings.Contains(s, `"gIBSMun":{"pIBSMun"`) || !strings.Contains(s, `"gIBSMun":{"vDif":"0.00","vDevTrib":"0.00","vIBSMun":"0.00"}`) {
		t.Fatalf("%s", s)
	}
}

// Só o IBS estadual tem grupo: vBC vem dele.
func TestSoIBSEstadualComGrupo(t *testing.T) {
	f := novaFalsa()
	f.semGrupo = map[int64]bool{2: true, 4: true}
	roc, err := Calcular(f, operacao(t, strings.Replace(t1, "25.0", "30", 1)))
	if err != nil {
		t.Fatal(err)
	}
	if got := decimal.Decimal(*roc.Objetos[0].TribCalc.IBSCBS.GIBSCBS.VBC).String(); got != "30.00" {
		t.Fatalf("vBC %s", got)
	}
}

// CST diferente do da classificação: recusado antes do cálculo, mesmo que o CST exista.
func TestCSTDiferenteDoDaClassificacao(t *testing.T) {
	f := novaFalsa()
	f.porCodigo["010"] = tabela.SituacaoTributaria{Id: 2, Cd: "010", IndGibscbs: 1}
	_, err := Calcular(f, operacao(t, strings.Replace(t1, `"cst":"000"`, `"cst":"010"`, 1)))
	if err == nil || !strings.Contains(err.Error(), "não é o da classificação") {
		t.Fatalf("%v", err)
	}
}
