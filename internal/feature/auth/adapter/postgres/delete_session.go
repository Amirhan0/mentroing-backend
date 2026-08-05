package postgres

import (
	"context"
	"fmt"

	"github.com/Amirhan0/mentoring-backend/internal/infrastructure/transaction"
)

func (p *Postgres) DeleteRefreshSession(ctx context.Context, hashString string) error {
	query := `DELETE FROM user_sessions
	WHERE refresh_token_hash = $1`

	executor := transaction.TryExtractTX(ctx)

	_, err := executor.Exec(ctx, query, hashString)
	if err != nil {
		return fmt.Errorf("executor.Exec: %w", err)
	}

	return nil
}
