// Package dto isinya bentuk request/response yang "keliatan" dari luar
// (lewat HTTP/JSON). Sengaja dipisah dari DTO di layer application, jadi
// kalau kontrak API publik berubah, kode use-case di dalem gak ikut kena
// imbasnya.
package dto

// --- Auth ---

type RegisterRequest struct {
	Name     string `json:"name" validate:"required,min=2,max=100"`
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required,min=8,max=72"`
}

type LoginRequest struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required"`
}

type RefreshRequest struct {
	RefreshToken string `json:"refresh_token" validate:"required"`
}

type LogoutRequest struct {
	RefreshToken string `json:"refresh_token" validate:"required"`
}

// --- User ---

type UpdateUserRequest struct {
	Name string `json:"name" validate:"omitempty,min=2,max=100"`
}

// --- Document CR ---

// DocumentCRListRequest adalah filter untuk DocumentCR endpoint.
// Saat ini filter dikirim lewat query parameters, struct ini
// berguna sebagai referensi dokumentasi.
type DocumentCRListRequest struct {
	StartDate    string `json:"start_date" validate:"omitempty"`    // format: YYYY-MM-DD
	EndDate      string `json:"end_date" validate:"omitempty"`      // format: YYYY-MM-DD
	RequesterNIK string `json:"requester_nik" validate:"omitempty"` // NIK requester
	ApprovalNIK  string `json:"approval_nik" validate:"omitempty"`  // NIK approver
	DocStatus    string `json:"doc_status" validate:"omitempty"`    // comma-separated status
}
