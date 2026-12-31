package store

import (
	"context"
	"errors"
	"os"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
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

func TestAppendVisibilityCond(t *testing.T) {
	conds, args := appendVisibilityCond(nil, nil, "")
	if len(conds) != 1 || conds[0] != "i.is_public" {
		t.Fatalf("anonymous: conds = %v, want [i.is_public]", conds)
	}
	if len(args) != 0 {
		t.Fatalf("anonymous: args = %v, want none", args)
	}

	conds, args = appendVisibilityCond([]string{"c.slug = $1"}, []any{"other"}, "user-1")
	want := "(i.is_public OR i.reporter_user_id = $2)"
	if len(conds) != 2 || conds[1] != want {
		t.Fatalf("viewer: conds = %v, want %q appended", conds, want)
	}
	if len(args) != 2 || args[1] != "user-1" {
		t.Fatalf("viewer: args = %v, want viewer id appended at $2", args)
	}
}

func TestSensitiveCategory(t *testing.T) {
	if !SensitiveCategory("women-safety") {
		t.Error("women-safety must be sensitive")
	}
	if SensitiveCategory("other") {
		t.Error("other must not be sensitive")
	}
}

// TestSimilarIssuesExcludesHidden guards the duplicate-detection endpoint
// against leaking hidden (is_public = FALSE) reports: anonymous callers must
// never see them, while the reporter still sees their own.
func TestSimilarIssuesExcludesHidden(t *testing.T) {
	pool := testPool(t)
	ctx := context.Background()
	s := NewIssueStore(pool)

	var districtID int
	if err := pool.QueryRow(ctx, `SELECT id FROM districts ORDER BY id LIMIT 1`).Scan(&districtID); err != nil {
		t.Fatalf("need a seeded district: %v", err)
	}
	var reporterID string
	if err := pool.QueryRow(ctx, `SELECT id::text FROM users LIMIT 1`).Scan(&reporterID); err != nil {
		t.Fatalf("need a seeded user: %v", err)
	}

	create := func(title string, isPublic bool) int {
		t.Helper()
		id, err := s.Create(ctx, CreateIssueInput{
			Title:        title,
			CategorySlug: "other",
			DistrictID:   districtID,
			ReporterID:   reporterID,
			ReporterName: "Visibility Test",
			IsPublic:     isPublic,
		})
		if err != nil {
			t.Fatalf("create %q: %v", title, err)
		}
		t.Cleanup(func() { _ = s.Delete(context.Background(), id) })
		return id
	}
	publicID := create("similar-test public issue", true)
	hiddenID := create("similar-test hidden issue", false)

	contains := func(items []Issue, id int) bool {
		for _, i := range items {
			if i.ID == id {
				return true
			}
		}
		return false
	}

	// Anonymous duplicate check (the report form's default): hidden stays hidden.
	got, err := s.SimilarIssues(ctx, SimilarInput{CategorySlug: "other", DistrictID: districtID})
	if err != nil {
		t.Fatalf("similar (anonymous): %v", err)
	}
	if contains(got, hiddenID) {
		t.Errorf("anonymous similar leaked hidden issue %d", hiddenID)
	}
	if !contains(got, publicID) {
		t.Errorf("anonymous similar missing public issue %d", publicID)
	}

	// The reporter sees their own hidden issue among duplicates.
	got, err = s.SimilarIssues(ctx, SimilarInput{CategorySlug: "other", DistrictID: districtID, ViewerID: reporterID})
	if err != nil {
		t.Fatalf("similar (reporter): %v", err)
	}
	if !contains(got, hiddenID) {
		t.Errorf("reporter's own hidden issue %d missing from similar results", hiddenID)
	}

	// Any other signed-in viewer is treated like the public.
	got, err = s.SimilarIssues(ctx, SimilarInput{CategorySlug: "other", DistrictID: districtID, ViewerID: "00000000-0000-0000-0000-000000000000"})
	if err != nil {
		t.Fatalf("similar (other viewer): %v", err)
	}
	if contains(got, hiddenID) {
		t.Errorf("other viewer saw hidden issue %d", hiddenID)
	}
}

// TestCanView covers the visibility helper used by GET /issues/{id}/updates.
func TestCanView(t *testing.T) {
	pool := testPool(t)
	ctx := context.Background()
	s := NewIssueStore(pool)

	var districtID int
	if err := pool.QueryRow(ctx, `SELECT id FROM districts ORDER BY id LIMIT 1`).Scan(&districtID); err != nil {
		t.Fatalf("need a seeded district: %v", err)
	}
	var reporterID string
	if err := pool.QueryRow(ctx, `SELECT id::text FROM users LIMIT 1`).Scan(&reporterID); err != nil {
		t.Fatalf("need a seeded user: %v", err)
	}

	hiddenID, err := s.Create(ctx, CreateIssueInput{
		Title: "canview-test hidden", CategorySlug: "other", DistrictID: districtID,
		ReporterID: reporterID, ReporterName: "Visibility Test", IsPublic: false,
	})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	t.Cleanup(func() { _ = s.Delete(context.Background(), hiddenID) })

	if ok, err := s.CanView(ctx, hiddenID, ""); err != nil || ok {
		t.Errorf("anonymous CanView(hidden) = %v, %v; want false, nil", ok, err)
	}
	if ok, err := s.CanView(ctx, hiddenID, reporterID); err != nil || !ok {
		t.Errorf("reporter CanView(hidden) = %v, %v; want true, nil", ok, err)
	}
	if ok, err := s.CanView(ctx, hiddenID, "00000000-0000-0000-0000-000000000000"); err != nil || ok {
		t.Errorf("stranger CanView(hidden) = %v, %v; want false, nil", ok, err)
	}
	if _, err := s.CanView(ctx, -1, ""); err == nil {
		t.Error("CanView(nonexistent) should return an error")
	}
}

// TestModeratorVisibilityLock: a moderator's hide locks the report, so its
// reporter can still see it but cannot make it public again (the lock is
// re-checked in the UPDATE); an admin making it public clears the lock. A
// NammaTN reply shows under the site's name, also on a hidden report.
func TestModeratorVisibilityLock(t *testing.T) {
	pool := testPool(t)
	ctx := context.Background()
	s := NewIssueStore(pool)

	var districtID int
	if err := pool.QueryRow(ctx, `SELECT id FROM districts ORDER BY id LIMIT 1`).Scan(&districtID); err != nil {
		t.Fatalf("need a seeded district: %v", err)
	}
	var reporterID string
	if err := pool.QueryRow(ctx, `SELECT id::text FROM users LIMIT 1`).Scan(&reporterID); err != nil {
		t.Fatalf("need a seeded user: %v", err)
	}
	id, err := s.Create(ctx, CreateIssueInput{
		Title: "lock-test report", CategorySlug: "other", DistrictID: districtID,
		ReporterID: reporterID, ReporterName: "Lock Test", IsPublic: true,
	})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	t.Cleanup(func() { _ = s.Delete(context.Background(), id) })

	// The reporter may hide and re-publish an unlocked report.
	if d, err := s.SetVisibility(ctx, id, reporterID, false); err != nil || d.IsPublic || d.VisibilityLocked {
		t.Fatalf("reporter hide: %+v, %v", d, err)
	}
	if d, err := s.SetVisibility(ctx, id, reporterID, true); err != nil || !d.IsPublic {
		t.Fatalf("reporter re-publish: %+v, %v", d, err)
	}

	// Moderator hide: hidden and locked.
	if err := s.AdminSetVisibility(ctx, id, false, ""); err != nil {
		t.Fatalf("admin hide: %v", err)
	}
	d, err := s.Get(ctx, id, reporterID)
	if err != nil || d.IsPublic || !d.VisibilityLocked {
		t.Fatalf("after admin hide: %+v, %v", d, err)
	}
	if ok, _ := s.CanView(ctx, id, ""); ok {
		t.Error("public can still see a moderator-hidden report")
	}
	if ok, _ := s.CanView(ctx, id, reporterID); !ok {
		t.Error("reporter lost access to their hidden report")
	}
	if _, err := s.SetVisibility(ctx, id, reporterID, true); !errors.Is(err, ErrVisibilityLocked) {
		t.Errorf("reporter re-publish of a locked report: err = %v, want ErrVisibilityLocked", err)
	}
	// Keeping it hidden is still allowed.
	if _, err := s.SetVisibility(ctx, id, reporterID, false); err != nil {
		t.Errorf("reporter hide of a locked report: %v", err)
	}
	if _, err := s.SetVisibility(ctx, id, "00000000-0000-0000-0000-000000000000", false); !errors.Is(err, ErrNotReporter) {
		t.Errorf("stranger: err = %v, want ErrNotReporter", err)
	}

	// NammaTN reply on the hidden report.
	u, err := s.AddPlatformReply(ctx, id, reporterID, "We have removed this number.")
	if err != nil {
		t.Fatalf("platform reply: %v", err)
	}
	if u.DisplayName != "NammaTN" || u.OfficialKind != "platform" || !u.IsOfficial || u.UpdateType != "official_reply" {
		t.Errorf("platform reply = %+v", u)
	}
	ups, err := s.ListUpdates(ctx, id)
	if err != nil || len(ups) == 0 || ups[0].DisplayName != "NammaTN" {
		t.Errorf("thread = %+v, %v", ups, err)
	}
	if _, err := s.AddPlatformReply(ctx, -1, reporterID, "x"); !errors.Is(err, ErrIssueNotFound) {
		t.Errorf("reply to a missing report: err = %v, want ErrIssueNotFound", err)
	}

	// Admin makes it public again: the lock is cleared.
	if err := s.AdminSetVisibility(ctx, id, true, ""); err != nil {
		t.Fatalf("admin publish: %v", err)
	}
	if d, err := s.Get(ctx, id, reporterID); err != nil || !d.IsPublic || d.VisibilityLocked {
		t.Fatalf("after admin publish: %+v, %v", d, err)
	}
	if err := s.AdminSetVisibility(ctx, -1, false, ""); !errors.Is(err, ErrIssueNotFound) {
		t.Errorf("admin hide of a missing report: err = %v, want ErrIssueNotFound", err)
	}
}
