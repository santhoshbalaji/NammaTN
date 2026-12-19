package handler

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"nammatn/backend/internal/auth"
	"nammatn/backend/internal/store"
)

func freshUser(t *testing.T, pool *pgxpool.Pool, label string) (id, email string) {
	t.Helper()
	email = fmt.Sprintf("%s+%d@test.local", label, time.Now().UnixNano())
	if err := pool.QueryRow(context.Background(),
		`INSERT INTO users (email, display_name) VALUES ($1, 'DR Test') RETURNING id::text`, email).Scan(&id); err != nil {
		t.Fatalf("create user: %v", err)
	}
	t.Cleanup(func() { _, _ = pool.Exec(context.Background(), `DELETE FROM users WHERE id=$1`, id) })
	return id, email
}

func TestDataExportContainsUsersReport(t *testing.T) {
	pool := testPool(t)
	uid, email := freshUser(t, pool, "export")
	issues := store.NewIssueStore(pool)
	iid, err := issues.Create(context.Background(), store.CreateIssueInput{
		Title: "my export report", CategorySlug: "other", ReporterID: uid, ReporterName: "DR Test", IsPublic: true,
	})
	if err != nil {
		t.Fatalf("create issue: %v", err)
	}
	t.Cleanup(func() { _ = issues.Delete(context.Background(), iid) })

	h := NewDataRightsHandler(pool, store.NewUserStore(pool))
	req := httptest.NewRequest(http.MethodGet, "/api/v1/me/data-export", nil)
	req = req.WithContext(auth.WithClaims(req.Context(), &auth.Claims{UserID: uid, Email: email}))
	rec := httptest.NewRecorder()
	h.Export(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d", rec.Code)
	}
	if cd := rec.Header().Get("Content-Disposition"); !strings.Contains(cd, "nammatn-my-data.json") {
		t.Errorf("missing download header: %q", cd)
	}
	body := rec.Body.String()
	if !strings.Contains(body, email) {
		t.Error("export missing the user's email")
	}
	if !strings.Contains(body, strconv.Itoa(iid)) {
		t.Error("export missing the user's authored report id")
	}
}

func TestDeleteMeErasesAccountAndAnonymizes(t *testing.T) {
	pool := testPool(t)
	ctx := context.Background()
	uid, email := freshUser(t, pool, "erase")
	issues := store.NewIssueStore(pool)
	iid, err := issues.Create(ctx, store.CreateIssueInput{
		Title: "report to anonymize", CategorySlug: "other", ReporterID: uid, ReporterName: "Real Name", IsPublic: true,
	})
	if err != nil {
		t.Fatalf("create issue: %v", err)
	}
	t.Cleanup(func() { _ = issues.Delete(context.Background(), iid) })

	h := NewDataRightsHandler(pool, store.NewUserStore(pool))
	req := httptest.NewRequest(http.MethodDelete, "/api/v1/me", nil)
	req = req.WithContext(auth.WithClaims(req.Context(), &auth.Claims{UserID: uid, Email: email}))
	rec := httptest.NewRecorder()
	h.DeleteMe(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d", rec.Code)
	}

	// User row gone.
	var exists bool
	_ = pool.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM users WHERE id=$1)`, uid).Scan(&exists)
	if exists {
		t.Error("user row still present after erasure")
	}
	// The public report survives but is anonymized (reporter detached + name scrubbed).
	var reporterID *string
	var reporterName string
	if err := pool.QueryRow(ctx, `SELECT reporter_user_id::text, reporter_name FROM issues WHERE id=$1`, iid).Scan(&reporterID, &reporterName); err != nil {
		t.Fatalf("read issue after erasure: %v", err)
	}
	if reporterID != nil {
		t.Error("reporter_user_id not detached on erasure")
	}
	if reporterName != "" {
		t.Errorf("reporter_name not scrubbed on erasure: %q", reporterName)
	}
}
