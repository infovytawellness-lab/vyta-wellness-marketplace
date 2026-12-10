package catalog

import (
	"errors"
	"net/url"
	"strings"
	"testing"
)

func ptr[T any](v T) *T { return &v }

func TestDiscountPercent(t *testing.T) {
	for _, tc := range []struct {
		price     int64
		compareAt *int64
		want      int
	}{
		{4021, ptr[int64](5744), 30}, // 100% Real Whey 907 g in the screenshots
		{1723, ptr[int64](2872), 40},
		{3308, ptr[int64](5514), 40},
		{1757, ptr[int64](1952), 10},
		{5285, nil, 0},
		{5285, ptr[int64](5285), 0},
		{5285, ptr[int64](100), 0},
		{0, ptr[int64](1000), 100},
	} {
		if got := DiscountPercent(tc.price, tc.compareAt); got != tc.want {
			t.Errorf("DiscountPercent(%d, %v) = %d, want %d", tc.price, tc.compareAt, got, tc.want)
		}
	}
}

func TestSlugify(t *testing.T) {
	for in, want := range map[string]string{
		"Vitamin C 500mg":           "vitamin-c-500mg",
		"  Omega-3 & Fish Oil!  ":   "omega-3-fish-oil",
		"Supreme Whey Protein 907g": "supreme-whey-protein-907g",
		"!!!":                       "",
	} {
		if got := Slugify(in); got != want {
			t.Errorf("Slugify(%q) = %q, want %q", in, got, want)
		}
	}
}

func fields(t *testing.T, err error) map[string]string {
	t.Helper()
	var vErr *ValidationError
	if !errors.As(err, &vErr) {
		t.Fatalf("expected a validation error, got %v", err)
	}
	return vErr.Fields
}

func TestProductInputValidation(t *testing.T) {
	in := ProductInput{Name: "  Supreme Whey Protein 907g "}
	in.Normalize()
	if err := in.Validate(); err != nil || in.Slug != "supreme-whey-protein-907g" || in.Name != "Supreme Whey Protein 907g" {
		t.Fatalf("valid input rejected: %v %+v", err, in)
	}

	bad := ProductInput{Slug: "Bad Slug", BrandID: ptr("nope"), SEOTitle: strings.Repeat("x", 201)}
	bad.Normalize()
	f := fields(t, bad.Validate())
	for _, k := range []string{"name", "slug", "brand_id", "seo_title"} {
		if f[k] == "" {
			t.Errorf("expected an error for %s, got %v", k, f)
		}
	}

	reserved := ProductInput{Name: "Facets"}
	reserved.Normalize()
	if fields(t, reserved.Validate())["slug"] == "" {
		t.Fatal("the slug 'facets' must be reserved")
	}
}

func TestVariantInputValidation(t *testing.T) {
	ok := VariantInput{SKU: " sw-907-banoffee ", PriceCents: 5285, CompareAtPriceCents: ptr[int64](6000), Stock: ptr(3),
		OptionValueIDs: []string{"6F9619FF-8B86-D011-B42D-00CF4FC964FF"}}
	ok.Normalize()
	if err := ok.Validate(); err != nil {
		t.Fatalf("valid variant rejected: %v", err)
	}
	if ok.SKU != "SW-907-BANOFFEE" || ok.OptionValueIDs[0] != "6f9619ff-8b86-d011-b42d-00cf4fc964ff" {
		t.Fatalf("not normalized: %+v", ok)
	}

	bad := VariantInput{PriceCents: 5000, CompareAtPriceCents: ptr[int64](4000), Stock: ptr(-1), NetWeightG: ptr(0),
		OptionValueIDs: []string{"x"}}
	bad.Normalize()
	f := fields(t, bad.Validate())
	for _, k := range []string{"sku", "compare_at_price_cents", "stock", "net_weight_g", "option_value_ids"} {
		if f[k] == "" {
			t.Errorf("expected an error for %s, got %v", k, f)
		}
	}

	dup := VariantInput{SKU: "A", OptionValueIDs: []string{"6f9619ff-8b86-d011-b42d-00cf4fc964ff", "6F9619FF-8B86-D011-B42D-00CF4FC964FF"}}
	dup.Normalize()
	if fields(t, dup.Validate())["option_value_ids"] == "" {
		t.Fatal("repeated option values must be rejected")
	}
}

func TestParseListFilter(t *testing.T) {
	q, _ := url.ParseQuery("category=Protein/Whey-Protein&tags=vegan,gluten-free&ingredients=whey,vegan&price_min=1000&price_max=5000&on_sale=true&in_stock=1&sort=price_asc&limit=500&offset=-3")
	f, err := ParseListFilter(q, false)
	if err != nil {
		t.Fatal(err)
	}
	if f.Category != "protein/whey-protein" || len(f.Tags) != 3 || *f.PriceMin != 1000 || *f.PriceMax != 5000 ||
		!f.OnSale || !f.InStock || f.Sort != "price_asc" || f.Limit != MaxLimit || f.Offset != 0 {
		t.Fatalf("unexpected filter: %+v", f)
	}

	f, err = ParseListFilter(url.Values{"q": {"whey"}}, false)
	if err != nil || f.Sort != "relevance" {
		t.Fatalf("search should default to relevance: %+v %v", f, err)
	}
	f, _ = ParseListFilter(url.Values{"sort": {"relevance"}}, false)
	if f.Sort != "newest" {
		t.Fatalf("relevance without a search falls back to newest, got %s", f.Sort)
	}

	q, _ = url.ParseQuery("limit=x&price_min=-1&on_sale=maybe&sort=cheap&category=../etc&status=draft&price_max=1")
	_, err = ParseListFilter(q, false)
	got := fields(t, err)
	for _, k := range []string{"limit", "price_min", "on_sale", "sort", "category"} {
		if got[k] == "" {
			t.Errorf("expected an error for %s, got %v", k, got)
		}
	}
	if got["status"] != "" {
		t.Error("status is an admin-only filter and is ignored publicly")
	}
	if _, err := ParseListFilter(url.Values{"status": {"gone"}}, true); err == nil {
		t.Fatal("admin status must be validated")
	}
	if _, err := ParseListFilter(url.Values{"price_min": {"10"}, "price_max": {"5"}}, false); err == nil {
		t.Fatal("price_min above price_max must be rejected")
	}
}

func TestWhereClauseUsesPlaceholders(t *testing.T) {
	f := ListFilter{Query: "50% off_", Tags: []string{"vegan"}, Category: "protein"}.normalize()
	args := &sqlArgs{}
	clause, queryArg := f.where(args)
	if strings.Contains(clause, "vegan") || strings.Contains(clause, "50%") {
		t.Fatalf("user input must not be inlined: %s", clause)
	}
	if queryArg != "$2" || args.values[2] != `%50\% off\_%` {
		t.Fatalf("unexpected args %v (query arg %s)", args.values, queryArg)
	}
	if !strings.Contains(clause, "p.status = 'active'") {
		t.Fatal("public lists must only show active products")
	}
}

func TestProductOptionsAndDisplayVariant(t *testing.T) {
	size := VariantOption{Type: "size", TypeName: "Size", ValueID: "s1", Value: "907 g"}
	banoffee := VariantOption{Type: "flavor", TypeName: "Flavor", ValueID: "f1", Value: "Banoffee Pie"}
	cookies := VariantOption{Type: "flavor", TypeName: "Flavor", ValueID: "f2", Value: "Cookies and Cream"}
	hidden := VariantOption{Type: "flavor", TypeName: "Flavor", ValueID: "f3", Value: "Old Flavor"}
	variants := []Variant{
		{ID: "v1", PriceCents: 5285, IsActive: true, Options: []VariantOption{size, banoffee}},
		{ID: "v2", PriceCents: 4999, IsActive: true, Options: []VariantOption{size, cookies}},
		{ID: "v3", PriceCents: 100, IsActive: false, Options: []VariantOption{size, hidden}},
	}
	opts := productOptions(variants)
	if len(opts) != 2 || opts[0].Type != "size" || len(opts[0].Values) != 1 || len(opts[1].Values) != 2 {
		t.Fatalf("unexpected options: %+v", opts)
	}
	if id := displayVariant(variants); id == nil || *id != "v2" {
		t.Fatalf("cheapest active variant expected, got %v", id)
	}
	variants[0].IsDefault = true
	if id := displayVariant(variants); *id != "v1" {
		t.Fatalf("default variant expected, got %v", *id)
	}
	if displayVariant([]Variant{{ID: "x", IsActive: false}}) != nil {
		t.Fatal("no active variant means no display variant")
	}
}
