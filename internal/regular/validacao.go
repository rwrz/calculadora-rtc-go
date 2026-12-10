// SPDX-License-Identifier: MIT
// Origem: rr src/main/java/br/gov/serpro/rtc/api/model/input/OperacaoInput.java@1.7.3
// Origem: rr src/main/java/br/gov/serpro/rtc/api/model/input/ItemOperacaoInput.java@1.7.3
// Origem: rr src/main/java/br/gov/serpro/rtc/api/model/input/ImpostoSeletivoInput.java@1.7.3
// Origem: rr src/main/java/br/gov/serpro/rtc/api/model/input/TributacaoRegularInput.java@1.7.3
// Origem: rr src/main/java/br/gov/serpro/rtc/api/model/input/CompraGovernamentalInput.java@1.7.3
// Origem: rr src/main/java/br/gov/serpro/rtc/api/model/input/AliquotasNominaisInput.java@1.7.3
// Origem: rr src/main/java/br/gov/serpro/rtc/api/model/input/AliquotasNominaisImpostoSeletivo.java@1.7.3
// Origem: rr src/main/java/br/gov/serpro/rtc/api/model/input/basecalculo/ComponentesBaseCalculoInput.java@1.7.3
// Origem: rr src/main/java/br/gov/serpro/rtc/api/exceptionhandler/ApiExceptionHandler.java@1.7.3

package regular

import (
	"fmt"
	"math"
	"unicode/utf16"

	"github.com/rwrz/calculadora-rtc-go/decimal"
	"github.com/rwrz/calculadora-rtc-go/erro"
	pub "github.com/rwrz/calculadora-rtc-go/regular"
)

// As mensagens padrão do Hibernate Validator (ValidationMessages.properties, inglês, como o oráculo responde).
const (
	msgNaoNulo   = "must not be null"
	msgNaoVazio  = "must not be empty"
	msgDigitos   = "Informar somente dígitos"
	msgPositivo0 = "must be greater than or equal to 0"
)

// validador junta as violações do @Valid, na ordem dos campos (no Java a ordem não é fixa).
type validador struct{ cs []erro.Campo }

func (v *validador) falhou(campo, regra, msg string) {
	v.cs = append(v.cs, erro.Campo{Nome: campo, Regra: regra, Mensagem: msg})
}

func (v *validador) naoNulo(campo string, nulo bool) {
	if nulo {
		v.falhou(campo, "NotNull", msgNaoNulo)
	}
}

// tamanhoJava é o String.length(): unidades UTF-16.
func tamanhoJava(s string) int { return len(utf16.Encode([]rune(s))) }

func (v *validador) tamanho(campo string, s *string, min, max int) {
	if s == nil {
		return
	}
	if n := tamanhoJava(*s); n < min || n > max {
		v.falhou(campo, "Size", fmt.Sprintf("size must be between %d and %d", min, max))
	}
}

// soDigitos é o @Pattern("\\d+"): \d do java.util.regex é só ASCII.
func (v *validador) soDigitos(campo string, s *string) {
	if s == nil {
		return
	}
	ok := *s != ""
	for i := 0; i < len(*s); i++ {
		if (*s)[i] < '0' || (*s)[i] > '9' {
			ok = false
		}
	}
	if !ok {
		v.falhou(campo, "Pattern", msgDigitos)
	}
}

func (v *validador) codigo(campo string, s *string, n int) {
	v.naoNulo(campo, s == nil)
	v.soDigitos(campo, s)
	v.tamanho(campo, s, n, n)
}

func (v *validador) inteiro(campo string, x *int64, min, max int64) {
	if x == nil {
		return
	}
	if *x < min {
		v.falhou(campo, "Min", fmt.Sprintf("must be greater than or equal to %d", min))
	}
	if *x > max {
		v.falhou(campo, "Max", fmt.Sprintf("must be less than or equal to %d", max))
	}
}

func (v *validador) positivoOuZero(campo string, x *decimal.Decimal) {
	if x != nil && x.Sinal() < 0 {
		v.falhou(campo, "PositiveOrZero", msgPositivo0)
	}
}

// digitos é o @Digits do Hibernate para BigDecimal: inteiros = precision - scale, fração = max(scale, 0), sem tirar
// os zeros à direita.
func (v *validador) digitos(campo string, x *decimal.Decimal, inteiros, fracao int) {
	if x == nil {
		return
	}
	escala := int(x.Escala())
	parteInteira := x.Precisao() - escala
	parteFracao := max(escala, 0)
	if parteInteira > inteiros || parteFracao > fracao {
		v.falhou(campo, "Digits", fmt.Sprintf("numeric value out of bounds (<%d digits>.<%d digits> expected)", inteiros, fracao))
	}
}

var cem = decimal.DeInt(100)

func (v *validador) aliquotaNominal(campo string, x *decimal.Decimal) {
	v.positivoOuZero(campo, x)
	v.digitos(campo, x, 3, 4)
	if x != nil && x.Comparar(cem) > 0 {
		v.falhou(campo, "DecimalMax", "must be less than or equal to 100.00")
	}
}

// ErrInteiro é o erro de leitura do Jackson para Integer fora da faixa de 32 bits (400 antes da validação).
var ErrInteiro = fmt.Errorf("regular: número fora da faixa de Integer")

// Validar é o @Valid do OperacaoInput: nil, ou o erro "Campos inválidos." (400) com todas as violações. Um
// Integer do Java (numero, tpDoc) fora de 32 bits nem chega aqui no Java: o Jackson recusa a leitura.
func Validar(op pub.Operacao) *erro.Erro {
	if foraDeInteger(op.TpDoc) {
		return erro.Leitura(ErrInteiro)
	}
	for _, it := range op.Itens {
		if foraDeInteger(it.Numero) {
			return erro.Leitura(ErrInteiro)
		}
	}
	v := &validador{}
	v.naoNulo("id", op.ID == nil)
	v.naoNulo("versao", op.Versao == nil)
	v.naoNulo("municipio", op.Municipio == nil)
	v.inteiro("municipio", op.Municipio, 0, 9999999)
	v.tamanho("uf", op.UF, 2, 2)
	v.inteiro("tpDoc", op.TpDoc, 1, 999)
	if op.GCompraGov != nil {
		v.naoNulo("gCompraGov.tpEnteGov", op.GCompraGov.TpEnteGov == nil)
	}
	if len(op.Itens) == 0 {
		v.falhou("itens", "NotEmpty", msgNaoVazio)
	}
	for i, it := range op.Itens {
		validarItem(v, fmt.Sprintf("itens[%d].", i), it)
	}
	if len(v.cs) == 0 {
		return nil
	}
	return erro.CamposInvalidos(v.cs)
}

func foraDeInteger(x *int64) bool { return x != nil && (*x < math.MinInt32 || *x > math.MaxInt32) }

func validarItem(v *validador, p string, it pub.Item) {
	if it.Nulo() {
		return // o @Valid não desce num elemento nulo
	}
	v.naoNulo(p+"numero", it.Numero == nil)
	v.inteiro(p+"numero", it.Numero, 1, 9999999)
	v.codigo(p+"cst", it.CST, 3)
	v.codigo(p+"cClassTrib", it.CClassTrib, 6)
	v.positivoOuZero(p+"baseCalculo", it.BaseCalculo)
	v.digitos(p+"baseCalculo", it.BaseCalculo, 13, 2)
	v.digitos(p+"quantidade", it.Quantidade, 11, 4)
	if is := it.ImpostoSeletivo; is != nil {
		q := p + "impostoSeletivo."
		v.codigo(q+"cst", is.CST, 3)
		v.codigo(q+"cClassTrib", is.CClassTrib, 6)
		v.naoNulo(q+"baseCalculo", is.BaseCalculo == nil)
		v.positivoOuZero(q+"baseCalculo", is.BaseCalculo)
		v.digitos(q+"baseCalculo", is.BaseCalculo, 13, 2)
		v.positivoOuZero(q+"quantidade", is.Quantidade)
		v.digitos(q+"quantidade", is.Quantidade, 11, 4)
		v.positivoOuZero(q+"impostoInformado", is.ImpostoInformado)
		v.digitos(q+"impostoInformado", is.ImpostoInformado, 13, 2)
	}
	if tr := it.TributacaoRegular; tr != nil {
		v.codigo(p+"tributacaoRegular.cst", tr.CST, 3)
		v.codigo(p+"tributacaoRegular.cClassTrib", tr.CClassTrib, 6)
	}
	if c := it.GComponentesBC; c != nil {
		for _, e := range elementos {
			v.positivoOuZero(p+"gComponentesBC."+e.tag, e.valor(c))
		}
	}
	if a := it.AliquotasNominais; a != nil {
		q := p + "aliquotasNominais."
		v.aliquotaNominal(q+"cbs", a.CBS)
		v.aliquotaNominal(q+"ibsEstadual", a.IBSEstadual)
		v.aliquotaNominal(q+"ibsMunicipal", a.IBSMunicipal)
		if is := a.ImpostoSeletivo; is != nil {
			v.aliquotaNominal(q+"impostoSeletivo.adValorem", is.AdValorem)
			if is.AdRem != nil && is.AdRem.Sinal() < 0 {
				v.falhou(q+"impostoSeletivo.adRem", "DecimalMin", "must be greater than or equal to 0.00")
			}
		}
	}
}
