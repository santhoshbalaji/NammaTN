package store

import (
	"context"
	"regexp"
	"testing"
)

func TestReferenceRefreshNovemberSnapshotIntegrity(t *testing.T) {
	s, err := loadNovemberReferenceSnapshot()
	if err != nil {
		t.Fatal(err)
	}
	// Official contacts are fetched live; none may be embedded.
	contact := regexp.MustCompile(`(?i)"(phone|email|contactNo|address)"|@[a-z0-9-]+\.(gov|nic)\.in|\b[6-9][0-9]{9}\b|\b0?44[- ]?[0-9]{8}\b`)
	if m := contact.FindString(string(novemberReferenceJSON)); m != "" {
		t.Fatalf("contact detail embedded in snapshot: %q", m)
	}
	if len(s.Secretaries) != 3 || len(s.IASPostings) != 1 || len(s.IASSuperseded) != 1 {
		t.Fatalf("unexpected reviewed change counts: %d %d %d", len(s.Secretaries), len(s.IASPostings), len(s.IASSuperseded))
	}
	for _, sec := range s.Secretaries {
		if sec.Slug == "agriculture" && sec.IASIdentity != "" {
			t.Fatal("ambiguous Agriculture identity was linked")
		}
	}
}

func TestReferenceRefreshNovemberAppliesOnceAndKeepsEdits(t *testing.T) {
	pool := testPool(t)
	ctx := context.Background()
	if _, err := ApplyReviewedReferenceRefresh(ctx, pool); err != nil {
		t.Fatal(err)
	}
	if _, err := ApplyRemainingReferenceRefresh(ctx, pool); err != nil {
		t.Fatal(err)
	}
	s, err := loadNovemberReferenceSnapshot()
	if err != nil {
		t.Fatal(err)
	}
	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback(ctx)
	// Simulate a database on which the October values are present, plus an
	// administrator edit to the Transport card made after October.
	card := func(slug string) string {
		var name string
		if err := tx.QueryRow(ctx, `SELECT om.name FROM org_members om JOIN departments d ON d.id=om.department_id WHERE d.slug=$1 AND om.level='Secretary' AND om.designation <> 'Chief Secretary to Government' ORDER BY om.position,om.id LIMIT 1`, slug).Scan(&name); err != nil {
			t.Fatal(err)
		}
		return name
	}
	setCard := func(slug, name string) {
		if _, err := tx.Exec(ctx, `UPDATE org_members SET name=$2 WHERE id=(SELECT om.id FROM org_members om JOIN departments d ON d.id=om.department_id WHERE d.slug=$1 AND om.level='Secretary' AND om.designation <> 'Chief Secretary to Government' ORDER BY om.position,om.id LIMIT 1)`, slug, name); err != nil {
			t.Fatal(err)
		}
	}
	for _, sec := range s.Secretaries {
		setCard(sec.Slug, sec.OldName)
	}
	setCard("transport", "Administrator verified name")
	if err = applyNovemberReferenceSnapshot(ctx, tx, s); err != nil {
		t.Fatal(err)
	}
	if got := card("home"); got != "Thiru A Karthik, IAS" {
		t.Fatalf("home secretary: %q", got)
	}
	if got := card("transport"); got != "Administrator verified name" {
		t.Fatalf("administrator edit overwritten: %q", got)
	}
	var linked string
	if err = tx.QueryRow(ctx, `SELECT a.name FROM officer_assignments oa JOIN ais_officers a ON a.id=oa.officer_id JOIN org_members om ON oa.target_type='org_member' AND om.id=oa.target_id JOIN departments d ON d.id=om.department_id WHERE d.slug='home' AND om.level='Secretary' AND om.name='Thiru A Karthik, IAS'`).Scan(&linked); err != nil || referenceOfficerKey(linked) != referenceOfficerKey("A. Karthik") {
		t.Fatalf("home card link: %q %v", linked, err)
	}
	// No police unit is seeded (units come only from the public Contact Us pages).
	var units int
	if err = tx.QueryRow(ctx, `SELECT count(*) FROM police_units WHERE name='GRP TRICHY'`).Scan(&units); err != nil || units != 0 {
		t.Fatalf("police unit seeded: %d %v", units, err)
	}
}

func TestReferenceRefreshNovemberIsVersioned(t *testing.T) {
	pool := testPool(t)
	ctx := context.Background()
	if _, err := ApplyReviewedReferenceRefresh(ctx, pool); err != nil {
		t.Fatal(err)
	}
	if _, err := ApplyRemainingReferenceRefresh(ctx, pool); err != nil {
		t.Fatal(err)
	}
	if _, err := ApplyNovemberReferenceRefresh(ctx, pool); err != nil {
		t.Fatal(err)
	}
	applied, err := ApplyNovemberReferenceRefresh(ctx, pool)
	if err != nil || applied {
		t.Fatalf("November snapshot reapplied: %v %v", applied, err)
	}
	var n int
	if err = pool.QueryRow(ctx, `SELECT count(*) FROM reference_data_refreshes WHERE version='reference-2026-11-15-v1' AND jsonb_array_length(sources) > 90`).Scan(&n); err != nil || n != 1 {
		t.Fatalf("version marker: %d %v", n, err)
	}
}
