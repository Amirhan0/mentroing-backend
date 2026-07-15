package database

import (
	"context"
	"embed"
	"fmt"
	"sort"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Файлы миграций вшиваются в бинарник на этапе компиляции.
// Значит готовое приложение не зависит от наличия папки migrations на диске.
//
//go:embed migrations/*.sql
var migrationsFS embed.FS

// Migrate применяет все ещё не выполненные миграции по порядку имени файла.
// Учёт выполненных ведётся в таблице schema_migrations.
//
// Это упрощённый раннер «для наглядности». В боевом проекте обычно берут
// golang-migrate или goose — но принцип у них ровно такой же.
func Migrate(ctx context.Context, pool *pgxpool.Pool) error {
	if _, err := pool.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS schema_migrations (
			version TEXT PRIMARY KEY,
			applied_at TIMESTAMPTZ NOT NULL DEFAULT now()
		)`); err != nil {
		return fmt.Errorf("создать schema_migrations: %w", err)
	}

	files, err := migrationsFS.ReadDir("migrations")
	if err != nil {
		return fmt.Errorf("прочитать миграции: %w", err)
	}

	// Гарантируем порядок: 001_, 002_, ...
	names := make([]string, 0, len(files))
	for _, f := range files {
		names = append(names, f.Name())
	}
	sort.Strings(names)

	for _, name := range names {
		var exists bool
		if err := pool.QueryRow(ctx,
			`SELECT EXISTS(SELECT 1 FROM schema_migrations WHERE version = $1)`, name,
		).Scan(&exists); err != nil {
			return fmt.Errorf("проверить миграцию %s: %w", name, err)
		}
		if exists {
			continue
		}

		sqlBytes, err := migrationsFS.ReadFile("migrations/" + name)
		if err != nil {
			return fmt.Errorf("прочитать %s: %w", name, err)
		}

		// Каждую миграцию применяем в транзакции: либо целиком, либо никак.
		tx, err := pool.Begin(ctx)
		if err != nil {
			return fmt.Errorf("начать транзакцию %s: %w", name, err)
		}
		if _, err := tx.Exec(ctx, string(sqlBytes)); err != nil {
			_ = tx.Rollback(ctx)
			return fmt.Errorf("применить %s: %w", name, err)
		}
		if _, err := tx.Exec(ctx,
			`INSERT INTO schema_migrations (version) VALUES ($1)`, name,
		); err != nil {
			_ = tx.Rollback(ctx)
			return fmt.Errorf("записать версию %s: %w", name, err)
		}
		if err := tx.Commit(ctx); err != nil {
			return fmt.Errorf("commit %s: %w", name, err)
		}
	}

	return nil
}
