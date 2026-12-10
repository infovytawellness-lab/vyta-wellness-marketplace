package review

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Repository stores reviews in PostgreSQL.
type Repository struct{ db *pgxpool.Pool }

// NewRepository creates a review repository.
func NewRepository(db *pgxpool.Pool) *Repository { return &Repository{db: db} }

type querier interface {
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
}

// reviewColumns reads a review joined with its product (p) and author (a). The author is
// shown as first name and last initial, e.g. "Silvia V.".
const reviewColumns = `r.id::text, r.product_id::text, p.slug, p.name, r.variant_id::text,
	COALESCE((SELECT string_agg(ov.value, ', ' ORDER BY ot.sort_order, ot.code)
		FROM variant_option_values vov
		JOIN option_values ov ON ov.id = vov.option_value_id
		JOIN option_types ot ON ot.id = vov.option_type_id
		WHERE vov.variant_id = r.variant_id), ''),
	CASE WHEN a.first_name <> ''
		THEN a.first_name || COALESCE(' ' || upper(left(NULLIF(a.last_name, ''), 1)) || '.', '')
		ELSE 'Vyta customer' END,
	r.account_id::text, r.rating, r.title, r.body, r.language,
	(SELECT COALESCE(jsonb_object_agg(s.criterion, s.score), '{}'::jsonb) FROM review_scores s WHERE s.review_id = r.id),
	r.status, r.is_verified_purchase, r.helpful_count, r.created_at, r.updated_at`

const reviewFrom = ` FROM reviews r JOIN products p ON p.id = r.product_id JOIN accounts a ON a.id = r.account_id`

func scanReview(row pgx.Row) (Review, error) {
	var rv Review
	err := row.Scan(&rv.ID, &rv.ProductID, &rv.ProductSlug, &rv.ProductName, &rv.VariantID, &rv.VariantLabel,
		&rv.Author, &rv.AccountID, &rv.Rating, &rv.Title, &rv.Body, &rv.Language, &rv.Scores,
		&rv.Status, &rv.IsVerifiedPurchase, &rv.HelpfulCount, &rv.CreatedAt, &rv.UpdatedAt)
	if rv.Scores == nil {
		rv.Scores = map[string]int{}
	}
	return rv, err
}

func collect(rows pgx.Rows, err error) ([]Review, error) {
	if err != nil {
		return nil, fmt.Errorf("list reviews: %w", err)
	}
	defer rows.Close()
	out := []Review{}
	for rows.Next() {
		rv, err := scanReview(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, rv)
	}
	return out, rows.Err()
}

func (r *Repository) get(ctx context.Context, q querier, id string) (Review, error) {
	rv, err := scanReview(q.QueryRow(ctx, `SELECT `+reviewColumns+reviewFrom+` WHERE r.id = $1`, id))
	if errors.Is(err, pgx.ErrNoRows) {
		return Review{}, ErrNotFound
	}
	if err != nil {
		return Review{}, fmt.Errorf("get review: %w", err)
	}
	return rv, nil
}

// PublishedProductID resolves a slug or id to an active product's id.
func (r *Repository) PublishedProductID(ctx context.Context, key string) (string, error) {
	var id string
	cond := `p.slug = $1`
	if canonical, ok := normalizeID(key); ok {
		cond, key = `p.id = $1`, canonical
	}
	err := r.db.QueryRow(ctx, `SELECT p.id::text FROM products p WHERE `+cond+` AND p.status = 'active'`, key).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", ErrNotFound
	}
	return id, err
}

// recalc rebuilds a product's rating summary from its approved reviews. The product row is
// locked so concurrent moderation cannot interleave.
func recalc(ctx context.Context, tx pgx.Tx, productID string) error {
	if _, err := tx.Exec(ctx, `SELECT 1 FROM products WHERE id = $1 FOR UPDATE`, productID); err != nil {
		return err
	}
	_, err := tx.Exec(ctx, `WITH approved AS (
			SELECT id, rating FROM reviews WHERE product_id = $1 AND status = 'approved'
		), scores AS (
			SELECT s.criterion, round(avg(s.score), 2) AS avg
			FROM review_scores s JOIN approved ap ON ap.id = s.review_id GROUP BY s.criterion
		)
		INSERT INTO product_rating_summary AS t (product_id, avg_rating, review_count,
			count_1, count_2, count_3, count_4, count_5,
			avg_flavor, avg_texture, avg_appearance, avg_dissolution, updated_at)
		SELECT $1, COALESCE(round(avg(rating), 2), 0), count(*),
			count(*) FILTER (WHERE rating = 1), count(*) FILTER (WHERE rating = 2),
			count(*) FILTER (WHERE rating = 3), count(*) FILTER (WHERE rating = 4),
			count(*) FILTER (WHERE rating = 5),
			(SELECT avg FROM scores WHERE criterion = 'flavor'),
			(SELECT avg FROM scores WHERE criterion = 'texture'),
			(SELECT avg FROM scores WHERE criterion = 'appearance'),
			(SELECT avg FROM scores WHERE criterion = 'dissolution'),
			now()
		FROM approved
		ON CONFLICT (product_id) DO UPDATE SET avg_rating = EXCLUDED.avg_rating,
			review_count = EXCLUDED.review_count, count_1 = EXCLUDED.count_1, count_2 = EXCLUDED.count_2,
			count_3 = EXCLUDED.count_3, count_4 = EXCLUDED.count_4, count_5 = EXCLUDED.count_5,
			avg_flavor = EXCLUDED.avg_flavor, avg_texture = EXCLUDED.avg_texture,
			avg_appearance = EXCLUDED.avg_appearance, avg_dissolution = EXCLUDED.avg_dissolution,
			updated_at = now()`, productID)
	if err != nil {
		return fmt.Errorf("recalculate rating summary: %w", err)
	}
	return nil
}

func writeScores(ctx context.Context, tx pgx.Tx, reviewID string, scores map[string]int) error {
	if _, err := tx.Exec(ctx, `DELETE FROM review_scores WHERE review_id = $1`, reviewID); err != nil {
		return err
	}
	for criterion, score := range scores {
		if _, err := tx.Exec(ctx, `INSERT INTO review_scores (review_id, criterion, score) VALUES ($1, $2, $3)`,
			reviewID, criterion, score); err != nil {
			return err
		}
	}
	return nil
}

func checkVariant(ctx context.Context, tx pgx.Tx, productID string, variantID *string) error {
	if variantID == nil {
		return nil
	}
	var ok bool
	if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM product_variants WHERE id = $1 AND product_id = $2)`,
		*variantID, productID).Scan(&ok); err != nil {
		return err
	}
	if !ok {
		return fieldError("variant_id", "is not a variant of this product")
	}
	return nil
}

// Create stores a pending review. A second review of the same product by the same account
// is ErrConflict.
func (r *Repository) Create(ctx context.Context, productID, accountID string, in Input) (Review, error) {
	var rv Review
	err := pgx.BeginFunc(ctx, r.db, func(tx pgx.Tx) error {
		if err := checkVariant(ctx, tx, productID, in.VariantID); err != nil {
			return err
		}
		var id string
		if err := tx.QueryRow(ctx, `INSERT INTO reviews (product_id, variant_id, account_id, rating, title, body, language)
			VALUES ($1, $2, $3, $4, $5, $6, $7) RETURNING id::text`,
			productID, in.VariantID, accountID, in.Rating, in.Title, in.Body, in.Language).Scan(&id); err != nil {
			return err
		}
		if err := writeScores(ctx, tx, id, in.Scores); err != nil {
			return err
		}
		var err error
		rv, err = r.get(ctx, tx, id)
		return err
	})
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return Review{}, ErrConflict
	}
	return rv, err
}

// ownedForUpdate locks a review and checks that accountID wrote it.
func ownedForUpdate(ctx context.Context, tx pgx.Tx, id, accountID string) (productID, status string, err error) {
	var owner string
	err = tx.QueryRow(ctx, `SELECT product_id::text, account_id::text, status FROM reviews WHERE id = $1 FOR UPDATE`, id).
		Scan(&productID, &owner, &status)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", "", ErrNotFound
	}
	if err != nil {
		return "", "", err
	}
	if owner != accountID {
		return "", "", ErrForbidden
	}
	return productID, status, nil
}

// Update replaces the author's review. It goes back to moderation.
func (r *Repository) Update(ctx context.Context, id, accountID string, in Input) (Review, error) {
	var rv Review
	err := pgx.BeginFunc(ctx, r.db, func(tx pgx.Tx) error {
		productID, status, err := ownedForUpdate(ctx, tx, id, accountID)
		if err != nil {
			return err
		}
		if err := checkVariant(ctx, tx, productID, in.VariantID); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `UPDATE reviews SET variant_id = $2, rating = $3, title = $4, body = $5, language = $6,
			status = 'pending', updated_at = now() WHERE id = $1`,
			id, in.VariantID, in.Rating, in.Title, in.Body, in.Language); err != nil {
			return err
		}
		if err := writeScores(ctx, tx, id, in.Scores); err != nil {
			return err
		}
		if status == StatusApproved {
			if err := recalc(ctx, tx, productID); err != nil {
				return err
			}
		}
		rv, err = r.get(ctx, tx, id)
		return err
	})
	return rv, err
}

// Delete removes the author's review.
func (r *Repository) Delete(ctx context.Context, id, accountID string) error {
	return pgx.BeginFunc(ctx, r.db, func(tx pgx.Tx) error {
		productID, status, err := ownedForUpdate(ctx, tx, id, accountID)
		if err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `DELETE FROM reviews WHERE id = $1`, id); err != nil {
			return err
		}
		if status == StatusApproved {
			return recalc(ctx, tx, productID)
		}
		return nil
	})
}

// SetStatus approves or rejects a review and updates the product's rating summary.
func (r *Repository) SetStatus(ctx context.Context, id, status string) (Review, error) {
	var rv Review
	err := pgx.BeginFunc(ctx, r.db, func(tx pgx.Tx) error {
		var productID string
		err := tx.QueryRow(ctx, `UPDATE reviews SET status = $2, updated_at = now() WHERE id = $1 RETURNING product_id::text`,
			id, status).Scan(&productID)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		}
		if err != nil {
			return err
		}
		if err := recalc(ctx, tx, productID); err != nil {
			return err
		}
		rv, err = r.get(ctx, tx, id)
		return err
	})
	return rv, err
}

// SetHelpful records (helpful true) or removes an account's "helpful" vote on an approved
// review written by someone else, and returns the new count.
func (r *Repository) SetHelpful(ctx context.Context, id, accountID string, helpful bool) (int, error) {
	var count int
	err := pgx.BeginFunc(ctx, r.db, func(tx pgx.Tx) error {
		var owner, status string
		err := tx.QueryRow(ctx, `SELECT account_id::text, status FROM reviews WHERE id = $1 FOR UPDATE`, id).Scan(&owner, &status)
		if errors.Is(err, pgx.ErrNoRows) || (err == nil && status != StatusApproved) {
			return ErrNotFound
		}
		if err != nil {
			return err
		}
		if owner == accountID {
			return fieldError("review", "you cannot vote on your own review")
		}
		sql := `INSERT INTO review_helpful (review_id, account_id) VALUES ($1, $2) ON CONFLICT DO NOTHING`
		delta := 1
		if !helpful {
			sql, delta = `DELETE FROM review_helpful WHERE review_id = $1 AND account_id = $2`, -1
		}
		tag, err := tx.Exec(ctx, sql, id, accountID)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			delta = 0
		}
		return tx.QueryRow(ctx, `UPDATE reviews SET helpful_count = helpful_count + $2 WHERE id = $1 RETURNING helpful_count`,
			id, delta).Scan(&count)
	})
	return count, err
}

// ListPublic returns approved reviews of a product and their total.
func (r *Repository) ListPublic(ctx context.Context, productID string, f ListFilter) ([]Review, int, error) {
	cond := ` WHERE r.product_id = $1 AND r.status = 'approved' AND ($2 = 0 OR r.rating = $2)`
	var total int
	if err := r.db.QueryRow(ctx, `SELECT count(*) FROM reviews r`+cond, productID, f.Rating).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count reviews: %w", err)
	}
	list, err := collect(r.db.Query(ctx, `SELECT `+reviewColumns+reviewFrom+cond+` ORDER BY `+sortOrders[f.Sort]+
		` LIMIT $3 OFFSET $4`, productID, f.Rating, f.Limit, f.Offset))
	return list, total, err
}

// Summary returns a product's rating summary; products without approved reviews get zeros.
func (r *Repository) Summary(ctx context.Context, productID string) (Summary, error) {
	s := Summary{ProductID: productID, Distribution: map[string]int{}, Scores: map[string]*float64{}}
	var c [5]int
	var flavor, texture, appearance, dissolution *float64
	err := r.db.QueryRow(ctx, `SELECT avg_rating::float8, review_count, count_1, count_2, count_3, count_4, count_5,
			avg_flavor::float8, avg_texture::float8, avg_appearance::float8, avg_dissolution::float8
		FROM product_rating_summary WHERE product_id = $1`, productID).Scan(&s.Average, &s.Count,
		&c[0], &c[1], &c[2], &c[3], &c[4], &flavor, &texture, &appearance, &dissolution)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return Summary{}, fmt.Errorf("rating summary: %w", err)
	}
	for i, n := range c {
		s.Distribution[fmt.Sprint(i+1)] = n
	}
	s.Scores["flavor"], s.Scores["texture"], s.Scores["appearance"], s.Scores["dissolution"] = flavor, texture, appearance, dissolution
	return s, nil
}

// ListByAccount returns an account's own reviews, newest first, and their total.
func (r *Repository) ListByAccount(ctx context.Context, accountID string, limit, offset int) ([]Review, int, error) {
	var total int
	if err := r.db.QueryRow(ctx, `SELECT count(*) FROM reviews WHERE account_id = $1`, accountID).Scan(&total); err != nil {
		return nil, 0, err
	}
	list, err := collect(r.db.Query(ctx, `SELECT `+reviewColumns+reviewFrom+
		` WHERE r.account_id = $1 ORDER BY r.created_at DESC, r.id LIMIT $2 OFFSET $3`, accountID, limit, offset))
	return list, total, err
}

// ListForModeration returns reviews with a status ("" for all), oldest first so the queue is
// worked in order, and their total.
func (r *Repository) ListForModeration(ctx context.Context, status string, limit, offset int) ([]Review, int, error) {
	cond := ` WHERE ($1 = '' OR r.status = $1)`
	var total int
	if err := r.db.QueryRow(ctx, `SELECT count(*) FROM reviews r`+cond, status).Scan(&total); err != nil {
		return nil, 0, err
	}
	list, err := collect(r.db.Query(ctx, `SELECT `+reviewColumns+reviewFrom+cond+
		` ORDER BY r.created_at, r.id LIMIT $2 OFFSET $3`, status, limit, offset))
	return list, total, err
}
