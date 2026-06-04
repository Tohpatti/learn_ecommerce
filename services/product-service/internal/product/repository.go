package product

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

func (r *Repository) FindAll(ctx context.Context) ([]Product, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, name, description, price, stock, image_url, created_at, updated_at
		FROM products
		ORDER BY created_at DESC
	`)
	if err != nil {
		return nil, fmt.Errorf("FindAll: %w", err)
	}
	defer rows.Close()

	var products []Product
	for rows.Next() {
		var p Product
		err := rows.Scan(
			&p.ID, &p.Name, &p.Description,
			&p.Price, &p.Stock, &p.ImageURL,
			&p.CreatedAt, &p.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("FindAll scan: %w", err)
		}
		products = append(products, p)
	}

	return products, nil
}

func (r *Repository) FindByID(ctx context.Context, id string) (*Product, error) {
	var p Product
	err := r.db.QueryRow(ctx, `
		SELECT id, name, description, price, stock, image_url, created_at, updated_at
		FROM products
		WHERE id = $1
	`, id).Scan(
		&p.ID, &p.Name, &p.Description,
		&p.Price, &p.Stock, &p.ImageURL,
		&p.CreatedAt, &p.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("FindByID: %w", err)
	}
	return &p, nil
}

func (r *Repository) Create(ctx context.Context, req CreateProductRequest) (*Product, error) {
	var p Product
	err := r.db.QueryRow(ctx, `
		INSERT INTO products (name, description, price, stock)
		VALUES ($1, $2, $3, $4)
		RETURNING id, name, description, price, stock, image_url, created_at, updated_at
	`, req.Name, req.Description, req.Price, req.Stock).Scan(
		&p.ID, &p.Name, &p.Description, &p.ImageURL,
		&p.Price, &p.Stock, &p.CreatedAt, &p.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("Create: %w", err)
	}
	return &p, nil
}

func (r *Repository) Update(ctx context.Context, id string, req UpdateProductRequest) (*Product, error) {
	var p Product
	err := r.db.QueryRow(ctx, `
		UPDATE products SET
			name        = COALESCE($1, name),
			description = COALESCE($2, description),
			price       = COALESCE($3, price),
			stock       = COALESCE($4, stock),
			updated_at  = NOW()
		WHERE id = $5
		RETURNING id, name, description, price, stock, image_url, created_at, updated_at
	`, req.Name, req.Description, req.Price, req.Stock, id).Scan(
		&p.ID, &p.Name, &p.Description, &p.ImageURL,
		&p.Price, &p.Stock, &p.CreatedAt, &p.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("Update: %w", err)
	}
	return &p, nil
}

func (r *Repository) Delete(ctx context.Context, id string) error {
	result, err := r.db.Exec(ctx, `DELETE FROM products WHERE id = $1`, id)
	if err != nil {
		return fmt.Errorf("Delete: %w", err)
	}

	if result.RowsAffected() == 0 {
		return fmt.Errorf("product not found")
	}

	return nil
}

func (r *Repository) DecreaseStock(ctx context.Context, productID string, quantity int) error {
	result, err := r.db.Exec(ctx, `
		UPDATE products
		SET stock      = stock - $1,
		    updated_at = NOW()
		WHERE id = $2
		  AND stock >= $1
	`, quantity, productID)

	if err != nil {
		return fmt.Errorf("DecreaseStock: %w", err)
	}

	if result.RowsAffected() == 0 {
		return fmt.Errorf("insufficient stock or product not found: %s", productID)
	}

	return nil
}

func (r *Repository) UpdateImageURL(
	ctx context.Context,
	productID string,
	imageURL string,
) error {
	result, err := r.db.Exec(ctx, `
		UPDATE products
		SET image_url  = $1,
		    updated_at = NOW()
		WHERE id = $2
	`, imageURL, productID)

	if err != nil {
		return fmt.Errorf("UpdateImageURL: %w", err)
	}

	if result.RowsAffected() == 0 {
		return fmt.Errorf("product not found")
	}

	return nil
}
