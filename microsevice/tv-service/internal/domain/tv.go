package domain

import (
	"errors"
	"fmt"
	"strings"
)

type Resolution string

const (
	HD     Resolution = "HD"
	FullHD Resolution = "FullHD"
	TwoK   Resolution = "2K"
	FourK  Resolution = "4K"
	EightK Resolution = "8K"
)

func (r Resolution) Valid() bool {
	switch r {
	case HD, FullHD, TwoK, FourK, EightK:
		return true
	}
	return false
}

type TV struct {
	ID         int64      `json:"id"`
	Brand      string     `json:"brand"`
	Model      string     `json:"model"`
	Diagonal   float64    `json:"diagonal"`
	Price      float64    `json:"price"`
	Stock      int        `json:"stock"`
	Resolution Resolution `json:"resolution"`
}

type TVCreate struct {
	Brand      string     `json:"brand"`
	Model      string     `json:"model"`
	Diagonal   float64    `json:"diagonal"`
	Price      float64    `json:"price"`
	Stock      int        `json:"stock"`
	Resolution Resolution `json:"resolution"`
}

type TVUpdate struct {
	Price *float64 `json:"price,omitempty"`
	Stock *int     `json:"stock,omitempty"`
}

// ReserveStock — специальное тело для атомарного списания остатка
type StockChange struct {
	Delta int `json:"delta"` // например, -2 чтобы списать 2 штуки
}

func (c *TVCreate) Validate() error {
	c.Brand = strings.TrimSpace(c.Brand)
	c.Model = strings.TrimSpace(c.Model)
	if c.Brand == "" || len(c.Brand) > 50 {
		return errors.New("brand must be 1..50 chars")
	}
	if c.Model == "" || len(c.Model) > 100 {
		return errors.New("model must be 1..100 chars")
	}
	if c.Diagonal <= 0 || c.Diagonal > 200 {
		return fmt.Errorf("diagonal must be in (0, 200]")
	}
	if c.Price <= 0 {
		return errors.New("price must be > 0")
	}
	if c.Stock < 0 {
		return errors.New("stock must be >= 0")
	}
	if c.Resolution == "" {
		c.Resolution = FourK
	}
	if !c.Resolution.Valid() {
		return fmt.Errorf("resolution must be one of HD, FullHD, 2K, 4K, 8K")
	}
	return nil
}

func (u *TVUpdate) Validate() error {
	if u.Price != nil && *u.Price <= 0 {
		return errors.New("price must be > 0")
	}
	if u.Stock != nil && *u.Stock < 0 {
		return errors.New("stock must be >= 0")
	}
	return nil
}
