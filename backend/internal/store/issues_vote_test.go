package store

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// makeUser inserts a throwaway user with a unique email and returns its id.
func makeUser(t *testing.T, pool *pgxpool.Pool, label string) string {
	t.Helper()
	var id string
	email := fmt.Sprintf("%s+%d@test.local", label, time.Now().UnixNano())
	if err := pool.QueryRow(context.Background(),
		`INSERT INTO users (email) VALUES ($1) RETURNING id::text`, email).Scan(&id); err != nil {
		t.Fatalf("create user %s: %v", label, err)
	}
	return id
}

// TestVoteVerifyStateMachine pins the shared community-verification state machine
// end-to-end: confirmations cross the threshold to verified, the reporter cannot
// vote on their own issue, the fix gate is closed until the issue is marked
// fixed, and confirming the fix resolves it. Gated on TEST_DATABASE_URL.
func TestVoteVerifyStateMachine(t *testing.T) {
	pool := testPool(t)
	ctx := context.Background()
	s := NewIssueStore(pool)

	reporter := makeUser(t, pool, "reporter")
	voters := []string{makeUser(t, pool, "v1"), makeUser(t, pool, "v2"), makeUser(t, pool, "v3")}
	cleanupUsers(t, pool, append(voters, reporter))

	id, err := s.Create(ctx, CreateIssueInput{
		Title: "vote state machine", CategorySlug: "other",
		ReporterID: reporter, ReporterName: "Reporter", IsPublic: true,
	})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	t.Cleanup(func() { _ = s.Delete(context.Background(), id) })

	mustStatus := func(want string) {
		t.Helper()
		d, err := s.Get(ctx, id, "")
		if err != nil {
			t.Fatalf("get: %v", err)
		}
		if d.DisplayStatus != want {
			t.Fatalf("displayStatus = %q, want %q (report=%q fix=%q)", d.DisplayStatus, want, d.ReportStatus, d.FixStatus)
		}
	}

	mustStatus("unverified")

	// Reporter may not verify their own report.
	if _, err := s.Vote(ctx, id, reporter, "report", "confirm"); !errors.Is(err, ErrReporterCannotVote) {
		t.Fatalf("reporter vote: got %v, want ErrReporterCannotVote", err)
	}

	// The fix gate is closed until the issue is marked fixed.
	if _, err := s.Vote(ctx, id, voters[0], "fix", "confirm"); !errors.Is(err, ErrFixNotStarted) {
		t.Fatalf("early fix vote: got %v, want ErrFixNotStarted", err)
	}

	// Two confirmations is below the threshold of 3 → still unverified.
	for _, v := range voters[:2] {
		if _, err := s.Vote(ctx, id, v, "report", "confirm"); err != nil {
			t.Fatalf("confirm: %v", err)
		}
	}
	mustStatus("unverified")

	// The third confirmation crosses the threshold → verified.
	if _, err := s.Vote(ctx, id, voters[2], "report", "confirm"); err != nil {
		t.Fatalf("confirm 3: %v", err)
	}
	mustStatus("verified")

	// Reporter marks it fixed → awaiting fix confirmation.
	if _, err := s.MarkFixed(ctx, id, reporter, "fixed it", ""); err != nil {
		t.Fatalf("mark fixed: %v", err)
	}
	mustStatus("fix_pending")

	// Three fix confirmations resolve it.
	for _, v := range voters {
		if _, err := s.Vote(ctx, id, v, "fix", "confirm"); err != nil {
			t.Fatalf("fix confirm: %v", err)
		}
	}
	mustStatus("resolved")
}

// TestVoteDisputeStateMachine pins the dispute path: enough disputes flip a
// pending report to disputed. Gated on TEST_DATABASE_URL.
func TestVoteDisputeStateMachine(t *testing.T) {
	pool := testPool(t)
	ctx := context.Background()
	s := NewIssueStore(pool)

	reporter := makeUser(t, pool, "drep")
	voters := []string{makeUser(t, pool, "dv1"), makeUser(t, pool, "dv2"), makeUser(t, pool, "dv3")}
	cleanupUsers(t, pool, append(voters, reporter))

	id, err := s.Create(ctx, CreateIssueInput{
		Title: "dispute state machine", CategorySlug: "other",
		ReporterID: reporter, ReporterName: "Reporter", IsPublic: true,
	})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	t.Cleanup(func() { _ = s.Delete(context.Background(), id) })

	for _, v := range voters {
		if _, err := s.Vote(ctx, id, v, "report", "dispute"); err != nil {
			t.Fatalf("dispute: %v", err)
		}
	}
	d, err := s.Get(ctx, id, "")
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if d.DisplayStatus != "disputed" {
		t.Fatalf("displayStatus = %q, want disputed (report=%q)", d.DisplayStatus, d.ReportStatus)
	}
}

func cleanupUsers(t *testing.T, pool *pgxpool.Pool, ids []string) {
	t.Cleanup(func() {
		for _, id := range ids {
			_, _ = pool.Exec(context.Background(), `DELETE FROM users WHERE id = $1`, id)
		}
	})
}
