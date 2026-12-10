// Package media issues pre-signed upload URLs so the admin app can send product images
// straight to the bucket (Cloudflare R2) without passing them through the API.
package media

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/infovytawellness-lab/vyta-wellness-marketplace-backend-services/internal/catalog"
	"github.com/infovytawellness-lab/vyta-wellness-marketplace-backend-services/internal/httpx"
	"github.com/infovytawellness-lab/vyta-wellness-marketplace-backend-services/internal/platform/storage"
)

// uploadTTL is how long a pre-signed upload URL stays valid.
const uploadTTL = 10 * time.Minute

// Presigner creates upload URLs and public URLs for object keys.
type Presigner interface {
	PresignPut(ctx context.Context, key, contentType string, ttl time.Duration) (storage.PresignedUpload, error)
	PublicURL(key string) (string, bool)
}

// Handler serves the upload-URL endpoint.
type Handler struct {
	store Presigner // nil when storage is not configured
	guard *httpx.Guard
	log   *slog.Logger
	now   func() time.Time
}

// NewHandler creates a media handler. store may be nil.
func NewHandler(store Presigner, guard *httpx.Guard, log *slog.Logger) *Handler {
	return &Handler{store: store, guard: guard, log: log, now: time.Now}
}

// Register mounts the media routes.
func (h *Handler) Register(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/v1/admin/media/upload-url", h.guard.Require(httpx.CatalogEditors...)(h.uploadURL))
}

type uploadRequest struct {
	ContentType string `json:"content_type"`
	SizeBytes   int64  `json:"size_bytes"`
}

// UploadURL tells the client where and how to PUT the file. After uploading, the client
// attaches object_key to a product with POST /admin/products/{id}/media.
type UploadURL struct {
	UploadURL string            `json:"upload_url"`
	Method    string            `json:"method"`
	Headers   map[string]string `json:"headers"`
	ObjectKey string            `json:"object_key"`
	PublicURL *string           `json:"public_url"`
	ExpiresAt time.Time         `json:"expires_at"`
	MaxBytes  int64             `json:"max_bytes"`
}

type itemResponse struct {
	Data UploadURL `json:"data"`
}

func (h *Handler) uploadURL(w http.ResponseWriter, r *http.Request) {
	var in uploadRequest
	if err := httpx.DecodeJSON(w, r, &in); err != nil {
		httpx.Error(w, http.StatusBadRequest, "bad_request", err.Error())
		return
	}
	contentType := strings.ToLower(strings.TrimSpace(in.ContentType))
	ext, ok := catalog.AllowedImageTypes[contentType]
	fields := map[string]string{}
	if !ok {
		fields["content_type"] = "must be image/jpeg, image/png or image/webp"
	}
	if in.SizeBytes <= 0 || in.SizeBytes > catalog.MaxImageBytes {
		fields["size_bytes"] = fmt.Sprintf("must be between 1 and %d (%d MB)", catalog.MaxImageBytes, catalog.MaxImageBytes>>20)
	}
	if len(fields) > 0 {
		httpx.ValidationError(w, fields)
		return
	}
	if h.store == nil {
		httpx.Error(w, http.StatusServiceUnavailable, "storage_unavailable", "image storage is not configured on this server")
		return
	}

	now := h.now().UTC()
	key := fmt.Sprintf("%s%04d/%02d/%s.%s", catalog.UploadPrefix, now.Year(), now.Month(), uuid.NewString(), ext)
	up, err := h.store.PresignPut(r.Context(), key, contentType, uploadTTL)
	if err != nil {
		h.log.ErrorContext(r.Context(), "presign upload failed", "request_id", httpx.RequestIDFrom(r.Context()), "error", err)
		httpx.Error(w, http.StatusInternalServerError, "internal_error", "internal server error")
		return
	}
	out := UploadURL{
		UploadURL: up.URL, Method: up.Method, Headers: up.Headers, ObjectKey: key,
		ExpiresAt: up.ExpiresAt, MaxBytes: catalog.MaxImageBytes,
	}
	if public, ok := h.store.PublicURL(key); ok {
		out.PublicURL = &public
	}
	httpx.JSON(w, http.StatusOK, itemResponse{Data: out})
}
