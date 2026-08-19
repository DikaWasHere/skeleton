package gorm

import (
	"context"
	"errors"
	"time"

	domainauth "github.com/enterprise/fiber-ddd-skeleton/internal/domain/auth"
	"github.com/enterprise/fiber-ddd-skeleton/pkg/apperror"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type RefreshTokenModel struct {
	ID        uuid.UUID `gorm:"type:uuid;primaryKey"`
	UserID    uuid.UUID `gorm:"type:uuid;not null;index"`
	TokenHash string    `gorm:"type:varchar(64);uniqueIndex;not null"`
	ExpiresAt time.Time `gorm:"not null"`
	RevokedAt *time.Time
	CreatedAt time.Time
}

func (RefreshTokenModel) TableName() string { return "refresh_tokens" }

func toRefreshTokenModel(t *domainauth.RefreshToken) *RefreshTokenModel {
	return &RefreshTokenModel{
		ID:        t.ID,
		UserID:    t.UserID,
		TokenHash: t.TokenHash,
		ExpiresAt: t.ExpiresAt,
		RevokedAt: t.RevokedAt,
		CreatedAt: t.CreatedAt,
	}
}

func (m *RefreshTokenModel) toDomain() *domainauth.RefreshToken {
	return &domainauth.RefreshToken{
		ID:        m.ID,
		UserID:    m.UserID,
		TokenHash: m.TokenHash,
		ExpiresAt: m.ExpiresAt,
		RevokedAt: m.RevokedAt,
		CreatedAt: m.CreatedAt,
	}
}

type refreshTokenRepository struct {
	db *gorm.DB
}

func NewRefreshTokenRepository(db *gorm.DB) domainauth.RefreshTokenRepository {
	return &refreshTokenRepository{db: db}
}

func (r *refreshTokenRepository) Create(ctx context.Context, t *domainauth.RefreshToken) error {
	if err := dbFromContext(ctx, r.db).Create(toRefreshTokenModel(t)).Error; err != nil {
		return apperror.Internal("failed to create refresh token", err)
	}
	return nil
}

func (r *refreshTokenRepository) FindByHash(ctx context.Context, tokenHash string) (*domainauth.RefreshToken, error) {
	var model RefreshTokenModel
	if err := dbFromContext(ctx, r.db).First(&model, "token_hash = ?", tokenHash).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperror.NotFound("refresh token not found")
		}
		return nil, apperror.Internal("failed to find refresh token", err)
	}
	return model.toDomain(), nil
}

func (r *refreshTokenRepository) RevokeByHash(ctx context.Context, tokenHash string) error {
	if err := dbFromContext(ctx, r.db).Model(&RefreshTokenModel{}).
		Where("token_hash = ?", tokenHash).
		Update("revoked_at", time.Now().UTC()).Error; err != nil {
		return apperror.Internal("failed to revoke refresh token", err)
	}
	return nil
}

func (r *refreshTokenRepository) RevokeAllForUser(ctx context.Context, userID uuid.UUID) error {
	if err := dbFromContext(ctx, r.db).Model(&RefreshTokenModel{}).
		Where("user_id = ? AND revoked_at IS NULL", userID).
		Update("revoked_at", time.Now().UTC()).Error; err != nil {
		return apperror.Internal("failed to revoke refresh tokens", err)
	}
	return nil
}
