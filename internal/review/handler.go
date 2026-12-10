package review

import (
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"strings"

	"github.com/infovytawellness-lab/vyta-wellness-marketplace-backend-services/internal/httpx"
)

// Handler exposes reviews over HTTP.
type Handler struct {
	repo  *Repository
	guard *httpx.Guard
	log   *slog.Logger
}

// NewHandler creates the review HTTP handler.
func NewHandler(repo *Repository, guard *httpx.Guard, log *slog.Logger) *Handler {
	return &Handler{repo: repo, guard: guard, log: log}
}

// Register mounts the public, customer and moderation review routes.
func (h *Handler) Register(mux *http.ServeMux) {
	user := h.guard.Require()
	mod := h.guard.Require(httpx.Moderators...)

	mux.HandleFunc("GET /api/v1/products/{key}/reviews/summary", h.summary)
	mux.HandleFunc("GET /api/v1/products/{key}/reviews", h.list)
	mux.HandleFunc("POST /api/v1/products/{key}/reviews", user(h.create))
	mux.HandleFunc("PUT /api/v1/reviews/{id}", user(h.update))
	mux.HandleFunc("DELETE /api/v1/reviews/{id}", user(h.delete))
	mux.HandleFunc("POST /api/v1/reviews/{id}/helpful", user(h.helpful(true)))
	mux.HandleFunc("DELETE /api/v1/reviews/{id}/helpful", user(h.helpful(false)))
	mux.HandleFunc("GET /api/v1/me/reviews", user(h.mine))

	mux.HandleFunc("GET /api/v1/admin/reviews", mod(h.moderationQueue))
	mux.HandleFunc("POST /api/v1/admin/reviews/{id}/approve", mod(h.setStatus(StatusApproved)))
	mux.HandleFunc("POST /api/v1/admin/reviews/{id}/reject", mod(h.setStatus(StatusRejected)))
}

type meta struct {
	Total  int `json:"total"`
	Limit  int `json:"limit"`
	Offset int `json:"offset"`
}

// public removes what only the author and moderators may see.
func public(rv Review) Review {
	rv.AccountID, rv.Status, rv.ProductSlug, rv.ProductName = "", "", "", ""
	return rv
}

func paging(r *http.Request, bad map[string]string) (limit, offset int) {
	q := r.URL.Query()
	limit = 10
	for key, dst := range map[string]*int{"limit": &limit, "offset": &offset} {
		if v := q.Get(key); v != "" {
			n, err := strconv.Atoi(v)
			if err != nil {
				bad[key] = "must be an integer"
				continue
			}
			*dst = n
		}
	}
	if limit <= 0 {
		limit = 10
	}
	return min(limit, 50), max(offset, 0)
}

func (h *Handler) productID(w http.ResponseWriter, r *http.Request) (string, bool) {
	id, err := h.repo.PublishedProductID(r.Context(), strings.ToLower(strings.TrimSpace(r.PathValue("key"))))
	if err != nil {
		h.fail(w, r, err)
		return "", false
	}
	return id, true
}

func (h *Handler) summary(w http.ResponseWriter, r *http.Request) {
	productID, ok := h.productID(w, r)
	if !ok {
		return
	}
	s, err := h.repo.Summary(r.Context(), productID)
	if err != nil {
		h.fail(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"data": s})
}

func (h *Handler) list(w http.ResponseWriter, r *http.Request) {
	bad := map[string]string{}
	f := ListFilter{Sort: strings.TrimSpace(r.URL.Query().Get("sort"))}
	f.Limit, f.Offset = paging(r, bad)
	if v := r.URL.Query().Get("rating"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < 1 || n > 5 {
			bad["rating"] = "must be a whole number from 1 to 5"
		}
		f.Rating = n
	}
	if f.Sort == "" {
		f.Sort = "newest"
	}
	if _, ok := sortOrders[f.Sort]; !ok {
		bad["sort"] = "must be one of " + sortNames()
	}
	if len(bad) > 0 {
		httpx.ValidationError(w, bad)
		return
	}
	productID, ok := h.productID(w, r)
	if !ok {
		return
	}
	list, total, err := h.repo.ListPublic(r.Context(), productID, f)
	if err != nil {
		h.fail(w, r, err)
		return
	}
	for i := range list {
		list[i] = public(list[i])
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"data": list, "meta": meta{total, f.Limit, f.Offset}})
}

func (h *Handler) decode(w http.ResponseWriter, r *http.Request) (Input, bool) {
	var in Input
	if err := httpx.DecodeJSON(w, r, &in); err != nil {
		httpx.Error(w, http.StatusBadRequest, "bad_request", err.Error())
		return in, false
	}
	if err := in.normalize(); err != nil {
		h.fail(w, r, err)
		return in, false
	}
	return in, true
}

func (h *Handler) create(w http.ResponseWriter, r *http.Request) {
	in, ok := h.decode(w, r)
	if !ok {
		return
	}
	productID, ok := h.productID(w, r)
	if !ok {
		return
	}
	p, _ := httpx.PrincipalFrom(r.Context())
	rv, err := h.repo.Create(r.Context(), productID, p.AccountID, in)
	if err != nil {
		h.fail(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusCreated, map[string]any{"data": rv})
}

func reviewID(r *http.Request) (string, error) {
	id, ok := normalizeID(r.PathValue("id"))
	if !ok {
		return "", ErrNotFound
	}
	return id, nil
}

func (h *Handler) update(w http.ResponseWriter, r *http.Request) {
	id, err := reviewID(r)
	if err != nil {
		h.fail(w, r, err)
		return
	}
	in, ok := h.decode(w, r)
	if !ok {
		return
	}
	p, _ := httpx.PrincipalFrom(r.Context())
	rv, err := h.repo.Update(r.Context(), id, p.AccountID, in)
	if err != nil {
		h.fail(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"data": rv})
}

func (h *Handler) delete(w http.ResponseWriter, r *http.Request) {
	id, err := reviewID(r)
	if err == nil {
		p, _ := httpx.PrincipalFrom(r.Context())
		err = h.repo.Delete(r.Context(), id, p.AccountID)
	}
	if err != nil {
		h.fail(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) helpful(vote bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, err := reviewID(r)
		if err != nil {
			h.fail(w, r, err)
			return
		}
		p, _ := httpx.PrincipalFrom(r.Context())
		count, err := h.repo.SetHelpful(r.Context(), id, p.AccountID, vote)
		if err != nil {
			h.fail(w, r, err)
			return
		}
		httpx.JSON(w, http.StatusOK, map[string]any{"data": map[string]any{"review_id": id, "helpful_count": count, "voted": vote}})
	}
}

func (h *Handler) mine(w http.ResponseWriter, r *http.Request) {
	bad := map[string]string{}
	limit, offset := paging(r, bad)
	if len(bad) > 0 {
		httpx.ValidationError(w, bad)
		return
	}
	p, _ := httpx.PrincipalFrom(r.Context())
	list, total, err := h.repo.ListByAccount(r.Context(), p.AccountID, limit, offset)
	if err != nil {
		h.fail(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"data": list, "meta": meta{total, limit, offset}})
}

func (h *Handler) moderationQueue(w http.ResponseWriter, r *http.Request) {
	bad := map[string]string{}
	limit, offset := paging(r, bad)
	status := strings.TrimSpace(r.URL.Query().Get("status"))
	switch status {
	case "":
		status = StatusPending
	case "all":
		status = ""
	case StatusPending, StatusApproved, StatusRejected:
	default:
		bad["status"] = "must be pending, approved, rejected or all"
	}
	if len(bad) > 0 {
		httpx.ValidationError(w, bad)
		return
	}
	list, total, err := h.repo.ListForModeration(r.Context(), status, limit, offset)
	if err != nil {
		h.fail(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"data": list, "meta": meta{total, limit, offset}})
}

func (h *Handler) setStatus(status string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, err := reviewID(r)
		if err != nil {
			h.fail(w, r, err)
			return
		}
		rv, err := h.repo.SetStatus(r.Context(), id, status)
		if err != nil {
			h.fail(w, r, err)
			return
		}
		httpx.JSON(w, http.StatusOK, map[string]any{"data": rv})
	}
}

func (h *Handler) fail(w http.ResponseWriter, r *http.Request, err error) {
	var vErr *ValidationError
	switch {
	case errors.As(err, &vErr):
		httpx.ValidationError(w, vErr.Fields)
	case errors.Is(err, ErrNotFound):
		httpx.Error(w, http.StatusNotFound, "not_found", "resource not found")
	case errors.Is(err, ErrConflict):
		httpx.Error(w, http.StatusConflict, "conflict", "you have already reviewed this product; edit your review instead")
	case errors.Is(err, ErrForbidden):
		httpx.Error(w, http.StatusForbidden, "forbidden", "you can only change your own reviews")
	default:
		h.log.ErrorContext(r.Context(), "review request failed",
			"request_id", httpx.RequestIDFrom(r.Context()), "error", err)
		httpx.Error(w, http.StatusInternalServerError, "internal_error", "internal server error")
	}
}
