package server

import (
	"net/http"
	"strings"
	"testing"
	"time"
)

// productFixture is a published product sold in two flavors, plus a second product in the
// same category.
type productFixture struct {
	admin, productID, slug, otherID string
	vanilla, chocolate              string // option value ids
	vanillaVariant, chocVariant     string
}

func newProductFixture(t *testing.T, a *api) productFixture {
	t.Helper()
	_, admin := a.account("page_admin", "admin")
	var types struct {
		Data []struct{ ID, Code string }
	}
	a.must(http.StatusOK, "GET", "/api/v1/admin/option-types", admin, nil).decode(t, &types)
	flavorType := types.Data[1].ID
	vanilla := str(a.must(http.StatusCreated, "POST", "/api/v1/admin/option-types/"+flavorType+"/values", admin, map[string]any{"value": "French Vanilla"}).data(t)["id"])
	chocolate := str(a.must(http.StatusCreated, "POST", "/api/v1/admin/option-types/"+flavorType+"/values", admin, map[string]any{"value": "Chocolate"}).data(t)["id"])

	p := a.must(http.StatusCreated, "POST", "/api/v1/admin/products", admin, map[string]any{
		"name": "Whey Isolate 900g", "ingredients_text": "Whey protein isolate (milk)", "allergen_warning": "Contains milk.",
	}).data(t)
	id := str(p["id"])
	v1 := a.must(http.StatusCreated, "POST", "/api/v1/admin/products/"+id+"/variants", admin, map[string]any{
		"sku": "WI-VAN", "price_cents": 6000, "stock": 10, "net_weight_g": 900, "serving_size_text": "1 scoop (30 g)",
		"serving_size_g": 30, "servings_per_container": 30, "option_value_ids": []string{vanilla},
	}).data(t)
	v2 := a.must(http.StatusCreated, "POST", "/api/v1/admin/products/"+id+"/variants", admin, map[string]any{
		"sku": "WI-CHOC", "price_cents": 6200, "stock": 4, "net_weight_g": 900, "option_value_ids": []string{chocolate},
	}).data(t)
	cat := a.categoryID("protein/whey-protein")
	a.must(http.StatusOK, "PUT", "/api/v1/admin/products/"+id+"/categories", admin, map[string]any{"category_ids": []string{cat}})
	a.must(http.StatusOK, "POST", "/api/v1/admin/products/"+id+"/publish", admin, nil)

	other := a.must(http.StatusCreated, "POST", "/api/v1/admin/products", admin, map[string]any{"name": "Whey Concentrate 2kg"}).data(t)
	otherID := str(other["id"])
	a.must(http.StatusCreated, "POST", "/api/v1/admin/products/"+otherID+"/variants", admin, map[string]any{"sku": "WC-2KG", "price_cents": 9000, "stock": 3})
	a.must(http.StatusOK, "PUT", "/api/v1/admin/products/"+otherID+"/categories", admin, map[string]any{"category_ids": []string{cat}})
	a.must(http.StatusOK, "POST", "/api/v1/admin/products/"+otherID+"/publish", admin, nil)

	return productFixture{admin: admin, productID: id, slug: "whey-isolate-900g", otherID: otherID,
		vanilla: vanilla, chocolate: chocolate, vanillaVariant: str(v1["id"]), chocVariant: str(v2["id"])}
}

func variantByID(t *testing.T, page map[string]any, id string) map[string]any {
	t.Helper()
	for _, v := range page["variants"].([]any) {
		if m := v.(map[string]any); m["id"] == id {
			return m
		}
	}
	t.Fatalf("variant %s not on page", id)
	return nil
}

func TestHighlightsContentAndNutrition(t *testing.T) {
	a := newAPI(t)
	f := newProductFixture(t, a)
	admin, base := f.admin, "/api/v1/admin/products/"+f.productID

	a.must(http.StatusOK, "PUT", base+"/highlights", admin, map[string]any{"highlights": []map[string]string{
		{"value": "27 g", "label": "PROTEIN"}, {"value": "1.1 g", "label": "CARBS", "icon": "carbs"},
	}})
	a.must(http.StatusUnprocessableEntity, "PUT", base+"/highlights", admin, map[string]any{"highlights": []map[string]string{{"value": "", "label": "X"}}})
	a.must(http.StatusOK, "PUT", base+"/content", admin, map[string]any{"content": []map[string]any{
		{"type": "heading", "text": "Pure isolate"}, {"type": "text", "text": "Fast absorbing."},
	}})
	a.must(http.StatusUnprocessableEntity, "PUT", base+"/content", admin, map[string]any{"content": []map[string]any{{"type": "video"}}})
	a.must(http.StatusUnprocessableEntity, "PUT", base+"/content", admin, map[string]any{"content": map[string]any{"type": "text"}})

	page := a.must(http.StatusOK, "GET", "/api/v1/products/"+f.slug, "", nil).data(t)
	hl := page["highlights"].([]any)
	if len(hl) != 2 || hl[0].(map[string]any)["label"] != "PROTEIN" || hl[1].(map[string]any)["icon"] != "carbs" {
		t.Fatalf("highlights: %v", hl)
	}
	if c := page["content"].([]any); len(c) != 2 || c[0].(map[string]any)["type"] != "heading" {
		t.Fatalf("content: %v", page["content"])
	}

	// One general table and one for chocolate. Fat has a sub-row.
	row := func(name, unit string, serving float64, children ...map[string]any) map[string]any {
		if children == nil {
			children = []map[string]any{}
		}
		return map[string]any{"name": name, "unit": unit, "per_serving": serving, "per_100g": serving * 100 / 30, "children": children}
	}
	a.must(http.StatusOK, "PUT", base+"/nutrition", admin, map[string]any{"tables": []map[string]any{
		{"option_value_id": nil, "basis_note": "per serving", "rows": []map[string]any{
			row("Energy", "kcal", 110), row("Fat", "g", 0.4, row("of which saturates", "g", 0.2)), row("Protein", "g", 27),
		}},
		{"option_value_id": f.chocolate, "basis_note": "per serving, Chocolate flavor", "rows": []map[string]any{
			row("Energy", "kcal", 118), row("Protein", "g", 26),
		}},
	}})
	// Sub-rows cannot nest further; a flavor cannot have two tables; unknown flavor.
	a.must(http.StatusUnprocessableEntity, "PUT", base+"/nutrition", admin, map[string]any{"tables": []map[string]any{
		{"rows": []map[string]any{row("Fat", "g", 1, row("sat", "g", 1, row("deeper", "g", 1)))}}}})
	a.must(http.StatusUnprocessableEntity, "PUT", base+"/nutrition", admin, map[string]any{"tables": []map[string]any{{}, {}}})
	a.must(http.StatusUnprocessableEntity, "PUT", base+"/nutrition", admin, map[string]any{"tables": []map[string]any{
		{"option_value_id": "6f9619ff-8b86-d011-b42d-00cf4fc964ff"}}})

	// Default flavor (vanilla variant is the default) falls back to the general table.
	n := a.must(http.StatusOK, "GET", "/api/v1/products/"+f.slug+"/nutrition", "", nil).data(t)
	rows := n["rows"].([]any)
	if n["basis_note"] != "per serving" || len(rows) != 3 || n["variant_id"] != f.vanillaVariant || n["net_weight_g"] != float64(900) {
		t.Fatalf("default nutrition: %v", n)
	}
	fat := rows[1].(map[string]any)
	if fat["name"] != "Fat" || len(fat["children"].([]any)) != 1 || fat["children"].([]any)[0].(map[string]any)["name"] != "of which saturates" {
		t.Fatalf("nested rows: %v", rows)
	}
	if rows[0].(map[string]any)["name"] != "Energy" || rows[2].(map[string]any)["name"] != "Protein" {
		t.Fatalf("row order: %v", rows)
	}
	if n["ingredients_text"] != "Whey protein isolate (milk)" || n["allergen_warning"] != "Contains milk." {
		t.Fatalf("product texts: %v", n)
	}
	choc := a.must(http.StatusOK, "GET", "/api/v1/products/"+f.slug+"/nutrition?flavor="+f.chocolate, "", nil).data(t)
	if choc["flavor"] != "Chocolate" || choc["variant_id"] != f.chocVariant || len(choc["rows"].([]any)) != 2 {
		t.Fatalf("chocolate nutrition: %v", choc)
	}
	if fl := choc["available_flavors"].([]any); len(fl) != 1 || fl[0] != f.chocolate {
		t.Fatalf("available flavors: %v", fl)
	}
	a.must(http.StatusUnprocessableEntity, "GET", "/api/v1/products/"+f.slug+"/nutrition?flavor=abc", "", nil)
	a.must(http.StatusNotFound, "GET", "/api/v1/products/"+f.slug+"/nutrition?flavor=6f9619ff-8b86-d011-b42d-00cf4fc964ff", "", nil)
	admTables := a.must(http.StatusOK, "GET", base+"/nutrition", admin, nil)
	if !strings.Contains(string(admTables.body), "of which saturates") {
		t.Fatalf("admin nutrition: %s", admTables.body)
	}
}

func TestInventoryAndBatches(t *testing.T) {
	a := newAPI(t)
	f := newProductFixture(t, a)
	admin, inv := f.admin, "/api/v1/admin/inventory/"+f.vanillaVariant
	_, customer := a.account("inv_customer", "customer")
	a.must(http.StatusForbidden, "GET", "/api/v1/admin/inventory", customer, nil)

	soon := time.Now().AddDate(0, 6, 0).Format("2006-01-02")
	later := time.Now().AddDate(1, 0, 0).Format("2006-01-02")
	past := time.Now().AddDate(0, 0, -1).Format("2006-01-02")
	// Booked out of order: the earlier best-before date must be shipped first.
	a.must(http.StatusCreated, "POST", inv+"/batches", admin, map[string]any{"batch_code": "b-later", "best_before": later, "quantity": 5})
	a.must(http.StatusCreated, "POST", inv+"/batches", admin, map[string]any{"batch_code": "B-SOON", "best_before": soon, "quantity": 3})
	a.must(http.StatusCreated, "POST", inv+"/batches", admin, map[string]any{"batch_code": "B-EXPIRED", "best_before": past, "quantity": 1})
	a.must(http.StatusConflict, "POST", inv+"/batches", admin, map[string]any{"batch_code": "B-SOON", "best_before": soon, "quantity": 1})
	a.must(http.StatusUnprocessableEntity, "POST", inv+"/batches", admin, map[string]any{"batch_code": "X", "best_before": "31/12/2027", "quantity": 0})

	item := a.must(http.StatusOK, "GET", inv, admin, nil).data(t)
	if item["stock"] != float64(19) || item["next_batch_code"] != "B-SOON" || item["next_best_before"] != soon {
		t.Fatalf("after batches: %v", item)
	}
	page := a.must(http.StatusOK, "GET", "/api/v1/products/"+f.slug, "", nil).data(t)
	v := variantByID(t, page, f.vanillaVariant)
	if v["batch_code"] != "B-SOON" || v["best_before"] != soon {
		t.Fatalf("product page batch: %v", v)
	}
	if _, ok := v["reserved"]; ok {
		t.Fatal("public page must not show reserved stock")
	}

	// Removing 4 takes from the earliest best-before first (FEFO): the expired batch (1),
	// then B-SOON (3); B-LATER keeps all 5.
	item = a.must(http.StatusOK, "POST", inv+"/adjust", admin, map[string]any{"delta": -4, "reason": "adjust", "note": "damaged"}).data(t)
	if item["stock"] != float64(15) {
		t.Fatalf("after adjust: %v", item)
	}
	var batches struct {
		Data []struct {
			BatchCode string `json:"batch_code"`
			Quantity  int
			Expired   bool
		}
	}
	a.must(http.StatusOK, "GET", inv+"/batches", admin, nil).decode(t, &batches)
	got := map[string]int{}
	for _, b := range batches.Data {
		got[b.BatchCode] = b.Quantity
	}
	if got["B-EXPIRED"] != 0 || got["B-SOON"] != 0 || got["B-LATER"] != 5 || batches.Data[0].BatchCode != "B-EXPIRED" || !batches.Data[0].Expired {
		t.Fatalf("FEFO batches: %+v", batches.Data)
	}
	item = a.must(http.StatusOK, "GET", inv, admin, nil).data(t)
	if item["next_batch_code"] != "B-LATER" {
		t.Fatalf("next batch after FEFO: %v", item)
	}

	a.must(http.StatusConflict, "POST", inv+"/adjust", admin, map[string]any{"delta": -100})
	a.must(http.StatusUnprocessableEntity, "POST", inv+"/adjust", admin, map[string]any{"delta": -1, "reason": "restock"})
	a.must(http.StatusUnprocessableEntity, "POST", inv+"/adjust", admin, map[string]any{"delta": 1, "reason": "order"})
	a.must(http.StatusNotFound, "POST", "/api/v1/admin/inventory/6f9619ff-8b86-d011-b42d-00cf4fc964ff/adjust", admin, map[string]any{"delta": 1})

	// Variant edits: no stock keeps it; a new stock value goes through the ledger.
	a.must(http.StatusOK, "PUT", "/api/v1/admin/variants/"+f.vanillaVariant, admin, map[string]any{
		"sku": "WI-VAN", "price_cents": 6000, "option_value_ids": []string{f.vanilla}, "low_stock_threshold": 20})
	item = a.must(http.StatusOK, "GET", inv, admin, nil).data(t)
	if item["stock"] != float64(15) || item["low_stock"] != true || item["low_stock_threshold"] != float64(20) {
		t.Fatalf("variant edit without stock: %v", item)
	}
	a.must(http.StatusOK, "PUT", "/api/v1/admin/variants/"+f.vanillaVariant, admin, map[string]any{
		"sku": "WI-VAN", "price_cents": 6000, "stock": 40, "option_value_ids": []string{f.vanilla}})

	var moves struct {
		Data []struct {
			Delta      int
			Reason     string
			Note       string
			StockAfter int     `json:"stock_after"`
			ActorID    *string `json:"actor_id"`
		}
		Meta struct{ Total int }
	}
	a.must(http.StatusOK, "GET", inv+"/movements", admin, nil).decode(t, &moves)
	// initial stock, 3 batches, adjust, set to 40.
	if moves.Meta.Total != 6 || moves.Data[0].Delta != 25 || moves.Data[0].StockAfter != 40 || moves.Data[0].ActorID == nil {
		t.Fatalf("movements: %+v", moves)
	}
	sum := 0
	for _, m := range moves.Data {
		sum += m.Delta
	}
	if sum != 40 {
		t.Fatalf("ledger adds up to %d, want 40", sum)
	}

	var low struct {
		Data []struct {
			SKU string
		}
		Meta struct{ Total int }
	}
	a.must(http.StatusOK, "GET", "/api/v1/admin/inventory?low_stock=true", admin, nil).decode(t, &low)
	for _, it := range low.Data {
		if it.SKU == "WI-VAN" {
			t.Fatal("variant with 40 in stock and threshold 20 is not low")
		}
	}
	if low.Meta.Total != 2 { // WI-CHOC (4) and WC-2KG (3), threshold 5
		t.Fatalf("low stock list: %+v", low)
	}
	avail := a.must(http.StatusOK, "GET", "/api/v1/variants/"+f.chocVariant+"/availability", "", nil).data(t)
	if avail["in_stock"] != true || avail["low_stock"] != true {
		t.Fatalf("availability: %v", avail)
	}
}

func TestRelatedProducts(t *testing.T) {
	a := newAPI(t)
	f := newProductFixture(t, a)

	var related struct{ Data []struct{ ID string } }
	// No relations set: same-category products in stock.
	a.must(http.StatusOK, "GET", "/api/v1/products/"+f.slug+"/related", "", nil).decode(t, &related)
	if len(related.Data) != 1 || related.Data[0].ID != f.otherID {
		t.Fatalf("fallback similar: %+v", related)
	}
	a.must(http.StatusOK, "GET", "/api/v1/products/"+f.slug+"/related?type=upsell", "", nil).decode(t, &related)
	if len(related.Data) != 0 {
		t.Fatalf("upsell has no fallback: %+v", related)
	}
	a.must(http.StatusUnprocessableEntity, "GET", "/api/v1/products/"+f.slug+"/related?type=cheaper", "", nil)

	base := "/api/v1/admin/products/" + f.productID + "/relations"
	a.must(http.StatusUnprocessableEntity, "PUT", base, f.admin, map[string]any{"relations": []map[string]string{{"product_id": f.productID, "type": "similar"}}})
	a.must(http.StatusUnprocessableEntity, "PUT", base, f.admin, map[string]any{"relations": []map[string]string{{"product_id": "6f9619ff-8b86-d011-b42d-00cf4fc964ff", "type": "similar"}}})
	a.must(http.StatusOK, "PUT", base, f.admin, map[string]any{"relations": []map[string]string{{"product_id": f.otherID, "type": "upsell"}}})
	a.must(http.StatusOK, "GET", "/api/v1/products/"+f.slug+"/related?type=upsell", "", nil).decode(t, &related)
	if len(related.Data) != 1 || related.Data[0].ID != f.otherID {
		t.Fatalf("upsell: %+v", related)
	}
	var rels struct{ Data []Relation }
	a.must(http.StatusOK, "GET", base, f.admin, nil).decode(t, &rels)
	if len(rels.Data) != 1 || rels.Data[0].Type != "upsell" {
		t.Fatalf("admin relations: %+v", rels)
	}
}

// Relation mirrors catalog.Relation for decoding.
type Relation struct {
	ProductID string `json:"product_id"`
	Type      string `json:"type"`
}

func TestReviews(t *testing.T) {
	a := newAPI(t)
	f := newProductFixture(t, a)
	_, silvia := a.account("silvia", "customer")
	_, marco := a.account("marco", "customer")
	_, support := a.account("helpdesk", "support")
	reviews := "/api/v1/products/" + f.slug + "/reviews"

	a.must(http.StatusUnauthorized, "POST", reviews, "", map[string]any{"rating": 5})
	a.must(http.StatusUnprocessableEntity, "POST", reviews, silvia, map[string]any{"rating": 6})
	a.must(http.StatusUnprocessableEntity, "POST", reviews, silvia, map[string]any{"rating": 4, "scores": map[string]int{"smell": 3}})
	a.must(http.StatusUnprocessableEntity, "POST", reviews, silvia, map[string]any{"rating": 4, "variant_id": f.otherID})
	r1 := a.must(http.StatusCreated, "POST", reviews, silvia, map[string]any{
		"rating": 4, "title": "Great taste", "body": "Mixes well.", "variant_id": f.chocVariant,
		"scores": map[string]int{"flavor": 5, "dissolution": 4},
	}).data(t)
	if r1["status"] != "pending" || r1["author"] != "Test U." || r1["variant_label"] != "Chocolate" {
		t.Fatalf("new review: %v", r1)
	}
	a.must(http.StatusConflict, "POST", reviews, silvia, map[string]any{"rating": 3})

	// Pending reviews are not public and do not count.
	var list struct {
		Data []map[string]any
		Meta struct{ Total int }
	}
	a.must(http.StatusOK, "GET", reviews, "", nil).decode(t, &list)
	if list.Meta.Total != 0 {
		t.Fatalf("pending review is public: %+v", list)
	}

	a.must(http.StatusForbidden, "GET", "/api/v1/admin/reviews", marco, nil)
	var queue struct{ Data []map[string]any }
	a.must(http.StatusOK, "GET", "/api/v1/admin/reviews", support, nil).decode(t, &queue)
	if len(queue.Data) != 1 || queue.Data[0]["product_name"] != "Whey Isolate 900g" {
		t.Fatalf("moderation queue: %+v", queue)
	}
	a.must(http.StatusOK, "POST", "/api/v1/admin/reviews/"+str(r1["id"])+"/approve", support, nil)
	r2 := a.must(http.StatusCreated, "POST", reviews, marco, map[string]any{"rating": 2, "scores": map[string]int{"flavor": 2}}).data(t)
	a.must(http.StatusOK, "POST", "/api/v1/admin/reviews/"+str(r2["id"])+"/approve", f.admin, nil)

	sum := a.must(http.StatusOK, "GET", reviews+"/summary", "", nil).data(t)
	dist := sum["distribution"].(map[string]any)
	scores := sum["scores"].(map[string]any)
	if sum["average"] != float64(3) || sum["count"] != float64(2) || dist["4"] != float64(1) || dist["2"] != float64(1) || dist["5"] != float64(0) {
		t.Fatalf("summary: %v", sum)
	}
	if scores["flavor"] != 3.5 || scores["dissolution"] != float64(4) || scores["texture"] != nil {
		t.Fatalf("sub-scores: %v", scores)
	}

	a.must(http.StatusOK, "GET", reviews+"?sort=rating_desc", "", nil).decode(t, &list)
	if list.Meta.Total != 2 || list.Data[0]["rating"] != float64(4) {
		t.Fatalf("public list: %+v", list)
	}
	if _, ok := list.Data[0]["account_id"]; ok {
		t.Fatal("public reviews must not expose account ids")
	}
	a.must(http.StatusOK, "GET", reviews+"?rating=2", "", nil).decode(t, &list)
	if list.Meta.Total != 1 {
		t.Fatalf("rating filter: %+v", list)
	}

	// Helpful votes: once per account, never on your own review.
	helpful := "/api/v1/reviews/" + str(r1["id"]) + "/helpful"
	a.must(http.StatusOK, "POST", helpful, marco, nil)
	if c := a.must(http.StatusOK, "POST", helpful, marco, nil).data(t)["helpful_count"]; c != float64(1) {
		t.Fatalf("helpful twice: %v", c)
	}
	a.must(http.StatusUnprocessableEntity, "POST", helpful, silvia, nil)
	a.must(http.StatusOK, "GET", reviews+"?sort=helpful", "", nil).decode(t, &list)
	if list.Data[0]["id"] != r1["id"] || list.Data[0]["helpful_count"] != float64(1) {
		t.Fatalf("helpful sort: %+v", list.Data)
	}
	if c := a.must(http.StatusOK, "DELETE", helpful, marco, nil).data(t)["helpful_count"]; c != float64(0) {
		t.Fatalf("helpful undo: %v", c)
	}

	// Only the author edits; an edit goes back to moderation and leaves the summary.
	a.must(http.StatusForbidden, "PUT", "/api/v1/reviews/"+str(r1["id"]), marco, map[string]any{"rating": 1})
	edited := a.must(http.StatusOK, "PUT", "/api/v1/reviews/"+str(r1["id"]), silvia, map[string]any{"rating": 5}).data(t)
	if edited["status"] != "pending" {
		t.Fatalf("edited review: %v", edited)
	}
	if s := a.must(http.StatusOK, "GET", reviews+"/summary", "", nil).data(t); s["count"] != float64(1) || s["average"] != float64(2) {
		t.Fatalf("summary after edit: %v", s)
	}

	// Product cards and the product page carry the rating; filter and sort by it.
	page := a.must(http.StatusOK, "GET", "/api/v1/products/"+f.slug, "", nil).data(t)
	if page["rating_avg"] != float64(2) || page["review_count"] != float64(1) {
		t.Fatalf("product page rating: %v", page)
	}
	var cards struct{ Data []map[string]any }
	a.must(http.StatusOK, "GET", "/api/v1/products?sort=rating", "", nil).decode(t, &cards)
	if len(cards.Data) != 2 || cards.Data[0]["id"] != f.productID || cards.Data[0]["review_count"] != float64(1) {
		t.Fatalf("sort by rating: %+v", cards.Data)
	}
	a.must(http.StatusOK, "GET", "/api/v1/products?min_rating=3", "", nil).decode(t, &cards)
	if len(cards.Data) != 0 {
		t.Fatalf("min_rating: %+v", cards.Data)
	}
	a.must(http.StatusUnprocessableEntity, "GET", "/api/v1/products?min_rating=9", "", nil)

	var mine struct{ Data []map[string]any }
	a.must(http.StatusOK, "GET", "/api/v1/me/reviews", silvia, nil).decode(t, &mine)
	if len(mine.Data) != 1 || mine.Data[0]["status"] != "pending" || mine.Data[0]["product_slug"] != f.slug {
		t.Fatalf("my reviews: %+v", mine)
	}

	// Rejecting and deleting update the summary.
	a.must(http.StatusOK, "POST", "/api/v1/admin/reviews/"+str(r2["id"])+"/reject", support, nil)
	if s := a.must(http.StatusOK, "GET", reviews+"/summary", "", nil).data(t); s["count"] != float64(0) || s["average"] != float64(0) {
		t.Fatalf("summary after reject: %v", s)
	}
	a.must(http.StatusOK, "POST", "/api/v1/admin/reviews/"+str(r1["id"])+"/approve", support, nil)
	a.must(http.StatusNoContent, "DELETE", "/api/v1/reviews/"+str(r1["id"]), silvia, nil)
	if s := a.must(http.StatusOK, "GET", reviews+"/summary", "", nil).data(t); s["count"] != float64(0) {
		t.Fatalf("summary after delete: %v", s)
	}
	a.must(http.StatusNotFound, "DELETE", "/api/v1/reviews/"+str(r1["id"]), silvia, nil)
	a.must(http.StatusNotFound, "GET", "/api/v1/products/no-such-product/reviews", "", nil)
}

func TestFavorites(t *testing.T) {
	a := newAPI(t)
	f := newProductFixture(t, a)
	_, shopper := a.account("fav_shopper", "customer")

	a.must(http.StatusUnauthorized, "GET", "/api/v1/me/favorites", "", nil)
	a.must(http.StatusCreated, "POST", "/api/v1/me/favorites", shopper, map[string]string{"product_id": f.productID})
	a.must(http.StatusOK, "POST", "/api/v1/me/favorites", shopper, map[string]string{"product_id": f.productID})
	a.must(http.StatusCreated, "POST", "/api/v1/me/favorites", shopper, map[string]string{"product_id": f.otherID})
	a.must(http.StatusUnprocessableEntity, "POST", "/api/v1/me/favorites", shopper, map[string]string{"product_id": "nope"})

	draft := a.must(http.StatusCreated, "POST", "/api/v1/admin/products", f.admin, map[string]any{"name": "Secret Draft"}).data(t)
	a.must(http.StatusNotFound, "POST", "/api/v1/me/favorites", shopper, map[string]string{"product_id": str(draft["id"])})

	var favs struct {
		Data []struct{ ID string }
		Meta struct{ Total int }
	}
	a.must(http.StatusOK, "GET", "/api/v1/me/favorites", shopper, nil).decode(t, &favs)
	if favs.Meta.Total != 2 || favs.Data[0].ID != f.otherID {
		t.Fatalf("favorites (newest first): %+v", favs)
	}

	page := a.must(http.StatusOK, "GET", "/api/v1/products/"+f.slug, shopper, nil)
	if page.data(t)["is_favorite"] != true {
		t.Fatalf("is_favorite for signed-in user: %s", page.body)
	}
	if _, ok := a.must(http.StatusOK, "GET", "/api/v1/products/"+f.slug, "", nil).data(t)["is_favorite"]; ok {
		t.Fatal("anonymous product page must not include is_favorite")
	}
	// A bad token on a public page is just an anonymous visit.
	a.must(http.StatusOK, "GET", "/api/v1/products/"+f.slug, "not-a-token", nil)

	a.must(http.StatusNoContent, "DELETE", "/api/v1/me/favorites/"+f.productID, shopper, nil)
	a.must(http.StatusNoContent, "DELETE", "/api/v1/me/favorites/"+f.productID, shopper, nil)
	if a.must(http.StatusOK, "GET", "/api/v1/products/"+f.slug, shopper, nil).data(t)["is_favorite"] != false {
		t.Fatal("removed favorite still shown")
	}
	a.must(http.StatusOK, "GET", "/api/v1/me/favorites", shopper, nil).decode(t, &favs)
	if favs.Meta.Total != 1 {
		t.Fatalf("favorites after remove: %+v", favs)
	}
}
