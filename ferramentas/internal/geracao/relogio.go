// SPDX-License-Identifier: MIT

package geracao

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"

	"github.com/rwrz/calculadora-rtc-go/ferramentas/internal/basesql"
)

// Carimbo é uma célula gravada com a hora da geração (datetime('now') das V0008–V0012 e o DEFAULT de VRBD_DATA).
type Carimbo struct {
	Tabela, Coluna string
	RowID          int64
	Antes, Depois  string
}

// formatos de hora que o SQLite grava: datetime('now') em UTC e o strftime do DEFAULT, na hora local.
var formatosRelogio = []string{"2006-01-02 15:04:05", "2006-01-02T15:04:05.000-0700"}

// FixarRelogio troca toda célula de texto com carimbo dentro da janela da geração pela data da tag às 00:00:00, no
// mesmo formato. Assim duas gerações, em qualquer máquina e fuso, dão os mesmos bytes.
func FixarRelogio(ctx context.Context, db *sql.DB, inicio, fim time.Time, relogio time.Time) ([]Carimbo, error) {
	tabelas, err := basesql.Esquema(db)
	if err != nil {
		return nil, err
	}
	var trocas []Carimbo
	for _, t := range tabelas {
		for _, c := range t.Colunas {
			if !strings.Contains(c.Tipo, "TEXT") {
				continue
			}
			rows, err := db.QueryContext(ctx, fmt.Sprintf(`SELECT rowid, "%s" FROM "%s" WHERE typeof("%s") = 'text'`, c.Nome, t.Nome, c.Nome))
			if err != nil {
				return nil, err
			}
			for rows.Next() {
				var id int64
				var v string
				if err := rows.Scan(&id, &v); err != nil {
					rows.Close()
					return nil, err
				}
				if novo, ok := carimbo(v, inicio, fim, relogio); ok {
					trocas = append(trocas, Carimbo{Tabela: t.Nome, Coluna: c.Nome, RowID: id, Antes: v, Depois: novo})
				}
			}
			rows.Close()
		}
	}
	for _, tr := range trocas {
		if _, err := db.ExecContext(ctx, fmt.Sprintf(`UPDATE "%s" SET "%s" = ? WHERE rowid = ?`, tr.Tabela, tr.Coluna), tr.Depois, tr.RowID); err != nil {
			return nil, err
		}
	}
	return trocas, nil
}

func carimbo(v string, inicio, fim, relogio time.Time) (string, bool) {
	for i, f := range formatosRelogio {
		var t time.Time
		var err error
		if i == 0 {
			t, err = time.ParseInLocation(f, v, time.UTC)
		} else {
			t, err = time.Parse(f, v)
		}
		if err != nil || t.Before(inicio) || t.After(fim) {
			continue
		}
		if i == 0 {
			return relogio.Format(f), true
		}
		return relogio.In(saoPaulo()).Format(f), true
	}
	return "", false
}

func saoPaulo() *time.Location {
	loc, err := time.LoadLocation("America/Sao_Paulo")
	if err != nil {
		return time.FixedZone("-0300", -3*3600)
	}
	return loc
}
