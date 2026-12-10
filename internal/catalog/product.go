// Package catalog manages products, their variants (size/flavor), brands, tags, options
// and product images.
package catalog

import (
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
)

// Errors returned by the catalog service.
var (
	ErrNotFound = errors.New("not found")
	ErrConflict = errors.New("already exists")
	ErrInUse    = errors.New("still in use")
	// ErrStorageUnavailable means image storage (R2) is not configured.
	ErrStorageUnavailable = errors.New("image storage is not configured")
)

// Product statuses.
const (
	StatusDraft    = "draft"
	StatusActive   = "active"
	StatusArchived = "archived"
)

// Tag types.
var TagTypes = []string{"dietary", "concept", "certification", "ingredient", "opportunity"}

// BrandRef is the short form of a brand embedded in products.
type BrandRef struct {
	ID   string `json:"id"`
	Slug string `json:"slug"`
	Name string `json:"name"`
}

// CategoryRef is the short form of a category embedded in products.
type CategoryRef struct {
	ID   string `json:"id"`
	Slug string `json:"slug"`
	Path string `json:"path"`
	Name string `json:"name"`
}

// TagRef is the short form of a tag embedded in products.
type TagRef struct {
	ID   string `json:"id"`
	Slug string `json:"slug"`
	Name string `json:"name"`
	Type string `json:"type"`
}

// Media is a product image or video.
type Media struct {
	ID        string    `json:"id"`
	VariantID *string   `json:"variant_id"`
	URL       string    `json:"url"`
	ObjectKey string    `json:"object_key,omitempty"`
	AltText   string    `json:"alt_text"`
	Type      string    `json:"type"`
	SortOrder int       `json:"sort_order"`
	CreatedAt time.Time `json:"created_at"`
}

// VariantOption is one option value (e.g. Flavor = Banoffee Pie) of a variant.
type VariantOption struct {
	Type     string `json:"type"`
	TypeName string `json:"type_name"`
	ValueID  string `json:"value_id"`
	Value    string `json:"value"`
	ImageURL string `json:"image_url"`
}

// Variant is one sellable version of a product (e.g. 907 g, Banoffee Pie).
type Variant struct {
	ID                   string          `json:"id"`
	ProductID            string          `json:"product_id"`
	SKU                  string          `json:"sku"`
	Barcode              string          `json:"barcode"`
	PriceCents           int64           `json:"price_cents"`
	CompareAtPriceCents  *int64          `json:"compare_at_price_cents"`
	DiscountPercent      int             `json:"discount_percent"`
	Currency             string          `json:"currency"`
	Stock                *int            `json:"stock,omitempty"`               // admin responses only
	Reserved             *int            `json:"reserved,omitempty"`            // admin responses only
	LowStockThreshold    *int            `json:"low_stock_threshold,omitempty"` // admin responses only
	InStock              bool            `json:"in_stock"`
	BatchCode            *string         `json:"batch_code"`  // batch customers receive next (earliest best-before)
	BestBefore           *string         `json:"best_before"` // YYYY-MM-DD
	NetWeightG           *int            `json:"net_weight_g"`
	ServingSizeText      string          `json:"serving_size_text"`
	ServingSizeG         *int            `json:"serving_size_g"`
	ServingsPerContainer *int            `json:"servings_per_container"`
	RewardPoints         int             `json:"reward_points"`
	IsDefault            bool            `json:"is_default"`
	IsActive             bool            `json:"is_active"`
	SortOrder            int             `json:"sort_order"`
	Options              []VariantOption `json:"options"`
	CreatedAt            time.Time       `json:"created_at"`
	UpdatedAt            time.Time       `json:"updated_at"`
}

// OptionChoice is one selectable value in a product's option list.
type OptionChoice struct {
	ID       string `json:"id"`
	Value    string `json:"value"`
	ImageURL string `json:"image_url"`
}

// ProductOption lists the values a product is sold in for one option type, e.g. all its flavors.
type ProductOption struct {
	Type   string         `json:"type"`
	Name   string         `json:"name"`
	Values []OptionChoice `json:"values"`
}

// Product is the full product page.
type Product struct {
	ID                      string          `json:"id"`
	Slug                    string          `json:"slug"`
	Name                    string          `json:"name"`
	ShortDescription        string          `json:"short_description"`
	Description             string          `json:"description"`
	Status                  string          `json:"status"`
	IsFeatured              bool            `json:"is_featured"`
	Brand                   *BrandRef       `json:"brand"`
	IngredientsText         string          `json:"ingredients_text"`
	AllergenWarning         string          `json:"allergen_warning"`
	UsageInstructions       string          `json:"usage_instructions"`
	RecommendedDailyPortion string          `json:"recommended_daily_portion"`
	Warnings                string          `json:"warnings"`
	LegalNotice             string          `json:"legal_notice"`
	SEOTitle                string          `json:"seo_title"`
	SEODescription          string          `json:"seo_description"`
	PublishedAt             *time.Time      `json:"published_at"`
	CreatedAt               time.Time       `json:"created_at"`
	UpdatedAt               time.Time       `json:"updated_at"`
	DefaultVariantID        *string         `json:"default_variant_id"`
	InStock                 bool            `json:"in_stock"`
	RatingAvg               float64         `json:"rating_avg"`
	ReviewCount             int             `json:"review_count"`
	IsFavorite              *bool           `json:"is_favorite,omitempty"` // only for signed-in requests
	Highlights              []Highlight     `json:"highlights"`
	Content                 json.RawMessage `json:"content"`
	Categories              []CategoryRef   `json:"categories"`
	Tags                    []TagRef        `json:"tags"`
	Media                   []Media         `json:"media"`
	Options                 []ProductOption `json:"options"`
	Variants                []Variant       `json:"variants"`
}

// ProductSummary is a product card in listings. Price fields come from the product's
// display variant: its default variant, or else its cheapest active variant.
type ProductSummary struct {
	ID                  string     `json:"id"`
	Slug                string     `json:"slug"`
	Name                string     `json:"name"`
	ShortDescription    string     `json:"short_description"`
	Status              string     `json:"status"`
	IsFeatured          bool       `json:"is_featured"`
	Brand               *BrandRef  `json:"brand"`
	ImageURL            *string    `json:"image_url"`
	DefaultVariantID    *string    `json:"default_variant_id"`
	PriceCents          *int64     `json:"price_cents"`
	CompareAtPriceCents *int64     `json:"compare_at_price_cents"`
	DiscountPercent     int        `json:"discount_percent"`
	Currency            *string    `json:"currency"`
	RewardPoints        int        `json:"reward_points"`
	InStock             bool       `json:"in_stock"`
	RatingAvg           float64    `json:"rating_avg"`
	ReviewCount         int        `json:"review_count"`
	PublishedAt         *time.Time `json:"published_at"`
	CreatedAt           time.Time  `json:"created_at"`
}

// DiscountPercent returns the whole-percent saving of price against compareAt, or 0 when
// there is no saving. 57.44 -> 40.21 gives 30.
func DiscountPercent(price int64, compareAt *int64) int {
	if compareAt == nil || *compareAt <= price || *compareAt <= 0 {
		return 0
	}
	saving := *compareAt - price
	return int((saving*100 + *compareAt/2) / *compareAt)
}

// ValidationError carries per-field messages.
type ValidationError struct {
	Fields map[string]string
}

func (e *ValidationError) Error() string { return "validation failed" }

func fieldError(field, msg string) error {
	return &ValidationError{Fields: map[string]string{field: msg}}
}

var (
	slugPattern  = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)
	nonSlugChars = regexp.MustCompile(`[^a-z0-9]+`)
	codePattern  = regexp.MustCompile(`^[a-z][a-z0-9_]{0,31}$`)
	// Product slugs share the /products/{slug} route with these fixed paths.
	reservedProductSlugs = map[string]bool{"facets": true}
)

// Slugify converts a name into a URL-friendly slug, e.g. "Vitamin C 500mg" -> "vitamin-c-500mg".
func Slugify(s string) string {
	s = nonSlugChars.ReplaceAllString(strings.ToLower(s), "-")
	return strings.Trim(s, "-")
}

func checkLen(f map[string]string, field, value string, max int) {
	if utf8.RuneCountInString(value) > max {
		f[field] = fmt.Sprintf("must be at most %d characters", max)
	}
}

func checkSlug(f map[string]string, field, slug string) {
	if slug == "" {
		f[field] = "is required (or give a name with letters or digits)"
	} else if len(slug) > 200 || !slugPattern.MatchString(slug) {
		f[field] = "must be lowercase letters, digits and single hyphens, at most 200 characters"
	}
}

// normalizeID trims and canonicalises a UUID string; ok is false when it is not a UUID.
func normalizeID(s string) (string, bool) {
	id, err := uuid.Parse(strings.TrimSpace(s))
	if err != nil {
		return "", false
	}
	return id.String(), true
}

// ProductInput creates or replaces a product's own fields. Variants, categories, tags and
// media are managed with their own endpoints.
type ProductInput struct {
	Name                    string  `json:"name"`
	Slug                    string  `json:"slug"`
	ShortDescription        string  `json:"short_description"`
	Description             string  `json:"description"`
	BrandID                 *string `json:"brand_id"`
	IsFeatured              bool    `json:"is_featured"`
	IngredientsText         string  `json:"ingredients_text"`
	AllergenWarning         string  `json:"allergen_warning"`
	UsageInstructions       string  `json:"usage_instructions"`
	RecommendedDailyPortion string  `json:"recommended_daily_portion"`
	Warnings                string  `json:"warnings"`
	LegalNotice             string  `json:"legal_notice"`
	SEOTitle                string  `json:"seo_title"`
	SEODescription          string  `json:"seo_description"`
}

// Normalize trims fields and derives the slug from the name when it is empty.
func (in *ProductInput) Normalize() {
	for _, p := range []*string{&in.Name, &in.ShortDescription, &in.Description, &in.IngredientsText,
		&in.AllergenWarning, &in.UsageInstructions, &in.RecommendedDailyPortion, &in.Warnings,
		&in.LegalNotice, &in.SEOTitle, &in.SEODescription} {
		*p = strings.TrimSpace(*p)
	}
	in.Slug = strings.ToLower(strings.TrimSpace(in.Slug))
	if in.Slug == "" {
		in.Slug = Slugify(in.Name)
	}
	if in.BrandID != nil {
		if strings.TrimSpace(*in.BrandID) == "" {
			in.BrandID = nil
		} else if id, ok := normalizeID(*in.BrandID); ok {
			in.BrandID = &id
		}
	}
}

// Validate checks the input and returns a *ValidationError if any field is invalid.
func (in ProductInput) Validate() error {
	f := map[string]string{}
	if in.Name == "" {
		f["name"] = "is required"
	}
	checkLen(f, "name", in.Name, 200)
	checkSlug(f, "slug", in.Slug)
	if reservedProductSlugs[in.Slug] {
		f["slug"] = "is reserved; choose another slug"
	}
	if in.BrandID != nil {
		if _, ok := normalizeID(*in.BrandID); !ok {
			f["brand_id"] = "must be a brand id"
		}
	}
	checkLen(f, "short_description", in.ShortDescription, 500)
	checkLen(f, "description", in.Description, 20000)
	for field, v := range map[string]string{
		"ingredients_text": in.IngredientsText, "allergen_warning": in.AllergenWarning,
		"usage_instructions": in.UsageInstructions, "recommended_daily_portion": in.RecommendedDailyPortion,
		"warnings": in.Warnings, "legal_notice": in.LegalNotice,
	} {
		checkLen(f, field, v, 5000)
	}
	checkLen(f, "seo_title", in.SEOTitle, 200)
	checkLen(f, "seo_description", in.SEODescription, 500)
	if len(f) > 0 {
		return &ValidationError{Fields: f}
	}
	return nil
}

// VariantInput creates or replaces a variant.
type VariantInput struct {
	SKU                 string `json:"sku"`
	Barcode             string `json:"barcode"`
	PriceCents          int64  `json:"price_cents"`
	CompareAtPriceCents *int64 `json:"compare_at_price_cents"`
	// Stock sets the stock level; the change is recorded in the stock ledger. Leave it out
	// on updates to keep the current stock (use the inventory routes for day-to-day changes).
	Stock                *int     `json:"stock"`
	LowStockThreshold    *int     `json:"low_stock_threshold"`
	NetWeightG           *int     `json:"net_weight_g"`
	ServingSizeText      string   `json:"serving_size_text"`
	ServingSizeG         *int     `json:"serving_size_g"`
	ServingsPerContainer *int     `json:"servings_per_container"`
	RewardPoints         int      `json:"reward_points"`
	IsDefault            bool     `json:"is_default"`
	IsActive             *bool    `json:"is_active"`
	SortOrder            int      `json:"sort_order"`
	OptionValueIDs       []string `json:"option_value_ids"`
}

// Normalize trims fields, upper-cases the SKU and canonicalises option value ids.
func (in *VariantInput) Normalize() {
	in.SKU = strings.ToUpper(strings.TrimSpace(in.SKU))
	in.Barcode = strings.TrimSpace(in.Barcode)
	in.ServingSizeText = strings.TrimSpace(in.ServingSizeText)
	for i, v := range in.OptionValueIDs {
		if id, ok := normalizeID(v); ok {
			in.OptionValueIDs[i] = id
		}
	}
}

// Validate checks the input and returns a *ValidationError if any field is invalid.
func (in VariantInput) Validate() error {
	f := map[string]string{}
	switch {
	case in.SKU == "":
		f["sku"] = "is required"
	case utf8.RuneCountInString(in.SKU) > 64:
		f["sku"] = "must be at most 64 characters"
	}
	checkLen(f, "barcode", in.Barcode, 64)
	if in.PriceCents < 0 {
		f["price_cents"] = "must be zero or greater"
	}
	if in.CompareAtPriceCents != nil && *in.CompareAtPriceCents <= in.PriceCents {
		f["compare_at_price_cents"] = "must be greater than price_cents (it is the old, crossed-out price)"
	}
	if in.Stock != nil && *in.Stock < 0 {
		f["stock"] = "must be zero or greater"
	}
	if in.LowStockThreshold != nil && (*in.LowStockThreshold < 0 || *in.LowStockThreshold > 100000) {
		f["low_stock_threshold"] = "must be between 0 and 100000"
	}
	for field, v := range map[string]*int{"net_weight_g": in.NetWeightG, "serving_size_g": in.ServingSizeG, "servings_per_container": in.ServingsPerContainer} {
		if v != nil && *v <= 0 {
			f[field] = "must be greater than zero when set"
		}
	}
	checkLen(f, "serving_size_text", in.ServingSizeText, 100)
	if in.RewardPoints < 0 {
		f["reward_points"] = "must be zero or greater"
	}
	if len(in.OptionValueIDs) > 5 {
		f["option_value_ids"] = "can contain at most 5 values"
	}
	seen := map[string]bool{}
	for _, id := range in.OptionValueIDs {
		if _, ok := normalizeID(id); !ok {
			f["option_value_ids"] = "must contain option value ids"
			break
		}
		if seen[id] {
			f["option_value_ids"] = "must not repeat a value"
			break
		}
		seen[id] = true
	}
	if len(f) > 0 {
		return &ValidationError{Fields: f}
	}
	return nil
}

// MediaInput attaches an object already in the bucket to a product.
type MediaInput struct {
	ObjectKey string  `json:"object_key"`
	AltText   string  `json:"alt_text"`
	VariantID *string `json:"variant_id"`
	SortOrder *int    `json:"sort_order"`
}

// Image upload limits.
const MaxImageBytes = 5 << 20

// AllowedImageTypes maps accepted image content types to file extensions.
var AllowedImageTypes = map[string]string{"image/jpeg": "jpg", "image/png": "png", "image/webp": "webp"}

func (in *MediaInput) normalize() {
	in.ObjectKey = strings.TrimSpace(in.ObjectKey)
	in.AltText = strings.TrimSpace(in.AltText)
	if in.VariantID != nil {
		if strings.TrimSpace(*in.VariantID) == "" {
			in.VariantID = nil
		} else if id, ok := normalizeID(*in.VariantID); ok {
			in.VariantID = &id
		}
	}
}

func (in MediaInput) validate() error {
	f := map[string]string{}
	if in.ObjectKey == "" || len(in.ObjectKey) > 1024 || strings.HasPrefix(in.ObjectKey, "/") || strings.Contains(in.ObjectKey, "..") {
		f["object_key"] = "must be the key of an uploaded object"
	}
	checkLen(f, "alt_text", in.AltText, 300)
	if in.VariantID != nil {
		if _, ok := normalizeID(*in.VariantID); !ok {
			f["variant_id"] = "must be a variant id"
		}
	}
	if len(f) > 0 {
		return &ValidationError{Fields: f}
	}
	return nil
}
