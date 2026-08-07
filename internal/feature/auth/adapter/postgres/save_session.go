package postgres

import (
	"context"
	"fmt"

	"github.com/Amirhan0/mentoring-backend/internal/feature/auth/domain"
	"github.com/Amirhan0/mentoring-backend/internal/infrastructure/transaction"
)

func (p *Postgres) SaveRefreshSession(ctx context.Context, session domain.Session) error {
	query := `INSERT INTO user_sessions (user_id, refresh_token_hash, user_agent, ip_hash, expires_at, created_at)
	VALUES ($1, $2, $3, $4, $5, $6)`

	executor := transaction.TryExtractTX(ctx)

	_, err := executor.Exec(
		ctx,
		query,
		session.UserID,
		session.RefreshTokenHash,
		session.UserAgent,
		session.IPHash,
		session.ExpiresAt,
		session.CreatedAt,
	)
	if err != nil {
		return fmt.Errorf("executor.Exec: %w", err)
	}

	return nil
}
