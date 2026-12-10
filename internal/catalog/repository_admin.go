package catalog

import (
	"context"
	"errors"
	"fmt"
	"slices"

	"github.com/jackc/pgx/v5"

	"github.com/infovytawellness-lab/vyta-wellness-marketplace-backend-services/internal/inventory"
)

// translateWrite maps constraint errors from product writes to catalog errors.
func translateWrite(err error, fkField string) error {
	switch pgCode(err) {
	case "":
		return err
	case codeUniqueViolation:
		return ErrConflict
	case codeForeignKeyViolation:
		if fkField != "" {
			return fieldError(fkField, "does not exist")
		}
		return ErrNotFound
	case codeCheckViolation:
		return fieldError("input", "breaks a database rule; check the values")
	default:
		return err
	}
}

// CreateProduct stores a new draft product and returns its id.
func (r *Repository) CreateProduct(ctx context.Context, in ProductInput) (string, error) {
	var id string
	err := pgx.BeginFunc(ctx, r.db, func(tx pgx.Tx) error {
		if err := tx.QueryRow(ctx, `INSERT INTO products (slug, name, short_description, description, brand_id,
			is_featured, ingredients_text, allergen_warning, usage_instructions, recommended_daily_portion,
			warnings, legal_notice, seo_title, seo_description, status)
			VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,'draft') RETURNING id::text`,
			in.Slug, in.Name, in.ShortDescription, in.Description, in.BrandID, in.IsFeatured,
			in.IngredientsText, in.AllergenWarning, in.UsageInstructions, in.RecommendedDailyPortion,
			in.Warnings, in.LegalNotice, in.SEOTitle, in.SEODescription).Scan(&id); err != nil {
			return err
		}
		return refreshSearch(ctx, tx, id)
	})
	return id, translateWrite(err, "brand_id")
}

// UpdateProduct replaces a product's own fields.
func (r *Repository) UpdateProduct(ctx context.Context, id string, in ProductInput) error {
	return translateWrite(pgx.BeginFunc(ctx, r.db, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, `UPDATE products SET slug=$2, name=$3, short_description=$4, description=$5,
			brand_id=$6, is_featured=$7, ingredients_text=$8, allergen_warning=$9, usage_instructions=$10,
			recommended_daily_portion=$11, warnings=$12, legal_notice=$13, seo_title=$14, seo_description=$15,
			updated_at=now() WHERE id=$1`,
			id, in.Slug, in.Name, in.ShortDescription, in.Description, in.BrandID, in.IsFeatured,
			in.IngredientsText, in.AllergenWarning, in.UsageInstructions, in.RecommendedDailyPortion,
			in.Warnings, in.LegalNotice, in.SEOTitle, in.SEODescription)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return ErrNotFound
		}
		return refreshSearch(ctx, tx, id)
	}), "brand_id")
}

// Publish makes a product visible. It needs at least one active variant with a price above
// zero and at least one category.
func (r *Repository) Publish(ctx context.Context, id string) error {
	return pgx.BeginFunc(ctx, r.db, func(tx pgx.Tx) error {
		var exists bool
		var priced, categories int
		err := tx.QueryRow(ctx, `SELECT true,
			(SELECT count(*) FROM product_variants v WHERE v.product_id = p.id AND v.is_active AND v.price_cents > 0),
			(SELECT count(*) FROM product_categories pc WHERE pc.product_id = p.id)
			FROM products p WHERE p.id = $1 FOR UPDATE`, id).Scan(&exists, &priced, &categories)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		}
		if err != nil {
			return err
		}
		f := map[string]string{}
		if priced == 0 {
			f["variants"] = "add at least one active variant with a price above zero"
		}
		if categories == 0 {
			f["categories"] = "add the product to at least one category"
		}
		if len(f) > 0 {
			return &ValidationError{Fields: f}
		}
		_, err = tx.Exec(ctx, `UPDATE products SET status='active', published_at=COALESCE(published_at, now()),
			updated_at=now() WHERE id=$1`, id)
		return err
	})
}

// Archive hides a product from the store without deleting it.
func (r *Repository) Archive(ctx context.Context, id string) error {
	tag, err := r.db.Exec(ctx, `UPDATE products SET status='archived', updated_at=now() WHERE id=$1`, id)
	if err != nil {
		return fmt.Errorf("archive product: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *Repository) lockProduct(ctx context.Context, tx pgx.Tx, id string) error {
	var found string
	err := tx.QueryRow(ctx, `SELECT id::text FROM products WHERE id=$1 FOR UPDATE`, id).Scan(&found)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNotFound
	}
	return err
}

// SetProductCategories replaces the product's categories; the order given is kept.
func (r *Repository) SetProductCategories(ctx context.Context, id string, categoryIDs []string) error {
	return translateWrite(pgx.BeginFunc(ctx, r.db, func(tx pgx.Tx) error {
		if err := r.lockProduct(ctx, tx, id); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `DELETE FROM product_categories WHERE product_id=$1`, id); err != nil {
			return err
		}
		for i, c := range categoryIDs {
			if _, err := tx.Exec(ctx, `INSERT INTO product_categories (product_id, category_id, sort_order) VALUES ($1,$2,$3)`, id, c, i); err != nil {
				return err
			}
		}
		_, err := tx.Exec(ctx, `UPDATE products SET updated_at=now() WHERE id=$1`, id)
		return err
	}), "category_ids")
}

// SetProductTags replaces the product's tags.
func (r *Repository) SetProductTags(ctx context.Context, id string, tagIDs []string) error {
	return translateWrite(pgx.BeginFunc(ctx, r.db, func(tx pgx.Tx) error {
		if err := r.lockProduct(ctx, tx, id); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `DELETE FROM product_tags WHERE product_id=$1`, id); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `INSERT INTO product_tags (product_id, tag_id) SELECT $1, unnest($2::uuid[])`, id, tagIDs); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `UPDATE products SET updated_at=now() WHERE id=$1`, id); err != nil {
			return err
		}
		return refreshSearch(ctx, tx, id)
	}), "tag_ids")
}

// ----- variants -----

// ListVariants returns every variant of a product, with stock.
func (r *Repository) ListVariants(ctx context.Context, productID string) ([]Variant, error) {
	var exists bool
	if err := r.db.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM products WHERE id=$1)`, productID).Scan(&exists); err != nil {
		return nil, err
	}
	if !exists {
		return nil, ErrNotFound
	}
	return r.variants(ctx, r.db, `v.product_id = $1`, productID, false)
}

// GetVariant returns one variant, with stock.
func (r *Repository) GetVariant(ctx context.Context, id string) (Variant, error) {
	list, err := r.variants(ctx, r.db, `v.id = $1`, id, false)
	if err != nil {
		return Variant{}, err
	}
	if len(list) == 0 {
		return Variant{}, ErrNotFound
	}
	return list[0], nil
}

// optionTypesFor resolves option value ids to their option type ids. Unknown values or two
// values of the same type are validation errors.
func optionTypesFor(ctx context.Context, tx pgx.Tx, valueIDs []string) ([]string, error) {
	if len(valueIDs) == 0 {
		return nil, nil
	}
	rows, err := tx.Query(ctx, `SELECT id::text, option_type_id::text FROM option_values WHERE id = ANY($1::uuid[])`, valueIDs)
	if err != nil {
		return nil, err
	}
	typeOf := map[string]string{}
	for rows.Next() {
		var id, typ string
		if err := rows.Scan(&id, &typ); err != nil {
			rows.Close()
			return nil, err
		}
		typeOf[id] = typ
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}
	types := make([]string, len(valueIDs))
	seenType := map[string]bool{}
	for i, id := range valueIDs {
		typ, ok := typeOf[id]
		if !ok {
			return nil, fieldError("option_value_ids", "contains an unknown option value "+id)
		}
		if seenType[typ] {
			return nil, fieldError("option_value_ids", "can hold only one value per option type (one size, one flavor)")
		}
		seenType[typ] = true
		types[i] = typ
	}
	return types, nil
}

// writeVariant inserts (id == "") or updates a variant inside tx and returns its id.
func (r *Repository) writeVariant(ctx context.Context, tx pgx.Tx, productID, id string, in VariantInput, currency string) (string, error) {
	types, err := optionTypesFor(ctx, tx, in.OptionValueIDs)
	if err != nil {
		return "", err
	}
	sorted := slices.Clone(in.OptionValueIDs)
	slices.Sort(sorted)
	if sorted == nil {
		sorted = []string{}
	}
	self := id
	if self == "" {
		self = "00000000-0000-0000-0000-000000000000"
	}
	var duplicate bool
	if err := tx.QueryRow(ctx, `SELECT EXISTS (
		SELECT 1 FROM product_variants v WHERE v.product_id = $1 AND v.id <> $2
		AND COALESCE((SELECT array_agg(o.option_value_id ORDER BY o.option_value_id)
			FROM variant_option_values o WHERE o.variant_id = v.id), '{}') = $3::uuid[])`,
		productID, self, sorted).Scan(&duplicate); err != nil {
		return "", err
	}
	if duplicate {
		return "", fieldError("option_value_ids", "another variant of this product already has exactly these options")
	}

	isDefault := in.IsDefault
	if id == "" {
		var count int
		if err := tx.QueryRow(ctx, `SELECT count(*) FROM product_variants WHERE product_id=$1`, productID).Scan(&count); err != nil {
			return "", err
		}
		if count == 0 {
			isDefault = true // the first variant is the default
		}
	}
	if isDefault {
		if _, err := tx.Exec(ctx, `UPDATE product_variants SET is_default=false, updated_at=now()
			WHERE product_id=$1 AND is_default AND id <> $2`, productID, self); err != nil {
			return "", err
		}
	}
	active := true
	if in.IsActive != nil {
		active = *in.IsActive
	}

	// Stock is never written directly: the difference goes through the stock ledger.
	stockDelta, reason, note := 0, inventory.ReasonAdjust, "stock set on variant"
	if id == "" {
		err = tx.QueryRow(ctx, `INSERT INTO product_variants (product_id, sku, barcode, price_cents, compare_at_price_cents,
			currency, stock, net_weight_g, serving_size_text, serving_size_g, servings_per_container, reward_points,
			is_default, is_active, sort_order, low_stock_threshold)
			VALUES ($1,$2,$3,$4,$5,$6,0,$7,$8,$9,$10,$11,$12,$13,$14,COALESCE($15, 5)) RETURNING id::text`,
			productID, in.SKU, in.Barcode, in.PriceCents, in.CompareAtPriceCents, currency,
			in.NetWeightG, in.ServingSizeText, in.ServingSizeG, in.ServingsPerContainer, in.RewardPoints,
			isDefault, active, in.SortOrder, in.LowStockThreshold).Scan(&id)
		if err != nil {
			return "", err
		}
		if in.Stock != nil {
			stockDelta, reason, note = *in.Stock, inventory.ReasonRestock, "initial stock"
		}
	} else {
		var current int
		if err := tx.QueryRow(ctx, `UPDATE product_variants SET sku=$2, barcode=$3, price_cents=$4,
			compare_at_price_cents=$5, net_weight_g=$6, serving_size_text=$7, serving_size_g=$8,
			servings_per_container=$9, reward_points=$10, is_default=$11, is_active=$12, sort_order=$13,
			low_stock_threshold=COALESCE($14, low_stock_threshold), updated_at=now()
			WHERE id=$1 RETURNING stock`,
			id, in.SKU, in.Barcode, in.PriceCents, in.CompareAtPriceCents, in.NetWeightG,
			in.ServingSizeText, in.ServingSizeG, in.ServingsPerContainer, in.RewardPoints, isDefault, active,
			in.SortOrder, in.LowStockThreshold).Scan(&current); err != nil {
			return "", err
		}
		if in.Stock != nil {
			stockDelta = *in.Stock - current
		}
		if _, err := tx.Exec(ctx, `DELETE FROM variant_option_values WHERE variant_id=$1`, id); err != nil {
			return "", err
		}
	}
	if stockDelta != 0 {
		if _, err := inventory.Apply(ctx, tx, inventory.Change{VariantID: id, Delta: stockDelta, Reason: reason, Note: note}); err != nil {
			if errors.Is(err, inventory.ErrInsufficientStock) {
				return "", fieldError("stock", "cannot be lower than the quantity reserved for orders")
			}
			return "", err
		}
	}
	for i, valueID := range in.OptionValueIDs {
		if _, err := tx.Exec(ctx, `INSERT INTO variant_option_values (variant_id, option_type_id, option_value_id)
			VALUES ($1,$2,$3)`, id, types[i], valueID); err != nil {
			return "", err
		}
	}
	_, err = tx.Exec(ctx, `UPDATE products SET updated_at=now() WHERE id=$1`, productID)
	return id, err
}

// CreateVariant adds a variant to a product.
func (r *Repository) CreateVariant(ctx context.Context, productID string, in VariantInput, currency string) (string, error) {
	var id string
	err := pgx.BeginFunc(ctx, r.db, func(tx pgx.Tx) error {
		if err := r.lockProduct(ctx, tx, productID); err != nil {
			return err
		}
		var err error
		id, err = r.writeVariant(ctx, tx, productID, "", in, currency)
		return err
	})
	return id, translateVariant(err)
}

// UpdateVariant replaces a variant.
func (r *Repository) UpdateVariant(ctx context.Context, id string, in VariantInput) error {
	return translateVariant(pgx.BeginFunc(ctx, r.db, func(tx pgx.Tx) error {
		var productID string
		err := tx.QueryRow(ctx, `SELECT product_id::text FROM product_variants WHERE id=$1`, id).Scan(&productID)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		}
		if err != nil {
			return err
		}
		if err := r.lockProduct(ctx, tx, productID); err != nil {
			return err
		}
		_, err = r.writeVariant(ctx, tx, productID, id, in, "")
		return err
	}))
}

// DeleteVariant removes a variant.
func (r *Repository) DeleteVariant(ctx context.Context, id string) error {
	return pgx.BeginFunc(ctx, r.db, func(tx pgx.Tx) error {
		var productID string
		err := tx.QueryRow(ctx, `DELETE FROM product_variants WHERE id=$1 RETURNING product_id::text`, id).Scan(&productID)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		}
		if err != nil {
			return err
		}
		_, err = tx.Exec(ctx, `UPDATE products SET updated_at=now() WHERE id=$1`, productID)
		return err
	})
}

func translateVariant(err error) error {
	if pgCode(err) == codeUniqueViolation {
		return fieldError("sku", "is already used by another variant")
	}
	return translateWrite(err, "option_value_ids")
}

// ----- media -----

// AddMedia attaches an image to a product.
func (r *Repository) AddMedia(ctx context.Context, productID string, in MediaInput, url string) (Media, error) {
	var m Media
	err := pgx.BeginFunc(ctx, r.db, func(tx pgx.Tx) error {
		if err := r.lockProduct(ctx, tx, productID); err != nil {
			return err
		}
		if in.VariantID != nil {
			var ok bool
			if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM product_variants WHERE id=$1 AND product_id=$2)`,
				*in.VariantID, productID).Scan(&ok); err != nil {
				return err
			}
			if !ok {
				return fieldError("variant_id", "is not a variant of this product")
			}
		}
		sort := 0
		if in.SortOrder != nil {
			sort = *in.SortOrder
		} else if err := tx.QueryRow(ctx, `SELECT COALESCE(max(sort_order) + 1, 0) FROM product_media WHERE product_id=$1`, productID).Scan(&sort); err != nil {
			return err
		}
		if err := tx.QueryRow(ctx, `INSERT INTO product_media (product_id, variant_id, object_key, url, alt_text, type, sort_order)
			VALUES ($1,$2,$3,$4,$5,'image',$6)
			RETURNING id::text, variant_id::text, url, object_key, alt_text, type, sort_order, created_at`,
			productID, in.VariantID, in.ObjectKey, url, in.AltText, sort).Scan(
			&m.ID, &m.VariantID, &m.URL, &m.ObjectKey, &m.AltText, &m.Type, &m.SortOrder, &m.CreatedAt); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, `UPDATE products SET updated_at=now() WHERE id=$1`, productID)
		return err
	})
	return m, err
}

// ReorderMedia sets the image order. mediaIDs must list every image of the product once.
func (r *Repository) ReorderMedia(ctx context.Context, productID string, mediaIDs []string) error {
	return pgx.BeginFunc(ctx, r.db, func(tx pgx.Tx) error {
		if err := r.lockProduct(ctx, tx, productID); err != nil {
			return err
		}
		var current []string
		if err := tx.QueryRow(ctx, `SELECT COALESCE(array_agg(id::text), '{}') FROM product_media WHERE product_id=$1`, productID).Scan(&current); err != nil {
			return err
		}
		given := slices.Clone(mediaIDs)
		slices.Sort(given)
		slices.Sort(current)
		if !slices.Equal(given, current) {
			return fieldError("media_ids", "must list every image of this product exactly once")
		}
		for i, id := range mediaIDs {
			if _, err := tx.Exec(ctx, `UPDATE product_media SET sort_order=$2 WHERE id=$1`, id, i); err != nil {
				return err
			}
		}
		_, err := tx.Exec(ctx, `UPDATE products SET updated_at=now() WHERE id=$1`, productID)
		return err
	})
}

// DeleteMedia removes an image from a product and returns its object key and whether any
// other image row still uses that key.
func (r *Repository) DeleteMedia(ctx context.Context, productID, mediaID string) (key string, stillUsed bool, err error) {
	err = pgx.BeginFunc(ctx, r.db, func(tx pgx.Tx) error {
		err := tx.QueryRow(ctx, `DELETE FROM product_media WHERE id=$1 AND product_id=$2 RETURNING object_key`, mediaID, productID).Scan(&key)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		}
		if err != nil {
			return err
		}
		if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM product_media WHERE object_key=$1)`, key).Scan(&stillUsed); err != nil {
			return err
		}
		_, err = tx.Exec(ctx, `UPDATE products SET updated_at=now() WHERE id=$1`, productID)
		return err
	})
	return key, stillUsed, err
}
