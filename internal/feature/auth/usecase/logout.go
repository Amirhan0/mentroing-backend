package usecase

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
)

func (u *UseCase) Logout(ctx context.Context, rawRefreshToken string) error {
	if rawRefreshToken == "" {
		return nil
	}

	hash := sha256.Sum256([]byte(rawRefreshToken))
	hashString := hex.EncodeToString(hash[:])

	u.postgres.DeleteRefreshSession(ctx, hashString)
	return nil
}
