// Package server wires routes and middleware into an http.Server.
package server

import (
	"log/slog"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/infovytawellness-lab/vyta-wellness-marketplace-backend-services/internal/auth"
	"github.com/infovytawellness-lab/vyta-wellness-marketplace-backend-services/internal/catalog"
	"github.com/infovytawellness-lab/vyta-wellness-marketplace-backend-services/internal/config"
	"github.com/infovytawellness-lab/vyta-wellness-marketplace-backend-services/internal/health"
	"github.com/infovytawellness-lab/vyta-wellness-marketplace-backend-services/internal/httpx"
)

// New builds the HTTP server with all routes registered.
func New(cfg config.Config, log *slog.Logger, db *pgxpool.Pool) *http.Server {
	mux := http.NewServeMux()

	health.NewHandler(db).Register(mux)
	catalog.NewHandler(catalog.NewService(catalog.NewPostgresRepository(db)), log).Register(mux)
	auth.NewHandler(auth.NewService(auth.NewRepository(db), cfg.GoogleClientID, cfg.AppleClientID, cfg.EmiratesIDKey), log).Register(mux)

	handler := httpx.Chain(mux,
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
