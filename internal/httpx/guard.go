package httpx

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"slices"
	"strings"
)

// Account roles, from least to most privileged.
const (
	RoleCustomer = "customer"
	RoleSupport  = "support"
	RoleManager  = "manager"
	RoleAdmin    = "admin"
)

// Roles lists every valid account role.
var Roles = []string{RoleCustomer, RoleSupport, RoleManager, RoleAdmin}

// CatalogEditors may change categories, products, stock and media.
var CatalogEditors = []string{RoleAdmin, RoleManager}

// Moderators may approve and reject customer reviews.
var Moderators = []string{RoleAdmin, RoleManager, RoleSupport}

// ErrUnauthorized is returned by an Authenticator for a missing, invalid or expired token.
var ErrUnauthorized = errors.New("unauthorized")

// Principal is the signed-in account making a request.
type Principal struct {
	AccountID string
	Role      string
}

// Authenticator resolves a bearer token to the account that owns it.
type Authenticator interface {
	Authenticate(ctx context.Context, token string) (Principal, error)
}

type principalKey struct{}

// PrincipalFrom returns the signed-in account stored in ctx by Guard.Require.
func PrincipalFrom(ctx context.Context) (Principal, bool) {
	p, ok := ctx.Value(principalKey{}).(Principal)
	return p, ok
}

// WithPrincipal stores p in ctx. Handlers read it with PrincipalFrom.
func WithPrincipal(ctx context.Context, p Principal) context.Context {
	return context.WithValue(ctx, principalKey{}, p)
}

// BearerToken extracts the token from an "Authorization: Bearer <token>" header.
func BearerToken(r *http.Request) (string, bool) {
	parts := strings.Fields(r.Header.Get("Authorization"))
	if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
		return "", false
	}
	return parts[1], true
}

// Guard protects handlers that need a signed-in account.
type Guard struct {
	auth Authenticator
	log  *slog.Logger
}

// NewGuard creates a Guard that checks tokens with auth.
func NewGuard(auth Authenticator, log *slog.Logger) *Guard {
	return &Guard{auth: auth, log: log}
}

// Require lets a request through only for a signed-in account with one of roles, or any
// signed-in account when no roles are given. Missing or bad tokens get 401, other roles 403.
// Responses are marked no-store because they are account-specific.
func (g *Guard) Require(roles ...string) func(http.HandlerFunc) http.HandlerFunc {
	return func(next http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Cache-Control", "no-store")
			token, ok := BearerToken(r)
			if !ok {
				unauthorized(w)
				return
			}
			p, err := g.auth.Authenticate(r.Context(), token)
			if errors.Is(err, ErrUnauthorized) {
				unauthorized(w)
				return
			}
			if err != nil {
				g.log.ErrorContext(r.Context(), "authentication failed",
					"request_id", RequestIDFrom(r.Context()), "error", err)
				Error(w, http.StatusInternalServerError, "internal_error", "internal server error")
				return
			}
			if len(roles) > 0 && !slices.Contains(roles, p.Role) {
				Error(w, http.StatusForbidden, "forbidden", "your account is not allowed to do this")
				return
			}
			next(w, r.WithContext(WithPrincipal(r.Context(), p)))
		}
	}
}

// Identify returns the signed-in account of a request on a public route. A missing or
// invalid token simply means an anonymous visitor; it never fails the request.
func (g *Guard) Identify(r *http.Request) (Principal, bool) {
	token, ok := BearerToken(r)
	if !ok {
		return Principal{}, false
	}
	p, err := g.auth.Authenticate(r.Context(), token)
	if err != nil {
		if !errors.Is(err, ErrUnauthorized) {
			g.log.WarnContext(r.Context(), "optional authentication failed",
				"request_id", RequestIDFrom(r.Context()), "error", err)
		}
		return Principal{}, false
	}
	return p, true
}

func unauthorized(w http.ResponseWriter) {
	w.Header().Set("WWW-Authenticate", `Bearer`)
	Error(w, http.StatusUnauthorized, "unauthorized", "sign in with a valid access token")
}
