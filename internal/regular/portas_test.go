// SPDX-License-Identifier: MIT

package regular

import "testing"

// TestUnico é o getSingleResult/uniqueResult do JPA: nenhum, um, ou erro de sistema com a contagem.
func TestUnico(t *testing.T) {
	if v, ok, err := unico([]int{}, "q"); v != 0 || ok || err != nil {
		t.Errorf("nenhum: %v %v %v", v, ok, err)
	}
	if v, ok, err := unico([]int{7}, "q"); v != 7 || !ok || err != nil {
		t.Errorf("um: %v %v %v", v, ok, err)
	}
	v, ok, err := unico([]int{7, 8}, "Repo.buscar")
	if v != 0 || ok || err == nil || err.Status != 500 || err.Error() != "Erro de sistema não previsto: query did not return a unique result: 2 (Repo.buscar)" {
		t.Errorf("dois: %v %v %v", v, ok, err)
	}
}
