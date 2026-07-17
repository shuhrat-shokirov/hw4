package store

import (
	"context"
	"database/sql"
	"errors"

	"github.com/alif-academy-uz/timer-Khurliman19/internal/db"
)

var ErrNotFound = errors.New("currency not found")

type Currency struct {
	Code  string
	Value float64
	Flag  string
}

type CurrencyRepo interface {
	List(ctx context.Context) ([]Currency, error)
	Get(ctx context.Context, code string) (Currency, error)
	Create(ctx context.Context, currency Currency) error
	Update(ctx context.Context, code string, currency Currency) error
	Delete(ctx context.Context, code string) error
}

type repo struct {
	conn db.DB
}

func NewRepo(conn db.DB) CurrencyRepo {
	return &repo{conn: conn}
}

func (r *repo) List(ctx context.Context) ([]Currency, error) {
	rows, err := r.conn.QueryContext(ctx,
		`SELECT code, value, flag FROM currencies ORDER BY code`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := make([]Currency, 0)
	for rows.Next() {
		var c Currency
		if err := rows.Scan(&c.Code, &c.Value, &c.Flag); err != nil {
			return nil, err
		}
		list = append(list, c)
	}
	return list, rows.Err()
}

func (r *repo) Get(ctx context.Context, code string) (Currency, error) {
	var c Currency
	err := r.conn.QueryRowContext(ctx,
		`SELECT code, value, flag FROM currencies WHERE code = $1`, code,
	).Scan(&c.Code, &c.Value, &c.Flag)

	if errors.Is(err, sql.ErrNoRows) {
		return Currency{}, ErrNotFound
	}
	if err != nil {
		return Currency{}, err
	}
	return c, nil
}

// Create делает upsert: если код уже есть — обновляет, иначе вставляет.
func (r *repo) Create(ctx context.Context, currency Currency) error {
	_, err := r.conn.ExecContext(ctx,
		`INSERT INTO currencies (code, value, flag)
		 VALUES ($1, $2, $3)
		 ON CONFLICT (code) DO UPDATE
		 SET value = EXCLUDED.value, flag = EXCLUDED.flag`,
		currency.Code, currency.Value, currency.Flag,
	)
	return err
}

func (r *repo) Update(ctx context.Context, code string, currency Currency) error {
	res, err := r.conn.ExecContext(ctx,
		`UPDATE currencies SET value = $2, flag = $3 WHERE code = $1`,
		code, currency.Value, currency.Flag,
	)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *repo) Delete(ctx context.Context, code string) error {
	res, err := r.conn.ExecContext(ctx, `DELETE FROM currencies WHERE code = $1`, code)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return ErrNotFound
	}
	return nil
}
