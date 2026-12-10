// SPDX-License-Identifier: MIT

package lote

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"testing"

	rtc "github.com/rwrz/calculadora-rtc-go"
	"github.com/rwrz/calculadora-rtc-go/regular"
)

// calcular lê a nota como um usuário da biblioteca e devolve o JSON publicado.
func calcular(corpo string) ([]byte, error) {
	var op regular.Operacao
	if err := json.Unmarshal([]byte(corpo), &op); err != nil {
		return nil, err
	}
	roc, _, err := rtc.Padrao().Regular().Calcular(op)
	if err != nil {
		return nil, err
	}
	return rtc.JSON(roc)
}

// TestLoteArredondamento é o Teste_LoteArredondamento do Java: nenhuma nota do lote padrão é recusada e nenhuma
// resposta viola I1–I7.
func TestLoteArredondamento(t *testing.T) {
	if testing.Short() {
		t.Skip("lote de 2000 notas")
	}
	porInvariante := map[string]int{}
	var exemplos, recusas []string
	itens := 0
	for _, n := range Gerar(SementePadrao, TamanhoPadrao) {
		corpo, err := calcular(n.Corpo)
		if err != nil {
			recusas = append(recusas, fmt.Sprintf("nota %d (%s): %v", n.Indice, n.Perfil, err))
			continue
		}
		vs, err := Verificar(corpo)
		if err != nil {
			t.Fatalf("nota %d: resposta não é JSON: %v", n.Indice, err)
		}
		itens += strings.Count(n.Corpo, `{"numero":`)
		for _, v := range vs {
			porInvariante[v.Invariante]++
			if len(exemplos) < 20 {
				exemplos = append(exemplos, fmt.Sprintf("nota %d (%s) %v", n.Indice, n.Perfil, v))
			}
		}
	}
	if len(recusas) > 0 || len(exemplos) > 0 {
		var inv []string
		for k, q := range porInvariante {
			inv = append(inv, fmt.Sprintf("%s: %d", k, q))
		}
		sort.Strings(inv)
		t.Fatalf("itens %d, recusas %d, violações %v\n%s\n%s", itens, len(recusas), inv,
			strings.Join(recusas[:min(20, len(recusas))], "\n"), strings.Join(exemplos, "\n"))
	}
	t.Logf("%d notas, %d itens, nenhuma recusa nem violação", TamanhoPadrao, itens)
}
