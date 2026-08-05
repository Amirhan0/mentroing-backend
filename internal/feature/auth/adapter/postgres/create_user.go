package postgres

import (
	"context"
	"fmt"

	"github.com/Amirhan0/mentoring-backend/internal/feature/auth/domain"
	"github.com/Amirhan0/mentoring-backend/internal/infrastructure/transaction"
)

func (p *Postgres) CreateUser(ctx context.Context, user domain.User) error {
	query := `INSERT INTO users (id, phone, email, password_hash, name, role, status, created_at)
	VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`

	executor := transaction.TryExtractTX(ctx)

	_, err := executor.Exec(
		ctx,
		query,
		user.ID,
		user.Phone,
		user.Email,
		user.PasswordHash,
		user.Name,
		user.Role.String(),
		user.Status.String(),
		user.CreatedAt,
	)
	if err != nil {
		return fmt.Errorf("executor.Exec: %w", err)
	}

	return nil
}
