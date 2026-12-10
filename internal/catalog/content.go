package catalog

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

func formatDate(t *time.Time) *string {
	if t == nil {
		return nil
	}
	s := t.Format("2006-01-02")
	return &s
}

// Highlight is a tile on the product page, e.g. value "24 g", label "PROTEIN".
type Highlight struct {
	Value string `json:"value"`
	Label string `json:"label"`
	Icon  string `json:"icon"` // icon name or image URL; optional
}

// MaxHighlights is how many tiles a product can have.
const MaxHighlights = 8

func normalizeHighlights(list []Highlight) ([]Highlight, error) {
	if len(list) > MaxHighlights {
		return nil, fieldError("highlights", fmt.Sprintf("can contain at most %d tiles", MaxHighlights))
	}
	f := map[string]string{}
	out := make([]Highlight, 0, len(list))
	for i, h := range list {
		h.Value, h.Label, h.Icon = strings.TrimSpace(h.Value), strings.TrimSpace(h.Label), strings.TrimSpace(h.Icon)
		key := fmt.Sprintf("highlights[%d]", i)
		switch {
		case h.Value == "" || h.Label == "":
			f[key] = "needs a value and a label"
		case len([]rune(h.Value)) > 40 || len([]rune(h.Label)) > 60 || len([]rune(h.Icon)) > 300:
			f[key] = "value is at most 40, label 60 and icon 300 characters"
		}
		out = append(out, h)
	}
	if len(f) > 0 {
		return nil, &ValidationError{Fields: f}
	}
	return out, nil
}

// Highlights returns a product's tiles in display order.
func (r *Repository) Highlights(ctx context.Context, productID string) ([]Highlight, error) {
	rows, err := r.db.Query(ctx, `SELECT value, label, icon FROM product_highlights
		WHERE product_id = $1 ORDER BY sort_order, id`, productID)
	if err != nil {
		return nil, fmt.Errorf("highlights: %w", err)
	}
	defer rows.Close()
	out := []Highlight{}
	for rows.Next() {
		var h Highlight
		if err := rows.Scan(&h.Value, &h.Label, &h.Icon); err != nil {
			return nil, err
		}
		out = append(out, h)
	}
	return out, rows.Err()
}

// SetHighlights replaces a product's tiles.
func (r *Repository) SetHighlights(ctx context.Context, productID string, list []Highlight) error {
	return pgx.BeginFunc(ctx, r.db, func(tx pgx.Tx) error {
		if err := r.lockProduct(ctx, tx, productID); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `DELETE FROM product_highlights WHERE product_id = $1`, productID); err != nil {
			return err
		}
		for i, h := range list {
			if _, err := tx.Exec(ctx, `INSERT INTO product_highlights (product_id, value, label, icon, sort_order)
				VALUES ($1, $2, $3, $4, $5)`, productID, h.Value, h.Label, h.Icon, i); err != nil {
				return err
			}
		}
		_, err := tx.Exec(ctx, `UPDATE products SET updated_at = now() WHERE id = $1`, productID)
		return err
	})
}

// Content block types for the "Product details" section.
var ContentBlockTypes = []string{"heading", "text", "image", "stats"}

// Content limits.
const (
	MaxContentBlocks = 50
	MaxContentBytes  = 64 << 10
)

// normalizeContent checks the "Product details" blocks: a JSON array of objects, each with
// a "type" from ContentBlockTypes. The other fields of a block are up to the frontend.
func normalizeContent(raw json.RawMessage) (json.RawMessage, error) {
	raw = bytes.TrimSpace(raw)
	if len(raw) == 0 || bytes.Equal(raw, []byte("null")) {
		return json.RawMessage("[]"), nil
	}
	if len(raw) > MaxContentBytes {
		return nil, fieldError("content", fmt.Sprintf("must be at most %d KB", MaxContentBytes>>10))
	}
	var blocks []map[string]json.RawMessage
	if err := json.Unmarshal(raw, &blocks); err != nil {
		return nil, fieldError("content", "must be a list of blocks (JSON objects)")
	}
	if len(blocks) > MaxContentBlocks {
		return nil, fieldError("content", fmt.Sprintf("can contain at most %d blocks", MaxContentBlocks))
	}
	for i, b := range blocks {
		var typ string
		if err := json.Unmarshal(b["type"], &typ); err != nil || !slices.Contains(ContentBlockTypes, typ) {
			return nil, fieldError(fmt.Sprintf("content[%d].type", i), "must be one of "+strings.Join(ContentBlockTypes, ", "))
		}
	}
	// Store a compact copy.
	var buf bytes.Buffer
	if err := json.Compact(&buf, raw); err != nil {
		return nil, fieldError("content", "must be valid JSON")
	}
	return buf.Bytes(), nil
}

// SetContent replaces a product's "Product details" blocks.
func (r *Repository) SetContent(ctx context.Context, productID string, content json.RawMessage) error {
	tag, err := r.db.Exec(ctx, `UPDATE products SET content = $2, updated_at = now() WHERE id = $1`, productID, content)
	if err != nil {
		return fmt.Errorf("set content: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

// ----- service -----

// SetHighlights replaces a product's highlight tiles and returns them.
func (s *Service) SetHighlights(ctx context.Context, productID string, list []Highlight) ([]Highlight, error) {
	id, err := parseID(productID)
	if err != nil {
		return nil, err
	}
	list, err = normalizeHighlights(list)
	if err != nil {
		return nil, err
	}
	if err := s.repo.SetHighlights(ctx, id, list); err != nil {
		return nil, err
	}
	return s.repo.Highlights(ctx, id)
}

// SetContent replaces a product's "Product details" blocks and returns them.
func (s *Service) SetContent(ctx context.Context, productID string, content json.RawMessage) (json.RawMessage, error) {
	id, err := parseID(productID)
	if err != nil {
		return nil, err
	}
	content, err = normalizeContent(content)
	if err != nil {
		return nil, err
	}
	if err := s.repo.SetContent(ctx, id, content); err != nil {
		return nil, err
	}
	return content, nil
}
