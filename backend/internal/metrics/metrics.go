// Package metrics is a tiny, dependency-free Prometheus exposition for the API.
// It records per-(method,route-class,status) request counts and a latency
// histogram entirely in-process, and renders them in the Prometheus text format
// at GET /metrics. This gives the operational/SLO visibility the platform lacked
// (request rate, error rate, latency) without pulling in a metrics SDK.
package metrics

import (
	"fmt"
	"net/http"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

// chiRouteContext returns the matched chi route template after the request has
// been served (e.g. "/api/v1/issues/{id}"), or "" when nothing matched.
func chiRouteContext(req *http.Request) string {
	if rctx := chi.RouteContext(req.Context()); rctx != nil {
		return rctx.RoutePattern()
	}
	return ""
}

// latencyBuckets are the cumulative histogram upper bounds in seconds.
var latencyBuckets = []float64{0.005, 0.01, 0.025, 0.05, 0.1, 0.25, 0.5, 1, 2.5, 5, 10}

type key struct {
	method string
	route  string
	status int
}

// Registry holds the in-process counters. The zero value is not usable; use New.
type Registry struct {
	mu          sync.Mutex
	counts      map[key]uint64
	bucketCount map[key][]uint64 // per series, cumulative-able counts per bucket
	sumSeconds  map[key]float64
	started     time.Time
}

func New() *Registry {
	return &Registry{
		counts:      map[key]uint64{},
		bucketCount: map[key][]uint64{},
		sumSeconds:  map[key]float64{},
		started:     time.Time{}, // set on first observe to avoid a startup clock read
	}
}

// observe records one completed request.
func (r *Registry) observe(method, route string, status int, dur time.Duration) {
	k := key{method: method, route: route, status: status}
	secs := dur.Seconds()
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.started.IsZero() {
		r.started = time.Now().Add(-dur)
	}
	r.counts[k]++
	r.sumSeconds[k] += secs
	b := r.bucketCount[k]
	if b == nil {
		b = make([]uint64, len(latencyBuckets))
	}
	for i, ub := range latencyBuckets {
		if secs <= ub {
			b[i]++
		}
	}
	r.bucketCount[k] = b
}

// Middleware times each request and records it under a normalized route pattern
// (chi's matched route, so paths don't explode the cardinality by id).
func (r *Registry) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		ww := middleware.NewWrapResponseWriter(w, req.ProtoMajor)
		start := time.Now()
		next.ServeHTTP(ww, req)
		route := routePattern(req)
		status := ww.Status()
		if status == 0 {
			status = 200
		}
		r.observe(req.Method, route, status, time.Since(start))
	})
}

// routePattern returns the chi-matched route template (e.g. /api/v1/issues/{id}),
// falling back to "other" so an unmatched/probe path cannot blow up cardinality.
func routePattern(req *http.Request) string {
	if rctx := chiRouteContext(req); rctx != "" {
		return rctx
	}
	return "other"
}

// Handler renders the Prometheus text exposition.
func (r *Registry) Handler(w http.ResponseWriter, _ *http.Request) {
	r.mu.Lock()
	defer r.mu.Unlock()

	var b strings.Builder
	b.WriteString("# HELP nammatn_http_requests_total Total HTTP requests.\n")
	b.WriteString("# TYPE nammatn_http_requests_total counter\n")
	keys := make([]key, 0, len(r.counts))
	for k := range r.counts {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool {
		if keys[i].route != keys[j].route {
			return keys[i].route < keys[j].route
		}
		if keys[i].method != keys[j].method {
			return keys[i].method < keys[j].method
		}
		return keys[i].status < keys[j].status
	})
	for _, k := range keys {
		fmt.Fprintf(&b, "nammatn_http_requests_total{method=%q,route=%q,status=\"%d\"} %d\n",
			k.method, k.route, k.status, r.counts[k])
	}

	b.WriteString("# HELP nammatn_http_request_duration_seconds Request latency.\n")
	b.WriteString("# TYPE nammatn_http_request_duration_seconds histogram\n")
	for _, k := range keys {
		buckets := r.bucketCount[k]
		for i, ub := range latencyBuckets {
			fmt.Fprintf(&b, "nammatn_http_request_duration_seconds_bucket{method=%q,route=%q,status=\"%d\",le=\"%g\"} %d\n",
				k.method, k.route, k.status, ub, buckets[i])
		}
		fmt.Fprintf(&b, "nammatn_http_request_duration_seconds_bucket{method=%q,route=%q,status=\"%d\",le=\"+Inf\"} %d\n",
			k.method, k.route, k.status, r.counts[k])
		fmt.Fprintf(&b, "nammatn_http_request_duration_seconds_sum{method=%q,route=%q,status=\"%d\"} %g\n",
			k.method, k.route, k.status, r.sumSeconds[k])
		fmt.Fprintf(&b, "nammatn_http_request_duration_seconds_count{method=%q,route=%q,status=\"%d\"} %d\n",
			k.method, k.route, k.status, r.counts[k])
	}

	w.Header().Set("Content-Type", "text/plain; version=0.0.4; charset=utf-8")
	_, _ = w.Write([]byte(b.String()))
}
