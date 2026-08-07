package usecase

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"time"

	"github.com/Amirhan0/mentoring-backend/internal/feature/auth/domain"
	"github.com/Amirhan0/mentoring-backend/internal/feature/auth/dto"
	"github.com/google/uuid"
	"github.com/rs/zerolog/log"
)

func (u *UseCase) CreateRefreshToken(ctx context.Context, userID uuid.UUID, userAgent, userIP string) (string, error) {
	plainToken := uuid.New().String()

	hash := sha256.Sum256([]byte(plainToken))
	hashString := hex.EncodeToString(hash[:])
	expiresAt := time.Now().Add(u.tokens.RefreshTTL())

	ipHashBytes := sha256.Sum256([]byte(userIP))
	IpHash := hex.EncodeToString(ipHashBytes[:])

	session := domain.NewSession(userID, hashString, userAgent, IpHash, expiresAt)
	err := u.postgres.SaveRefreshSession(ctx, session)
	if err != nil {
		return "", err
	}

	return plainToken, nil
}

func (u *UseCase) Refresh(ctx context.Context, input dto.RefreshInput) (dto.AuthOutput, string, error) {
	hash := sha256.Sum256([]byte(input.RefreshToken))
	hashString := hex.EncodeToString(hash[:])

	session, err := u.postgres.GetRefreshSession(ctx, hashString)
	if err != nil {
		return dto.AuthOutput{}, "", domain.ErrInvalidRefreshToken
	}
	if session.Revoked || session.IsExpired() {
		return dto.AuthOutput{}, "", domain.ErrInvalidRefreshToken
	}

	user, err := u.postgres.GetUserByID(ctx, session.UserID)
	if err != nil {
		return dto.AuthOutput{}, "", domain.ErrInvalidRefreshToken
	}
	if user.Status == domain.StatusBanned || user.IsDeleted() {
		return dto.AuthOutput{}, "", domain.ErrInvalidRefreshToken
	}

	err = u.postgres.DeleteRefreshSession(ctx, hashString)
	if err != nil {
		log.Error().Err(err).Msg("postgres.DeleteRefreshSession")
	}

	accessToken, err := u.tokens.GenerateAccessToken(user.ID, user.Role.String())
	if err != nil {
		return dto.AuthOutput{}, "", fmt.Errorf("tokens.GenerateAccessToken: %w", err)
	}
	expiresTTL := u.tokens.AccessTTL()

	refreshToken, err := u.CreateRefreshToken(ctx, user.ID, input.UserAgent, input.UserIP)
	if err != nil {
		return dto.AuthOutput{}, "", domain.ErrInvalidRefreshToken
	}

	output := dto.NewAuthOutput(accessToken, expiresTTL, user)

	return output, refreshToken, nil
}
