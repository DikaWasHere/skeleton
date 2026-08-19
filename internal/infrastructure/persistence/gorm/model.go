// Package gorm ini isinya adapter infrastructure yang pake GORM buat
// ngobrol sama master (write) database PostgreSQL. Tiap file di sini
// nge-mapping satu aggregate domain ke model GORM, sekaligus implementasi
// port repository yang sesuai.
package gorm

import (
	"time"

	domainuser "github.com/enterprise/fiber-ddd-skeleton/internal/domain/user"
	"github.com/google/uuid"
)

// UserModel ini "versi GORM" dari aggregate User, khusus buat nyimpen ke
// database. Sengaja dipisah dari domainuser.User, biar entity domain-nya
// tetep bersih — gak kecampur tag ORM atau printilan GORM lainnya.
type UserModel struct {
	ID           uuid.UUID `gorm:"type:uuid;primaryKey"`
	Name         string    `gorm:"type:varchar(255);not null"`
	Email        string    `gorm:"type:varchar(255);uniqueIndex;not null"`
	PasswordHash string    `gorm:"type:varchar(255);not null"`
	Role         string    `gorm:"type:varchar(50);not null;default:user"`
	IsActive     bool      `gorm:"not null;default:true"`
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

func (UserModel) TableName() string { return "users" }

func toUserModel(u *domainuser.User) *UserModel {
	return &UserModel{
		ID:           u.ID,
		Name:         u.Name,
		Email:        u.Email,
		PasswordHash: u.PasswordHash,
		Role:         string(u.Role),
		IsActive:     u.IsActive,
		CreatedAt:    u.CreatedAt,
		UpdatedAt:    u.UpdatedAt,
	}
}

func (m *UserModel) toDomain() *domainuser.User {
	return &domainuser.User{
		ID:           m.ID,
		Name:         m.Name,
		Email:        m.Email,
		PasswordHash: m.PasswordHash,
		Role:         domainuser.Role(m.Role),
		IsActive:     m.IsActive,
		CreatedAt:    m.CreatedAt,
		UpdatedAt:    m.UpdatedAt,
	}
}
