package storage

import (
	"context"
	"errors"
)

// ErrDisabled is returned when no storage backend is configured.
var ErrDisabled = errors.New("storage: no backend configured")

// Uploader generates presigned upload URLs for client-side file uploads.
// The frontend uploads directly to MinIO; the backend only signs the URL
// and records the resulting public URL alongside the issue.
type Uploader interface {
	// PresignPut returns a short-lived PUT URL the browser can upload to
	// directly, and the permanent public URL the object will be readable at
	// once uploaded. size is the exact object size in bytes and is bound
	// into the signature — the store rejects a PUT whose Content-Length
	// differs, so the cap enforced at presign time cannot be bypassed.
	PresignPut(ctx context.Context, key, contentType string, size int64) (uploadURL, publicURL string, err error)
	Enabled() bool
}

// disabled is the no-op implementation used when storage is not configured.
type disabled struct{}

func Disabled() Uploader { return disabled{} }

func (disabled) Enabled() bool { return false }
func (disabled) PresignPut(_ context.Context, _, _ string, _ int64) (string, string, error) {
	return "", "", ErrDisabled
}

// PublicURLer is implemented by uploaders that can map a key to its public URL.
type PublicURLer interface {
	PublicURL(key string) string
}
