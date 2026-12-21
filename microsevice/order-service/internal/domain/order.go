package domain

import (
	"errors"
	"time"
)

type Status string

const (
	StatusPending   Status = "pending"
	StatusConfirmed Status = "confirmed"
	StatusCancelled Status = "cancelled"
)

type Order struct {
	ID        int64     `json:"id"`
	TVId      int64     `json:"tv_id"`
	Quantity  int       `json:"quantity"`
	Total     float64   `json:"total"`
	Status    Status    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
}

type OrderCreate struct {
	TVId     int64 `json:"tv_id"`
	Quantity int   `json:"quantity"`
}

func (c *OrderCreate) Validate() error {
	if c.TVId <= 0 {
		return errors.New("tv_id must be > 0")
	}
	if c.Quantity <= 0 || c.Quantity > 1000 {
		return errors.New("quantity must be in 1..1000")
	}
	return nil
}
