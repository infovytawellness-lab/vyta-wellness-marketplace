package category

import (
	"context"
	"slices"
	"strings"
	"sync"

	"github.com/google/uuid"
)

// Service holds category rules and caches the public menu tree.
type Service struct {
	repo *Repository

	mu   sync.RWMutex
	tree []*Node // nil means "not cached"
}

// NewService creates a category service.
func NewService(repo *Repository) *Service { return &Service{repo: repo} }

func (s *Service) invalidate() {
	s.mu.Lock()
	s.tree = nil
	s.mu.Unlock()
}

func isVisible(c Category) bool { return c.IsActive && c.ShowInMenu }

// Tree returns the public menu: active categories shown in the menu, nested. It is cached
// in memory until an admin changes a category.
func (s *Service) Tree(ctx context.Context) ([]*Node, error) {
	s.mu.RLock()
	cached := s.tree
	s.mu.RUnlock()
	if cached != nil {
		return cached, nil
	}
	all, err := s.repo.listAll(ctx)
	if err != nil {
		return nil, err
	}
	visible := make([]Category, 0, len(all))
	for _, c := range all {
		if isVisible(c) {
			visible = append(visible, c)
		}
	}
	tree := buildTree(visible)
	s.mu.Lock()
	s.tree = tree
	s.mu.Unlock()
	return tree, nil
}

// Detail returns a public category page. Inactive categories, or ones under an inactive
// parent, are reported as not found.
func (s *Service) Detail(ctx context.Context, path string) (Detail, error) {
	if !ValidPath(path) {
		return Detail{}, ErrNotFound
	}
	c, err := s.repo.byPath(ctx, path)
	if err != nil {
		return Detail{}, err
	}
	parts := strings.Split(path, "/")
	prefixes := make([]string, len(parts))
	for i := range parts {
		prefixes[i] = strings.Join(parts[:i+1], "/")
	}
	trail, err := s.repo.byPaths(ctx, prefixes)
	if err != nil {
		return Detail{}, err
	}
	crumbs := make([]Crumb, 0, len(trail))
	for _, t := range trail {
		if !t.IsActive {
			return Detail{}, ErrNotFound
		}
		crumbs = append(crumbs, Crumb{ID: t.ID, Slug: t.Slug, Path: t.Path, Name: t.Name})
	}
	kids, err := s.repo.children(ctx, c.ID)
	if err != nil {
		return Detail{}, err
	}
	children := []*Node{}
	for _, k := range kids {
		if k.IsActive {
			children = append(children, &Node{ID: k.ID, Slug: k.Slug, Path: k.Path, Name: k.Name, ImageURL: k.ImageURL, SortOrder: k.SortOrder, Children: []*Node{}})
		}
	}
	return Detail{Category: c, Breadcrumbs: crumbs, Children: children}, nil
}

// List returns every category (admin view), flat, sorted by path.
func (s *Service) List(ctx context.Context) ([]Category, error) {
	list, err := s.repo.listAll(ctx)
	if err != nil {
		return nil, err
	}
	sortByPath(list)
	return list, nil
}

// Get returns one category by id (admin view).
func (s *Service) Get(ctx context.Context, id string) (Category, error) {
	if _, err := uuid.Parse(id); err != nil {
		return Category{}, ErrNotFound
	}
	return s.repo.byID(ctx, s.repo.db, id)
}

// Create validates and stores a new category.
func (s *Service) Create(ctx context.Context, in Input) (Category, error) {
	in.normalize()
	if err := in.validate(); err != nil {
		return Category{}, err
	}
	c, err := s.repo.create(ctx, in)
	if err == nil {
		s.invalidate()
	}
	return c, err
}

// Update replaces a category; moving it also moves its sub-categories.
func (s *Service) Update(ctx context.Context, id string, in Input) (Category, error) {
	if _, err := uuid.Parse(id); err != nil {
		return Category{}, ErrNotFound
	}
	in.normalize()
	if err := in.validate(); err != nil {
		return Category{}, err
	}
	c, err := s.repo.update(ctx, id, in)
	if err == nil {
		s.invalidate()
	}
	return c, err
}

// Delete removes a category that has no sub-categories and no products.
func (s *Service) Delete(ctx context.Context, id string) error {
	if _, err := uuid.Parse(id); err != nil {
		return ErrNotFound
	}
	err := s.repo.delete(ctx, id)
	if err == nil {
		s.invalidate()
	}
	return err
}

// Reorder sets sort_order for several categories at once.
func (s *Service) Reorder(ctx context.Context, items []ReorderItem) error {
	if len(items) == 0 || len(items) > 500 {
		return &ValidationError{Fields: map[string]string{"items": "must contain between 1 and 500 entries"}}
	}
	seen := map[string]bool{}
	for i, it := range items {
		id, err := uuid.Parse(strings.TrimSpace(it.ID))
		if err != nil {
			return &ValidationError{Fields: map[string]string{"items": "every entry needs a valid category id"}}
		}
		if seen[id.String()] {
			return &ValidationError{Fields: map[string]string{"items": "each category may appear only once"}}
		}
		seen[id.String()] = true
		items[i].ID = id.String()
	}
	err := s.repo.reorder(ctx, items)
	if err == nil {
		s.invalidate()
	}
	return err
}

// sortByPath orders categories so each parent is directly followed by its sub-categories
// ("/" sorts before every other character).
func sortByPath(list []Category) {
	key := func(c Category) string { return strings.ReplaceAll(c.Path, "/", "\x00") }
	slices.SortStableFunc(list, func(a, b Category) int { return strings.Compare(key(a), key(b)) })
}
