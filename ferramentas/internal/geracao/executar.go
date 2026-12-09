// SPDX-License-Identifier: MIT

package geracao

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"time"
)

// rePragmaFK acha o PRAGMA foreign_keys fora de comentário de linha. O Flyway (mixed=true) roda fora de transação
// o script que o tem, porque o pragma não tem efeito dentro de uma; os outros rodam numa transação cada um, e o
// defer_foreign_keys de alguns (V0011) só confere as chaves no COMMIT.
var rePragmaFK = regexp.MustCompile(`(?im)^[^-\n]*\bPRAGMA\s+foreign_keys\b`)

// Transacional diz se o Flyway roda o script numa transação.
func Transacional(sqlTexto string) bool { return !rePragmaFK.MatchString(sqlTexto) }

// Executar roda os scripts em ordem numa base em memória, com foreign_keys=ON, como o flyway:migrate da tag.
// Devolve a conexão e a janela de relógio da geração.
func Executar(ctx context.Context, clone string, scripts []Script) (*sql.DB, time.Time, time.Time, error) {
	db, err := sql.Open("sqlite", "file::memory:?_pragma=foreign_keys(1)")
	if err != nil {
		return nil, time.Time{}, time.Time{}, err
	}
	db.SetMaxOpenConns(1) // a base em memória vive numa conexão só
	inicio := time.Now().UTC().Add(-time.Second)
	for _, s := range scripts {
		b, err := os.ReadFile(filepath.Join(clone, s.Caminho))
		if err == nil {
			err = rodar(ctx, db, string(b))
		}
		if err != nil {
			db.Close()
			return nil, time.Time{}, time.Time{}, fmt.Errorf("%s: %w", s.Caminho, err)
		}
	}
	fim := time.Now().UTC().Add(time.Second)
	return db, inicio, fim, nil
}

func rodar(ctx context.Context, db *sql.DB, texto string) error {
	if !Transacional(texto) {
		_, err := db.ExecContext(ctx, texto)
		return err
	}
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, texto); err != nil {
		tx.Rollback()
		return err
	}
	return tx.Commit()
}
