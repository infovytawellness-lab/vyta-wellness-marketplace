package catalog

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

// Brand is a product brand.
type Brand struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Slug      string    `json:"slug"`
	LogoURL   string    `json:"logo_url"`
	IsActive  bool      `json:"is_active"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// BrandInput creates or replaces a brand.
type BrandInput struct {
	Name     string `json:"name"`
	Slug     string `json:"slug"`
	LogoURL  string `json:"logo_url"`
	IsActive *bool  `json:"is_active"`
}

// Tag labels products for filters: dietary need, concept, certification, ingredient or
// opportunity (new, best seller).
type Tag struct {
	ID        string    `json:"id"`
	Slug      string    `json:"slug"`
	Name      string    `json:"name"`
	Type      string    `json:"type"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// TagInput creates or replaces a tag.
type TagInput struct {
	Slug string `json:"slug"`
	Name string `json:"name"`
	Type string `json:"type"`
}

// OptionType is a kind of variant option, such as size or flavor.
type OptionType struct {
	ID        string        `json:"id"`
	Code      string        `json:"code"`
	Name      string        `json:"name"`
	SortOrder int           `json:"sort_order"`
	CreatedAt time.Time     `json:"created_at"`
	Values    []OptionValue `json:"values"`
}

// OptionTypeInput creates an option type.
type OptionTypeInput struct {
	Code      string `json:"code"`
	Name      string `json:"name"`
	SortOrder int    `json:"sort_order"`
}

// OptionValue is one value of an option type, such as "907 g" or "Banoffee Pie".
type OptionValue struct {
	ID           string    `json:"id"`
	OptionTypeID string    `json:"option_type_id"`
	Value        string    `json:"value"`
	ImageURL     string    `json:"image_url"`
	SortOrder    int       `json:"sort_order"`
	CreatedAt    time.Time `json:"created_at"`
}

// OptionValueInput creates or replaces an option value.
type OptionValueInput struct {
	Value     string `json:"value"`
	ImageURL  string `json:"image_url"`
	SortOrder int    `json:"sort_order"`
}

func (in *BrandInput) normalize() {
	in.Name = strings.TrimSpace(in.Name)
	in.Slug = strings.ToLower(strings.TrimSpace(in.Slug))
	if in.Slug == "" {
		in.Slug = Slugify(in.Name)
	}
	in.LogoURL = strings.TrimSpace(in.LogoURL)
}

func (in BrandInput) validate() error {
	f := map[string]string{}
	if in.Name == "" {
		f["name"] = "is required"
	}
	checkLen(f, "name", in.Name, 120)
	checkSlug(f, "slug", in.Slug)
	checkLen(f, "logo_url", in.LogoURL, 1000)
	if len(f) > 0 {
		return &ValidationError{Fields: f}
	}
	return nil
}

func (in *TagInput) normalize() {
	in.Name = strings.TrimSpace(in.Name)
	in.Type = strings.ToLower(strings.TrimSpace(in.Type))
	in.Slug = strings.ToLower(strings.TrimSpace(in.Slug))
	if in.Slug == "" {
		in.Slug = Slugify(in.Name)
	}
}

func (in TagInput) validate() error {
	f := map[string]string{}
	if in.Name == "" {
		f["name"] = "is required"
	}
	checkLen(f, "name", in.Name, 120)
	checkSlug(f, "slug", in.Slug)
	if !slices.Contains(TagTypes, in.Type) {
		f["type"] = "must be one of " + strings.Join(TagTypes, ", ")
	}
	if len(f) > 0 {
		return &ValidationError{Fields: f}
	}
	return nil
}

func (in *OptionTypeInput) normalize() {
	in.Code = strings.ToLower(strings.TrimSpace(in.Code))
	in.Name = strings.TrimSpace(in.Name)
}

func (in OptionTypeInput) validate() error {
	f := map[string]string{}
	if !codePattern.MatchString(in.Code) {
		f["code"] = "must start with a letter and use lowercase letters, digits or _ (at most 32)"
	}
	if in.Name == "" {
		f["name"] = "is required"
	}
	checkLen(f, "name", in.Name, 60)
	if len(f) > 0 {
		return &ValidationError{Fields: f}
	}
	return nil
}

func (in *OptionValueInput) normalize() {
	in.Value = strings.TrimSpace(in.Value)
	in.ImageURL = strings.TrimSpace(in.ImageURL)
}

func (in OptionValueInput) validate() error {
	f := map[string]string{}
	if in.Value == "" {
		f["value"] = "is required"
	}
	checkLen(f, "value", in.Value, 100)
	checkLen(f, "image_url", in.ImageURL, 1000)
	if len(f) > 0 {
		return &ValidationError{Fields: f}
	}
	return nil
}

// ----- repository -----

func notFoundOr(err error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNotFound
	}
	return translateWrite(err, "")
}

const brandColumns = `id::text, name, slug, logo_url, is_active, created_at, updated_at`

func scanBrand(row pgx.Row) (Brand, error) {
	var b Brand
	err := row.Scan(&b.ID, &b.Name, &b.Slug, &b.LogoURL, &b.IsActive, &b.CreatedAt, &b.UpdatedAt)
	return b, err
}

// ListBrands returns every brand.
func (r *Repository) ListBrands(ctx context.Context) ([]Brand, error) {
	rows, err := r.db.Query(ctx, `SELECT `+brandColumns+` FROM brands ORDER BY name, id`)
	if err != nil {
		return nil, fmt.Errorf("list brands: %w", err)
	}
	defer rows.Close()
	out := []Brand{}
	for rows.Next() {
		b, err := scanBrand(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, b)
	}
	return out, rows.Err()
}

// CreateBrand stores a brand.
func (r *Repository) CreateBrand(ctx context.Context, in BrandInput) (Brand, error) {
	active := in.IsActive == nil || *in.IsActive
	b, err := scanBrand(r.db.QueryRow(ctx, `INSERT INTO brands (name, slug, logo_url, is_active) VALUES ($1,$2,$3,$4)
		RETURNING `+brandColumns, in.Name, in.Slug, in.LogoURL, active))
	return b, notFoundOr(err)
}

// UpdateBrand replaces a brand and refreshes search for its products (brand names are searchable).
func (r *Repository) UpdateBrand(ctx context.Context, id string, in BrandInput) (Brand, error) {
	var b Brand
	err := pgx.BeginFunc(ctx, r.db, func(tx pgx.Tx) error {
		var err error
		b, err = scanBrand(tx.QueryRow(ctx, `UPDATE brands SET name=$2, slug=$3, logo_url=$4,
			is_active=COALESCE($5, is_active), updated_at=now() WHERE id=$1 RETURNING `+brandColumns,
			id, in.Name, in.Slug, in.LogoURL, in.IsActive))
		if err != nil {
			return err
		}
		return refreshProductsWhere(ctx, tx, `brand_id = $1`, id)
	})
	return b, notFoundOr(err)
}

// DeleteBrand removes a brand; its products keep existing without a brand.
func (r *Repository) DeleteBrand(ctx context.Context, id string) error {
	return pgx.BeginFunc(ctx, r.db, func(tx pgx.Tx) error {
		var ids []string
		if err := tx.QueryRow(ctx, `SELECT COALESCE(array_agg(id::text), '{}') FROM products WHERE brand_id=$1`, id).Scan(&ids); err != nil {
			return err
		}
		tag, err := tx.Exec(ctx, `DELETE FROM brands WHERE id=$1`, id)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return ErrNotFound
		}
		return refreshSearch(ctx, tx, ids...)
	})
}

func refreshProductsWhere(ctx context.Context, tx pgx.Tx, cond string, arg any) error {
	var ids []string
	if err := tx.QueryRow(ctx, `SELECT COALESCE(array_agg(id::text), '{}') FROM products WHERE `+cond, arg).Scan(&ids); err != nil {
		return err
	}
	return refreshSearch(ctx, tx, ids...)
}

const tagColumns = `id::text, slug, name, type, created_at, updated_at`

func scanTag(row pgx.Row) (Tag, error) {
	var t Tag
	err := row.Scan(&t.ID, &t.Slug, &t.Name, &t.Type, &t.CreatedAt, &t.UpdatedAt)
	return t, err
}

// ListTags returns tags, optionally of one type.
func (r *Repository) ListTags(ctx context.Context, typ string) ([]Tag, error) {
	rows, err := r.db.Query(ctx, `SELECT `+tagColumns+` FROM tags WHERE $1 = '' OR type = $1 ORDER BY type, name, id`, typ)
	if err != nil {
		return nil, fmt.Errorf("list tags: %w", err)
	}
	defer rows.Close()
	out := []Tag{}
	for rows.Next() {
		t, err := scanTag(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, rows.Err()
}

// CreateTag stores a tag.
func (r *Repository) CreateTag(ctx context.Context, in TagInput) (Tag, error) {
	t, err := scanTag(r.db.QueryRow(ctx, `INSERT INTO tags (slug, name, type) VALUES ($1,$2,$3) RETURNING `+tagColumns,
		in.Slug, in.Name, in.Type))
	return t, notFoundOr(err)
}

// UpdateTag replaces a tag and refreshes search for its products.
func (r *Repository) UpdateTag(ctx context.Context, id string, in TagInput) (Tag, error) {
	var t Tag
	err := pgx.BeginFunc(ctx, r.db, func(tx pgx.Tx) error {
		var err error
		t, err = scanTag(tx.QueryRow(ctx, `UPDATE tags SET slug=$2, name=$3, type=$4, updated_at=now()
			WHERE id=$1 RETURNING `+tagColumns, id, in.Slug, in.Name, in.Type))
		if err != nil {
			return err
		}
		return refreshProductsWhere(ctx, tx, `id IN (SELECT product_id FROM product_tags WHERE tag_id = $1)`, id)
	})
	return t, notFoundOr(err)
}

// DeleteTag removes a tag from every product and deletes it.
func (r *Repository) DeleteTag(ctx context.Context, id string) error {
	return pgx.BeginFunc(ctx, r.db, func(tx pgx.Tx) error {
		var ids []string
		if err := tx.QueryRow(ctx, `SELECT COALESCE(array_agg(product_id::text), '{}') FROM product_tags WHERE tag_id=$1`, id).Scan(&ids); err != nil {
			return err
		}
		tag, err := tx.Exec(ctx, `DELETE FROM tags WHERE id=$1`, id)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return ErrNotFound
		}
		return refreshSearch(ctx, tx, ids...)
	})
}

// ListOptionTypes returns every option type with its values.
func (r *Repository) ListOptionTypes(ctx context.Context) ([]OptionType, error) {
	rows, err := r.db.Query(ctx, `SELECT id::text, code, name, sort_order, created_at FROM option_types ORDER BY sort_order, code`)
	if err != nil {
		return nil, fmt.Errorf("list option types: %w", err)
	}
	out := []OptionType{}
	index := map[string]int{}
	for rows.Next() {
		var t OptionType
		if err := rows.Scan(&t.ID, &t.Code, &t.Name, &t.SortOrder, &t.CreatedAt); err != nil {
			rows.Close()
			return nil, err
		}
		t.Values = []OptionValue{}
		index[t.ID] = len(out)
		out = append(out, t)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}
	values, err := r.optionValues(ctx, "")
	if err != nil {
		return nil, err
	}
	for _, v := range values {
		if i, ok := index[v.OptionTypeID]; ok {
			out[i].Values = append(out[i].Values, v)
		}
	}
	return out, nil
}

// CreateOptionType stores an option type.
func (r *Repository) CreateOptionType(ctx context.Context, in OptionTypeInput) (OptionType, error) {
	t := OptionType{Values: []OptionValue{}}
	err := r.db.QueryRow(ctx, `INSERT INTO option_types (code, name, sort_order) VALUES ($1,$2,$3)
		RETURNING id::text, code, name, sort_order, created_at`, in.Code, in.Name, in.SortOrder).Scan(
		&t.ID, &t.Code, &t.Name, &t.SortOrder, &t.CreatedAt)
	return t, notFoundOr(err)
}

func (r *Repository) optionValues(ctx context.Context, typeID string) ([]OptionValue, error) {
	rows, err := r.db.Query(ctx, `SELECT id::text, option_type_id::text, value, image_url, sort_order, created_at
		FROM option_values WHERE $1 = '' OR option_type_id::text = $1 ORDER BY sort_order, value, id`, typeID)
	if err != nil {
		return nil, fmt.Errorf("list option values: %w", err)
	}
	defer rows.Close()
	out := []OptionValue{}
	for rows.Next() {
		var v OptionValue
		if err := rows.Scan(&v.ID, &v.OptionTypeID, &v.Value, &v.ImageURL, &v.SortOrder, &v.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	return out, rows.Err()
}

// ListOptionValues returns the values of one option type.
func (r *Repository) ListOptionValues(ctx context.Context, typeID string) ([]OptionValue, error) {
	var exists bool
	if err := r.db.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM option_types WHERE id=$1)`, typeID).Scan(&exists); err != nil {
		return nil, err
	}
	if !exists {
		return nil, ErrNotFound
	}
	return r.optionValues(ctx, typeID)
}

const optionValueColumns = `id::text, option_type_id::text, value, image_url, sort_order, created_at`

func scanOptionValue(row pgx.Row) (OptionValue, error) {
	var v OptionValue
	err := row.Scan(&v.ID, &v.OptionTypeID, &v.Value, &v.ImageURL, &v.SortOrder, &v.CreatedAt)
	return v, err
}

// CreateOptionValue adds a value to an option type.
func (r *Repository) CreateOptionValue(ctx context.Context, typeID string, in OptionValueInput) (OptionValue, error) {
	v, err := scanOptionValue(r.db.QueryRow(ctx, `INSERT INTO option_values (option_type_id, value, image_url, sort_order)
		VALUES ($1,$2,$3,$4) RETURNING `+optionValueColumns, typeID, in.Value, in.ImageURL, in.SortOrder))
	return v, notFoundOr(err)
}

// UpdateOptionValue replaces an option value.
func (r *Repository) UpdateOptionValue(ctx context.Context, id string, in OptionValueInput) (OptionValue, error) {
	v, err := scanOptionValue(r.db.QueryRow(ctx, `UPDATE option_values SET value=$2, image_url=$3, sort_order=$4
		WHERE id=$1 RETURNING `+optionValueColumns, id, in.Value, in.ImageURL, in.SortOrder))
	return v, notFoundOr(err)
}

// DeleteOptionValue removes a value that no variant uses.
func (r *Repository) DeleteOptionValue(ctx context.Context, id string) error {
	tag, err := r.db.Exec(ctx, `DELETE FROM option_values WHERE id=$1`, id)
	if pgCode(err) == codeForeignKeyViolation {
		return ErrInUse
	}
	if err != nil {
		return fmt.Errorf("delete option value: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}
