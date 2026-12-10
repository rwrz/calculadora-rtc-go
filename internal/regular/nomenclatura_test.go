// SPDX-License-Identifier: MIT

package regular

import (
	"testing"

	"github.com/rwrz/calculadora-rtc-go/internal/tabela"
)

// TestSiglasDfe confere o SiglasDFeEnum do Java 1.7.3: o nome normalizado e o rótulo do getSigla().
func TestSiglasDfe(t *testing.T) {
	enum := map[string]string{"NFEABI": "NFe ABI", "NFE": "NFe", "NFCE": "NFCe", "CTE": "CTe", "CTEOS": "CTe OS",
		"CTESIMPLIFICADO": "CT-e Simplificado", "BPE": "BPe", "BPETA": "BPe TA", "BPETM": "BPe TM", "NF3E": "NF3e",
		"NFSE": "NFSe", "NFSEVIA": "NFSe Via", "NFCOM": "NFCom", "DERE": "DERE", "DIR": "DIR", "DUIMP": "Duimp",
		"NFAG": "NFAg", "NFGAS": "NFGas"}
	if len(siglasDfe) != len(enum) {
		t.Fatalf("%d siglas, o enum tem %d", len(siglasDfe), len(enum))
	}
	for nome, rotulo := range enum {
		if !siglasDfe[nome] || siglaEnum(nome) != rotulo {
			t.Errorf("%s: reconhecida %v, rótulo %q", nome, siglasDfe[nome], siglaEnum(nome))
		}
		if siglaNormalizada(rotulo) != nome {
			t.Errorf("siglaNormalizada(%q) = %q", rotulo, siglaNormalizada(rotulo))
		}
	}
	if siglasDfe["NFX"] || siglaNormalizada(" n_f-e\t\x0B\f\r\n") != "NFE" {
		t.Error("normalização")
	}
}

// baseNomenclatura responde as consultas de NCM/NBS aplicáveis e de tipos de DF-e da classificação.
type baseNomenclatura struct {
	Base
	temNcm, ncmAplicavel, excecaoNcm, ncmSemExcecao bool
	temNbs, nbsAplicavel, excecaoNbs, nbsSemExcecao bool
	siglas                                          []string // tipos de DF-e da classificação; "?" = id sem linha
}

func (b baseNomenclatura) TemNcmAplicavel(int64, tabela.Data) bool             { return b.temNcm }
func (b baseNomenclatura) NcmAplicavel(string, int64, tabela.Data) bool        { return b.ncmAplicavel }
func (b baseNomenclatura) ExcecaoNcmAplicavel(string, int64, tabela.Data) bool { return b.excecaoNcm }
func (b baseNomenclatura) NcmAplicavelSemExcecao(string, int64, tabela.Data) bool {
	return b.ncmSemExcecao
}
func (b baseNomenclatura) TemNbsAplicavel(int64, tabela.Data) bool             { return b.temNbs }
func (b baseNomenclatura) NbsAplicavel(string, int64, tabela.Data) bool        { return b.nbsAplicavel }
func (b baseNomenclatura) ExcecaoNbsAplicavel(string, int64, tabela.Data) bool { return b.excecaoNbs }
func (b baseNomenclatura) NbsAplicavelSemExcecao(string, int64, tabela.Data) bool {
	return b.nbsSemExcecao
}
func (b baseNomenclatura) TiposDfeDaClassificacao(int64, tabela.Data) []tabela.TipoDfeClassificacao {
	var ts []tabela.TipoDfeClassificacao
	for i := range b.siglas {
		ts = append(ts, tabela.TipoDfeClassificacao{TpdfId: int64(i)})
	}
	return ts
}
func (b baseNomenclatura) TipoDfe(id int64) (tabela.TipoDfe, bool) {
	s := b.siglas[id]
	return tabela.TipoDfe{Sigla: s}, s != "?"
}

func codigoDoErro(err interface{ Error() string }) string {
	if err == nil {
		return ""
	}
	return err.Error()
}

func TestCriticarExcecoes(t *testing.T) {
	c := classificacaoDTO{codigo: "000001"}
	for _, x := range []struct {
		aplicavel, excecao, semExcecao, falha bool
	}{
		{true, false, false, false},
		{true, true, false, true},
		{true, true, true, false},
		{false, false, true, true},
	} {
		p := &processador{b: baseNomenclatura{ncmAplicavel: x.aplicavel, excecaoNcm: x.excecao, ncmSemExcecao: x.semExcecao,
			nbsAplicavel: x.aplicavel, excecaoNbs: x.excecao, nbsSemExcecao: x.semExcecao}}
		if err := p.criticarNcm("73051900", c, true); (err != nil) != x.falha {
			t.Errorf("NCM %+v: %v", x, err)
		}
		if err := p.criticarNbs("123022200", c, true); (err != nil) != x.falha {
			t.Errorf("NBS %+v: %v", x, err)
		}
	}
}

// TestValidarNomenclaturaSemTpDoc: sem tpDoc valem os anexos; NCM e NBS juntos não são criticados aqui (a recusa
// vem antes, no validarNcmNbs).
func TestValidarNomenclaturaSemTpDoc(t *testing.T) {
	recusa := &processador{b: baseNomenclatura{temNcm: true, temNbs: true}}
	c := classificacaoDTO{codigo: "000001"}
	ncm, nbs := ptr("73051900"), ptr("123022200")
	for _, x := range []struct {
		nome     string
		ncm, nbs *string
		falha    bool
	}{
		{"só NCM", ncm, nil, true},
		{"só NBS", nil, nbs, true},
		{"os dois", ncm, nbs, false},
		{"nenhum", nil, nil, true},
	} {
		if err := recusa.validarNomenclaturaCbsIbs(c, x.ncm, x.nbs); (err != nil) != x.falha {
			t.Errorf("%s: %v", x.nome, err)
		}
	}
}

func TestDeterminarNomenclatura(t *testing.T) {
	c := classificacaoDTO{codigo: "000001"}
	for _, x := range []struct {
		nome  string
		b     baseNomenclatura
		sigla string
		quero resultadoNomenclatura
	}{
		{"DF-e fora da classificação", baseNomenclatura{temNcm: true, siglas: []string{"NFCe"}}, "NFe", nomenclaturaSem},
		{"sem tipo", baseNomenclatura{temNcm: true}, "NFe", nomenclaturaSem},
		{"NF-e com NCM", baseNomenclatura{temNcm: true, siglas: []string{"CTe", "nfe"}}, "NFe", nomenclaturaNcm},
		{"NF-e sem NCM", baseNomenclatura{temNbs: true, siglas: []string{"NFe"}}, "NFe", nomenclaturaSem},
		{"NFS-e mista", baseNomenclatura{temNcm: true, temNbs: true, siglas: []string{"NFSe"}}, "NFSe", nomenclaturaMisto},
		{"NFS-e com NCM", baseNomenclatura{temNcm: true, siglas: []string{"NFSe"}}, "NFSe", nomenclaturaNcm},
		{"NFS-e com NBS", baseNomenclatura{temNbs: true, siglas: []string{"NFSe"}}, "NFSe", nomenclaturaNbs},
		{"NFS-e sem nada", baseNomenclatura{siglas: []string{"NFSe"}}, "NFSe", nomenclaturaSem},
		{"CT-e com os dois", baseNomenclatura{temNcm: true, temNbs: true, siglas: []string{"CTe"}}, "CTe", nomenclaturaSem},
	} {
		r, err := (&processador{b: x.b}).determinarNomenclatura(x.sigla, c)
		if err != nil || r != x.quero {
			t.Errorf("%s: %v %v, quero %v", x.nome, r, err, x.quero)
		}
	}
	_, err := (&processador{b: baseNomenclatura{siglas: []string{"?"}}}).determinarNomenclatura("NFe", c)
	if err == nil || err.Status != 500 {
		t.Errorf("tipo de DF-e sem linha: %v", codigoDoErro(err))
	}
}
