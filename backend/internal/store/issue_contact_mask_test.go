package store

import (
	"context"
	"fmt"
	"math/rand/v2"
	"strings"
	"testing"
)

// A phone number or email typed into a report never leaves the API,
// though the stored text keeps it.
func TestIssueReadsMaskContactDetails(t *testing.T) {
	pool := testPool(t)
	ctx := context.Background()
	issues := NewIssueStore(pool)
	mark := fmt.Sprintf("mask-%d", rand.IntN(1_000_000_000))
	t.Cleanup(func() {
		_, _ = pool.Exec(context.Background(), `DELETE FROM issues WHERE title LIKE $1 || '%'`, mark)
	})
	var id int
	if err := pool.QueryRow(ctx, `
		INSERT INTO issues (title, description, is_public) VALUES ($1, $2, TRUE) RETURNING id`,
		mark+" call 98400 12345",
		"Contact me at someone@example.com or +91 98400-12345.").Scan(&id); err != nil {
		t.Fatalf("insert: %v", err)
	}

	d, err := issues.Get(ctx, id, "")
	if err != nil || d == nil {
		t.Fatalf("get: %v", err)
	}
	for _, s := range []string{d.Title, d.Description} {
		if strings.Contains(s, "98400") || strings.Contains(s, "@example.com") {
			t.Errorf("contact detail leaked: %q", s)
		}
	}
	if !strings.Contains(d.Description, "[email hidden]") || !strings.Contains(d.Title, "[phone number hidden]") {
		t.Errorf("want masks, got title %q description %q", d.Title, d.Description)
	}

	var stored string
	if err := pool.QueryRow(ctx, `SELECT description FROM issues WHERE id = $1`, id).Scan(&stored); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(stored, "someone@example.com") {
		t.Errorf("stored text changed: %q", stored)
	}
}
