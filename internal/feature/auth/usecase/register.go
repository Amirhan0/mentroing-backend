package usecase

import (
	"context"
	"fmt"

	"github.com/Amirhan0/mentoring-backend/internal/feature/auth/domain"
	"github.com/Amirhan0/mentoring-backend/internal/feature/auth/dto"
	"golang.org/x/crypto/bcrypt"
)

func (u *UseCase) Register(ctx context.Context, input dto.RegisterInput) (dto.RegisterOutput, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(input.Password), 12)
	if err != nil {
		return dto.RegisterOutput{}, fmt.Errorf("bcrypt.GenerateFromPassword: %w", err)
	}

	user := domain.NewUser(
		input.Phone,
		input.Email,
		string(hash),
		input.Name)

	err = u.postgres.CreateUser(ctx, user)
	if err != nil {
		return dto.RegisterOutput{}, fmt.Errorf("u.postgres.CreateUser: %w", err)
	}

	output := dto.RegisterOutput{
		User: domain.NewUserInfo(user),
	}

	return output, nil
}
