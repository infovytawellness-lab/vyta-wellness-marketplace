package catalog

import (
	"context"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
)

// NutritionRow is one line of a nutrition table. Children are indented sub-rows, e.g.
// "of which saturates" under "Fat".
type NutritionRow struct {
	Name            string         `json:"name"`
	Unit            string         `json:"unit"`
	PerServing      *float64       `json:"per_serving"`
	Per100g         *float64       `json:"per_100g"`
	PerDailyServing *float64       `json:"per_daily_serving"`
	RIPercent       *float64       `json:"ri_percent"` // % of the reference intake
	Children        []NutritionRow `json:"children"`
}

// NutritionTable holds the nutrition facts for one flavor, or for every flavor when
// OptionValueID is nil.
type NutritionTable struct {
	OptionValueID *string        `json:"option_value_id"`
	Flavor        *string        `json:"flavor"` // name of the option value, in responses
	BasisNote     string         `json:"basis_note"`
	Rows          []NutritionRow `json:"rows"`
}

// NutritionInput replaces all nutrition tables of a product.
type NutritionInput struct {
	Tables []NutritionTable `json:"tables"`
}

// Nutrition limits.
const (
	MaxNutritionTables = 30
	MaxNutritionRows   = 80 // per table, children included
)

// Nutrition is the "Nutrition facts" tab of the product page for one flavor.
type Nutrition struct {
	ProductID               string         `json:"product_id"`
	VariantID               *string        `json:"variant_id"`      // variant the pack details come from
	OptionValueID           *string        `json:"option_value_id"` // flavor of the table shown; nil = all flavors
	Flavor                  *string        `json:"flavor"`
	BasisNote               string         `json:"basis_note"`
	NetWeightG              *int           `json:"net_weight_g"`
	ServingSizeText         string         `json:"serving_size_text"`
	ServingSizeG            *int           `json:"serving_size_g"`
	ServingsPerContainer    *int           `json:"servings_per_container"`
	BatchCode               *string        `json:"batch_code"`
	BestBefore              *string        `json:"best_before"`
	Rows                    []NutritionRow `json:"rows"`
	IngredientsText         string         `json:"ingredients_text"`
	AllergenWarning         string         `json:"allergen_warning"`
	RecommendedDailyPortion string         `json:"recommended_daily_portion"`
	UsageInstructions       string         `json:"usage_instructions"`
	Warnings                string         `json:"warnings"`
	LegalNotice             string         `json:"legal_notice"`
	// AvailableFlavors lists the flavors (option value ids) that have their own table.
	AvailableFlavors []string `json:"available_flavors"`
}

func normalizeNutrition(in NutritionInput) ([]NutritionTable, error) {
	if len(in.Tables) > MaxNutritionTables {
		return nil, fieldError("tables", fmt.Sprintf("can contain at most %d tables", MaxNutritionTables))
	}
	f := map[string]string{}
	seen := map[string]bool{}
	var cleanRows func(rows []NutritionRow, key string, depth int, count *int) []NutritionRow
	cleanRows = func(rows []NutritionRow, key string, depth int, count *int) []NutritionRow {
		out := make([]NutritionRow, 0, len(rows))
		for i, row := range rows {
			k := fmt.Sprintf("%s[%d]", key, i)
			*count++
			row.Name, row.Unit = strings.TrimSpace(row.Name), strings.TrimSpace(row.Unit)
			switch {
			case row.Name == "" || len([]rune(row.Name)) > 100:
				f[k+".name"] = "is required, at most 100 characters"
			case len([]rune(row.Unit)) > 20:
				f[k+".unit"] = "must be at most 20 characters"
			}
			for name, v := range map[string]*float64{"per_serving": row.PerServing, "per_100g": row.Per100g,
				"per_daily_serving": row.PerDailyServing, "ri_percent": row.RIPercent} {
				if v != nil && (*v < 0 || *v >= 1e9) {
					f[k+"."+name] = "must be zero or greater"
				}
			}
			if depth > 0 && len(row.Children) > 0 {
				f[k+".children"] = "sub-rows cannot have their own sub-rows"
			}
			row.Children = cleanRows(row.Children, k+".children", depth+1, count)
			out = append(out, row)
		}
		return out
	}
	out := make([]NutritionTable, 0, len(in.Tables))
	for i, t := range in.Tables {
		key := fmt.Sprintf("tables[%d]", i)
		if t.OptionValueID != nil {
			id, ok := normalizeID(*t.OptionValueID)
			if !ok {
				f[key+".option_value_id"] = "must be an option value id (a flavor) or null"
				continue
			}
			t.OptionValueID = &id
		}
		flavorKey := "all"
		if t.OptionValueID != nil {
			flavorKey = *t.OptionValueID
		}
		if seen[flavorKey] {
			f[key+".option_value_id"] = "appears twice; each flavor (and null for all flavors) gets one table"
		}
		seen[flavorKey] = true
		t.BasisNote = strings.TrimSpace(t.BasisNote)
		if len([]rune(t.BasisNote)) > 300 {
			f[key+".basis_note"] = "must be at most 300 characters"
		}
		count := 0
		t.Rows = cleanRows(t.Rows, key+".rows", 0, &count)
		if count > MaxNutritionRows {
			f[key+".rows"] = fmt.Sprintf("can contain at most %d rows", MaxNutritionRows)
		}
		t.Flavor = nil
		out = append(out, t)
	}
	if len(f) > 0 {
		return nil, &ValidationError{Fields: f}
	}
	return out, nil
}

// SetNutrition replaces every nutrition table of a product.
func (r *Repository) SetNutrition(ctx context.Context, productID string, tables []NutritionTable) error {
	err := pgx.BeginFunc(ctx, r.db, func(tx pgx.Tx) error {
		if err := r.lockProduct(ctx, tx, productID); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `DELETE FROM nutrition_tables WHERE product_id = $1`, productID); err != nil {
			return err
		}
		var insertRows func(tableID string, parent *string, rows []NutritionRow) error
		insertRows = func(tableID string, parent *string, rows []NutritionRow) error {
			for i, row := range rows {
				var id string
				if err := tx.QueryRow(ctx, `INSERT INTO nutrition_rows (nutrition_table_id, parent_row_id, name, unit,
					per_serving, per_100g, per_daily_serving, ri_percent, sort_order)
					VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9) RETURNING id::text`,
					tableID, parent, row.Name, row.Unit, row.PerServing, row.Per100g, row.PerDailyServing,
					row.RIPercent, i).Scan(&id); err != nil {
					return err
				}
				if err := insertRows(tableID, &id, row.Children); err != nil {
					return err
				}
			}
			return nil
		}
		for i, t := range tables {
			var tableID string
			if err := tx.QueryRow(ctx, `INSERT INTO nutrition_tables (product_id, option_value_id, basis_note, sort_order)
				VALUES ($1, $2, $3, $4) RETURNING id::text`, productID, t.OptionValueID, t.BasisNote, i).Scan(&tableID); err != nil {
				return err
			}
			if err := insertRows(tableID, nil, t.Rows); err != nil {
				return err
			}
		}
		_, err := tx.Exec(ctx, `UPDATE products SET updated_at = now() WHERE id = $1`, productID)
		return err
	})
	if pgCode(err) == codeForeignKeyViolation {
		return fieldError("tables", "an option_value_id does not exist")
	}
	return err
}

// NutritionTables returns every nutrition table of a product, with nested rows.
func (r *Repository) NutritionTables(ctx context.Context, productID string) ([]NutritionTable, error) {
	rows, err := r.db.Query(ctx, `SELECT t.id::text, t.option_value_id::text, ov.value, t.basis_note,
			nr.id::text, nr.parent_row_id::text, nr.name, nr.unit, nr.per_serving::float8, nr.per_100g::float8,
			nr.per_daily_serving::float8, nr.ri_percent::float8
		FROM nutrition_tables t
		LEFT JOIN option_values ov ON ov.id = t.option_value_id
		LEFT JOIN nutrition_rows nr ON nr.nutrition_table_id = t.id
		WHERE t.product_id = $1
		ORDER BY t.sort_order, t.id, nr.parent_row_id NULLS FIRST, nr.sort_order, nr.id`, productID)
	if err != nil {
		return nil, fmt.Errorf("nutrition tables: %w", err)
	}
	defer rows.Close()

	out := []NutritionTable{}
	tableIndex := map[string]int{}
	// Top-level rows are read before their children (parent_row_id NULLS FIRST).
	rowIndex := map[string][2]int{} // row id -> table index, row index
	for rows.Next() {
		var tableID, basis string
		var optionID, flavor, rowID, parentID, name, unit *string
		var row NutritionRow
		if err := rows.Scan(&tableID, &optionID, &flavor, &basis, &rowID, &parentID, &name, &unit,
			&row.PerServing, &row.Per100g, &row.PerDailyServing, &row.RIPercent); err != nil {
			return nil, err
		}
		ti, ok := tableIndex[tableID]
		if !ok {
			ti = len(out)
			tableIndex[tableID] = ti
			out = append(out, NutritionTable{OptionValueID: optionID, Flavor: flavor, BasisNote: basis, Rows: []NutritionRow{}})
		}
		if rowID == nil {
			continue
		}
		row.Name, row.Unit, row.Children = *name, *unit, []NutritionRow{}
		if parentID == nil {
			rowIndex[*rowID] = [2]int{ti, len(out[ti].Rows)}
			out[ti].Rows = append(out[ti].Rows, row)
			continue
		}
		if at, ok := rowIndex[*parentID]; ok {
			parent := &out[at[0]].Rows[at[1]]
			parent.Children = append(parent.Children, row)
		}
	}
	return out, rows.Err()
}

// ----- service -----

// AdminNutrition returns every nutrition table of a product.
func (s *Service) AdminNutrition(ctx context.Context, productID string) ([]NutritionTable, error) {
	id, err := parseID(productID)
	if err != nil {
		return nil, err
	}
	if err := s.repo.productExists(ctx, id); err != nil {
		return nil, err
	}
	return s.repo.NutritionTables(ctx, id)
}

// SetNutrition replaces every nutrition table of a product and returns them.
func (s *Service) SetNutrition(ctx context.Context, productID string, in NutritionInput) ([]NutritionTable, error) {
	id, err := parseID(productID)
	if err != nil {
		return nil, err
	}
	tables, err := normalizeNutrition(in)
	if err != nil {
		return nil, err
	}
	if err := s.repo.SetNutrition(ctx, id, tables); err != nil {
		return nil, err
	}
	return s.repo.NutritionTables(ctx, id)
}

// Nutrition returns the nutrition facts of a published product for one flavor. flavor is an
// option value id or "". The pack details come from the active variant in that flavor (the
// default one, else the cheapest); the table is the flavor's own table, else the table for
// all flavors.
func (s *Service) Nutrition(ctx context.Context, key, flavor string) (Nutrition, error) {
	if flavor = strings.TrimSpace(flavor); flavor != "" {
		id, ok := normalizeID(flavor)
		if !ok {
			return Nutrition{}, fieldError("flavor", "must be an option value id")
		}
		flavor = id
	}
	p, err := s.Get(ctx, key)
	if err != nil {
		return Nutrition{}, err
	}
	tables, err := s.repo.NutritionTables(ctx, p.ID)
	if err != nil {
		return Nutrition{}, err
	}

	// Pick the variant whose pack details are shown.
	var variant *Variant
	for i := range p.Variants {
		v := &p.Variants[i]
		if flavor != "" && !variantHasValue(*v, flavor) {
			continue
		}
		if variant == nil || (v.IsDefault && !variant.IsDefault) ||
			(v.IsDefault == variant.IsDefault && v.PriceCents < variant.PriceCents) {
			variant = v
		}
	}
	if flavor != "" && variant == nil && !hasTableFor(tables, flavor) {
		return Nutrition{}, ErrNotFound // the product is not sold in that flavor
	}
	// Without an explicit flavor, use the flavor of the chosen variant.
	want := flavor
	if want == "" && variant != nil {
		for _, o := range variant.Options {
			if o.Type == "flavor" {
				want = o.ValueID
			}
		}
	}

	out := Nutrition{
		ProductID: p.ID, Rows: []NutritionRow{}, AvailableFlavors: []string{},
		IngredientsText: p.IngredientsText, AllergenWarning: p.AllergenWarning,
		RecommendedDailyPortion: p.RecommendedDailyPortion, UsageInstructions: p.UsageInstructions,
		Warnings: p.Warnings, LegalNotice: p.LegalNotice,
	}
	var chosen, general *NutritionTable
	for i := range tables {
		t := &tables[i]
		if t.OptionValueID == nil {
			general = t
			continue
		}
		out.AvailableFlavors = append(out.AvailableFlavors, *t.OptionValueID)
		if *t.OptionValueID == want {
			chosen = t
		}
	}
	if chosen == nil {
		chosen = general
	}
	if chosen != nil {
		out.OptionValueID, out.Flavor, out.BasisNote, out.Rows = chosen.OptionValueID, chosen.Flavor, chosen.BasisNote, chosen.Rows
	}
	if variant != nil {
		id := variant.ID
		out.VariantID = &id
		out.NetWeightG, out.ServingSizeText, out.ServingSizeG = variant.NetWeightG, variant.ServingSizeText, variant.ServingSizeG
		out.ServingsPerContainer, out.BatchCode, out.BestBefore = variant.ServingsPerContainer, variant.BatchCode, variant.BestBefore
	}
	return out, nil
}

func variantHasValue(v Variant, valueID string) bool {
	for _, o := range v.Options {
		if o.ValueID == valueID {
			return true
		}
	}
	return false
}

func hasTableFor(tables []NutritionTable, valueID string) bool {
	for _, t := range tables {
		if t.OptionValueID != nil && *t.OptionValueID == valueID {
			return true
		}
	}
	return false
}

func (r *Repository) productExists(ctx context.Context, id string) error {
	var exists bool
	if err := r.db.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM products WHERE id = $1)`, id).Scan(&exists); err != nil {
		return err
	}
	if !exists {
		return ErrNotFound
	}
	return nil
}
