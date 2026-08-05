package usecase

import (
	"context"
	"time"

	"github.com/Amirhan0/mentoring-backend/internal/feature/auth/domain"
	"github.com/google/uuid"
)

type Postgres interface {
	// User
	CreateUser(ctx context.Context, user domain.User) error
	GetUserByEmail(ctx context.Context, email string) (domain.User, error)
	GetUserByID(ctx context.Context, userID uuid.UUID) (domain.User, error)

	// Session (Refresh)
	SaveRefreshSession(ctx context.Context, session domain.Session) error
	GetRefreshSession(ctx context.Context, hashString string) (domain.Session, error)
	// logout
	DeleteRefreshSession(ctx context.Context, hashString string) error
	DeleteAllUserSessions(ctx context.Context, userID uuid.UUID) error
}

type Redis interface{}

type TokenManager interface {
	GenerateAccessToken(userID uuid.UUID, role string) (string, error)
	AccessTTL() time.Duration
	RefreshTTL() time.Duration
}

type UseCase struct {
	postgres Postgres
	redis    Redis
	tokens   TokenManager
}

func New(postgres Postgres, redis Redis, tokens TokenManager) *UseCase {
	return &UseCase{
		postgres: postgres,
		redis:    redis,
		tokens:   tokens,
	}
}
