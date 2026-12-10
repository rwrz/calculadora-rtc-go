// SPDX-License-Identifier: MIT
// Origem: rr src/main/java/br/gov/serpro/rtc/domain/service/dadosabertos/DadosAbertosService.java@1.7.3
// Origem: rr src/main/java/br/gov/serpro/rtc/api/controller/DadosAbertosController.java@1.7.3

// Package consulta são as consultas de dados abertos da calculadora (o DadosAbertosService do Java).
package consulta

import (
	"fmt"
	"regexp"
	"time"

	pub "github.com/rwrz/calculadora-rtc-go/consulta"
	"github.com/rwrz/calculadora-rtc-go/decimal"
	"github.com/rwrz/calculadora-rtc-go/erro"
	"github.com/rwrz/calculadora-rtc-go/internal/tabela"
)

// Base são as consultas da base que as consultas de dados abertos usam.
type Base interface {
	ClassificacoesCbsIbsComTratamento(codigo string, em tabela.Data) []tabela.LinhaClassificacaoCbsIbs
	TiposDfeVigentesDaClassificacao(idClassificacao int64, em tabela.Data) []tabela.TipoDfe
}

var padraoData = regexp.MustCompile(`^[0-9]{4}-[0-9]{2}-[0-9]{2}$`)

// Data é o @RequestParam LocalDate data: obrigatório, AAAA-MM-DD (o LocalDate.parse do Spring).
func Data(data string) (tabela.Data, *erro.Erro) {
	if data == "" {
		e := erro.Novo(erro.TipoArgumentoInvalido, "Required parameter 'data' is not present.")
		e.Titulo, e.Problema = "Bad Request", ""
		return "", e
	}
	if _, err := time.Parse(time.DateOnly, data); err != nil || !padraoData.MatchString(data) {
		return "", erro.Novo(erro.TipoArgumentoInvalido, fmt.Sprintf("Parâmetro inválido [data: %s] ", data))
	}
	return tabela.Data(data), nil
}

// ClassificacaoCbsIbs é a rota 7, /classificacoes-tributarias/cbs-ibs/class-trib/{cClassTrib}: a primeira linha da
// consulta (o Java faz resultado.get(0)) com os tipos de documento vigentes, ou o 404 REG-005.
func ClassificacaoCbsIbs(b Base, codigo, data string) (pub.ClassificacaoCbsIbs, *erro.Erro) {
	em, err := Data(data)
	if err != nil {
		return pub.ClassificacaoCbsIbs{}, err
	}
	linhas := b.ClassificacoesCbsIbsComTratamento(codigo, em)
	if len(linhas) == 0 {
		return pub.ClassificacaoCbsIbs{}, erro.Novo(erro.ClassificacaoTributariaNaoEncontrada,
			fmt.Sprintf("Classificação tributária não encontrada para código %s e data %s (CBS e IBS)", codigo, em))
	}
	l := linhas[0]
	ct, tt := l.Classificacao, l.Tratamento
	tipos := []pub.TipoDfeClassificacao{}
	for _, t := range b.TiposDfeVigentesDaClassificacao(ct.Id, em) {
		tipos = append(tipos, pub.TipoDfeClassificacao{Descricao: t.Descricao, Sigla: t.Sigla, Tipo: t.Tipo})
	}
	tprbsn := ct.Tprbsn
	return pub.ClassificacaoCbsIbs{
		Codigo:                                ct.Cd,
		CreditoOperacaoAntecedente:            ct.CreditoOperacaoAntecedente,
		DataAtualizacao:                       dataLocal(ct.DataAtualizacao),
		Descricao:                             ct.Descricao,
		DescricaoTratamentoTributario:         tt.Descricao,
		ExigeGrupoDesoneracao:                 tt.InExigeGrupoDesoneracao != 0,
		IncompativelComSuspensao:              tt.InIncompativelComSuspensao != 0,
		IndicaApropriacaoCreditoAdquirenteCbs: diferenteDeZero(ct.InApropriacaoCreditosAdquirentesCbs),
		IndicaApropriacaoCreditoAdquirenteIbs: diferenteDeZero(ct.InApropriacaoCreditosAdquirentesIbs),
		IndicaCreditoPresumidoAdquirente:      diferenteDeZero(ct.InCreditoPresumidoAdquirente),
		IndicaCreditoPresumidoFornecedor:      diferenteDeZero(ct.InCreditoPresumidoFornecedor),
		Nomenclatura:                          ct.Nomenclatura,
		PercentualReducaoCbs:                  comoDouble(l.ReducaoCbs),
		PercentualReducaoIbsMun:               comoDouble(l.ReducaoIbsMun),
		PercentualReducaoIbsUf:                comoDouble(l.ReducaoIbsUf),
		PossuiPercentualReducao:               l.Situacao.IndGred != 0,
		TipoAliquota:                          ct.TipoAliquota,
		TipoReceitaBrutaSimplesNacional:       &tprbsn,
		TiposDfeClassificacao:                 tipos,
	}, nil
}

func diferenteDeZero(x *int64) bool { return x != nil && *x != 0 }

// dataLocal é o parseToLocalDate: texto que não é data vira nulo.
func dataLocal(s *string) *string {
	if s == nil || !padraoData.MatchString(*s) {
		return nil
	}
	if _, err := time.Parse(time.DateOnly, *s); err != nil {
		return nil
	}
	return s
}

// comoDouble é o convertToBigDecimal de um REAL do SQLite: BigDecimal.valueOf(double), cujo texto é o
// Double.toString. Para os percentuais da base (0 a 100, poucas casas) é o número sem zeros à direita e com ao
// menos uma casa ("60.0", "0.0", "0.365").
func comoDouble(x *decimal.Decimal) *decimal.Numero {
	if x == nil {
		return nil
	}
	d := x.TirarZeros()
	if d.Escala() < 1 {
		d = d.Arredondar(1, decimal.MeioPar)
	}
	n := decimal.Numero(d)
	return &n
}
