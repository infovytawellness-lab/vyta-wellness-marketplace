package auth

import (
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strings"

	"github.com/infovytawellness-lab/vyta-wellness-marketplace-backend-services/internal/httpx"
)

type Handler struct {
	service *Service
	log     *slog.Logger
}

func NewHandler(service *Service, log *slog.Logger) *Handler {
	return &Handler{service: service, log: log}
}

func (h *Handler) Register(mux *http.ServeMux) {
	const prefix = "/api/v1/auth"
	mux.HandleFunc("POST "+prefix+"/register", noStore(h.register))
	mux.HandleFunc("POST "+prefix+"/login", noStore(h.login))
	mux.HandleFunc("POST "+prefix+"/logout", noStore(h.withAccount(h.logout)))
	mux.HandleFunc("GET "+prefix+"/me", noStore(h.withAccount(h.me)))
	mux.HandleFunc("PUT "+prefix+"/me/profile", noStore(h.withAccount(h.profile)))
	mux.HandleFunc("POST "+prefix+"/me/credentials", noStore(h.withAccount(h.credentials)))
	mux.HandleFunc("POST "+prefix+"/oauth/{provider}/challenge", noStore(h.loginChallenge))
	mux.HandleFunc("POST "+prefix+"/oauth/{provider}", noStore(h.socialLogin))
	mux.HandleFunc("POST "+prefix+"/me/providers/{provider}/challenge", noStore(h.withAccount(h.linkChallenge)))
	mux.HandleFunc("POST "+prefix+"/me/providers/{provider}", noStore(h.withAccount(h.link)))
	mux.HandleFunc("PUT /api/v1/admin/customers/{id}/role", noStore(h.withAccount(h.setRole)))
}

func noStore(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		next(w, r)
	}
}

func (h *Handler) withAccount(next func(http.ResponseWriter, *http.Request, Account, string)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		parts := strings.Fields(r.Header.Get("Authorization"))
		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
			h.fail(w, r, errUnauthorized)
			return
		}
		account, err := h.service.authenticate(r.Context(), parts[1])
		if err != nil {
			h.fail(w, r, err)
			return
		}
		next(w, r, account, parts[1])
	}
}

func decode(w http.ResponseWriter, r *http.Request, dst any) bool {
	r.Body = http.MaxBytesReader(w, r.Body, 32<<10)
	if err := httpx.DecodeJSON(w, r, dst); err != nil {
		httpx.Error(w, http.StatusBadRequest, "invalid_json", "expected one valid JSON request object")
		return false
	}
	return true
}

func (h *Handler) fail(w http.ResponseWriter, r *http.Request, err error) {
	var fields validationError
	switch {
	case errors.As(err, &fields):
		httpx.ValidationError(w, fields)
	case errors.Is(err, errUnauthorized):
		httpx.Error(w, http.StatusUnauthorized, "unauthorized", "invalid or expired credentials, token or challenge")
	case errors.Is(err, errConflict):
		httpx.Error(w, http.StatusConflict, "account_conflict", "account details or sign-in method already in use")
	case errors.Is(err, errNoVerifiedEmail):
		httpx.Error(w, http.StatusUnprocessableEntity, "verified_email_required", "the provider must supply a verified email to create an account")
	case errors.Is(err, errProviderDisabled):
		httpx.Error(w, http.StatusServiceUnavailable, "provider_unavailable", "this sign-in provider is not configured")
	case errors.Is(err, errIDStorageDisabled):
		httpx.Error(w, http.StatusServiceUnavailable, "profile_storage_unavailable", "Emirates ID storage is not configured")
	case errors.Is(err, errForbidden):
		httpx.Error(w, http.StatusForbidden, "forbidden", "your account is not allowed to do this")
	case errors.Is(err, errNotFound):
		httpx.Error(w, http.StatusNotFound, "not_found", "account not found")
	case errors.Is(err, errBusy):
		w.Header().Set("Retry-After", "1")
		httpx.Error(w, http.StatusTooManyRequests, "auth_busy", "try again shortly")
	default:
		// Database errors can include private field values; log only their type.
		h.log.ErrorContext(r.Context(), "auth request failed", "request_id", httpx.RequestIDFrom(r.Context()), "error_type", fmt.Sprintf("%T", err))
		httpx.Error(w, http.StatusInternalServerError, "internal_error", "internal server error")
	}
}

func (h *Handler) write(w http.ResponseWriter, r *http.Request, status int, result any, err error) {
	if err != nil {
		h.fail(w, r, err)
		return
	}
	if status == http.StatusNoContent {
		w.WriteHeader(status)
		return
	}
	httpx.JSON(w, status, result)
}

func (h *Handler) register(w http.ResponseWriter, r *http.Request) {
	var in RegisterInput
	if decode(w, r, &in) {
		result, err := h.service.register(r.Context(), in)
		h.write(w, r, http.StatusCreated, result, err)
	}
}

func (h *Handler) login(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Login    string `json:"login"`
		Password string `json:"password"`
	}
	if decode(w, r, &in) {
		result, err := h.service.login(r.Context(), in.Login, in.Password)
		h.write(w, r, http.StatusOK, result, err)
	}
}

func (h *Handler) logout(w http.ResponseWriter, r *http.Request, _ Account, token string) {
	err := h.service.repo.deleteSession(r.Context(), tokenHash(token))
	h.write(w, r, http.StatusNoContent, nil, err)
}

func (h *Handler) me(w http.ResponseWriter, _ *http.Request, a Account, _ string) {
	httpx.JSON(w, http.StatusOK, a)
}

func (h *Handler) profile(w http.ResponseWriter, r *http.Request, a Account, _ string) {
	var in ProfileInput
	if decode(w, r, &in) {
		result, err := h.service.updateProfile(r.Context(), a, in)
		h.write(w, r, http.StatusOK, result, err)
	}
}

func (h *Handler) credentials(w http.ResponseWriter, r *http.Request, a Account, _ string) {
	var in CredentialsInput
	if decode(w, r, &in) {
		result, err := h.service.addCredentials(r.Context(), a, in)
		h.write(w, r, http.StatusOK, result, err)
	}
}

func (h *Handler) setRole(w http.ResponseWriter, r *http.Request, a Account, _ string) {
	var in struct {
		Role string `json:"role"`
	}
	if a.Role != httpx.RoleAdmin {
		h.fail(w, r, errForbidden)
		return
	}
	if decode(w, r, &in) {
		result, err := h.service.setRole(r.Context(), a, r.PathValue("id"), in.Role)
		h.write(w, r, http.StatusOK, result, err)
	}
}

func providerParam(w http.ResponseWriter, r *http.Request) (string, bool) {
	provider := r.PathValue("provider")
	if provider != "google" && provider != "apple" {
		httpx.Error(w, http.StatusNotFound, "provider_not_found", "unknown sign-in provider")
		return "", false
	}
	return provider, true
}

func (h *Handler) loginChallenge(w http.ResponseWriter, r *http.Request) {
	h.linkChallenge(w, r, Account{}, "")
}

func (h *Handler) linkChallenge(w http.ResponseWriter, r *http.Request, _ Account, token string) {
	if provider, ok := providerParam(w, r); ok {
		nonce, err := h.service.challenge(r.Context(), provider, token)
		h.write(w, r, http.StatusOK, map[string]string{"nonce": nonce}, err)
	}
}

type tokenInput struct {
	IDToken string `json:"id_token"`
}

func (h *Handler) socialLogin(w http.ResponseWriter, r *http.Request) {
	provider, ok := providerParam(w, r)
	var in tokenInput
	if ok && decode(w, r, &in) {
		result, err := h.service.socialLogin(r.Context(), provider, in.IDToken)
		h.write(w, r, http.StatusOK, result, err)
	}
}

func (h *Handler) link(w http.ResponseWriter, r *http.Request, a Account, token string) {
	provider, ok := providerParam(w, r)
	var in tokenInput
	if ok && decode(w, r, &in) {
		err := h.service.link(r.Context(), a, provider, in.IDToken, token)
		h.write(w, r, http.StatusNoContent, nil, err)
	}
}
