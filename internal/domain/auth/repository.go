package auth

import (
	"context"

	"github.com/google/uuid"
)

// RefreshTokenRepository ini kontrak buat nyimpen & ngurus refresh token
// di database. Implementasi aslinya ada di layer infrastructure.
type RefreshTokenRepository interface {
	Create(ctx context.Context, t *RefreshToken) error
	FindByHash(ctx context.Context, tokenHash string) (*RefreshToken, error)
	RevokeByHash(ctx context.Context, tokenHash string) error
	RevokeAllForUser(ctx context.Context, userID uuid.UUID) error
}
