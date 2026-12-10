// SPDX-License-Identifier: MIT
// Origem: rr src/main/java/br/gov/serpro/rtc/domain/service/NcmAplicavelService.java@1.7.3
// Origem: rr src/main/java/br/gov/serpro/rtc/domain/service/NbsAplicavelService.java@1.7.3
// Origem: rr src/main/java/br/gov/serpro/rtc/domain/service/ValidacaoNomenclaturaService.java@1.7.3
// Origem: rr src/main/java/br/gov/serpro/rtc/domain/service/NomenclaturaService.java@1.7.3
// Origem: rr src/main/java/br/gov/serpro/rtc/domain/model/enumeration/SiglasDFeEnum.java@1.7.3

package regular

import (
	"strings"

	"github.com/rwrz/calculadora-rtc-go/erro"
)

// siglaNormalizada é o SiglasDFeEnum.normalizarSigla: maiúsculas sem espaço, hífen ou sublinhado.
func siglaNormalizada(s string) string {
	return strings.Map(func(r rune) rune {
		if r == '-' || r == '_' || espacoRegex(r) {
			return -1
		}
		return r
	}, strings.ToUpper(s))
}

// espacoRegex é o \s do java.util.regex: [ \t\n\x0B\f\r].
func espacoRegex(r rune) bool {
	return r == ' ' || r == '\t' || r == '\n' || r == '\x0B' || r == '\f' || r == '\r'
}

// siglasDfe são os nomes do SiglasDFeEnum (o getPorSiglaNormalizada procura o nome).
var siglasDfe = map[string]bool{"NFEABI": true, "NFE": true, "NFCE": true, "CTE": true, "CTEOS": true,
	"CTESIMPLIFICADO": true, "BPE": true, "BPETA": true, "BPETM": true, "NF3E": true, "NFSE": true, "NFSEVIA": true,
	"NFCOM": true, "DERE": true, "DIR": true, "DUIMP": true, "NFAG": true, "NFGAS": true}

func ncmAplicavelNoDfe(s string) bool {
	n := siglaNormalizada(s)
	return n == "NFSE" || n == "NFE" || n == "NFCE"
}
func nbsAplicavelNoDfe(s string) bool { return siglaNormalizada(s) == "NFSE" }
func isAplicavel(s string) bool       { n := siglaNormalizada(s); return n == "NFE" || n == "NFCE" }

// resultadoNomenclatura é o NomenclaturaResultEnum.
type resultadoNomenclatura int

const (
	nomenclaturaSem resultadoNomenclatura = iota
	nomenclaturaNcm
	nomenclaturaNbs
	nomenclaturaMisto
)

// validarNomenclaturaCbsIbs é o trecho do obterTratamentoClassificacao que valida NCM/NBS: com tpDoc, a
// ValidacaoNomenclaturaService no modo PERMISSIVO; sem tpDoc, os anexos.
func (p *processador) validarNomenclaturaCbsIbs(c classificacaoDTO, ncm, nbs *string) *erro.Erro {
	if p.tipoDfe != nil {
		return p.validarNomenclatura(p.tipoDfe.Sigla, c, ncm, nbs)
	}
	if vazioOuNulo(ncm) && vazioOuNulo(nbs) {
		if err := p.validarNcmAplicavel(ncm, c); err != nil {
			return err
		}
		return p.validarNbsAplicavel(nbs, c)
	}
	if !vazioOuNulo(ncm) && vazioOuNulo(nbs) {
		return p.validarNcmAplicavel(ncm, c)
	}
	if !vazioOuNulo(nbs) && vazioOuNulo(ncm) {
		return p.validarNbsAplicavel(nbs, c)
	}
	return nil
}

// validarNcmAplicavel é o NcmAplicavelService.validarNcmAplicavel.
func (p *processador) validarNcmAplicavel(ncm *string, c classificacaoDTO) *erro.Erro {
	completo := tamanho(ncm) == 8
	tem := p.b.TemNcmAplicavel(c.id, p.em)
	if tem && !completo {
		return erro.Novo(erro.NcmCompletoNaoInformado, "NCM completo não informado")
	}
	if completo {
		return p.criticarNcm(*ncm, c, tem)
	}
	return nil
}

// criticarNcm é o criticar do NcmAplicavelService.
func (p *processador) criticarNcm(ncm string, c classificacaoDTO, tem bool) *erro.Erro {
	if !tem {
		return nil
	}
	if !p.b.NcmAplicavel(ncm, c.id, p.em) ||
		(p.b.ExcecaoNcmAplicavel(ncm, c.id, p.em) && !p.b.NcmAplicavelSemExcecao(ncm, c.id, p.em)) {
		return falha(erro.NcmNaoVinculada, "NCM de código %s não vinculada à Classificação Tributária de código %s (%s)",
			ncm, c.codigo, rotuloCbsIbs)
	}
	return nil
}

// validarNbsAplicavel é o NbsAplicavelService.validarNbsAplicavel.
func (p *processador) validarNbsAplicavel(nbs *string, c classificacaoDTO) *erro.Erro {
	completo := tamanho(nbs) == 9
	tem := p.b.TemNbsAplicavel(c.id, p.em)
	if tem && !completo {
		return erro.Novo(erro.NbsCompletoNaoInformado, "NBS completo não informado")
	}
	if completo {
		return p.criticarNbs(*nbs, c, tem)
	}
	return nil
}

// criticarNbs é o criticar do NbsAplicavelService.
func (p *processador) criticarNbs(nbs string, c classificacaoDTO, tem bool) *erro.Erro {
	if !tem {
		return nil
	}
	if !p.b.NbsAplicavel(nbs, c.id, p.em) ||
		(p.b.ExcecaoNbsAplicavel(nbs, c.id, p.em) && !p.b.NbsAplicavelSemExcecao(nbs, c.id, p.em)) {
		return falha(erro.NbsNaoVinculada, "NBS de código %s não vinculada à Classificação Tributária de código %s (%s)",
			nbs, c.codigo, rotuloCbsIbs)
	}
	return nil
}

// determinarNomenclatura é o NomenclaturaService.determinarNomenclatura (com a lista de exceção 200038 e 515001).
func (p *processador) determinarNomenclatura(sigla string, c classificacaoDTO) (resultadoNomenclatura, *erro.Erro) {
	// o serviço busca a classificação de novo pelo código; ela já foi achada, então o resultado é o mesmo
	norm := siglaNormalizada(sigla)
	compativel := false
	for _, t := range p.b.TiposDfeDaClassificacao(c.id, p.em) {
		td, ok := p.b.TipoDfe(t.TpdfId)
		if !ok {
			return 0, sistema("tipo de DF-e %d inexistente", t.TpdfId)
		}
		if siglaNormalizada(td.Sigla) == norm {
			compativel = true
			break
		}
	}
	if !compativel {
		return nomenclaturaSem, nil
	}
	ncm := p.b.TemNcmAplicavel(c.id, p.em)
	nbs := p.b.TemNbsAplicavel(c.id, p.em)
	if c.codigo == "200038" || c.codigo == "515001" {
		switch norm {
		case "NFE", "NFCE":
			return nomenclaturaNcm, nil
		case "NFSE":
			return nomenclaturaNbs, nil
		}
		return nomenclaturaSem, nil
	}
	switch {
	case ncmAplicavelNoDfe(sigla) && !nbsAplicavelNoDfe(sigla):
		if ncm {
			return nomenclaturaNcm, nil
		}
	case nbsAplicavelNoDfe(sigla):
		switch {
		case ncm && nbs:
			return nomenclaturaMisto, nil
		case ncm:
			return nomenclaturaNcm, nil
		case nbs:
			return nomenclaturaNbs, nil
		}
	}
	return nomenclaturaSem, nil
}

// validarNomenclatura é o ValidacaoNomenclaturaService.validar no modo PERMISSIVO (o único que o /regime-geral usa).
func (p *processador) validarNomenclatura(sigla string, c classificacaoDTO, ncm, nbs *string) *erro.Erro {
	norm := siglaNormalizada(sigla)
	if !siglasDfe[norm] {
		return falha(erro.SiglaDFeNaoReconhecida, "Sigla DFe inválida: %s", sigla)
	}
	r, err := p.determinarNomenclatura(sigla, c)
	if err != nil {
		return err
	}
	incompativel := func(n string) *erro.Erro {
		return falha(erro.NomenclaturaIncompativelTipoDocumento,
			"%s não permitida para a Classificação Tributária de código %s no tipo de documento %s", n, c.codigo, siglaEnum(norm))
	}
	exigirNcm := func() *erro.Erro {
		if tamanho(ncm) != 8 {
			return erro.Novo(erro.NcmCompletoNaoInformado, "NCM completo não informado")
		}
		return p.criticarNcm(*ncm, c, p.b.TemNcmAplicavel(c.id, p.em))
	}
	exigirNbs := func() *erro.Erro {
		if tamanho(nbs) != 9 {
			return erro.Novo(erro.NbsCompletoNaoInformado, "NBS completo não informado")
		}
		return p.criticarNbs(*nbs, c, p.b.TemNbsAplicavel(c.id, p.em))
	}
	switch r {
	case nomenclaturaNcm:
		if naoBranco(nbs) {
			return incompativel("NBS")
		}
		return exigirNcm()
	case nomenclaturaNbs:
		if naoBranco(ncm) {
			return incompativel("NCM")
		}
		return exigirNbs()
	case nomenclaturaMisto:
		switch {
		case naoBranco(ncm):
			return exigirNcm()
		case naoBranco(nbs):
			return exigirNbs()
		}
		return falha(erro.NomenclaturaObrigatoriaNaoInformada,
			"A Classificação Tributária de código %s exige NCM ou NBS completo para o tipo de documento %s", c.codigo, siglaEnum(norm))
	}
	// SEM
	temNcm, temNbs := naoBranco(ncm), naoBranco(nbs)
	if !temNcm && !temNbs {
		return nil
	}
	switch norm {
	case "NFSE":
		if temNcm {
			return incompativel("NCM")
		}
		return nil
	case "NFE", "NFCE":
		if temNbs {
			return incompativel("NBS")
		}
		return nil
	}
	if temNcm {
		return p.validarNcmAplicavel(ncm, c)
	}
	return p.validarNbsAplicavel(nbs, c)
}

// siglaEnum é o getSigla() do SiglasDFeEnum: o rótulo da constante, que não é a sigla da base.
func siglaEnum(norm string) string {
	return map[string]string{"NFEABI": "NFe ABI", "NFE": "NFe", "NFCE": "NFCe", "CTE": "CTe", "CTEOS": "CTe OS",
		"CTESIMPLIFICADO": "CT-e Simplificado", "BPE": "BPe", "BPETA": "BPe TA", "BPETM": "BPe TM", "NF3E": "NF3e",
		"NFSE": "NFSe", "NFSEVIA": "NFSe Via", "NFCOM": "NFCom", "DERE": "DERE", "DIR": "DIR", "DUIMP": "Duimp",
		"NFAG": "NFAg", "NFGAS": "NFGas"}[norm]
}
