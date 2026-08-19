// Package auth (layer application) ngatur use-case login/register/refresh/
// logout. DTO di file ini cuma buat lewatin data antar service, bukan
// buat dikirim langsung ke luar (itu tugasnya DTO di layer HTTP).
package auth

type RegisterInput struct {
	Name     string
	Email    string
	Password string
}

type LoginInput struct {
	Email    string
	Password string
}

type RefreshInput struct {
	RefreshToken string
}

type TokenPair struct {
	AccessToken           string `json:"access_token"`
	RefreshToken          string `json:"refresh_token"`
	AccessTokenExpiresAt  int64  `json:"access_token_expires_at"`
	RefreshTokenExpiresAt int64  `json:"refresh_token_expires_at"`
	TokenType             string `json:"token_type"`
}
