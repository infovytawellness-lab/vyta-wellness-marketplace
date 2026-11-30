package catalog

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// fakeRepo is an in-memory Repository for tests.
type fakeRepo struct {
	products map[string]Product
	skus     map[string]bool
}

func newFakeRepo() *fakeRepo {
	return &fakeRepo{products: map[string]Product{}, skus: map[string]bool{}}
}

func (f *fakeRepo) List(_ context.Context, p ListParams) ([]Product, int, error) {
	out := make([]Product, 0, len(f.products))
	for _, prod := range f.products {
		out = append(out, prod)
	}
	return out, len(out), nil
}

func (f *fakeRepo) GetByID(_ context.Context, id string) (Product, error) {
	p, ok := f.products[id]
	if !ok {
		return Product{}, ErrNotFound
	}
	return p, nil
}

func (f *fakeRepo) Create(_ context.Context, in CreateProductInput, slug string) (Product, error) {
	if f.skus[in.SKU] {
		return Product{}, ErrConflict
	}
	f.skus[in.SKU] = true
	now := time.Now()
	p := Product{
		ID: "11111111-1111-1111-1111-111111111111", SKU: in.SKU, Slug: slug, Name: in.Name,
		Description: in.Description, PriceCents: in.PriceCents, Currency: in.Currency,
		Stock: in.Stock, IsActive: true, CreatedAt: now, UpdatedAt: now,
	}
	f.products[p.ID] = p
	return p, nil
}

func newTestMux() *http.ServeMux {
	mux := http.NewServeMux()
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	NewHandler(NewService(newFakeRepo()), log).Register(mux)
	return mux
}

func do(t *testing.T, mux http.Handler, method, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	return rec
}

func TestCreateAndGetProduct(t *testing.T) {
	mux := newTestMux()

	rec := do(t, mux, http.MethodPost, "/api/v1/products",
		`{"sku":"vit-c-500","name":"Vitamin C 500mg","price_cents":1299,"stock":10}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create: got %d, body %s", rec.Code, rec.Body)
	}

	var created itemResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &created); err != nil {
		t.Fatal(err)
	}
	if created.Data.SKU != "VIT-C-500" || created.Data.Slug != "vitamin-c-500mg" || created.Data.Currency != "USD" {
		t.Errorf("unexpected product: %+v", created.Data)
	}

	rec = do(t, mux, http.MethodGet, "/api/v1/products/"+created.Data.ID, "")
	if rec.Code != http.StatusOK {
		t.Fatalf("get: got %d", rec.Code)
	}

	rec = do(t, mux, http.MethodPost, "/api/v1/products",
		`{"sku":"VIT-C-500","name":"Duplicate","price_cents":1}`)
	if rec.Code != http.StatusConflict {
		t.Errorf("duplicate: got %d, want 409", rec.Code)
	}
}

func TestCreateProductValidation(t *testing.T) {
	mux := newTestMux()

	rec := do(t, mux, http.MethodPost, "/api/v1/products", `{"sku":"","name":"","price_cents":-1,"currency":"us"}`)
	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("got %d, want 422", rec.Code)
	}
	var body struct {
		Error struct {
			Fields map[string]string `json:"fields"`
		} `json:"error"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &body)
	for _, f := range []string{"sku", "name", "price_cents", "currency"} {
		if _, ok := body.Error.Fields[f]; !ok {
			t.Errorf("expected validation error for %q, got %v", f, body.Error.Fields)
		}
	}

	if rec := do(t, mux, http.MethodPost, "/api/v1/products", `{"unknown":1}`); rec.Code != http.StatusBadRequest {
		t.Errorf("unknown field: got %d, want 400", rec.Code)
	}
}

func TestGetProductNotFound(t *testing.T) {
	mux := newTestMux()
	for _, id := range []string{"not-a-uuid", "22222222-2222-2222-2222-222222222222"} {
		if rec := do(t, mux, http.MethodGet, "/api/v1/products/"+id, ""); rec.Code != http.StatusNotFound {
			t.Errorf("id %q: got %d, want 404", id, rec.Code)
		}
	}
}

func TestListProductsBadQuery(t *testing.T) {
	if rec := do(t, newTestMux(), http.MethodGet, "/api/v1/products?limit=abc", ""); rec.Code != http.StatusBadRequest {
		t.Errorf("got %d, want 400", rec.Code)
	}
}

func TestSlugify(t *testing.T) {
	cases := map[string]string{
		"Vitamin C 500mg":       "vitamin-c-500mg",
		"  Omega-3 / Fish Oil ": "omega-3-fish-oil",
		"!!!":                   "",
	}
	for in, want := range cases {
		if got := Slugify(in); got != want {
			t.Errorf("Slugify(%q) = %q, want %q", in, got, want)
		}
	}
}
