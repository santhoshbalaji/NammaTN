package store

import (
	"context"
	"strings"
	"testing"

	"nammatn/backend/internal/heritagedata"
)

func TestRemainingReferenceEvidence(t *testing.T) {
	s, err := loadRemainingReferenceSnapshot()
	if err != nil {
		t.Fatal(err)
	}
	sources := map[string]bool{}
	for _, source := range s.Sources {
		if len(source.SHA256) != 64 || source.RetrievedOn != s.CheckedOn {
			t.Fatalf("bad receipt: %+v", source)
		}
		sources[source.URL] = true
	}
	for _, o := range s.Officers {
		if !sources[o.SourceURL] || o.CheckedOn != s.CheckedOn || o.AsOf > s.CheckedOn {
			t.Fatalf("unsupported posting: %+v", o)
		}
		if o.ReviewStatus == "dated-primary-source" && o.AsOf == "" {
			t.Fatal("missing evidence date")
		}
		if strings.Contains(o.SourceURL, "detail_contact_hod") {
			t.Fatal("undated conflicting HOD audit was promoted to a current posting")
		}
	}
	if len(s.CivilIdentities) != 376 {
		t.Fatalf("civil identity count: %d", len(s.CivilIdentities))
	}
	for _, m := range s.Parliament {
		if !strings.HasPrefix(m.SourceURL, "https://sansad.in/ls/members/biographyM/") {
			t.Fatalf("unsupported MP: %+v", m)
		}
		if m.PCNumber == 16 && m.Party != "DMK" {
			t.Fatal("Namakkal party does not match Sansad")
		}
	}
}

func TestRemainingReferenceTransactionAndPreservation(t *testing.T) {
	pool, ctx := testPool(t), context.Background()
	s, err := loadRemainingReferenceSnapshot()
	if err != nil {
		t.Fatal(err)
	}
	// A late missing seat must roll back the earlier MP and provenance writes.
	bad := s
	bad.Version = "test-remaining-invalid"
	bad.Parliament = append(bad.Parliament[:0:0], s.Parliament...)
	bad.Parliament[0].Name = "Must roll back"
	bad.Parliament[len(bad.Parliament)-1].PCNumber = 999
	var before string
	if err = pool.QueryRow(ctx, `SELECT mp_name FROM parliamentary_constituencies WHERE pc_number=1`).Scan(&before); err != nil {
		t.Fatal(err)
	}
	if applied, err := applyRemainingReferenceRefresh(ctx, pool, bad); err == nil || applied {
		t.Fatal("invalid migration succeeded")
	}
	var after string
	if err = pool.QueryRow(ctx, `SELECT mp_name FROM parliamentary_constituencies WHERE pc_number=1`).Scan(&after); err != nil || after != before {
		t.Fatalf("failed migration leaked: %q %v", after, err)
	}
	var count int
	if err = pool.QueryRow(ctx, `SELECT count(*) FROM reference_data_refreshes WHERE version=$1`, bad.Version).Scan(&count); err != nil || count != 0 {
		t.Fatal("failed version was recorded")
	}
	if _, err = ApplyRemainingReferenceRefresh(ctx, pool); err != nil {
		t.Fatal(err)
	}
	if err = pool.QueryRow(ctx, `SELECT count(*) FROM parliamentary_constituencies WHERE mp_source LIKE 'https://sansad.in/%'`).Scan(&count); err != nil || count != 39 {
		t.Fatalf("MP count: %d %v", count, err)
	}
	if err = pool.QueryRow(ctx, `SELECT count(*) FROM ais_officers WHERE service='IFS' AND posting_review_status='dated-primary-source' AND posting_as_of='2026-10-08'`).Scan(&count); err != nil || count != 8 {
		t.Fatalf("dated forest postings: %d %v", count, err)
	}
	if err = pool.QueryRow(ctx, `SELECT count(*) FROM org_members om JOIN officer_assignments oa ON oa.target_type='org_member' AND oa.target_id=om.id JOIN ais_officers a ON a.id=oa.officer_id WHERE om.level='HOD' AND a.posting_review_status='dated-primary-source' AND ((om.designation ILIKE '%Head of Police Force%' AND a.name='Mahesh Kumar Aggarwal') OR (om.designation ILIKE '%Head of Forest Force%' AND a.name='A. Udhayan'))`).Scan(&count); err != nil || count != 2 {
		t.Fatalf("department head links: %d %v", count, err)
	}
	if err = pool.QueryRow(ctx, `SELECT count(*) FROM ais_officers WHERE posting_review_status='superseded' AND (designation<>'' OR current_posting<>'')`).Scan(&count); err != nil || count != 0 {
		t.Fatal("superseded office still exposed as a current posting")
	}
	if err = pool.QueryRow(ctx, `SELECT mp_name FROM parliamentary_constituencies WHERE pc_number=1`).Scan(&before); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_, _ = pool.Exec(ctx, `UPDATE parliamentary_constituencies SET mp_name=$1 WHERE pc_number=1`, before)
	})
	if _, err = pool.Exec(ctx, `UPDATE parliamentary_constituencies SET mp_name='Later verified MP' WHERE pc_number=1`); err != nil {
		t.Fatal(err)
	}
	if applied, err := ApplyRemainingReferenceRefresh(ctx, pool); err != nil || applied {
		t.Fatalf("reapplied: %v %v", applied, err)
	}
	if err = pool.QueryRow(ctx, `SELECT mp_name FROM parliamentary_constituencies WHERE pc_number=1`).Scan(&after); err != nil || after != "Later verified MP" {
		t.Fatal("restart overwrote later MP edit")
	}
}

func TestRemainingHeritageFreshness(t *testing.T) {
	if !strings.Contains(heritagedata.VisitFor("keeladi-excavation-site").Hours, "Closed Tuesdays") {
		t.Fatal("stale Keeladi closure")
	}
	if heritagedata.VisitFor("gingee-fort").Hours != "" {
		t.Fatal("unverified visiting hours exposed")
	}
	pool := testPool(t)
	s := NewHeritageStore(pool)
	if err := s.SeedReconcile(context.Background()); err != nil {
		t.Fatal(err)
	}
	gingee, err := s.GetBySlug(context.Background(), "gingee-fort")
	if err != nil || gingee == nil {
		t.Fatalf("Gingee: %v", err)
	}
	if gingee.Protection != "UNESCO" || gingee.ReferenceCheckedOn != "2026-10-13" || gingee.SourceURL != "https://whc.unesco.org/en/list/1739/" {
		t.Fatalf("stale Gingee: %+v", gingee)
	}
	keeladi, err := s.GetBySlug(context.Background(), "keeladi-excavation-site")
	if err != nil || keeladi == nil || !strings.Contains(keeladi.VisitHours, "Closed Tuesdays") {
		t.Fatalf("Keeladi: %+v %v", keeladi, err)
	}
}

func TestRemainingReferenceCivilHomonyms(t *testing.T) {
	pool, ctx := testPool(t), context.Background()
	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback(ctx)
	var id int
	if err = tx.QueryRow(ctx, `INSERT INTO ais_officers(name,service,batch_year,current_posting) VALUES('Reference Civil Homonym','IPS',2000,'Preserve this posting') RETURNING id`).Scan(&id); err != nil {
		t.Fatal(err)
	}
	s, err := loadRemainingReferenceSnapshot()
	if err != nil {
		t.Fatal(err)
	}
	s.CivilIdentities = append(s.CivilIdentities,
		reviewedPosting{Name: "Reference Civil Homonym", Service: "IPS", BatchYear: 2010},
		reviewedPosting{Name: "Reference Civil Homonym", Service: "IPS", BatchYear: 2016})
	if err = applyRemainingReferenceSnapshot(ctx, tx, s); err != nil {
		t.Fatal(err)
	}
	var batch int
	var posting string
	if err = tx.QueryRow(ctx, `SELECT batch_year,current_posting FROM ais_officers WHERE id=$1`, id).Scan(&batch, &posting); err != nil || batch != 2000 || posting != "Preserve this posting" {
		t.Fatalf("civil-list homonyms conflated: %d %s %v", batch, posting, err)
	}
}
