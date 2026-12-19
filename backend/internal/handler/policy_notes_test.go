package handler

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"
)

// Approving without confirming the PDF check is refused before the store is
// touched (the handler has no store here).
func TestPolicyNoteApproveRequiresCheck(t *testing.T) {
	h := NewPolicyNoteHandler(nil)
	for _, body := range []string{`{}`, `{"checked":false,"note":"looks fine"}`} {
		req := httptest.NewRequest(http.MethodPost, "/api/v1/admin/policy-note-tables/7/approve", strings.NewReader(body))
		rc := chi.NewRouteContext()
		rc.URLParams.Add("id", "7")
		req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rc))
		rec := httptest.NewRecorder()
		h.Approve(rec, req)
		if rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), "checked against the PDF page") {
			t.Errorf("body %s: status %d %s", body, rec.Code, rec.Body)
		}
	}
}
