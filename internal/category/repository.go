package category

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Repository stores categories in PostgreSQL.
type Repository struct{ db *pgxpool.Pool }

// NewRepository creates a category repository.
func NewRepository(db *pgxpool.Pool) *Repository { return &Repository{db: db} }

const columns = `id::text, parent_id::text, slug, path, name, description, image_url, sort_order,
	is_active, show_in_menu, seo_title, seo_description, created_at, updated_at`

func scan(row pgx.Row) (Category, error) {
	var c Category
	err := row.Scan(&c.ID, &c.ParentID, &c.Slug, &c.Path, &c.Name, &c.Description, &c.ImageURL, &c.SortOrder,
		&c.IsActive, &c.ShowInMenu, &c.SEOTitle, &c.SEODescription, &c.CreatedAt, &c.UpdatedAt)
	return c, err
}

func collect(rows pgx.Rows, err error) ([]Category, error) {
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Category{}
	for rows.Next() {
		c, err := scan(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

type querier interface {
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

func isUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505"
}

func isForeignKeyViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23503"
}

// listAll returns every category, ordered so parents come before their children's siblings
// are sorted by sort_order.
func (r *Repository) listAll(ctx context.Context) ([]Category, error) {
	list, err := collect(r.db.Query(ctx, `SELECT `+columns+` FROM categories ORDER BY sort_order, name, id`))
	if err != nil {
		return nil, fmt.Errorf("list categories: %w", err)
	}
	return list, nil
}

func (r *Repository) byID(ctx context.Context, q querier, id string) (Category, error) {
	c, err := scan(q.QueryRow(ctx, `SELECT `+columns+` FROM categories WHERE id = $1`, id))
	if errors.Is(err, pgx.ErrNoRows) {
		return Category{}, ErrNotFound
	}
	return c, err
}

func (r *Repository) byPath(ctx context.Context, path string) (Category, error) {
	c, err := scan(r.db.QueryRow(ctx, `SELECT `+columns+` FROM categories WHERE path = $1`, path))
	if errors.Is(err, pgx.ErrNoRows) {
		return Category{}, ErrNotFound
	}
	return c, err
}

// byPaths returns the categories with the given paths, shortest path first.
func (r *Repository) byPaths(ctx context.Context, paths []string) ([]Category, error) {
	return collect(r.db.Query(ctx, `SELECT `+columns+` FROM categories WHERE path = ANY($1) ORDER BY length(path)`, paths))
}

func (r *Repository) children(ctx context.Context, parentID string) ([]Category, error) {
	return collect(r.db.Query(ctx, `SELECT `+columns+` FROM categories WHERE parent_id = $1 ORDER BY sort_order, name, id`, parentID))
}

func (r *Repository) create(ctx context.Context, in Input) (Category, error) {
	var c Category
	err := pgx.BeginFunc(ctx, r.db, func(tx pgx.Tx) error {
		path := in.Slug
		if in.ParentID != nil {
			parent, err := r.byID(ctx, tx, *in.ParentID)
			if errors.Is(err, ErrNotFound) {
				return &ValidationError{Fields: map[string]string{"parent_id": "does not exist"}}
			}
			if err != nil {
				return err
			}
			if strings.Count(parent.Path, "/")+2 > MaxDepth {
				return &ValidationError{Fields: map[string]string{"parent_id": fmt.Sprintf("categories can be at most %d levels deep", MaxDepth)}}
			}
			path = parent.Path + "/" + in.Slug
		}
		var err error
		c, err = scan(tx.QueryRow(ctx, `INSERT INTO categories
			(parent_id, slug, path, name, description, image_url, sort_order, is_active, show_in_menu, seo_title, seo_description)
			VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11) RETURNING `+columns,
			in.ParentID, in.Slug, path, in.Name, in.Description, in.ImageURL, in.SortOrder,
			boolOr(in.IsActive, true), boolOr(in.ShowInMenu, true), in.SEOTitle, in.SEODescription))
		return err
	})
	return c, translate(err)
}

// update replaces a category. When its slug or parent changes, the paths of the category
// and all of its descendants are rewritten in the same transaction.
func (r *Repository) update(ctx context.Context, id string, in Input) (Category, error) {
	var c Category
	err := pgx.BeginFunc(ctx, r.db, func(tx pgx.Tx) error {
		current, err := scan(tx.QueryRow(ctx, `SELECT `+columns+` FROM categories WHERE id = $1 FOR UPDATE`, id))
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		}
		if err != nil {
			return err
		}
		newPath := in.Slug
		if in.ParentID != nil {
			parent, err := r.byID(ctx, tx, *in.ParentID)
			if errors.Is(err, ErrNotFound) {
				return &ValidationError{Fields: map[string]string{"parent_id": "does not exist"}}
			}
			if err != nil {
				return err
			}
			if parent.ID == current.ID || strings.HasPrefix(parent.Path+"/", current.Path+"/") {
				return &ValidationError{Fields: map[string]string{"parent_id": "cannot be the category itself or one of its sub-categories"}}
			}
			newPath = parent.Path + "/" + in.Slug
		}
		if newPath != current.Path {
			var deepest int
			if err := tx.QueryRow(ctx, `SELECT COALESCE(max(length(path) - length(replace(path, '/', ''))), 0)
				FROM categories WHERE path = $1 OR path LIKE $1 || '/%'`, current.Path).Scan(&deepest); err != nil {
				return err
			}
			oldDepth := strings.Count(current.Path, "/")
			if strings.Count(newPath, "/")+(deepest-oldDepth)+1 > MaxDepth {
				return &ValidationError{Fields: map[string]string{"parent_id": fmt.Sprintf("categories can be at most %d levels deep", MaxDepth)}}
			}
			if _, err := tx.Exec(ctx, `UPDATE categories
				SET path = $2 || substr(path, length($1) + 1), updated_at = now()
				WHERE path = $1 OR path LIKE $1 || '/%'`, current.Path, newPath); err != nil {
				return err
			}
		}
		c, err = scan(tx.QueryRow(ctx, `UPDATE categories SET parent_id=$2, slug=$3, name=$4, description=$5,
			image_url=$6, sort_order=$7, is_active=$8, show_in_menu=$9, seo_title=$10, seo_description=$11, updated_at=now()
			WHERE id=$1 RETURNING `+columns,
			id, in.ParentID, in.Slug, in.Name, in.Description, in.ImageURL, in.SortOrder,
			boolOr(in.IsActive, current.IsActive), boolOr(in.ShowInMenu, current.ShowInMenu), in.SEOTitle, in.SEODescription))
		return err
	})
	return c, translate(err)
}

func (r *Repository) delete(ctx context.Context, id string) error {
	tag, err := r.db.Exec(ctx, `DELETE FROM categories WHERE id = $1`, id)
	if isForeignKeyViolation(err) {
		return ErrInUse
	}
	if err != nil {
		return fmt.Errorf("delete category: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *Repository) reorder(ctx context.Context, items []ReorderItem) error {
	return pgx.BeginFunc(ctx, r.db, func(tx pgx.Tx) error {
		for _, it := range items {
			tag, err := tx.Exec(ctx, `UPDATE categories SET sort_order=$2, updated_at=now() WHERE id=$1`, it.ID, it.SortOrder)
			if err != nil {
				return err
			}
			if tag.RowsAffected() == 0 {
				return &ValidationError{Fields: map[string]string{"items": "unknown category id " + it.ID}}
			}
		}
		return nil
	})
}

func translate(err error) error {
	switch {
	case err == nil:
		return nil
	case isUniqueViolation(err):
		return ErrConflict
	default:
		return err
	}
}
