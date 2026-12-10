// SPDX-License-Identifier: MIT

// Package lote porta o lote de arredondamento do Java (GeradorLoteArredondamento e
// VerificadorInvariantesArredondamento, em src/test/java/.../testesintegracao/arredondamento): as mesmas notas,
// geradas da mesma semente pelo mesmo java.util.Random, e as invariantes I1–I7 conferidas no JSON publicado.
package lote

import (
	"math"
	"math/big"
	"strconv"
	"strings"
)

// SementePadrao e TamanhoPadrao são os do Teste_LoteArredondamento.
const (
	SementePadrao = 20261117
	TamanhoPadrao = 2000
)

// Nota é um pedido do lote.
type Nota struct {
	Indice int
	Perfil string
	Corpo  string
}

type classificacao struct {
	cst, cClassTrib, ncm, reducao, fatorBase, cstRegular, cClassTribRegular string
}

func ncm(cst, cClassTrib, n, reducao string) classificacao {
	return classificacao{cst: cst, cClassTrib: cClassTrib, ncm: n, reducao: reducao, fatorBase: "1"}
}

func (c classificacao) comFatorBase(f string) classificacao { c.fatorBase = f; return c }

func (c classificacao) comRegular(cst, cClassTrib string) classificacao {
	c.cstRegular, c.cClassTribRegular = cst, cClassTrib
	return c
}

const ncmGeral = "84713012"

var classificacoesNFe = []classificacao{
	ncm("000", "000001", ncmGeral, "0"),
	ncm("000", "000001", ncmGeral, "0"),
	ncm("000", "000001", ncmGeral, "0"),
	ncm("200", "200034", "03061200", "60"),
	ncm("200", "200034", "03061200", "60"),
	ncm("200", "200030", "39269030", "60"),
	ncm("200", "200038", "31010000", "60"),
	ncm("200", "200047", ncmGeral, "40"),
	ncm("200", "200003", "10063011", "100"),
	ncm("510", "510001", ncmGeral, "0"),
	ncm("515", "515001", "31010000", "60"),
	ncm("550", "550001", ncmGeral, "0").comRegular("200", "200032"),
	ncm("550", "550001", ncmGeral, "0").comRegular("000", "000001"),
}

var classificacoesSemTpDoc = []classificacao{
	ncm("000", "000001", ncmGeral, "0"),
	ncm("200", "200052", ncmGeral, "30"),
	ncm("200", "200047", ncmGeral, "40"),
	ncm("200", "200046", ncmGeral, "50"),
	ncm("200", "200045", ncmGeral, "60"),
	ncm("200", "200027", ncmGeral, "70"),
	ncm("200", "200026", ncmGeral, "80"),
	ncm("222", "222001", ncmGeral, "0").comFatorBase("0.5"),
	ncm("222", "222001", ncmGeral, "0").comFatorBase("0.5"),
	ncm("510", "510001", ncmGeral, "0"),
}

var locais = [][2]string{{"3550308", "SP"}, {"4313409", "RS"}, {"1200013", "AC"}}

var anosCompraGov = []int{2027, 2028, 2029, 2030, 2031, 2032, 2033}

// entesCompraGov: União, Estado e Município com o mesmo peso; DF, consórcio e Comitê Gestor com peso menor.
var entesCompraGov = []int{1, 1, 1, 2, 2, 2, 4, 4, 4, 3, 5, 6}

// Gerar devolve as quantidade primeiras notas do lote da semente.
func Gerar(semente int64, quantidade int) []Nota {
	notas := make([]Nota, quantidade)
	for i := range notas {
		notas[i] = GerarNota(semente, i)
	}
	return notas
}

// GerarNota devolve a nota de índice indice do lote da semente (cada nota tem a sua semente derivada).
func GerarNota(semente int64, indice int) Nota {
	r := novoJavaRandom(semente*1_000_003 + int64(indice))
	sorteio := r.nextInt(100)
	switch {
	case sorteio < 30:
		return nota(indice, "2026-banco", r, 2026, true, classificacoesNFe, false, 0)
	case sorteio < 60:
		return nota(indice, "2027-informada", r, 2027, true, classificacoesNFe, false, 0)
	case sorteio < 80:
		ano := anosCompraGov[r.nextInt(int32(len(anosCompraGov)))]
		ente := entesCompraGov[r.nextInt(int32(len(entesCompraGov)))]
		perfil := "compra-gov-" + strconv.Itoa(ano) + "-ente" + strconv.Itoa(ente)
		return nota(indice, perfil, r, ano, true, classificacoesNFe, false, ente)
	case sorteio < 90:
		ano := 2027
		if r.nextBoolean() {
			ano = 2026
		}
		return nota(indice, "sem-tpdoc-"+strconv.Itoa(ano), r, ano, false, classificacoesSemTpDoc, false, 0)
	}
	return nota(indice, "imposto-seletivo-2027", r, 2027, true, classificacoesNFe, true, 0)
}

func nota(indice int, perfil string, r *javaRandom, ano int, comTpDoc bool, cs []classificacao, comIS bool,
	ente int) Nota {
	informadas := ano >= 2027
	local := locais[r.nextInt(int32(len(locais)))]
	quantidadeItens := 1 + int(r.nextInt(20))
	trioUnico := r.nextBoolean()
	trioNota := sortearAliquotas(r)

	var sb strings.Builder
	sb.WriteString(`{"id":"lote-` + strconv.Itoa(indice) + `","versao":"0.0.1"`)
	sb.WriteString(`,"dhFatoGerador":"` + strconv.Itoa(ano) + `-03-15T10:00:00-03:00"`)
	sb.WriteString(`,"municipio":` + local[0] + `,"uf":"` + local[1] + `"`)
	if comTpDoc {
		sb.WriteString(`,"tpDoc":55`)
	}
	sb.WriteString(`,"itens":[`)
	for n := 1; n <= quantidadeItens; n++ {
		if n > 1 {
			sb.WriteByte(',')
		}
		// 2026: alíquotas do banco (CBS 0,9%; IBS UF 0,1%; IBS Mun 0%)
		trio := [3]string{"0.9", "0.1", "0"}
		if informadas {
			trio = trioNota
			if !trioUnico {
				trio = sortearAliquotas(r)
			}
		}
		if comIS && r.nextInt(100) < 60 {
			itemComImpostoSeletivo(&sb, n, r, trio)
		} else {
			c := cs[r.nextInt(int32(len(cs)))]
			item(&sb, n, r, c, trio, informadas)
		}
	}
	sb.WriteByte(']')
	if ente > 0 {
		sb.WriteString(`,"gCompraGov":{"tpEnteGov":` + strconv.Itoa(ente) + `,"tpOperGov":1}`)
	}
	sb.WriteByte('}')
	return Nota{Indice: indice, Perfil: perfil, Corpo: sb.String()}
}

func item(sb *strings.Builder, numero int, r *javaRandom, c classificacao, trio [3]string, informadas bool) {
	base := sortearBase(r, c, trio)
	sb.WriteString(`{"numero":` + strconv.Itoa(numero))
	sb.WriteString(`,"cst":"` + c.cst + `","cClassTrib":"` + c.cClassTrib + `"`)
	sb.WriteString(`,"baseCalculo":` + base)
	sb.WriteString(`,"ncm":"` + c.ncm + `"`)
	if c.cstRegular != "" {
		sb.WriteString(`,"tributacaoRegular":{"cst":"` + c.cstRegular + `","cClassTrib":"` + c.cClassTribRegular + `"}`)
	}
	if informadas {
		sb.WriteString(`,"aliquotasNominais":{"cbs":` + trio[0] + `,"ibsEstadual":` + trio[1] +
			`,"ibsMunicipal":` + trio[2] + `}`)
	}
	sb.WriteByte('}')
}

func itemComImpostoSeletivo(sb *strings.Builder, numero int, r *javaRandom, trio [3]string) {
	base := sortearBase(r, classificacoesNFe[0], trio)
	quantidade := strconv.Itoa(1 + int(r.nextInt(50)))
	adValorem := decimalAleatorio(r, 1, 30, int(r.nextInt(5)))
	adRem := decimalAleatorio(r, 0, 25, int(r.nextInt(5)))
	sb.WriteString(`{"numero":` + strconv.Itoa(numero))
	sb.WriteString(`,"cst":"000","cClassTrib":"000001","ncm":"24021000"`)
	sb.WriteString(`,"quantidade":` + quantidade + `,"unidade":"VN"`)
	sb.WriteString(`,"baseCalculo":` + base)
	sb.WriteString(`,"impostoSeletivo":{"cst":"000","cClassTrib":"000001","baseCalculo":` + base +
		`,"quantidade":` + quantidade + `,"unidade":"VN","impostoInformado":0}`)
	sb.WriteString(`,"aliquotasNominais":{"cbs":` + trio[0] + `,"ibsEstadual":` + trio[1] +
		`,"ibsMunicipal":` + trio[2] + `,"impostoSeletivo":{"adValorem":` + adValorem + `,"adRem":` + adRem + `}}`)
	sb.WriteByte('}')
}

// sortearAliquotas devolve CBS, IBS estadual e IBS municipal informados (pontos percentuais, até 4 casas).
func sortearAliquotas(r *javaRandom) [3]string {
	var cbs string
	switch r.nextInt(4) {
	case 0:
		cbs = "8.8"
	case 1:
		cbs = "8.8123"
	default:
		cbs = decimalAleatorio(r, 0, 12, int(r.nextInt(5)))
	}
	if r.nextInt(100) < 40 {
		return [3]string{cbs, "0.05", "0.05"}
	}
	ibsUf := decimalAleatorio(r, 0, 18, int(r.nextInt(5)))
	ibsMun := "0"
	if r.nextInt(10) != 0 {
		ibsMun = decimalAleatorio(r, 0, 5, int(r.nextInt(5)))
	}
	return [3]string{cbs, ibsUf, ibsMun}
}

// decimalAleatorio: positivo em [min, max) com casas casas, sem zeros à direita (stripTrailingZeros e
// toPlainString do Java).
func decimalAleatorio(r *javaRandom, minimo, maximo, casas int) string {
	escala := int64(math.Pow10(casas))
	faixa := int64(maximo-minimo) * escala
	sorteado := int64(minimo)*escala + 1 + int64(r.nextDouble()*float64(faixa-1))
	return semZeros(sorteado, casas)
}

// semZeros escreve n × 10^-casas sem zeros à direita e sem expoente.
func semZeros(n int64, casas int) string {
	for casas > 0 && n%10 == 0 {
		n /= 10
		casas--
	}
	return escalado(n, casas)
}

// escalado escreve n × 10^-casas com exatamente casas casas (BigDecimal.valueOf(n, casas).toPlainString()).
func escalado(n int64, casas int) string {
	s := strconv.FormatInt(n, 10)
	if casas == 0 {
		return s
	}
	for len(s) <= casas {
		s = "0" + s
	}
	return s[:len(s)-casas] + "." + s[len(s)-casas:]
}

// sortearBase: 15% valores pequenos (até R$ 20,00), 60% escala logarítmica, 25% perto de um meio centavo.
func sortearBase(r *javaRandom, c classificacao, trio [3]string) string {
	tipo := r.nextInt(100)
	if tipo < 15 {
		return escalado(int64(1+r.nextInt(2000)), 2)
	}
	centavos := centavosEscalaLogaritmica(r)
	if tipo < 75 {
		return escalado(centavos, 2)
	}
	return escalado(centavosParaEmpate(r, centavos, c, trio), 2)
}

func centavosEscalaLogaritmica(r *javaRandom) int64 {
	centavos := mathRound(math.Pow(10, r.nextDouble()*9)) // 10^0 a 10^9 centavos
	return max(1, min(1_000_000_000, centavos))
}

// mathRound é o Math.round(double) do Java para positivos: o inteiro mais perto, meio para cima.
func mathRound(x float64) int64 {
	f := math.Floor(x)
	if x-f >= 0.5 {
		f++
	}
	return int64(f)
}

func rat(s string) *big.Rat {
	q, ok := new(big.Rat).SetString(s)
	if !ok {
		panic("decimal inválido: " + s)
	}
	return q
}

// centavosParaEmpate procura, de inicio a inicio+400 centavos, a base cujo tributo (base × fator × alíquota ×
// (1 − redução)) fica mais perto de meio centavo; um empate exato encerra a busca.
func centavosParaEmpate(r *javaRandom, inicio int64, c classificacao, trio [3]string) int64 {
	aliquota := rat(trio[r.nextInt(3)])
	if aliquota.Sign() == 0 {
		aliquota = rat(trio[0])
	}
	reducao := new(big.Rat).Quo(rat(c.reducao), big.NewRat(100, 1))
	fracao := new(big.Rat).Quo(aliquota, big.NewRat(100, 1))
	fracao.Mul(fracao, new(big.Rat).Sub(big.NewRat(1, 1), reducao))
	fracao.Mul(fracao, rat(c.fatorBase))
	if fracao.Sign() == 0 {
		return inicio
	}
	meio := big.NewRat(1, 2)
	melhor := inicio
	var menor *big.Rat
	limite := min(1_000_000_000, inicio+400)
	for centavos := inicio; centavos <= limite; centavos++ {
		valor := new(big.Rat).Mul(new(big.Rat).SetInt64(centavos), fracao)
		inteiro := new(big.Int).Quo(valor.Num(), valor.Denom()) // valores positivos: truncar é o toBigInteger
		parte := new(big.Rat).Sub(valor, new(big.Rat).SetInt(inteiro))
		distancia := parte.Sub(parte, meio).Abs(parte)
		if menor == nil || distancia.Cmp(menor) < 0 {
			menor, melhor = distancia, centavos
			if distancia.Sign() == 0 {
				break
			}
		}
	}
	return melhor
}
