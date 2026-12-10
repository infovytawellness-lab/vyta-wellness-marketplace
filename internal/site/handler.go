// Package site serves public store settings the frontend needs on start-up.
package site

import (
	"net/http"

	"github.com/infovytawellness-lab/vyta-wellness-marketplace-backend-services/internal/httpx"
)

// Config is the public store configuration.
type Config struct {
	Currency        string   `json:"currency"`
	Languages       []string `json:"languages"`
	DefaultLanguage string   `json:"default_language"`
	DefaultCountry  string   `json:"default_country"`
}

// Handler serves GET /api/v1/config.
type Handler struct{ cfg Config }

// NewHandler creates a site handler for the given store currency.
func NewHandler(currency string) *Handler {
	return &Handler{cfg: Config{Currency: currency, Languages: []string{"en"}, DefaultLanguage: "en", DefaultCountry: "AE"}}
}

// Register mounts the site routes.
func (h *Handler) Register(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/v1/config", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Cache-Control", "public, max-age=300")
		httpx.JSON(w, http.StatusOK, struct {
			Data Config `json:"data"`
		}{h.cfg})
	})
}
