// Package sqlx ini isinya adapter infrastructure yang pake SQLX/raw SQL
// buat ngobrol sama reporting (read) database PostgreSQL — database
// FISIK TERPISAH (misal read replica) yang khusus dipake buat query
// list/search/agregasi, biar gak rebutan resource sama traffic tulis-data
// di master database.
package sqlx

import (
	"context"
	"fmt"
	"strings"
	"time"

	domainuser "github.com/enterprise/fiber-ddd-skeleton/internal/domain/user"
	"github.com/enterprise/fiber-ddd-skeleton/pkg/apperror"
	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
)

// userRow ini struct yang persis niruin kolom-kolom tabel `users` (yang
// udah direplikasi ke reporting database), dibaca pake SQL biasa lewat
// SQLX — jadi bukan lewat ORM kayak GORM.
type userRow struct {
	ID        uuid.UUID `db:"id"`
	Name      string    `db:"name"`
	Email     string    `db:"email"`
	Role      string    `db:"role"`
	IsActive  bool      `db:"is_active"`
	CreatedAt time.Time `db:"created_at"`
	UpdatedAt time.Time `db:"updated_at"`
}

func (r userRow) toDomain() domainuser.User {
	return domainuser.User{
		ID:        r.ID,
		Name:      r.Name,
		Email:     r.Email,
		Role:      domainuser.Role(r.Role),
		IsActive:  r.IsActive,
		CreatedAt: r.CreatedAt,
		UpdatedAt: r.UpdatedAt,
	}
}

type userQueryRepository struct {
	db *sqlx.DB
}

// NewUserQueryRepository ini implementasi asli dari domainuser.QueryRepository,
// pake SQLX buat ngobrol ke reporting (read) database PostgreSQL.
func NewUserQueryRepository(db *sqlx.DB) domainuser.QueryRepository {
	return &userQueryRepository{db: db}
}

func (r *userQueryRepository) List(ctx context.Context, params domainuser.ListParams) ([]domainuser.User, int64, error) {
	var (
		rows       []userRow
		total      int64
		conditions []string
		args       []interface{}
	)

	if params.Search != "" {
		conditions = append(conditions, "(name ILIKE $1 OR email ILIKE $1)")
		args = append(args, "%"+params.Search+"%")
	}

	where := ""
	if len(conditions) > 0 {
		where = "WHERE " + strings.Join(conditions, " AND ")
	}

	countQuery := "SELECT COUNT(*) FROM users " + where
	if err := r.db.GetContext(ctx, &total, r.db.Rebind(countQuery), args...); err != nil {
		return nil, 0, apperror.Internal("failed to count users", err)
	}

	listQuery := `
		SELECT id, name, email, role, is_active, created_at, updated_at
		FROM users
		` + where + `
		ORDER BY created_at DESC
		LIMIT ` + placeholder(len(args)+1) + ` OFFSET ` + placeholder(len(args)+2)

	args = append(args, params.Limit(), params.Offset())

	if err := r.db.SelectContext(ctx, &rows, r.db.Rebind(listQuery), args...); err != nil {
		return nil, 0, apperror.Internal("failed to list users", err)
	}

	users := make([]domainuser.User, 0, len(rows))
	for _, row := range rows {
		users = append(users, row.toDomain())
	}

	return users, total, nil
}

// placeholder ngasilin placeholder ala Postgres, misal "$1", "$2", dst —
// dipake pas nyusun query LIMIT/OFFSET secara dinamis di atas.
func placeholder(n int) string {
	return fmt.Sprintf("$%d", n)
}
