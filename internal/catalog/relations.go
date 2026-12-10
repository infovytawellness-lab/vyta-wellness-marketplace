package catalog

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"github.com/jackc/pgx/v5"
)

// Relation types.
var RelationTypes = []string{"similar", "bought_together", "upsell"}

// Relation links a product to another one.
type Relation struct {
	ProductID string `json:"product_id"`
	Type      string `json:"type"`
}

// RelationsInput replaces every relation of a product. Order within a type is the order
// shown on the product page.
type RelationsInput struct {
	Relations []Relation `json:"relations"`
}

// MaxRelations is how many related products one product can list in total.
const MaxRelations = 60

// Related-product list sizes.
const (
	DefaultRelatedLimit = 8
	MaxRelatedLimit     = 20
)

func normalizeRelations(self string, in RelationsInput) ([]Relation, error) {
	if len(in.Relations) > MaxRelations {
		return nil, fieldError("relations", fmt.Sprintf("can contain at most %d entries", MaxRelations))
	}
	out := make([]Relation, 0, len(in.Relations))
	seen := map[string]bool{}
	for i, rel := range in.Relations {
		key := fmt.Sprintf("relations[%d]", i)
		id, ok := normalizeID(rel.ProductID)
		if !ok {
			return nil, fieldError(key+".product_id", "must be a product id")
		}
		if id == self {
			return nil, fieldError(key+".product_id", "a product cannot be related to itself")
		}
		rel.ProductID, rel.Type = id, strings.TrimSpace(rel.Type)
		if !slices.Contains(RelationTypes, rel.Type) {
			return nil, fieldError(key+".type", "must be one of "+strings.Join(RelationTypes, ", "))
		}
		if seen[rel.Type+id] {
			continue
		}
		seen[rel.Type+id] = true
		out = append(out, rel)
	}
	return out, nil
}

// Relations returns every relation a product has, in order.
func (r *Repository) Relations(ctx context.Context, productID string) ([]Relation, error) {
	rows, err := r.db.Query(ctx, `SELECT related_product_id::text, type FROM product_relations
		WHERE product_id = $1 ORDER BY type, sort_order`, productID)
	if err != nil {
		return nil, fmt.Errorf("relations: %w", err)
	}
	defer rows.Close()
	out := []Relation{}
	for rows.Next() {
		var rel Relation
		if err := rows.Scan(&rel.ProductID, &rel.Type); err != nil {
			return nil, err
		}
		out = append(out, rel)
	}
	return out, rows.Err()
}

// SetRelations replaces every relation of a product.
func (r *Repository) SetRelations(ctx context.Context, productID string, list []Relation) error {
	err := pgx.BeginFunc(ctx, r.db, func(tx pgx.Tx) error {
		if err := r.lockProduct(ctx, tx, productID); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `DELETE FROM product_relations WHERE product_id = $1`, productID); err != nil {
			return err
		}
		order := map[string]int{}
		for _, rel := range list {
			if _, err := tx.Exec(ctx, `INSERT INTO product_relations (product_id, related_product_id, type, sort_order)
				VALUES ($1, $2, $3, $4)`, productID, rel.ProductID, rel.Type, order[rel.Type]); err != nil {
				return err
			}
			order[rel.Type]++
		}
		return nil
	})
	if pgCode(err) == codeForeignKeyViolation {
		return fieldError("relations", "a product_id does not exist")
	}
	return err
}

// queryPublicSummaries returns active, purchasable product cards selected by extra (which
// may use args), ordered by orderBy.
func (r *Repository) queryPublicSummaries(ctx context.Context, args *sqlArgs, extra, orderBy string, limit int) ([]ProductSummary, error) {
	sql := `SELECT ` + summaryColumns + ` FROM products p ` + displayVariantJoin(false) +
		` WHERE p.status = 'active' AND ` + extra + ` ORDER BY ` + orderBy + ` LIMIT ` + args.add(limit)
	rows, err := r.db.Query(ctx, sql, args.values...)
	if err != nil {
		return nil, fmt.Errorf("product cards: %w", err)
	}
	defer rows.Close()
	out := []ProductSummary{}
	for rows.Next() {
		s, err := scanSummary(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, s)
	}
	return out, rows.Err()
}

// RelatedProducts returns the products linked to productID with relType. When none are set
// and relType is similar or bought_together, it falls back to in-stock products from the
// same categories.
func (r *Repository) RelatedProducts(ctx context.Context, productID, relType string, limit int) ([]ProductSummary, error) {
	args := &sqlArgs{}
	self, typ := args.add(productID), args.add(relType)
	list, err := r.queryPublicSummaries(ctx, args,
		`EXISTS (SELECT 1 FROM product_relations pr WHERE pr.product_id = `+self+` AND pr.related_product_id = p.id AND pr.type = `+typ+`)`,
		`(SELECT pr.sort_order FROM product_relations pr WHERE pr.product_id = `+self+` AND pr.related_product_id = p.id AND pr.type = `+typ+`), p.id`,
		limit)
	if err != nil || len(list) > 0 || relType == "upsell" {
		return list, err
	}
	args = &sqlArgs{}
	self = args.add(productID)
	return r.queryPublicSummaries(ctx, args,
		`p.id <> `+self+` AND `+inStockExpr+` AND EXISTS (
			SELECT 1 FROM product_categories mine
			JOIN product_categories theirs ON theirs.category_id = mine.category_id
			WHERE mine.product_id = `+self+` AND theirs.product_id = p.id)`,
		`p.is_featured DESC, COALESCE(rs.avg_rating, 0) DESC, p.published_at DESC NULLS LAST, p.id`,
		limit)
}

// IsFavorite reports whether a product is in an account's favorites.
func (r *Repository) IsFavorite(ctx context.Context, accountID, productID string) (bool, error) {
	var fav bool
	err := r.db.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM wishlist_items WHERE account_id = $1 AND product_id = $2)`,
		accountID, productID).Scan(&fav)
	return fav, err
}

// ----- service -----

// AdminRelations returns every relation of a product.
func (s *Service) AdminRelations(ctx context.Context, productID string) ([]Relation, error) {
	id, err := parseID(productID)
	if err != nil {
		return nil, err
	}
	if err := s.repo.productExists(ctx, id); err != nil {
		return nil, err
	}
	return s.repo.Relations(ctx, id)
}

// SetRelations replaces every relation of a product and returns them.
func (s *Service) SetRelations(ctx context.Context, productID string, in RelationsInput) ([]Relation, error) {
	id, err := parseID(productID)
	if err != nil {
		return nil, err
	}
	list, err := normalizeRelations(id, in)
	if err != nil {
		return nil, err
	}
	if err := s.repo.SetRelations(ctx, id, list); err != nil {
		return nil, err
	}
	return s.repo.Relations(ctx, id)
}

// Related returns related product cards of a published product.
func (s *Service) Related(ctx context.Context, key, relType string, limit int) ([]ProductSummary, error) {
	if relType = strings.TrimSpace(relType); relType == "" {
		relType = "similar"
	}
	if !slices.Contains(RelationTypes, relType) {
		return nil, fieldError("type", "must be one of "+strings.Join(RelationTypes, ", "))
	}
	if limit <= 0 {
		limit = DefaultRelatedLimit
	}
	limit = min(limit, MaxRelatedLimit)
	p, err := s.Get(ctx, key)
	if err != nil {
		return nil, err
	}
	return s.repo.RelatedProducts(ctx, p.ID, relType, limit)
}

// GetFor returns a published product like Get; when accountID is set the response says
// whether the product is in that account's favorites.
func (s *Service) GetFor(ctx context.Context, key, accountID string) (Product, error) {
	p, err := s.Get(ctx, key)
	if err != nil || accountID == "" {
		return p, err
	}
	fav, err := s.repo.IsFavorite(ctx, accountID, p.ID)
	if err != nil {
		return Product{}, err
	}
	p.IsFavorite = &fav
	return p, nil
}

// ListFavorites returns an account's favorite products that are on sale, newest favorite
// first, and their total.
func (s *Service) ListFavorites(ctx context.Context, accountID string, limit, offset int) ([]ProductSummary, int, ListFilter, error) {
	f := ListFilter{FavoriteOf: accountID, Limit: limit, Offset: offset}.normalize()
	list, total, err := s.repo.ListProducts(ctx, f)
	return list, total, f, err
}
