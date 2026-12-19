package metrics

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"
)

func TestMetricsRecordsAndRenders(t *testing.T) {
	reg := New()
	r := chi.NewRouter()
	r.Use(reg.Middleware)
	r.Get("/issues/{id}", func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(200) })
	r.Get("/boom", func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(500) })

	// Two requests to the parameterized route + one error.
	for _, p := range []string{"/issues/1", "/issues/2"} {
		r.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, p, nil))
	}
	r.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/boom", nil))

	rec := httptest.NewRecorder()
	reg.Handler(rec, httptest.NewRequest(http.MethodGet, "/metrics", nil))
	body := rec.Body.String()

	if ct := rec.Header().Get("Content-Type"); !strings.Contains(ct, "text/plain") {
		t.Errorf("content-type = %q", ct)
	}
	// The /issues/{id} route should be recorded under its PATTERN (count 2), not
	// per-id — so cardinality stays bounded.
	if !strings.Contains(body, `nammatn_http_requests_total{method="GET",route="/issues/{id}",status="200"} 2`) {
		t.Errorf("missing/incorrect parameterized counter:\n%s", body)
	}
	if !strings.Contains(body, `route="/boom",status="500"} 1`) {
		t.Errorf("missing 500 counter:\n%s", body)
	}
	if !strings.Contains(body, "nammatn_http_request_duration_seconds_bucket") {
		t.Error("missing latency histogram")
	}
}

func TestMetricsUnmatchedRouteIsBounded(t *testing.T) {
	reg := New()
	r := chi.NewRouter()
	r.Use(reg.Middleware)
	r.NotFound(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(404) })
	r.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/random/probe/path", nil))

	rec := httptest.NewRecorder()
	reg.Handler(rec, httptest.NewRequest(http.MethodGet, "/metrics", nil))
	// Unmatched paths must collapse to "other", never the raw path (cardinality).
	if strings.Contains(rec.Body.String(), "/random/probe/path") {
		t.Error("unmatched path leaked into metrics labels (cardinality risk)")
	}
}
