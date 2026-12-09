// SPDX-License-Identifier: MIT

package rtc

import "runtime/debug"

// Versão do Simples Nacional espelhada (porte/upstream.txt). A do regime regular vem do MANIFESTO da base, que
// sai do mesmo commit.
const (
	versaoSN = "1.0.2"
	commitSN = "f90b6525e6d5823e784baecfc6fef0ad2f04b74f"
)

// Versoes diz o que esta biblioteca reproduz: a versão do Java de cada calculadora (com o commit conferido) e a
// base embutida. Quem grava um cálculo grava isto junto.
type Versoes struct {
	Biblioteca      string // versão do módulo, de debug.ReadBuildInfo ("(devel)" fora de um build com versão)
	RegimeRegular   string // X-CALC-APP-VERSION da calculadora do regime regular
	CommitRR        string
	SimplesNacional string
	CommitSN        string
	Base            string // X-CALC-DB-VERSION
	DataBase        string // data da versão da base (AAAA-MM-DD)
	SHA256Base      string // total do MANIFESTO
}

// Versao devolve a versão da biblioteca e da base embutida (carrega a base, se ainda não carregou).
func Versao() Versoes {
	m := Padrao().b.Manifesto
	return Versoes{Biblioteca: biblioteca(), RegimeRegular: m.RR, CommitRR: m.CommitRR, SimplesNacional: versaoSN,
		CommitSN: commitSN, Base: m.Base, DataBase: m.Data, SHA256Base: m.SHA256}
}

func biblioteca() string {
	info, ok := debug.ReadBuildInfo()
	if !ok {
		return "(devel)"
	}
	if info.Main.Path == "github.com/rwrz/calculadora-rtc-go" && info.Main.Version != "" {
		return info.Main.Version
	}
	for _, d := range info.Deps {
		if d.Path == "github.com/rwrz/calculadora-rtc-go" {
			return d.Version
		}
	}
	return "(devel)"
}
