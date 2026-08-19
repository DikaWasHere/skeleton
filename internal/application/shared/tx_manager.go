// Package shared isinya kontrak-kontrak yang dipake bareng-bareng sama
// banyak application service, tapi gak "kepunyaan" satu aggregate doang
// — sekarang isinya baru satu: koordinasi transaksi lintas-repository
// (biasa disebut pola Unit of Work).
package shared

import "context"

// TxManager ini yang jalanin fn di dalem satu transaksi atomic. Semua
// repository yang dipanggil pake ctx dari dalem fn bakal ikut nimbrung di
// transaksi yang sama: kalau fn balikin error, SEMUA perubahan di-rollback
// (dibatalin total); kalau fn balikin nil, semuanya di-commit (disimpen
// beneran).
//
// Layer application cuma gantungan ke interface ini doang — implementasi
// aslinya (misal yang berbasis GORM) ada di infrastructure. Jadi kode
// use-case tetep bersih, gak perlu import ORM/SQL driver apapun.
type TxManager interface {
	WithinTransaction(ctx context.Context, fn func(ctx context.Context) error) error
}
