package auth

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	"github.com/coreos/go-oidc/v3/oidc"
)

type identity struct {
	subject string
	email   string
	nonce   string
}

type tokenVerifier interface {
	verify(ctx context.Context, raw string) (identity, error)
}

type oidcVerifier struct {
	verifier *oidc.IDTokenVerifier
	clientID string
}

func newOIDCVerifier(issuer, jwksURL, clientID string) tokenVerifier {
	// The issuer and JWKS URL are pinned to the provider, never read from a submitted token.
	ctx := oidc.ClientContext(context.Background(), &http.Client{Timeout: 5 * time.Second})
	keys := oidc.NewRemoteKeySet(ctx, jwksURL)
	return oidcVerifier{oidc.NewVerifier(issuer, keys, &oidc.Config{
		ClientID: clientID, SupportedSigningAlgs: []string{oidc.RS256},
	}), clientID}
}

func (v oidcVerifier) verify(ctx context.Context, raw string) (identity, error) {
	token, err := v.verifier.Verify(ctx, raw)
	if err != nil || token.Subject == "" || token.IssuedAt.IsZero() || token.IssuedAt.After(time.Now().Add(time.Minute)) {
		return identity{}, errUnauthorized
	}
	var claims struct {
		Email         string          `json:"email"`
		EmailVerified json.RawMessage `json:"email_verified"`
		Party         string          `json:"azp"`
	}
	if err := token.Claims(&claims); err != nil || (claims.Party != "" && claims.Party != v.clientID) ||
		(len(token.Audience) > 1 && claims.Party != v.clientID) {
		return identity{}, errUnauthorized
	}
	// Apple can encode this claim as a JSON string; Google uses a boolean.
	email, valid := normalizeEmail(claims.Email)
	if !valid || (string(claims.EmailVerified) != `true` && string(claims.EmailVerified) != `"true"`) {
		email = ""
	}
	return identity{subject: token.Subject, email: email, nonce: token.Nonce}, nil
}
