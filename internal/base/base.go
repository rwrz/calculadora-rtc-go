// SPDX-License-Identifier: MIT

// Package base é a base oficial da Receita embutida no binário: os TSV gerados pelo ferramentas/gerabase, conferidos
// contra o MANIFESTO na carga, e uma função por método de repositório Java, com o mesmo filtro, a mesma vigência e a
// mesma ordem. Depois da carga nada muda; as consultas são seguras para uso concorrente.
package base

import (
	"bufio"
	"bytes"
	"crypto/sha256"
	"embed"
	"encoding/hex"
	"fmt"
	"sort"
	"strings"
	"sync"

	"github.com/rwrz/calculadora-rtc-go/internal/tabela"
)

//go:embed dados/*.tsv dados/MANIFESTO
var dadosFS embed.FS

// Manifesto é a origem da base, lida do MANIFESTO.
type Manifesto struct {
	Base, Data, RR, CommitRR, Relogio, Gerador, SHA256 string
	tabelas                                            map[string]string // arquivo → sha256
}

// Base são as tabelas e os índices montados na carga.
type Base struct {
	Manifesto Manifesto
	d         *Dados

	classificacao   map[int64]int // CLTR_ID → posição
	situacao        map[int64]int
	tratamento      map[int64]int
	tributo         map[int64]int
	fundamentacao   map[int64]int // FDLG_ID → posição
	cltrPorCodigo   map[string][]int
	trstPorSitr     map[int64][]int
	trclPorCltr     map[int64][]int
	fdclPorCltr     map[int64][]int
	perePorCltrTbto map[[2]int64][]int
	alrePorTbto     map[int64][]int
	alpaPorAlre     map[int64][]int
	ncmPorCodigo    map[string][]int
	nbsPorCodigo    map[string][]int
}

var (
	uma    sync.Once
	carga  *Base
	errCar error
)

// Carregar lê a base embutida uma vez. Erro só se o binário trouxer base corrompida.
func Carregar() (*Base, error) {
	uma.Do(func() { carga, errCar = carregar(dadosFS.ReadFile) })
	return carga, errCar
}

func carregar(lerFS func(string) ([]byte, error)) (*Base, error) {
	bm, err := lerFS("dados/MANIFESTO")
	if err != nil {
		return nil, err
	}
	m, err := lerManifesto(bm)
	if err != nil {
		return nil, err
	}
	if len(m.tabelas) != len(arquivos) {
		return nil, fmt.Errorf("base: MANIFESTO com %d tabelas, código com %d", len(m.tabelas), len(arquivos))
	}
	somas := make([]string, 0, len(arquivos))
	nomes := append([]string(nil), arquivos...)
	sort.Strings(nomes)
	conferidos := make(map[string][]byte, len(arquivos))
	for _, nome := range nomes {
		b, err := lerFS("dados/" + nome)
		if err != nil {
			return nil, err
		}
		h := sha256.Sum256(b)
		soma := hex.EncodeToString(h[:])
		if m.tabelas[nome] != soma {
			return nil, fmt.Errorf("base: %s com sha256 %s, MANIFESTO diz %s", nome, soma, m.tabelas[nome])
		}
		somas = append(somas, soma)
		conferidos[nome] = b
	}
	h := sha256.Sum256([]byte(strings.Join(somas, "\n") + "\n"))
	if total := hex.EncodeToString(h[:]); total != m.SHA256 {
		return nil, fmt.Errorf("base: total %s, MANIFESTO diz %s", total, m.SHA256)
	}
	d, err := lerTudo(func(nome string) ([]byte, error) {
		b, ok := conferidos[nome]
		if !ok {
			return nil, fmt.Errorf("base: %s fora do MANIFESTO", nome)
		}
		return b, nil
	})
	if err != nil {
		return nil, err
	}
	return indexar(m, d), nil
}

func lerManifesto(b []byte) (Manifesto, error) {
	m := Manifesto{tabelas: map[string]string{}}
	s := bufio.NewScanner(bytes.NewReader(b))
	for s.Scan() {
		chave, valor, ok := strings.Cut(s.Text(), "\t")
		if !ok {
			return m, fmt.Errorf("base: linha do MANIFESTO sem tab: %q", s.Text())
		}
		switch chave {
		case "base":
			m.Base = valor
		case "data":
			m.Data = valor
		case "rr":
			m.RR, m.CommitRR, _ = strings.Cut(valor, " ")
		case "relogio":
			m.Relogio = valor
		case "gerador":
			m.Gerador = valor
		case "total":
			m.SHA256 = valor
		case "tabela":
			campos := strings.Fields(valor)
			if len(campos) != 3 {
				return m, fmt.Errorf("base: linha de tabela do MANIFESTO: %q", valor)
			}
			m.tabelas[campos[0]] = campos[2]
		default:
			return m, fmt.Errorf("base: chave desconhecida no MANIFESTO: %q", chave)
		}
	}
	return m, s.Err()
}

func indexar(m Manifesto, d *Dados) *Base {
	b := &Base{
		Manifesto: m, d: d,
		classificacao: map[int64]int{}, situacao: map[int64]int{}, tratamento: map[int64]int{},
		tributo: map[int64]int{}, fundamentacao: map[int64]int{},
		cltrPorCodigo: map[string][]int{}, trstPorSitr: map[int64][]int{}, trclPorCltr: map[int64][]int{},
		fdclPorCltr: map[int64][]int{}, perePorCltrTbto: map[[2]int64][]int{}, alrePorTbto: map[int64][]int{},
		alpaPorAlre: map[int64][]int{}, ncmPorCodigo: map[string][]int{}, nbsPorCodigo: map[string][]int{},
	}
	for i, r := range d.ClassificacaoTributaria {
		b.classificacao[r.Id] = i
		b.cltrPorCodigo[r.Cd] = append(b.cltrPorCodigo[r.Cd], i)
	}
	for i, r := range d.SituacaoTributaria {
		b.situacao[r.Id] = i
	}
	for i, r := range d.TratamentoTributario {
		b.tratamento[r.Id] = i
	}
	for i, r := range d.Tributo {
		b.tributo[r.Id] = i
	}
	for i, r := range d.FundamentacaoLegal {
		b.fundamentacao[r.Id] = i
	}
	for i, r := range d.TributoSituacaoTributaria {
		b.trstPorSitr[r.SitrId] = append(b.trstPorSitr[r.SitrId], i)
	}
	for i, r := range d.TratamentoClassificacao {
		b.trclPorCltr[r.CltrId] = append(b.trclPorCltr[r.CltrId], i)
	}
	for i, r := range d.FundamentacaoClassificacao {
		b.fdclPorCltr[r.CltrId] = append(b.fdclPorCltr[r.CltrId], i)
	}
	for i, r := range d.PercentualReducao {
		k := [2]int64{r.CltrId, r.TbtoId}
		b.perePorCltrTbto[k] = append(b.perePorCltrTbto[k], i)
	}
	for i, r := range d.AliquotaReferencia {
		b.alrePorTbto[r.TbtoId] = append(b.alrePorTbto[r.TbtoId], i)
	}
	for i, r := range d.AliquotaPadrao {
		b.alpaPorAlre[r.AlreId] = append(b.alpaPorAlre[r.AlreId], i)
	}
	for i, r := range d.Ncm {
		b.ncmPorCodigo[r.Cd] = append(b.ncmPorCodigo[r.Cd], i)
	}
	for i, r := range d.Nbs {
		b.nbsPorCodigo[r.Cd] = append(b.nbsPorCodigo[r.Cd], i)
	}
	return b
}

// vigente é o "inicio <= :data AND (fim IS NULL OR fim >= :data)", e também o
// ":data BETWEEN inicio AND COALESCE(fim, :data)", que é a mesma condição: comparação de texto, como no SQLite.
func vigente(inicio tabela.Data, fim *tabela.Data, em tabela.Data) bool {
	return inicio.AteOuIgual(em) && (fim == nil || fim.DesdeOuIgual(em))
}

// Dados devolve as tabelas carregadas, só para leitura: serve às ferramentas (corpus do oráculo), não ao cálculo.
func (b *Base) Dados() *Dados { return b.d }

// DeTabelas monta uma base com os TSV dados, sem MANIFESTO: serve às ferramentas (a paridade das consultas numa base
// sintética), nunca ao cálculo, que usa a embutida (Carregar).
func DeTabelas(ler func(nome string) ([]byte, error)) (*Base, error) {
	d, err := lerTudo(ler)
	if err != nil {
		return nil, err
	}
	return indexar(Manifesto{}, d), nil
}
