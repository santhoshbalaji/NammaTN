package store

import (
	"context"
	"strings"
	"testing"
)

// Ideas must never publish the author's (or responder's) email address, and
// mobile numbers pasted into the text are masked on read.
func TestProposalPublicFieldsCarryNoContactDetails(t *testing.T) {
	pool := testPool(t)
	ctx := context.Background()
	s := NewParticipationStore(pool)
	if err := s.EnsureSchema(ctx); err != nil {
		t.Fatalf("schema: %v", err)
	}
	var named, unnamed string
	if err := pool.QueryRow(ctx, `INSERT INTO users (email, display_name) VALUES ('pp-named@example.com', 'Kavitha R') RETURNING id`).Scan(&named); err != nil {
		t.Fatalf("user: %v", err)
	}
	if err := pool.QueryRow(ctx, `INSERT INTO users (email, display_name) VALUES ('pp-unnamed@example.com', 'pp-unnamed@example.com') RETURNING id`).Scan(&unnamed); err != nil {
		t.Fatalf("user: %v", err)
	}
	t.Cleanup(func() {
		_, _ = pool.Exec(ctx, `DELETE FROM proposals WHERE author_user_id IN ($1,$2)`, named, unnamed)
		_, _ = pool.Exec(ctx, `DELETE FROM users WHERE id IN ($1,$2)`, named, unnamed)
	})
	// Rows as the old handler wrote them: the email in author_name/responder_name.
	var a, b int
	if err := pool.QueryRow(ctx, `INSERT INTO proposals (title, body, author_user_id, author_name, responder_name)
		VALUES ('Need a library', 'Call me on 9488253981 or pp-named@example.com', $1, 'pp-named@example.com', 'officer@tn.gov.in') RETURNING id`, named).Scan(&a); err != nil {
		t.Fatalf("insert: %v", err)
	}
	if err := pool.QueryRow(ctx, `INSERT INTO proposals (title, author_user_id, author_name) VALUES ('Need a park', $1, 'pp-unnamed@example.com') RETURNING id`, unnamed).Scan(&b); err != nil {
		t.Fatalf("insert: %v", err)
	}
	pa, err := s.GetProposal(ctx, a, "")
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if pa.AuthorName != "Kavitha" || pa.ResponderName != "Department official" {
		t.Fatalf("labels = %q / %q", pa.AuthorName, pa.ResponderName)
	}
	if strings.Contains(pa.Body, "9488253981") || strings.Contains(pa.Body, "@") {
		t.Fatalf("body still carries contact details: %q", pa.Body)
	}
	pb, err := s.GetProposal(ctx, b, "")
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if pb.AuthorName != "Citizen" {
		t.Fatalf("author label = %q, want Citizen", pb.AuthorName)
	}
	// The boot backfill removes the stored email copies.
	if err := s.EnsureSchema(ctx); err != nil {
		t.Fatalf("schema: %v", err)
	}
	var left int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM proposals WHERE id IN ($1,$2) AND (author_name LIKE '%@%' OR responder_name LIKE '%@%')`, a, b).Scan(&left); err != nil || left != 0 {
		t.Fatalf("stored emails left = %d (%v)", left, err)
	}
}
