package v1

import (
	"context"

	"github.com/Amirhan0/mentoring-backend/internal/feature/auth/domain"
	"github.com/Amirhan0/mentoring-backend/internal/feature/auth/dto"
	"github.com/google/uuid"
)

type UseCase interface {
	Login(ctx context.Context, input dto.LoginInput) (dto.AuthOutput, string, error)
	Register(ctx context.Context, input dto.RegisterInput) (dto.RegisterOutput, error)
	CreateRefreshToken(ctx context.Context, userID uuid.UUID, userAgent, userIP string) (string, error)
	Refresh(ctx context.Context, input dto.RefreshInput) (dto.AuthOutput, string, error)
	Logout(ctx context.Context, refreshToken string) error
	GetProfile(ctx context.Context, userID uuid.UUID) (domain.UserInfo, error)
}

type Handlers struct {
	usecase UseCase
}

func New(uc UseCase) *Handlers {
	return &Handlers{
		usecase: uc,
	}
}
