// SPDX-License-Identifier: MIT
// Origem: rr src/main/java/br/gov/serpro/rtc/domain/service/calculotributo/AvaliadorExpressaoAritmetica.java@1.7.3
// Origem: rr src/main/java/br/gov/serpro/rtc/domain/service/calculotributo/domain/VariavelExpressao.java@1.7.3

package expressao

import (
	"errors"
	"fmt"
	"strings"

	"github.com/rwrz/calculadora-rtc-go/decimal"
)

// Nomes das variáveis aceitas nas expressões (VariavelExpressao).
const (
	BaseCalculo                = "baseCalculo"
	ImpostoSeletivoCalculado   = "impostoSeletivoCalculado"
	BaseCalculoInformada       = "baseCalculoInformada"
	ImpostoSeletivoInformado   = "impostoSeletivoInformado"
	AliquotaEfetiva            = "aliquotaEfetiva"
	Redutor                    = "redutor"
	Ajuste                     = "ajuste"
	AliquotaAdRem              = "aliquotaAdRem"
	AliquotaAdValorem          = "aliquotaAdValorem"
	AliquotaReferencia         = "aliquotaReferencia"
	AliquotaPadraoOuReferencia = "aliquotaPadraoOuReferencia"
	PercentualReducao          = "percentualReducao"
	PercentualReducaoCompraGov = "pRedutorCompraGov"
	Aliquota                   = "aliquota"
	Quantidade                 = "quantidade"
	TributoCalculado           = "tributoCalculado"
	PercentualDiferimento      = "percentualDiferimento"
	AliquotaAdRemPrincipal     = "aliquotaAdRemPrincipal"
	AliquotaAdRemSecundaria    = "aliquotaAdRemSecundaria"
	VariacaoPontoPercentual    = "variacaoPontoPercentual"
	PercentualBiocombustivel   = "pBio"
)

// Variaveis é o mapa nome → valor; nil é a variável mapeada sem valor (o null do Java).
type Variaveis map[string]*decimal.Decimal

// ErrValor é a variável ausente ou nula: no Java, JexlException ou RuntimeException("Valor não mapeado…").
var ErrValor = errors.New("expressao: valor não mapeado")

// ErrDivisaoPorZero é o ArithmeticException("Division by zero") da BigDecimalArithmetic.
var ErrDivisaoPorZero = errors.New("expressao: divisão por zero")

// Avaliar é o evaluate: se a expressão (sem espaços nas pontas) é o nome de uma variável, devolve o valor dela;
// senão, faz a conta exata (só a divisão usa o contexto de 34 dígitos). O resultado não é arredondado.
func (e *Expressao) Avaliar(vars Variaveis) (decimal.Decimal, error) {
	if v, ok := vars[strings.TrimSpace(e.texto)]; ok {
		if v == nil {
			return decimal.Decimal{}, fmt.Errorf("%w: %s", ErrValor, strings.TrimSpace(e.texto))
		}
		return *v, nil
	}
	return avaliar(e.raiz, vars)
}

func avaliar(n *no, vars Variaveis) (decimal.Decimal, error) {
	if n.op == 0 {
		if n.nome == "" {
			return n.valor, nil
		}
		v, ok := vars[n.nome]
		if !ok || v == nil {
			return decimal.Decimal{}, fmt.Errorf("%w: %s", ErrValor, n.nome)
		}
		return *v, nil
	}
	a, err := avaliar(n.esq, vars)
	if err != nil {
		return decimal.Decimal{}, err
	}
	b, err := avaliar(n.dir, vars)
	if err != nil {
		return decimal.Decimal{}, err
	}
	switch n.op {
	case '+':
		return a.Somar(b), nil
	case '-':
		return a.Subtrair(b), nil
	case '*':
		return a.Multiplicar(b), nil
	default:
		if b.Sinal() == 0 {
			return decimal.Decimal{}, ErrDivisaoPorZero
		}
		return a.Dividir(b)
	}
}
