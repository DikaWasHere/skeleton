package user

import (
	"context"

	"github.com/google/uuid"
)

// Repository ini "kontrak"/port yang dibutuhin domain buat nyimpen data.
// Yang implementasi beneran (pake GORM, SQLX, atau in-memory buat testing)
// itu ada di layer infrastructure. Jadi domain gak pernah tau — dan emang
// gak perlu tau — implementasi mana yang lagi dipake di belakang layar.
type Repository interface {
	Create(ctx context.Context, u *User) error
	FindByID(ctx context.Context, id uuid.UUID) (*User, error)
	FindByEmail(ctx context.Context, email string) (*User, error)
	Update(ctx context.Context, u *User) error
	Delete(ctx context.Context, id uuid.UUID) error
	ExistsByEmail(ctx context.Context, email string) (bool, error)
}

// QueryRepository ini port terpisah, khusus buat baca data doang, dan
// "belakangnya" nempel ke reporting database (SQLX). Kenapa dipisah dari
// Repository di atas? Biar sisi nulis data (GORM, master DB) gak keganggu
// sama query list/search yang berat, yang jalan di database kedua.
// Ini semacam CQRS versi ringan — tanpa perlu event sourcing yang ribet.
type QueryRepository interface {
	List(ctx context.Context, params ListParams) ([]User, int64, error)
}

type ListParams struct {
	Page     int
	PageSize int
	Search   string
}

func (p ListParams) Offset() int {
	if p.Page <= 0 {
		return 0
	}
	return (p.Page - 1) * p.PageSize
}

func (p ListParams) Limit() int {
	if p.PageSize <= 0 {
		return 20
	}
	return p.PageSize
}
