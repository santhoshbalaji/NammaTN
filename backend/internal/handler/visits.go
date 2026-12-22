package handler

import (
	"encoding/json"
	"net"
	"net/http"

	"nammatn/backend/internal/httputil"
	"nammatn/backend/internal/store"
)

// VisitHandler exposes a privacy-preserving visitor counter. Visits are recorded
// as a salted one-way digest (see store.VisitStore) — no IP, user agent, or
// identifier is ever stored.
type VisitHandler struct {
	visits *store.VisitStore
}

func NewVisitHandler(visits *store.VisitStore) *VisitHandler {
	return &VisitHandler{visits: visits}
}

// Record handles POST /api/v1/stats/visit. The frontend calls it once per
// browser session. It returns the fresh aggregate counts so the caller can show
// them without a second request. Counting is best-effort: a failure never
// surfaces an error to the page.
func (h *VisitHandler) Record(w http.ResponseWriter, r *http.Request) {
	// The body is optional: the apps and older pages send none.
	var in struct {
		Seen store.SeenBefore `json:"seen"`
	}
	_ = json.NewDecoder(r.Body).Decode(&in)
	if _, err := h.visits.Record(r.Context(), clientIP(r), r.UserAgent(), in.Seen); err != nil {
		httputil.WriteJSON(w, http.StatusOK, map[string]any{"ok": true})
		return
	}
	stats, err := h.visits.Stats(r.Context())
	if err != nil {
		httputil.WriteJSON(w, http.StatusOK, map[string]any{"ok": true})
		return
	}
	httputil.WriteJSON(w, http.StatusOK, stats)
}

// Stats handles GET /api/v1/stats/visitors — public aggregate counts (no PII).
func (h *VisitHandler) Stats(w http.ResponseWriter, r *http.Request) {
	stats, err := h.visits.Stats(r.Context())
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not load visitor stats")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, stats)
}

// Weeks handles GET /api/v1/admin/visits — the counters by week, including how
// many devices came back. Admin only.
func (h *VisitHandler) Weeks(w http.ResponseWriter, r *http.Request) {
	weeks, err := h.visits.Weeks(r.Context(), 26)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not load visits")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, weeks)
}

// clientIP returns the caller's IP. The visitorAddress middleware normalises
// RemoteAddr to a bare IP; otherwise it is host:port, which we split. The IP is
// used only to derive the salted digest and is never stored.
func clientIP(r *http.Request) string {
	if host, _, err := net.SplitHostPort(r.RemoteAddr); err == nil {
		return host
	}
	return r.RemoteAddr
}
