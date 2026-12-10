package storage

import (
	"errors"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/infovytawellness-lab/vyta-wellness-marketplace-backend-services/internal/config"
)

func TestPublicURLEscapesSegments(t *testing.T) {
	c := &Client{publicBase: "https://images.example.com"}
	got, ok := c.PublicURL("folder/ADONIS Protein Bar.png")
	if !ok || got != "https://images.example.com/folder/ADONIS%20Protein%20Bar.png" {
		t.Fatalf("got %q, %v", got, ok)
	}
	if _, ok := (&Client{}).PublicURL("a.png"); ok {
		t.Fatal("expected no URL without a public base")
	}
}

func TestNewDisabledWithoutSettings(t *testing.T) {
	if New(config.StorageConfig{Endpoint: "https://x.example.com"}) != nil {
		t.Fatal("expected nil client when storage is not fully configured")
	}
}

// TestLiveBucket talks to the real bucket. Run it with STORAGE_LIVE_TEST=1 and the
// STORAGE_* variables from .env loaded. STORAGE_LIVE_TEST_KEY names an existing object.
func TestLiveBucket(t *testing.T) {
	if os.Getenv("STORAGE_LIVE_TEST") != "1" {
		t.Skip("set STORAGE_LIVE_TEST=1 to test against the real bucket")
	}
	c := New(config.StorageConfig{
		Endpoint:        os.Getenv("STORAGE_ENDPOINT"),
		Region:          os.Getenv("STORAGE_REGION"),
		Bucket:          os.Getenv("STORAGE_BUCKET"),
		AccessKeyID:     os.Getenv("STORAGE_ACCESS_KEY_ID"),
		SecretAccessKey: os.Getenv("STORAGE_SECRET_ACCESS_KEY"),
	})
	if c == nil {
		t.Fatal("storage settings missing")
	}
	if key := os.Getenv("STORAGE_LIVE_TEST_KEY"); key != "" {
		info, err := c.Head(t.Context(), key)
		if err != nil {
			t.Fatalf("head %q: %v", key, err)
		}
		t.Logf("existing object: %d bytes, %s", info.Size, info.ContentType)
	}
	if _, err := c.Head(t.Context(), "does-not-exist/"+time.Now().Format("150405.000000")); !errors.Is(err, ErrNotFound) {
		t.Fatalf("missing object: want ErrNotFound, got %v", err)
	}
	up, err := c.PresignPut(t.Context(), "product-images/live-test.png", "image/png", time.Minute)
	if err != nil || up.Method != "PUT" || !strings.Contains(up.URL, "X-Amz-Signature=") {
		t.Fatalf("presign: %+v, %v", up, err)
	}
}
