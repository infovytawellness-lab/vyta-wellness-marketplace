package database_test

import (
	"testing"

	"github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"

	"github.com/infovytawellness-lab/vyta-wellness-marketplace-backend-services/internal/platform/database"
	"github.com/infovytawellness-lab/vyta-wellness-marketplace-backend-services/internal/platform/database/dbtest"
)

// TestVariantMigrationKeepsExistingProducts checks that migration 00006 turns every
// product of the old single-table design into a product with one default variant.
func TestVariantMigrationKeepsExistingProducts(t *testing.T) {
	db := dbtest.NewEmpty(t)
	ctx := t.Context()
	if _, err := database.MigrateTo(ctx, db, 5); err != nil {
		t.Fatal(err)
	}
	// The first product uses the old schema's default currency; every price must end up in AED.
	if _, err := db.Exec(ctx, `INSERT INTO products (sku, slug, name, price_cents, stock, is_active)
		VALUES ('VIT-C-500', 'vitamin-c-500mg', 'Vitamin C 500mg', 1299, 10, true)`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(ctx, `INSERT INTO products (sku, slug, name, price_cents, currency, stock, is_active)
		VALUES ('OLD-1', 'old-product', 'Old Product', 500, 'AED', 0, false)`); err != nil {
		t.Fatal(err)
	}
	if _, err := database.Migrate(ctx, db); err != nil {
		t.Fatal(err)
	}

	rows, err := db.Query(ctx, `SELECT p.slug, p.status, p.published_at IS NOT NULL, v.sku, v.price_cents, v.currency, v.stock, v.is_default
		FROM products p JOIN product_variants v ON v.product_id = p.id ORDER BY p.slug`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	type row struct {
		slug, status string
		published    bool
		sku          string
		price        int64
		currency     string
		stock        int
		isDefault    bool
	}
	var got []row
	for rows.Next() {
		var r row
		if err := rows.Scan(&r.slug, &r.status, &r.published, &r.sku, &r.price, &r.currency, &r.stock, &r.isDefault); err != nil {
			t.Fatal(err)
		}
		got = append(got, r)
	}
	want := []row{
		{"old-product", "archived", false, "OLD-1", 500, "AED", 0, true},
		{"vitamin-c-500mg", "active", true, "VIT-C-500", 1299, "AED", 10, true},
	}
	if len(got) != len(want) {
		t.Fatalf("got %+v", got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("row %d: got %+v, want %+v", i, got[i], want[i])
		}
	}

	var categories, roots int
	if err := db.QueryRow(ctx, `SELECT count(*), count(*) FILTER (WHERE parent_id IS NULL) FROM categories`).Scan(&categories, &roots); err != nil {
		t.Fatal(err)
	}
	if roots != 8 || categories != 8+50 {
		t.Fatalf("seeded categories: %d total, %d top level", categories, roots)
	}
}

// TestMigrationsRollBack runs every down migration back to the original schema and then
// applies them again, with catalog data present.
func TestMigrationsRollBack(t *testing.T) {
	pool := dbtest.New(t)
	ctx := t.Context()
	if _, err := pool.Exec(ctx, `
		INSERT INTO brands (name, slug) VALUES ('Vyta', 'vyta');
		INSERT INTO products (slug, name, status, brand_id) SELECT 'whey', 'Whey', 'active', id FROM brands;
		INSERT INTO product_variants (product_id, sku, price_cents, is_default) SELECT id, 'WHEY-1', 5285, true FROM products;
		INSERT INTO product_categories (product_id, category_id)
			SELECT p.id, c.id FROM products p, categories c WHERE c.path = 'protein/whey-protein';`); err != nil {
		t.Fatal(err)
	}
	// Category links must go before the seed can be removed.
	if _, err := pool.Exec(ctx, `DELETE FROM product_categories`); err != nil {
		t.Fatal(err)
	}

	db := stdlib.OpenDBFromPool(pool)
	defer db.Close()
	provider, err := goose.NewProvider(goose.DialectPostgres, db, database.Migrations())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := provider.DownTo(ctx, 2); err != nil {
		t.Fatalf("down: %v", err)
	}
	var sku string
	var price int64
	if err := pool.QueryRow(ctx, `SELECT sku, price_cents FROM products WHERE slug = 'whey'`).Scan(&sku, &price); err != nil || sku != "WHEY-1" || price != 5285 {
		t.Fatalf("variant data not restored to products: %q %d %v", sku, price, err)
	}
	if _, err := provider.Up(ctx); err != nil {
		t.Fatalf("up again: %v", err)
	}
}
