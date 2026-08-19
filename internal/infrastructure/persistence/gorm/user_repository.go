package gorm

import (
	"context"
	"errors"

	domainuser "github.com/enterprise/fiber-ddd-skeleton/internal/domain/user"
	"github.com/enterprise/fiber-ddd-skeleton/pkg/apperror"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type userRepository struct {
	db *gorm.DB
}

// NewUserRepository ini implementasi asli dari domainuser.Repository,
// pake GORM buat ngobrol ke master (write) database PostgreSQL.
func NewUserRepository(db *gorm.DB) domainuser.Repository {
	return &userRepository{db: db}
}

func (r *userRepository) Create(ctx context.Context, u *domainuser.User) error {
	model := toUserModel(u)
	if err := dbFromContext(ctx, r.db).Create(model).Error; err != nil {
		return apperror.Internal("failed to create user", err)
	}
	return nil
}

func (r *userRepository) FindByID(ctx context.Context, id uuid.UUID) (*domainuser.User, error) {
	var model UserModel
	if err := dbFromContext(ctx, r.db).First(&model, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, domainuser.ErrNotFound
		}
		return nil, apperror.Internal("failed to find user", err)
	}
	return model.toDomain(), nil
}

func (r *userRepository) FindByEmail(ctx context.Context, email string) (*domainuser.User, error) {
	var model UserModel
	if err := dbFromContext(ctx, r.db).First(&model, "email = ?", email).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, domainuser.ErrNotFound
		}
		return nil, apperror.Internal("failed to find user", err)
	}
	return model.toDomain(), nil
}

func (r *userRepository) Update(ctx context.Context, u *domainuser.User) error {
	model := toUserModel(u)
	if err := dbFromContext(ctx, r.db).Model(&UserModel{}).Where("id = ?", u.ID).Updates(model).Error; err != nil {
		return apperror.Internal("failed to update user", err)
	}
	return nil
}

func (r *userRepository) Delete(ctx context.Context, id uuid.UUID) error {
	if err := dbFromContext(ctx, r.db).Delete(&UserModel{}, "id = ?", id).Error; err != nil {
		return apperror.Internal("failed to delete user", err)
	}
	return nil
}

func (r *userRepository) ExistsByEmail(ctx context.Context, email string) (bool, error) {
	var count int64
	if err := dbFromContext(ctx, r.db).Model(&UserModel{}).Where("email = ?", email).Count(&count).Error; err != nil {
		return false, apperror.Internal("failed to check user existence", err)
	}
	return count > 0, nil
}
