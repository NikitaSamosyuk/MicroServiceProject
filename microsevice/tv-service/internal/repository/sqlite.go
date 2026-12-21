package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	_ "modernc.org/sqlite"

	"github.com/yourname/tv-service/internal/domain"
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
		CREATE TABLE IF NOT EXISTS tvs (
			id          INTEGER PRIMARY KEY AUTOINCREMENT,
			brand       TEXT    NOT NULL,
			model       TEXT    NOT NULL,
			diagonal    REAL    NOT NULL,
			price       REAL    NOT NULL,
			stock       INTEGER NOT NULL DEFAULT 0,
			resolution  TEXT    NOT NULL DEFAULT '4K'
		);
	`)
	return err
}

func (s *SQLite) List(ctx context.Context, limit, offset int) ([]domain.TV, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT id, brand, model, diagonal, price, stock, resolution
		 FROM tvs ORDER BY id LIMIT ? OFFSET ?`, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	tvs := make([]domain.TV, 0)
	for rows.Next() {
		var t domain.TV
		if err := rows.Scan(&t.ID, &t.Brand, &t.Model, &t.Diagonal,
			&t.Price, &t.Stock, &t.Resolution); err != nil {
			return nil, err
		}
		tvs = append(tvs, t)
	}
	return tvs, rows.Err()
}

func (s *SQLite) GetByID(ctx context.Context, id int64) (*domain.TV, error) {
	var t domain.TV
	err := s.db.QueryRowContext(ctx,
		`SELECT id, brand, model, diagonal, price, stock, resolution
		 FROM tvs WHERE id = ?`, id).
		Scan(&t.ID, &t.Brand, &t.Model, &t.Diagonal, &t.Price, &t.Stock, &t.Resolution)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &t, nil
}

func (s *SQLite) Create(ctx context.Context, tv *domain.TV) (*domain.TV, error) {
	res, err := s.db.ExecContext(ctx,
		`INSERT INTO tvs (brand, model, diagonal, price, stock, resolution)
		 VALUES (?, ?, ?, ?, ?, ?)`,
		tv.Brand, tv.Model, tv.Diagonal, tv.Price, tv.Stock, tv.Resolution)
	if err != nil {
		return nil, err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return nil, err
	}
	tv.ID = id
	return tv, nil
}

func (s *SQLite) Update(ctx context.Context, id int64, upd domain.TVUpdate) (*domain.TV, error) {
	sets := make([]string, 0, 2)
	args := make([]any, 0, 3)
	if upd.Price != nil {
		sets = append(sets, "price = ?")
		args = append(args, *upd.Price)
	}
	if upd.Stock != nil {
		sets = append(sets, "stock = ?")
		args = append(args, *upd.Stock)
	}
	if len(sets) == 0 {
		return s.GetByID(ctx, id)
	}
	args = append(args, id)
	q := fmt.Sprintf("UPDATE tvs SET %s WHERE id = ?", strings.Join(sets, ", "))
	res, err := s.db.ExecContext(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return nil, ErrNotFound
	}
	return s.GetByID(ctx, id)
}

func (s *SQLite) Delete(ctx context.Context, id int64) error {
	res, err := s.db.ExecContext(ctx, `DELETE FROM tvs WHERE id = ?`, id)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

// ChangeStock атомарно меняет остаток, не давая уйти в минус.
func (s *SQLite) ChangeStock(ctx context.Context, id int64, delta int) (*domain.TV, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	var stock int
	err = tx.QueryRowContext(ctx, `SELECT stock FROM tvs WHERE id = ?`, id).Scan(&stock)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}

	newStock := stock + delta
	if newStock < 0 {
		return nil, ErrNoStock
	}
	if _, err := tx.ExecContext(ctx, `UPDATE tvs SET stock = ? WHERE id = ?`, newStock, id); err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return s.GetByID(ctx, id)
}
