// SPDX-License-Identifier: MIT

package base

import (
	"strings"
	"testing"

	"github.com/rwrz/calculadora-rtc-go/internal/tabela"
)

func TestCarregarConfereOManifesto(t *testing.T) {
	b, err := Carregar()
	if err != nil {
		t.Fatal(err)
	}
	if b.Manifesto.Base != "V0074" || b.Manifesto.RR != "1.7.3" || !strings.HasPrefix(b.Manifesto.CommitRR, "354241487cc7") {
		t.Fatalf("manifesto: %+v", b.Manifesto)
	}
	v, ok := b.UltimaVersao()
	if !ok || v.VersaoBaseDado == nil || *v.VersaoBaseDado != "V0074" {
		t.Fatalf("última versão: %+v", v)
	}
	if b2, _ := Carregar(); b2 != b {
		t.Fatal("Carregar deveria carregar uma vez só")
	}
}

func TestCarregarRecusaTSVAlterado(t *testing.T) {
	ler := func(nome string) ([]byte, error) {
		bs, err := dadosFS.ReadFile(nome)
		if nome == "dados/UF.tsv" {
			bs = append(append([]byte(nil), bs...), "99\tX\tXX\n"...)
		}
		return bs, err
	}
	if _, err := carregar(ler); err == nil || !strings.Contains(err.Error(), "UF.tsv") {
		t.Fatalf("esperava recusa do UF.tsv, veio %v", err)
	}
}

func TestCarregarRecusaManifestoComTotalErrado(t *testing.T) {
	ler := func(nome string) ([]byte, error) {
		bs, err := dadosFS.ReadFile(nome)
		if nome == "dados/MANIFESTO" {
			s := string(bs)
			i := strings.Index(s, "total\t")
			bs = []byte(s[:i] + "total\t" + strings.Repeat("0", 64) + "\n")
		}
		return bs, err
	}
	if _, err := carregar(ler); err == nil || !strings.Contains(err.Error(), "total") {
		t.Fatalf("esperava recusa do total, veio %v", err)
	}
}

// O caminho do T1: 000001 em 20/10/2026.
func TestConsultasDoT1(t *testing.T) {
	b, err := Carregar()
	if err != nil {
		t.Fatal(err)
	}
	em := tabela.Data("2026-10-20")
	cs := b.ClassificacoesCbsIbs("000001", 2, em)
	if len(cs) != 1 || cs[0].Id != 1 || cs[0].TipoAliquota != "Padrão" {
		t.Fatalf("classificação: %+v", cs)
	}
	if got := b.ClassificacoesCbsIbs("000001", 2, "2025-12-31"); len(got) != 0 {
		t.Fatalf("antes da vigência: %+v", got)
	}
	trs := b.TratamentosDaClassificacao(1, em)
	if len(trs) != 1 {
		t.Fatalf("tratamentos: %+v", trs)
	}
	tt, ok := b.TratamentoTributario(trs[0].TrtrId)
	if !ok || tt.Descricao != "Tributação integral" {
		t.Fatalf("tratamento: %+v", tt)
	}
	s, ok := b.SituacaoPorCodigo("000", 2, em)
	if !ok || s.Id != 1 || s.IndGibscbs != 1 {
		t.Fatalf("situação: %+v", s)
	}
	if _, ok := b.SituacaoPorCodigo("999", 2, em); ok {
		t.Fatal("CST 999 não existe")
	}
	uf, ok := b.UfPorSigla("sp")
	if !ok || uf != 35 {
		t.Fatalf("UF: %d %v", uf, ok)
	}
	for _, c := range []struct {
		tributo int64
		uf, mun *int64
		ref     string
	}{{2, nil, nil, "0.9"}, {3, &uf, nil, "0.1"}, {4, nil, ptr(int64(3550308)), "0.0"}} {
		as := b.AliquotasPadrao(c.tributo, c.uf, c.mun, em)
		if len(as) != 1 || as[0].Referencia.Valor.String() != c.ref || as[0].Padrao != nil {
			t.Fatalf("alíquota do tributo %d: %+v", c.tributo, as)
		}
	}
	for tb := int64(2); tb <= 4; tb++ {
		if p := b.PercentuaisReducao(1, tb, em); len(p) != 1 || p[0].Sinal() != 0 {
			t.Fatalf("redução do tributo %d: %v", tb, p)
		}
	}
	fs := b.FundamentacoesDaClassificacao(1, em)
	if len(fs) != 1 || fs[0].TextoCurto != "LC 214/2025" {
		t.Fatalf("fundamentação: %+v", fs)
	}
	if p := b.PercentuaisTransferenciaCbs(em); len(p) != 1 {
		t.Fatalf("transferência: %v", p)
	}
}

func ptr[T any](v T) *T { return &v }

func BenchmarkCarregar(b *testing.B) {
	b.ReportAllocs()
	for b.Loop() {
		if _, err := carregar(dadosFS.ReadFile); err != nil {
			b.Fatal(err)
		}
	}
}
