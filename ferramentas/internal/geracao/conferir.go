// SPDX-License-Identifier: MIT

package geracao

import (
	"context"
	"database/sql"
	"fmt"
	"regexp"
	"strings"

	"github.com/rwrz/calculadora-rtc-go/decimal"
	"github.com/rwrz/calculadora-rtc-go/ferramentas/internal/basesql"
	"github.com/rwrz/calculadora-rtc-go/internal/expressao"
)

var (
	reData     = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}$`)
	reDataHora = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}T00:00:00$`)
	reLiteral  = regexp.MustCompile(`\d*\.\d+`)
)

// tabelas cujas colunas de vigência já guardam data com hora (fato da V0074; ver o desenho, §1.10).
var vigenciaComHora = map[string]bool{"NCM": true, "MUNICIPIO": true}

// colunas de expressão do TRATAMENTO_TRIBUTARIO, avaliadas pelo AvaliadorExpressaoAritmetica.
var colunasExpressao = []string{
	"TRTR_EXPRESSAO_ALIQUOTA", "TRTR_EXPRESSAO_ALIQUOTA_EFETIVA", "TRTR_EXPRESSAO_BASE_CALCULO",
	"TRTR_EXPRESSAO_TRIBUTO_CALCULADO", "TRTR_EXPRESSAO_TRIBUTO_DEVIDO", "TRTR_EXPRESSAO_PERCENTUAL_DIFERIMENTO",
	"TRTR_EXPRESSAO_VALOR_DIFERIMENTO",
}

// Vigencia diz se a coluna é de vigência (comparada como texto pelas consultas).
func Vigencia(coluna string) bool {
	return strings.HasSuffix(coluna, "_INICIO_VIGENCIA") || strings.HasSuffix(coluna, "_FIM_VIGENCIA")
}

// Conferir roda as conferências da geração (desenho §2.2). Qualquer falha para a geração.
func Conferir(ctx context.Context, db *sql.DB, tabelas []basesql.Tabela) error {
	var ok string
	if err := db.QueryRowContext(ctx, `PRAGMA integrity_check`).Scan(&ok); err != nil || ok != "ok" {
		return fmt.Errorf("integrity_check: %q %v", ok, err)
	}
	rows, err := db.QueryContext(ctx, `PRAGMA foreign_key_check`)
	if err != nil {
		return err
	}
	if rows.Next() {
		rows.Close()
		return fmt.Errorf("foreign_key_check não está vazio")
	}
	rows.Close()
	for _, t := range tabelas {
		linhas, err := basesql.Linhas(db, t)
		if err != nil {
			return err
		}
		for li, l := range linhas {
			for ci, c := range l {
				col := t.Colunas[ci]
				if err := conferirCelula(t.Nome, col, c); err != nil {
					return fmt.Errorf("%s linha %d %s: %w", t.Nome, li+1, col.Nome, err)
				}
				if t.Nome == "TRATAMENTO_TRIBUTARIO" && !c.Nulo && strings.TrimSpace(c.Texto) != "" && contem(colunasExpressao, col.Nome) {
					if err := conferirExpressao(c.Texto); err != nil {
						return fmt.Errorf("%s linha %d %s: %w", t.Nome, li+1, col.Nome, err)
					}
				}
			}
		}
	}
	return nil
}

func conferirCelula(tabela string, col basesql.Coluna, c basesql.Celula) error {
	if c.Nulo {
		if col.NotNull {
			return fmt.Errorf("NULL em coluna NOT NULL")
		}
		return nil
	}
	switch TipoGo(col) {
	case "int64":
		if c.Classe != "integer" {
			return fmt.Errorf("classe %s em coluna inteira", c.Classe)
		}
	case "decimal.Decimal":
		if c.Classe != "real" {
			return fmt.Errorf("classe %s em coluna REAL", c.Classe)
		}
		d, err := decimal.DeTexto(c.Texto)
		if err != nil {
			return fmt.Errorf("REAL %q não é BigDecimal", c.Texto)
		}
		if d.TirarZeros().Precisao() > 15 {
			return fmt.Errorf("REAL %q com mais de 15 dígitos significativos", c.Texto)
		}
	default:
		if c.Classe != "text" {
			return fmt.Errorf("classe %s em coluna de texto", c.Classe)
		}
		if Vigencia(col.Nome) && !reData.MatchString(c.Texto) && !(vigenciaComHora[tabela] && reDataHora.MatchString(c.Texto)) {
			return fmt.Errorf("vigência em formato novo: %q", c.Texto)
		}
	}
	return nil
}

func conferirExpressao(texto string) error {
	if _, err := expressao.Compilar(texto); err != nil {
		return err
	}
	for _, lit := range reLiteral.FindAllString(texto, -1) {
		d, err := decimal.DeTexto(lit)
		if err != nil || d.TirarZeros().Precisao() > 15 {
			return fmt.Errorf("literal %q muda de valor no Double do JEXL", lit)
		}
	}
	return nil
}

func contem(xs []string, x string) bool {
	for _, y := range xs {
		if x == y {
			return true
		}
	}
	return false
}

// TipoGo é o tipo do campo gerado: a afinidade do SQLite (INT → int64, REAL → decimal, o resto → texto; BOOLEAN
// guarda inteiros) e as colunas de vigência como tabela.Data.
func TipoGo(c basesql.Coluna) string {
	switch {
	case strings.Contains(c.Tipo, "INT") || c.Tipo == "BOOLEAN":
		return "int64"
	case strings.Contains(c.Tipo, "REAL") || strings.Contains(c.Tipo, "FLOA") || strings.Contains(c.Tipo, "DOUB"):
		return "decimal.Decimal"
	case Vigencia(c.Nome):
		return "Data"
	default:
		return "string"
	}
}
