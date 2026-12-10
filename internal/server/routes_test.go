package server

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/infovytawellness-lab/vyta-wellness-marketplace-backend-services/internal/config"
	"github.com/infovytawellness-lab/vyta-wellness-marketplace-backend-services/internal/platform/database/dbtest"
)

// api drives the real routes against a test database.
type api struct {
	t   *testing.T
	mux http.Handler
	db  *pgxpool.Pool
}

func newAPI(t *testing.T) *api {
	t.Helper()
	db := dbtest.New(t)
	cfg := config.Config{EmiratesIDKey: make([]byte, 32)}
	return &api{t: t, mux: Routes(cfg, slog.New(slog.NewTextHandler(io.Discard, nil)), db), db: db}
}

type response struct {
	code int
	body []byte
}

func (r response) decode(t *testing.T, dst any) {
	t.Helper()
	if err := json.Unmarshal(r.body, dst); err != nil {
		t.Fatalf("decode %s: %v", r.body, err)
	}
}

// data returns the "data" member of the response as a generic map.
func (r response) data(t *testing.T) map[string]any {
	t.Helper()
	var out struct {
		Data map[string]any `json:"data"`
	}
	r.decode(t, &out)
	return out.Data
}

func (a *api) do(method, path, token string, body any) response {
	a.t.Helper()
	var reader io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			a.t.Fatal(err)
		}
		reader = bytes.NewReader(b)
	}
	req := httptest.NewRequest(method, path, reader)
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	a.mux.ServeHTTP(rec, req)
	return response{code: rec.Code, body: rec.Body.Bytes()}
}

// must performs a request and fails the test unless the status matches.
func (a *api) must(want int, method, path, token string, body any) response {
	a.t.Helper()
	r := a.do(method, path, token, body)
	if r.code != want {
		a.t.Fatalf("%s %s: got %d, want %d: %s", method, path, r.code, want, r.body)
	}
	return r
}

// account registers a user and returns its id and token; role is set directly in the database.
func (a *api) account(username, role string) (id, token string) {
	a.t.Helper()
	r := a.must(http.StatusCreated, "POST", "/api/v1/auth/register", "", map[string]string{
		"email": username + "@example.test", "username": username, "password": "correct horse battery staple",
		"first_name": "Test", "last_name": "User", "address": "Dubai", "phone_number": "+971501234567",
	})
	var s struct {
		AccessToken string `json:"access_token"`
		User        struct {
			ID   string `json:"id"`
			Role string `json:"role"`
		} `json:"user"`
	}
	r.decode(a.t, &s)
	if s.User.Role != "customer" {
		a.t.Fatalf("new accounts must be customers, got %q", s.User.Role)
	}
	if role != "customer" {
		if _, err := a.db.Exec(a.t.Context(), `UPDATE accounts SET role=$2 WHERE id=$1`, s.User.ID, role); err != nil {
			a.t.Fatal(err)
		}
	}
	return s.User.ID, s.AccessToken
}

func (a *api) categoryID(path string) string {
	a.t.Helper()
	var id string
	if err := a.db.QueryRow(a.t.Context(), `SELECT id::text FROM categories WHERE path=$1`, path).Scan(&id); err != nil {
		a.t.Fatalf("category %s: %v", path, err)
	}
	return id
}

func str(v any) string { return fmt.Sprint(v) }

func TestRolesAndAdminProtection(t *testing.T) {
	a := newAPI(t)
	adminID, admin := a.account("site_admin", "admin")
	customerID, customer := a.account("shopper", "customer")

	a.must(http.StatusUnauthorized, "GET", "/api/v1/admin/products", "", nil)
	a.must(http.StatusForbidden, "GET", "/api/v1/admin/products", customer, nil)
	a.must(http.StatusOK, "GET", "/api/v1/admin/products", admin, nil)

	// The old open product-creation route is gone.
	a.must(http.StatusMethodNotAllowed, "POST", "/api/v1/products", "", map[string]any{"name": "x"})

	me := a.must(http.StatusOK, "GET", "/api/v1/auth/me", admin, nil)
	var account struct{ Role string }
	me.decode(t, &account)
	if account.Role != "admin" {
		t.Fatalf("GET /auth/me should report the role, got %q", account.Role)
	}

	a.must(http.StatusForbidden, "PUT", "/api/v1/admin/customers/"+adminID+"/role", customer, map[string]string{"role": "admin"})
	a.must(http.StatusUnprocessableEntity, "PUT", "/api/v1/admin/customers/"+adminID+"/role", admin, map[string]string{"role": "customer"})
	a.must(http.StatusUnprocessableEntity, "PUT", "/api/v1/admin/customers/"+customerID+"/role", admin, map[string]string{"role": "owner"})
	a.must(http.StatusNotFound, "PUT", "/api/v1/admin/customers/00000000-0000-0000-0000-000000000001/role", admin, map[string]string{"role": "manager"})
	a.must(http.StatusOK, "PUT", "/api/v1/admin/customers/"+customerID+"/role", admin, map[string]string{"role": "manager"})
	// A manager may edit the catalog but not assign roles.
	a.must(http.StatusOK, "GET", "/api/v1/admin/categories", customer, nil)
	a.must(http.StatusForbidden, "PUT", "/api/v1/admin/customers/"+adminID+"/role", customer, map[string]string{"role": "customer"})

	// Blocked accounts lose their sessions and cannot sign in.
	if _, err := a.db.Exec(t.Context(), `UPDATE accounts SET is_blocked=true WHERE id=$1`, customerID); err != nil {
		t.Fatal(err)
	}
	a.must(http.StatusUnauthorized, "GET", "/api/v1/auth/me", customer, nil)
	a.must(http.StatusUnauthorized, "POST", "/api/v1/auth/login", "", map[string]string{"login": "shopper", "password": "correct horse battery staple"})
}

func TestCategories(t *testing.T) {
	a := newAPI(t)
	_, admin := a.account("cat_admin", "admin")

	var tree struct {
		Data []struct {
			Slug     string
			Path     string
			Children []struct{ Slug, Path string }
		}
	}
	a.must(http.StatusOK, "GET", "/api/v1/categories/tree", "", nil).decode(t, &tree)
	if len(tree.Data) != 8 || tree.Data[0].Slug != "protein" || len(tree.Data[0].Children) != 13 {
		t.Fatalf("unexpected tree: %d roots", len(tree.Data))
	}
	if tree.Data[1].Children[0].Path != "build-muscle/creatine" {
		t.Fatalf("creatine under build muscle: %+v", tree.Data[1].Children[0])
	}

	detail := a.must(http.StatusOK, "GET", "/api/v1/categories/energy-endurance/creatine", "", nil).data(t)
	crumbs := detail["breadcrumbs"].([]any)
	if len(crumbs) != 2 || str(crumbs[0].(map[string]any)["slug"]) != "energy-endurance" {
		t.Fatalf("breadcrumbs: %v", crumbs)
	}
	a.must(http.StatusNotFound, "GET", "/api/v1/categories/not-a-category", "", nil)
	a.must(http.StatusNotFound, "GET", "/api/v1/categories/Protein", "", nil)

	// Create, move and protect categories.
	created := a.must(http.StatusCreated, "POST", "/api/v1/admin/categories", admin, map[string]any{
		"name": "Plant Protein Bars", "parent_id": a.categoryID("protein/protein-bars"),
	}).data(t)
	if created["path"] != "protein/protein-bars/plant-protein-bars" {
		t.Fatalf("path: %v", created["path"])
	}
	a.must(http.StatusConflict, "POST", "/api/v1/admin/categories", admin, map[string]any{
		"name": "Plant Protein Bars", "parent_id": a.categoryID("protein/protein-bars"),
	})
	a.must(http.StatusUnprocessableEntity, "POST", "/api/v1/admin/categories", admin, map[string]any{"name": "Products"})

	barsID := a.categoryID("protein/protein-bars")
	// Moving "Protein Bars" under "Energy & Endurance" moves its child too.
	a.must(http.StatusOK, "PUT", "/api/v1/admin/categories/"+barsID, admin, map[string]any{
		"name": "Protein Bars", "slug": "protein-bars", "parent_id": a.categoryID("energy-endurance"),
	})
	a.categoryID("energy-endurance/protein-bars/plant-protein-bars")
	// A category cannot become its own descendant.
	a.must(http.StatusUnprocessableEntity, "PUT", "/api/v1/admin/categories/"+barsID, admin, map[string]any{
		"name": "Protein Bars", "parent_id": str(created["id"]),
	})
	a.must(http.StatusConflict, "DELETE", "/api/v1/admin/categories/"+barsID, admin, nil)
	a.must(http.StatusNoContent, "DELETE", "/api/v1/admin/categories/"+str(created["id"]), admin, nil)

	// Hidden categories leave the cached menu immediately.
	a.must(http.StatusOK, "PUT", "/api/v1/admin/categories/"+a.categoryID("doping-free-certified"), admin, map[string]any{
		"name": "Doping-Free Certified", "show_in_menu": false,
	})
	a.must(http.StatusOK, "GET", "/api/v1/categories/tree", "", nil).decode(t, &tree)
	if len(tree.Data) != 7 {
		t.Fatalf("hidden category still in menu: %d roots", len(tree.Data))
	}
	a.must(http.StatusNoContent, "PUT", "/api/v1/admin/categories/reorder", admin, map[string]any{
		"items": []map[string]any{{"id": a.categoryID("fitness-equipment"), "sort_order": 0}},
	})
	a.must(http.StatusOK, "GET", "/api/v1/categories/tree", "", nil).decode(t, &tree)
	if tree.Data[0].Slug != "fitness-equipment" {
		t.Fatalf("reorder not applied: first is %s", tree.Data[0].Slug)
	}
}

func TestCatalogFlow(t *testing.T) {
	a := newAPI(t)
	_, admin := a.account("shop_admin", "admin")

	brand := a.must(http.StatusCreated, "POST", "/api/v1/admin/brands", admin, map[string]any{"name": "Vyta Labs"}).data(t)
	vegan := a.must(http.StatusCreated, "POST", "/api/v1/admin/tags", admin, map[string]any{"name": "Vegan", "type": "dietary"}).data(t)
	gluten := a.must(http.StatusCreated, "POST", "/api/v1/admin/tags", admin, map[string]any{"name": "Gluten Free", "type": "dietary"}).data(t)
	a.must(http.StatusUnprocessableEntity, "POST", "/api/v1/admin/tags", admin, map[string]any{"name": "X", "type": "colour"})
	a.must(http.StatusConflict, "POST", "/api/v1/admin/tags", admin, map[string]any{"name": "Vegan", "type": "dietary"})

	var types struct {
		Data []struct{ ID, Code string }
	}
	a.must(http.StatusOK, "GET", "/api/v1/admin/option-types", admin, nil).decode(t, &types)
	if len(types.Data) != 2 || types.Data[0].Code != "size" || types.Data[1].Code != "flavor" {
		t.Fatalf("seeded option types: %+v", types.Data)
	}
	sizeType, flavorType := types.Data[0].ID, types.Data[1].ID
	size907 := a.must(http.StatusCreated, "POST", "/api/v1/admin/option-types/"+sizeType+"/values", admin, map[string]any{"value": "907 g"}).data(t)
	size2kg := a.must(http.StatusCreated, "POST", "/api/v1/admin/option-types/"+sizeType+"/values", admin, map[string]any{"value": "2 kg"}).data(t)
	banoffee := a.must(http.StatusCreated, "POST", "/api/v1/admin/option-types/"+flavorType+"/values", admin, map[string]any{"value": "Banoffee Pie", "image_url": "https://cdn.example/banoffee.png"}).data(t)
	cookies := a.must(http.StatusCreated, "POST", "/api/v1/admin/option-types/"+flavorType+"/values", admin, map[string]any{"value": "Cookies and Cream"}).data(t)

	// Product starts as a draft and is invisible to the public.
	product := a.must(http.StatusCreated, "POST", "/api/v1/admin/products", admin, map[string]any{
		"name": "Supreme Whey Protein", "brand_id": brand["id"], "short_description": "24 g protein per serving",
		"ingredients_text": "Whey protein concentrate, cocoa", "allergen_warning": "May contain traces of soya, egg and gluten.",
	}).data(t)
	productID := str(product["id"])
	if product["status"] != "draft" || product["slug"] != "supreme-whey-protein" {
		t.Fatalf("new product: %v", product)
	}
	a.must(http.StatusUnprocessableEntity, "POST", "/api/v1/admin/products", admin, map[string]any{"name": "Supreme Whey Protein"})
	a.must(http.StatusNotFound, "GET", "/api/v1/products/supreme-whey-protein", "", nil)

	// Publishing needs a priced variant and a category.
	pub := a.must(http.StatusUnprocessableEntity, "POST", "/api/v1/admin/products/"+productID+"/publish", admin, nil)
	if !strings.Contains(string(pub.body), "variants") || !strings.Contains(string(pub.body), "categories") {
		t.Fatalf("publish errors: %s", pub.body)
	}

	variantURL := "/api/v1/admin/products/" + productID + "/variants"
	v1 := a.must(http.StatusCreated, "POST", variantURL, admin, map[string]any{
		"sku": "sw-907-banoffee", "price_cents": 5285, "stock": 12, "net_weight_g": 907, "reward_points": 285,
		"servings_per_container": 30, "serving_size_text": "3 scoops (30 g)",
		"option_value_ids": []any{size907["id"], banoffee["id"]},
	}).data(t)
	if v1["is_default"] != true || v1["currency"] != "AED" || v1["sku"] != "SW-907-BANOFFEE" {
		t.Fatalf("first variant: %v", v1)
	}
	v2 := a.must(http.StatusCreated, "POST", variantURL, admin, map[string]any{
		"sku": "SW-907-COOKIES", "price_cents": 4021, "compare_at_price_cents": 5744, "stock": 0,
		"option_value_ids": []any{size907["id"], cookies["id"]},
	}).data(t)
	if v2["is_default"] != false || v2["discount_percent"] != float64(30) {
		t.Fatalf("second variant: %v", v2)
	}
	a.must(http.StatusCreated, "POST", variantURL, admin, map[string]any{
		"sku": "SW-2KG-BANOFFEE", "price_cents": 9900, "stock": 3, "option_value_ids": []any{size2kg["id"], banoffee["id"]},
	})
	// Same SKU, same option combination, two sizes at once, unknown value.
	a.must(http.StatusUnprocessableEntity, "POST", variantURL, admin, map[string]any{"sku": "SW-907-BANOFFEE", "price_cents": 1, "option_value_ids": []any{size2kg["id"], cookies["id"]}})
	a.must(http.StatusUnprocessableEntity, "POST", variantURL, admin, map[string]any{"sku": "NEW-1", "price_cents": 1, "option_value_ids": []any{banoffee["id"], size907["id"]}})
	a.must(http.StatusUnprocessableEntity, "POST", variantURL, admin, map[string]any{"sku": "NEW-2", "price_cents": 1, "option_value_ids": []any{size907["id"], size2kg["id"]}})
	a.must(http.StatusUnprocessableEntity, "POST", variantURL, admin, map[string]any{"sku": "NEW-3", "price_cents": 1, "option_value_ids": []any{"6f9619ff-8b86-d011-b42d-00cf4fc964ff"}})
	a.must(http.StatusNotFound, "POST", "/api/v1/admin/products/6f9619ff-8b86-d011-b42d-00cf4fc964ff/variants", admin, map[string]any{"sku": "NEW-4", "price_cents": 1})
	// An option value used by a variant cannot be deleted.
	a.must(http.StatusConflict, "DELETE", "/api/v1/admin/option-values/"+str(banoffee["id"]), admin, nil)

	wheyCategory := a.categoryID("protein/whey-protein")
	muscleWhey := a.categoryID("build-muscle/whey-protein")
	a.must(http.StatusOK, "PUT", "/api/v1/admin/products/"+productID+"/categories", admin, map[string]any{"category_ids": []string{wheyCategory, muscleWhey, wheyCategory}})
	a.must(http.StatusUnprocessableEntity, "PUT", "/api/v1/admin/products/"+productID+"/categories", admin, map[string]any{"category_ids": []string{"6f9619ff-8b86-d011-b42d-00cf4fc964ff"}})
	a.must(http.StatusOK, "PUT", "/api/v1/admin/products/"+productID+"/tags", admin, map[string]any{"tag_ids": []any{vegan["id"], gluten["id"]}})
	published := a.must(http.StatusOK, "POST", "/api/v1/admin/products/"+productID+"/publish", admin, nil).data(t)
	if published["status"] != "active" || published["published_at"] == nil {
		t.Fatalf("published: %v", published)
	}

	// A second, cheaper product in another category without tags.
	other := a.must(http.StatusCreated, "POST", "/api/v1/admin/products", admin, map[string]any{"name": "Creatine Monohydrate 600g"}).data(t)
	otherID := str(other["id"])
	a.must(http.StatusCreated, "POST", "/api/v1/admin/products/"+otherID+"/variants", admin, map[string]any{"sku": "CREA-600", "price_cents": 2500, "stock": 5})
	a.must(http.StatusOK, "PUT", "/api/v1/admin/products/"+otherID+"/categories", admin, map[string]any{"category_ids": []string{a.categoryID("energy-endurance/creatine")}})
	a.must(http.StatusOK, "POST", "/api/v1/admin/products/"+otherID+"/publish", admin, nil)

	// ---- public product page ----
	page := a.must(http.StatusOK, "GET", "/api/v1/products/supreme-whey-protein", "", nil).data(t)
	if page["in_stock"] != true || page["default_variant_id"] != v1["id"] || page["brand"].(map[string]any)["slug"] != "vyta-labs" {
		t.Fatalf("product page: %v", page)
	}
	options := page["options"].([]any)
	if len(options) != 2 || options[0].(map[string]any)["type"] != "size" || len(options[1].(map[string]any)["values"].([]any)) != 2 {
		t.Fatalf("options: %v", options)
	}
	for _, v := range page["variants"].([]any) {
		if _, ok := v.(map[string]any)["stock"]; ok {
			t.Fatal("public product page must not show stock numbers")
		}
	}
	byID := a.must(http.StatusOK, "GET", "/api/v1/products/"+productID, "", nil).data(t)
	if byID["slug"] != "supreme-whey-protein" {
		t.Fatal("product should also load by id")
	}

	// ---- listings, filters, sorting ----
	type list struct {
		Data []struct {
			Slug            string
			PriceCents      int64 `json:"price_cents"`
			DiscountPercent int   `json:"discount_percent"`
			InStock         bool  `json:"in_stock"`
			Currency        string
		}
		Meta struct{ Total int }
	}
	slugs := func(path string) []string {
		t.Helper()
		var l list
		a.must(http.StatusOK, "GET", path, "", nil).decode(t, &l)
		out := []string{}
		for _, p := range l.Data {
			out = append(out, p.Slug)
		}
		if l.Meta.Total != len(out) {
			t.Fatalf("%s: total %d but %d items", path, l.Meta.Total, len(out))
		}
		return out
	}
	expect := func(path string, want ...string) {
		t.Helper()
		got := slugs(path)
		if strings.Join(got, ",") != strings.Join(want, ",") {
			t.Fatalf("%s: got %v, want %v", path, got, want)
		}
	}
	expect("/api/v1/products?sort=price_asc", "creatine-monohydrate-600g", "supreme-whey-protein")
	expect("/api/v1/products?sort=price_desc", "supreme-whey-protein", "creatine-monohydrate-600g")
	expect("/api/v1/products?category=protein", "supreme-whey-protein")
	expect("/api/v1/products?category=protein/whey-protein", "supreme-whey-protein")
	expect("/api/v1/products?category=energy-endurance", "creatine-monohydrate-600g")
	expect("/api/v1/categories/build-muscle/products", "supreme-whey-protein")
	expect("/api/v1/products?tags=vegan,gluten-free", "supreme-whey-protein")
	expect("/api/v1/products?tags=vegan,keto")
	expect("/api/v1/products?brand=vyta-labs", "supreme-whey-protein")
	expect("/api/v1/products?price_max=3000", "creatine-monohydrate-600g")
	expect("/api/v1/products?q=whey", "supreme-whey-protein")
	expect("/api/v1/products?q=cocoa", "supreme-whey-protein") // ingredients are searchable
	expect("/api/v1/products?q=vyta", "supreme-whey-protein")  // so are brand names
	expect("/api/v1/products?q=100%25")
	a.must(http.StatusNotFound, "GET", "/api/v1/categories/not-real/products", "", nil)
	a.must(http.StatusUnprocessableEntity, "GET", "/api/v1/products?sort=random", "", nil)

	// The default variant sets the card price; making the discounted variant default puts
	// the product on sale.
	var l list
	a.must(http.StatusOK, "GET", "/api/v1/products?category=protein", "", nil).decode(t, &l)
	if l.Data[0].PriceCents != 5285 || l.Data[0].DiscountPercent != 0 || l.Data[0].Currency != "AED" || !l.Data[0].InStock {
		t.Fatalf("card: %+v", l.Data[0])
	}
	a.must(http.StatusOK, "PUT", "/api/v1/admin/variants/"+str(v2["id"]), admin, map[string]any{
		"sku": "SW-907-COOKIES", "price_cents": 4021, "compare_at_price_cents": 5744, "stock": 0, "is_default": true,
		"option_value_ids": []any{size907["id"], cookies["id"]},
	})
	a.must(http.StatusOK, "GET", "/api/v1/products?on_sale=true", "", nil).decode(t, &l)
	if len(l.Data) != 1 || l.Data[0].PriceCents != 4021 || l.Data[0].DiscountPercent != 30 {
		t.Fatalf("on sale: %+v", l.Data)
	}
	expect("/api/v1/products?sort=discount", "supreme-whey-protein", "creatine-monohydrate-600g")
	variants := a.must(http.StatusOK, "GET", variantURL, admin, nil)
	if strings.Count(string(variants.body), `"is_default":true`) != 1 {
		t.Fatalf("exactly one default variant expected: %s", variants.body)
	}

	// ---- facets, suggestions, availability ----
	facets := a.must(http.StatusOK, "GET", "/api/v1/products/facets", "", nil).data(t)
	if facets["total"] != float64(2) || facets["on_sale"] != float64(1) || facets["price_min_cents"] != float64(2500) {
		t.Fatalf("facets: %v", facets)
	}
	dietary := facets["tags"].(map[string]any)["dietary"].([]any)
	if len(dietary) != 2 || dietary[0].(map[string]any)["count"] != float64(1) {
		t.Fatalf("dietary facets: %v", dietary)
	}
	var sug struct {
		Data []struct{ Type, Name, Path string }
	}
	a.must(http.StatusOK, "GET", "/api/v1/search/suggest?q=crea", "", nil).decode(t, &sug)
	if len(sug.Data) < 2 || sug.Data[0].Type != "product" || sug.Data[1].Type != "category" {
		t.Fatalf("suggestions: %+v", sug.Data)
	}
	avail := a.must(http.StatusOK, "GET", "/api/v1/variants/"+str(v2["id"])+"/availability", "", nil).data(t)
	if avail["in_stock"] != false {
		t.Fatalf("availability: %v", avail)
	}
	a.must(http.StatusNotFound, "GET", "/api/v1/variants/not-a-uuid/availability", "", nil)

	// ---- updates and archiving ----
	a.must(http.StatusOK, "PUT", "/api/v1/admin/brands/"+str(brand["id"]), admin, map[string]any{"name": "Vyta Nutrition"})
	expect("/api/v1/products?q=nutrition", "supreme-whey-protein") // search follows brand renames
	a.must(http.StatusOK, "PUT", "/api/v1/admin/products/"+otherID, admin, map[string]any{"name": "Creatine Monohydrate 600g", "slug": "creatine-600"})
	a.must(http.StatusOK, "GET", "/api/v1/products/creatine-600", "", nil)
	a.must(http.StatusOK, "DELETE", "/api/v1/admin/products/"+otherID, admin, nil)
	a.must(http.StatusNotFound, "GET", "/api/v1/products/creatine-600", "", nil)
	expect("/api/v1/products", "supreme-whey-protein")
	var adminList list
	a.must(http.StatusOK, "GET", "/api/v1/admin/products?status=archived", admin, nil).decode(t, &adminList)
	if len(adminList.Data) != 1 || adminList.Data[0].Slug != "creatine-600" {
		t.Fatalf("admin archived list: %+v", adminList.Data)
	}
	adminPage := a.must(http.StatusOK, "GET", "/api/v1/admin/products/"+productID, admin, nil)
	if !strings.Contains(string(adminPage.body), `"stock":12`) {
		t.Fatalf("admin product page should show stock: %s", adminPage.body)
	}

	// Deleting a variant; deactivating the last active one hides the product publicly.
	a.must(http.StatusNoContent, "DELETE", "/api/v1/admin/variants/"+str(v1["id"]), admin, nil)
	a.must(http.StatusOK, "GET", "/api/v1/products/supreme-whey-protein", "", nil)

	// Media endpoints answer 503 when no bucket is configured.
	a.must(http.StatusServiceUnavailable, "POST", "/api/v1/admin/products/"+productID+"/media", admin, map[string]any{"object_key": "product-images/x.png"})
	a.must(http.StatusServiceUnavailable, "POST", "/api/v1/admin/media/upload-url", admin, map[string]any{"content_type": "image/png", "size_bytes": 100})

	cfg := a.must(http.StatusOK, "GET", "/api/v1/config", "", nil).data(t)
	if cfg["currency"] != "AED" {
		t.Fatalf("config: %v", cfg)
	}
	// The database refuses any currency other than AED.
	if _, err := a.db.Exec(t.Context(), `UPDATE product_variants SET currency = 'EUR'`); err == nil {
		t.Fatal("a non-AED currency must be rejected by the database")
	}
}
