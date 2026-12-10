// SPDX-License-Identifier: MIT

package lote

import (
	"crypto/sha256"
	"encoding/hex"
	"strconv"
	"testing"
)

// TestGeradorIgualAoJava: o lote padrão sai byte a byte igual ao do GeradorLoteArredondamento (rr 1.7.3),
// despejado em "indice\tperfil\tcorpo\n" por nota; o hash foi tirado do Java.
func TestGeradorIgualAoJava(t *testing.T) {
	h := sha256.New()
	for _, n := range Gerar(SementePadrao, TamanhoPadrao) {
		h.Write([]byte(strconv.Itoa(n.Indice) + "\t" + n.Perfil + "\t" + n.Corpo + "\n"))
	}
	const java = "c47d6d0c1bb29526ed34f50fcdb76bf87e3d936a41988e55ca5ab3eda53edbd3"
	if got := hex.EncodeToString(h.Sum(nil)); got != java {
		t.Fatalf("sha256 do lote = %s, o do Java é %s", got, java)
	}
}
