package handler

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	"nammatn/backend/internal/auth"
	"nammatn/backend/internal/httputil"
	"nammatn/backend/internal/store"
)

// AuditHandler reads the admin-access audit log.
type AuditHandler struct {
	audit *store.AuditStore
}

func NewAuditHandler(audit *store.AuditStore) *AuditHandler { return &AuditHandler{audit: audit} }

// List returns recent audit entries (admin only — gated by the route group).
func (h *AuditHandler) List(w http.ResponseWriter, r *http.Request) {
	limit, offset := paginationParams(r)
	entries, err := h.audit.List(r.Context(), limit, offset)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not load audit log")
		return
	}
	if entries == nil {
		entries = []store.AuditEntry{}
	}
	httputil.WriteJSON(w, http.StatusOK, entries)
}

// AuditMutations is middleware that appends an audit_log entry for every
// privileged write (POST/PUT/PATCH/DELETE) on the group it wraps. Reads are not
// logged. Recording is best-effort and never blocks or fails the request. The
// client IP is stored only as an HMAC-SHA256 hash keyed by `secret`, so the log
// is reviewable without retaining raw IPs.
func AuditMutations(audit *store.AuditStore, secret string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ww := middleware.NewWrapResponseWriter(w, r.ProtoMajor)
			next.ServeHTTP(ww, r)
			if audit == nil || !isMutation(r.Method) {
				return
			}
			claims, _ := auth.ClaimsFromContext(r.Context())
			actorID, actorName := "", ""
			if claims != nil {
				actorID = claims.UserID
				actorName = claims.Email
			}
			action := r.Method + " " + routeOrPath(r)
			entry := store.AuditEntry{
				ActorID:   actorID,
				ActorName: actorName,
				Action:    action,
				Target:    r.URL.Path,
				IPHash:    hashIP(auditClientIP(r), secret),
				Status:    ww.Status(),
			}
			// Detached context so a cancelled request still gets logged; bounded.
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			go func() {
				defer cancel()
				_ = audit.Record(ctx, entry)
			}()
		})
	}
}

func isMutation(method string) bool {
	switch method {
	case http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete:
		return true
	default:
		return false
	}
}

func routeOrPath(r *http.Request) string {
	if rctx := chi.RouteContext(r.Context()); rctx != nil {
		if p := rctx.RoutePattern(); p != "" {
			return p
		}
	}
	return r.URL.Path
}

func auditClientIP(r *http.Request) string {
	// RealIP middleware has already normalized RemoteAddr to the client IP.
	if i := strings.LastIndex(r.RemoteAddr, ":"); i >= 0 {
		return r.RemoteAddr[:i]
	}
	return r.RemoteAddr
}

// hashIP returns a keyed hash of the IP (never the raw value). Empty in → empty out.
func hashIP(ip, secret string) string {
	if ip == "" {
		return ""
	}
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(ip))
	return hex.EncodeToString(mac.Sum(nil))[:32]
}
