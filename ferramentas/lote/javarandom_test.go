// SPDX-License-Identifier: MIT

package lote

import (
	"fmt"
	"strings"
	"testing"
)

// TestJavaRandomIgualAoJava: a sequência do java.util.Random(20261117) tirada do JDK 21. O limite de 1,5 bilhão passa
// pela rejeição do nextInt (u − r + m estoura o int), que o lote nunca alcança com limites pequenos.
func TestJavaRandomIgualAoJava(t *testing.T) {
	r := novoJavaRandom(SementePadrao)
	var sb strings.Builder
	for range 6 {
		fmt.Fprintf(&sb, "%d,", r.nextInt(1_500_000_000))
	}
	for range 3 {
		fmt.Fprintf(&sb, "%d,", r.nextInt(1<<30))
	}
	for range 3 {
		fmt.Fprintf(&sb, "%d,", r.nextInt(7))
	}
	for range 3 {
		fmt.Fprintf(&sb, "%v,", r.nextBoolean())
	}
	for range 2 {
		fmt.Fprintf(&sb, "%v,", r.nextDouble())
	}
	const java = "1210885641,724127306,1457871076,1104210516,1278993091,338855156,370804801,1046657694,139897061," +
		"3,5,4,false,false,false,0.9104738984082863,0.08842301723660961,"
	if sb.String() != java {
		t.Fatalf("Go   %s\nJava %s", sb.String(), java)
	}
}

// TestMathRoundDoJava: Math.round(2.5) = 3, Math.round(0.49999999999999994) = 0, Math.round(1e15 + 0.5) =
// 1000000000000001 (JDK 21).
func TestMathRoundDoJava(t *testing.T) {
	for _, c := range []struct {
		x float64
		n int64
	}{{2.5, 3}, {0.49999999999999994, 0}, {1e15 + 0.5, 1000000000000001}, {2.4999, 2}, {7, 7}} {
		if got := mathRound(c.x); got != c.n {
			t.Errorf("mathRound(%v) = %d, Java %d", c.x, got, c.n)
		}
	}
}
