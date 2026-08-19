// Package auth ngurusin state session/token, dan ini beda sama aggregate
// User. Refresh token dibikin jadi aggregate kecil sendiri, biar bisa
// di-revoke, di-rotate, atau expired tanpa harus ngoprek data User-nya.
package auth

import (
	"time"

	"github.com/google/uuid"
)

type RefreshToken struct {
	ID        uuid.UUID
	UserID    uuid.UUID
	TokenHash string // ini hash SHA-256 dari refresh token asli, token mentahnya sendiri gak pernah disimpen
	ExpiresAt time.Time
	RevokedAt *time.Time
	CreatedAt time.Time
}

func NewRefreshToken(userID uuid.UUID, tokenHash string, expiresAt time.Time) *RefreshToken {
	return &RefreshToken{
		ID:        uuid.New(),
		UserID:    userID,
		TokenHash: tokenHash,
		ExpiresAt: expiresAt,
		CreatedAt: time.Now().UTC(),
	}
}

// IsRevoked ngecek token ini udah dicabut/dibatalin belum.
func (t *RefreshToken) IsRevoked() bool {
	return t.RevokedAt != nil
}

// IsExpired ngecek token ini udah kadaluarsa belum.
func (t *RefreshToken) IsExpired() bool {
	return time.Now().UTC().After(t.ExpiresAt)
}

// Revoke nyabut/nge-invalidate token ini, biar gak bisa dipake lagi.
func (t *RefreshToken) Revoke() {
	now := time.Now().UTC()
	t.RevokedAt = &now
}
