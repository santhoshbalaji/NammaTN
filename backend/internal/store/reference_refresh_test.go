package store

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"nammatn/backend/internal/constituencydata"
	"nammatn/backend/internal/deptdata"
	"nammatn/backend/internal/hrmdata"
)

func TestReviewedSnapshotIntegrity(t *testing.T) {
	if referenceOfficerKey("Thiru M. Vallalar, I.A.S.") != referenceOfficerKey("Vallalar M") {
		t.Fatal("initial placement changed identity")
	}
	if referenceOfficerKey("Suresh Kumar") == referenceOfficerKey("Kumar Suresh") {
		t.Fatal("different ordered names conflated")
	}
	s, err := loadReferenceSnapshot()
	if err != nil {
		t.Fatal(err)
	}
	for _, a := range s.Assembly {
		if a.ACNumber == 35 || a.ACNumber == 101 {
			if a.Party != "TVK" || !strings.Contains(a.SourceURL, "ResultAcByeOct2026") {
				t.Fatalf("stale by-election record: %+v", a)
			}
		}
		if a.ACNumber == 188 && (a.Party != "INC" || !strings.Contains(a.Name, "VISWANATHAN")) {
			t.Fatalf("wrong Higher Education minister seat: %+v", a)
		}
	}
	for _, src := range s.Sources {
		if len(src.SHA256) != 64 || src.RetrievedOn != s.CheckedOn || !strings.HasPrefix(src.URL, "https://") {
			t.Fatalf("invalid source receipt: %+v", src)
		}
	}
	for _, a := range s.Achievements {
		if a.AchievedDate > s.CheckedOn || !strings.HasPrefix(a.SourceURL, "https://cms.tn.gov.in/") {
			t.Fatalf("unverified or future achievement: %+v", a)
		}
	}
	ministers := deptdata.Ministers()
	if len(ministers) != 35 {
		t.Fatalf("cabinet rows: %d", len(ministers))
	}
	for _, m := range ministers {
		if m.Name == "A. Maduraiveeran" {
			t.Fatal("losing candidate remains in cabinet")
		}
		if m.AC == 188 && m.Party != "INC" {
			t.Fatal("incorrect Melur minister party")
		}
	}
}

func TestReviewedSnapshotAppliesConsistentPublicRecords(t *testing.T) {
	pool := testPool(t)
	ctx := context.Background()
	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback(ctx)
	snapshot, err := loadReferenceSnapshot()
	if err != nil {
		t.Fatal(err)
	}
	if err = applyReviewedReferenceSnapshot(ctx, tx, snapshot); err != nil {
		t.Fatal(err)
	}
	var count int
	if err = tx.QueryRow(ctx, `SELECT count(*) FROM assembly_constituencies WHERE ac_number IN(35,101) AND mla_party='TVK' AND mla_source LIKE '%ResultAcByeOct2026%'`).Scan(&count); err != nil || count != 2 {
		t.Fatalf("by-election seats: %d, %v", count, err)
	}
	var name string
	if err = tx.QueryRow(ctx, `SELECT om.name FROM org_members om JOIN departments d ON d.id=om.department_id WHERE d.slug='social-reforms' AND om.level='Secretary' ORDER BY om.id LIMIT 1`).Scan(&name); err != nil || !strings.Contains(name, "Vallalar") {
		t.Fatalf("social-reforms secretary: %s, %v", name, err)
	}
	if err = tx.QueryRow(ctx, `SELECT count(*) FROM officer_assignments WHERE target_type='district_collector'`).Scan(&count); err != nil || count < 38 {
		t.Fatalf("collector mappings: %d, %v", count, err)
	}
	for _, check := range []struct {
		query string
		want  int
	}{
		{`SELECT count(*) FROM police_station_source_links`, 1315},
		{`SELECT count(*) FROM hospital_source_links`, 2621},
		{`SELECT count(*) FROM water_assets WHERE source='tngis' AND source_ref LIKE 'reservoir:%'`, 90},
		{`SELECT count(*) FROM road_assets WHERE source='tngis' AND source_ref LIKE 'division:%'`, 45},
		{`SELECT count(*) FROM power_substations WHERE source='tngis'`, 1872},
	} {
		if err = tx.QueryRow(ctx, check.query).Scan(&count); err != nil || count != check.want {
			t.Fatalf("spatial count %q: %d, want %d (%v)", check.query, count, check.want, err)
		}
	}
	if err = tx.QueryRow(ctx, `SELECT name FROM district_collectors WHERE district='Theni'`).Scan(&name); err != nil || !strings.Contains(name, "Sivakrishnamurthy") {
		t.Fatalf("stale Theni collector: %s %v", name, err)
	}
	if err = tx.QueryRow(ctx, `SELECT count(*) FROM achievements WHERE source_url IN ('https://cms.tn.gov.in/cms_migrated/document/press_release/pr091026_e_816.pdf','https://cms.tn.gov.in/cms_migrated/document/press_release/pr091026_e_819.pdf')`).Scan(&count); err != nil || count != 2 {
		t.Fatalf("sourced achievements: %d, %v", count, err)
	}
	// Reapplying the data inside a transaction must not duplicate delivery events.
	if err = applyReviewedReferenceSnapshot(ctx, tx, snapshot); err != nil {
		t.Fatal(err)
	}
	if err = tx.QueryRow(ctx, `SELECT count(*) FROM achievements WHERE source_url='https://cms.tn.gov.in/cms_migrated/document/press_release/pr091026_e_819.pdf'`).Scan(&count); err != nil || count != 1 {
		t.Fatalf("duplicate achievement: %d, %v", count, err)
	}
}

func TestReviewedSpatialPreservesIDsAndOperationalFields(t *testing.T) {
	pool := testPool(t)
	ctx := context.Background()
	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback(ctx)
	var hospitalID, stationID int
	err = tx.QueryRow(ctx, `INSERT INTO hospitals(name,hospital_type,district_id,district_name,beds_total,beds_available,phone,staff) VALUES('Reference Preservation PHC','PHC',(SELECT id FROM districts WHERE name='Chennai'),'Chennai',17,4,'044-test','[{"name":"Preserved staff"}]') RETURNING id`).Scan(&hospitalID)
	if err != nil {
		t.Fatal(err)
	}
	err = tx.QueryRow(ctx, `INSERT INTO police_stations(source_key,name,source,phone,latitude,longitude,geom) VALUES('osm:reference-preserve','Reference Preservation Police Station','osm','044-preserve',13.1,80.1,ST_SetSRID(ST_MakePoint(80.1,13.1),4326)) RETURNING id`).Scan(&stationID)
	if err != nil {
		t.Fatal(err)
	}
	spatial, err := loadReferenceSpatialSnapshot()
	if err != nil {
		t.Fatal(err)
	}
	spatial.Substations = nil
	spatial.Reservoirs = nil
	spatial.Divisions = nil
	spatial.Stations = spatial.Stations[:1]
	spatial.Stations[0].SourceKey = "tngis:reference-preserve"
	spatial.Stations[0].Name = "Reference Preservation"
	spatial.Stations[0].Latitude = 13.1
	spatial.Stations[0].Longitude = 80.1
	lat, lon := 13.1, 80.1
	spatial.Hospitals = []ImportedHospital{{ExternalRef: "tngis:health:reference-preserve", Name: "Reference Preservation PHC", HospitalType: "PHC", DistrictName: "Chennai", Latitude: &lat, Longitude: &lon, Source: "TNGIS all_health_facilities"}}
	for range 2 {
		if err = applyReviewedSpatialSnapshot(ctx, tx, spatial); err != nil {
			t.Fatal(err)
		}
	}
	var id, beds, available int
	var phone, staff string
	err = tx.QueryRow(ctx, `SELECT h.id,h.beds_total,h.beds_available,h.phone,h.staff::text FROM hospital_source_links l JOIN hospitals h ON h.id=l.hospital_id WHERE l.source_key='tngis:health:reference-preserve'`).Scan(&id, &beds, &available, &phone, &staff)
	if err != nil || id != hospitalID || beds != 17 || available != 4 || phone != "044-test" || !strings.Contains(staff, "Preserved staff") {
		t.Fatalf("hospital identity/operations overwritten: %d %d %d %s %s %v", id, beds, available, phone, staff, err)
	}
	err = tx.QueryRow(ctx, `SELECT p.id,p.phone FROM police_station_source_links l JOIN police_stations p ON p.id=l.station_id WHERE l.source_key='tngis:reference-preserve'`).Scan(&id, &phone)
	if err != nil || id != stationID || phone != "044-preserve" {
		t.Fatalf("station identity/contact lost: %d %s %v", id, phone, err)
	}
}

func TestReferenceRefreshCabinetPreservesLaterEdit(t *testing.T) {
	pool := testPool(t)
	ctx := context.Background()
	s := NewGovernmentStore(pool)
	if _, err := s.EnsureOfficials(ctx, deptdata.Ministers()); err != nil {
		t.Fatal(err)
	}
	var before string
	if err := pool.QueryRow(ctx, `SELECT ministry FROM government_officials WHERE name='P. Viswanathan'`).Scan(&before); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_, _ = pool.Exec(ctx, `UPDATE government_officials SET ministry=$1 WHERE name='P. Viswanathan'`, before)
	})
	if _, err := pool.Exec(ctx, `UPDATE government_officials SET ministry='Later verified portfolio' WHERE name='P. Viswanathan'`); err != nil {
		t.Fatal(err)
	}
	if n, err := s.EnsureOfficials(ctx, deptdata.Ministers()); err != nil || n != 0 {
		t.Fatalf("cabinet reapplied: %d %v", n, err)
	}
	var after string
	if err := pool.QueryRow(ctx, `SELECT ministry FROM government_officials WHERE name='P. Viswanathan'`).Scan(&after); err != nil || after != "Later verified portfolio" {
		t.Fatalf("cabinet edit lost: %s %v", after, err)
	}
}

func TestReferenceRefreshCurrentAssemblyExcludesLegacyRecord(t *testing.T) {
	s := NewConstituencyStore(testPool(t))
	ctx := context.Background()
	seats, err := s.ListAll(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(seats) != 234 {
		t.Fatalf("current seat count: %d", len(seats))
	}
	for _, seat := range seats {
		if seat.Number < 1 || seat.Number > 234 {
			t.Fatalf("legacy seat is current: %+v", seat)
		}
	}
	erode, err := s.ListByDistrictSlug(ctx, "erode")
	if err != nil {
		t.Fatal(err)
	}
	for _, seat := range erode.Assembly {
		if seat.Number == 235 {
			t.Fatal("legacy Kodumudi appears in district representatives")
		}
	}
}

func TestReferenceRefreshDoesNotUndoLaterEdits(t *testing.T) {
	pool := testPool(t)
	ctx := context.Background()
	if _, err := ApplyReviewedReferenceRefresh(ctx, pool); err != nil {
		t.Fatal(err)
	}
	var before string
	if err := pool.QueryRow(ctx, `SELECT current_posting FROM ais_officers WHERE name='DHEERAJ KUMAR' AND service='IAS'`).Scan(&before); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_, _ = pool.Exec(ctx, `UPDATE ais_officers SET current_posting=$1 WHERE name='DHEERAJ KUMAR' AND service='IAS'`, before)
	})
	if _, err := pool.Exec(ctx, `UPDATE ais_officers SET current_posting='Later verified posting' WHERE name='DHEERAJ KUMAR' AND service='IAS'`); err != nil {
		t.Fatal(err)
	}
	if _, err := NewAISOfficerStore(pool).SeedBaselineOfficers(ctx, hrmdata.IASOfficers()); err != nil {
		t.Fatal(err)
	}
	applied, err := ApplyReviewedReferenceRefresh(ctx, pool)
	if err != nil || applied {
		t.Fatalf("snapshot unexpectedly reapplied: %v %v", applied, err)
	}
	var after string
	if err = pool.QueryRow(ctx, `SELECT current_posting FROM ais_officers WHERE name='DHEERAJ KUMAR' AND service='IAS'`).Scan(&after); err != nil || after != "Later verified posting" {
		t.Fatalf("new posting overwritten: %s %v", after, err)
	}
}

func TestOfficialMLARosterPhotosAndVacancies(t *testing.T) {
	pool := testPool(t)
	ctx := context.Background()
	type seat struct {
		name, party, source string
		photo               *string
	}
	save := func(ac int) seat {
		var v seat
		if err := pool.QueryRow(ctx, `SELECT COALESCE(mla_name,''),COALESCE(mla_party,''),COALESCE(mla_source,''),mla_photo_url FROM assembly_constituencies WHERE ac_number=$1`, ac).Scan(&v.name, &v.party, &v.source, &v.photo); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() {
			_, _ = pool.Exec(ctx, `UPDATE assembly_constituencies SET mla_name=NULLIF($2,''),mla_party=NULLIF($3,''),mla_source=$4,mla_photo_url=$5 WHERE ac_number=$1`, ac, v.name, v.party, v.source, v.photo)
		})
		return v
	}
	read := func(ac int) seat {
		var v seat
		if err := pool.QueryRow(ctx, `SELECT COALESCE(mla_name,''),COALESCE(mla_party,''),COALESCE(mla_source,''),mla_photo_url FROM assembly_constituencies WHERE ac_number=$1`, ac).Scan(&v.name, &v.party, &v.source, &v.photo); err != nil {
			t.Fatal(err)
		}
		return v
	}
	set := func(ac int, name, party string, photo any) {
		if _, err := pool.Exec(ctx, `UPDATE assembly_constituencies SET mla_name=$2,mla_party=$3,mla_photo_url=$4 WHERE ac_number=$1`, ac, name, party, photo); err != nil {
			t.Fatal(err)
		}
	}
	reconcile := func() {
		if _, err := NewConstituencyStore(pool).ReconcileOfficialMLAs(ctx); err != nil {
			t.Fatal(err)
		}
	}
	save(35)
	save(179)
	save(226)

	// Official photo for the reviewed member, whatever their party; name
	// formatting (initials, case) does not matter.
	set(35, "K. Maragatham Kumaravel", "TVK", nil)
	set(226, "M.ABDUL WAHAB", "DMK", nil)
	reconcile()
	if p := read(35).photo; p == nil || *p != "/mla-photos/35.jpg" {
		t.Fatalf("by-election winner missing official photo: %v", p)
	}
	if p := read(226).photo; p == nil || *p != "/mla-photos/226.jpg" {
		t.Fatalf("opposition MLA missing official photo: %v", p)
	}

	// A different member on record never shows the reviewed member's photo.
	set(35, "Someone Else", "DMK", "/mla-photos/35.jpg")
	reconcile()
	if v := read(35); v.photo != nil || v.name != "Someone Else" {
		t.Fatalf("photo kept for a different member or name changed: %+v", v)
	}

	// The resigned member is replaced by Vacant; a later winner is untouched.
	set(179, "VIJAYABASKAR. C", "AIADMK", "/mla-photos/179.jpg")
	reconcile()
	if v := read(179); v.name != "Vacant" || v.party != "" || v.photo != nil || !strings.Contains(v.source, "assembly.tn.gov.in") {
		t.Fatalf("resigned seat not marked vacant: %+v", v)
	}
	set(179, "New Winner", "DMK", nil)
	reconcile()
	if v := read(179); v.name != "New Winner" || v.party != "DMK" {
		t.Fatalf("vacancy overwrote a later winner: %+v", v)
	}
}

func TestOfficialMLAPhotoFilesExist(t *testing.T) {
	for ac := range constituencydata.OfficialMLAPhotos() {
		if _, err := os.Stat(filepath.Join("..", "..", "..", "public", "mla-photos", fmt.Sprintf("%d.jpg", ac))); err != nil {
			t.Errorf("AC %d: %v", ac, err)
		}
	}
	for _, v := range constituencydata.OfficialVacancies() {
		if _, ok := constituencydata.OfficialMLAPhotos()[v.AC]; ok {
			t.Errorf("AC %d is both vacant and has a photo", v.AC)
		}
	}
}

func TestReferenceRefreshRecognizesOnlyKnownIASAliases(t *testing.T) {
	// The old illustrative seed assigned Kakarla Usha the wrong batch. Retain
	// that record, but target the official baseline identity for current evidence.
	knownSeed := referenceIASIdentityIDs(referenceOfficerKey("Kakarla Usha"), []referenceIASIdentity{{ID: 1, Name: "KAKARLA USHA", BatchYear: 1994}, {ID: 2, Name: "Kakarla Usha", BatchYear: 1997, SortOrder: 109}})
	if len(knownSeed) != 1 || knownSeed[0] != 1 {
		t.Fatalf("known legacy seed blocked canonical evidence: %v", knownSeed)
	}

	key := referenceOfficerKey("M. Vallalar")
	cases := []struct {
		name    string
		matches []referenceIASIdentity
		want    int
	}{
		{"generated alias", []referenceIASIdentity{{ID: 1, Name: "M VALLALAR", BatchYear: 2003}, {ID: 2, Name: "M. Vallalar", SortOrder: 900}}, 1},
		{"conflicting batch", []referenceIASIdentity{{ID: 1, Name: "M VALLALAR", BatchYear: 2003}, {ID: 2, Name: "M. Vallalar", BatchYear: 2016, SortOrder: 900}}, 0},
		{"unrecognised alias", []referenceIASIdentity{{ID: 1, Name: "M VALLALAR", BatchYear: 2003}, {ID: 2, Name: "M. Vallalar", SortOrder: 12}}, 0},
		{"no canonical identity", []referenceIASIdentity{{ID: 1, Name: "Vallalar M", BatchYear: 2003}, {ID: 2, Name: "M. Vallalar", SortOrder: 900}}, 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ids := referenceIASIdentityIDs(key, tc.matches)
			if tc.want == 0 && len(ids) != len(tc.matches) {
				t.Fatal("ambiguous identities were collapsed")
			}
			if tc.want != 0 && (len(ids) != 1 || ids[0] != tc.want) {
				t.Fatalf("wrong canonical identity: %v", ids)
			}
		})
	}
}
