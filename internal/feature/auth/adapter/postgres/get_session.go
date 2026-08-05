package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/Amirhan0/mentoring-backend/internal/feature/auth/domain"
	"github.com/Amirhan0/mentoring-backend/internal/infrastructure/transaction"
	"github.com/jackc/pgx/v5"
)

func (p *Postgres) GetRefreshSession(ctx context.Context, hashString string) (domain.Session, error) {
	query := `SELECT id, user_id, refresh_token_hash, user_agent, ip_hash, expires_at, revoked, created_at
	FROM user_sessions
	WHERE refresh_token_hash = $1`

	extractor := transaction.TryExtractTX(ctx)

	var session domain.Session
	err := extractor.QueryRow(ctx, query, hashString).Scan(
		&session.ID,
		&session.UserID,
		&session.RefreshTokenHash,
		&session.UserAgent,
		&session.IPHash,
		&session.ExpiresAt,
		&session.Revoked,
		&session.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.Session{}, domain.ErrInvalidRefreshToken
		}
		return domain.Session{}, fmt.Errorf("executor.QueryRow: %w", err)
	}

	return session, nil
}
