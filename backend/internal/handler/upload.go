package handler

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"nammatn/backend/internal/auth"
	"nammatn/backend/internal/httputil"
	"nammatn/backend/internal/storage"
)

// allowedImageTypes maps accepted MIME types to their file extensions.
var allowedImageTypes = map[string]string{
	"image/jpeg": ".jpg",
	"image/png":  ".png",
	"image/webp": ".webp",
	"image/gif":  ".gif",
}

// UploadHandler issues presigned PUT URLs for client-side media uploads.
// The browser uploads the file directly to the configured S3-compatible store.
// The backend signs the URL without buffering the file.
type UploadHandler struct {
	storage storage.Uploader
}

func NewUploadHandler(s storage.Uploader) *UploadHandler {
	return &UploadHandler{storage: s}
}

// maxUploadBytes caps a single media upload at 10 MiB — matching the web
// client's pre-upload validation. Enforced here (and bound into the presigned
// signature) because the file itself goes straight to object storage and never
// passes through this server's request-body limits.
const maxUploadBytes = 10 << 20

type presignRequest struct {
	Filename    string `json:"filename"`
	ContentType string `json:"contentType"`
	Size        int64  `json:"size"` // exact file size in bytes; signed into the upload URL
}

type presignResponse struct {
	UploadURL string `json:"uploadUrl"` // short-lived presigned PUT URL (5 min TTL)
	Key       string `json:"key"`       // object key; pass back when creating the issue
	PublicURL string `json:"publicUrl"` // permanent public URL to store in the issue record
}

// Presign handles POST /api/v1/uploads/presign.
//
// The client sends { filename, contentType } and receives a presigned PUT URL
// to upload the file directly to the object store, plus the permanent public
// URL to record in the issue after upload completes.
func (h *UploadHandler) Presign(w http.ResponseWriter, r *http.Request) {
	if !h.storage.Enabled() {
		httputil.WriteError(w, http.StatusServiceUnavailable, "file uploads are not configured on this server")
		return
	}

	claims, ok := auth.ClaimsFromContext(r.Context())
	if !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "authentication required")
		return
	}

	var req presignRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	ct := strings.TrimSpace(strings.ToLower(req.ContentType))
	ext, ok := allowedImageTypes[ct]
	if !ok {
		httputil.WriteError(w, http.StatusBadRequest, "contentType must be one of: image/jpeg, image/png, image/webp, image/gif")
		return
	}

	if req.Size <= 0 {
		httputil.WriteError(w, http.StatusBadRequest, "size (bytes) is required")
		return
	}
	if req.Size > maxUploadBytes {
		httputil.WriteError(w, http.StatusBadRequest, "image must be smaller than 10 MB")
		return
	}

	key, err := objectKey(claims.UserID, ext)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not generate upload key")
		return
	}

	uploadURL, publicURL, err := h.storage.PresignPut(r.Context(), key, ct, req.Size)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not generate upload URL")
		return
	}

	httputil.WriteJSON(w, http.StatusOK, presignResponse{
		UploadURL: uploadURL,
		Key:       key,
		PublicURL: publicURL,
	})
}

// objectKey builds a storage path scoped to the uploading user so keys are
// not guessable by other users: issues/{userID}/{16-byte random hex}.{ext}
func objectKey(userID, ext string) (string, error) {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "", fmt.Errorf("rand: %w", err)
	}
	return fmt.Sprintf("issues/%s/%s%s", userID, hex.EncodeToString(b), ext), nil
}
