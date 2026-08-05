package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/Amirhan0/mentoring-backend/internal/feature/auth/domain"
	"github.com/Amirhan0/mentoring-backend/internal/infrastructure/transaction"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

func (p *Postgres) GetUserByEmail(ctx context.Context, email string) (domain.User, error) {

	query := `SELECT id, phone, email, password_hash, name, role, status, created_at
	FROM users
	WHERE email = $1 AND deleted_at IS NULL`

	executor := transaction.TryExtractTX(ctx)

	var (
		user      domain.User
		roleStr   string
		statusStr string
	)

	err := executor.QueryRow(ctx, query, email).Scan(
		&user.ID,
		&user.Phone,
		&user.Email,
		&user.PasswordHash,
		&user.Name,
		&roleStr,
		&statusStr,
		&user.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.User{}, domain.ErrInvalidCredentials
		}
		return domain.User{}, fmt.Errorf("executor.QueryRow: %w", err)
	}

	user.Role = domain.NewRole(roleStr)
	user.Status = domain.NewStatus(statusStr)

	return user, nil
}

func (p *Postgres) GetUserByID(ctx context.Context, userID uuid.UUID) (domain.User, error) {

	query := `SELECT id, phone, email, password_hash, name, role, status, created_at
	FROM users
	WHERE id = $1 AND deleted_at IS NULL`

	executor := transaction.TryExtractTX(ctx)

	var (
		user      domain.User
		roleStr   string
		statusStr string
	)

	err := executor.QueryRow(ctx, query, userID).Scan(
		&user.ID,
		&user.Phone,
		&user.Email,
		&user.PasswordHash,
		&user.Name,
		&roleStr,
		&statusStr,
		&user.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.User{}, domain.ErrInvalidCredentials
		}
		return domain.User{}, fmt.Errorf("executor.QueryRow: %w", err)
	}

	user.Role = domain.NewRole(roleStr)
	user.Status = domain.NewStatus(statusStr)

	return user, nil
}
