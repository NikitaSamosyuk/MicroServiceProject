package repository

import (
	"context"
	"errors"

	"github.com/yourname/tv-service/internal/domain"
)

var (
	ErrNotFound = errors.New("not found")
	ErrNoStock  = errors.New("not enough stock")
)

type TVRepository interface {
	List(ctx context.Context, limit, offset int) ([]domain.TV, error)
	GetByID(ctx context.Context, id int64) (*domain.TV, error)
	Create(ctx context.Context, tv *domain.TV) (*domain.TV, error)
	Update(ctx context.Context, id int64, upd domain.TVUpdate) (*domain.TV, error)
	Delete(ctx context.Context, id int64) error
	ChangeStock(ctx context.Context, id int64, delta int) (*domain.TV, error)
}
