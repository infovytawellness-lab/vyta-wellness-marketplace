package catalog

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"testing"

	"github.com/infovytawellness-lab/vyta-wellness-marketplace-backend-services/internal/platform/database/dbtest"
	"github.com/infovytawellness-lab/vyta-wellness-marketplace-backend-services/internal/platform/storage"
)

type fakeStore struct {
	objects map[string]storage.ObjectInfo
	deleted []string
}

func (f *fakeStore) Head(_ context.Context, key string) (storage.ObjectInfo, error) {
	info, ok := f.objects[key]
	if !ok {
		return storage.ObjectInfo{}, storage.ErrNotFound
	}
	return info, nil
}

func (f *fakeStore) Delete(_ context.Context, key string) error {
	f.deleted = append(f.deleted, key)
	return nil
}

func (f *fakeStore) PublicURL(key string) (string, bool) { return "https://img.example/" + key, true }

func TestProductMedia(t *testing.T) {
	db := dbtest.New(t)
	ctx := t.Context()
	store := &fakeStore{objects: map[string]storage.ObjectInfo{
		"product-images/2026/12/a.png":             {Size: 2048, ContentType: "image/png"},
		"product-images/2026/12/b.webp":            {Size: 4096, ContentType: "image/webp"},
		"ADONIS Protein Bar Caramel Pistachio.png": {Size: 11062, ContentType: "image/png"},
		"product-images/huge.jpg":                  {Size: MaxImageBytes + 1, ContentType: "image/jpeg"},
		"product-images/doc.pdf":                   {Size: 100, ContentType: "application/pdf"},
	}}
	svc := NewService(NewRepository(db), store, "AED", slog.New(slog.NewTextHandler(io.Discard, nil)))

	p, err := svc.CreateProduct(ctx, ProductInput{Name: "Protein Bar"})
	if err != nil {
		t.Fatal(err)
	}
	add := func(key string) (Media, error) {
		return svc.AddMedia(ctx, p.ID, MediaInput{ObjectKey: key, AltText: "bar"})
	}

	a, err := add("product-images/2026/12/a.png")
	if err != nil || a.URL != "https://img.example/product-images/2026/12/a.png" || a.SortOrder != 0 {
		t.Fatalf("add a: %+v %v", a, err)
	}
	b, err := add("product-images/2026/12/b.webp")
	if err != nil || b.SortOrder != 1 {
		t.Fatalf("add b: %+v %v", b, err)
	}
	existing, err := add("ADONIS Protein Bar Caramel Pistachio.png")
	if err != nil {
		t.Fatalf("an image already in the bucket should attach: %v", err)
	}
	for _, key := range []string{"product-images/missing.png", "product-images/huge.jpg", "product-images/doc.pdf", "../etc/passwd"} {
		var vErr *ValidationError
		if _, err := add(key); !errors.As(err, &vErr) {
			t.Errorf("%s: expected a validation error, got %v", key, err)
		}
	}

	if _, err := svc.ReorderMedia(ctx, p.ID, []string{b.ID, a.ID}); err == nil {
		t.Fatal("reorder must list every image")
	}
	got, err := svc.ReorderMedia(ctx, p.ID, []string{existing.ID, b.ID, a.ID})
	if err != nil || got.Media[0].ID != existing.ID || got.Media[2].ID != a.ID {
		t.Fatalf("reorder: %+v %v", got.Media, err)
	}

	if err := svc.DeleteMedia(ctx, p.ID, a.ID); err != nil {
		t.Fatal(err)
	}
	if err := svc.DeleteMedia(ctx, p.ID, existing.ID); err != nil {
		t.Fatal(err)
	}
	if len(store.deleted) != 1 || store.deleted[0] != "product-images/2026/12/a.png" {
		t.Fatalf("only API uploads may be deleted from the bucket, deleted %v", store.deleted)
	}
	if err := svc.DeleteMedia(ctx, p.ID, a.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("second delete: %v", err)
	}
}
