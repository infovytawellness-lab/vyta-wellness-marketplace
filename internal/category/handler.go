package category

import (
	"errors"
	"log/slog"
	"net/http"
	"strings"

	"github.com/infovytawellness-lab/vyta-wellness-marketplace-backend-services/internal/httpx"
)

// Handler exposes categories over HTTP.
type Handler struct {
	svc   *Service
	guard *httpx.Guard
	log   *slog.Logger
	// products serves GET /categories/{path}/products. The catalog module provides it.
	products http.HandlerFunc
}

// NewHandler creates a category handler. products lists products and reads the category
// path from the "category" query parameter; it may be nil.
func NewHandler(svc *Service, guard *httpx.Guard, log *slog.Logger, products http.HandlerFunc) *Handler {
	return &Handler{svc: svc, guard: guard, log: log, products: products}
}

type itemResponse[T any] struct {
	Data T `json:"data"`
}

// Register mounts the category routes.
func (h *Handler) Register(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/v1/categories/tree", h.tree)
	mux.HandleFunc("GET /api/v1/categories/{path...}", h.detail)

	editors := h.guard.Require(httpx.CatalogEditors...)
	mux.HandleFunc("GET /api/v1/admin/categories", editors(h.list))
	mux.HandleFunc("POST /api/v1/admin/categories", editors(h.create))
	mux.HandleFunc("PUT /api/v1/admin/categories/reorder", editors(h.reorder))
	mux.HandleFunc("GET /api/v1/admin/categories/{id}", editors(h.get))
	mux.HandleFunc("PUT /api/v1/admin/categories/{id}", editors(h.update))
	mux.HandleFunc("DELETE /api/v1/admin/categories/{id}", editors(h.delete))
}

func (h *Handler) tree(w http.ResponseWriter, r *http.Request) {
	tree, err := h.svc.Tree(r.Context())
	if err != nil {
		h.fail(w, r, err)
		return
	}
	w.Header().Set("Cache-Control", "public, max-age=60")
	httpx.JSON(w, http.StatusOK, itemResponse[[]*Node]{Data: tree})
}

// detail serves both /categories/{path} and /categories/{path}/products. "products" is a
// reserved slug, so the suffix is never part of a real category path.
func (h *Handler) detail(w http.ResponseWriter, r *http.Request) {
	path := strings.Trim(r.PathValue("path"), "/")
	if rest, ok := strings.CutSuffix(path, "/products"); ok {
		h.categoryProducts(w, r, rest)
		return
	}
	d, err := h.svc.Detail(r.Context(), path)
	if err != nil {
		h.fail(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, itemResponse[Detail]{Data: d})
}

func (h *Handler) categoryProducts(w http.ResponseWriter, r *http.Request, path string) {
	if h.products == nil {
		httpx.Error(w, http.StatusNotFound, "not_found", "route not found")
		return
	}
	// Check the category is visible before listing, so unknown paths give 404, not an empty list.
	if _, err := h.svc.Detail(r.Context(), path); err != nil {
		h.fail(w, r, err)
		return
	}
	q := r.URL.Query()
	q.Set("category", path)
	r2 := r.Clone(r.Context())
	r2.URL.RawQuery = q.Encode()
	h.products(w, r2)
}

func (h *Handler) list(w http.ResponseWriter, r *http.Request) {
	list, err := h.svc.List(r.Context())
	if err != nil {
		h.fail(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, itemResponse[[]Category]{Data: list})
}

func (h *Handler) get(w http.ResponseWriter, r *http.Request) {
	c, err := h.svc.Get(r.Context(), r.PathValue("id"))
	if err != nil {
		h.fail(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, itemResponse[Category]{Data: c})
}

func (h *Handler) create(w http.ResponseWriter, r *http.Request) {
	var in Input
	if !h.decode(w, r, &in) {
		return
	}
	c, err := h.svc.Create(r.Context(), in)
	if err != nil {
		h.fail(w, r, err)
		return
	}
	w.Header().Set("Location", "/api/v1/admin/categories/"+c.ID)
	httpx.JSON(w, http.StatusCreated, itemResponse[Category]{Data: c})
}

func (h *Handler) update(w http.ResponseWriter, r *http.Request) {
	var in Input
	if !h.decode(w, r, &in) {
		return
	}
	c, err := h.svc.Update(r.Context(), r.PathValue("id"), in)
	if err != nil {
		h.fail(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, itemResponse[Category]{Data: c})
}

func (h *Handler) delete(w http.ResponseWriter, r *http.Request) {
	if err := h.svc.Delete(r.Context(), r.PathValue("id")); err != nil {
		h.fail(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) reorder(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Items []ReorderItem `json:"items"`
	}
	if !h.decode(w, r, &in) {
		return
	}
	if err := h.svc.Reorder(r.Context(), in.Items); err != nil {
		h.fail(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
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
		httpx.Error(w, http.StatusNotFound, "not_found", "category not found")
	case errors.Is(err, ErrConflict):
		httpx.Error(w, http.StatusConflict, "conflict", err.Error())
	case errors.Is(err, ErrInUse):
		httpx.Error(w, http.StatusConflict, "category_in_use", "remove its sub-categories and products first, or set it inactive")
	default:
		h.log.ErrorContext(r.Context(), "category request failed",
			"request_id", httpx.RequestIDFrom(r.Context()), "error", err)
		httpx.Error(w, http.StatusInternalServerError, "internal_error", "internal server error")
	}
}
