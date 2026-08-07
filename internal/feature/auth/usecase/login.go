package usecase

import (
	"context"
	"fmt"

	"github.com/Amirhan0/mentoring-backend/internal/feature/auth/domain"
	"github.com/Amirhan0/mentoring-backend/internal/feature/auth/dto"
	"golang.org/x/crypto/bcrypt"
)

func (u *UseCase) Login(ctx context.Context, input dto.LoginInput) (dto.AuthOutput, string, error) {
	user, err := u.postgres.GetUserByEmail(ctx, input.Email)
	if err != nil {
		return dto.AuthOutput{}, "", domain.ErrInvalidCredentials
	}

	err = bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(input.Password))
	if err != nil {
		return dto.AuthOutput{}, "", domain.ErrInvalidCredentials
	}

	accessToken, err := u.tokens.GenerateAccessToken(user.ID, user.Role.String())
	if err != nil {
		return dto.AuthOutput{}, "", fmt.Errorf("tokens.GenerateAccessToken: %w", err)
	}
	expiresTTL := u.tokens.AccessTTL()

	refreshToken, err := u.CreateRefreshToken(ctx, user.ID, input.UserAgent, input.UserIP)
	if err != nil {
		return dto.AuthOutput{}, "", fmt.Errorf("CreateRefreshToken: %w", err)
	}

	output := dto.NewAuthOutput(accessToken, expiresTTL, user)

	return output, refreshToken, nil
}
