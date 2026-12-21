package service

import (
	"context"
	"errors"
	"fmt"

	"github.com/yourname/order-service/internal/client"
	"github.com/yourname/order-service/internal/domain"
	"github.com/yourname/order-service/internal/repository"
)

type ValidationError struct{ Msg string }

func (e *ValidationError) Error() string { return e.Msg }

type OrderService struct {
	repo     repository.OrderRepository
	tvClient *client.TVClient
}

func NewOrderService(repo repository.OrderRepository, tvClient *client.TVClient) *OrderService {
	return &OrderService{repo: repo, tvClient: tvClient}
}

func (s *OrderService) List(ctx context.Context, limit, offset int) ([]domain.Order, error) {
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	if offset < 0 {
		offset = 0
	}
	return s.repo.List(ctx, limit, offset)
}

func (s *OrderService) Get(ctx context.Context, id int64) (*domain.Order, error) {
	return s.repo.GetByID(ctx, id)
}

// Create — вот тут и происходит межсервисная коммуникация.
func (s *OrderService) Create(ctx context.Context, in domain.OrderCreate) (*domain.Order, error) {
	if err := in.Validate(); err != nil {
		return nil, &ValidationError{Msg: err.Error()}
	}

	// 1. Спросить tv-service: а есть ли такой ТВ и сколько на складе?
	tv, err := s.tvClient.GetTV(ctx, in.TVId)
	if err != nil {
		if errors.Is(err, client.ErrTVNotFound) {
			return nil, &ValidationError{Msg: "tv not found"}
		}
		return nil, fmt.Errorf("tv-service unreachable: %w", err)
	}
	if tv.Stock < in.Quantity {
		return nil, &ValidationError{Msg: fmt.Sprintf("only %d items in stock", tv.Stock)}
	}

	// 2. Списать остаток в tv-service (атомарно).
	if _, err := s.tvClient.ChangeStock(ctx, in.TVId, -in.Quantity); err != nil {
		if errors.Is(err, client.ErrInsufficientStock) {
			return nil, &ValidationError{Msg: "insufficient stock"}
		}
		return nil, fmt.Errorf("failed to reserve stock: %w", err)
	}

	// 3. Создать заказ в своей БД.
	order := &domain.Order{
		TVId:     in.TVId,
		Quantity: in.Quantity,
		Total:    tv.Price * float64(in.Quantity),
		Status:   domain.StatusConfirmed,
	}
	created, err := s.repo.Create(ctx, order)
	if err != nil {
		// компенсируем резерв, если не смогли сохранить заказ
		_, _ = s.tvClient.ChangeStock(ctx, in.TVId, in.Quantity)
		return nil, err
	}
	return created, nil
}

func (s *OrderService) Cancel(ctx context.Context, id int64) (*domain.Order, error) {
	order, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if order.Status == domain.StatusCancelled {
		return order, nil
	}
	// вернуть остаток в tv-service
	if _, err := s.tvClient.ChangeStock(ctx, order.TVId, order.Quantity); err != nil {
		return nil, fmt.Errorf("failed to return stock: %w", err)
	}
	return s.repo.UpdateStatus(ctx, id, domain.StatusCancelled)
}

func IsNotFound(err error) bool { return errors.Is(err, repository.ErrNotFound) }

func AsValidation(err error) (*ValidationError, bool) {
	var v *ValidationError
	ok := errors.As(err, &v)
	return v, ok
}
