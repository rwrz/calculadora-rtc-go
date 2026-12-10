// SPDX-License-Identifier: MIT

package rtc

import (
	"bufio"
	"bytes"
	"encoding/json"
	"os"
	"testing"
)

// Prova 6 da F3 (a parte que roda sem o Java): a rota 7 nas respostas gravadas do oráculo. O `oraculo rota7`
// confere todos os códigos em todas as datas de fronteira.
func TestClassificacaoCbsIbsIgualARota7(t *testing.T) {
	f, err := os.Open("testdata/rr-1.7.3/consultas/rota7.jsonl")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	linhas := bufio.NewScanner(f)
	linhas.Buffer(nil, 1<<20)
	n := 0
	for linhas.Scan() {
		var l struct {
			Codigo, Data string
			Status       int
			Corpo        json.RawMessage
		}
		if err := json.Unmarshal(linhas.Bytes(), &l); err != nil {
			t.Fatal(err)
		}
		n++
		r, err := Padrao().Consulta().ClassificacaoCbsIbs(l.Codigo, l.Data)
		if l.Status != 200 {
			conferirErro(t, l.Status, l.Corpo, err)
			continue
		}
		if err != nil {
			t.Fatalf("%s %s: %v", l.Codigo, l.Data, err)
		}
		corpo, err := JSON(r)
		if err != nil || !bytes.Equal(corpo, l.Corpo) {
			t.Fatalf("%s %s\n java %s\n go   %s %v", l.Codigo, l.Data, l.Corpo, corpo, err)
		}
	}
	if n != 48 {
		t.Fatalf("%d respostas gravadas", n)
	}
}
