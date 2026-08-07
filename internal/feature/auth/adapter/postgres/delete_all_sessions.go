package postgres

import (
	"context"
	"fmt"

	"github.com/Amirhan0/mentoring-backend/internal/infrastructure/transaction"
	"github.com/google/uuid"
)

func (p *Postgres) DeleteAllUserSessions(ctx context.Context, userID uuid.UUID) error {
	query := `DELETE FROM user_sessions
	WHERE user_id = $1`

	executor := transaction.TryExtractTX(ctx)

	_, err := executor.Exec(ctx, query, userID)
	if err != nil {
		return fmt.Errorf("executor.Exec: %w", err)
	}

	return nil
}
