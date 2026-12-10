package storage

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net/http"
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
	if os.Getenv("STORAGE_LIVE_TEST_WRITE") != "1" {
		return
	}

	// Full upload flow, as the admin app does it: PUT the file to the pre-signed URL,
	// then check it exists with the right type and size, then delete it.
	key := "product-images/_healthcheck/" + time.Now().UTC().Format("20060102T150405.000000000") + ".png"
	up, err = c.PresignPut(t.Context(), key, "image/png", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	png := []byte("\x89PNG\r\n\x1a\nlive-test")
	req, err := http.NewRequestWithContext(t.Context(), up.Method, up.URL, bytes.NewReader(png))
	if err != nil {
		t.Fatal(err)
	}
	for k, v := range up.Headers {
		req.Header.Set(k, v)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("upload to pre-signed URL: %d %s", resp.StatusCode, body)
	}
	t.Cleanup(func() {
		if err := c.Delete(context.Background(), key); err != nil {
			t.Errorf("cleanup: %v", err)
		}
	})
	info, err := c.Head(t.Context(), key)
	if err != nil || info.ContentType != "image/png" || info.Size != int64(len(png)) {
		t.Fatalf("uploaded object: %+v %v", info, err)
	}
	t.Logf("pre-signed upload OK: %s (%d bytes, %s)", key, info.Size, info.ContentType)
}
