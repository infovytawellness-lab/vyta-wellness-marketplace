// Package inventory tracks stock: every change to a variant's stock goes through Apply, which
// updates the stock and writes a stock_movements row in the same transaction. It also keeps
// stock batches (batch code + best-before date) for the product page and FEFO picking.
package inventory

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/infovytawellness-lab/vyta-wellness-marketplace-backend-services/internal/httpx"
)

// Errors returned by the inventory package.
var (
	ErrNotFound = errors.New("not found")
	// ErrInsufficientStock means the change would take stock below zero or below the
	// quantity reserved for orders.
	ErrInsufficientStock = errors.New("insufficient stock")
	ErrConflict          = errors.New("already exists")
)

// Movement reasons.
const (
	ReasonRestock = "restock"
	ReasonAdjust  = "adjust"
	ReasonOrder   = "order"
	ReasonReturn  = "return"
	ReasonCancel  = "cancel"
)

// Reasons lists every movement reason.
var Reasons = []string{ReasonRestock, ReasonAdjust, ReasonOrder, ReasonReturn, ReasonCancel}

// Change is one stock change of a variant.
type Change struct {
	VariantID   string
	Delta       int    // positive adds stock, negative removes it
	Reason      string // one of Reasons
	ReferenceID string // optional: batch, order or return id
	Note        string
	// SkipBatches leaves batch quantities alone. Removals normally take stock from the batch
	// with the earliest best-before date first (FEFO); a new batch adds its own quantity.
	SkipBatches bool
}

// Apply changes a variant's stock inside tx and records the movement. A zero delta does
// nothing. The signed-in account in ctx, if any, is recorded as the actor. It returns the
// new stock level.
func Apply(ctx context.Context, tx pgx.Tx, c Change) (int, error) {
	if c.Delta == 0 {
		var stock int
		err := tx.QueryRow(ctx, `SELECT stock FROM product_variants WHERE id = $1`, c.VariantID).Scan(&stock)
		if errors.Is(err, pgx.ErrNoRows) {
			return 0, ErrNotFound
		}
		return stock, err
	}
	var stock int
	err := tx.QueryRow(ctx, `UPDATE product_variants SET stock = stock + $2, updated_at = now()
		WHERE id = $1 AND stock + $2 >= reserved RETURNING stock`, c.VariantID, c.Delta).Scan(&stock)
	if errors.Is(err, pgx.ErrNoRows) {
		var exists bool
		if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM product_variants WHERE id = $1)`, c.VariantID).Scan(&exists); err != nil {
			return 0, err
		}
		if !exists {
			return 0, ErrNotFound
		}
		return 0, ErrInsufficientStock
	}
	if err != nil {
		return 0, fmt.Errorf("update stock: %w", err)
	}

	var actor, ref *string
	if p, ok := httpx.PrincipalFrom(ctx); ok {
		actor = &p.AccountID
	}
	if c.ReferenceID != "" {
		ref = &c.ReferenceID
	}
	if _, err := tx.Exec(ctx, `INSERT INTO stock_movements (variant_id, delta, reason, reference_id, actor_id, note, stock_after)
		VALUES ($1, $2, $3, $4, $5, $6, $7)`, c.VariantID, c.Delta, c.Reason, ref, actor, c.Note, stock); err != nil {
		return 0, fmt.Errorf("record stock movement: %w", err)
	}
	if c.Delta < 0 && !c.SkipBatches {
		if err := takeFromBatches(ctx, tx, c.VariantID, -c.Delta); err != nil {
			return 0, err
		}
	}
	return stock, nil
}

// takeFromBatches removes qty units from the variant's batches, earliest best-before first.
// Stock that was never booked into a batch simply leaves the batches unchanged.
func takeFromBatches(ctx context.Context, tx pgx.Tx, variantID string, qty int) error {
	_, err := tx.Exec(ctx, `WITH ordered AS (
			SELECT id, quantity,
			       sum(quantity) OVER (ORDER BY best_before, created_at, id) - quantity AS before
			FROM inventory_batches
			WHERE variant_id = $1 AND quantity > 0
		)
		UPDATE inventory_batches b
		SET quantity = b.quantity - LEAST(o.quantity, GREATEST($2 - o.before, 0))
		FROM ordered o
		WHERE b.id = o.id AND o.before < $2`, variantID, qty)
	if err != nil {
		return fmt.Errorf("take from batches: %w", err)
	}
	return nil
}
