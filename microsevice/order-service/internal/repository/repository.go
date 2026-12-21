package repository

import (
	"context"
	"errors"

	"github.com/yourname/order-service/internal/domain"
)

var ErrNotFound = errors.New("not found")

type OrderRepository interface {
	List(ctx context.Context, limit, offset int) ([]domain.Order, error)
	GetByID(ctx context.Context, id int64) (*domain.Order, error)
	Create(ctx context.Context, o *domain.Order) (*domain.Order, error)
	UpdateStatus(ctx context.Context, id int64, status domain.Status) (*domain.Order, error)
}
