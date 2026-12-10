// Package dbtest gives tests an isolated PostgreSQL schema with all migrations applied.
//
// Set TEST_DATABASE_URL (or the older AUTH_TEST_DATABASE_URL) to a database the tests
// may create and drop schemas in. Tests that need a database are skipped when it is unset.
package dbtest

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/infovytawellness-lab/vyta-wellness-marketplace-backend-services/internal/platform/database"
)

// URL returns the configured test database URL, or "" when none is set.
func URL() string {
	if url := os.Getenv("TEST_DATABASE_URL"); url != "" {
		return url
	}
	return os.Getenv("AUTH_TEST_DATABASE_URL")
}

// New returns a pool bound to a fresh schema with every migration applied.
func New(t *testing.T) *pgxpool.Pool {
	t.Helper()
	db := NewEmpty(t)
	if _, err := database.Migrate(t.Context(), db); err != nil {
		t.Fatal(err)
	}
	return db
}

// NewEmpty returns a pool bound to a fresh, empty schema. The schema is dropped when the
// test ends.
func NewEmpty(t *testing.T) *pgxpool.Pool {
	t.Helper()
	url := URL()
	if url == "" {
		t.Skip("set TEST_DATABASE_URL to run the PostgreSQL-backed tests")
	}
	base, err := pgxpool.New(t.Context(), url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(base.Close)

	// Extensions are database-wide. Create them once, serialized, so packages that run
	// their tests in parallel do not race on CREATE EXTENSION.
	if _, err := base.Exec(t.Context(), `SELECT pg_advisory_lock(7310421)`); err != nil {
		t.Fatal(err)
	}
	_, extErr := base.Exec(t.Context(), `CREATE EXTENSION IF NOT EXISTS pg_trgm WITH SCHEMA public`)
	if _, err := base.Exec(t.Context(), `SELECT pg_advisory_unlock(7310421)`); err != nil {
		t.Fatal(err)
	}
	if extErr != nil {
		t.Fatal(extErr)
	}

	suffix := make([]byte, 8)
	_, _ = rand.Read(suffix)
	schema := "test_" + hex.EncodeToString(suffix)
	if _, err := base.Exec(t.Context(), `CREATE SCHEMA `+schema); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if _, err := base.Exec(ctx, `DROP SCHEMA `+schema+` CASCADE`); err != nil {
			t.Error(err)
		}
	})

	cfg, err := pgxpool.ParseConfig(url)
	if err != nil {
		t.Fatal(err)
	}
	cfg.ConnConfig.RuntimeParams["search_path"] = schema
	db, err := pgxpool.NewWithConfig(t.Context(), cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(db.Close)
	return db
}
