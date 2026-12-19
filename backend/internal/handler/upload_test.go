package handler

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"nammatn/backend/internal/auth"
)

// fakeUploader records the presign arguments so tests can assert the size cap
// is threaded through to the signature.
type fakeUploader struct {
	key  string
	ct   string
	size int64
}

func (f *fakeUploader) Enabled() bool { return true }
func (f *fakeUploader) PresignPut(_ context.Context, key, contentType string, size int64) (string, string, error) {
	f.key, f.ct, f.size = key, contentType, size
	return "http://minio.local/put", "http://minio.local/public", nil
}

func presign(t *testing.T, h *UploadHandler, body string, authed bool) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, "/uploads/presign", strings.NewReader(body))
	if authed {
		req = req.WithContext(auth.WithClaims(req.Context(), &auth.Claims{UserID: "user-1"}))
	}
	rec := httptest.NewRecorder()
	h.Presign(rec, req)
	return rec
}

// TestPresignSizeCap pins the upload size rules: size is required, capped at
// 10 MiB, and passed through to the storage signer exactly — the property the
// direct-to-storage upload depends on, since the file never transits the API.
func TestPresignSizeCap(t *testing.T) {
	fake := &fakeUploader{}
	h := NewUploadHandler(fake)

	cases := []struct {
		name string
		body string
		want int
	}{
		{"missing size", `{"contentType":"image/jpeg"}`, http.StatusBadRequest},
		{"zero size", `{"contentType":"image/jpeg","size":0}`, http.StatusBadRequest},
		{"negative size", `{"contentType":"image/jpeg","size":-5}`, http.StatusBadRequest},
		{"over cap", `{"contentType":"image/jpeg","size":10485761}`, http.StatusBadRequest},
		{"at cap", `{"contentType":"image/jpeg","size":10485760}`, http.StatusOK},
		{"normal", `{"contentType":"image/png","size":123456}`, http.StatusOK},
		{"bad content type", `{"contentType":"application/pdf","size":100}`, http.StatusBadRequest},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			rec := presign(t, h, tc.body, true)
			if rec.Code != tc.want {
				t.Fatalf("status = %d, want %d (body %s)", rec.Code, tc.want, rec.Body.String())
			}
		})
	}

	if fake.size != 123456 || fake.ct != "image/png" {
		t.Errorf("signer got (size=%d, ct=%q), want (123456, image/png)", fake.size, fake.ct)
	}
	if !strings.HasPrefix(fake.key, "issues/user-1/") || !strings.HasSuffix(fake.key, ".png") {
		t.Errorf("object key = %q, want issues/user-1/<random>.png", fake.key)
	}
}

func TestPresignRequiresAuth(t *testing.T) {
	rec := presign(t, NewUploadHandler(&fakeUploader{}), `{"contentType":"image/jpeg","size":100}`, false)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want 401", rec.Code)
	}
}
