package user

import (
	"context"

	domainuser "github.com/enterprise/fiber-ddd-skeleton/internal/domain/user"
	"github.com/google/uuid"
)

// Service ini "gerbang" use-case yang dipanggil sama layer HTTP. Sengaja
// dibikin interface, biar handler cuma perlu tau abstraksinya aja — pas
// nulis test, tinggal pasang fake/mock, gak perlu nyentuh infrastructure
// asli (database beneran) sama sekali.
type Service interface {
	GetByID(ctx context.Context, id uuid.UUID) (*UserResponse, error)
	List(ctx context.Context, in ListUsersInput) ([]UserResponse, int64, error)
	Update(ctx context.Context, id uuid.UUID, in UpdateUserInput) (*UserResponse, error)
	Deactivate(ctx context.Context, id uuid.UUID) error
}

type service struct {
	repo      domainuser.Repository
	queryRepo domainuser.QueryRepository
}

// NewService nyambungin repository buat nulis data (GORM, master DB) sama
// repository buat baca data (SQLX, reporting DB) jadi satu service.
// Ini contoh gampangnya gimana pola multi-database jalan di project ini.
func NewService(repo domainuser.Repository, queryRepo domainuser.QueryRepository) Service {
	return &service{repo: repo, queryRepo: queryRepo}
}

func (s *service) GetByID(ctx context.Context, id uuid.UUID) (*UserResponse, error) {
	u, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	resp := ToResponse(u)
	return &resp, nil
}

func (s *service) List(ctx context.Context, in ListUsersInput) ([]UserResponse, int64, error) {
	users, total, err := s.queryRepo.List(ctx, domainuser.ListParams{
		Page:     in.Page,
		PageSize: in.PageSize,
		Search:   in.Search,
	})
	if err != nil {
		return nil, 0, err
	}
	return ToResponseList(users), total, nil
}

func (s *service) Update(ctx context.Context, id uuid.UUID, in UpdateUserInput) (*UserResponse, error) {
	u, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}

	if in.Name != "" {
		u.Name = in.Name
	}

	if err := s.repo.Update(ctx, u); err != nil {
		return nil, err
	}

	resp := ToResponse(u)
	return &resp, nil
}

func (s *service) Deactivate(ctx context.Context, id uuid.UUID) error {
	u, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return err
	}
	u.Deactivate()
	return s.repo.Update(ctx, u)
}
