// SPDX-License-Identifier: MIT
// Origem: rr src/main/java/br/gov/serpro/rtc/domain/service/calculotributo/AvaliadorExpressaoAritmetica.java@1.7.3

package expressao

import (
	"fmt"

	"github.com/rwrz/calculadora-rtc-go/decimal"
)

// no é um nó da árvore: folha numérica, folha de nome ou operação binária.
type no struct {
	op       byte // 0 nas folhas
	esq, dir *no
	nome     string
	valor    decimal.Decimal
}

// Expressao é uma fórmula compilada, imutável e segura para uso concorrente.
type Expressao struct {
	texto string
	raiz  *no
	nomes []string
}

// Compilar lê a expressão. Gramática: expr = termo {(+|−) termo}; termo = fator {(*|/) fator};
// fator = número | nome | ( expr ).
func Compilar(texto string) (*Expressao, error) {
	toks, err := lexico(texto)
	if err != nil {
		return nil, err
	}
	p := &parser{toks: toks}
	raiz, err := p.expr()
	if err != nil {
		return nil, err
	}
	if p.atual().tipo != tkFim {
		return nil, fmt.Errorf("%w: sobra %q na posição %d", ErrSintaxe, p.atual().texto, p.atual().pos)
	}
	e := &Expressao{texto: texto, raiz: raiz}
	vistos := map[string]bool{}
	var coletar func(n *no)
	coletar = func(n *no) {
		if n == nil {
			return
		}
		if n.op == 0 && n.nome != "" && !vistos[n.nome] {
			vistos[n.nome] = true
			e.nomes = append(e.nomes, n.nome)
		}
		coletar(n.esq)
		coletar(n.dir)
	}
	coletar(raiz)
	return e, nil
}

// Texto é a expressão como veio da base.
func (e *Expressao) Texto() string { return e.texto }

// Variaveis lista os nomes usados, na ordem em que aparecem.
func (e *Expressao) Variaveis() []string { return append([]string(nil), e.nomes...) }

type parser struct {
	toks []token
	i    int
}

func (p *parser) atual() token { return p.toks[p.i] }

func (p *parser) expr() (*no, error) {
	esq, err := p.termo()
	if err != nil {
		return nil, err
	}
	for t := p.atual(); t.tipo == tkOp && (t.texto == "+" || t.texto == "-"); t = p.atual() {
		p.i++
		dir, err := p.termo()
		if err != nil {
			return nil, err
		}
		esq = &no{op: t.texto[0], esq: esq, dir: dir}
	}
	return esq, nil
}

func (p *parser) termo() (*no, error) {
	esq, err := p.fator()
	if err != nil {
		return nil, err
	}
	for t := p.atual(); t.tipo == tkOp && (t.texto == "*" || t.texto == "/"); t = p.atual() {
		p.i++
		dir, err := p.fator()
		if err != nil {
			return nil, err
		}
		esq = &no{op: t.texto[0], esq: esq, dir: dir}
	}
	return esq, nil
}

func (p *parser) fator() (*no, error) {
	t := p.atual()
	switch t.tipo {
	case tkNumero:
		p.i++
		v, err := decimal.LiteralJexl(t.texto)
		if err != nil {
			return nil, fmt.Errorf("%w: literal %q", ErrSintaxe, t.texto)
		}
		return &no{valor: v}, nil
	case tkNome:
		p.i++
		return &no{nome: t.texto}, nil
	case tkAbre:
		p.i++
		n, err := p.expr()
		if err != nil {
			return nil, err
		}
		if p.atual().tipo != tkFecha {
			return nil, fmt.Errorf("%w: falta ')' na posição %d", ErrSintaxe, p.atual().pos)
		}
		p.i++
		return n, nil
	}
	return nil, fmt.Errorf("%w: esperava número, nome ou '(' na posição %d", ErrSintaxe, t.pos)
}
