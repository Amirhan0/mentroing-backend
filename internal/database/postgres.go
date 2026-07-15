// Package database отвечает за подключение к Postgres.
// Фичи (internal/feature/*) не знают, как устроено подключение —
// они получают уже готовый *pgxpool.Pool.
package database

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// New создаёт пул соединений и сразу проверяет связь с базой (Ping).
// Пул — это набор переиспользуемых соединений: pgx сам открывает/закрывает
// их по мере нагрузки, нам не нужно управлять этим вручную.
func New(ctx context.Context, dsn string) (*pgxpool.Pool, error) {
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		return nil, fmt.Errorf("создать пул: %w", err)
	}

	// Даём базе несколько секунд подняться (актуально при старте через docker-compose).
	pingCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	if err := pool.Ping(pingCtx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("ping базы: %w", err)
	}

	return pool, nil
}
