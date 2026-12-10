// Package server wires routes and middleware into an http.Server.
package server

import (
	"log/slog"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/infovytawellness-lab/vyta-wellness-marketplace-backend-services/internal/auth"
	"github.com/infovytawellness-lab/vyta-wellness-marketplace-backend-services/internal/catalog"
	"github.com/infovytawellness-lab/vyta-wellness-marketplace-backend-services/internal/category"
	"github.com/infovytawellness-lab/vyta-wellness-marketplace-backend-services/internal/config"
	"github.com/infovytawellness-lab/vyta-wellness-marketplace-backend-services/internal/health"
	"github.com/infovytawellness-lab/vyta-wellness-marketplace-backend-services/internal/httpx"
	"github.com/infovytawellness-lab/vyta-wellness-marketplace-backend-services/internal/inventory"
	"github.com/infovytawellness-lab/vyta-wellness-marketplace-backend-services/internal/media"
	"github.com/infovytawellness-lab/vyta-wellness-marketplace-backend-services/internal/platform/storage"
	"github.com/infovytawellness-lab/vyta-wellness-marketplace-backend-services/internal/review"
	"github.com/infovytawellness-lab/vyta-wellness-marketplace-backend-services/internal/site"
	"github.com/infovytawellness-lab/vyta-wellness-marketplace-backend-services/internal/wishlist"
)

// New builds the HTTP server with all routes registered.
func New(cfg config.Config, log *slog.Logger, db *pgxpool.Pool) *http.Server {
	handler := httpx.Chain(Routes(cfg, log, db),
		httpx.RequestID,
		httpx.Logger(log),
		httpx.Recoverer(log),
		httpx.CORS(cfg.CORSAllowedOrigins),
	)

	return &http.Server{
		Addr:              cfg.HTTPAddr,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
		ErrorLog:          slog.NewLogLogger(log.Handler(), slog.LevelError),
	}
}

// Routes registers every module on a new mux. Tests use it to exercise the real routing.
func Routes(cfg config.Config, log *slog.Logger, db *pgxpool.Pool) *http.ServeMux {
	mux := http.NewServeMux()

	authService := auth.NewService(auth.NewRepository(db), cfg.GoogleClientID, cfg.AppleClientID, cfg.EmiratesIDKey)
	guard := httpx.NewGuard(authService, log)

	// A nil *storage.Client must not be stored in an interface, or nil checks would fail.
	var objectStore catalog.ObjectStore
	var presigner media.Presigner
	if client := storage.New(cfg.Storage); client != nil {
		objectStore, presigner = client, client
	}

	catalogHandler := catalog.NewHandler(catalog.NewService(catalog.NewRepository(db), objectStore, config.Currency, log), guard, log)

	health.NewHandler(db).Register(mux)
	site.NewHandler(config.Currency).Register(mux)
	auth.NewHandler(authService, log).Register(mux)
	category.NewHandler(category.NewService(category.NewRepository(db)), guard, log, catalogHandler.ListProducts).Register(mux)
	catalogHandler.Register(mux)
	media.NewHandler(presigner, guard, log).Register(mux)
	inventory.NewHandler(inventory.NewRepository(db), guard, log).Register(mux)
	review.NewHandler(review.NewRepository(db), guard, log).Register(mux)
	wishlist.NewHandler(wishlist.NewRepository(db), guard, catalogHandler.ListFavorites, log).Register(mux)
	return mux
}
