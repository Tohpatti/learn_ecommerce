package payment

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository struct {
	db *pgxpool.Pool
}

func NewRepository(db *pgxpool.Pool) *Repository {
	return &Repository{db: db}
}

func (r *Repository) Create(ctx context.Context, p *Payment) (*Payment, error) {
	var result Payment
	err := r.db.QueryRow(ctx, `
		INSERT INTO payments (order_id, user_id, amount, midtrans_order_id)
		VALUES ($1, $2, $3, $4)
		RETURNING id, order_id, user_id, amount, status,
		          snap_token, snap_redirect_url, midtrans_order_id,
		          paid_at, created_at, updated_at
	`, p.OrderID, p.UserID, p.Amount, p.MidtransOrderID).Scan(
		&result.ID, &result.OrderID, &result.UserID,
		&result.Amount, &result.Status, &result.SnapToken,
		&result.SnapRedirectURL, &result.MidtransOrderID,
		&result.PaidAt, &result.CreatedAt, &result.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("Create payment: %w", err)
	}
	return &result, nil
}

func (r *Repository) UpdateSnapToken(
	ctx context.Context,
	id string,
	snapToken string,
	snapRedirectURL string,
) error {
	_, err := r.db.Exec(ctx, `
		UPDATE payments
		SET snap_token       = $1,
		    snap_redirect_url = $2,
		    updated_at        = NOW()
		WHERE id = $3
	`, snapToken, snapRedirectURL, id)
	return err
}

func (r *Repository) FindByOrderID(
	ctx context.Context,
	orderID string,
) (*Payment, error) {
	var p Payment
	err := r.db.QueryRow(ctx, `
		SELECT id, order_id, user_id, amount, status,
		       snap_token, snap_redirect_url, midtrans_order_id,
		       paid_at, created_at, updated_at
		FROM payments
		WHERE order_id = $1
	`, orderID).Scan(
		&p.ID, &p.OrderID, &p.UserID,
		&p.Amount, &p.Status, &p.SnapToken,
		&p.SnapRedirectURL, &p.MidtransOrderID,
		&p.PaidAt, &p.CreatedAt, &p.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("FindByOrderID: %w", err)
	}
	return &p, nil
}

func (r *Repository) FindByMidtransOrderID(
	ctx context.Context,
	midtransOrderID string,
) (*Payment, error) {
	var p Payment
	err := r.db.QueryRow(ctx, `
		SELECT id, order_id, user_id, amount, status,
		       snap_token, snap_redirect_url, midtrans_order_id,
		       paid_at, created_at, updated_at
		FROM payments
		WHERE midtrans_order_id = $1
	`, midtransOrderID).Scan(
		&p.ID, &p.OrderID, &p.UserID,
		&p.Amount, &p.Status, &p.SnapToken,
		&p.SnapRedirectURL, &p.MidtransOrderID,
		&p.PaidAt, &p.CreatedAt, &p.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("FindByMidtransOrderID: %w", err)
	}
	return &p, nil
}

func (r *Repository) UpdateStatus(
	ctx context.Context,
	id string,
	status PaymentStatus,
) error {
	query := `
		UPDATE payments
		SET status     = $1,
		    updated_at = NOW()
		WHERE id = $2
	`

	if status == StatusPaid {
		query = `
			UPDATE payments
			SET status     = $1,
			    paid_at    = NOW(),
			    updated_at = NOW()
			WHERE id = $2
		`
	}

	_, err := r.db.Exec(ctx, query, status, id)
	return err
}

func (r *Repository) Delete(ctx context.Context, id string) error {
	_, err := r.db.Exec(ctx, `DELETE FROM payments WHERE id = $1`, id)
	return err
}
