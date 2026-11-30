package catalog

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

// ListParams controls pagination for listing products.
type ListParams struct {
	Limit  int
	Offset int
}

// Repository persists products.
type Repository interface {
	List(ctx context.Context, p ListParams) ([]Product, int, error)
	GetByID(ctx context.Context, id string) (Product, error)
	Create(ctx context.Context, in CreateProductInput, slug string) (Product, error)
}

// PostgresRepository is a Repository backed by PostgreSQL.
type PostgresRepository struct {
	db *pgxpool.Pool
}

// NewPostgresRepository creates a PostgreSQL-backed repository.
func NewPostgresRepository(db *pgxpool.Pool) *PostgresRepository {
	return &PostgresRepository{db: db}
}

const productColumns = `id, sku, slug, name, description, price_cents, currency, stock, is_active, created_at, updated_at`

func scanProduct(row pgx.Row) (Product, error) {
	var p Product
	err := row.Scan(&p.ID, &p.SKU, &p.Slug, &p.Name, &p.Description, &p.PriceCents,
		&p.Currency, &p.Stock, &p.IsActive, &p.CreatedAt, &p.UpdatedAt)
	return p, err
}

// List returns active products, newest first, plus the total count of active products.
func (r *PostgresRepository) List(ctx context.Context, p ListParams) ([]Product, int, error) {
	var total int
	if err := r.db.QueryRow(ctx, `SELECT count(*) FROM products WHERE is_active`).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count products: %w", err)
	}

	rows, err := r.db.Query(ctx,
		`SELECT `+productColumns+` FROM products WHERE is_active
		 ORDER BY created_at DESC, id LIMIT $1 OFFSET $2`, p.Limit, p.Offset)
	if err != nil {
		return nil, 0, fmt.Errorf("list products: %w", err)
	}
	defer rows.Close()

	products := make([]Product, 0, p.Limit)
	for rows.Next() {
		prod, err := scanProduct(rows)
		if err != nil {
			return nil, 0, fmt.Errorf("scan product: %w", err)
		}
		products = append(products, prod)
	}
	return products, total, rows.Err()
}

// GetByID returns a single product or ErrNotFound.
func (r *PostgresRepository) GetByID(ctx context.Context, id string) (Product, error) {
	p, err := scanProduct(r.db.QueryRow(ctx, `SELECT `+productColumns+` FROM products WHERE id = $1`, id))
	if errors.Is(err, pgx.ErrNoRows) {
		return Product{}, ErrNotFound
	}
	if err != nil {
		return Product{}, fmt.Errorf("get product: %w", err)
	}
	return p, nil
}

// Create inserts a product, returning ErrConflict on a duplicate SKU or slug.
func (r *PostgresRepository) Create(ctx context.Context, in CreateProductInput, slug string) (Product, error) {
	p, err := scanProduct(r.db.QueryRow(ctx,
		`INSERT INTO products (sku, slug, name, description, price_cents, currency, stock)
		 VALUES ($1, $2, $3, $4, $5, $6, $7)
		 RETURNING `+productColumns,
		in.SKU, slug, in.Name, in.Description, in.PriceCents, in.Currency, in.Stock))
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return Product{}, ErrConflict
		}
		return Product{}, fmt.Errorf("create product: %w", err)
	}
	return p, nil
}
