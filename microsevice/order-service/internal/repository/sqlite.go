package repository

import (
	"context"
	"database/sql"
	"errors"
	"time"

	_ "modernc.org/sqlite"

	"github.com/yourname/order-service/internal/domain"
)

type SQLite struct {
	db *sql.DB
}

func NewSQLite(path string) (*SQLite, error) {
	db, err := sql.Open("sqlite", path+"?_pragma=foreign_keys(1)&_pragma=busy_timeout(5000)")
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	if err := db.Ping(); err != nil {
		return nil, err
	}
	return &SQLite{db: db}, nil
}

func (s *SQLite) Close() error { return s.db.Close() }

func (s *SQLite) Migrate() error {
	_, err := s.db.Exec(`
		CREATE TABLE IF NOT EXISTS orders (
			id         INTEGER PRIMARY KEY AUTOINCREMENT,
			tv_id      INTEGER NOT NULL,
			quantity   INTEGER NOT NULL,
			total      REAL    NOT NULL,
			status     TEXT    NOT NULL DEFAULT 'pending',
			created_at DATETIME NOT NULL
		);
	`)
	return err
}

func (s *SQLite) List(ctx context.Context, limit, offset int) ([]domain.Order, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT id, tv_id, quantity, total, status, created_at
		 FROM orders ORDER BY id DESC LIMIT ? OFFSET ?`, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	orders := make([]domain.Order, 0)
	for rows.Next() {
		var o domain.Order
		if err := rows.Scan(&o.ID, &o.TVId, &o.Quantity, &o.Total, &o.Status, &o.CreatedAt); err != nil {
			return nil, err
		}
		orders = append(orders, o)
	}
	return orders, rows.Err()
}

func (s *SQLite) GetByID(ctx context.Context, id int64) (*domain.Order, error) {
	var o domain.Order
	err := s.db.QueryRowContext(ctx,
		`SELECT id, tv_id, quantity, total, status, created_at
		 FROM orders WHERE id = ?`, id).
		Scan(&o.ID, &o.TVId, &o.Quantity, &o.Total, &o.Status, &o.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &o, nil
}

func (s *SQLite) Create(ctx context.Context, o *domain.Order) (*domain.Order, error) {
	o.CreatedAt = time.Now().UTC()
	res, err := s.db.ExecContext(ctx,
		`INSERT INTO orders (tv_id, quantity, total, status, created_at)
		 VALUES (?, ?, ?, ?, ?)`,
		o.TVId, o.Quantity, o.Total, o.Status, o.CreatedAt)
	if err != nil {
		return nil, err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return nil, err
	}
	o.ID = id
	return o, nil
}

func (s *SQLite) UpdateStatus(ctx context.Context, id int64, status domain.Status) (*domain.Order, error) {
	res, err := s.db.ExecContext(ctx,
		`UPDATE orders SET status = ? WHERE id = ?`, status, id)
	if err != nil {
		return nil, err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return nil, ErrNotFound
	}
	return s.GetByID(ctx, id)
}
