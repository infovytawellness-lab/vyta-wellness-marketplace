// Package category manages the product category tree (the store menu).
package category

import (
	"errors"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
)

// Errors returned by the category service.
var (
	ErrNotFound = errors.New("category not found")
	ErrConflict = errors.New("a category with this slug already exists under the same parent")
	ErrInUse    = errors.New("category still has sub-categories or products")
)

// MaxDepth is the deepest level a category may sit at (1 = top level).
const MaxDepth = 4

// Category is one node of the tree as stored.
type Category struct {
	ID             string    `json:"id"`
	ParentID       *string   `json:"parent_id"`
	Slug           string    `json:"slug"`
	Path           string    `json:"path"`
	Name           string    `json:"name"`
	Description    string    `json:"description"`
	ImageURL       string    `json:"image_url"`
	SortOrder      int       `json:"sort_order"`
	IsActive       bool      `json:"is_active"`
	ShowInMenu     bool      `json:"show_in_menu"`
	SEOTitle       string    `json:"seo_title"`
	SEODescription string    `json:"seo_description"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

// Node is a category in the public menu tree.
type Node struct {
	ID        string  `json:"id"`
	Slug      string  `json:"slug"`
	Path      string  `json:"path"`
	Name      string  `json:"name"`
	ImageURL  string  `json:"image_url"`
	SortOrder int     `json:"sort_order"`
	Children  []*Node `json:"children"`
}

// Crumb is one step of a breadcrumb trail.
type Crumb struct {
	ID   string `json:"id"`
	Slug string `json:"slug"`
	Path string `json:"path"`
	Name string `json:"name"`
}

// Detail is a public category page: the category, the trail to it and its children.
type Detail struct {
	Category    Category `json:"category"`
	Breadcrumbs []Crumb  `json:"breadcrumbs"`
	Children    []*Node  `json:"children"`
}

// Input creates or replaces a category.
type Input struct {
	ParentID       *string `json:"parent_id"`
	Slug           string  `json:"slug"`
	Name           string  `json:"name"`
	Description    string  `json:"description"`
	ImageURL       string  `json:"image_url"`
	SortOrder      int     `json:"sort_order"`
	IsActive       *bool   `json:"is_active"`
	ShowInMenu     *bool   `json:"show_in_menu"`
	SEOTitle       string  `json:"seo_title"`
	SEODescription string  `json:"seo_description"`
}

// ReorderItem sets one category's position among its siblings.
type ReorderItem struct {
	ID        string `json:"id"`
	SortOrder int    `json:"sort_order"`
}

// ValidationError carries per-field messages.
type ValidationError struct {
	Fields map[string]string
}

func (e *ValidationError) Error() string { return "validation failed" }

var (
	slugPattern     = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)
	pathPattern     = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*(/[a-z0-9]+(-[a-z0-9]+)*)*$`)
	nonSlugChars    = regexp.MustCompile(`[^a-z0-9]+`)
	reservedSlugs   = map[string]bool{"products": true, "tree": true}
	reservedMessage = "is reserved; choose another slug"
)

// Slugify turns a name into a URL slug: "Energy & Endurance" -> "energy-endurance".
func Slugify(s string) string {
	return strings.Trim(nonSlugChars.ReplaceAllString(strings.ToLower(s), "-"), "-")
}

// ValidPath reports whether s looks like a category path such as "protein/whey-protein".
func ValidPath(s string) bool { return len(s) <= 500 && pathPattern.MatchString(s) }

func (in *Input) normalize() {
	in.Name = strings.TrimSpace(in.Name)
	in.Slug = strings.ToLower(strings.TrimSpace(in.Slug))
	if in.Slug == "" {
		in.Slug = Slugify(in.Name)
	}
	in.Description = strings.TrimSpace(in.Description)
	in.ImageURL = strings.TrimSpace(in.ImageURL)
	in.SEOTitle = strings.TrimSpace(in.SEOTitle)
	in.SEODescription = strings.TrimSpace(in.SEODescription)
	if in.ParentID != nil {
		if p := strings.TrimSpace(*in.ParentID); p == "" {
			in.ParentID = nil
		} else {
			in.ParentID = &p
		}
	}
}

func (in Input) validate() error {
	f := map[string]string{}
	switch {
	case in.Name == "":
		f["name"] = "is required"
	case utf8.RuneCountInString(in.Name) > 120:
		f["name"] = "must be at most 120 characters"
	}
	switch {
	case in.Slug == "":
		f["slug"] = "is required (or give a name with letters or digits)"
	case len(in.Slug) > 100 || !slugPattern.MatchString(in.Slug):
		f["slug"] = "must be lowercase letters, digits and single hyphens, at most 100 characters"
	case reservedSlugs[in.Slug]:
		f["slug"] = reservedMessage
	}
	if in.ParentID != nil {
		if _, err := uuid.Parse(*in.ParentID); err != nil {
			f["parent_id"] = "must be a category id"
		}
	}
	if utf8.RuneCountInString(in.Description) > 5000 {
		f["description"] = "must be at most 5000 characters"
	}
	if len(in.ImageURL) > 1000 {
		f["image_url"] = "must be at most 1000 characters"
	}
	if utf8.RuneCountInString(in.SEOTitle) > 200 {
		f["seo_title"] = "must be at most 200 characters"
	}
	if utf8.RuneCountInString(in.SEODescription) > 500 {
		f["seo_description"] = "must be at most 500 characters"
	}
	if len(f) > 0 {
		return &ValidationError{Fields: f}
	}
	return nil
}

func boolOr(p *bool, fallback bool) bool {
	if p == nil {
		return fallback
	}
	return *p
}

// buildTree nests categories by parent. Categories whose parent is not in the list are
// dropped (for example a visible child of a hidden parent). Input order is kept, so pass
// the list sorted by sort_order.
func buildTree(list []Category) []*Node {
	nodes := make(map[string]*Node, len(list))
	for _, c := range list {
		nodes[c.ID] = &Node{ID: c.ID, Slug: c.Slug, Path: c.Path, Name: c.Name, ImageURL: c.ImageURL, SortOrder: c.SortOrder, Children: []*Node{}}
	}
	roots := []*Node{}
	for _, c := range list {
		n := nodes[c.ID]
		if c.ParentID == nil {
			roots = append(roots, n)
		} else if parent, ok := nodes[*c.ParentID]; ok {
			parent.Children = append(parent.Children, n)
		}
	}
	return roots
}
