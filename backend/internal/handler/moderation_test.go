package handler

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"

	"nammatn/backend/internal/auth"
	"nammatn/backend/internal/store"
)

// withClaimsAndParam wires both the authenticated caller and a chi {id} path param
// onto a request, the way the router would at runtime.
func withClaimsAndParam(req *http.Request, uid, email, id string) *http.Request {
	req = req.WithContext(auth.WithClaims(req.Context(), &auth.Claims{UserID: uid, Email: email}))
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("id", id)
	return req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))
}

func TestBlockUnblockRoundTrip(t *testing.T) {
	pool := testPool(t)
	blocker, blockerEmail := freshUser(t, pool, "blocker")
	blocked, _ := freshUser(t, pool, "blocked")

	mod := store.NewModerationStore(pool)
	if err := mod.EnsureSchema(context.Background()); err != nil {
		t.Fatalf("ensure schema: %v", err)
	}
	h := NewModerationHandler(mod, store.NewIssueStore(pool), nil)

	// Block.
	rec := httptest.NewRecorder()
	h.BlockUser(rec, withClaimsAndParam(httptest.NewRequest(http.MethodPost, "/api/v1/users/"+blocked+"/block", nil), blocker, blockerEmail, blocked))
	if rec.Code != http.StatusOK {
		t.Fatalf("block status = %d, body=%s", rec.Code, rec.Body.String())
	}

	// MyBlocks now contains the blocked id.
	rec = httptest.NewRecorder()
	h.MyBlocks(rec, httptest.NewRequest(http.MethodGet, "/api/v1/me/blocks", nil).WithContext(auth.WithClaims(context.Background(), &auth.Claims{UserID: blocker, Email: blockerEmail})))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), blocked) {
		t.Fatalf("expected blocked id in list; status=%d body=%s", rec.Code, rec.Body.String())
	}

	// Unblock.
	rec = httptest.NewRecorder()
	h.UnblockUser(rec, withClaimsAndParam(httptest.NewRequest(http.MethodDelete, "/api/v1/users/"+blocked+"/block", nil), blocker, blockerEmail, blocked))
	if rec.Code != http.StatusOK {
		t.Fatalf("unblock status = %d", rec.Code)
	}
	rec = httptest.NewRecorder()
	h.MyBlocks(rec, httptest.NewRequest(http.MethodGet, "/api/v1/me/blocks", nil).WithContext(auth.WithClaims(context.Background(), &auth.Claims{UserID: blocker, Email: blockerEmail})))
	if strings.Contains(rec.Body.String(), blocked) {
		t.Fatalf("blocked id should be gone after unblock: %s", rec.Body.String())
	}
}

func TestBlockSelfRejected(t *testing.T) {
	pool := testPool(t)
	uid, email := freshUser(t, pool, "selfblock")
	h := NewModerationHandler(store.NewModerationStore(pool), store.NewIssueStore(pool), nil)
	rec := httptest.NewRecorder()
	h.BlockUser(rec, withClaimsAndParam(httptest.NewRequest(http.MethodPost, "/api/v1/users/"+uid+"/block", nil), uid, email, uid))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("blocking yourself should be 400, got %d", rec.Code)
	}
}

func TestFlagContentValidation(t *testing.T) {
	pool := testPool(t)
	uid, email := freshUser(t, pool, "flagger")
	mod := store.NewModerationStore(pool)
	if err := mod.EnsureSchema(context.Background()); err != nil {
		t.Fatalf("ensure schema: %v", err)
	}
	h := NewModerationHandler(mod, store.NewIssueStore(pool), nil)

	call := func(bodyJSON string) int {
		req := httptest.NewRequest(http.MethodPost, "/api/v1/flags", strings.NewReader(bodyJSON))
		req = req.WithContext(auth.WithClaims(req.Context(), &auth.Claims{UserID: uid, Email: email}))
		rec := httptest.NewRecorder()
		h.FlagContent(rec, req)
		return rec.Code
	}

	if got := call(`{"targetType":"nonsense","targetId":"1","reason":"spam"}`); got != http.StatusBadRequest {
		t.Errorf("invalid target type: want 400, got %d", got)
	}
	if got := call(`{"targetType":"issue","targetId":"1","reason":"not_a_reason"}`); got != http.StatusBadRequest {
		t.Errorf("invalid reason: want 400, got %d", got)
	}
	if got := call(`{"targetType":"issue","targetId":"42","reason":"harassment","note":"names a private person"}`); got != http.StatusOK {
		t.Errorf("valid flag: want 200, got %d", got)
	}
	// Re-flagging the same item is idempotent, not an error.
	if got := call(`{"targetType":"issue","targetId":"42","reason":"harassment"}`); got != http.StatusOK {
		t.Errorf("re-flag idempotent: want 200, got %d", got)
	}
}

func TestAdminModerationQueueHide(t *testing.T) {
	pool := testPool(t)
	uid, email := freshUser(t, pool, "modadmin")
	issues := store.NewIssueStore(pool)
	iid, err := issues.Create(context.Background(), store.CreateIssueInput{
		Title: "flagged report", CategorySlug: "other", ReporterID: uid, ReporterName: "Mod Test", IsPublic: true,
	})
	if err != nil {
		t.Fatalf("create issue: %v", err)
	}
	t.Cleanup(func() { _ = issues.Delete(context.Background(), iid) })

	mod := store.NewModerationStore(pool)
	if err := mod.EnsureSchema(context.Background()); err != nil {
		t.Fatalf("ensure schema: %v", err)
	}
	// The queue joins petitions' visibility columns, which boot adds.
	if err := store.NewParticipationStore(pool).EnsureSchema(context.Background()); err != nil {
		t.Fatalf("participation schema: %v", err)
	}
	// A citizen flags the report.
	if err := mod.FlagContent(context.Background(), uid, "issue", strconvItoa(iid), "harassment", ""); err != nil {
		t.Fatalf("flag: %v", err)
	}
	h := NewModerationHandler(mod, issues, nil)

	// The queue surfaces the flagged issue.
	rec := httptest.NewRecorder()
	h.AdminListFlags(rec, httptest.NewRequest(http.MethodGet, "/api/v1/admin/flags", nil).
		WithContext(auth.WithClaims(context.Background(), &auth.Claims{UserID: uid, Email: email})))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "flagged report") {
		t.Fatalf("queue should list the flagged issue: %d %s", rec.Code, rec.Body.String())
	}

	// Admin hides it from public view.
	rec = httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/v1/admin/flags/action",
		strings.NewReader(`{"targetType":"issue","targetId":"`+strconvItoa(iid)+`","action":"hide"}`))
	req = req.WithContext(auth.WithClaims(req.Context(), &auth.Claims{UserID: uid, Email: email}))
	h.AdminActOnFlag(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("hide action: %d %s", rec.Code, rec.Body.String())
	}

	// The issue is now non-public and its flags are resolved (queue empty for it).
	var isPublic bool
	if err := pool.QueryRow(context.Background(), `SELECT is_public FROM issues WHERE id=$1`, iid).Scan(&isPublic); err != nil {
		t.Fatalf("read visibility: %v", err)
	}
	if isPublic {
		t.Errorf("issue should be hidden after action")
	}
	var open int
	_ = pool.QueryRow(context.Background(), `SELECT COUNT(*) FROM content_flags WHERE target_type='issue' AND target_id=$1 AND status='open'`, strconvItoa(iid)).Scan(&open)
	if open != 0 {
		t.Errorf("flags should be resolved, still %d open", open)
	}
}

func strconvItoa(i int) string { return strconv.Itoa(i) }

// TestFlagAndRemoveXTimelineItem covers the App Store 1.2 path for third-party
// X content shown in the app: a citizen flags an X post on an issue's timeline,
// it appears in the admin queue with its text, and "remove" soft-removes it.
func TestFlagAndRemoveXTimelineItem(t *testing.T) {
	pool := testPool(t)
	ctx := context.Background()
	uid, email := freshUser(t, pool, "xflag")
	issues := store.NewIssueStore(pool)
	iid, err := issues.Create(ctx, store.CreateIssueInput{
		Title: "x flag report", CategorySlug: "other", ReporterID: uid, ReporterName: "X Flag", IsPublic: true,
	})
	if err != nil {
		t.Fatalf("create issue: %v", err)
	}
	t.Cleanup(func() { _ = issues.Delete(context.Background(), iid) })

	var postID int64
	if err := pool.QueryRow(ctx, `INSERT INTO issue_x_posts(issue_id, post_id, stage, author_handle, text)
		VALUES ($1, $2, 'initial', 'someone', 'abusive post text') RETURNING id`,
		iid, "9"+strconvItoa(iid)+"001").Scan(&postID); err != nil {
		t.Fatalf("seed x post: %v", err)
	}
	target := strconv.FormatInt(postID, 10)

	mod := store.NewModerationStore(pool)
	if err := mod.EnsureSchema(ctx); err != nil {
		t.Fatalf("ensure schema: %v", err)
	}
	if err := store.NewParticipationStore(pool).EnsureSchema(ctx); err != nil {
		t.Fatalf("participation schema: %v", err)
	}
	if err := mod.FlagContent(ctx, uid, "x_post", target, "harassment", ""); err != nil {
		t.Fatalf("flag x post: %v", err)
	}
	h := NewModerationHandler(mod, issues, nil)

	rec := httptest.NewRecorder()
	h.AdminListFlags(rec, httptest.NewRequest(http.MethodGet, "/api/v1/admin/flags", nil).
		WithContext(auth.WithClaims(ctx, &auth.Claims{UserID: uid, Email: email})))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "abusive post text") {
		t.Fatalf("queue should list the flagged X post: %d %s", rec.Code, rec.Body.String())
	}

	rec = httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/v1/admin/flags/action",
		strings.NewReader(`{"targetType":"x_post","targetId":"`+target+`","action":"remove"}`))
	req = req.WithContext(auth.WithClaims(req.Context(), &auth.Claims{UserID: uid, Email: email}))
	h.AdminActOnFlag(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("remove action: %d %s", rec.Code, rec.Body.String())
	}
	var removed bool
	if err := pool.QueryRow(ctx, `SELECT removed_at IS NOT NULL FROM issue_x_posts WHERE id=$1`, postID).Scan(&removed); err != nil {
		t.Fatalf("read x post: %v", err)
	}
	if !removed {
		t.Error("flagged X post should be soft-removed")
	}
	var open int
	_ = pool.QueryRow(ctx, `SELECT COUNT(*) FROM content_flags WHERE target_type='x_post' AND target_id=$1 AND status='open'`, target).Scan(&open)
	if open != 0 {
		t.Errorf("flags should be resolved, still %d open", open)
	}
}
