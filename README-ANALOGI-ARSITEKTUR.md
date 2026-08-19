# Kamus Analogi: Arsitektur ↔ Dapur Restoran

Folder & istilah di kode ini **tetep pakai nama standar industri** (`domain`,
`application`, `infrastructure`, dst) — biar ilmu yang kita pelajarin di sini portable,
gampang nyambung kalau baca artikel/tutorial/project lain yang pakai Clean
Architecture/DDD juga.

Dokumen ini cuma "jembatan ngapalin" — analogi dapur restoran yang dipakai pas
ngobrol/belajar, dipetain ke istilah aslinya. Kalau udah hafal istilah aslinya, dokumen
ini boleh dilupain. SAK KAREPMU !!!

## PETA ISTILAH

| Istilah asli | Analogi dapur restoran | Tugasnya apa | Contoh di kode |
|---|---|---|---|
| `domain` | Resep asli dari Chef | Aturan bisnis paling murni, gak peduli teknologi/database apa | [internal/domain/user/entity.go](internal/domain/user/entity.go) |
| `application` | Chef yang masak | Eksekusi use case, manggil "bahan" lewat kontrak (interface) doang | [internal/application/user/service.go](internal/application/user/service.go) |
| `infrastructure` | Kulkas & tukang belanja beneran | Implementasi teknis nyata ke database/API luar | [internal/infrastructure/persistence/gorm/user_repository.go](internal/infrastructure/persistence/gorm/user_repository.go) |
| `interfaces/http` | Pelayan restoran | Terima pesanan (request) dari pelanggan, anter ke dapur, balikin makanan (response) | [internal/interfaces/http/handler/user_handler.go](internal/interfaces/http/handler/user_handler.go) |
| `container` | Manajer restoran | Kenalin chef, kulkas, & pelayan satu sama lain — sekali doang pas restoran buka | [internal/container/container.go](internal/container/container.go) |
| `pkg` | Peralatan dapur umum (pisau, panci) | Dipake bareng-bareng semua chef, gak nempel ke satu resep tertentu | [pkg/apperror](pkg/apperror), [pkg/response](pkg/response) |
| `Repository` (interface, di `domain`) | "Kontrak sama kulkas" yang ditulis di resep | "Gue butuh nyimpen/ambil data begini" — tanpa nyebut kulkas merek apa | [internal/domain/user/repository.go](internal/domain/user/repository.go) |
| `Repository` (implementasi, di `infrastructure`) | Kulkas beneran, merek tertentu | Implementasi teknis pakai GORM/SQLX | [internal/infrastructure/persistence/gorm/user_repository.go](internal/infrastructure/persistence/gorm/user_repository.go) |
| `Service` (di `application`) | Chef | Yang beneran eksekusi use case (register, login, dst) | [internal/application/auth/service.go](internal/application/auth/service.go) |
| `Handler` (di `interfaces/http`) | Pelayan | Terima order dari pelanggan, terusin ke chef, gak masak sendiri | [internal/interfaces/http/handler](internal/interfaces/http/handler) |
| `Middleware` | Satpam/among tamu di pintu masuk | Cek tiket VIP (JWT) sebelum boleh masuk, atau nyatet siapa aja yang dateng (logging) | [internal/interfaces/http/middleware](internal/interfaces/http/middleware) |
| `DTO` | Nota pesanan / struk | Bentuk data yang lewat di "meja", bukan resep asli si chef | [internal/interfaces/http/dto](internal/interfaces/http/dto) |
| `TxManager` (Unit of Work) | "Satu nota gabungan" | Beberapa pesanan di transaksi yang sama, dibayar SEKALIGUS atau batal SEMUA | [internal/application/shared/tx_manager.go](internal/application/shared/tx_manager.go) |
| `AppError` | Form komplain seragam | Semua komplain pelanggan (error) ditulis di form yang sama bentuknya | [pkg/apperror/error.go](pkg/apperror/error.go) |
| Response envelope | Piring saji standar | Semua makanan (response) disajikan di piring dengan bentuk yang sama | [pkg/response/response.go](pkg/response/response.go) |
