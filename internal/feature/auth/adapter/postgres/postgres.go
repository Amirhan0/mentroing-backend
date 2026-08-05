package postgres

import "github.com/Amirhan0/mentoring-backend/internal/infrastructure/postgres"

type Postgres struct {
	pool *postgres.Pool
}

func New(pool *postgres.Pool) *Postgres {
	return &Postgres{pool: pool}
}
