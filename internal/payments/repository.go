package payments

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
)

type Repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) BeginTx(ctx context.Context, opts *sql.TxOptions) (*sql.Tx, error) {
	return r.db.BeginTx(ctx, opts)
}

func (r *Repository) Create(ctx context.Context, p *Payment) error {
	fmt.Println("Inserting payment into DB:", p.Reference)
	query := `
		INSERT INTO payments (amount, currency, reference)
		VALUES ($1, $2, $3)
		RETURNING id, created_at, updated_at`

	err := r.db.QueryRowContext(ctx, query, p.Amount, p.Currency, p.Reference).
		Scan(&p.ID, &p.CreatedAt, &p.UpdatedAt)
	if err != nil {
		fmt.Println("Failed to insert payment:", err)
	} else {
		fmt.Println("Payment inserted successfully, ID:", p.ID)
	}
	return err
}

func (r *Repository) GetByID(ctx context.Context, id uuid.UUID) (*Payment, error) {
	p := &Payment{}
	query := `SELECT id, amount, currency, reference, status, created_at, updated_at
			  FROM payments WHERE id = $1`

	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&p.ID, &p.Amount, &p.Currency, &p.Reference, &p.Status,
		&p.CreatedAt, &p.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil // not found
		}
		return nil, err
	}
	return p, nil
}

func (r *Repository) GetForUpdate(ctx context.Context, tx *sql.Tx, id uuid.UUID) (*Payment, error) {
	p := &Payment{}
	query := `SELECT id, amount, currency, reference, status, created_at, updated_at
			  FROM payments WHERE id = $1 FOR UPDATE`

	err := tx.QueryRowContext(ctx, query, id).Scan(
		&p.ID, &p.Amount, &p.Currency, &p.Reference, &p.Status,
		&p.CreatedAt, &p.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return p, nil
}

func (r *Repository) UpdateStatus(ctx context.Context, tx *sql.Tx, id uuid.UUID, status PaymentStatus) error {
	res, err := tx.ExecContext(ctx, `UPDATE payments SET status = $1 WHERE id = $2`, status, id)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) {
			slog.Error("pg error updating status", "code", pgErr.Code, "msg", pgErr.Message)
		}
		return err
	}
	rows, _ := res.RowsAffected()
	if rows == 0 {
		return sql.ErrNoRows
	}
	return nil
}
