// Package wishlist keeps each customer's favorite products (the heart on product cards).
package wishlist

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/infovytawellness-lab/vyta-wellness-marketplace-backend-services/internal/httpx"
)

// MaxFavorites is how many products one account can keep as favorites.
const MaxFavorites = 500

var (
	errNotFound = errors.New("not found")
	errFull     = errors.New("too many favorites")
)

// Repository stores favorites in PostgreSQL.
type Repository struct{ db *pgxpool.Pool }

// NewRepository creates a wishlist repository.
func NewRepository(db *pgxpool.Pool) *Repository { return &Repository{db: db} }

// Add puts a published product in an account's favorites. Adding it again changes nothing;
// added reports whether it was new.
func (r *Repository) Add(ctx context.Context, accountID, productID string) (added bool, err error) {
	err = pgx.BeginFunc(ctx, r.db, func(tx pgx.Tx) error {
		// Serialise adds per account so the limit cannot be passed by parallel requests.
		if _, err := tx.Exec(ctx, `SELECT 1 FROM accounts WHERE id = $1 FOR UPDATE`, accountID); err != nil {
			return err
		}
		var active bool
		if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM products WHERE id = $1 AND status = 'active')`,
			productID).Scan(&active); err != nil {
			return err
		}
		if !active {
			return errNotFound
		}
		var count int
		if err := tx.QueryRow(ctx, `SELECT count(*) FROM wishlist_items WHERE account_id = $1`, accountID).Scan(&count); err != nil {
			return err
		}
		tag, err := tx.Exec(ctx, `INSERT INTO wishlist_items (account_id, product_id) VALUES ($1, $2) ON CONFLICT DO NOTHING`,
			accountID, productID)
		if err != nil {
			return err
		}
		added = tag.RowsAffected() == 1
		if added && count >= MaxFavorites {
			return errFull
		}
		return nil
	})
	return added, err
}

// Remove takes a product out of an account's favorites. Removing a product that is not a
// favorite is not an error.
func (r *Repository) Remove(ctx context.Context, accountID, productID string) error {
	_, err := r.db.Exec(ctx, `DELETE FROM wishlist_items WHERE account_id = $1 AND product_id = $2`, accountID, productID)
	return err
}

// ListFunc writes one page of an account's favorite products; the catalog provides it.
type ListFunc func(w http.ResponseWriter, r *http.Request, accountID string, limit, offset int)

// Handler exposes the favorites routes.
type Handler struct {
	repo  *Repository
	guard *httpx.Guard
	list  ListFunc
	log   *slog.Logger
}

// NewHandler creates the favorites HTTP handler.
func NewHandler(repo *Repository, guard *httpx.Guard, list ListFunc, log *slog.Logger) *Handler {
	return &Handler{repo: repo, guard: guard, list: list, log: log}
}

// Register mounts the favorites routes; every route needs a signed-in account.
func (h *Handler) Register(mux *http.ServeMux) {
	user := h.guard.Require()
	mux.HandleFunc("GET /api/v1/me/favorites", user(h.get))
	mux.HandleFunc("POST /api/v1/me/favorites", user(h.add))
	mux.HandleFunc("DELETE /api/v1/me/favorites/{productId}", user(h.remove))
}

func (h *Handler) get(w http.ResponseWriter, r *http.Request) {
	bad := map[string]string{}
	limit, offset := 20, 0
	for key, dst := range map[string]*int{"limit": &limit, "offset": &offset} {
		if v := r.URL.Query().Get(key); v != "" {
			n, err := strconv.Atoi(v)
			if err != nil {
				bad[key] = "must be an integer"
				continue
			}
			*dst = n
		}
	}
	if len(bad) > 0 {
		httpx.ValidationError(w, bad)
		return
	}
	p, _ := httpx.PrincipalFrom(r.Context())
	h.list(w, r, p.AccountID, limit, offset)
}

func (h *Handler) add(w http.ResponseWriter, r *http.Request) {
	var in struct {
		ProductID string `json:"product_id"`
	}
	if err := httpx.DecodeJSON(w, r, &in); err != nil {
		httpx.Error(w, http.StatusBadRequest, "bad_request", err.Error())
		return
	}
	id, err := uuid.Parse(strings.TrimSpace(in.ProductID))
	if err != nil {
		httpx.ValidationError(w, map[string]string{"product_id": "must be a product id"})
		return
	}
	p, _ := httpx.PrincipalFrom(r.Context())
	added, err := h.repo.Add(r.Context(), p.AccountID, id.String())
	switch {
	case errors.Is(err, errNotFound):
		httpx.Error(w, http.StatusNotFound, "not_found", "product not found")
		return
	case errors.Is(err, errFull):
		httpx.ValidationError(w, map[string]string{"product_id": "you can keep at most 500 favorites"})
		return
	case err != nil:
		h.internal(w, r, err)
		return
	}
	status := http.StatusOK
	if added {
		status = http.StatusCreated
	}
	httpx.JSON(w, status, map[string]any{"data": map[string]any{"product_id": id.String(), "is_favorite": true}})
}

func (h *Handler) remove(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(r.PathValue("productId"))
	if err != nil {
		httpx.Error(w, http.StatusNotFound, "not_found", "product not found")
		return
	}
	p, _ := httpx.PrincipalFrom(r.Context())
	if err := h.repo.Remove(r.Context(), p.AccountID, id.String()); err != nil {
		h.internal(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) internal(w http.ResponseWriter, r *http.Request, err error) {
	h.log.ErrorContext(r.Context(), "favorites request failed",
		"request_id", httpx.RequestIDFrom(r.Context()), "error", err)
	httpx.Error(w, http.StatusInternalServerError, "internal_error", "internal server error")
}
