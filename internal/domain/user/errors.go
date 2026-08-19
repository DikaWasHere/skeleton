// Kumpulan error khusus domain user, biar gampang dipake ulang (reuse)
// di seluruh layer application & infrastructure — daripada bikin string
// error baru tiap saat.
package user

import "github.com/enterprise/fiber-ddd-skeleton/pkg/apperror"

var (
	ErrNotFound     = apperror.NotFound("user not found")                // usernya emang gak ketemu di DB
	ErrEmailTaken   = apperror.Conflict("email is already registered")   // email udah kepake orang lain
	ErrInvalidLogin = apperror.Unauthorized("invalid email or password") // salah email/password pas login
	ErrInactiveUser = apperror.Forbidden("user account is inactive")     // akunnya udah dinonaktifin
)
