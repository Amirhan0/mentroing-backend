package usecase

import (
	"context"

	"github.com/Amirhan0/mentoring-backend/internal/feature/auth/domain"
	"github.com/google/uuid"
)

func (u *UseCase) GetProfile(ctx context.Context, userID uuid.UUID) (domain.UserInfo, error) {
	user, err := u.postgres.GetUserByID(ctx, userID)
	if err != nil {
		return domain.UserInfo{}, domain.ErrUserNotFound
	}

	if user.Status == domain.StatusBanned || user.IsDeleted() {
		return domain.UserInfo{}, domain.ErrUserNotFound
	}

	return domain.NewUserInfo(user), nil
}
