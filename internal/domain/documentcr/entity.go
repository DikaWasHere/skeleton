// Package documentcr isinya aggregate DocumentCR: entity bisnis yang
// "murni" (pure), sama kontrak repository yang dibutuhin. Package ini
// SENGAJA gak import Fiber, GORM, atau SQLX apapun — itu semua urusan
// infrastructure, domain gak boleh tau-menau soal itu.
package documentcr

import "time"

// DocumentCR adalah aggregate root buat bounded context "document change request".
type DocumentCR struct {
	ID            int64
	DocNumber     string
	Subject       string
	RequesterName string
	RequesterNik  string
	DocStatus     string
	CreatedAt     time.Time
	PICs          []Pic
	Approvals     []Approval
	Reviews       []Review
}

// Pic adalah entitas yang merepresentasikan Person In Charge untuk DocumentCR.
type Pic struct {
	ID         int64
	DocCrID    int64
	PicName    string
	PicNik     string
	Department string
	Status     string
	CreatedAt  time.Time
}

// Approval adalah entitas yang merepresentasikan approval untuk DocumentCR.
type Approval struct {
	ID           int64
	DocCrID      int64
	ApprovalName string
	ApprovalNik  string
	Department   string
	Status       string
	CreatedAt    time.Time
}

// Review adalah entitas yang merepresentasikan review untuk DocumentCR.
type Review struct {
	ID         int64
	DocCrID    int64
	ReviewName string
	ReviewNik  string
	Department string
	Status     string
	CreatedAt  time.Time
}
