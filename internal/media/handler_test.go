package media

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

	"github.com/infovytawellness-lab/vyta-wellness-marketplace-backend-services/internal/httpx"
	"github.com/infovytawellness-lab/vyta-wellness-marketplace-backend-services/internal/platform/storage"
)

type fakeAuth struct{}

func (fakeAuth) Authenticate(_ context.Context, token string) (httpx.Principal, error) {
	switch token {
	case "admin":
		return httpx.Principal{AccountID: "a", Role: httpx.RoleAdmin}, nil
	case "customer":
		return httpx.Principal{AccountID: "c", Role: httpx.RoleCustomer}, nil
	}
	return httpx.Principal{}, httpx.ErrUnauthorized
}

type fakePresigner struct{ lastKey, lastType string }

func (f *fakePresigner) PresignPut(_ context.Context, key, contentType string, ttl time.Duration) (storage.PresignedUpload, error) {
	f.lastKey, f.lastType = key, contentType
	return storage.PresignedUpload{URL: "https://bucket.example/" + key + "?sig=1", Method: "PUT",
		Headers: map[string]string{"Content-Type": contentType}, ExpiresAt: time.Now().Add(ttl)}, nil
}

func (f *fakePresigner) PublicURL(key string) (string, bool) {
	return "https://cdn.example/" + key, true
}

func call(t *testing.T, h *Handler, token, body string) *httptest.ResponseRecorder {
	t.Helper()
	mux := http.NewServeMux()
	h.Register(mux)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/admin/media/upload-url", strings.NewReader(body))
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	return rec
}

func TestUploadURL(t *testing.T) {
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	guard := httpx.NewGuard(fakeAuth{}, log)
	store := &fakePresigner{}
	h := NewHandler(store, guard, log)
	h.now = func() time.Time { return time.Date(2026, 12, 10, 0, 0, 0, 0, time.UTC) }

	if rec := call(t, h, "", `{}`); rec.Code != http.StatusUnauthorized {
		t.Fatalf("no token: got %d", rec.Code)
	}
	if rec := call(t, h, "customer", `{"content_type":"image/png","size_bytes":10}`); rec.Code != http.StatusForbidden {
		t.Fatalf("customer: got %d", rec.Code)
	}
	if rec := call(t, h, "admin", `{"content_type":"image/gif","size_bytes":99999999}`); rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("bad type and size: got %d %s", rec.Code, rec.Body)
	}

	rec := call(t, h, "admin", `{"content_type":"image/webp","size_bytes":2048}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("got %d %s", rec.Code, rec.Body)
	}
	var out struct{ Data UploadURL }
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(out.Data.ObjectKey, "product-images/2026/12/") || !strings.HasSuffix(out.Data.ObjectKey, ".webp") ||
		out.Data.Method != "PUT" || out.Data.PublicURL == nil || store.lastType != "image/webp" {
		t.Fatalf("unexpected response: %+v", out.Data)
	}

	unconfigured := NewHandler(nil, guard, log)
	if rec := call(t, unconfigured, "admin", `{"content_type":"image/png","size_bytes":10}`); rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("without storage: got %d", rec.Code)
	}
}
