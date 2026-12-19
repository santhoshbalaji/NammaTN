package store

import (
	"context"
	"fmt"
	"math/rand/v2"
	"strings"
	"testing"
)

// Each of the three signals alone makes a report indexable.
func TestIssueIndexable(t *testing.T) {
	forty := strings.Repeat("a", 40)
	tamil := strings.Repeat("க", 40) // counted in characters, not bytes
	for _, c := range []struct {
		name        string
		description string
		photo       bool
		reply       bool
		want        bool
	}{
		{name: "nothing", want: false},
		{name: "39 characters", description: forty[:39], want: false},
		{name: "39 characters padded with space", description: "\n\t  " + forty[:39] + "  \n", want: false},
		{name: "39 Tamil characters", description: strings.Repeat("க", 39), want: false},
		{name: "description alone", description: forty, want: true},
		{name: "Tamil description alone", description: tamil, want: true},
		{name: "photo alone", photo: true, want: true},
		{name: "update or reply alone", reply: true, want: true},
	} {
		if got := IssueIndexable(c.description, c.photo, c.reply); got != c.want {
			t.Errorf("%s: indexable = %v, want %v", c.name, got, c.want)
		}
	}
}

// The API's "indexable", the head fragment and the sitemap agree for every
// kind of report, and a hidden one is never offered.
func TestIssueIndexRuleAgreesEverywhere(t *testing.T) {
	pool := testPool(t)
	ctx := context.Background()
	issues := NewIssueStore(pool)
	seo := NewSEOStore(pool)
	mark := fmt.Sprintf("index-rule-%d", rand.IntN(1_000_000_000))
	t.Cleanup(func() {
		_, _ = pool.Exec(context.Background(), `DELETE FROM issues WHERE title LIKE $1 || '%'`, mark)
	})
	exec := func(sql string, args ...any) {
		t.Helper()
		if _, err := pool.Exec(ctx, sql, args...); err != nil {
			t.Fatalf("exec: %v", err)
		}
	}
	add := func(name, description, photo string, public bool) int {
		t.Helper()
		var id int
		if err := pool.QueryRow(ctx, `
			INSERT INTO issues (title, description, photo_url, is_public) VALUES ($1, $2, $3, $4) RETURNING id`,
			mark+" "+name, description, photo, public).Scan(&id); err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		return id
	}
	update := func(id int) {
		exec(`INSERT INTO issue_updates (issue_id, body) VALUES ($1, 'Still broken')`, id)
	}
	response := func(id int, removed bool) {
		exec(`INSERT INTO issue_x_responses (issue_id, post_id, author_handle, official, removed_at)
			VALUES ($1, $2, 'ChennaiCorp', TRUE, CASE WHEN $3 THEN now() END)`,
			id, fmt.Sprint(rand.Int64N(1<<62)), removed)
	}

	const long = "The street light outside the school has been off for a week."
	const photo = "https://media.nammatn.in/x.jpg"

	type fixture struct {
		id   int
		want bool
	}
	cases := map[string]fixture{}
	cases["thin"] = fixture{add("thin", "Broken", "", true), false}
	cases["description"] = fixture{add("description", long, "", true), true}
	cases["photo"] = fixture{add("photo", "Broken", photo, true), true}
	id := add("fix photo", "Broken", "", true)
	exec(`UPDATE issues SET fixed_photo_url = $2 WHERE id = $1`, id, photo)
	cases["fix photo"] = fixture{id, true}
	id = add("update", "Broken", "", true)
	update(id)
	cases["update"] = fixture{id, true}
	id = add("reply on X", "Broken", "", true)
	response(id, false)
	cases["reply on X"] = fixture{id, true}
	id = add("removed reply", "Broken", "", true)
	response(id, true)
	cases["removed reply"] = fixture{id, false}
	id = add("hidden", long, photo, false)
	update(id)
	cases["hidden"] = fixture{id, false}

	listed, err := IndexableIssues(ctx, pool)
	if err != nil {
		t.Fatalf("sitemap: %v", err)
	}
	inSitemap := map[int]bool{}
	for _, l := range listed {
		inSitemap[l.ID] = true
		if l.UpdatedAt.IsZero() {
			t.Errorf("issue %d has no change date", l.ID)
		}
	}
	for name, c := range cases {
		if inSitemap[c.id] != c.want {
			t.Errorf("%s: in sitemap = %v, want %v", name, inSitemap[c.id], c.want)
		}
		head, err := seo.Issue(ctx, c.id)
		if err != nil || head == nil {
			t.Fatalf("%s: head lookup: %v %v", name, head, err)
		}
		if head.Indexable() != c.want {
			t.Errorf("%s: head indexable = %v, want %v", name, head.Indexable(), c.want)
		}
		detail, err := issues.Get(ctx, c.id, "")
		if err != nil {
			t.Fatalf("%s: detail: %v", name, err)
		}
		if detail.Indexable != c.want {
			t.Errorf("%s: API indexable = %v, want %v", name, detail.Indexable, c.want)
		}
	}
	got, err := seo.Issue(ctx, cases["update"].id)
	if err != nil || got.Updates != 1 || got.CreatedAt.IsZero() || got.UpdatedAt.IsZero() {
		t.Errorf("head facts: %+v %v", got, err)
	}
}
