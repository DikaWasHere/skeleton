// Package hash ini pembungkus bcrypt (buat hash password) sama SHA-256
// (buat hash token). Intinya biar kode lain gak perlu pusing mikirin
// algoritma hashing-nya, tinggal panggil fungsinya aja.
package hash

import (
	"crypto/sha256"
	"encoding/hex"

	"golang.org/x/crypto/bcrypt"
)

const defaultCost = bcrypt.DefaultCost

func Password(plain string) (string, error) {
	hashed, err := bcrypt.GenerateFromPassword([]byte(plain), defaultCost)
	if err != nil {
		return "", err
	}
	return string(hashed), nil
}

func ComparePassword(hashed, plain string) bool {
	return bcrypt.CompareHashAndPassword([]byte(hashed), []byte(plain)) == nil
}

// Token ngubah raw token string jadi hash SHA-256 (hasilnya selalu sama
// tiap input yang sama, alias deterministik). Refresh token yang disimpen
// di database itu cuma hash-nya doang, jadi kalaupun database-nya bocor,
// token asli tetep aman gak bisa dipake orang jahat.
func Token(raw string) string {
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:])
}
