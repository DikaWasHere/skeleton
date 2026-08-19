package gorm

import (
	"context"

	"gorm.io/gorm"
)

type txContextKey struct{}

// TxManager ini implementasi asli dari application/shared.TxManager
// (pola Unit of Work) buat master database. Cuma di sini satu-satunya
// tempat di seluruh codebase yang manggil db.Transaction langsung —
// repository-repository lain gak perlu tau-menau apakah mereka lagi
// jalan di dalem transaksi atau enggak.
type TxManager struct {
	db *gorm.DB
}

func NewTxManager(db *gorm.DB) *TxManager {
	return &TxManager{db: db}
}

// WithinTransaction buka satu transaksi DB, terus jalanin fn dengan ctx
// yang udah "nempel" sama transaksi itu. Tiap kali repository GORM
// dipanggil pake ctx hasil ini (lewat dbFromContext), otomatis dia ikut
// nimbrung ke transaksi yang sama. Kalau fn balikin error, GORM otomatis
// rollback semuanya; kalau fn balikin nil, otomatis di-commit.
func (m *TxManager) WithinTransaction(ctx context.Context, fn func(ctx context.Context) error) error {
	return m.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		txCtx := context.WithValue(ctx, txContextKey{}, tx)
		return fn(txCtx)
	})
}

// dbFromContext bakal ngambil *gorm.DB yang udah "dititip" sama
// WithinTransaction di ctx. Kalau gak ketemu (artinya lagi dipanggil di
// luar transaksi — kasus paling umum buat baca/tulis satu statement doang),
// ya udah pakai koneksi biasa punya repository-nya.
func dbFromContext(ctx context.Context, fallback *gorm.DB) *gorm.DB {
	if tx, ok := ctx.Value(txContextKey{}).(*gorm.DB); ok {
		return tx
	}
	return fallback.WithContext(ctx)
}
