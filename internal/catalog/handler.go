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
	svc *Service
	log *slog.Logger
}

// NewHandler creates a catalog HTTP handler.
func NewHandler(svc *Service, log *slog.Logger) *Handler {
	return &Handler{svc: svc, log: log}
}

// Register mounts the catalog routes on mux.
func (h *Handler) Register(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/v1/products", h.list)
	mux.HandleFunc("GET /api/v1/products/{id}", h.get)
	mux.HandleFunc("POST /api/v1/products", h.create)
}

type listResponse struct {
	Data []Product `json:"data"`
	Meta listMeta  `json:"meta"`
}

type listMeta struct {
	Total  int `json:"total"`
	Limit  int `json:"limit"`
	Offset int `json:"offset"`
}

type itemResponse struct {
	Data Product `json:"data"`
}

func (h *Handler) list(w http.ResponseWriter, r *http.Request) {
	limit, err1 := queryInt(r, "limit", DefaultLimit)
	offset, err2 := queryInt(r, "offset", 0)
	if err := errors.Join(err1, err2); err != nil {
		httpx.Error(w, http.StatusBadRequest, "bad_request", "limit and offset must be integers")
		return
	}

	params := ListParams{Limit: limit, Offset: offset}.Normalize()
	products, total, err := h.svc.List(r.Context(), params)
	if err != nil {
		h.internalError(w, r, err)
		return
	}

	httpx.JSON(w, http.StatusOK, listResponse{
		Data: products,
		Meta: listMeta{Total: total, Limit: params.Limit, Offset: params.Offset},
	})
}

func (h *Handler) get(w http.ResponseWriter, r *http.Request) {
	p, err := h.svc.Get(r.Context(), r.PathValue("id"))
	if errors.Is(err, ErrNotFound) {
		httpx.Error(w, http.StatusNotFound, "not_found", "product not found")
		return
	}
	if err != nil {
		h.internalError(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, itemResponse{Data: p})
}

func (h *Handler) create(w http.ResponseWriter, r *http.Request) {
	var in CreateProductInput
	if err := httpx.DecodeJSON(w, r, &in); err != nil {
		httpx.Error(w, http.StatusBadRequest, "bad_request", err.Error())
		return
	}

	p, err := h.svc.Create(r.Context(), in)
	var vErr *ValidationError
	switch {
	case errors.As(err, &vErr):
		httpx.ValidationError(w, vErr.Fields)
	case errors.Is(err, ErrConflict):
		httpx.Error(w, http.StatusConflict, "conflict", err.Error())
	case err != nil:
		h.internalError(w, r, err)
	default:
		w.Header().Set("Location", "/api/v1/products/"+p.ID)
		httpx.JSON(w, http.StatusCreated, itemResponse{Data: p})
	}
}

func (h *Handler) internalError(w http.ResponseWriter, r *http.Request, err error) {
	h.log.ErrorContext(r.Context(), "request failed",
		"request_id", httpx.RequestIDFrom(r.Context()), "error", err)
	httpx.Error(w, http.StatusInternalServerError, "internal_error", "internal server error")
}

func queryInt(r *http.Request, key string, fallback int) (int, error) {
	v := r.URL.Query().Get(key)
	if v == "" {
		return fallback, nil
	}
	return strconv.Atoi(v)
}
