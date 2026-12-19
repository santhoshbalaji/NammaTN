package handler

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestWritePublicDashboardJSONSetsShortPublicCache(t *testing.T) {
	recorder := httptest.NewRecorder()

	writePublicDashboardJSON(recorder, http.StatusOK, map[string]bool{"ok": true})

	if got := recorder.Header().Get("Cache-Control"); got != publicDashboardCacheControl {
		t.Fatalf("Cache-Control = %q, want %q", got, publicDashboardCacheControl)
	}
	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusOK)
	}
}
