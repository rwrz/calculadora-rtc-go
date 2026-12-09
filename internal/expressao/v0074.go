// SPDX-License-Identifier: MIT

package expressao

// ExpressoesV0074 são as 21 expressões distintas das 7 colunas de expressão do TRATAMENTO_TRIBUTARIO na base
// V0074 (o gerabase confere que todas compilam; a provaexpressao confere o resultado contra o jar 1.7.3).
var ExpressoesV0074 = []string{
	"(1-pBio)*aliquotaAdRemPrincipal+pBio*aliquotaAdRemSecundaria",
	"(baseCalculoInformada-impostoSeletivoInformado+impostoSeletivoCalculado)*(1-100/100)",
	"(pBio/(1-pBio))*quantidade*aliquotaAdRemSecundaria",
	"(variacaoPontoPercentual/100)*quantidade*(pBio/(1-pBio))*aliquotaAdRemSecundaria",
	"0",
	"1.00",
	"aliquota",
	"aliquota*(1-percentualReducao)*(1-pRedutorCompraGov/100)",
	"aliquotaAdRemPrincipal",
	"aliquotaAdRemSecundaria",
	"baseCalculo*aliquotaAdValorem+quantidade*aliquotaAdRem",
	"baseCalculo*aliquotaEfetiva",
	"baseCalculoInformada",
	"baseCalculoInformada*0.5",
	"baseCalculoInformada-impostoSeletivoInformado+impostoSeletivoCalculado",
	"quantidade",
	"quantidade*aliquota",
	"quantidade*aliquotaAdRemPrincipal",
	"quantidade*aliquotaAdRemPrincipal*(1-percentualDiferimento)",
	"tributoCalculado",
	"tributoCalculado*1.00",
}
