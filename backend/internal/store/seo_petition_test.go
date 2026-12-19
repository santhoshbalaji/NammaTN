package store

import (
	"context"
	"strings"
	"testing"
)

// The head, body and sitemap read petitions as an anonymous visitor does.
func TestSEOPetitionsAndSitemap(t *testing.T) {
	f := newPetitionFixture(t)
	ctx := context.Background()
	seo := NewSEOStore(f.pool)
	author := f.user("Kavitha R")
	body := strings.TrimSpace(strings.Repeat("reading rooms for everyone ", 8)) + " call 9876543210"
	full := f.petition(author, "Public library needed")
	thin := f.petition(author, "Public library needed again")
	hidden := f.petition(author, "Public library needed hidden")
	merged := f.petition(author, "Public library needed merged")
	f.exec(`UPDATE proposals SET body = $2 WHERE id = ANY($1)`, []int{full, hidden, merged}, body)
	f.exec(`UPDATE proposals SET visibility = 'hidden' WHERE id = $1`, hidden)
	f.exec(`UPDATE proposals SET visibility = 'merged', merged_into_id = $2 WHERE id = $1`, merged, full)

	p, err := seo.Petition(ctx, full)
	if err != nil || p == nil {
		t.Fatalf("petition: %v %v", p, err)
	}
	if !p.Indexable || p.AuthorFirstName != "Kavitha" || strings.Contains(p.Body, "9876543210") {
		t.Errorf("want the public, masked shape: %+v", p)
	}
	if p, err := seo.Petition(ctx, thin); err != nil || p == nil || p.Indexable {
		t.Errorf("thin: %v %v", p, err)
	}
	for name, id := range map[string]int{"hidden": hidden, "merged": merged, "missing": 2147483647} {
		if p, err := seo.Petition(ctx, id); err != nil || p != nil {
			t.Errorf("%s: want nothing, got %v %v", name, p, err)
		}
	}

	top, err := seo.TopPetitions(ctx)
	if err != nil || len(top) > 24 {
		t.Fatalf("top: %d %v", len(top), err)
	}
	for _, p := range top {
		if p.ID == hidden || p.ID == merged {
			t.Errorf("list carries petition %d, which is not published", p.ID)
		}
	}

	listed, err := IndexablePetitions(ctx, f.pool)
	if err != nil {
		t.Fatalf("sitemap: %v", err)
	}
	got := map[int]bool{}
	for _, l := range listed {
		got[l.ID] = true
		if l.UpdatedAt.IsZero() {
			t.Errorf("petition %d has no change date", l.ID)
		}
	}
	if !got[full] || got[thin] || got[hidden] || got[merged] {
		t.Errorf("sitemap: full %v thin %v hidden %v merged %v", got[full], got[thin], got[hidden], got[merged])
	}
}
