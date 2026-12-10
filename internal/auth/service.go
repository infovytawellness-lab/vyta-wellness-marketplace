package auth

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/pbkdf2"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/infovytawellness-lab/vyta-wellness-marketplace-backend-services/internal/httpx"
)

const (
	sessionTTL         = 24 * time.Hour
	passwordSaltSize   = 16
	passwordDigestSize = 32
	passwordIterations = 600_000
)

var (
	errNoVerifiedEmail   = errors.New("provider did not supply a verified email")
	errProviderDisabled  = errors.New("provider not configured")
	errIDStorageDisabled = errors.New("Emirates ID storage not configured")
	errBusy              = errors.New("authentication busy")
	errForbidden         = errors.New("not allowed")
)

type validationError map[string]string

func (validationError) Error() string { return "invalid account input" }

type Service struct {
	repo      *Repository
	providers map[string]tokenVerifier
	idCipher  cipher.AEAD
	kdfSlots  chan struct{}
}

func NewService(repo *Repository, googleClientID, appleClientID string, encryptionKey []byte) *Service {
	s := &Service{repo: repo, providers: make(map[string]tokenVerifier), kdfSlots: make(chan struct{}, 4)}
	if googleClientID != "" {
		s.providers["google"] = newOIDCVerifier("https://accounts.google.com", "https://www.googleapis.com/oauth2/v3/certs", googleClientID)
	}
	if appleClientID != "" {
		s.providers["apple"] = newOIDCVerifier("https://appleid.apple.com", "https://appleid.apple.com/auth/keys", appleClientID)
	}
	if len(encryptionKey) == 32 {
		block, _ := aes.NewCipher(encryptionKey)
		s.idCipher, _ = cipher.NewGCMWithRandomNonce(block)
	}
	return s
}

type Session struct {
	AccessToken string    `json:"access_token"`
	TokenType   string    `json:"token_type"`
	ExpiresAt   time.Time `json:"expires_at"`
	User        Account   `json:"user"`
}

func randomToken() string { return base64.RawURLEncoding.EncodeToString(randomBytes(32)) }

func randomBytes(size int) []byte {
	b := make([]byte, size)
	rand.Read(b)
	return b
}

func tokenHash(raw string) []byte {
	hash := sha256.Sum256([]byte(raw))
	return hash[:]
}

func validToken(raw string) bool {
	if len(raw) != base64.RawURLEncoding.EncodedLen(32) {
		return false
	}
	_, err := base64.RawURLEncoding.Strict().DecodeString(raw)
	return err == nil
}

func (s *Service) session(ctx context.Context, a Account) (Session, error) {
	if a.Blocked {
		return Session{}, errUnauthorized
	}
	result := Session{AccessToken: randomToken(), TokenType: "Bearer", ExpiresAt: time.Now().UTC().Add(sessionTTL).Truncate(time.Microsecond), User: a}
	return result, s.repo.addSession(ctx, a.ID, tokenHash(result.AccessToken), result.ExpiresAt)
}

func (s *Service) authenticate(ctx context.Context, token string) (Account, error) {
	if !validToken(token) {
		return Account{}, errUnauthorized
	}
	return s.repo.bySession(ctx, tokenHash(token))
}

// Authenticate resolves a bearer token for other modules' route guards. It returns
// httpx.ErrUnauthorized for a malformed, unknown or expired token or a blocked account.
func (s *Service) Authenticate(ctx context.Context, token string) (httpx.Principal, error) {
	a, err := s.authenticate(ctx, token)
	if errors.Is(err, errUnauthorized) {
		return httpx.Principal{}, httpx.ErrUnauthorized
	}
	if err != nil {
		return httpx.Principal{}, err
	}
	return httpx.Principal{AccountID: a.ID, Role: a.Role}, nil
}

// setRole changes another account's role. Only admins may do it, and not on their own
// account, so the last admin cannot lock everyone out by accident.
func (s *Service) setRole(ctx context.Context, actor Account, id, role string) (Account, error) {
	if actor.Role != httpx.RoleAdmin {
		return Account{}, errForbidden
	}
	if _, err := uuid.Parse(id); err != nil {
		return Account{}, errNotFound
	}
	role = strings.ToLower(strings.TrimSpace(role))
	if !slices.Contains(httpx.Roles, role) {
		return Account{}, validationError{"role": "must be one of customer, support, manager, admin"}
	}
	if strings.EqualFold(id, actor.ID) {
		return Account{}, validationError{"id": "you cannot change your own role"}
	}
	return s.repo.setRole(ctx, id, role)
}

func (s *Service) derive(password string, salt []byte) ([]byte, error) {
	select {
	case s.kdfSlots <- struct{}{}:
		defer func() { <-s.kdfSlots }()
	default:
		return nil, errBusy
	}
	return pbkdf2.Key(sha256.New, password, salt, passwordIterations, passwordDigestSize)
}

func (s *Service) hashPassword(password string) ([]byte, error) {
	salt := randomBytes(passwordSaltSize)
	digest, err := s.derive(password, salt)
	return append(salt, digest...), err
}

func (s *Service) encryptID(accountID, eid string) ([]byte, error) {
	if eid == "" {
		return nil, nil
	}
	if s.idCipher == nil {
		return nil, errIDStorageDisabled
	}
	return s.idCipher.Seal(nil, nil, []byte(eid), []byte(accountID)), nil
}

func (s *Service) register(ctx context.Context, in RegisterInput) (Session, error) {
	fields := validationError{}
	// The Emirates ID can be added later via PUT /me/profile; until then profile_complete is false.
	in.ProfileInput.validate(fields, true)
	in.CredentialsInput.validate(fields)
	email, valid := normalizeEmail(in.Email)
	if !valid {
		fields["email"] = "must be a valid email address"
	}
	if len(fields) != 0 {
		return Session{}, fields
	}
	in.Email = email
	id := uuid.NewString()
	eid, err := s.encryptID(id, in.EmiratesID)
	if err != nil {
		return Session{}, err
	}
	password, err := s.hashPassword(in.Password)
	if err != nil {
		return Session{}, err
	}
	a, err := s.repo.register(ctx, id, in, password, eid)
	if err != nil {
		return Session{}, err
	}
	return s.session(ctx, a)
}

func (s *Service) login(ctx context.Context, login, password string) (Session, error) {
	login = strings.ToLower(strings.TrimSpace(login))
	if login == "" || len(login) > 254 || strings.ContainsRune(login, 0) || !validPassword(password) {
		return Session{}, errUnauthorized
	}
	a, stored, err := s.repo.byLogin(ctx, login)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return Session{}, err
	}
	validRecord := len(stored) == passwordSaltSize+passwordDigestSize
	if !validRecord {
		// Keep comparable KDF work for unknown users and accounts without a password.
		stored = make([]byte, passwordSaltSize+passwordDigestSize)
	}
	digest, err := s.derive(password, stored[:passwordSaltSize])
	if err != nil {
		return Session{}, err
	}
	if subtle.ConstantTimeCompare(digest, stored[passwordSaltSize:]) != 1 || !validRecord {
		return Session{}, errUnauthorized
	}
	return s.session(ctx, a)
}

func (s *Service) updateProfile(ctx context.Context, a Account, in ProfileInput) (Account, error) {
	fields := validationError{}
	in.validate(fields, a.EmiratesIDOnFile)
	if len(fields) != 0 {
		return Account{}, fields
	}
	eid, err := s.encryptID(a.ID, in.EmiratesID)
	if err != nil {
		return Account{}, err
	}
	return s.repo.updateProfile(ctx, a.ID, in, eid)
}

func (s *Service) addCredentials(ctx context.Context, a Account, in CredentialsInput) (Account, error) {
	if a.Username != nil {
		return Account{}, errConflict
	}
	fields := validationError{}
	in.validate(fields)
	if len(fields) != 0 {
		return Account{}, fields
	}
	password, err := s.hashPassword(in.Password)
	if err != nil {
		return Account{}, err
	}
	return s.repo.addCredentials(ctx, a.ID, in.Username, password)
}

func (s *Service) challenge(ctx context.Context, provider, sessionScope string) (string, error) {
	if s.providers[provider] == nil {
		return "", errProviderDisabled
	}
	nonce := randomToken()
	return nonce, s.repo.addChallenge(ctx, tokenHash(nonce), tokenHash(sessionScope), provider)
}

func (s *Service) socialIdentity(ctx context.Context, provider, raw, sessionScope string) (identity, error) {
	verifier := s.providers[provider]
	if verifier == nil {
		return identity{}, errProviderDisabled
	}
	if len(raw) == 0 || len(raw) > 16384 {
		return identity{}, errUnauthorized
	}
	i, err := verifier.verify(ctx, raw)
	if err != nil {
		return identity{}, err
	}
	if !validToken(i.nonce) {
		return identity{}, errUnauthorized
	}
	return i, s.repo.useChallenge(ctx, tokenHash(i.nonce), tokenHash(sessionScope), provider)
}

func (s *Service) socialLogin(ctx context.Context, provider, raw string) (Session, error) {
	i, err := s.socialIdentity(ctx, provider, raw, "")
	if err != nil {
		return Session{}, err
	}
	a, err := s.repo.byIdentity(ctx, provider, i.subject)
	if errors.Is(err, pgx.ErrNoRows) {
		if i.email == "" {
			return Session{}, errNoVerifiedEmail
		}
		a, err = s.repo.registerSocial(ctx, uuid.NewString(), i.email, provider, i.subject)
		if errors.Is(err, errConflict) {
			// A concurrent first sign-in may have created the same identity.
			if existing, lookupErr := s.repo.byIdentity(ctx, provider, i.subject); lookupErr == nil {
				a, err = existing, nil
			} else if !errors.Is(lookupErr, pgx.ErrNoRows) {
				return Session{}, lookupErr
			}
		}
	}
	if err != nil {
		return Session{}, err
	}
	return s.session(ctx, a)
}

func (s *Service) link(ctx context.Context, a Account, provider, raw, token string) error {
	i, err := s.socialIdentity(ctx, provider, raw, token)
	if err != nil {
		return err
	}
	return s.repo.link(ctx, a.ID, provider, i.subject)
}
