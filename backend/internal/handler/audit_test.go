package handler

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"

	"nammatn/backend/internal/auth"
	"nammatn/backend/internal/store"
)

func TestHashIP(t *testing.T) {
	if hashIP("", "secret") != "" {
		t.Error("empty IP should hash to empty")
	}
	a := hashIP("1.2.3.4", "secret")
	b := hashIP("1.2.3.4", "secret")
	if a != b {
		t.Error("hashIP must be deterministic")
	}
	if a == "1.2.3.4" || len(a) != 32 {
		t.Errorf("hashIP must be a fixed-length hash, not the raw IP: %q", a)
	}
	if hashIP("1.2.3.4", "other-key") == a {
		t.Error("different HMAC keys must produce different hashes")
	}
}

func TestIsMutation(t *testing.T) {
	for _, m := range []string{http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete} {
		if !isMutation(m) {
			t.Errorf("%s should be a mutation", m)
		}
	}
	for _, m := range []string{http.MethodGet, http.MethodHead, http.MethodOptions} {
		if isMutation(m) {
			t.Errorf("%s should not be a mutation", m)
		}
	}
}

// TestAuditMiddlewareRecords verifies a privileged mutation lands in the audit
// log (with a hashed IP, never raw). Gated on TEST_DATABASE_URL.
func TestAuditMiddlewareRecords(t *testing.T) {
	pool := testPool(t)
	ctx := context.Background()
	auditStore := store.NewAuditStore(pool)
	if err := auditStore.EnsureSchema(ctx); err != nil {
		t.Fatalf("ensure: %v", err)
	}
	uid, email := freshUser(t, pool, "auditor")
	t.Cleanup(func() { _, _ = pool.Exec(context.Background(), `DELETE FROM audit_log WHERE actor_id=$1`, uid) })

	r := chi.NewRouter()
	r.With(AuditMutations(auditStore, "secret")).Post("/admin/thing/{id}", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})
	req := httptest.NewRequest(http.MethodPost, "/admin/thing/42", nil)
	req.RemoteAddr = "203.0.113.7:5555"
	req = req.WithContext(auth.WithClaims(req.Context(), &auth.Claims{UserID: uid, Email: email}))
	r.ServeHTTP(httptest.NewRecorder(), req)

	// Recording is async; poll briefly.
	deadline := time.Now().Add(3 * time.Second)
	for {
		entries, err := auditStore.List(ctx, 50, 0)
		if err != nil {
			t.Fatalf("list: %v", err)
		}
		for _, e := range entries {
			if e.ActorID == uid {
				if e.Action != "POST /admin/thing/{id}" {
					t.Errorf("action = %q, want the route pattern", e.Action)
				}
				if e.IPHash == "" || e.IPHash == "203.0.113.7" {
					t.Errorf("IP must be stored as a hash, got %q", e.IPHash)
				}
				return // found — success
			}
		}
		if time.Now().After(deadline) {
			t.Fatal("privileged mutation was not recorded in the audit log")
		}
		time.Sleep(50 * time.Millisecond)
	}
}
