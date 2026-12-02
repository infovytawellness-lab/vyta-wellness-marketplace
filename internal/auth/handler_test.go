package auth

import (
	"bytes"
	"context"
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/coreos/go-oidc/v3/oidc"
	"github.com/go-jose/go-jose/v4"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/infovytawellness-lab/vyta-wellness-marketplace-backend-services/internal/platform/database"
)

func testSigner(t *testing.T, issuer string) (tokenVerifier, func(map[string]any) string) {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	signer, err := jose.NewSigner(jose.SigningKey{Algorithm: jose.RS256, Key: key}, nil)
	if err != nil {
		t.Fatal(err)
	}
	const clientID = "marketplace-client"
	verifier := oidcVerifier{oidc.NewVerifier(issuer, &oidc.StaticKeySet{PublicKeys: []crypto.PublicKey{&key.PublicKey}},
		&oidc.Config{ClientID: clientID, SupportedSigningAlgs: []string{oidc.RS256}}), clientID}
	return verifier, func(overrides map[string]any) string {
		t.Helper()
		now := time.Now()
		claims := map[string]any{
			"iss": issuer, "aud": clientID, "sub": "subject-1", "iat": now.Unix(),
			"exp": now.Add(time.Minute).Unix(), "email": "Member@example.com", "email_verified": true,
		}
		for k, v := range overrides {
			claims[k] = v
		}
		payload, err := json.Marshal(claims)
		if err != nil {
			t.Fatal(err)
		}
		signed, err := signer.Sign(payload)
		if err != nil {
			t.Fatal(err)
		}
		token, err := signed.CompactSerialize()
		if err != nil {
			t.Fatal(err)
		}
		return token
	}
}

func TestProviderClaims(t *testing.T) {
	v, sign := testSigner(t, "https://appleid.apple.com")
	i, err := v.verify(t.Context(), sign(map[string]any{"email_verified": "true"}))
	if err != nil || i.email != "member@example.com" || i.subject != "subject-1" {
		t.Fatalf("valid Apple claims rejected: %v", err)
	}
	for _, overrides := range []map[string]any{
		{"iss": "https://example.com"}, {"aud": "wrong-client"}, {"azp": "different-client"},
		{"aud": []string{"marketplace-client", "other"}}, {"exp": time.Now().Add(-time.Hour).Unix()},
	} {
		if _, err := v.verify(t.Context(), sign(overrides)); err == nil {
			t.Fatalf("accepted invalid claims: %v", overrides)
		}
	}
	_, foreignSign := testSigner(t, "https://appleid.apple.com")
	if _, err := v.verify(t.Context(), foreignSign(nil)); err == nil {
		t.Fatal("accepted an untrusted signing key")
	}
}

func testDatabase(t *testing.T) *pgxpool.Pool {
	t.Helper()
	url := os.Getenv("AUTH_TEST_DATABASE_URL")
	if url == "" {
		t.Skip("set AUTH_TEST_DATABASE_URL to run the PostgreSQL-backed auth tests")
	}
	base, err := pgxpool.New(t.Context(), url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(base.Close)
	schema := "auth_test_" + strings.ToLower(strings.NewReplacer("-", "a", "_", "b").Replace(randomToken()))
	if _, err := base.Exec(t.Context(), `CREATE SCHEMA `+schema); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if _, err := base.Exec(ctx, `DROP SCHEMA `+schema+` CASCADE`); err != nil {
			t.Error(err)
		}
	})
	cfg, err := pgxpool.ParseConfig(url)
	if err != nil {
		t.Fatal(err)
	}
	cfg.ConnConfig.RuntimeParams["search_path"] = schema
	db, err := pgxpool.NewWithConfig(t.Context(), cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(db.Close)
	if _, err := database.Migrate(t.Context(), db); err != nil {
		t.Fatal(err)
	}
	return db
}

func TestAccountFlows(t *testing.T) {
	db := testDatabase(t)
	svc := NewService(NewRepository(db), "", "", randomBytes(32))
	var googleSign, appleSign func(map[string]any) string
	svc.providers["google"], googleSign = testSigner(t, "https://accounts.google.com")
	svc.providers["apple"], appleSign = testSigner(t, "https://appleid.apple.com")
	mux := http.NewServeMux()
	NewHandler(svc, slog.New(slog.NewTextHandler(io.Discard, nil))).Register(mux)

	request := func(method, path, bearer string, body any, want int, dst any) {
		t.Helper()
		b, err := json.Marshal(body)
		if err != nil {
			t.Fatal(err)
		}
		r := httptest.NewRequest(method, "/api/v1/auth"+path, bytes.NewReader(b))
		if bearer != "" {
			r.Header.Set("Authorization", "Bearer "+bearer)
		}
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, r)
		if w.Code != want {
			t.Fatalf("%s %s: got %d, want %d: %s", method, path, w.Code, want, w.Body)
		}
		if w.Header().Get("Cache-Control") != "no-store" || bytes.Contains(w.Body.Bytes(), []byte("784200000000001")) ||
			bytes.Contains(w.Body.Bytes(), []byte("784-2000-0000000-1")) {
			t.Fatal("auth response exposes or permits caching sensitive data")
		}
		if dst != nil {
			if err := json.Unmarshal(w.Body.Bytes(), dst); err != nil {
				t.Fatal(err)
			}
		}
	}
	challenge := func(path, bearer string) string {
		t.Helper()
		var result map[string]string
		request("POST", path+"/challenge", bearer, nil, 200, &result)
		return result["nonce"]
	}

	profile := ProfileInput{"Ali", "Ahmed", "Dubai, UAE", "+971501234567", "784-2000-0000000-1"}
	credentials := CredentialsInput{"New_User", "a long test password"}
	var normal, loggedIn, social Session
	request("POST", "/register", "", RegisterInput{}, 422, nil)
	request("POST", "/register", "", RegisterInput{profile, credentials, "Member@Example.com"}, 201, &normal)
	if !normal.User.ProfileComplete || normal.User.Email != "member@example.com" || !normal.User.EmiratesIDOnFile {
		t.Fatal("normal registration should return a complete account")
	}
	var storedID, storedPassword []byte
	if err := db.QueryRow(t.Context(), `SELECT emirates_id_ciphertext, password_hash FROM accounts WHERE id=$1`, normal.User.ID).Scan(&storedID, &storedPassword); err != nil {
		t.Fatal(err)
	}
	if cleartext, err := svc.idCipher.Open(nil, nil, storedID, []byte(normal.User.ID)); err != nil || string(cleartext) != "784200000000001" || bytes.Contains(storedPassword, []byte(credentials.Password)) {
		t.Fatal("expected a decryptable Emirates ID and a non-plaintext password in storage")
	}
	request("POST", "/register", "", RegisterInput{profile, credentials, "other@example.com"}, 409, nil)
	request("POST", "/login", "", map[string]string{"login": "new_user", "password": "a different password"}, 401, nil)
	request("POST", "/login", "", map[string]string{"login": "New_User", "password": credentials.Password}, 200, &loggedIn)
	if loggedIn.User.ID != normal.User.ID {
		t.Fatal("username login returned a different account")
	}
	request("GET", "/me", "", nil, 401, nil)
	request("POST", "/logout", loggedIn.AccessToken, nil, 204, nil)
	request("GET", "/me", loggedIn.AccessToken, nil, 401, nil)

	const googleLogin = "/oauth/google"
	const googleLink = "/me/providers/google"
	var payload tokenInput
	payload.IDToken = googleSign(map[string]any{"nonce": challenge(googleLogin, "")})
	request("POST", googleLogin, "", payload, 409, nil) // Matching email never adds a provider.
	payload.IDToken = googleSign(map[string]any{"nonce": challenge(googleLink, normal.AccessToken)})
	request("POST", googleLogin, "", payload, 401, nil) // A link challenge cannot be used for login.
	request("POST", googleLink, normal.AccessToken, payload, 204, nil)
	request("POST", googleLink, normal.AccessToken, payload, 401, nil) // Nonce is single-use.
	payload.IDToken = googleSign(map[string]any{"sub": "new-subject", "nonce": challenge(googleLink, normal.AccessToken)})
	request("POST", googleLink, normal.AccessToken, payload, 409, nil) // Cannot replace a provider.
	payload.IDToken = googleSign(map[string]any{"nonce": challenge(googleLogin, ""), "email": "changed@example.com"})
	request("POST", googleLogin, "", payload, 200, &loggedIn)
	if loggedIn.User.ID != normal.User.ID {
		t.Fatal("linked Google login did not use the original account")
	}

	const appleLogin = "/oauth/apple"
	payload.IDToken = appleSign(map[string]any{"nonce": challenge(appleLogin, ""), "email_verified": false})
	request("POST", appleLogin, "", payload, 422, nil)
	payload.IDToken = appleSign(map[string]any{"nonce": challenge(appleLogin, ""), "email": "relay@example.com", "email_verified": "true"})
	request("POST", appleLogin, "", payload, 200, &social)
	if social.User.ProfileComplete || social.User.Username != nil || social.User.ID == normal.User.ID {
		t.Fatal("new Apple account should require profile completion")
	}
	request("POST", appleLogin, "", payload, 401, nil)
	payload.IDToken = googleSign(map[string]any{"nonce": challenge(googleLink, social.AccessToken)})
	request("POST", googleLink, social.AccessToken, payload, 409, nil) // Subject belongs to another account.
	var completed Account
	request("PUT", "/me/profile", social.AccessToken, ProfileInput{}, 422, nil)
	request("PUT", "/me/profile", social.AccessToken, profile, 200, &completed)
	if !completed.ProfileComplete || completed.ID != social.User.ID {
		t.Fatal("profile completion did not update the social account")
	}
	profile.EmiratesID = ""
	request("PUT", "/me/profile", social.AccessToken, profile, 200, &completed)
	if !completed.ProfileComplete {
		t.Fatal("profile update did not keep the Emirates ID on file")
	}
	request("POST", "/me/credentials", social.AccessToken, credentials, 409, nil)
	credentials.Username = "apple_user"
	request("POST", "/me/credentials", social.AccessToken, credentials, 200, &completed)
	request("POST", "/me/credentials", social.AccessToken, credentials, 409, nil)
	request("POST", "/login", "", map[string]string{"login": "relay@example.com", "password": credentials.Password}, 200, &loggedIn)
	if loggedIn.User.ID != social.User.ID || !loggedIn.User.ProfileComplete {
		t.Fatal("password login did not return the completed Apple account")
	}
	if _, err := db.Exec(t.Context(), `UPDATE account_sessions SET expires_at=now() WHERE token_hash=$1`, tokenHash(loggedIn.AccessToken)); err != nil {
		t.Fatal(err)
	}
	request("GET", "/me", loggedIn.AccessToken, nil, 401, nil)
}
