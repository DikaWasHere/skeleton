// Package user isinya aggregate User: entity bisnis yang "murni" (pure),
// aturan-aturan wajibnya (invariant), sama kontrak repository yang
// dibutuhin. Package ini SENGAJA gak import Fiber, GORM, atau SQLX apapun
// — itu semua urusan infrastructure, domain gak boleh tau-menau soal itu.
package user

import (
	"time"

	"github.com/google/uuid"
)

type Role string

const (
	RoleAdmin Role = "admin"
	RoleUser  Role = "user"
)

// User adalah aggregate root buat bounded context "user". Gampangnya,
// ini "sumber kebenaran utama" soal data user di dalam sistem kita.
type User struct {
	ID           uuid.UUID
	Name         string
	Email        string
	PasswordHash string
	Role         Role
	IsActive     bool
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

// NewUser bikin User aggregate baru dengan nilai default (role otomatis
// "user", status aktif). Validasi detail tiap field (format email, panjang
// nama, dll) itu bukan tugas fungsi ini — itu udah dihandle di layer
// application lewat DTO. Fungsi ini cuma mastiin aturan level aggregate-nya
// bener aja.
func NewUser(name, email, passwordHash string) *User {
	now := time.Now().UTC()
	return &User{
		ID:           uuid.New(),
		Name:         name,
		Email:        email,
		PasswordHash: passwordHash,
		Role:         RoleUser,
		IsActive:     true,
		CreatedAt:    now,
		UpdatedAt:    now,
	}
}

func (u *User) Deactivate() {
	u.IsActive = false
	u.UpdatedAt = time.Now().UTC()
}

func (u *User) ChangePasswordHash(newHash string) {
	u.PasswordHash = newHash
	u.UpdatedAt = time.Now().UTC()
}
