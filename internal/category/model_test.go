package category

import (
	"errors"
	"testing"
)

func TestBuildTree(t *testing.T) {
	p := func(s string) *string { return &s }
	list := []Category{
		{ID: "1", Slug: "protein", Path: "protein"},
		{ID: "2", ParentID: p("1"), Slug: "whey-protein", Path: "protein/whey-protein"},
		{ID: "3", Slug: "build-muscle", Path: "build-muscle"},
		{ID: "4", ParentID: p("3"), Slug: "creatine", Path: "build-muscle/creatine"},
		{ID: "5", ParentID: p("hidden"), Slug: "orphan", Path: "hidden/orphan"},
	}
	tree := buildTree(list)
	if len(tree) != 2 || tree[0].Slug != "protein" || len(tree[0].Children) != 1 || tree[1].Children[0].Slug != "creatine" {
		t.Fatalf("unexpected tree: %+v", tree)
	}
	if tree[0].Children[0].Children == nil {
		t.Fatal("leaf children must be an empty list, not null")
	}
}

func TestInputValidation(t *testing.T) {
	in := Input{Name: " Energy & Endurance "}
	in.normalize()
	if err := in.validate(); err != nil || in.Slug != "energy-endurance" {
		t.Fatalf("valid input rejected: %v %+v", err, in)
	}

	for _, slug := range []string{"products", "tree", "Bad Slug", "double--hyphen"} {
		bad := Input{Name: "X", Slug: slug}
		bad.normalize()
		var vErr *ValidationError
		if err := bad.validate(); !errors.As(err, &vErr) || vErr.Fields["slug"] == "" {
			t.Errorf("slug %q should be rejected, got %v", slug, err)
		}
	}

	blankParent := Input{Name: "X", ParentID: new(string)}
	blankParent.normalize()
	if blankParent.ParentID != nil {
		t.Fatal("an empty parent_id means top level")
	}
}

func TestValidPath(t *testing.T) {
	for path, want := range map[string]bool{
		"protein":               true,
		"build-muscle/creatine": true,
		"a/b/c/d":               true,
		"":                      false,
		"/protein":              false,
		"protein/":              false,
		"Protein":               false,
		"protein/../secret":     false,
		"protein/whey protein":  false,
		"protein//whey":         false,
	} {
		if got := ValidPath(path); got != want {
			t.Errorf("ValidPath(%q) = %v, want %v", path, got, want)
		}
	}
}
