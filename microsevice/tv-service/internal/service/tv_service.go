package service

import (
	"context"
	"errors"

	"github.com/yourname/tv-service/internal/domain"
	"github.com/yourname/tv-service/internal/repository"
)

type ValidationError struct{ Msg string }

func (e *ValidationError) Error() string { return e.Msg }

type TVService struct {
	repo repository.TVRepository
}

func NewTVService(repo repository.TVRepository) *TVService {
	return &TVService{repo: repo}
}

func (s *TVService) List(ctx context.Context, limit, offset int) ([]domain.TV, error) {
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	if offset < 0 {
		offset = 0
	}
	return s.repo.List(ctx, limit, offset)
}

func (s *TVService) Get(ctx context.Context, id int64) (*domain.TV, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *TVService) Create(ctx context.Context, in domain.TVCreate) (*domain.TV, error) {
	if err := in.Validate(); err != nil {
		return nil, &ValidationError{Msg: err.Error()}
	}
	tv := &domain.TV{
		Brand:      in.Brand,
		Model:      in.Model,
		Diagonal:   in.Diagonal,
		Price:      in.Price,
		Stock:      in.Stock,
		Resolution: in.Resolution,
	}
	return s.repo.Create(ctx, tv)
}

func (s *TVService) Update(ctx context.Context, id int64, upd domain.TVUpdate) (*domain.TV, error) {
	if err := upd.Validate(); err != nil {
		return nil, &ValidationError{Msg: err.Error()}
	}
	return s.repo.Update(ctx, id, upd)
}

func (s *TVService) Delete(ctx context.Context, id int64) error {
	return s.repo.Delete(ctx, id)
}

func (s *TVService) ChangeStock(ctx context.Context, id int64, delta int) (*domain.TV, error) {
	if delta == 0 {
		return nil, &ValidationError{Msg: "delta must be non-zero"}
	}
	return s.repo.ChangeStock(ctx, id, delta)
}

func IsNotFound(err error) bool { return errors.Is(err, repository.ErrNotFound) }
func IsNoStock(err error) bool  { return errors.Is(err, repository.ErrNoStock) }

func AsValidation(err error) (*ValidationError, bool) {
	var v *ValidationError
	ok := errors.As(err, &v)
	return v, ok
}
