package order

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

func (r *Repository) CreateOrder(ctx context.Context, userID string) (*Order, error) {
	var o Order
	err := r.db.QueryRow(ctx, `
		INSERT INTO orders (user_id)
		VALUES ($1)
		RETURNING id, user_id, status, total_amount, created_at, updated_at
	`, userID).Scan(
		&o.ID, &o.UserID, &o.Status,
		&o.TotalAmount, &o.CreatedAt, &o.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("CreateOrder: %w", err)
	}
	return &o, nil
}

func (r *Repository) CreateOrderItems(
	ctx context.Context,
	orderID string,
	items []OrderItem,
) ([]OrderItem, error) {
	var result []OrderItem

	for _, item := range items {
		var oi OrderItem
		err := r.db.QueryRow(ctx, `
			INSERT INTO order_items
				(order_id, product_id, product_name, price, quantity, subtotal)
			VALUES ($1, $2, $3, $4, $5, $6)
			RETURNING id, order_id, product_id, product_name,
			          price, quantity, subtotal, created_at
		`,
			orderID,
			item.ProductID,
			item.ProductName,
			item.Price,
			item.Quantity,
			item.Subtotal,
		).Scan(
			&oi.ID, &oi.OrderID, &oi.ProductID, &oi.ProductName,
			&oi.Price, &oi.Quantity, &oi.Subtotal, &oi.CreatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("CreateOrderItems: %w", err)
		}
		result = append(result, oi)
	}

	return result, nil
}

func (r *Repository) UpdateTotalAmount(
	ctx context.Context,
	orderID string,
	total float64,
) error {
	_, err := r.db.Exec(ctx, `
		UPDATE orders
		SET total_amount = $1, updated_at = NOW()
		WHERE id = $2
	`, total, orderID)
	return err
}

func (r *Repository) FindOrderByID(
	ctx context.Context,
	orderID string,
) (*Order, error) {
	var o Order
	err := r.db.QueryRow(ctx, `
		SELECT id, user_id, status, total_amount, created_at, updated_at
		FROM orders
		WHERE id = $1
	`, orderID).Scan(
		&o.ID, &o.UserID, &o.Status,
		&o.TotalAmount, &o.CreatedAt, &o.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("FindOrderByID: %w", err)
	}
	return &o, nil
}

func (r *Repository) FindOrdersByUserID(
	ctx context.Context,
	userID string,
) ([]Order, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, user_id, status, total_amount, created_at, updated_at
		FROM orders
		WHERE user_id = $1
		ORDER BY created_at DESC
	`, userID)
	if err != nil {
		return nil, fmt.Errorf("FindOrdersByUserID: %w", err)
	}
	defer rows.Close()

	var orders []Order
	for rows.Next() {
		var o Order
		if err := rows.Scan(
			&o.ID, &o.UserID, &o.Status,
			&o.TotalAmount, &o.CreatedAt, &o.UpdatedAt,
		); err != nil {
			return nil, err
		}
		orders = append(orders, o)
	}
	return orders, nil
}

func (r *Repository) FindItemsByOrderID(
	ctx context.Context,
	orderID string,
) ([]OrderItem, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, order_id, product_id, product_name,
		       price, quantity, subtotal, created_at
		FROM order_items
		WHERE order_id = $1
	`, orderID)
	if err != nil {
		return nil, fmt.Errorf("FindItemsByOrderID: %w", err)
	}
	defer rows.Close()

	var items []OrderItem
	for rows.Next() {
		var i OrderItem
		if err := rows.Scan(
			&i.ID, &i.OrderID, &i.ProductID, &i.ProductName,
			&i.Price, &i.Quantity, &i.Subtotal, &i.CreatedAt,
		); err != nil {
			return nil, err
		}
		items = append(items, i)
	}
	return items, nil
}

func (r *Repository) UpdateOrderStatus(
	ctx context.Context,
	orderID string,
	status OrderStatus,
) error {
	_, err := r.db.Exec(ctx, `
		UPDATE orders
		SET status = $1, updated_at = NOW()
		WHERE id = $2
	`, status, orderID)
	return err
}