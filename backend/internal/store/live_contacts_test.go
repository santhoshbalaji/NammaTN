package store

import (
	"context"
	"regexp"
	"testing"

	"nammatn/backend/internal/policedata"
)

// Official phone numbers / emails must never be embedded in the repository's
// seed data again: they are fetched live from the government source.
func TestEmbeddedReferenceDataHasNoContacts(t *testing.T) {
	contactKey := regexp.MustCompile(`(?i)"(phone|email|contactNo|mobile)"\s*:`)
	if m := contactKey.FindString(string(reviewedReferenceJSON)); m != "" {
		t.Fatalf("reviewed reference snapshot still carries contact field %s", m)
	}
	s, err := loadReferenceSnapshot()
	if err != nil {
		t.Fatalf("snapshot must still load (record counts unchanged): %v", err)
	}
	if len(s.Collectors) != 38 || len(s.Secretaries) != 40 {
		t.Fatalf("snapshot counts changed: collectors=%d secretaries=%d", len(s.Collectors), len(s.Secretaries))
	}
	// Police units and officers come only from the public Contact Us pages.
	for name, b := range map[string][]byte{"October": reviewedReferenceJSON, "November": novemberReferenceJSON} {
		if regexp.MustCompile(`digigov/contactUs|"police"\s*:`).Match(b) {
			t.Fatalf("%s snapshot still carries DigiGov police data", name)
		}
	}
	if len(policedata.SeedStations()) == 0 {
		t.Fatal("station seed must still load")
	}
}

func TestClearStoredOfficialContacts(t *testing.T) {
	pool := testPool(t)
	ctx := context.Background()
	if err := NewDepartmentStore(pool).EnsureSchema(ctx); err != nil {
		t.Fatalf("ensure departments: %v", err)
	}
	if err := NewDirectoryStore(pool).EnsureSchema(ctx); err != nil {
		t.Fatalf("ensure directory: %v", err)
	}
	slug := "test-live-contacts-clear"
	var deptID int
	if err := pool.QueryRow(ctx, `
		INSERT INTO departments (slug, name, category) VALUES ($1, 'Live Contacts Clear Test', 'Test')
		ON CONFLICT (slug) DO UPDATE SET name = EXCLUDED.name RETURNING id`, slug).Scan(&deptID); err != nil {
		t.Fatalf("seed department: %v", err)
	}
	t.Cleanup(func() { _, _ = pool.Exec(context.Background(), `DELETE FROM departments WHERE slug = $1`, slug) })
	var memberID int
	if err := pool.QueryRow(ctx, `
		INSERT INTO org_members (department_id, name, designation, level, email, phone, position)
		VALUES ($1, 'X', 'Secretary to Government', 'Secretary', 'x@example.gov.in', '20000001', 0) RETURNING id`, deptID).Scan(&memberID); err != nil {
		t.Fatalf("seed org member: %v", err)
	}
	district := "Live Contacts Test District"
	if _, err := pool.Exec(ctx, `
		INSERT INTO district_collectors (district, name, phone, sort_order) VALUES ($1, 'Y', '200001', 999)
		ON CONFLICT (district) DO UPDATE SET phone = EXCLUDED.phone`, district); err != nil {
		t.Fatalf("seed collector: %v", err)
	}
	t.Cleanup(func() {
		_, _ = pool.Exec(context.Background(), `DELETE FROM district_collectors WHERE district = $1`, district)
	})

	n, err := ClearStoredOfficialContacts(ctx, pool)
	if err != nil {
		t.Fatalf("clear: %v", err)
	}
	if n < 2 {
		t.Fatalf("cleared %d rows, want at least the 2 seeded", n)
	}
	var email, phone, colPhone *string
	if err := pool.QueryRow(ctx, `SELECT email, phone FROM org_members WHERE id = $1`, memberID).Scan(&email, &phone); err != nil {
		t.Fatal(err)
	}
	if err := pool.QueryRow(ctx, `SELECT phone FROM district_collectors WHERE district = $1`, district).Scan(&colPhone); err != nil {
		t.Fatal(err)
	}
	if email != nil || phone != nil || colPhone != nil {
		t.Fatalf("contacts not cleared: email=%v phone=%v collector=%v", email, phone, colPhone)
	}
	// Idempotent: nothing left to clear.
	if n, err := ClearStoredOfficialContacts(ctx, pool); err != nil || n != 0 {
		t.Fatalf("second run cleared %d (err %v), want 0", n, err)
	}
}

func TestLiveContactDepartmentMatching(t *testing.T) {
	mk := func(slug, name, hodOrg string, posts ...string) DepartmentRef {
		d := DepartmentRef{Slug: slug, Name: name, HODOrganisation: hodOrg, tokens: deptTokens(name)}
		for _, p := range posts {
			d.posts = append(d.posts, subjectTokens(p))
		}
		return d
	}
	refs := []DepartmentRef{
		mk("school-education", "School Education Department", "School Education Directorate", "Director of Elementary Education", "State Project Director, Samagra Shiksha"),
		mk("bc-mbc", "Backward Classes, Most Backward Classes and Minorities Welfare Department", ""),
		mk("health", "Health and Family Welfare Department", "", "Director of Medical Education"),
	}
	if i := MatchDepartmentIndex("School Education Department", refs); i != 0 {
		t.Fatalf("school education matched %d", i)
	}
	if i := MatchDepartmentIndex("BC, MBC &  Minorities Welfare Department", refs); i != 1 {
		t.Fatalf("BC/MBC alias matched %d", i)
	}
	if i := MatchDepartmentIndex("Tourism, Culture and Religious Endowments Department", refs); i != -1 {
		t.Fatalf("unrelated department matched %d", i)
	}
	se := refs[0]
	if se.DirectorateScore("School Education Directorate") <= se.DirectorateScore("Elementary Education") {
		t.Fatal("the synced HOD organisation must outrank other directorates")
	}
	if se.DirectorateScore("Elementary Education") == 0 || se.DirectorateScore("Samagra Shiksha") == 0 {
		t.Fatal("directorates behind the department's posts must be relevant")
	}
	if se.DirectorateScore("Fire and Rescue Service") != 0 {
		t.Fatal("unrelated directorate must not be relevant")
	}
}
