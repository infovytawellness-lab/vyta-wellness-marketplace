package catalog

import (
	"context"

	"github.com/google/uuid"
)

// Pagination limits.
const (
	DefaultLimit = 20
	MaxLimit     = 100
)

// Service holds the catalog business logic.
type Service struct {
	repo Repository
}

// NewService creates a catalog service.
func NewService(repo Repository) *Service { return &Service{repo: repo} }

// Normalize applies the default limit and clamps limit/offset to allowed ranges.
func (p ListParams) Normalize() ListParams {
	if p.Limit <= 0 {
		p.Limit = DefaultLimit
	}
	p.Limit = min(p.Limit, MaxLimit)
	p.Offset = max(p.Offset, 0)
	return p
}

// List returns a page of active products and the total count.
func (s *Service) List(ctx context.Context, p ListParams) ([]Product, int, error) {
	return s.repo.List(ctx, p.Normalize())
}

// Get returns a product by ID, or ErrNotFound if the ID is malformed or unknown.
func (s *Service) Get(ctx context.Context, id string) (Product, error) {
	if _, err := uuid.Parse(id); err != nil {
		return Product{}, ErrNotFound
	}
	return s.repo.GetByID(ctx, id)
}

// Create validates the input and stores a new product.
func (s *Service) Create(ctx context.Context, in CreateProductInput) (Product, error) {
	in.Normalize()
	if err := in.Validate(); err != nil {
		return Product{}, err
	}
	return s.repo.Create(ctx, in, Slugify(in.Name))
}
