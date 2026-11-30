// Package catalog manages the product catalog of the marketplace.
package catalog

import (
	"errors"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"
)

// Errors returned by the catalog service and repository.
var (
	ErrNotFound = errors.New("product not found")
	ErrConflict = errors.New("product with this SKU or slug already exists")
)

// Product is a sellable wellness product.
type Product struct {
	ID          string    `json:"id"`
	SKU         string    `json:"sku"`
	Slug        string    `json:"slug"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	PriceCents  int64     `json:"price_cents"`
	Currency    string    `json:"currency"`
	Stock       int       `json:"stock"`
	IsActive    bool      `json:"is_active"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// CreateProductInput is the payload for creating a product.
type CreateProductInput struct {
	SKU         string `json:"sku"`
	Name        string `json:"name"`
	Description string `json:"description"`
	PriceCents  int64  `json:"price_cents"`
	Currency    string `json:"currency"`
	Stock       int    `json:"stock"`
}

// ValidationError carries per-field validation messages.
type ValidationError struct {
	Fields map[string]string
}

func (e *ValidationError) Error() string { return "validation failed" }

var currencyRe = regexp.MustCompile(`^[A-Z]{3}$`)

// Normalize trims whitespace and applies defaults.
func (in *CreateProductInput) Normalize() {
	in.SKU = strings.ToUpper(strings.TrimSpace(in.SKU))
	in.Name = strings.TrimSpace(in.Name)
	in.Description = strings.TrimSpace(in.Description)
	in.Currency = strings.ToUpper(strings.TrimSpace(in.Currency))
	if in.Currency == "" {
		in.Currency = "USD"
	}
}

// Validate checks the input and returns a *ValidationError if any field is invalid.
func (in CreateProductInput) Validate() error {
	f := map[string]string{}
	if in.SKU == "" {
		f["sku"] = "is required"
	} else if utf8.RuneCountInString(in.SKU) > 64 {
		f["sku"] = "must be at most 64 characters"
	}
	if in.Name == "" {
		f["name"] = "is required"
	} else if utf8.RuneCountInString(in.Name) > 200 {
		f["name"] = "must be at most 200 characters"
	} else if Slugify(in.Name) == "" {
		f["name"] = "must contain at least one letter or digit"
	}
	if utf8.RuneCountInString(in.Description) > 5000 {
		f["description"] = "must be at most 5000 characters"
	}
	if in.PriceCents < 0 {
		f["price_cents"] = "must be zero or greater"
	}
	if !currencyRe.MatchString(in.Currency) {
		f["currency"] = "must be a 3-letter ISO 4217 code"
	}
	if in.Stock < 0 {
		f["stock"] = "must be zero or greater"
	}
	if len(f) > 0 {
		return &ValidationError{Fields: f}
	}
	return nil
}

var nonSlugChars = regexp.MustCompile(`[^a-z0-9]+`)

// Slugify converts a name into a URL-friendly slug, e.g. "Vitamin C 500mg" -> "vitamin-c-500mg".
func Slugify(s string) string {
	s = nonSlugChars.ReplaceAllString(strings.ToLower(s), "-")
	return strings.Trim(s, "-")
}
