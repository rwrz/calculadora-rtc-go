// SPDX-License-Identifier: MIT

package main

import (
	"encoding/json"
	"io"

	"github.com/rwrz/calculadora-rtc-go/ferramentas/lote"
)

// Lote escreve as notas do lote de arredondamento (ferramentas/lote) como linhas de corpus, para o comparar.
func Lote(w io.Writer, semente int64, notas int) error {
	enc := json.NewEncoder(w)
	for _, n := range lote.Gerar(semente, notas) {
		l := LinhaCorpus{ID: "lote-" + n.Perfil, Rota: "regime-geral", Entrada: json.RawMessage(n.Corpo)}
		if err := enc.Encode(l); err != nil {
			return err
		}
	}
	return nil
}
