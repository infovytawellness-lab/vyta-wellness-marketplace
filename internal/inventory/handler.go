package inventory

import (
	"errors"
	"log/slog"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"

	"github.com/infovytawellness-lab/vyta-wellness-marketplace-backend-services/internal/httpx"
)

// AdjustInput is a manual stock change by staff.
type AdjustInput struct {
	Delta  int    `json:"delta"`
	Reason string `json:"reason"` // restock, adjust or return
	Note   string `json:"note"`
}

// ManualReasons are the reasons staff may use; order and cancel movements come from orders.
var ManualReasons = []string{ReasonRestock, ReasonAdjust, ReasonReturn}

func (in *AdjustInput) validate() map[string]string {
	in.Reason = strings.TrimSpace(in.Reason)
	in.Note = strings.TrimSpace(in.Note)
	if in.Reason == "" {
		in.Reason = ReasonAdjust
	}
	f := map[string]string{}
	if in.Delta == 0 {
		f["delta"] = "must not be zero (positive adds stock, negative removes it)"
	} else if in.Delta > 1_000_000 || in.Delta < -1_000_000 {
		f["delta"] = "is too large"
	}
	if !slices.Contains(ManualReasons, in.Reason) {
		f["reason"] = "must be restock, adjust or return"
	} else if in.Reason != ReasonAdjust && in.Delta < 0 {
		f["reason"] = "restock and return must add stock; use adjust to remove stock"
	}
	if utf8.RuneCountInString(in.Note) > 300 {
		f["note"] = "must be at most 300 characters"
	}
	return f
}

// BatchInput books a received batch.
type BatchInput struct {
	BatchCode  string `json:"batch_code"`
	BestBefore string `json:"best_before"` // YYYY-MM-DD
	Quantity   int    `json:"quantity"`

	bestBefore time.Time
}

func (in *BatchInput) validate() map[string]string {
	in.BatchCode = strings.ToUpper(strings.TrimSpace(in.BatchCode))
	f := map[string]string{}
	if in.BatchCode == "" || utf8.RuneCountInString(in.BatchCode) > 64 {
		f["batch_code"] = "is required, at most 64 characters"
	}
	d, err := time.Parse(dateLayout, strings.TrimSpace(in.BestBefore))
	if err != nil {
		f["best_before"] = "must be a date in the form YYYY-MM-DD"
	} else {
		in.bestBefore = d
	}
	if in.Quantity <= 0 || in.Quantity > 1_000_000 {
		f["quantity"] = "must be between 1 and 1000000"
	}
	return f
}

// Handler exposes the admin inventory routes.
type Handler struct {
	repo  *Repository
	guard *httpx.Guard
	log   *slog.Logger
}

// NewHandler creates the inventory HTTP handler.
func NewHandler(repo *Repository, guard *httpx.Guard, log *slog.Logger) *Handler {
	return &Handler{repo: repo, guard: guard, log: log}
}

// Register mounts the inventory routes. Only catalog editors may use them.
func (h *Handler) Register(mux *http.ServeMux) {
	ed := h.guard.Require(httpx.CatalogEditors...)
	const p = "/api/v1/admin/inventory"
	mux.HandleFunc("GET "+p, ed(h.list))
	mux.HandleFunc("GET "+p+"/{variantId}", ed(h.get))
	mux.HandleFunc("POST "+p+"/{variantId}/adjust", ed(h.adjust))
	mux.HandleFunc("GET "+p+"/{variantId}/batches", ed(h.batches))
	mux.HandleFunc("POST "+p+"/{variantId}/batches", ed(h.addBatch))
	mux.HandleFunc("GET "+p+"/{variantId}/movements", ed(h.movements))
}

type meta struct {
	Total  int `json:"total"`
	Limit  int `json:"limit"`
	Offset int `json:"offset"`
}

func paging(r *http.Request, bad map[string]string) (limit, offset int) {
	limit, offset = 50, 0
	q := r.URL.Query()
	if v := q.Get("limit"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil {
			bad["limit"] = "must be an integer"
		}
		limit = n
	}
	if v := q.Get("offset"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil {
			bad["offset"] = "must be an integer"
		}
		offset = n
	}
	if limit <= 0 {
		limit = 50
	}
	return min(limit, 200), max(offset, 0)
}

func variantID(r *http.Request) (string, bool) {
	id, err := uuid.Parse(r.PathValue("variantId"))
	if err != nil {
		return "", false
	}
	return id.String(), true
}

func (h *Handler) list(w http.ResponseWriter, r *http.Request) {
	bad := map[string]string{}
	f := ListFilter{Query: strings.TrimSpace(r.URL.Query().Get("q"))}
	f.Limit, f.Offset = paging(r, bad)
	if v := r.URL.Query().Get("low_stock"); v != "" {
		b, err := strconv.ParseBool(v)
		if err != nil {
			bad["low_stock"] = "must be true or false"
		}
		f.LowStock = b
	}
	if utf8.RuneCountInString(f.Query) > 200 {
		bad["q"] = "must be at most 200 characters"
	}
	if len(bad) > 0 {
		httpx.ValidationError(w, bad)
		return
	}
	items, total, err := h.repo.List(r.Context(), f)
	if err != nil {
		h.fail(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"data": items, "meta": meta{total, f.Limit, f.Offset}})
}

func (h *Handler) get(w http.ResponseWriter, r *http.Request) {
	id, ok := variantID(r)
	if !ok {
		h.fail(w, r, ErrNotFound)
		return
	}
	it, err := h.repo.Get(r.Context(), id)
	if err != nil {
		h.fail(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"data": it})
}

func (h *Handler) adjust(w http.ResponseWriter, r *http.Request) {
	id, ok := variantID(r)
	if !ok {
		h.fail(w, r, ErrNotFound)
		return
	}
	var in AdjustInput
	if err := httpx.DecodeJSON(w, r, &in); err != nil {
		httpx.Error(w, http.StatusBadRequest, "bad_request", err.Error())
		return
	}
	if bad := in.validate(); len(bad) > 0 {
		httpx.ValidationError(w, bad)
		return
	}
	if err := h.repo.Adjust(r.Context(), Change{VariantID: id, Delta: in.Delta, Reason: in.Reason, Note: in.Note}); err != nil {
		h.fail(w, r, err)
		return
	}
	h.get(w, r)
}

func (h *Handler) batches(w http.ResponseWriter, r *http.Request) {
	id, ok := variantID(r)
	if !ok {
		h.fail(w, r, ErrNotFound)
		return
	}
	list, err := h.repo.Batches(r.Context(), id)
	if err != nil {
		h.fail(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"data": list})
}

func (h *Handler) addBatch(w http.ResponseWriter, r *http.Request) {
	id, ok := variantID(r)
	if !ok {
		h.fail(w, r, ErrNotFound)
		return
	}
	var in BatchInput
	if err := httpx.DecodeJSON(w, r, &in); err != nil {
		httpx.Error(w, http.StatusBadRequest, "bad_request", err.Error())
		return
	}
	if bad := in.validate(); len(bad) > 0 {
		httpx.ValidationError(w, bad)
		return
	}
	b, err := h.repo.AddBatch(r.Context(), id, in)
	if err != nil {
		h.fail(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusCreated, map[string]any{"data": b})
}

func (h *Handler) movements(w http.ResponseWriter, r *http.Request) {
	id, ok := variantID(r)
	if !ok {
		h.fail(w, r, ErrNotFound)
		return
	}
	bad := map[string]string{}
	limit, offset := paging(r, bad)
	if len(bad) > 0 {
		httpx.ValidationError(w, bad)
		return
	}
	list, total, err := h.repo.Movements(r.Context(), id, limit, offset)
	if err != nil {
		h.fail(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"data": list, "meta": meta{total, limit, offset}})
}

func (h *Handler) fail(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, ErrNotFound):
		httpx.Error(w, http.StatusNotFound, "not_found", "variant not found")
	case errors.Is(err, ErrInsufficientStock):
		httpx.Error(w, http.StatusConflict, "insufficient_stock", "stock cannot go below zero or below the quantity reserved for orders")
	case errors.Is(err, ErrConflict):
		httpx.Error(w, http.StatusConflict, "conflict", "this variant already has a batch with that code")
	default:
		h.log.ErrorContext(r.Context(), "inventory request failed",
			"request_id", httpx.RequestIDFrom(r.Context()), "error", err)
		httpx.Error(w, http.StatusInternalServerError, "internal_error", "internal server error")
	}
}
