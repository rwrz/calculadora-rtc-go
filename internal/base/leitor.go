// SPDX-License-Identifier: MIT

package base

import (
	"bytes"
	"fmt"
	"strconv"
	"strings"

	"github.com/rwrz/calculadora-rtc-go/decimal"
	"github.com/rwrz/calculadora-rtc-go/internal/tabela"
)

// leitor percorre um TSV da base: cabeçalho conferido, \N para NULL e os escapes \t \n \r \\.
type leitor struct {
	nome   string
	resto  []byte
	campos []string
	i      int
	n      int
	err    error
}

func novoLeitor(ler func(string) ([]byte, error), nome string, cabecalho []string) (*leitor, error) {
	b, err := ler(nome)
	if err != nil {
		return nil, err
	}
	primeira, resto, _ := bytes.Cut(b, []byte{'\n'})
	if got := strings.Join(cabecalho, "\t"); string(primeira) != got {
		return nil, fmt.Errorf("%s: cabeçalho %q, esperado %q (regere os tipos com o gerabase)", nome, primeira, got)
	}
	return &leitor{nome: nome, resto: resto, n: bytes.Count(resto, []byte{'\n'})}, nil
}

func (l *leitor) linhas() int { return l.n }

func (l *leitor) proxima() bool {
	if l.err != nil || len(l.resto) == 0 {
		return false
	}
	linha, resto, _ := bytes.Cut(l.resto, []byte{'\n'})
	l.resto = resto
	l.campos = strings.Split(string(linha), "\t")
	l.i = 0
	return true
}

func (l *leitor) cru() (string, bool) {
	if l.i >= len(l.campos) {
		l.falha(fmt.Errorf("linha com %d campos", len(l.campos)))
		return "", true
	}
	s := l.campos[l.i]
	l.i++
	if s == `\N` {
		return "", true
	}
	if strings.IndexByte(s, '\\') >= 0 {
		s = desescapar(s)
	}
	return s, false
}

func desescapar(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		if s[i] == '\\' && i+1 < len(s) {
			i++
			switch s[i] {
			case 't':
				b.WriteByte('\t')
			case 'n':
				b.WriteByte('\n')
			case 'r':
				b.WriteByte('\r')
			default:
				b.WriteByte(s[i])
			}
			continue
		}
		b.WriteByte(s[i])
	}
	return b.String()
}

func (l *leitor) falha(err error) {
	if l.err == nil {
		l.err = err
	}
}

func (l *leitor) textoNulo() *string {
	s, nulo := l.cru()
	if nulo {
		return nil
	}
	return &s
}

func (l *leitor) texto() string {
	s := l.textoNulo()
	if s == nil {
		l.falha(fmt.Errorf("NULL em coluna NOT NULL"))
		return ""
	}
	return *s
}

func (l *leitor) dataNulo() *tabela.Data {
	s := l.textoNulo()
	if s == nil {
		return nil
	}
	d := tabela.Data(*s)
	return &d
}

func (l *leitor) data() tabela.Data { return tabela.Data(l.texto()) }

func (l *leitor) inteiroNulo() *int64 {
	s := l.textoNulo()
	if s == nil {
		return nil
	}
	n, err := strconv.ParseInt(*s, 10, 64)
	if err != nil {
		l.falha(err)
	}
	return &n
}

func (l *leitor) inteiro() int64 {
	n := l.inteiroNulo()
	if n == nil {
		l.falha(fmt.Errorf("NULL em coluna NOT NULL"))
		return 0
	}
	return *n
}

func (l *leitor) decimalNulo() *decimal.Decimal {
	s := l.textoNulo()
	if s == nil {
		return nil
	}
	d, err := decimal.DeTexto(*s)
	if err != nil {
		l.falha(fmt.Errorf("%q: %w", *s, err))
	}
	return &d
}

func (l *leitor) decimal() decimal.Decimal {
	d := l.decimalNulo()
	if d == nil {
		l.falha(fmt.Errorf("NULL em coluna NOT NULL"))
		return decimal.Decimal{}
	}
	return *d
}
