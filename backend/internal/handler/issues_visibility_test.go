package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strconv"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"nammatn/backend/internal/auth"
	"nammatn/backend/internal/store"
)

// testPool connects to TEST_DATABASE_URL, skipping the test when it is unset
// (CI runs without a database). Locally, point it at the docker compose DB —
// the schema and seed data created by a booted backend are expected:
//
//	TEST_DATABASE_URL=postgres://app:app@localhost:5432/app?sslmode=disable go test ./...
func testPool(t *testing.T) *pgxpool.Pool {
	t.Helper()
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL not set — skipping database-backed test")
	}
	pool, err := pgxpool.New(context.Background(), url)
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	t.Cleanup(pool.Close)
	return pool
}

func boolPtr(b bool) *bool { return &b }

// TestVisibilityDefaults pins the server-side visibility rules: reports are
// public by default, sensitive categories (women-safety) default to private,
// and anonymous reports of ordinary categories are forced public because no
// account exists to manage a hidden report afterwards.
func TestVisibilityDefaults(t *testing.T) {
	cases := []struct {
		name     string
		fn       func(string, *bool) bool
		category string
		choice   *bool
		want     bool
	}{
		{"signed-in default public", resolveIsPublic, "potholes-roads", nil, true},
		{"signed-in explicit private", resolveIsPublic, "potholes-roads", boolPtr(false), false},
		{"signed-in sensitive default private", resolveIsPublic, "women-safety", nil, false},
		{"signed-in sensitive explicit public", resolveIsPublic, "women-safety", boolPtr(true), true},
		{"anonymous default public", anonymousIsPublic, "potholes-roads", nil, true},
		{"anonymous forced public", anonymousIsPublic, "potholes-roads", boolPtr(false), true},
		{"anonymous sensitive default private", anonymousIsPublic, "women-safety", nil, false},
		{"anonymous sensitive explicit public", anonymousIsPublic, "women-safety", boolPtr(true), true},
		{"anonymous sensitive explicit private", anonymousIsPublic, "women-safety", boolPtr(false), false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := c.fn(c.category, c.choice); got != c.want {
				t.Errorf("got %v, want %v", got, c.want)
			}
		})
	}
}

// seedIssue creates an issue directly in the store and registers cleanup.
func seedIssue(t *testing.T, pool *pgxpool.Pool, s *store.IssueStore, reporterID string, isPublic bool) int {
	t.Helper()
	ctx := context.Background()
	var districtID int
	if err := pool.QueryRow(ctx, `SELECT id FROM districts ORDER BY id LIMIT 1`).Scan(&districtID); err != nil {
		t.Fatalf("need a seeded district: %v", err)
	}
	id, err := s.Create(ctx, store.CreateIssueInput{
		Title:        "updates-visibility test issue",
		CategorySlug: "other",
		DistrictID:   districtID,
		ReporterID:   reporterID,
		ReporterName: "Visibility Test",
		IsPublic:     isPublic,
	})
	if err != nil {
		t.Fatalf("create issue: %v", err)
	}
	t.Cleanup(func() { _ = s.Delete(context.Background(), id) })
	return id
}

// TestListUpdatesHiddenIssue verifies GET /issues/{id}/updates applies the same
// visibility rule as GET /issues/{id}: hidden issues 404 for everyone except
// the reporter and admins, so sequential-id enumeration reveals nothing.
func TestListUpdatesHiddenIssue(t *testing.T) {
	pool := testPool(t)
	issues := store.NewIssueStore(pool)
	h := NewIssueHandler(issues, nil, nil)

	var reporterID string
	if err := pool.QueryRow(context.Background(), `SELECT id::text FROM users LIMIT 1`).Scan(&reporterID); err != nil {
		t.Fatalf("need a seeded user: %v", err)
	}
	hiddenID := seedIssue(t, pool, issues, reporterID, false)
	publicID := seedIssue(t, pool, issues, reporterID, true)

	router := chi.NewRouter()
	router.Get("/issues/{id}/updates", h.ListUpdates)

	get := func(id int, claims *auth.Claims) int {
		t.Helper()
		req := httptest.NewRequest("GET", "/issues/"+strconv.Itoa(id)+"/updates", nil)
		if claims != nil {
			req = req.WithContext(auth.WithClaims(req.Context(), claims))
		}
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		return rec.Code
	}

	if code := get(hiddenID, nil); code != http.StatusNotFound {
		t.Errorf("anonymous GET hidden updates = %d, want 404", code)
	}
	stranger := &auth.Claims{UserID: "00000000-0000-0000-0000-000000000000", Roles: []string{"citizen"}}
	if code := get(hiddenID, stranger); code != http.StatusNotFound {
		t.Errorf("stranger GET hidden updates = %d, want 404", code)
	}
	reporter := &auth.Claims{UserID: reporterID, Roles: []string{"citizen"}}
	if code := get(hiddenID, reporter); code != http.StatusOK {
		t.Errorf("reporter GET hidden updates = %d, want 200", code)
	}
	admin := &auth.Claims{UserID: "00000000-0000-0000-0000-000000000000", Roles: []string{"admin"}}
	if code := get(hiddenID, admin); code != http.StatusOK {
		t.Errorf("admin GET hidden updates = %d, want 200", code)
	}
	if code := get(publicID, nil); code != http.StatusOK {
		t.Errorf("anonymous GET public updates = %d, want 200", code)
	}
	if code := get(999999999, nil); code != http.StatusNotFound {
		t.Errorf("GET nonexistent updates = %d, want 404", code)
	}
}

// TestCreateAnonymousWomenSafetyIsPrivate verifies the anonymous report path:
// women-safety (sensitive) lands private by default while ordinary categories
// stay public. Preserves the intentional sensitive-mode design.
func TestCreateAnonymousWomenSafetyIsPrivate(t *testing.T) {
	pool := testPool(t)
	ctx := context.Background()
	issues := store.NewIssueStore(pool)
	h := NewIssueHandler(issues, nil, nil)

	var acID int
	if err := pool.QueryRow(ctx, `SELECT id FROM assembly_constituencies ORDER BY id LIMIT 1`).Scan(&acID); err != nil {
		t.Fatalf("need a seeded assembly constituency: %v", err)
	}

	router := chi.NewRouter()
	router.Post("/issues/anonymous", h.CreateAnonymous)

	post := func(body string) (int, struct {
		ID       int  `json:"id"`
		IsPublic bool `json:"isPublic"`
	}) {
		t.Helper()
		var resp struct {
			ID       int  `json:"id"`
			IsPublic bool `json:"isPublic"`
		}
		req := httptest.NewRequest("POST", "/issues/anonymous", strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		if rec.Code == http.StatusCreated {
			if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
				t.Fatalf("decode response: %v", err)
			}
			t.Cleanup(func() { _ = issues.Delete(context.Background(), resp.ID) })
		}
		return rec.Code, resp
	}

	isPublicInDB := func(id int) bool {
		t.Helper()
		var isPublic bool
		if err := pool.QueryRow(ctx, `SELECT is_public FROM issues WHERE id = $1`, id).Scan(&isPublic); err != nil {
			t.Fatalf("read is_public: %v", err)
		}
		return isPublic
	}

	// Sensitive category with no isPublic field (what the form sends) → private.
	code, resp := post(`{"title":"anon women-safety test","category":"women-safety","acId":` +
		strconv.Itoa(acID) + `,"attributes":{"incidentType":"Stalking"}}`)
	if code != http.StatusCreated {
		t.Fatalf("women-safety create = %d, want 201", code)
	}
	if resp.IsPublic || isPublicInDB(resp.ID) {
		t.Errorf("anonymous women-safety issue %d is public, want private", resp.ID)
	}

	// Ordinary category → forced public even with an explicit isPublic=false.
	code, resp = post(`{"title":"anon ordinary test","category":"other","acId":` +
		strconv.Itoa(acID) + `,"isPublic":false}`)
	if code != http.StatusCreated {
		t.Fatalf("ordinary create = %d, want 201", code)
	}
	if !isPublicInDB(resp.ID) {
		t.Errorf("anonymous ordinary issue %d is private, want public", resp.ID)
	}

	// Sensitive category with an explicit publish choice is honoured.
	code, resp = post(`{"title":"anon women-safety public test","category":"women-safety","acId":` +
		strconv.Itoa(acID) + `,"isPublic":true,"attributes":{"incidentType":"Stalking"}}`)
	if code != http.StatusCreated {
		t.Fatalf("women-safety explicit-public create = %d, want 201", code)
	}
	if !isPublicInDB(resp.ID) {
		t.Errorf("explicitly published women-safety issue %d is private, want public", resp.ID)
	}
}
