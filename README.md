# fiber-ddd-skeleton

Skeleton microservice Go kelas enterprise: **Fiber** + **PostgreSQL** (dua database)
+ **SQLX & GORM** + **JWT auth** + **Domain-Driven Design** + **Clean Architecture**.

> Baru belajar istilah `domain`/`application`/`infrastructure`/`interfaces`? Cek
> [ANALOGI-ARSITEKTUR.md](ANALOGI-ARSITEKTUR.md) — kamus analogi dapur restoran buat
> bantu ngafal, tanpa ngerubah nama folder aslinya.

## Arsitektur

```
cmd/server            entrypoint: config -> container -> router -> serve, plus graceful shutdown
config/                konfigurasi berbasis env (viper + godotenv), divalidasi pas app start

internal/
  domain/              entity bisnis yang "murni" + port repository (interface).
                        Gak ada import Fiber/GORM/SQLX di sini, titik.
    user/              aggregate User, port Repository & QueryRepository, error khusus domain
    auth/               aggregate RefreshToken, port RefreshTokenRepository

  application/         use case (service layer). Cuma gantungan ke port domain doang.
    user/               CRUD profil, listing user
    auth/               register, login, refresh (rotasi token), logout

  infrastructure/      adapter yang implementasi port domain
    persistence/gorm/   master (write) DB — model + repository GORM
    persistence/sqlx/   reporting (read) DB — SQLX, query SQL tulis tangan

  interfaces/http/     delivery layer, ini yang "ngomong" sama dunia luar
    dto/                struct request/response + tag validasi
    handler/            handler Fiber, sengaja dibikin tipis — parse, panggil service, jawab
    middleware/         JWT auth, RBAC, request ID, logging terstruktur, error handler
    router/             pendaftaran route

  container/            composition root — dependency injection manual, gak pake framework

pkg/                   library bareng yang gak nempel ke framework tertentu
  apperror/             satu tipe error yang bawa HTTP status + kode buat mesin
  response/              amplop JSON standar
  validator/              pembungkus go-playground/validator -> pesan error yang enak dibaca
  logger/                setup zerolog (mode JSON atau console)
  database/               bootstrap koneksi GORM + SQLX, pooling, ping buat health check
  jwtutil/                nerbitin & ngecek access/refresh token
  hash/                   hash password pake bcrypt, hash token pake SHA-256

migrations/            migrasi SQL pake golang-migrate
```

### Kenapa dua database?

Skeleton ini nunjukin pola **multi-database ala CQRS** yang lumrah dipake di sistem
enterprise:

- **Master DB** (`MASTER_DB_*`) — buat nulis data. Aggregate (`User`, `RefreshToken`)
  disimpen di sini lewat **GORM**, yang enaknya ORM (mapping struct ke tabel) buat
  transaksi tulis-data.
- **Reporting DB** (`REPORTING_DB_*`) — buat baca data, misalnya di production ini bisa
  jadi read-replica streaming atau reporting store yang udah didenormalisasi. Query
  list/search jalan di sini lewat **SQLX** dengan SQL yang di-tuning manual, biar beban
  reporting/analitik gak ganggu traffic tulis-data di master.

Dua-duanya punya connection pool sendiri-sendiri, dan di-health-check terpisah juga
(`/readyz`).

### Transaksi (Unit of Work)

`internal/application/shared.TxManager` ini "port" yang dipake service application
buat jalanin beberapa panggilan repository jadi satu operasi atomic, tanpa perlu
import GORM langsung:

```go
type TxManager interface {
    WithinTransaction(ctx context.Context, fn func(ctx context.Context) error) error
}
```

`internal/infrastructure/persistence/gorm.TxManager` yang implementasi beneran: dia
buka `db.Transaction(...)`, nitip `*gorm.DB` transaksional itu ke `ctx` yang dilempar
ke `fn`, terus tiap panggilan repository gorm yang pake `ctx` itu (lewat helper
internal `dbFromContext`) otomatis ikut nimbrung ke transaksi yang sama. Kalau `fn`
balikin `nil` = commit; kalau balikin error = semuanya di-rollback.

Ada dua use case di `internal/application/auth/service.go` yang nunjukin ini beneran
dipake:

- **Register** — bikin baris user sekaligus nerbitin refresh token pertamanya
  bareng-bareng. Kalau nerbitin token-nya gagal, baris user ikut di-rollback juga,
  jadi gak ada akun "nyasar" yang gagal register tapi kadung kesimpen.
- **Refresh** — nge-revoke refresh token yang dikirim user terus masukin token
  penggantinya, semua dalam satu transaksi. Jadi kalau gagal di tengah-tengah proses
  rotasi, user gak bakal berakhir tanpa token valid sama sekali, atau malah punya dua
  token valid bareng-bareng.

### Aturan layering

- `domain` gak gantungan ke apapun di repo ini.
- `application` cuma gantungan ke `domain` (port-nya doang), gak boleh langsung ke
  `infrastructure` atau `interfaces`.
- `infrastructure` implementasi port `domain`; boleh import `domain`, tapi gak boleh
  import `application`/`interfaces`.
- `interfaces/http` gantungan ke `application` (use case), gak boleh langsung ke
  `infrastructure`.
- `container` satu-satunya tempat semua layer "ketemu" — di sinilah infrastructure
  konkret disambungin ke application service, terus hasilnya dikasih ke interfaces layer.

## Cara mulai

```bash
cp .env.example .env
# edit .env — minimal isi JWT secret yang beneran, jangan dibiarin kosong walau cuma buat lokal

go mod tidy

# Nyalain dua instance Postgres-nya
docker compose up -d postgres-master postgres-reporting

# Jalanin migration (butuh CLI golang-migrate: https://github.com/golang-migrate/migrate)
make migrate-up

# Jalanin API-nya
make run
```

API-nya jalan di `HTTP_PORT` (default-nya `8080`).

## Daftar endpoint API

| Method | Path                  | Auth          | Keterangan                                 |
|--------|-----------------------|---------------|---------------------------------------------|
| GET    | /livez                | tanpa auth    | cek proses masih hidup apa enggak           |
| GET    | /readyz               | tanpa auth    | cek siap ngelayanin traffic (ping dua DB)   |
| POST   | /api/v1/auth/register | tanpa auth    | bikin akun, balikin token                   |
| POST   | /api/v1/auth/login    | tanpa auth    | balikin access + refresh token              |
| POST   | /api/v1/auth/refresh  | tanpa auth    | rotasi refresh token                        |
| POST   | /api/v1/auth/logout   | tanpa auth    | nge-revoke refresh token                    |
| GET    | /api/v1/users/me      | Bearer        | profil user yang lagi login                 |
| GET    | /api/v1/users         | Bearer+admin  | daftar user, paginated (dari reporting DB)  |
| GET    | /api/v1/users/:id     | Bearer+admin  | ambil user by id                            |
| PUT    | /api/v1/users/:id     | Bearer+admin  | update user                                 |
| DELETE | /api/v1/users/:id     | Bearer+admin  | nonaktifin user                             |

Semua response pakai satu amplop JSON yang sama (`pkg/response`):

```json
{ "success": true, "message": "...", "data": { } }
{ "success": false, "error": { "code": "VALIDATION_ERROR", "message": "..." } }
```

## Testing

```bash
make test
```

Layer domain dan application cuma gantungan ke interface, jadi unit test bisa pake
fake in-memory buat gantiin `domain.Repository`/`domain.QueryRepository` — gak perlu
nyentuh Postgres beneran. Taro fake-nya di `test/mocks`.

## Menambah fitur baru (contoh: CRUD Role)

Alurnya selalu dari layer paling "murni" (`domain`) merambat ke luar — soalnya layer
luar (`application`, `infrastructure`, `interfaces`) itu yang gantungan ke `domain`,
bukan sebaliknya. Urutan pengerjaannya:

1. **`internal/domain/role/entity.go`** — entity murni-nya dulu:

   ```go
   package role

   import (
       "time"
       "github.com/google/uuid"
   )

   type Role struct {
       ID          uuid.UUID
       Name        string
       Description string
       CreatedAt   time.Time
       UpdatedAt   time.Time
   }

   func NewRole(name, description string) *Role {
       now := time.Now().UTC()
       return &Role{
           ID:          uuid.New(),
           Name:        name,
           Description: description,
           CreatedAt:   now,
           UpdatedAt:   now,
       }
   }
   ```

2. **`internal/domain/role/repository.go`** — kontrak/port yang dibutuhin, pola sama
   kayak [internal/domain/user/repository.go](internal/domain/user/repository.go):

   ```go
   package role

   import (
       "context"
       "github.com/google/uuid"
   )

   type Repository interface {
       Create(ctx context.Context, r *Role) error
       FindByID(ctx context.Context, id uuid.UUID) (*Role, error)
       FindAll(ctx context.Context) ([]Role, error)
       Update(ctx context.Context, r *Role) error
       Delete(ctx context.Context, id uuid.UUID) error
   }
   ```

   Catatan: Role itu data referensi kecil (bukan data besar yang butuh query berat
   kayak listing User), jadi gak perlu `QueryRepository` terpisah pakai SQLX — cukup
   satu `Repository` biasa lewat GORM. Pola split read/write cuma dipakai buat fitur
   yang emang butuh.

3. **`internal/domain/role/errors.go`**:

   ```go
   package role

   import "github.com/enterprise/fiber-ddd-skeleton/pkg/apperror"

   var (
       ErrNotFound  = apperror.NotFound("role not found")
       ErrNameTaken = apperror.Conflict("role name already exists")
   )
   ```

4. **`internal/application/role/service.go`** — use case-nya, niru pola
   [internal/application/user/service.go](internal/application/user/service.go):
   panggil repo, terapin aturan bisnis, mapping ke response DTO.

   ```go
   package role

   type Service interface {
       Create(ctx context.Context, in CreateRoleInput) (*RoleResponse, error)
       GetByID(ctx context.Context, id uuid.UUID) (*RoleResponse, error)
       List(ctx context.Context) ([]RoleResponse, error)
       Update(ctx context.Context, id uuid.UUID, in UpdateRoleInput) (*RoleResponse, error)
       Delete(ctx context.Context, id uuid.UUID) error
   }
   ```

5. **`internal/infrastructure/persistence/gorm/role_repository.go`** — implementasi
   asli, niru pola
   [internal/infrastructure/persistence/gorm/user_repository.go](internal/infrastructure/persistence/gorm/user_repository.go):
   bikin `RoleModel` (struct dengan tag `gorm:"..."`), fungsi `toDomain()`/`toModel()`,
   dan tiap method pakai `dbFromContext(ctx, r.db)` biar otomatis ikut transaksi kalau
   dipanggil dari dalam `WithinTransaction`.

6. **`internal/interfaces/http/dto/request.go`** — tambahin request barunya:

   ```go
   type CreateRoleRequest struct {
       Name        string `json:"name" validate:"required,min=2,max=50"`
       Description string `json:"description" validate:"max=255"`
   }

   type UpdateRoleRequest struct {
       Name        string `json:"name" validate:"omitempty,min=2,max=50"`
       Description string `json:"description" validate:"omitempty,max=255"`
   }
   ```

7. **`internal/interfaces/http/handler/role_handler.go`** — niru
   [internal/interfaces/http/handler/user_handler.go](internal/interfaces/http/handler/user_handler.go):
   parse request, panggil service, balikin lewat `response.OK`/`response.Fail`.

8. **Daftarin route** di `internal/interfaces/http/router/router.go`:

   ```go
   roles := v1.Group("/roles", middleware.JWTAuth(tokenManager), middleware.RequireRole("admin"))
   roles.Post("/", h.Role.Create)
   roles.Get("/", h.Role.List)
   roles.Get("/:id", h.Role.GetByID)
   roles.Put("/:id", h.Role.Update)
   roles.Delete("/:id", h.Role.Delete)
   ```

9. **Colokin di `internal/container/container.go`**:

   ```go
   roleRepo := gormrepo.NewRoleRepository(masterDB)
   roleService := approle.NewService(roleRepo)

   handlers := router.Handlers{
       Auth:   handler.NewAuthHandler(authService),
       User:   handler.NewUserHandler(userService),
       Role:   handler.NewRoleHandler(roleService), // baris baru
       Health: handler.NewHealthHandler(masterDB, reportingDB),
   }
   ```

10. **Migration** — bikin tabelnya beneran: file baru
    `migrations/000003_create_roles_table.up.sql` + `.down.sql`, isinya
    `CREATE TABLE roles (...)`.`

Kenapa urutannya harus gini? Kalau mulai dari handler HTTP duluan (kebalik), kamu
kepaksa nebak-nebak struktur data sambil nulis HTTP-nya — gampang berantakan. Mulai
dari `domain` artinya mikir "apa sih Role itu dan aturan apa yang berlaku" dulu, baru
mikir "gimana cara nyimpennya", dan terakhir "gimana cara orang luar minta datanya".

## Ganti nama module

Module path-nya sekarang `github.com/enterprise/fiber-ddd-skeleton`. Kalau mau
diganti:

```bash
grep -rl 'github.com/enterprise/fiber-ddd-skeleton' --include='*.go' . | xargs sed -i 's#github.com/enterprise/fiber-ddd-skeleton#github.com/yourorg/yourservice#g'
go mod edit -module github.com/yourorg/yourservice
go mod tidy
```
