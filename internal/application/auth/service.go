package auth

import (
	"context"
	"errors"

	"github.com/enterprise/fiber-ddd-skeleton/internal/application/shared"
	domainauth "github.com/enterprise/fiber-ddd-skeleton/internal/domain/auth"
	domainuser "github.com/enterprise/fiber-ddd-skeleton/internal/domain/user"
	"github.com/enterprise/fiber-ddd-skeleton/pkg/apperror"
	"github.com/enterprise/fiber-ddd-skeleton/pkg/hash"
	"github.com/enterprise/fiber-ddd-skeleton/pkg/jwtutil"
	"github.com/google/uuid"
)

type Service interface {
	Register(ctx context.Context, in RegisterInput) (*TokenPair, error)
	Login(ctx context.Context, in LoginInput) (*TokenPair, error)
	Refresh(ctx context.Context, in RefreshInput) (*TokenPair, error)
	Logout(ctx context.Context, rawRefreshToken string) error
}

type service struct {
	userRepo     domainuser.Repository
	tokenRepo    domainauth.RefreshTokenRepository
	tokenManager *jwtutil.Manager
	txManager    shared.TxManager
}

func NewService(userRepo domainuser.Repository, tokenRepo domainauth.RefreshTokenRepository, tokenManager *jwtutil.Manager, txManager shared.TxManager) Service {
	return &service{userRepo: userRepo, tokenRepo: tokenRepo, tokenManager: tokenManager, txManager: txManager}
}

// Register bikin user baru sekaligus nerbitin refresh token pertamanya,
// dan dua-duanya dijalanin dalam SATU transaksi (atomic). Jadi kalau
// nerbitin token-nya gagal padahal user-nya udah kesimpen, transaksi bakal
// di-rollback dan user itu ikut ilang juga. Gunanya biar gak ada "akun
// nyasar" yang kebuat tapi gak bisa dipake buat login.
func (s *service) Register(ctx context.Context, in RegisterInput) (*TokenPair, error) {
	exists, err := s.userRepo.ExistsByEmail(ctx, in.Email)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, domainuser.ErrEmailTaken
	}

	hashedPassword, err := hash.Password(in.Password)
	if err != nil {
		return nil, apperror.Internal("failed to hash password", err)
	}

	u := domainuser.NewUser(in.Name, in.Email, hashedPassword)

	var tokens *TokenPair
	err = s.txManager.WithinTransaction(ctx, func(txCtx context.Context) error {
		if err := s.userRepo.Create(txCtx, u); err != nil {
			return err // balikin error = rollback, jadi gak ada user row yang nyangkut
		}

		issued, err := s.issueTokenPair(txCtx, u)
		if err != nil {
			return err // rollback juga, user yang barusan dibuat di atas ikut dibatalin
		}
		tokens = issued
		return nil // balikin nil = commit, user + refresh token kesimpen bareng
	})
	if err != nil {
		return nil, err
	}

	return tokens, nil
}

func (s *service) Login(ctx context.Context, in LoginInput) (*TokenPair, error) {
	u, err := s.userRepo.FindByEmail(ctx, in.Email)
	if err != nil {
		if errors.Is(err, domainuser.ErrNotFound) {
			return nil, domainuser.ErrInvalidLogin
		}
		return nil, err
	}

	if !hash.ComparePassword(u.PasswordHash, in.Password) {
		return nil, domainuser.ErrInvalidLogin
	}
	if !u.IsActive {
		return nil, domainuser.ErrInactiveUser
	}

	return s.issueTokenPair(ctx, u)
}

func (s *service) Refresh(ctx context.Context, in RefreshInput) (*TokenPair, error) {
	claims, err := s.tokenManager.VerifyRefreshToken(in.RefreshToken)
	if err != nil {
		return nil, apperror.Unauthorized("invalid or expired refresh token")
	}

	tokenHash := hash.Token(in.RefreshToken)
	stored, err := s.tokenRepo.FindByHash(ctx, tokenHash)
	if err != nil {
		return nil, apperror.Unauthorized("refresh token not recognized")
	}
	if stored.IsRevoked() || stored.IsExpired() {
		return nil, apperror.Unauthorized("refresh token has been revoked or expired")
	}

	userID, err := uuid.Parse(claims.UserID)
	if err != nil {
		return nil, apperror.Unauthorized("invalid token subject")
	}

	u, err := s.userRepo.FindByID(ctx, userID)
	if err != nil {
		return nil, err
	}
	if !u.IsActive {
		return nil, domainuser.ErrInactiveUser
	}

	// Di sini kita "rotate" token secara atomic: token lama di-revoke terus
	// token baru diterbitin, dua-duanya dalam satu transaksi. Kalau ini
	// gak dijadiin satu transaksi, ada resiko: pas gagal di tengah jalan,
	// user bisa kehabisan refresh token yang valid sama sekali (revoke
	// sukses, tapi issue baru gagal), atau malah punya dua token valid
	// bareng-bareng (issue sukses, tapi revoke-nya kebatalin). Nah biar
	// gak kejadian kayak gitu, dua-duanya di-rollback bareng kalau salah
	// satu gagal — tabel token gak bakal pernah "nyangkut di tengah".
	var tokens *TokenPair
	err = s.txManager.WithinTransaction(ctx, func(txCtx context.Context) error {
		if err := s.tokenRepo.RevokeByHash(txCtx, tokenHash); err != nil {
			return err
		}

		issued, err := s.issueTokenPair(txCtx, u)
		if err != nil {
			return err
		}
		tokens = issued
		return nil
	})
	if err != nil {
		return nil, err
	}

	return tokens, nil
}

func (s *service) Logout(ctx context.Context, rawRefreshToken string) error {
	tokenHash := hash.Token(rawRefreshToken)
	return s.tokenRepo.RevokeByHash(ctx, tokenHash)
}

func (s *service) issueTokenPair(ctx context.Context, u *domainuser.User) (*TokenPair, error) {
	accessToken, accessExp, err := s.tokenManager.GenerateAccessToken(u.ID.String(), u.Email, string(u.Role))
	if err != nil {
		return nil, apperror.Internal("failed to generate access token", err)
	}

	refreshToken, refreshExp, err := s.tokenManager.GenerateRefreshToken(u.ID.String(), u.Email, string(u.Role))
	if err != nil {
		return nil, apperror.Internal("failed to generate refresh token", err)
	}

	rt := domainauth.NewRefreshToken(u.ID, hash.Token(refreshToken), refreshExp)
	if err := s.tokenRepo.Create(ctx, rt); err != nil {
		return nil, err
	}

	return &TokenPair{
		AccessToken:           accessToken,
		RefreshToken:          refreshToken,
		AccessTokenExpiresAt:  accessExp.Unix(),
		RefreshTokenExpiresAt: refreshExp.Unix(),
		TokenType:             "Bearer",
	}, nil
}
