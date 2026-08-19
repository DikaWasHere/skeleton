// Package documentcr (layer application) ngatur use-case seputar
// aggregate DocumentCR — kayak "otak" yang manggil-manggil domain buat
// kerjain tugas. DTO di file ini cuma buat lewatin data antar service,
// bukan buat dikirim langsung ke luar (itu tugasnya DTO di layer HTTP).
package documentcr

import "time"

// ListDocumentCRInput adalah input filter dari HTTP layer ke service.
type ListDocumentCRInput struct {
	StartDate    *string
	EndDate      *string
	RequesterNIK string
	ApprovalNIK  string
	DocStatus    string
}

// DocumentCROutput adalah representasi satu DocumentCR yang siap dikirim
// ke HTTP layer sebagai response JSON.
type DocumentCROutput struct {
	ID            int64             `json:"id"`
	DocNumber     string            `json:"doc_number"`
	Subject       string            `json:"subject"`
	RequesterName string            `json:"requester_name"`
	RequesterNik  string            `json:"requester_nik"`
	DocStatus     string            `json:"doc_status"`
	CreatedAt     time.Time         `json:"created_at"`
	PICs          []GroupedPIC      `json:"pics"`
	Approvals     []GroupedApproval `json:"approvals"`
	Reviews       []GroupedReview   `json:"reviews"`
}

// GroupedPIC adalah PIC yang sudah dikelompokkan berdasarkan department.
type GroupedPIC struct {
	Department string    `json:"department"`
	Items      []PICItem `json:"items"`
}

// PICItem adalah satu data PIC di dalam satu department.
type PICItem struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
	NIK  string `json:"nik"`
}

// GroupedApproval adalah approval yang sudah dikelompokkan berdasarkan department.
type GroupedApproval struct {
	Department string         `json:"department"`
	Items      []ApprovalItem `json:"items"`
}

// ApprovalItem adalah satu data approval di dalam satu department.
type ApprovalItem struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
	NIK  string `json:"nik"`
}

// GroupedReview adalah review yang sudah dikelompokkan berdasarkan department.
type GroupedReview struct {
	Department string       `json:"department"`
	Items      []ReviewItem `json:"items"`
}

// ReviewItem adalah satu data review di dalam satu department.
type ReviewItem struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
	NIK  string `json:"nik"`
}
