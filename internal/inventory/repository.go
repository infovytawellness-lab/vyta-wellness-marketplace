package inventory

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Item is the stock state of one variant in the admin inventory list.
type Item struct {
	VariantID         string    `json:"variant_id"`
	ProductID         string    `json:"product_id"`
	ProductName       string    `json:"product_name"`
	ProductStatus     string    `json:"product_status"`
	SKU               string    `json:"sku"`
	Options           string    `json:"options"` // e.g. "907 g, Banoffee Pie"
	IsActive          bool      `json:"is_active"`
	Stock             int       `json:"stock"`
	Reserved          int       `json:"reserved"`
	Available         int       `json:"available"`
	LowStockThreshold int       `json:"low_stock_threshold"`
	LowStock          bool      `json:"low_stock"`
	NextBatchCode     *string   `json:"next_batch_code"`
	NextBestBefore    *string   `json:"next_best_before"` // YYYY-MM-DD
	UpdatedAt         time.Time `json:"updated_at"`
}

// Batch is one received lot of a variant.
type Batch struct {
	ID         string    `json:"id"`
	VariantID  string    `json:"variant_id"`
	BatchCode  string    `json:"batch_code"`
	BestBefore string    `json:"best_before"` // YYYY-MM-DD
	Quantity   int       `json:"quantity"`    // still in stock
	Received   int       `json:"received"`
	Expired    bool      `json:"expired"`
	CreatedAt  time.Time `json:"created_at"`
}

// Movement is one entry of the stock ledger.
type Movement struct {
	ID          string    `json:"id"`
	VariantID   string    `json:"variant_id"`
	Delta       int       `json:"delta"`
	Reason      string    `json:"reason"`
	ReferenceID *string   `json:"reference_id"`
	ActorID     *string   `json:"actor_id"`
	Note        string    `json:"note"`
	StockAfter  int       `json:"stock_after"`
	CreatedAt   time.Time `json:"created_at"`
}

// ListFilter selects variants for the inventory list.
type ListFilter struct {
	LowStock bool   // only variants at or below their low-stock threshold
	Query    string // matches SKU or product name
	Limit    int
	Offset   int
}

// Repository stores inventory in PostgreSQL.
type Repository struct{ db *pgxpool.Pool }

// NewRepository creates an inventory repository.
func NewRepository(db *pgxpool.Pool) *Repository { return &Repository{db: db} }

const dateLayout = "2006-01-02"

func formatDate(t *time.Time) *string {
	if t == nil {
		return nil
	}
	s := t.Format(dateLayout)
	return &s
}

// itemQuery selects inventory items; the caller appends WHERE, ORDER BY and paging.
const itemQuery = `SELECT v.id::text, p.id::text, p.name, p.status, v.sku,
		COALESCE((SELECT string_agg(ov.value, ', ' ORDER BY ot.sort_order, ot.code)
			FROM variant_option_values vov
			JOIN option_values ov ON ov.id = vov.option_value_id
			JOIN option_types ot ON ot.id = vov.option_type_id
			WHERE vov.variant_id = v.id), ''),
		v.is_active, v.stock, v.reserved, v.low_stock_threshold, nb.batch_code, nb.best_before, v.updated_at
	FROM product_variants v
	JOIN products p ON p.id = v.product_id
	LEFT JOIN LATERAL (
		SELECT b.batch_code, b.best_before FROM inventory_batches b
		WHERE b.variant_id = v.id AND b.quantity > 0 AND b.best_before >= current_date
		ORDER BY b.best_before, b.created_at LIMIT 1
	) nb ON true`

func scanItem(row pgx.Row) (Item, error) {
	var it Item
	var bestBefore *time.Time
	if err := row.Scan(&it.VariantID, &it.ProductID, &it.ProductName, &it.ProductStatus, &it.SKU, &it.Options,
		&it.IsActive, &it.Stock, &it.Reserved, &it.LowStockThreshold, &it.NextBatchCode, &bestBefore, &it.UpdatedAt); err != nil {
		return Item{}, err
	}
	it.Available = it.Stock - it.Reserved
	it.LowStock = it.Available <= it.LowStockThreshold
	it.NextBestBefore = formatDate(bestBefore)
	return it, nil
}

// List returns one page of variants, lowest stock (against its threshold) first, and the
// total number of matches.
func (r *Repository) List(ctx context.Context, f ListFilter) ([]Item, int, error) {
	conds := []string{"true"}
	args := []any{}
	if f.LowStock {
		conds = append(conds, `v.stock - v.reserved <= v.low_stock_threshold`)
	}
	if f.Query != "" {
		args = append(args, "%"+strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(f.Query)+"%")
		conds = append(conds, fmt.Sprintf(`(v.sku ILIKE $%d OR p.name ILIKE $%d)`, len(args), len(args)))
	}
	where := ` WHERE ` + strings.Join(conds, " AND ")

	var total int
	if err := r.db.QueryRow(ctx, `SELECT count(*) FROM product_variants v JOIN products p ON p.id = v.product_id`+where,
		args...).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count inventory: %w", err)
	}
	args = append(args, f.Limit, f.Offset)
	rows, err := r.db.Query(ctx, itemQuery+where+fmt.Sprintf(
		` ORDER BY (v.stock - v.reserved) - v.low_stock_threshold, p.name, v.sku LIMIT $%d OFFSET $%d`, len(args)-1, len(args)),
		args...)
	if err != nil {
		return nil, 0, fmt.Errorf("list inventory: %w", err)
	}
	defer rows.Close()
	out := []Item{}
	for rows.Next() {
		it, err := scanItem(rows)
		if err != nil {
			return nil, 0, err
		}
		out = append(out, it)
	}
	return out, total, rows.Err()
}

// Get returns the stock state of one variant.
func (r *Repository) Get(ctx context.Context, variantID string) (Item, error) {
	it, err := scanItem(r.db.QueryRow(ctx, itemQuery+` WHERE v.id = $1`, variantID))
	if errors.Is(err, pgx.ErrNoRows) {
		return Item{}, ErrNotFound
	}
	if err != nil {
		return Item{}, fmt.Errorf("get inventory item: %w", err)
	}
	return it, nil
}

// Adjust applies a manual stock change.
func (r *Repository) Adjust(ctx context.Context, c Change) error {
	return pgx.BeginFunc(ctx, r.db, func(tx pgx.Tx) error {
		_, err := Apply(ctx, tx, c)
		return err
	})
}

func (r *Repository) variantExists(ctx context.Context, variantID string) error {
	var exists bool
	if err := r.db.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM product_variants WHERE id = $1)`, variantID).Scan(&exists); err != nil {
		return err
	}
	if !exists {
		return ErrNotFound
	}
	return nil
}

func scanBatch(row pgx.Row) (Batch, error) {
	var b Batch
	var bestBefore time.Time
	if err := row.Scan(&b.ID, &b.VariantID, &b.BatchCode, &bestBefore, &b.Quantity, &b.Received, &b.Expired, &b.CreatedAt); err != nil {
		return Batch{}, err
	}
	b.BestBefore = bestBefore.Format(dateLayout)
	return b, nil
}

const batchColumns = `id::text, variant_id::text, batch_code, best_before, quantity, received,
	best_before < current_date, created_at`

// Batches lists every batch of a variant, earliest best-before first.
func (r *Repository) Batches(ctx context.Context, variantID string) ([]Batch, error) {
	if err := r.variantExists(ctx, variantID); err != nil {
		return nil, err
	}
	rows, err := r.db.Query(ctx, `SELECT `+batchColumns+` FROM inventory_batches WHERE variant_id = $1
		ORDER BY best_before, created_at, id`, variantID)
	if err != nil {
		return nil, fmt.Errorf("list batches: %w", err)
	}
	defer rows.Close()
	out := []Batch{}
	for rows.Next() {
		b, err := scanBatch(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, b)
	}
	return out, rows.Err()
}

// AddBatch books a received batch: it stores the batch and adds its quantity to stock.
func (r *Repository) AddBatch(ctx context.Context, variantID string, in BatchInput) (Batch, error) {
	var b Batch
	err := pgx.BeginFunc(ctx, r.db, func(tx pgx.Tx) error {
		var err error
		b, err = scanBatch(tx.QueryRow(ctx, `INSERT INTO inventory_batches (variant_id, batch_code, best_before, quantity, received)
			VALUES ($1, $2, $3, $4, $4) RETURNING `+batchColumns, variantID, in.BatchCode, in.bestBefore, in.Quantity))
		if err != nil {
			return err
		}
		_, err = Apply(ctx, tx, Change{VariantID: variantID, Delta: in.Quantity, Reason: ReasonRestock,
			ReferenceID: b.ID, Note: "batch " + in.BatchCode})
		return err
	})
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		switch pgErr.Code {
		case "23505":
			return Batch{}, ErrConflict
		case "23503":
			return Batch{}, ErrNotFound
		}
	}
	return b, err
}

// Movements returns the newest stock movements of a variant.
func (r *Repository) Movements(ctx context.Context, variantID string, limit, offset int) ([]Movement, int, error) {
	if err := r.variantExists(ctx, variantID); err != nil {
		return nil, 0, err
	}
	var total int
	if err := r.db.QueryRow(ctx, `SELECT count(*) FROM stock_movements WHERE variant_id = $1`, variantID).Scan(&total); err != nil {
		return nil, 0, err
	}
	rows, err := r.db.Query(ctx, `SELECT id::text, variant_id::text, delta, reason, reference_id::text, actor_id::text,
			note, stock_after, created_at
		FROM stock_movements WHERE variant_id = $1 ORDER BY created_at DESC, id LIMIT $2 OFFSET $3`, variantID, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("list movements: %w", err)
	}
	defer rows.Close()
	out := []Movement{}
	for rows.Next() {
		var m Movement
		if err := rows.Scan(&m.ID, &m.VariantID, &m.Delta, &m.Reason, &m.ReferenceID, &m.ActorID,
			&m.Note, &m.StockAfter, &m.CreatedAt); err != nil {
			return nil, 0, err
		}
		out = append(out, m)
	}
	return out, total, rows.Err()
}
