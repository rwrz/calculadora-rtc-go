// SPDX-License-Identifier: MIT
// Origem: rr src/main/java/br/gov/serpro/rtc/domain/service/MemoriaCalculoService.java@1.7.3
// Origem: rr src/main/java/br/gov/serpro/rtc/domain/service/token/TokenizerService.java@1.7.3
// Origem: rr src/main/java/br/gov/serpro/rtc/domain/service/token/TemplateTokenizerService.java@1.7.3
// Origem: rr src/main/java/br/gov/serpro/rtc/domain/service/token/TextToken.java@1.7.3
// Origem: rr src/main/java/br/gov/serpro/rtc/domain/service/token/TokenCacheService.java@1.7.3

package regular

import (
	"strings"

	"github.com/rwrz/calculadora-rtc-go/decimal"
	"github.com/rwrz/calculadora-rtc-go/erro"
	"github.com/rwrz/calculadora-rtc-go/internal/tabela"
)

const memoriaNaoEncontrada = "Texto de memória de cálculo não encontrado"

// fundamentacao é o FundamentacaoClassificacaoService.buscar: o texto curto da norma e o modelo da memória.
func fundamentacao(b Base, idClassificacao int64, em tabela.Data) (norma, modelo string, err *erro.Erro) {
	f, ok, err := unico(b.FundamentacoesDaClassificacao(idClassificacao, em), "FundamentacaoClassificacaoRepository.buscar")
	if err != nil {
		return "", "", err
	}
	if !ok {
		return "", "", falha(erro.FundamentacaoNaoEncontrada,
			"Fundamentação legal não encontrada para classificação tributária de id %d e data %s", idClassificacao, em)
	}
	ct, ok := b.Classificacao(idClassificacao)
	if !ok {
		return "", "", sistema("classificação %d inexistente", idClassificacao)
	}
	return f.TextoCurto, ct.MemoriaCalculo, nil
}

func moeda2(x *decimal.Decimal) string {
	if x == nil {
		return decimal.PtBR(decimal.Decimal{}, 2)
	}
	return decimal.PtBR(*x, 2)
}

func pct(x *decimal.Decimal) string {
	if x == nil {
		return moeda4(decimal.Decimal{})
	}
	return moeda4(*x)
}

// memoriaCbsIbs é o MemoriaCalculoService.gerarMemoriaCalculoCbsIbs (memória habilitada, como no perfil offline).
// Tributo nil (CST sem gIBSCBS) usa a base do item e o resto zerado.
func memoriaCbsIbs(b Base, trat *tratamentoDTO, t *saidaCbsIbs, it item, em tabela.Data) (string, *erro.Erro) {
	if t == nil {
		t = &saidaCbsIbs{}
		if it.baseCalculo != nil {
			t.baseCalculo = *it.baseCalculo
		}
	}
	norma, modelo, err := fundamentacao(b, trat.idClassificacao, em)
	if err != nil {
		return "", err
	}
	tt, ok := b.TratamentoTributario(trat.idTratamento)
	if !ok {
		return "", falha(erro.TratamentoTributarioNaoEncontrado, "Tratamento tributário com id %d não encontrado", trat.idTratamento)
	}
	var pRed *decimal.Decimal
	if t.reducao != nil {
		pRed = t.reducao.pRedAliq
	}
	var pDif, vDif *decimal.Decimal
	if t.diferimento != nil {
		pDif, vDif = &t.diferimento.pDif, &t.diferimento.vDif
	}
	valores := map[string]string{
		"norma":                  norma,
		"tratamento":             tt.Descricao,
		"base_calculo":           decimal.PtBR(t.baseCalculo, 2),
		"aliquota_ad_valorem":    pct(t.aliquota),
		"aliquota_ad_rem":        pct(nil),
		"quantidade":             it.quantidade.String(),
		"unidade":                it.unidade,
		"percentual_reducao":     pct(pRed),
		"percentual_diferimento": pct(pDif),
		"valor_diferimento":      moeda2(vDif),
		"aliquota_desoneracao":   pct(nil),
		"montante_desoneracao":   moeda2(nil),
	}
	if vazia(&modelo) {
		return memoriaNaoEncontrada, nil
	}
	return substituir(modelo, valores), nil
}

// memoriaIS é o gerarMemoriaCalculoImpostoSeletivo: grava a memória no IS.
func memoriaIS(b Base, trat *tratamentoDTO, s *saidaIS, em tabela.Data) *erro.Erro {
	norma, modelo, err := fundamentacao(b, trat.idClassificacao, em)
	if err != nil {
		return err
	}
	tt, ok := b.TratamentoTributario(trat.idTratamento)
	if !ok {
		return falha(erro.TratamentoTributarioNaoEncontrado, "Tratamento tributário com id %d não encontrado", trat.idTratamento)
	}
	q, unidade := "", ""
	if s.quantidade != nil {
		q = s.quantidade.String()
	}
	if s.unidade != nil {
		unidade = *s.unidade
	}
	vbc := s.vBCIS
	valores := map[string]string{
		"norma":               norma,
		"tratamento":          tt.Descricao,
		"base_calculo":        moeda2(&vbc),
		"aliquota_ad_valorem": pct(s.pIS),
		"aliquota_ad_rem":     pct(s.adRem),
		"quantidade":          q,
		"unidade":             unidade,
	}
	texto := memoriaNaoEncontrada
	if !vazia(&modelo) {
		texto = substituir(modelo, valores)
	}
	s.memoria = &texto
	return nil
}

// moeda4 é o formatarPercentual: "#,##0.00##".
func moeda4(x decimal.Decimal) string { return decimal.PtBR(x, 4) }

// substituir é o TokenizerService.substituirPlaceholders: troca cada [chave] pelo valor (chave desconhecida vira
// texto vazio); "[" sem "]" fica como texto.
func substituir(modelo string, valores map[string]string) string {
	if !strings.Contains(modelo, "[") {
		return modelo
	}
	var b strings.Builder
	resto := modelo
	for resto != "" {
		abre := strings.IndexByte(resto, '[')
		if abre < 0 {
			b.WriteString(resto)
			break
		}
		fecha := strings.IndexByte(resto[abre+1:], ']')
		if fecha < 0 {
			b.WriteString(resto)
			break
		}
		fecha += abre + 1
		b.WriteString(resto[:abre])
		b.WriteString(valores[resto[abre+1:fecha]])
		resto = resto[fecha+1:]
	}
	return b.String()
}
