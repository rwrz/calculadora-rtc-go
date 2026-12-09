// SPDX-License-Identifier: MIT
// Origem: rr src/main/java/br/gov/serpro/rtc/domain/service/calculotributo/AvaliadorExpressaoAritmetica.java@1.7.3

// Package expressao avalia as fórmulas do TRATAMENTO_TRIBUTARIO sem eval: a gramática é fechada (número, nome,
// + − * / e parênteses), que é tudo o que a base usa. Expressão fora dela é erro de compilação, e o gerador da
// base para. A conta segue o JEXL com a BigDecimalArithmetic da Receita.
package expressao

import (
	"errors"
	"fmt"
)

// ErrSintaxe é a expressão fora da gramática fechada.
var ErrSintaxe = errors.New("expressao: fora da gramática")

type tipoToken int

const (
	tkFim tipoToken = iota
	tkNumero
	tkNome
	tkOp
	tkAbre
	tkFecha
)

type token struct {
	tipo  tipoToken
	texto string
	pos   int
}

func letra(c byte) bool  { return c == '_' || (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') }
func digito(c byte) bool { return c >= '0' && c <= '9' }

func lexico(s string) ([]token, error) {
	var out []token
	for i := 0; i < len(s); {
		c := s[i]
		switch {
		case c == ' ' || c == '\t' || c == '\n' || c == '\r':
			i++
		case c == '+' || c == '-' || c == '*' || c == '/':
			out = append(out, token{tkOp, string(c), i})
			i++
		case c == '(':
			out = append(out, token{tkAbre, "(", i})
			i++
		case c == ')':
			out = append(out, token{tkFecha, ")", i})
			i++
		case digito(c):
			j := i
			for j < len(s) && digito(s[j]) {
				j++
			}
			if j < len(s) && s[j] == '.' {
				j++
				if j == len(s) || !digito(s[j]) {
					return nil, fmt.Errorf("%w: número sem casas na posição %d", ErrSintaxe, i)
				}
				for j < len(s) && digito(s[j]) {
					j++
				}
			}
			if j < len(s) && (letra(s[j]) || s[j] == '.') {
				return nil, fmt.Errorf("%w: número mal formado na posição %d", ErrSintaxe, i)
			}
			out = append(out, token{tkNumero, s[i:j], i})
			i = j
		case letra(c):
			j := i
			for j < len(s) && (letra(s[j]) || digito(s[j])) {
				j++
			}
			out = append(out, token{tkNome, s[i:j], i})
			i = j
		default:
			return nil, fmt.Errorf("%w: caractere %q na posição %d", ErrSintaxe, c, i)
		}
	}
	return append(out, token{tkFim, "", len(s)}), nil
}
