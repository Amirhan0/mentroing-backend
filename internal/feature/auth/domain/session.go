package domain

import (
	"time"

	"github.com/google/uuid"
)

type Session struct {
	ID               int64
	UserID           uuid.UUID
	RefreshTokenHash string
	UserAgent        string
	IPHash           string
	ExpiresAt        time.Time
	Revoked          bool
	CreatedAt        time.Time
}

func (s Session) IsExpired() bool {
	return time.Now().After(s.ExpiresAt)
}

func NewSession(userID uuid.UUID, token, userAgent, ipHash string, expiresAt time.Time) Session {
	return Session{
		UserID:           userID,
		RefreshTokenHash: token,
		UserAgent:        userAgent,
		IPHash:           ipHash,
		ExpiresAt:        expiresAt,
		Revoked:          false,
		CreatedAt:        time.Now().UTC(),
	}
}
