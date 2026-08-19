package documentcr

import "context"

// QueryParams adalah parameter filter untuk query DocumentCR.
type QueryParams struct {
	StartDate    *string
	EndDate      *string
	RequesterNIK string
	ApprovalNIK  string
	DocStatus    string
}

// QueryRepository ini "kontrak"/port yang dibutuhin domain buat baca data
// DocumentCR dari reporting database. Implementasi aslinya ada di layer
// infrastructure (SQLX). Domain gak pernah tau implementasi mana yang
// dipake di belakang layar.
type QueryRepository interface {
	FindAll(ctx context.Context, params QueryParams) ([]DocumentCR, error)
}
