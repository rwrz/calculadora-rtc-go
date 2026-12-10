// SPDX-License-Identifier: MIT

package lote

import (
	"bytes"
	"encoding/json"
	"math/big"
	"regexp"
	"sort"
	"strconv"
	"unicode"
	"unicode/utf8"
)

// Violacao é uma invariante quebrada numa resposta.
type Violacao struct {
	Invariante, Caminho, Detalhe string
}

func (v Violacao) String() string { return v.Invariante + " " + v.Caminho + ": " + v.Detalhe }

var (
	monetario           = regexp.MustCompile(`^\d{1,13}\.\d{2}$`)
	aliquotaRe          = regexp.MustCompile(`^\d{1,3}\.\d{2,4}$`)
	quantidade          = regexp.MustCompile(`^\d{1,11}(\.\d{4})?$`)
	expoente            = regexp.MustCompile(`[0-9][eE][-+]?[0-9]`)
	toleranciaCompraGov = big.NewRat(4, 100)
)

// tributos: grupo, alíquota, valor, alíquota e valor no detalhe da compra governamental e na tributação regular.
var tributos = [][7]string{
	{"gIBSUF", "pIBSUF", "vIBSUF", "pAliqIBSUF", "vTribIBSUF", "pAliqEfetRegIBSUF", "vTribRegIBSUF"},
	{"gIBSMun", "pIBSMun", "vIBSMun", "pAliqIBSMun", "vTribIBSMun", "pAliqEfetRegIBSMun", "vTribRegIBSMun"},
	{"gCBS", "pCBS", "vCBS", "pAliqCBS", "vTribCBS", "pAliqEfetRegCBS", "vTribRegCBS"},
}

var camposMonofasiaTotal = map[string]string{
	"vIBSMono": "gMonoPadrao", "vCBSMono": "gMonoPadrao",
	"vIBSMonoReten": "gMonoReten", "vCBSMonoReten": "gMonoReten",
	"vIBSMonoRet": "gMonoRet", "vCBSMonoRet": "gMonoRet",
}

// no é um nó do JSON lido com UseNumber; o caminho ausente é nil (o path() do Jackson).
type no = any

func campo(n no, nomes ...string) no {
	for _, nome := range nomes {
		m, ok := n.(map[string]any)
		if !ok {
			return nil
		}
		n = m[nome]
	}
	return n
}

func ehObjeto(n no) bool { _, ok := n.(map[string]any); return ok }

func tem(n no, nome string) bool {
	m, ok := n.(map[string]any)
	if !ok {
		return false
	}
	_, existe := m[nome]
	return existe
}

// decimal lê texto ou número; ausente ou null é zero.
func decimal(n no) *big.Rat {
	switch v := n.(type) {
	case string:
		return rat(v)
	case json.Number:
		return rat(v.String())
	}
	return new(big.Rat)
}

// arred arredonda a casas casas, meio para o par (HALF_EVEN), escrito aqui sem o pacote decimal da biblioteca.
func arred(x *big.Rat, casas int) *big.Rat {
	escala := new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(casas)), nil)
	y := new(big.Rat).Mul(x, new(big.Rat).SetInt(escala))
	q, resto := new(big.Int).QuoRem(y.Num(), y.Denom(), new(big.Int))
	dobro := new(big.Int).Mul(new(big.Int).Abs(resto), big.NewInt(2))
	if c := dobro.Cmp(y.Denom()); c > 0 || c == 0 && q.Bit(0) == 1 {
		q.Add(q, big.NewInt(int64(y.Num().Sign())))
	}
	return new(big.Rat).SetFrac(q, escala)
}

func arred2(x *big.Rat) *big.Rat { return arred(x, 2) }
func arred4(x *big.Rat) *big.Rat { return arred(x, 4) }

func vezes(a, b *big.Rat) *big.Rat { return new(big.Rat).Mul(a, b) }
func mais(a, b *big.Rat) *big.Rat  { return new(big.Rat).Add(a, b) }
func menos(a, b *big.Rat) *big.Rat { return new(big.Rat).Sub(a, b) }

var cem = big.NewRat(100, 1)

// pct é x ÷ 100 (movePointLeft(2)).
func pct(x *big.Rat) *big.Rat { return new(big.Rat).Quo(x, cem) }

// umMenos é 1 − x ÷ 100.
func umMenos(x *big.Rat) *big.Rat { return menos(big.NewRat(1, 1), pct(x)) }

func txt(x *big.Rat) string {
	if x.IsInt() {
		return x.Num().String()
	}
	return x.FloatString(4)
}

type somas map[string]*big.Rat

func (s somas) somar(c string, v *big.Rat) {
	if s[c] == nil {
		s[c] = new(big.Rat)
	}
	s[c].Add(s[c], v)
}

func (s somas) de(c string) *big.Rat {
	if s[c] == nil {
		return new(big.Rat)
	}
	return s[c]
}

// Verificar lê a resposta serializada e devolve as violações de I1–I7 (vazio: nenhuma).
func Verificar(resposta []byte) ([]Violacao, error) {
	d := json.NewDecoder(bytes.NewReader(resposta))
	d.UseNumber()
	var r any
	if err := d.Decode(&r); err != nil {
		return nil, err
	}
	var v []Violacao
	pRedutor := decimal(campo(r, "oper", "gCompraGov", "pRedutor"))
	s := somas{}
	objetos, _ := campo(r, "objetos").([]any)
	for i, o := range objetos {
		verificarItem(campo(o, "tribCalc"), "$.objetos["+strconv.Itoa(i)+"].tribCalc", pRedutor, s, &v)
	}
	verificarTotais(campo(r, "total", "tribCalc"), s, &v)
	verificarFormatos(r, "$", &v)
	return v, nil
}

func verificarItem(tribCalc no, caminho string, pRedutor *big.Rat, s somas, v *[]Violacao) {
	if is := campo(tribCalc, "IS"); ehObjeto(is) {
		verificarImpostoSeletivo(is, caminho+".IS", s, v)
	}
	if mono := campo(tribCalc, "IBSCBS", "gIBSCBSMono"); ehObjeto(mono) {
		for c, g := range camposMonofasiaTotal {
			s.somar(c, decimal(campo(mono, g, c)))
		}
	}
	g := campo(tribCalc, "IBSCBS", "gIBSCBS")
	if !ehObjeto(g) {
		return
	}
	cg := caminho + ".IBSCBS.gIBSCBS"
	vBC := decimal(campo(g, "vBC"))
	s.somar("vBCIBSCBS", vBC)
	detalhe := campo(g, "gTribCompraGov")
	regular := campo(g, "gTribRegular")
	compraGov := ehObjeto(detalhe)
	somaValores, somaAliqPrincipal, somaAliqDetalhe, somaValoresDetalhe :=
		new(big.Rat), new(big.Rat), new(big.Rat), new(big.Rat)

	for _, t := range tributos {
		grupo := campo(g, t[0])
		if !ehObjeto(grupo) {
			continue
		}
		ct := cg + "." + t[0]
		aliquota := decimal(campo(grupo, t[1]))
		valor := decimal(campo(grupo, t[2]))
		gRed := campo(grupo, "gRed")
		pRedAliq := decimal(campo(gRed, "pRedAliq"))
		vDevTrib := decimal(campo(grupo, "gDevTrib", "vDevTrib"))
		gDif := campo(grupo, "gDif")
		publicada := aliquota
		if tem(gRed, "pAliqEfet") {
			publicada = decimal(campo(gRed, "pAliqEfet"))
		}

		// I3
		if compraGov && !ehObjeto(regular) {
			esperada := arred4(vezes(vezes(aliquota, umMenos(pRedAliq)), umMenos(pRedutor)))
			noDetalhe := decimal(campo(detalhe, t[3]))
			if noDetalhe.Cmp(esperada) != 0 {
				*v = append(*v, Violacao{"I3", cg + ".gTribCompraGov." + t[3],
					"publicada " + txt(noDetalhe) + ", esperada " + txt(esperada)})
			}
		} else if !compraGov && tem(gRed, "pAliqEfet") {
			esperada := arred4(vezes(aliquota, umMenos(pRedAliq)))
			if publicada.Cmp(esperada) != 0 {
				*v = append(*v, Violacao{"I3", ct + ".gRed.pAliqEfet",
					"publicada " + txt(publicada) + ", esperada " + txt(esperada)})
			}
		}

		// I2: diferimento e valor devido
		bruto := arred2(pct(vezes(vBC, publicada)))
		vDif := new(big.Rat)
		if ehObjeto(gDif) {
			vDif = decimal(campo(gDif, "vDif"))
			esperado := arred2(pct(vezes(pct(vezes(vBC, publicada)), decimal(campo(gDif, "pDif")))))
			if vDif.Cmp(esperado) != 0 {
				*v = append(*v, Violacao{"I2", ct + ".gDif.vDif", "publicado " + txt(vDif) + ", esperado " +
					txt(esperado) + " (vBC " + txt(vBC) + ", alíquota " + txt(publicada) + ")"})
			}
		}
		if esperado := menos(menos(bruto, vDif), vDevTrib); valor.Cmp(esperado) != 0 {
			*v = append(*v, Violacao{"I2", ct + "." + t[2], "publicado " + txt(valor) + ", esperado " +
				txt(esperado) + " (vBC " + txt(vBC) + ", alíquota " + txt(publicada) + ")"})
		}

		// I2: tributação regular
		if tem(regular, t[6]) {
			aliqReg := decimal(campo(regular, t[5]))
			valorReg := decimal(campo(regular, t[6]))
			if esperado := arred2(pct(vezes(vBC, aliqReg))); valorReg.Cmp(esperado) != 0 {
				*v = append(*v, Violacao{"I2", cg + ".gTribRegular." + t[6], "publicado " + txt(valorReg) +
					", esperado " + txt(esperado) + " (vBC " + txt(vBC) + ", alíquota " + txt(aliqReg) + ")"})
			}
		}

		// I2: detalhe da compra governamental, líquido do diferimento, com a alíquota do próprio tributo
		if compraGov {
			aliqDet := decimal(campo(detalhe, t[3]))
			valorDet := decimal(campo(detalhe, t[4]))
			esperado := arred2(pct(vezes(vBC, aliqDet)))
			if ehObjeto(gDif) {
				esperado = menos(esperado, arred2(pct(vezes(pct(vezes(vBC, aliqDet)), decimal(campo(gDif, "pDif"))))))
			}
			if valorDet.Cmp(esperado) != 0 {
				*v = append(*v, Violacao{"I2", cg + ".gTribCompraGov." + t[4], "publicado " + txt(valorDet) +
					", esperado " + txt(esperado) + " (vBC " + txt(vBC) + ", alíquota " + txt(aliqDet) + ")"})
			}
			somaAliqDetalhe.Add(somaAliqDetalhe, aliqDet)
			somaValoresDetalhe.Add(somaValoresDetalhe, valorDet)
			somaAliqPrincipal.Add(somaAliqPrincipal, publicada)
		}

		somaValores.Add(somaValores, valor)
		s.somar(t[2], valor)
		s.somar(t[2]+".vDif", vDif)
		s.somar(t[2]+".vDevTrib", vDevTrib)
	}

	// I1
	vIBS := decimal(campo(g, "vIBS"))
	partes := mais(decimal(campo(g, "gIBSUF", "vIBSUF")), decimal(campo(g, "gIBSMun", "vIBSMun")))
	if vIBS.Cmp(partes) != 0 {
		*v = append(*v, Violacao{"I1", cg + ".vIBS", "publicado " + txt(vIBS) + ", soma das partes " + txt(partes)})
	}
	s.somar("vIBS", vIBS)

	// I5 e I6
	if compraGov && !ehObjeto(regular) {
		if somaAliqPrincipal.Cmp(somaAliqDetalhe) != 0 {
			*v = append(*v, Violacao{"I5", cg, "soma das alíquotas do grupo principal " + txt(somaAliqPrincipal) +
				", soma das alíquotas do detalhe " + txt(somaAliqDetalhe)})
		}
		if new(big.Rat).Abs(menos(somaValoresDetalhe, somaValores)).Cmp(toleranciaCompraGov) > 0 {
			*v = append(*v, Violacao{"I6", cg, "soma do detalhe " + txt(somaValoresDetalhe) +
				", soma do grupo principal " + txt(somaValores)})
		}
	}
}

func verificarImpostoSeletivo(is no, caminho string, s somas, v *[]Violacao) {
	vIS := decimal(campo(is, "vIS"))
	s.somar("vIS", vIS)
	esperado := arred2(mais(pct(vezes(decimal(campo(is, "vBCIS")), decimal(campo(is, "pIS")))),
		vezes(decimal(campo(is, "qTrib")), decimal(campo(is, "adRemIS")))))
	if vIS.Cmp(esperado) != 0 {
		*v = append(*v, Violacao{"I2", caminho + ".vIS", "publicado " + txt(vIS) + ", esperado " + txt(esperado)})
	}
}

func verificarTotais(total no, s somas, v *[]Violacao) {
	const c = "$.total.tribCalc"
	if tot := campo(total, "IBSCBSTot"); ehObjeto(tot) {
		conferirTotal(v, c+".IBSCBSTot.vBCIBSCBS", campo(tot, "vBCIBSCBS"), s.de("vBCIBSCBS"))
		gIBS := campo(tot, "gIBS")
		for _, p := range [][3]string{
			{"gIBSUF", "vIBSUF", "vIBSUF"}, {"gIBSUF", "vDif", "vIBSUF.vDif"}, {"gIBSUF", "vDevTrib", "vIBSUF.vDevTrib"},
			{"gIBSMun", "vIBSMun", "vIBSMun"}, {"gIBSMun", "vDif", "vIBSMun.vDif"},
			{"gIBSMun", "vDevTrib", "vIBSMun.vDevTrib"},
		} {
			conferirTotal(v, c+".IBSCBSTot.gIBS."+p[0]+"."+p[1], campo(gIBS, p[0], p[1]), s.de(p[2]))
		}
		conferirTotal(v, c+".IBSCBSTot.gIBS.vIBS", campo(gIBS, "vIBS"), s.de("vIBS"))
		gCBS := campo(tot, "gCBS")
		conferirTotal(v, c+".IBSCBSTot.gCBS.vCBS", campo(gCBS, "vCBS"), s.de("vCBS"))
		conferirTotal(v, c+".IBSCBSTot.gCBS.vDif", campo(gCBS, "vDif"), s.de("vCBS.vDif"))
		conferirTotal(v, c+".IBSCBSTot.gCBS.vDevTrib", campo(gCBS, "vDevTrib"), s.de("vCBS.vDevTrib"))
		gMono := campo(tot, "gMono")
		for _, cm := range ordenadas(camposMonofasiaTotal) {
			conferirTotal(v, c+".IBSCBSTot.gMono."+cm, campo(gMono, cm), s.de(cm))
		}
		// I1 no total
		vIBS := decimal(campo(gIBS, "vIBS"))
		partes := mais(decimal(campo(gIBS, "gIBSUF", "vIBSUF")), decimal(campo(gIBS, "gIBSMun", "vIBSMun")))
		if vIBS.Cmp(partes) != 0 {
			*v = append(*v, Violacao{"I1", c + ".IBSCBSTot.gIBS.vIBS",
				"publicado " + txt(vIBS) + ", soma das partes " + txt(partes)})
		}
	}
	if isTot := campo(total, "ISTot"); ehObjeto(isTot) {
		conferirTotal(v, c+".ISTot.vIS", campo(isTot, "vIS"), s.de("vIS"))
	}
}

func ordenadas(m map[string]string) []string {
	ks := make([]string, 0, len(m))
	for k := range m {
		ks = append(ks, k)
	}
	sort.Strings(ks)
	return ks
}

func conferirTotal(v *[]Violacao, caminho string, n no, soma *big.Rat) {
	if n == nil {
		if soma.Sign() != 0 {
			*v = append(*v, Violacao{"I4", caminho, "total ausente, soma dos itens " + txt(soma)})
		}
		return
	}
	if total := decimal(n); total.Cmp(soma) != 0 {
		*v = append(*v, Violacao{"I4", caminho, "total " + txt(total) + ", soma dos itens " + txt(soma)})
	}
}

// verificarFormatos (I7): monetário com 2 casas, alíquota com 2 a 4, quantidade com 0 ou 4, tudo em texto e sem
// expoente.
func verificarFormatos(n no, caminho string, v *[]Violacao) {
	switch x := n.(type) {
	case map[string]any:
		for _, nome := range ordenadasAny(x) {
			c := caminho + "." + nome
			switch val := x[nome].(type) {
			case map[string]any, []any:
				verificarFormatos(val, c, v)
			case string:
				switch {
				case ehMonetario(nome) && !monetario.MatchString(val):
					*v = append(*v, Violacao{"I7", c, "valor monetário fora do formato de 2 casas: " + val})
				case ehAliquota(nome) && !aliquotaRe.MatchString(val):
					*v = append(*v, Violacao{"I7", c, "alíquota fora do formato de 2 a 4 casas: " + val})
				case nome == "qTrib" && !quantidade.MatchString(val):
					*v = append(*v, Violacao{"I7", c, "quantidade fora do formato: " + val})
				}
			case json.Number:
				if ehMonetario(nome) || ehAliquota(nome) {
					*v = append(*v, Violacao{"I7", c, "número publicado fora do tipo texto: " + val.String()})
				}
				if expoente.MatchString(val.String()) {
					*v = append(*v, Violacao{"I7", c, "número com expoente: " + val.String()})
				}
			}
		}
	case []any:
		for i, e := range x {
			verificarFormatos(e, caminho+"["+strconv.Itoa(i)+"]", v)
		}
	}
}

func ordenadasAny(m map[string]any) []string {
	ks := make([]string, 0, len(m))
	for k := range m {
		ks = append(ks, k)
	}
	sort.Strings(ks)
	return ks
}

func segundaMaiuscula(nome string, primeira byte) bool {
	if len(nome) < 2 || nome[0] != primeira {
		return false
	}
	r, _ := utf8.DecodeRuneInString(nome[1:])
	return unicode.IsUpper(r)
}

func ehMonetario(nome string) bool { return segundaMaiuscula(nome, 'v') }

func ehAliquota(nome string) bool { return segundaMaiuscula(nome, 'p') || nome == "adRemIS" }
