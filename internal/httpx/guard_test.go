package httpx

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
)

type fakeAuth map[string]Principal

func (f fakeAuth) Authenticate(_ context.Context, token string) (Principal, error) {
	if token == "boom" {
		return Principal{}, errors.New("database down")
	}
	p, ok := f[token]
	if !ok {
		return Principal{}, ErrUnauthorized
	}
	return p, nil
}

func TestGuardRequire(t *testing.T) {
	guard := NewGuard(fakeAuth{
		"admin-token":    {AccountID: "a1", Role: RoleAdmin},
		"customer-token": {AccountID: "c1", Role: RoleCustomer},
	}, slog.New(slog.NewTextHandler(io.Discard, nil)))

	var seen Principal
	handler := guard.Require(RoleAdmin, RoleManager)(func(w http.ResponseWriter, r *http.Request) {
		seen, _ = PrincipalFrom(r.Context())
		w.WriteHeader(http.StatusOK)
	})

	for _, tc := range []struct {
		name, header string
		want         int
	}{
		{"no header", "", http.StatusUnauthorized},
		{"wrong scheme", "Basic abc", http.StatusUnauthorized},
		{"unknown token", "Bearer nope", http.StatusUnauthorized},
		{"customer", "Bearer customer-token", http.StatusForbidden},
		{"auth error", "Bearer boom", http.StatusInternalServerError},
		{"admin", "Bearer admin-token", http.StatusOK},
	} {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/", nil)
			if tc.header != "" {
				req.Header.Set("Authorization", tc.header)
			}
			rec := httptest.NewRecorder()
			handler(rec, req)
			if rec.Code != tc.want {
				t.Fatalf("got %d, want %d (%s)", rec.Code, tc.want, rec.Body)
			}
			if rec.Header().Get("Cache-Control") != "no-store" {
				t.Fatal("guarded responses must be no-store")
			}
		})
	}
	if seen.AccountID != "a1" || seen.Role != RoleAdmin {
		t.Fatalf("principal not passed to handler: %+v", seen)
	}

	anyAccount := guard.Require()(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusNoContent) })
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("Authorization", "bearer customer-token")
	rec := httptest.NewRecorder()
	anyAccount(rec, req)
	if rec.Code != http.StatusNoContent {
		t.Fatalf("any signed-in account should pass, got %d", rec.Code)
	}
}
