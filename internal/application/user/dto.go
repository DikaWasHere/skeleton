// Package user (di layer application) ini yang ngatur use case seputar
// aggregate User — kayak "otak" yang manggil-manggil domain buat kerjain
// tugas. Dia cuma gantungan sama interface/port dari domain, bukan sama
// implementasi infrastructure yang beneran (GORM, SQLX, dll).
package user

import (
	"time"

	"github.com/enterprise/fiber-ddd-skeleton/internal/domain/user"
	"github.com/google/uuid"
)

type UserResponse struct {
	ID        uuid.UUID `json:"id"`
	Name      string    `json:"name"`
	Email     string    `json:"email"`
	Role      string    `json:"role"`
	IsActive  bool      `json:"is_active"`
	CreatedAt time.Time `json:"created_at"`
}

func ToResponse(u *user.User) UserResponse {
	return UserResponse{
		ID:        u.ID,
		Name:      u.Name,
		Email:     u.Email,
		Role:      string(u.Role),
		IsActive:  u.IsActive,
		CreatedAt: u.CreatedAt,
	}
}

func ToResponseList(users []user.User) []UserResponse {
	out := make([]UserResponse, 0, len(users))
	for _, u := range users {
		out = append(out, ToResponse(&u))
	}
	return out
}

type UpdateUserInput struct {
	Name string
}

type ListUsersInput struct {
	Page     int
	PageSize int
	Search   string
}
