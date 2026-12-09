// SPDX-License-Identifier: MIT

package tabela

import "testing"

// A comparação é de texto, como no SQLite: "2026-02-01T00:00:00" é depois de "2026-02-01".
func TestDataComparaTexto(t *testing.T) {
	if !Data("2026-02-01").AteOuIgual("2026-02-01") || !Data("2026-02-01").DesdeOuIgual("2026-02-01") {
		t.Fatal("igual")
	}
	if Data("2026-02-01T00:00:00").AteOuIgual("2026-02-01") || !Data("2026-02-01T00:00:00").DesdeOuIgual("2026-02-01") {
		t.Fatal("texto com hora")
	}
	if Data("2026-02-02").AteOuIgual("2026-02-01") || Data("2026-01-31").DesdeOuIgual("2026-02-01") {
		t.Fatal("ordem")
	}
}
