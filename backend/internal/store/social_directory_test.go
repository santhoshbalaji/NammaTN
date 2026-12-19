package store

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"nammatn/backend/internal/deptdata"
)

func directoryFixture(t *testing.T) *SocialStore {
	t.Helper()
	s := socialFixture(t)
	_, err := s.pool.Exec(context.Background(), `ALTER TABLE local_bodies ADD COLUMN IF NOT EXISTS name text NOT NULL DEFAULT 'Fixture municipality'; ALTER TABLE local_bodies ADD COLUMN IF NOT EXISTS kind text NOT NULL DEFAULT 'municipality'`)
	if err != nil {
		t.Fatal(err)
	}
	return s
}
func directoryAgency() SocialAgencySave {
	return SocialAgencySave{SocialAgency: SocialAgency{Name: "Fixture water authority", Kind: "utility", GovernmentLevel: "state", OfficialWebsite: "https://agency.gov.test/", DepartmentSlugs: []string{"municipal", "health"}, Scope: "district", DistrictID: 1, Handle: "FixtureWater", VerificationStatus: "verified", SourceURLs: []string{"https://agency.gov.test/accounts"}, EvidenceNote: "The official agency account list links this exact handle.", Active: true}, VerifyNow: true}
}
func TestSocialDirectoryEditingAndHistory(t *testing.T) {
	s := directoryFixture(t)
	ctx := context.Background()
	in := directoryAgency()
	in.VerifyNow = false
	if _, err := s.SaveAgency(ctx, in, socialAdminID); err == nil {
		t.Fatal("verification accepted without confirmation")
	}
	in.VerifyNow = true
	a, err := s.SaveAgency(ctx, in, socialAdminID)
	if err != nil {
		t.Fatal(err)
	}
	if a.ID == 0 || a.Revision != 1 || !a.MappingReady || a.VerifiedAt == nil {
		t.Fatalf("incomplete saved agency: %+v", a)
	}
	handles, err := s.Handles(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(handles) != 2 {
		t.Fatalf("got %d mappings", len(handles))
	}
	for _, h := range handles {
		if !h.Active || h.DistrictID != 1 {
			t.Fatalf("unsafe mapping: %+v", h)
		}
	}
	old := a
	in = SocialAgencySave{SocialAgency: a}
	in.Notes = "Reviewed the jurisdiction"
	saved, err := s.SaveAgency(ctx, in, socialAdminID)
	if err != nil {
		t.Fatal(err)
	}
	if !saved.VerifiedAt.Equal(*a.VerifiedAt) {
		t.Fatal("ordinary edit falsely refreshed verification")
	}
	if _, err = s.SaveAgency(ctx, SocialAgencySave{SocialAgency: old}, socialAdminID); !errors.Is(err, ErrSocialConflict) {
		t.Fatalf("lost-update protection: %v", err)
	}
	in = SocialAgencySave{SocialAgency: saved}
	in.Handle = "FixtureWaterNew"
	if _, err = s.SaveAgency(ctx, in, socialAdminID); err == nil {
		t.Fatal("changed handle without re-verification")
	}
	in.VerifyNow = true
	saved, err = s.SaveAgency(ctx, in, socialAdminID)
	if err != nil {
		t.Fatal(err)
	}
	handles, _ = s.Handles(ctx)
	active := 0
	for _, h := range handles {
		if h.Active {
			active++
			if h.Handle != "FixtureWaterNew" {
				t.Fatal("old handle stayed active")
			}
		}
	}
	if active != 2 {
		t.Fatalf("active mappings: %d", active)
	}
	saved.Active = false
	saved.MentionsAllowed = true
	saved, err = s.SaveAgency(ctx, SocialAgencySave{SocialAgency: saved}, socialAdminID)
	if err != nil {
		t.Fatal(err)
	}
	if saved.MentionsAllowed {
		t.Fatal("archive retained mention permission")
	}
	handles, _ = s.Handles(ctx)
	for _, h := range handles {
		if h.Active {
			t.Fatal("archive did not disable mappings")
		}
	}
	hist, err := s.AgencyHistory(ctx, saved.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(hist) != 4 || hist[0].Action != "archived" || hist[0].Snapshot.Active {
		t.Fatalf("history incorrect: %+v", hist)
	}
}

func TestSocialDirectoryMappingValidation(t *testing.T) {
	s := directoryFixture(t)
	ctx := context.Background()
	in := directoryAgency()
	in.Scope = "local_body"
	in.LocalBodyID = 20
	if _, err := s.SaveAgency(ctx, in, socialAdminID); err == nil {
		t.Fatal("cross-district local body accepted")
	}
	in = directoryAgency()
	in.DepartmentSlugs = []string{"not-a-department"}
	if _, err := s.SaveAgency(ctx, in, socialAdminID); err == nil {
		t.Fatal("unknown department accepted")
	}
	in = directoryAgency()
	in.VerificationStatus = "candidate"
	in.MentionsAllowed = true
	candidate, err := s.SaveAgency(ctx, in, socialAdminID)
	if err != nil {
		t.Fatal(err)
	}
	if candidate.VerifiedAt != nil || candidate.MentionsAllowed {
		t.Fatal("candidate was marked verified")
	}
	hs, _ := s.Handles(ctx)
	if len(hs) != 0 {
		t.Fatal("candidate reached publishing directory")
	}
	in = directoryAgency()
	in.Scope = "local_body"
	in.LocalBodyID = 0
	in.DistrictID = 0
	in.LocalBodyName = "Unmatched town"
	unscoped, err := s.SaveAgency(ctx, in, socialAdminID)
	if err != nil {
		t.Fatal(err)
	}
	if unscoped.MappingReady {
		t.Fatal("unknown city became statewide")
	}
	hs, _ = s.Handles(ctx)
	if len(hs) != 0 {
		t.Fatal("incomplete local mapping reached publishing directory")
	}
}

func TestSocialDirectoryMappingCollisionRollsBack(t *testing.T) {
	s := directoryFixture(t)
	ctx := context.Background()
	in := directoryAgency()
	// A profile URL is not the attribution source passed to the publisher.
	in.SourceURLs = append([]string{"https://www.x.com/FixtureWater"}, in.SourceURLs...)
	first, err := s.SaveAgency(ctx, in, socialAdminID)
	if err != nil {
		t.Fatal(err)
	}
	in = directoryAgency()
	in.Handle = "FixtureOther"
	second, err := s.SaveAgency(ctx, in, socialAdminID)
	if err != nil {
		t.Fatal(err)
	}
	second.Handle = first.Handle
	if _, err = s.SaveAgency(ctx, SocialAgencySave{SocialAgency: second, VerifyNow: true}, socialAdminID); err == nil {
		t.Fatal("duplicate agency took ownership of another mapping")
	}
	hs, err := s.Handles(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(hs) != 4 {
		t.Fatalf("collision changed mappings: %d", len(hs))
	}
	for _, h := range hs {
		if !h.Active || h.SourceURL != "https://agency.gov.test/accounts" {
			t.Fatalf("failed edit disabled a prior mapping or used a profile as evidence: %+v", h)
		}
	}
	history, err := s.AgencyHistory(ctx, second.ID)
	if err != nil || len(history) != 1 {
		t.Fatalf("failed edit changed history: %v, %+v", err, history)
	}
}

func TestSocialDirectoryChangesUpdateIssueRecipients(t *testing.T) {
	for _, change := range []string{"handle", "scope", "archive", "verification"} {
		t.Run(change, func(t *testing.T) {
			s := directoryFixture(t)
			ctx := context.Background()
			in := directoryAgency()
			in.DepartmentSlugs = []string{"municipal"}
			a, err := s.SaveAgency(ctx, in, socialAdminID)
			if err != nil {
				t.Fatal(err)
			}
			id := socialIssue(t, s, "streetlights", true)
			tr, err := s.Tracker(ctx, id, socialReporter, false, "en")
			if err != nil || tr.Draft == nil || !strings.Contains(tr.Draft.Text, "@FixtureWater") {
				t.Fatalf("verified agency not suggested: %v %+v", err, tr.Draft)
			}
			switch change {
			case "handle":
				a.Handle = "FixtureUpdated"
			case "scope":
				a.DistrictID = 2
			case "archive":
				a.Active = false
			case "verification":
				a.VerificationStatus = "candidate"
			}
			if _, err = s.SaveAgency(ctx, SocialAgencySave{SocialAgency: a, VerifyNow: change == "handle"}, socialAdminID); err != nil {
				t.Fatal(err)
			}
			tr, err = s.Tracker(ctx, id, socialReporter, false, "en")
			if err != nil || strings.Contains(tr.Draft.Text, "@FixtureWater") {
				t.Fatalf("superseded mapping still suggested: %v %q", err, tr.Draft.Text)
			}
			if change == "handle" && !strings.Contains(tr.Draft.Text, "@FixtureUpdated") {
				t.Fatalf("updated handle not suggested: %q", tr.Draft.Text)
			}
		})
	}
}

func TestSocialDirectorySeedIntegrity(t *testing.T) {
	var seed SocialDirectory
	if err := json.Unmarshal(socialDirectorySeed, &seed); err != nil {
		t.Fatal(err)
	}
	if len(seed.Agencies) < 200 {
		t.Fatalf("research coverage unexpectedly missing: %d", len(seed.Agencies))
	}
	keys := map[string]bool{}
	verified := 0
	depts := map[string]bool{}
	for _, d := range deptdata.All() {
		depts[d.Slug] = true
	}
	for _, a := range seed.Agencies {
		if a.SeedKey == "" || keys[a.SeedKey] {
			t.Fatalf("missing/duplicate key %q", a.SeedKey)
		}
		keys[a.SeedKey] = true
		if err := validateSocialAgency(&a); err != nil {
			t.Fatalf("%s: %v", a.SeedKey, err)
		}
		for _, d := range a.DepartmentSlugs {
			if !depts[d] {
				t.Fatalf("%s: unknown department %s", a.SeedKey, d)
			}
		}
		if a.MentionsAllowed {
			t.Fatalf("seed enables unsolicited mentions: %s", a.SeedKey)
		}
		if a.VerificationStatus == "verified" {
			verified++
			if a.VerifiedAt == nil || len(a.SourceURLs) == 0 || a.EvidenceNote == "" {
				t.Fatalf("missing evidence %s", a.SeedKey)
			}
		}
		if (a.Kind == "municipal_corporation" || a.Kind == "municipality") && strings.EqualFold(a.Handle, "CMAChennai") {
			t.Fatal("statewide shared footer attributed to a municipality")
		}
	}
	if verified < 30 {
		t.Fatalf("verified evidence unexpectedly missing: %d", verified)
	}
}

func TestSocialDirectorySeedPreservesAdminChanges(t *testing.T) {
	s := directoryFixture(t)
	ctx := context.Background()
	for _, d := range deptdata.All() {
		if _, err := s.pool.Exec(ctx, `INSERT INTO departments(slug,name) VALUES($1,$2) ON CONFLICT DO NOTHING`, d.Slug, d.Name); err != nil {
			t.Fatal(err)
		}
	}
	count, err := s.SeedSocialDirectory(ctx)
	if err != nil {
		t.Fatal(err)
	}
	var expected SocialDirectory
	if err := json.Unmarshal(socialDirectorySeed, &expected); err != nil {
		t.Fatal(err)
	}
	if count != len(expected.Agencies) {
		t.Fatalf("incomplete seed import: got %d, want %d", count, len(expected.Agencies))
	}
	d, err := s.Directory(ctx)
	if err != nil {
		t.Fatal(err)
	}
	var unsafeMappings int
	if err := s.pool.QueryRow(ctx, `SELECT count(*) FROM social_x_handles h LEFT JOIN social_x_agencies a ON a.id=h.agency_id WHERE a.id IS NULL OR a.data->>'verificationStatus'<>'verified' OR h.mentions_allowed`).Scan(&unsafeMappings); err != nil {
		t.Fatal(err)
	}
	if unsafeMappings != 0 {
		t.Fatalf("research leads or unsolicited mentions reached the publishing directory: %d", unsafeMappings)
	}
	a := d.Agencies[0]
	a.Notes = "Administrator's retained correction"
	a.Active = false
	if _, err = s.SaveAgency(ctx, SocialAgencySave{SocialAgency: a}, socialAdminID); err != nil {
		t.Fatal(err)
	}
	count, err = s.SeedSocialDirectory(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatal("restart duplicated seeds")
	}
	if err = s.EnsureSchema(ctx); err != nil {
		t.Fatal(err)
	}
	d, _ = s.Directory(ctx)
	for _, r := range d.Agencies {
		if r.ID == a.ID && (r.Notes != a.Notes || r.Active) {
			t.Fatal("seed overwrote administrator change")
		}
	}
	// Simulate an earlier research snapshot and a deleted administrator account.
	// Only the untouched seed may refresh; an archive remains authoritative.
	untouched := d.Agencies[1]
	if _, err = s.pool.Exec(ctx, `UPDATE social_x_agencies SET seed_hash='previous-research',data=jsonb_set(data,'{notes}','"Old research note"') WHERE id=$1;`, untouched.ID); err != nil {
		t.Fatal(err)
	}
	if _, err = s.pool.Exec(ctx, `UPDATE social_x_agencies SET updated_by=NULL,seed_hash='previous-research' WHERE id=$1`, a.ID); err != nil {
		t.Fatal(err)
	}
	count, err = s.SeedSocialDirectory(ctx)
	if err != nil || count != 1 {
		t.Fatalf("research refresh count=%d: %v", count, err)
	}
	d, _ = s.Directory(ctx)
	for _, r := range d.Agencies {
		if r.ID == a.ID && (r.Notes != a.Notes || r.Active) {
			t.Fatal("research overwrote an edit after editor account removal")
		}
		if r.ID == untouched.ID && (r.Revision != untouched.Revision+1 || r.Notes == "Old research note") {
			t.Fatal("untouched research was not refreshed")
		}
	}
	history, err := s.AgencyHistory(ctx, untouched.ID)
	if err != nil || len(history) != 2 || history[0].Action != "research refreshed" {
		t.Fatal("research refresh did not preserve revision history")
	}
}

func TestSocialDirectoryPoliceAndDVACCoverage(t *testing.T) {
	var seed SocialDirectory
	if err := json.Unmarshal(socialDirectorySeed, &seed); err != nil {
		t.Fatal(err)
	}
	districts := map[string]bool{}
	districtPolice := map[string]SocialAgency{}
	dvacDistricts := map[string]bool{}
	byKey := map[string]SocialAgency{}
	var cities []SocialAgency
	dvacUnits := 0
	for _, a := range seed.Agencies {
		byKey[a.SeedKey] = a
		if a.Kind == "district" {
			districts[a.DistrictName] = true
		}
		if strings.HasPrefix(a.SeedKey, "tn-police-district-") || a.SeedKey == "tn-police-city-chennai" {
			if a.Kind != "police" || a.Scope != "district" || a.DistrictName == "" || len(a.DepartmentSlugs) != 1 || a.DepartmentSlugs[0] != "home" {
				t.Fatalf("incorrect police routing: %+v", a)
			}
			if _, exists := districtPolice[a.DistrictName]; exists {
				t.Fatalf("duplicate district police coverage: %s", a.DistrictName)
			}
			districtPolice[a.DistrictName] = a
			if strings.EqualFold(a.Handle, "tnpoliceoffl") {
				t.Fatalf("statewide police handle substituted for %s", a.Name)
			}
		}
		if strings.HasPrefix(a.SeedKey, "tn-police-city-") {
			cities = append(cities, a)
		}
		if strings.HasPrefix(a.SeedKey, "tn-dvac-") {
			dvacUnits++
			dvacDistricts[a.DistrictName] = true
			if a.Scope != "district" || a.Handle != "" || a.VerificationStatus != "unresolved" || a.MentionsAllowed {
				t.Fatalf("unsubstantiated DVAC unit mapping: %+v", a)
			}
		}
	}
	if len(districts) != 38 || len(districtPolice) != 38 || len(dvacDistricts) != 38 || len(cities) != 9 || dvacUnits != 44 {
		t.Fatalf("incomplete coverage: districts=%d police=%d DVAC districts=%d cities=%d DVAC units=%d", len(districts), len(districtPolice), len(dvacDistricts), len(cities), dvacUnits)
	}
	for district := range districts {
		if _, ok := districtPolice[district]; !ok || !dvacDistricts[district] {
			t.Fatalf("missing police/DVAC coverage for %s", district)
		}
	}
	for _, city := range cities {
		if city.Scope != "district" || !districts[city.DistrictName] {
			t.Fatalf("city broadened to statewide routing: %s", city.Name)
		}
		district := districtPolice[city.DistrictName]
		if city.SeedKey != district.SeedKey && city.Handle != "" && strings.EqualFold(city.Handle, district.Handle) {
			t.Fatalf("city and district accounts conflated: %s", city.DistrictName)
		}
	}
	dvac := byKey["tn-agency-dvac"]
	if dvac.Name == "" || dvac.Handle != "" || dvac.VerificationStatus != "unresolved" {
		t.Fatal("DVAC headquarters missing or assigned an unsupported handle")
	}
	// The @chennaipolice / @chennaipolice_ spelling conflict was settled on
	// 2026-11-04: @chennaipolice is suspended; @chennaipolice_ carries X's
	// Government badge and is tagged by @tnpoliceoffl.
	chennai := byKey["tn-police-city-chennai"]
	if chennai.Handle != "chennaipolice_" || chennai.VerificationStatus != "verified" || !strings.Contains(chennai.Notes, "Attribution conflict") {
		t.Fatal("Chennai police attribution history or resolution lost")
	}
}
