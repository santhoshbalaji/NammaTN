package handler

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"nammatn/backend/internal/store"
)

func TestProductFeedbackFailsClosed(t *testing.T) {
	h := NewProductFeedbackHandler(store.NewProductFeedbackStore(nil), nil, false)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/feedback", strings.NewReader(`{}`))
	rec := httptest.NewRecorder()
	h.Create(rec, req)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want 404", rec.Code)
	}
}

func TestProductFeedbackCreateValidation(t *testing.T) {
	h := NewProductFeedbackHandler(store.NewProductFeedbackStore(nil), nil, true)
	cases := []struct {
		name string
		body string
	}{
		{"category", `{"category":"nope","rating":5,"message":"useful message","locale":"en","idempotencyKey":"11111111-1111-4111-8111-111111111111"}`},
		{"rating", `{"category":"bug","rating":0,"message":"useful message","locale":"en","idempotencyKey":"11111111-1111-4111-8111-111111111111"}`},
		{"message", `{"category":"bug","rating":2,"message":"no","locale":"en","idempotencyKey":"11111111-1111-4111-8111-111111111111"}`},
		{"locale", `{"category":"bug","rating":2,"message":"useful message","locale":"fr","idempotencyKey":"11111111-1111-4111-8111-111111111111"}`},
		{"idempotency", `{"category":"bug","rating":2,"message":"useful message","locale":"en","idempotencyKey":"not-a-uuid"}`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/api/v1/feedback", strings.NewReader(tc.body))
			rec := httptest.NewRecorder()
			h.Create(rec, req)
			if rec.Code != http.StatusBadRequest {
				t.Fatalf("status = %d, want 400; body=%s", rec.Code, rec.Body.String())
			}
		})
	}
}

func TestFeedbackPagePathDropsOriginAndQuery(t *testing.T) {
	got := feedbackPagePath("https://nammatn.in/issues/59?token=secret#details")
	if got != "/issues/59" {
		t.Fatalf("path = %q, want /issues/59", got)
	}
	if got := feedbackPagePath("javascript:alert(1)"); got != "/" {
		t.Fatalf("unsafe path = %q, want /", got)
	}
}

func TestFeedbackUpdateCopyUsesSubmissionLocale(t *testing.T) {
	_, body := feedbackUpdateCopy(store.ProductFeedbackAdminItem{
		ReferenceCode: "FB-123", Status: "reviewing", Locale: "ta",
	})
	if !strings.Contains(body, "மதிப்பாய்வில்") || !strings.Contains(body, "FB-123") {
		t.Fatalf("Tamil update body = %q", body)
	}
}
