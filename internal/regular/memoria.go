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
	"github.com/rwrz/calculadora-rtc-go/internal/tabela"
)

const memoriaNaoEncontrada = "Texto de memória de cálculo não encontrado"

// memoriaCbsIbs é o MemoriaCalculoService.gerarMemoriaCalculoCbsIbs (memória habilitada, como no perfil offline).
// Tributo nil (CST sem gIBSCBS) usa a base informada e alíquota zero.
func memoriaCbsIbs(b Base, idClassificacao, idTratamento int64, t *saidaCbsIbs, it item, em tabela.Data) (string, error) {
	base := it.baseCalculo
	var aliquota decimal.Decimal
	if t != nil {
		base = t.baseCalculo
		if t.aliquota != nil {
			aliquota = *t.aliquota
		}
	}
	fs := b.FundamentacoesDaClassificacao(idClassificacao, em)
	if len(fs) != 1 {
		return "", naoPortado("%d fundamentações da classificação %d", len(fs), idClassificacao)
	}
	ct, ok := b.Classificacao(idClassificacao)
	if !ok {
		return "", naoPortado("classificação %d inexistente", idClassificacao)
	}
	tt, ok := b.TratamentoTributario(idTratamento)
	if !ok {
		return "", naoPortado("tratamento %d inexistente", idTratamento)
	}
	zeroPct := moeda4(decimal.Decimal{})
	valores := map[string]string{
		"norma":                  fs[0].TextoCurto,
		"tratamento":             tt.Descricao,
		"base_calculo":           decimal.PtBR(base, 2),
		"aliquota_ad_valorem":    moeda4(aliquota),
		"aliquota_ad_rem":        zeroPct,
		"quantidade":             it.quantidade.String(),
		"unidade":                it.unidade,
		"percentual_reducao":     zeroPct,
		"percentual_diferimento": zeroPct,
		"valor_diferimento":      decimal.PtBR(decimal.Decimal{}, 2),
		"aliquota_desoneracao":   zeroPct,
		"montante_desoneracao":   decimal.PtBR(decimal.Decimal{}, 2),
	}
	if strings.TrimSpace(ct.MemoriaCalculo) == "" {
		return memoriaNaoEncontrada, nil
	}
	return substituir(ct.MemoriaCalculo, valores), nil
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
