package catalog

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Repository stores the catalog in PostgreSQL.
type Repository struct{ db *pgxpool.Pool }

// NewRepository creates a catalog repository.
func NewRepository(db *pgxpool.Pool) *Repository { return &Repository{db: db} }

// querier is satisfied by both the pool and a transaction.
type querier interface {
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

func pgCode(err error) string {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		return pgErr.Code
	}
	return ""
}

const (
	codeUniqueViolation     = "23505"
	codeForeignKeyViolation = "23503"
	codeCheckViolation      = "23514"
)

// refreshSearchSQL rebuilds products.search_vector. Keep it identical to the expression in
// migration 00007_product_search.sql.
const refreshSearchSQL = `UPDATE products p
SET search_vector =
        setweight(to_tsvector('english', p.name), 'A') ||
        setweight(to_tsvector('english', COALESCE(b.name, '')), 'B') ||
        setweight(to_tsvector('english', COALESCE(t.names, '')), 'C') ||
        setweight(to_tsvector('english', p.short_description || ' ' || p.ingredients_text), 'D')
FROM products src
LEFT JOIN brands b ON b.id = src.brand_id
LEFT JOIN LATERAL (
    SELECT string_agg(tg.name, ' ') AS names
    FROM product_tags pt
    JOIN tags tg ON tg.id = pt.tag_id
    WHERE pt.product_id = src.id
) t ON true
WHERE src.id = p.id AND p.id = ANY($1::uuid[])`

func refreshSearch(ctx context.Context, q querier, productIDs ...string) error {
	if len(productIDs) == 0 {
		return nil
	}
	if _, err := q.Exec(ctx, refreshSearchSQL, productIDs); err != nil {
		return fmt.Errorf("refresh search: %w", err)
	}
	return nil
}

// ----- product lists -----

const summaryColumns = `p.id::text, p.slug, p.name, p.short_description, p.status, p.is_featured,
	p.published_at, p.created_at, b.id::text, b.slug, b.name,
	dv.id::text, dv.price_cents, dv.compare_at_price_cents, dv.currency, dv.reward_points,
	` + inStockExpr + `, COALESCE(rs.avg_rating, 0)::float8, COALESCE(rs.review_count, 0),
	(SELECT m.url FROM product_media m WHERE m.product_id = p.id ORDER BY m.sort_order, m.created_at, m.id LIMIT 1)`

func scanSummary(row pgx.Row) (ProductSummary, error) {
	var s ProductSummary
	var brandID, brandSlug, brandName *string
	var reward *int
	err := row.Scan(&s.ID, &s.Slug, &s.Name, &s.ShortDescription, &s.Status, &s.IsFeatured,
		&s.PublishedAt, &s.CreatedAt, &brandID, &brandSlug, &brandName,
		&s.DefaultVariantID, &s.PriceCents, &s.CompareAtPriceCents, &s.Currency, &reward,
		&s.InStock, &s.RatingAvg, &s.ReviewCount, &s.ImageURL)
	if err != nil {
		return s, err
	}
	if brandID != nil {
		s.Brand = &BrandRef{ID: *brandID, Slug: *brandSlug, Name: *brandName}
	}
	if reward != nil {
		s.RewardPoints = *reward
	}
	if s.PriceCents != nil {
		s.DiscountPercent = DiscountPercent(*s.PriceCents, s.CompareAtPriceCents)
	}
	return s, nil
}

// ListProducts returns one page of products matching f and the total number of matches.
func (r *Repository) ListProducts(ctx context.Context, f ListFilter) ([]ProductSummary, int, error) {
	args := &sqlArgs{}
	where, queryArg := f.where(args)
	from := `FROM products p ` + displayVariantJoin(f.Admin) + "\n" + where

	var total int
	if err := r.db.QueryRow(ctx, `SELECT count(*) `+from, args.values...).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count products: %w", err)
	}

	sql := `SELECT ` + summaryColumns + ` ` + from + ` ORDER BY ` + f.orderBy(queryArg, args) +
		` LIMIT ` + args.add(f.Limit) + ` OFFSET ` + args.add(f.Offset)
	rows, err := r.db.Query(ctx, sql, args.values...)
	if err != nil {
		return nil, 0, fmt.Errorf("list products: %w", err)
	}
	defer rows.Close()
	out := make([]ProductSummary, 0, f.Limit)
	for rows.Next() {
		s, err := scanSummary(rows)
		if err != nil {
			return nil, 0, fmt.Errorf("scan product: %w", err)
		}
		out = append(out, s)
	}
	return out, total, rows.Err()
}

// FacetValue is one filter option with the number of matching products.
type FacetValue struct {
	Slug  string `json:"slug"`
	Name  string `json:"name"`
	Count int    `json:"count"`
}

// Facets describes the filter options for a set of products.
type Facets struct {
	Total         int                     `json:"total"`
	PriceMinCents *int64                  `json:"price_min_cents"`
	PriceMaxCents *int64                  `json:"price_max_cents"`
	OnSale        int                     `json:"on_sale"`
	InStock       int                     `json:"in_stock"`
	Brands        []FacetValue            `json:"brands"`
	Tags          map[string][]FacetValue `json:"tags"`
}

// Facets counts brands, tags, prices, sale and stock across the products matching f.
func (r *Repository) Facets(ctx context.Context, f ListFilter) (Facets, error) {
	args := &sqlArgs{}
	where, _ := f.where(args)
	cte := `WITH filtered AS (
		SELECT p.id, p.brand_id, dv.price_cents, dv.compare_at_price_cents, ` + inStockExpr + ` AS in_stock
		FROM products p ` + displayVariantJoin(f.Admin) + "\n" + where + `)`

	out := Facets{Brands: []FacetValue{}, Tags: map[string][]FacetValue{}}
	for _, t := range TagTypes {
		out.Tags[t] = []FacetValue{}
	}
	if err := r.db.QueryRow(ctx, cte+` SELECT count(*), min(price_cents), max(price_cents),
		count(*) FILTER (WHERE compare_at_price_cents > price_cents), count(*) FILTER (WHERE in_stock)
		FROM filtered`, args.values...).Scan(&out.Total, &out.PriceMinCents, &out.PriceMaxCents, &out.OnSale, &out.InStock); err != nil {
		return Facets{}, fmt.Errorf("facet totals: %w", err)
	}

	rows, err := r.db.Query(ctx, cte+` SELECT b.slug, b.name, count(*) FROM filtered f
		JOIN brands b ON b.id = f.brand_id GROUP BY b.id ORDER BY count(*) DESC, b.name`, args.values...)
	if err != nil {
		return Facets{}, fmt.Errorf("facet brands: %w", err)
	}
	for rows.Next() {
		var v FacetValue
		if err := rows.Scan(&v.Slug, &v.Name, &v.Count); err != nil {
			rows.Close()
			return Facets{}, err
		}
		out.Brands = append(out.Brands, v)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return Facets{}, err
	}

	rows, err = r.db.Query(ctx, cte+` SELECT t.type, t.slug, t.name, count(*) FROM filtered f
		JOIN product_tags pt ON pt.product_id = f.id JOIN tags t ON t.id = pt.tag_id
		GROUP BY t.id ORDER BY t.type, count(*) DESC, t.name`, args.values...)
	if err != nil {
		return Facets{}, fmt.Errorf("facet tags: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var typ string
		var v FacetValue
		if err := rows.Scan(&typ, &v.Slug, &v.Name, &v.Count); err != nil {
			return Facets{}, err
		}
		out.Tags[typ] = append(out.Tags[typ], v)
	}
	return out, rows.Err()
}

// Suggestion is an autocomplete result.
type Suggestion struct {
	Type     string  `json:"type"` // product or category
	ID       string  `json:"id"`
	Name     string  `json:"name"`
	Slug     string  `json:"slug,omitempty"`
	Path     string  `json:"path,omitempty"`
	ImageURL *string `json:"image_url,omitempty"`
}

// Suggest returns up to 5 products and 3 categories whose names contain q.
func (r *Repository) Suggest(ctx context.Context, q string) ([]Suggestion, error) {
	like := "%" + escapeLike(q) + "%"
	out := []Suggestion{}
	rows, err := r.db.Query(ctx, `SELECT p.id::text, p.name, p.slug,
			(SELECT m.url FROM product_media m WHERE m.product_id = p.id ORDER BY m.sort_order, m.created_at, m.id LIMIT 1)
		FROM products p
		WHERE p.status = 'active' AND p.name ILIKE $1
		  AND EXISTS (SELECT 1 FROM product_variants v WHERE v.product_id = p.id AND v.is_active)
		ORDER BY (p.name ILIKE $2) DESC, p.is_featured DESC, p.name
		LIMIT 5`, like, escapeLike(q)+"%")
	if err != nil {
		return nil, fmt.Errorf("suggest products: %w", err)
	}
	for rows.Next() {
		s := Suggestion{Type: "product"}
		if err := rows.Scan(&s.ID, &s.Name, &s.Slug, &s.ImageURL); err != nil {
			rows.Close()
			return nil, err
		}
		out = append(out, s)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}
	rows, err = r.db.Query(ctx, `SELECT c.id::text, c.name, c.path FROM categories c
		WHERE c.is_active AND c.name ILIKE $1
		  AND NOT EXISTS (SELECT 1 FROM categories a WHERE NOT a.is_active AND c.path LIKE a.path || '/%')
		ORDER BY length(c.path), c.name LIMIT 3`, like)
	if err != nil {
		return nil, fmt.Errorf("suggest categories: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		s := Suggestion{Type: "category"}
		if err := rows.Scan(&s.ID, &s.Name, &s.Path); err != nil {
			return nil, err
		}
		out = append(out, s)
	}
	return out, rows.Err()
}

// ----- product detail -----

const productColumns = `p.id::text, p.slug, p.name, p.short_description, p.description, p.status, p.is_featured,
	p.ingredients_text, p.allergen_warning, p.usage_instructions, p.recommended_daily_portion,
	p.warnings, p.legal_notice, p.seo_title, p.seo_description, p.published_at, p.created_at, p.updated_at,
	b.id::text, b.slug, b.name, p.content, COALESCE(rs.avg_rating, 0)::float8, COALESCE(rs.review_count, 0)`

// GetProduct loads a full product by id (byID) or slug. Public reads (admin false) only see
// active products and their active variants, and never see stock numbers.
func (r *Repository) GetProduct(ctx context.Context, key string, byID, admin bool) (Product, error) {
	cond := `p.slug = $1`
	if byID {
		cond = `p.id = $1`
	}
	if !admin {
		cond += ` AND p.status = 'active'`
	}
	var p Product
	var brandID, brandSlug, brandName *string
	err := r.db.QueryRow(ctx, `SELECT `+productColumns+` FROM products p LEFT JOIN brands b ON b.id = p.brand_id
		LEFT JOIN product_rating_summary rs ON rs.product_id = p.id WHERE `+cond, key).Scan(
		&p.ID, &p.Slug, &p.Name, &p.ShortDescription, &p.Description, &p.Status, &p.IsFeatured,
		&p.IngredientsText, &p.AllergenWarning, &p.UsageInstructions, &p.RecommendedDailyPortion,
		&p.Warnings, &p.LegalNotice, &p.SEOTitle, &p.SEODescription, &p.PublishedAt, &p.CreatedAt, &p.UpdatedAt,
		&brandID, &brandSlug, &brandName, &p.Content, &p.RatingAvg, &p.ReviewCount)
	if errors.Is(err, pgx.ErrNoRows) {
		return Product{}, ErrNotFound
	}
	if err != nil {
		return Product{}, fmt.Errorf("get product: %w", err)
	}
	if brandID != nil {
		p.Brand = &BrandRef{ID: *brandID, Slug: *brandSlug, Name: *brandName}
	}

	if p.Categories, err = r.productCategories(ctx, p.ID, admin); err != nil {
		return Product{}, err
	}
	if p.Tags, err = r.productTags(ctx, p.ID); err != nil {
		return Product{}, err
	}
	if p.Media, err = r.productMedia(ctx, p.ID, admin); err != nil {
		return Product{}, err
	}
	if p.Highlights, err = r.Highlights(ctx, p.ID); err != nil {
		return Product{}, err
	}
	if p.Variants, err = r.variants(ctx, r.db, `v.product_id = $1`, p.ID, !admin); err != nil {
		return Product{}, err
	}
	if !admin && len(p.Variants) == 0 {
		return Product{}, ErrNotFound
	}
	p.Options = productOptions(p.Variants)
	p.DefaultVariantID = displayVariant(p.Variants)
	for _, v := range p.Variants {
		if v.IsActive && v.InStock {
			p.InStock = true
			break
		}
	}
	if !admin {
		for i := range p.Variants {
			p.Variants[i].Stock, p.Variants[i].Reserved, p.Variants[i].LowStockThreshold = nil, nil, nil
		}
	}
	return p, nil
}

func (r *Repository) productCategories(ctx context.Context, productID string, activeOnly bool) ([]CategoryRef, error) {
	cond := ""
	if activeOnly {
		cond = ` AND c.is_active`
	}
	rows, err := r.db.Query(ctx, `SELECT c.id::text, c.slug, c.path, c.name FROM product_categories pc
		JOIN categories c ON c.id = pc.category_id WHERE pc.product_id = $1`+cond+` ORDER BY pc.sort_order, c.path`, productID)
	if err != nil {
		return nil, fmt.Errorf("product categories: %w", err)
	}
	defer rows.Close()
	out := []CategoryRef{}
	for rows.Next() {
		var c CategoryRef
		if err := rows.Scan(&c.ID, &c.Slug, &c.Path, &c.Name); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

func (r *Repository) productTags(ctx context.Context, productID string) ([]TagRef, error) {
	rows, err := r.db.Query(ctx, `SELECT t.id::text, t.slug, t.name, t.type FROM product_tags pt
		JOIN tags t ON t.id = pt.tag_id WHERE pt.product_id = $1 ORDER BY t.type, t.name`, productID)
	if err != nil {
		return nil, fmt.Errorf("product tags: %w", err)
	}
	defer rows.Close()
	out := []TagRef{}
	for rows.Next() {
		var t TagRef
		if err := rows.Scan(&t.ID, &t.Slug, &t.Name, &t.Type); err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, rows.Err()
}

func (r *Repository) productMedia(ctx context.Context, productID string, withKeys bool) ([]Media, error) {
	rows, err := r.db.Query(ctx, `SELECT id::text, variant_id::text, url, object_key, alt_text, type, sort_order, created_at
		FROM product_media WHERE product_id = $1 ORDER BY sort_order, created_at, id`, productID)
	if err != nil {
		return nil, fmt.Errorf("product media: %w", err)
	}
	defer rows.Close()
	out := []Media{}
	for rows.Next() {
		var m Media
		if err := rows.Scan(&m.ID, &m.VariantID, &m.URL, &m.ObjectKey, &m.AltText, &m.Type, &m.SortOrder, &m.CreatedAt); err != nil {
			return nil, err
		}
		if !withKeys {
			m.ObjectKey = ""
		}
		out = append(out, m)
	}
	return out, rows.Err()
}

const variantColumns = `v.id::text, v.product_id::text, v.sku, v.barcode, v.price_cents, v.compare_at_price_cents,
	v.currency, v.stock, v.net_weight_g, v.serving_size_text, v.serving_size_g, v.servings_per_container,
	v.reward_points, v.is_default, v.is_active, v.sort_order, v.created_at, v.updated_at,
	v.reserved, v.low_stock_threshold, nb.batch_code, nb.best_before`

// nextBatchJoin finds the batch a customer receives next: the one with the earliest
// best-before date that is still in stock and not expired (first expired, first out).
const nextBatchJoin = `LEFT JOIN LATERAL (
		SELECT b.batch_code, b.best_before FROM inventory_batches b
		WHERE b.variant_id = v.id AND b.quantity > 0 AND b.best_before >= current_date
		ORDER BY b.best_before, b.created_at LIMIT 1
	) nb ON true`

// variants loads variants matching cond (with $1 = arg) and their option values.
func (r *Repository) variants(ctx context.Context, q querier, cond string, arg any, activeOnly bool) ([]Variant, error) {
	if activeOnly {
		cond += ` AND v.is_active`
	}
	rows, err := q.Query(ctx, `SELECT `+variantColumns+` FROM product_variants v `+nextBatchJoin+` WHERE `+cond+`
		ORDER BY v.sort_order, v.price_cents, v.created_at, v.id`, arg)
	if err != nil {
		return nil, fmt.Errorf("list variants: %w", err)
	}
	out := []Variant{}
	index := map[string]int{}
	ids := []string{}
	for rows.Next() {
		var v Variant
		var stock, reserved, threshold int
		var bestBefore *time.Time
		if err := rows.Scan(&v.ID, &v.ProductID, &v.SKU, &v.Barcode, &v.PriceCents, &v.CompareAtPriceCents,
			&v.Currency, &stock, &v.NetWeightG, &v.ServingSizeText, &v.ServingSizeG, &v.ServingsPerContainer,
			&v.RewardPoints, &v.IsDefault, &v.IsActive, &v.SortOrder, &v.CreatedAt, &v.UpdatedAt,
			&reserved, &threshold, &v.BatchCode, &bestBefore); err != nil {
			rows.Close()
			return nil, err
		}
		v.Stock, v.Reserved, v.LowStockThreshold = &stock, &reserved, &threshold
		v.InStock = stock > reserved
		v.BestBefore = formatDate(bestBefore)
		v.DiscountPercent = DiscountPercent(v.PriceCents, v.CompareAtPriceCents)
		v.Options = []VariantOption{}
		index[v.ID] = len(out)
		ids = append(ids, v.ID)
		out = append(out, v)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if len(ids) == 0 {
		return out, nil
	}
	rows, err = q.Query(ctx, `SELECT vov.variant_id::text, ot.code, ot.name, ov.id::text, ov.value, ov.image_url
		FROM variant_option_values vov
		JOIN option_types ot ON ot.id = vov.option_type_id
		JOIN option_values ov ON ov.id = vov.option_value_id
		WHERE vov.variant_id = ANY($1::uuid[])
		ORDER BY ot.sort_order, ot.code`, ids)
	if err != nil {
		return nil, fmt.Errorf("variant options: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var variantID string
		var o VariantOption
		if err := rows.Scan(&variantID, &o.Type, &o.TypeName, &o.ValueID, &o.Value, &o.ImageURL); err != nil {
			return nil, err
		}
		i := index[variantID]
		out[i].Options = append(out[i].Options, o)
	}
	return out, rows.Err()
}

// productOptions groups the option values used by active variants, e.g. every size and
// every flavor, in option-type order.
func productOptions(variants []Variant) []ProductOption {
	out := []ProductOption{}
	byType := map[string]int{}
	seen := map[string]bool{}
	for _, v := range variants {
		if !v.IsActive {
			continue
		}
		for _, o := range v.Options {
			i, ok := byType[o.Type]
			if !ok {
				i = len(out)
				byType[o.Type] = i
				out = append(out, ProductOption{Type: o.Type, Name: o.TypeName, Values: []OptionChoice{}})
			}
			if !seen[o.ValueID] {
				seen[o.ValueID] = true
				out[i].Values = append(out[i].Values, OptionChoice{ID: o.ValueID, Value: o.Value, ImageURL: o.ImageURL})
			}
		}
	}
	return out
}

// displayVariant returns the id of the active default variant, or else the cheapest
// active variant, matching displayVariantJoin.
func displayVariant(variants []Variant) *string {
	var best *Variant
	for i := range variants {
		v := &variants[i]
		if !v.IsActive {
			continue
		}
		if best == nil || (v.IsDefault && !best.IsDefault) ||
			(v.IsDefault == best.IsDefault && v.PriceCents < best.PriceCents) {
			best = v
		}
	}
	if best == nil {
		return nil
	}
	id := best.ID
	return &id
}

// Availability is the public stock state of one variant.
type Availability struct {
	VariantID string `json:"variant_id"`
	InStock   bool   `json:"in_stock"`
	LowStock  bool   `json:"low_stock"`
}

// VariantAvailability returns the stock state of an active variant of an active product.
// Stock reserved for orders does not count as available; "low stock" uses the variant's own
// threshold.
func (r *Repository) VariantAvailability(ctx context.Context, id string) (Availability, error) {
	var available, threshold int
	err := r.db.QueryRow(ctx, `SELECT v.stock - v.reserved, v.low_stock_threshold FROM product_variants v
		JOIN products p ON p.id = v.product_id
		WHERE v.id = $1 AND v.is_active AND p.status = 'active'`, id).Scan(&available, &threshold)
	if errors.Is(err, pgx.ErrNoRows) {
		return Availability{}, ErrNotFound
	}
	if err != nil {
		return Availability{}, fmt.Errorf("variant availability: %w", err)
	}
	return Availability{VariantID: id, InStock: available > 0, LowStock: available > 0 && available <= threshold}, nil
}
