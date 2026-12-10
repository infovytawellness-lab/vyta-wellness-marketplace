// Package review lets customers rate products (stars, title, text and sub-scores for
// flavor, texture, appearance and dissolution). Reviews wait for moderation; only approved
// reviews are public and count towards a product's rating summary.
package review

import (
	"errors"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
)

// Errors returned by the review package.
var (
	ErrNotFound  = errors.New("not found")
	ErrConflict  = errors.New("already reviewed")
	ErrForbidden = errors.New("not your review")
)

// Review statuses.
const (
	StatusPending  = "pending"
	StatusApproved = "approved"
	StatusRejected = "rejected"
)

// Criteria are the sub-scores a review can give.
var Criteria = []string{"flavor", "texture", "appearance", "dissolution"}

// ValidationError carries per-field messages.
type ValidationError struct{ Fields map[string]string }

func (e *ValidationError) Error() string { return "validation failed" }

// Review is one customer review. Status, account and product details are filled in only
// for the author and for moderators.
type Review struct {
	ID                 string         `json:"id"`
	ProductID          string         `json:"product_id"`
	ProductSlug        string         `json:"product_slug,omitempty"`
	ProductName        string         `json:"product_name,omitempty"`
	VariantID          *string        `json:"variant_id"`
	VariantLabel       string         `json:"variant_label"` // e.g. "907 g, Banoffee Pie"
	Author             string         `json:"author"`        // e.g. "Silvia V."
	AccountID          string         `json:"account_id,omitempty"`
	Rating             int            `json:"rating"`
	Title              string         `json:"title"`
	Body               string         `json:"body"`
	Language           string         `json:"language"`
	Scores             map[string]int `json:"scores"`
	Status             string         `json:"status,omitempty"`
	IsVerifiedPurchase bool           `json:"is_verified_purchase"`
	HelpfulCount       int            `json:"helpful_count"`
	CreatedAt          time.Time      `json:"created_at"`
	UpdatedAt          time.Time      `json:"updated_at"`
}

// Summary is a product's rating overview from its approved reviews.
type Summary struct {
	ProductID string  `json:"product_id"`
	Average   float64 `json:"average"`
	Count     int     `json:"count"`
	// Distribution counts reviews per star, keys "1" to "5".
	Distribution map[string]int `json:"distribution"`
	// Scores holds the average sub-score per criterion, or null when none was given.
	Scores map[string]*float64 `json:"scores"`
}

// Input creates or replaces a review.
type Input struct {
	Rating    int            `json:"rating"`
	Title     string         `json:"title"`
	Body      string         `json:"body"`
	Language  string         `json:"language"`
	VariantID *string        `json:"variant_id"`
	Scores    map[string]int `json:"scores"`
}

var languagePattern = regexp.MustCompile(`^[a-z]{2}$`)

// normalize trims the input and returns a *ValidationError for invalid fields.
func (in *Input) normalize() error {
	in.Title, in.Body = strings.TrimSpace(in.Title), strings.TrimSpace(in.Body)
	in.Language = strings.ToLower(strings.TrimSpace(in.Language))
	if in.Language == "" {
		in.Language = "en"
	}
	f := map[string]string{}
	if in.Rating < 1 || in.Rating > 5 {
		f["rating"] = "must be a whole number from 1 to 5"
	}
	if utf8.RuneCountInString(in.Title) > 150 {
		f["title"] = "must be at most 150 characters"
	}
	if utf8.RuneCountInString(in.Body) > 5000 {
		f["body"] = "must be at most 5000 characters"
	}
	if !languagePattern.MatchString(in.Language) {
		f["language"] = "must be a two-letter language code such as en"
	}
	if in.VariantID != nil {
		if strings.TrimSpace(*in.VariantID) == "" {
			in.VariantID = nil
		} else if id, err := uuid.Parse(strings.TrimSpace(*in.VariantID)); err != nil {
			f["variant_id"] = "must be a variant id"
		} else {
			s := id.String()
			in.VariantID = &s
		}
	}
	for k, v := range in.Scores {
		if !slices.Contains(Criteria, k) {
			f["scores"] = "can only rate " + strings.Join(Criteria, ", ")
		} else if v < 1 || v > 5 {
			f["scores."+k] = "must be a whole number from 1 to 5"
		}
	}
	if len(f) > 0 {
		return &ValidationError{Fields: f}
	}
	return nil
}

// ListFilter selects public reviews of a product.
type ListFilter struct {
	Rating int    // 1-5; 0 means every rating
	Sort   string // newest, helpful, rating_desc, rating_asc
	Limit  int
	Offset int
}

// Sort orders of the public review list.
var sortOrders = map[string]string{
	"newest":      `r.created_at DESC, r.id`,
	"helpful":     `r.helpful_count DESC, r.created_at DESC, r.id`,
	"rating_desc": `r.rating DESC, r.created_at DESC, r.id`,
	"rating_asc":  `r.rating ASC, r.created_at DESC, r.id`,
}

func sortNames() string {
	names := make([]string, 0, len(sortOrders))
	for k := range sortOrders {
		names = append(names, k)
	}
	slices.Sort(names)
	return strings.Join(names, ", ")
}

func normalizeID(s string) (string, bool) {
	id, err := uuid.Parse(strings.TrimSpace(s))
	if err != nil {
		return "", false
	}
	return id.String(), true
}

func fieldError(field, msg string) error {
	return &ValidationError{Fields: map[string]string{field: msg}}
}
