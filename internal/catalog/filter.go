package catalog

import (
	"fmt"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// Pagination limits.
const (
	DefaultLimit = 20
	MaxLimit     = 100
)

// Sort orders accepted by the product list.
var sortOrders = []string{"relevance", "newest", "price_asc", "price_desc", "discount", "name", "rating"}

var categoryPathPattern = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*(/[a-z0-9]+(-[a-z0-9]+)*)*$`)

// ListFilter selects and orders products. Admin lists see every status; public lists only
// active products that have at least one active variant.
type ListFilter struct {
	Admin    bool
	Status   string // admin only
	Category string // category path; includes its sub-categories
	Query    string
	Brand    string   // brand slug
	Tags     []string // tag slugs; a product must have all of them
	PriceMin *int64
	PriceMax *int64
	OnSale   bool
	InStock  bool
	IsNew    bool
	Featured bool
	// MinRating keeps products whose average approved rating is at least this (1-5).
	MinRating *float64
	// FavoriteOf keeps the favorites of this account, newest favorite first. Set only by
	// the favorites route, never from query parameters.
	FavoriteOf string
	Sort       string
	Limit      int
	Offset     int
}

// ParseListFilter reads a filter from query parameters. It returns a *ValidationError for
// malformed values.
func ParseListFilter(q url.Values, admin bool) (ListFilter, error) {
	f := ListFilter{Admin: admin, Limit: DefaultLimit}
	bad := map[string]string{}

	intParam := func(key string, dst *int) {
		if v := strings.TrimSpace(q.Get(key)); v != "" {
			n, err := strconv.Atoi(v)
			if err != nil {
				bad[key] = "must be an integer"
				return
			}
			*dst = n
		}
	}
	moneyParam := func(key string) *int64 {
		v := strings.TrimSpace(q.Get(key))
		if v == "" {
			return nil
		}
		n, err := strconv.ParseInt(v, 10, 64)
		if err != nil || n < 0 {
			bad[key] = "must be a whole number of cents, zero or greater"
			return nil
		}
		return &n
	}
	boolParam := func(key string) bool {
		v := strings.TrimSpace(q.Get(key))
		if v == "" {
			return false
		}
		b, err := strconv.ParseBool(v)
		if err != nil {
			bad[key] = "must be true or false"
		}
		return b
	}

	intParam("limit", &f.Limit)
	intParam("offset", &f.Offset)
	f.PriceMin = moneyParam("price_min")
	f.PriceMax = moneyParam("price_max")
	f.OnSale = boolParam("on_sale")
	f.InStock = boolParam("in_stock")
	f.IsNew = boolParam("is_new")
	f.Featured = boolParam("featured")

	if f.Category = strings.Trim(strings.ToLower(strings.TrimSpace(q.Get("category"))), "/"); f.Category != "" && !categoryPathPattern.MatchString(f.Category) {
		bad["category"] = "must be a category path such as protein/whey-protein"
	}
	if f.Query = strings.TrimSpace(q.Get("q")); len(f.Query) > 200 {
		bad["q"] = "must be at most 200 characters"
	}
	if f.Brand = strings.ToLower(strings.TrimSpace(q.Get("brand"))); f.Brand != "" && !slugPattern.MatchString(f.Brand) {
		bad["brand"] = "must be a brand slug"
	}
	// "ingredients" are tags of type ingredient; accept them under their own name too.
	for _, key := range []string{"tags", "ingredients"} {
		for _, part := range strings.Split(q.Get(key), ",") {
			if t := strings.ToLower(strings.TrimSpace(part)); t != "" {
				if !slugPattern.MatchString(t) {
					bad[key] = "must be a comma-separated list of tag slugs"
					continue
				}
				if !slices.Contains(f.Tags, t) {
					f.Tags = append(f.Tags, t)
				}
			}
		}
	}
	if len(f.Tags) > 20 {
		bad["tags"] = "can contain at most 20 tags"
	}
	if v := strings.TrimSpace(q.Get("min_rating")); v != "" {
		n, err := strconv.ParseFloat(v, 64)
		if err != nil || n < 1 || n > 5 {
			bad["min_rating"] = "must be a number from 1 to 5"
		} else {
			f.MinRating = &n
		}
	}
	if f.Sort = strings.TrimSpace(q.Get("sort")); f.Sort != "" && !slices.Contains(sortOrders, f.Sort) {
		bad["sort"] = "must be one of " + strings.Join(sortOrders, ", ")
	}
	if admin {
		if f.Status = strings.TrimSpace(q.Get("status")); f.Status != "" && !slices.Contains([]string{StatusDraft, StatusActive, StatusArchived}, f.Status) {
			bad["status"] = "must be draft, active or archived"
		}
	}
	if f.PriceMin != nil && f.PriceMax != nil && *f.PriceMin > *f.PriceMax {
		bad["price_min"] = "must not be greater than price_max"
	}
	if len(bad) > 0 {
		return ListFilter{}, &ValidationError{Fields: bad}
	}
	return f.normalize(), nil
}

func (f ListFilter) normalize() ListFilter {
	if f.Limit <= 0 {
		f.Limit = DefaultLimit
	}
	f.Limit = min(f.Limit, MaxLimit)
	f.Offset = max(f.Offset, 0)
	if f.Sort == "" {
		f.Sort = "newest"
		if f.Query != "" {
			f.Sort = "relevance"
		}
	}
	if f.Sort == "relevance" && f.Query == "" {
		f.Sort = "newest"
	}
	return f
}

// sqlArgs collects positional query arguments.
type sqlArgs struct{ values []any }

func (a *sqlArgs) add(v any) string {
	a.values = append(a.values, v)
	return fmt.Sprintf("$%d", len(a.values))
}

// escapeLike escapes LIKE wildcards so user text matches literally.
func escapeLike(s string) string {
	return strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(s)
}

// displayVariantJoin picks one variant per product for price display: the default variant
// if active, otherwise the cheapest active one. Public lists use an inner join so products
// without an active variant are hidden.
func displayVariantJoin(admin bool) string {
	join := "JOIN"
	if admin {
		join = "LEFT JOIN"
	}
	return join + ` LATERAL (
		SELECT v.id, v.price_cents, v.compare_at_price_cents, v.currency, v.reward_points
		FROM product_variants v
		WHERE v.product_id = p.id AND v.is_active
		ORDER BY v.is_default DESC, v.price_cents, v.sort_order, v.id
		LIMIT 1
	) dv ON true
	LEFT JOIN brands b ON b.id = p.brand_id
	LEFT JOIN product_rating_summary rs ON rs.product_id = p.id`
}

const inStockExpr = `EXISTS (SELECT 1 FROM product_variants sv WHERE sv.product_id = p.id AND sv.is_active AND sv.stock > sv.reserved)`

// where builds the WHERE clause for f. queryArg is the placeholder holding the search
// text ("" when there is no search) so ORDER BY can rank by it.
func (f ListFilter) where(args *sqlArgs) (clause string, queryArg string) {
	conds := []string{}
	if !f.Admin {
		conds = append(conds, `p.status = 'active'`)
	} else if f.Status != "" {
		conds = append(conds, `p.status = `+args.add(f.Status))
	}
	if f.Category != "" {
		path := args.add(f.Category)
		active := ""
		if !f.Admin {
			active = " AND c.is_active"
		}
		conds = append(conds, `EXISTS (SELECT 1 FROM product_categories pc JOIN categories c ON c.id = pc.category_id
			WHERE pc.product_id = p.id`+active+` AND (c.path = `+path+` OR c.path LIKE `+path+` || '/%'))`)
	}
	if f.Query != "" {
		queryArg = args.add(f.Query)
		like := args.add("%" + escapeLike(f.Query) + "%")
		conds = append(conds, `(p.search_vector @@ websearch_to_tsquery('english', `+queryArg+`) OR p.name ILIKE `+like+`)`)
	}
	if f.Brand != "" {
		conds = append(conds, `b.slug = `+args.add(f.Brand))
	}
	if len(f.Tags) > 0 {
		conds = append(conds, `(SELECT count(*) FROM product_tags pt JOIN tags t ON t.id = pt.tag_id
			WHERE pt.product_id = p.id AND t.slug = ANY(`+args.add(f.Tags)+`::text[])) = `+args.add(len(f.Tags)))
	}
	if f.PriceMin != nil {
		conds = append(conds, `dv.price_cents >= `+args.add(*f.PriceMin))
	}
	if f.PriceMax != nil {
		conds = append(conds, `dv.price_cents <= `+args.add(*f.PriceMax))
	}
	if f.OnSale {
		conds = append(conds, `dv.compare_at_price_cents > dv.price_cents`)
	}
	if f.InStock {
		conds = append(conds, inStockExpr)
	}
	if f.IsNew {
		conds = append(conds, `p.published_at >= now() - interval '30 days'`)
	}
	if f.Featured {
		conds = append(conds, `p.is_featured`)
	}
	if f.MinRating != nil {
		conds = append(conds, `COALESCE(rs.avg_rating, 0) >= `+args.add(*f.MinRating))
	}
	if f.FavoriteOf != "" {
		conds = append(conds, `EXISTS (SELECT 1 FROM wishlist_items w WHERE w.product_id = p.id AND w.account_id = `+args.add(f.FavoriteOf)+`)`)
	}
	if len(conds) == 0 {
		return "", queryArg
	}
	return "WHERE " + strings.Join(conds, "\n AND "), queryArg
}

// orderBy returns the ORDER BY expression; args receives any extra parameters it needs.
func (f ListFilter) orderBy(queryArg string, args *sqlArgs) string {
	newest := `p.published_at DESC NULLS LAST, p.created_at DESC, p.id`
	if f.Admin {
		newest = `p.created_at DESC, p.id`
	}
	if f.FavoriteOf != "" && f.Sort == "newest" {
		return `(SELECT w.created_at FROM wishlist_items w WHERE w.product_id = p.id AND w.account_id = ` +
			args.add(f.FavoriteOf) + `) DESC, p.id`
	}
	switch f.Sort {
	case "rating":
		return `rs.avg_rating DESC NULLS LAST, rs.review_count DESC NULLS LAST, ` + newest
	case "relevance":
		if queryArg != "" {
			return `ts_rank(p.search_vector, websearch_to_tsquery('english', ` + queryArg + `)) DESC, ` + newest
		}
		return newest
	case "price_asc":
		return `dv.price_cents ASC NULLS LAST, p.id`
	case "price_desc":
		return `dv.price_cents DESC NULLS LAST, p.id`
	case "discount":
		return `CASE WHEN dv.compare_at_price_cents > dv.price_cents
			THEN (dv.compare_at_price_cents - dv.price_cents)::float8 / dv.compare_at_price_cents END DESC NULLS LAST, ` + newest
	case "name":
		return `p.name, p.id`
	default:
		return newest
	}
}
