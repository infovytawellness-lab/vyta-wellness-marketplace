package catalog

import (
	"errors"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/infovytawellness-lab/vyta-wellness-marketplace-backend-services/internal/httpx"
)

// Handler exposes the catalog over HTTP.
type Handler struct {
	svc   *Service
	guard *httpx.Guard
	log   *slog.Logger
}

// NewHandler creates a catalog HTTP handler.
func NewHandler(svc *Service, guard *httpx.Guard, log *slog.Logger) *Handler {
	return &Handler{svc: svc, guard: guard, log: log}
}

type listMeta struct {
	Total  int `json:"total"`
	Limit  int `json:"limit"`
	Offset int `json:"offset"`
}

type listResponse[T any] struct {
	Data []T      `json:"data"`
	Meta listMeta `json:"meta"`
}

type itemResponse[T any] struct {
	Data T `json:"data"`
}

// Register mounts the public and admin catalog routes.
func (h *Handler) Register(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/v1/products", h.list)
	mux.HandleFunc("GET /api/v1/products/facets", h.facets)
	mux.HandleFunc("GET /api/v1/products/{key}", h.get)
	mux.HandleFunc("GET /api/v1/products/{key}/nutrition", h.nutrition)
	mux.HandleFunc("GET /api/v1/products/{key}/related", h.related)
	mux.HandleFunc("GET /api/v1/variants/{id}/availability", h.availability)
	mux.HandleFunc("GET /api/v1/search/suggest", h.suggest)
	h.registerAdmin(mux)
}

// ListProducts serves the public product list. The category module reuses it for
// GET /categories/{path}/products.
func (h *Handler) ListProducts(w http.ResponseWriter, r *http.Request) { h.list(w, r) }

func (h *Handler) list(w http.ResponseWriter, r *http.Request) {
	h.listWith(w, r, false)
}

func (h *Handler) listWith(w http.ResponseWriter, r *http.Request, admin bool) {
	f, err := ParseListFilter(r.URL.Query(), admin)
	if err != nil {
		h.fail(w, r, err)
		return
	}
	products, total, err := h.svc.List(r.Context(), f)
	if err != nil {
		h.fail(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, listResponse[ProductSummary]{
		Data: products,
		Meta: listMeta{Total: total, Limit: f.Limit, Offset: f.Offset},
	})
}

func (h *Handler) facets(w http.ResponseWriter, r *http.Request) {
	f, err := ParseListFilter(r.URL.Query(), false)
	if err != nil {
		h.fail(w, r, err)
		return
	}
	facets, err := h.svc.Facets(r.Context(), f)
	if err != nil {
		h.fail(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, itemResponse[Facets]{Data: facets})
}

func (h *Handler) get(w http.ResponseWriter, r *http.Request) {
	// Signed-in visitors also learn whether the product is in their favorites, so the
	// response must not be shared between users by caches.
	w.Header().Add("Vary", "Authorization")
	accountID := ""
	if p, ok := h.guard.Identify(r); ok {
		accountID = p.AccountID
		w.Header().Set("Cache-Control", "private, no-store")
	}
	p, err := h.svc.GetFor(r.Context(), r.PathValue("key"), accountID)
	if err != nil {
		h.fail(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, itemResponse[Product]{Data: p})
}

func (h *Handler) nutrition(w http.ResponseWriter, r *http.Request) {
	n, err := h.svc.Nutrition(r.Context(), r.PathValue("key"), r.URL.Query().Get("flavor"))
	if err != nil {
		h.fail(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, itemResponse[Nutrition]{Data: n})
}

func (h *Handler) related(w http.ResponseWriter, r *http.Request) {
	limit := 0
	if v := r.URL.Query().Get("limit"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil {
			h.fail(w, r, fieldError("limit", "must be an integer"))
			return
		}
		limit = n
	}
	list, err := h.svc.Related(r.Context(), r.PathValue("key"), r.URL.Query().Get("type"), limit)
	if err != nil {
		h.fail(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, itemResponse[[]ProductSummary]{Data: list})
}

// ListFavorites serves GET /me/favorites for the wishlist module.
func (h *Handler) ListFavorites(w http.ResponseWriter, r *http.Request, accountID string, limit, offset int) {
	list, total, f, err := h.svc.ListFavorites(r.Context(), accountID, limit, offset)
	if err != nil {
		h.fail(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, listResponse[ProductSummary]{Data: list, Meta: listMeta{Total: total, Limit: f.Limit, Offset: f.Offset}})
}

func (h *Handler) availability(w http.ResponseWriter, r *http.Request) {
	a, err := h.svc.Availability(r.Context(), r.PathValue("id"))
	if err != nil {
		h.fail(w, r, err)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	httpx.JSON(w, http.StatusOK, itemResponse[Availability]{Data: a})
}

func (h *Handler) suggest(w http.ResponseWriter, r *http.Request) {
	list, err := h.svc.Suggest(r.Context(), r.URL.Query().Get("q"))
	if err != nil {
		h.fail(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, itemResponse[[]Suggestion]{Data: list})
}

func (h *Handler) decode(w http.ResponseWriter, r *http.Request, dst any) bool {
	if err := httpx.DecodeJSON(w, r, dst); err != nil {
		httpx.Error(w, http.StatusBadRequest, "bad_request", err.Error())
		return false
	}
	return true
}

func (h *Handler) fail(w http.ResponseWriter, r *http.Request, err error) {
	var vErr *ValidationError
	switch {
	case errors.As(err, &vErr):
		httpx.ValidationError(w, vErr.Fields)
	case errors.Is(err, ErrNotFound):
		httpx.Error(w, http.StatusNotFound, "not_found", "resource not found")
	case errors.Is(err, ErrConflict):
		httpx.Error(w, http.StatusConflict, "conflict", "a record with the same unique value already exists")
	case errors.Is(err, ErrInUse):
		httpx.Error(w, http.StatusConflict, "in_use", "it is still used by other records")
	case errors.Is(err, ErrStorageUnavailable):
		httpx.Error(w, http.StatusServiceUnavailable, "storage_unavailable", "image storage is not configured on this server")
	default:
		h.log.ErrorContext(r.Context(), "catalog request failed",
			"request_id", httpx.RequestIDFrom(r.Context()), "error", err)
		httpx.Error(w, http.StatusInternalServerError, "internal_error", "internal server error")
	}
}
