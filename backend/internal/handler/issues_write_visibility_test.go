package handler

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"nammatn/backend/internal/auth"
	"nammatn/backend/internal/store"
)

// seedUser inserts a citizen and registers cleanup, returning its UUID. Writes that
// actually mutate (follow/vote/update rows carry a NOT NULL FK to users) need a real
// user; the 404 cases short-circuit before the DB write but reuse these for clarity.
func seedUser(t *testing.T, pool *pgxpool.Pool, email string) string {
	t.Helper()
	ctx := context.Background()
	var id string
	err := pool.QueryRow(ctx, `
		INSERT INTO users (email, password_hash, display_name)
		VALUES ($1, 'x', 'Write Visibility Test')
		ON CONFLICT (email) DO UPDATE SET display_name = EXCLUDED.display_name
		RETURNING id`, email).Scan(&id)
	if err != nil {
		t.Fatalf("seed user %s: %v", email, err)
	}
	t.Cleanup(func() { _, _ = pool.Exec(context.Background(), `DELETE FROM users WHERE id = $1`, id) })
	return id
}

// TestWriteEndpointsRespectVisibility pins the visibility gate on every issue write
// endpoint that previously skipped it: follow/unfollow, vote/retract-vote and posting
// updates. A hidden issue (is_public = FALSE) must 404 for any signed-in citizen who
// is neither its reporter nor an admin — exactly like GET /issues/{id} — so the
// sequential issue ids can't be walked to read a hidden report's detail, mutate its
// tallies, or spam its thread. The reporter and admins keep full access, and public
// issues stay actionable.
func TestWriteEndpointsRespectVisibility(t *testing.T) {
	pool := testPool(t)
	issues := store.NewIssueStore(pool)
	ih := NewIssueHandler(issues, nil, nil)
	eh := NewEngagementHandler(issues, nil, nil)

	reporterID := seedUser(t, pool, "vis-reporter@test.local")
	strangerID := seedUser(t, pool, "vis-stranger@test.local")
	adminID := seedUser(t, pool, "vis-admin@test.local")

	hiddenID := seedIssue(t, pool, issues, reporterID, false)
	publicID := seedIssue(t, pool, issues, reporterID, true)
	const nonexistent = 999999999

	router := chi.NewRouter()
	router.Post("/issues/{id}/follow", eh.Follow)
	router.Delete("/issues/{id}/follow", eh.Unfollow)
	router.Post("/issues/{id}/vote", ih.Vote)
	router.Delete("/issues/{id}/vote", ih.RetractVote)
	router.Post("/issues/{id}/updates", ih.AddUpdate)

	reporter := &auth.Claims{UserID: reporterID, Roles: []string{"citizen"}}
	stranger := &auth.Claims{UserID: strangerID, Roles: []string{"citizen"}}
	admin := &auth.Claims{UserID: adminID, Roles: []string{"admin"}}

	do := func(method, path, body string, claims *auth.Claims) int {
		t.Helper()
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		if body != "" {
			req.Header.Set("Content-Type", "application/json")
		}
		if claims != nil {
			req = req.WithContext(auth.WithClaims(req.Context(), claims))
		}
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		return rec.Code
	}

	const voteBody = `{"gate":"report","value":"confirm"}`
	const updateBody = `{"body":"a citizen update"}`

	cases := []struct {
		name   string
		method string
		tmpl   string // path template; %d is the issue id
		body   string
		claims *auth.Claims
		id     int
		want   int
	}{
		// follow — returns the full issue detail, so it must mirror GET /issues/{id}.
		{"follow stranger hidden", "POST", "/issues/%d/follow", "", stranger, hiddenID, http.StatusNotFound},
		{"follow stranger public", "POST", "/issues/%d/follow", "", stranger, publicID, http.StatusOK},
		{"follow reporter hidden", "POST", "/issues/%d/follow", "", reporter, hiddenID, http.StatusOK},
		{"follow admin hidden", "POST", "/issues/%d/follow", "", admin, hiddenID, http.StatusOK},
		{"follow stranger nonexistent", "POST", "/issues/%d/follow", "", stranger, nonexistent, http.StatusNotFound},

		// unfollow — same gate as follow.
		{"unfollow stranger hidden", "DELETE", "/issues/%d/follow", "", stranger, hiddenID, http.StatusNotFound},
		{"unfollow stranger public", "DELETE", "/issues/%d/follow", "", stranger, publicID, http.StatusOK},
		{"unfollow admin hidden", "DELETE", "/issues/%d/follow", "", admin, hiddenID, http.StatusOK},
		{"unfollow stranger nonexistent", "DELETE", "/issues/%d/follow", "", stranger, nonexistent, http.StatusNotFound},

		// vote — must not mutate tallies on a hidden issue for a stranger. The reporter
		// passes the gate but is then blocked by the reporter-cannot-vote rule (403),
		// proving the gate lets owners through rather than masking that error as a 404.
		{"vote stranger hidden", "POST", "/issues/%d/vote", voteBody, stranger, hiddenID, http.StatusNotFound},
		{"vote stranger public", "POST", "/issues/%d/vote", voteBody, stranger, publicID, http.StatusOK},
		{"vote admin hidden", "POST", "/issues/%d/vote", voteBody, admin, hiddenID, http.StatusOK},
		{"vote reporter hidden blocked", "POST", "/issues/%d/vote", voteBody, reporter, hiddenID, http.StatusForbidden},
		{"vote stranger nonexistent", "POST", "/issues/%d/vote", voteBody, stranger, nonexistent, http.StatusNotFound},

		// retract-vote — also returns the full detail.
		{"retract stranger hidden", "DELETE", "/issues/%d/vote?gate=report", "", stranger, hiddenID, http.StatusNotFound},
		{"retract stranger public", "DELETE", "/issues/%d/vote?gate=report", "", stranger, publicID, http.StatusOK},
		{"retract admin hidden", "DELETE", "/issues/%d/vote?gate=report", "", admin, hiddenID, http.StatusOK},
		{"retract stranger nonexistent", "DELETE", "/issues/%d/vote?gate=report", "", stranger, nonexistent, http.StatusNotFound},

		// add-update — posting to a hidden thread would leak it and notify the reporter.
		{"update stranger hidden", "POST", "/issues/%d/updates", updateBody, stranger, hiddenID, http.StatusNotFound},
		{"update stranger public", "POST", "/issues/%d/updates", updateBody, stranger, publicID, http.StatusCreated},
		{"update reporter hidden", "POST", "/issues/%d/updates", updateBody, reporter, hiddenID, http.StatusCreated},
		{"update admin hidden", "POST", "/issues/%d/updates", updateBody, admin, hiddenID, http.StatusCreated},
		{"update stranger nonexistent", "POST", "/issues/%d/updates", updateBody, stranger, nonexistent, http.StatusNotFound},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			path := fmt.Sprintf(c.tmpl, c.id)
			if got := do(c.method, path, c.body, c.claims); got != c.want {
				t.Errorf("%s %s = %d, want %d", c.method, path, got, c.want)
			}
		})
	}

	// Belt-and-suspenders: the stranger's blocked writes above must have left no
	// trace on the hidden issue — no vote tally, no thread post. A 404 that still
	// wrote would be the very leak we are closing.
	ctx := context.Background()
	var n int
	if err := pool.QueryRow(ctx,
		`SELECT COUNT(*) FROM issue_votes WHERE issue_id = $1 AND user_id = $2`, hiddenID, strangerID).Scan(&n); err != nil {
		t.Fatalf("count stranger votes: %v", err)
	}
	if n != 0 {
		t.Errorf("stranger recorded %d vote(s) on the hidden issue; the 404 must not mutate tallies", n)
	}
	if err := pool.QueryRow(ctx,
		`SELECT COUNT(*) FROM issue_updates WHERE issue_id = $1 AND user_id = $2`, hiddenID, strangerID).Scan(&n); err != nil {
		t.Fatalf("count stranger updates: %v", err)
	}
	if n != 0 {
		t.Errorf("stranger posted %d update(s) on the hidden issue; the 404 must not write to the thread", n)
	}
}
