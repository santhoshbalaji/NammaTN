package store

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestBudgetWatchAgainstPostgres(t *testing.T) {
	ps := progressFixture(t)
	ctx := context.Background()
	if _, err := ps.pool.Exec(ctx, `
		CREATE TABLE roles(id serial PRIMARY KEY, name text UNIQUE);
		CREATE TABLE user_roles(user_id uuid, role_id int);
		INSERT INTO roles(name) VALUES ('admin'), ('citizen');
		INSERT INTO user_roles VALUES ('00000000-0000-0000-0000-000000000001', 1), ('00000000-0000-0000-0000-000000000002', 2);`); err != nil {
		t.Fatal(err)
	}
	// Idempotent, as at every boot.
	for i := 0; i < 2; i++ {
		if err := ps.EnsureWatchSchema(ctx); err != nil {
			t.Fatal(err)
		}
		if err := ps.EnsureBudgetWatchSchema(ctx); err != nil {
			t.Fatal(err)
		}
	}

	first := time.Date(2027, 2, 20, 10, 0, 0, 0, time.UTC)
	d := BudgetWatchDocument{FiscalYear: "2027-28", Dataset: "speech", URL: "https://financedept.tn.gov.in/BS.pdf", Title: "Speech",
		SourceKey: "budget-finance-speech", SHA256: "aa", SizeBytes: 90000, ETag: `"e"`, LastModified: "x", SeenCount: 1, FirstSeenAt: first, LastSeenAt: &first}
	if err := ps.SaveBudgetWatchDocument(ctx, d); err != nil {
		t.Fatal(err)
	}
	later := first.Add(2 * time.Hour)
	d.SeenCount, d.ConfirmedAt, d.ChangedAt, d.PreviousSHA256, d.SHA256, d.LastSeenAt, d.FirstSeenAt, d.CheckError = 2, &later, &later, "aa", "bb", &later, later, "HTTP 404"
	if err := ps.SaveBudgetWatchDocument(ctx, d); err != nil {
		t.Fatal(err)
	}
	got, err := ps.BudgetWatchDocuments(ctx, []string{"2027-28", "2025-26"})
	if err != nil || len(got) != 1 {
		t.Fatalf("documents: %d, %v", len(got), err)
	}
	g := got[0]
	if !g.FirstSeenAt.Equal(first) || g.SeenCount != 2 || g.SHA256 != "bb" || g.PreviousSHA256 != "aa" || g.ETag != `"e"` ||
		g.ConfirmedAt == nil || g.ChangedAt == nil || g.CheckError != "HTTP 404" {
		t.Fatalf("round trip: %+v", g)
	}
	if other, err := ps.BudgetWatchDocuments(ctx, []string{"2026-27"}); err != nil || len(other) != 0 {
		t.Fatalf("other year: %v %v", other, err)
	}

	for want, i := true, 0; i < 2; want, i = false, i+1 {
		if ok, err := ps.ClaimBudgetWatchAlert(ctx, "2027-28", "speech", "detected"); err != nil || ok != want {
			t.Fatalf("claim %d: %v %v", i, ok, err)
		}
	}
	if err := ps.ReleaseBudgetWatchAlert(ctx, "2027-28", "speech", "detected"); err != nil {
		t.Fatal(err)
	}
	if ok, err := ps.ClaimBudgetWatchAlert(ctx, "2027-28", "speech", "detected"); err != nil || !ok {
		t.Fatalf("claim after release: %v %v", ok, err)
	}

	admins, err := ps.AdminUserIDs(ctx)
	if err != nil || len(admins) != 1 || admins[0] != "00000000-0000-0000-0000-000000000001" {
		t.Fatalf("admins: %v %v", admins, err)
	}

	// Sources share the commitment watcher's table but stay apart in reads,
	// and a failing source remembers since when.
	if err := ps.UpsertWatchSource(ctx, "tn-press", "Press", "https://www.tn.gov.in/"); err != nil {
		t.Fatal(err)
	}
	if err := ps.UpsertWatchSource(ctx, "budget-finance-speech", "Speech", "https://financedept.tn.gov.in/"); err != nil {
		t.Fatal(err)
	}
	source := func() BudgetWatchSource {
		list, err := ps.BudgetWatchSources(ctx)
		if err != nil || len(list) != 1 {
			t.Fatalf("budget sources: %+v %v", list, err)
		}
		return list[0]
	}
	if err := ps.MarkWatchRun(ctx, "budget-finance-speech", 0, 0, errors.New("dial tcp: timeout")); err != nil {
		t.Fatal(err)
	}
	failed := source()
	if failed.FailingSince == nil || failed.LastSuccessAt != nil || failed.LastError == "" {
		t.Fatalf("failing: %+v", failed)
	}
	if err := ps.MarkWatchRun(ctx, "budget-finance-speech", 0, 0, errors.New("again")); err != nil {
		t.Fatal(err)
	}
	if again := source(); !again.FailingSince.Equal(*failed.FailingSince) {
		t.Fatalf("since moved: %v -> %v", failed.FailingSince, again.FailingSince)
	}
	if err := ps.MarkWatchRun(ctx, "budget-finance-speech", 250, 2, nil); err != nil {
		t.Fatal(err)
	}
	if ok := source(); ok.FailingSince != nil || ok.LastError != "" || ok.LastItems != 250 || ok.LastMatches != 2 {
		t.Fatalf("recovered: %+v", ok)
	}
	commitment, err := ps.WatchSources(ctx)
	if err != nil || len(commitment) != 1 || commitment[0].Key != "tn-press" {
		t.Fatalf("commitment sources: %+v %v", commitment, err)
	}
}
