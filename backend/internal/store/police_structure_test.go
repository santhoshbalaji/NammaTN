package store

import (
	"context"
	"testing"
	"time"

	"nammatn/backend/internal/policedata"
)

type headCand struct {
	desig string
	order int
	name  string
}

func pickNames(kind, headRank string, cs []headCand) []string {
	var out []string
	for _, c := range headCandidates(kind, headRank, cs, func(c headCand) (string, int) { return c.desig, c.order }) {
		out = append(out, c.name)
	}
	return out
}

// A police district's head is only the canonical SP post — never a stray IGP row.
func TestHeadCandidatesDistrict(t *testing.T) {
	cs := []headCand{{"INSPECTOR GENERAL OF POLICE", 3, "stray"}, {"SUPERINTENDENT OF POLICE", 7, "sp"}, {"ADDITIONAL SUPERINTENDENT OF POLICE", 8, "addl"}}
	if got := pickNames("district", "SP", cs); len(got) != 1 || got[0] != "sp" {
		t.Errorf("district → %v", got)
	}
	if got := pickNames("district", "SP", cs[:1]); len(got) != 0 {
		t.Errorf("district without an SP → %v", got)
	}
}

// Commissionerates: the CP post, else the most senior officer in the head-rank band.
func TestHeadCandidatesCommissionerate(t *testing.T) {
	if got := pickNames("commissionerate", "IGP/DIG", []headCand{{"INSPECTOR GENERAL OF POLICE", 3, "igp"}, {"DEPUTY INSPECTOR GENERAL OF POLICE", 4, "dig"}}); len(got) != 1 || got[0] != "igp" {
		t.Errorf("IGP/DIG city → %v", got)
	}
	if got := pickNames("commissionerate", "ADGP", []headCand{{"INSPECTOR GENERAL OF POLICE", 3, "a"}, {"INSPECTOR GENERAL OF POLICE", 3, "b"}}); len(got) != 0 {
		t.Errorf("ADGP-cadre city with only IGPs → %v", got)
	}
	if got := pickNames("commissionerate", "ADGP", []headCand{{"COMMISSIONER OF POLICE", 5, "cp"}, {"ADDITIONAL COMMISSIONER OF POLICE", 6, "acp"}}); len(got) != 1 || got[0] != "cp" {
		t.Errorf("canonical CP → %v", got)
	}
	// Two at the top rank: both returned, so the caller treats the head as unknown.
	if got := pickNames("wing", "IGP", []headCand{{"INSPECTOR GENERAL OF POLICE", 3, "a"}, {"INSPECTOR GENERAL OF POLICE", 3, "b"}}); len(got) != 2 {
		t.Errorf("ambiguous wing → %v", got)
	}
}

// LoadStructure is idempotent and the mapping only links offices/stations to
// territorial or wing nodes. Needs TEST_DATABASE_URL (a booted schema).
func TestLoadStructureAndMapping(t *testing.T) {
	pool := testPool(t)
	ctx := context.Background()
	s := NewPoliceStore(pool)
	if err := s.EnsureSchema(ctx); err != nil {
		t.Fatal(err)
	}
	if err := s.EnsureStructureSchema(ctx); err != nil {
		t.Fatal(err)
	}
	n1, err := s.LoadStructure(ctx)
	if err != nil {
		t.Fatal(err)
	}
	var id1 int
	if err := pool.QueryRow(ctx, `SELECT id FROM police_org_units WHERE slug = 'district-madurai'`).Scan(&id1); err != nil {
		t.Fatal(err)
	}
	n2, err := s.LoadStructure(ctx)
	if err != nil || n1 != n2 {
		t.Fatalf("reload: %d vs %d, %v", n1, n2, err)
	}
	var id2 int
	_ = pool.QueryRow(ctx, `SELECT id FROM police_org_units WHERE slug = 'district-madurai'`).Scan(&id2)
	if id1 != id2 {
		t.Errorf("node id changed on reload: %d → %d", id1, id2)
	}
	var zones, ranges, districts, cps, orphanRanges int
	if err := pool.QueryRow(ctx, `
		SELECT count(*) FILTER (WHERE kind = 'zone'), count(*) FILTER (WHERE kind = 'range'),
		       count(*) FILTER (WHERE kind = 'district'), count(*) FILTER (WHERE kind = 'commissionerate'),
		       (SELECT count(*) FROM police_org_units d JOIN police_org_units r ON r.id = d.parent_id
		         WHERE d.kind = 'district' AND r.kind <> 'range')
		FROM police_org_units`).Scan(&zones, &ranges, &districts, &cps, &orphanRanges); err != nil {
		t.Fatal(err)
	}
	if zones != 4 || ranges != 11 || districts != 37 || cps != 9 || orphanRanges != 0 {
		t.Errorf("zones %d ranges %d districts %d cps %d districts-outside-ranges %d", zones, ranges, districts, cps, orphanRanges)
	}
	var strength int
	_ = pool.QueryRow(ctx, `SELECT sum(sanctioned) FROM police_strength WHERE note_year = '2026-27'`).Scan(&strength)
	if strength != 134667 {
		t.Errorf("strength %d", strength)
	}

	res, err := s.ApplyStructureMapping(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if res.StationsMapped > res.StationsTotal || res.OfficesMapped > res.OfficesTotal {
		t.Errorf("impossible counts %+v", res)
	}
	var badStations int
	_ = pool.QueryRow(ctx, `
		SELECT count(*) FROM police_stations ps JOIN police_org_units o ON o.id = ps.org_unit_id
		WHERE o.kind NOT IN ('district','commissionerate','railway_district')`).Scan(&badStations)
	if badStations != 0 {
		t.Errorf("%d stations mapped to non-territorial nodes", badStations)
	}
	units, err := s.ListOrgUnits(ctx)
	if err != nil {
		t.Fatal(err)
	}
	total := 0
	for _, u := range units {
		if u.Slug == "tn-police" {
			total = u.StationCount
		}
	}
	if total != res.StationsMapped {
		t.Errorf("root aggregates %d stations, mapped %d", total, res.StationsMapped)
	}
	d, err := s.OrgUnitBySlug(ctx, "district-madurai")
	if err != nil || d == nil || len(d.Chain) != 3 || d.Chain[1].Slug != "zone-south" {
		t.Fatalf("district-madurai detail: %+v, %v", d, err)
	}
	if none, err := s.OrgUnitBySlug(ctx, "no-such-node"); err != nil || none != nil {
		t.Errorf("unknown slug: %+v, %v", none, err)
	}
}

func TestPreferHead(t *testing.T) {
	day := func(s string) time.Time { d, _ := time.Parse("2006-01-02", s); return d }
	curated := curatedHead(&policedata.OrgHolder{
		Name: "Dr. Mahesh Kumar Aggarwal", Title: "Director General of Police, Head of Police Force, Tamil Nadu",
		SourceURL: "https://www.police.tn.gov.in/digigov/infoServices/getDGPDtls", SourceLabel: "police.tn.gov.in",
		AsOf: "2026-10-12", Seen: "2026-11-17",
	}, "DGP")
	if curated == nil || !curated.Curated || curated.UnitID != 0 || curated.RankAbbr != "DGP" {
		t.Fatalf("curated head: %+v", curated)
	}
	if got := preferHead(nil, curated); got != curated {
		t.Errorf("no portal head → curated, got %+v", got)
	}
	same := &OrgHead{Name: "MAHESH KUMAR AGGARWAL IPS", UnitID: 9, AsOf: day("2026-11-17")}
	if got := preferHead(same, curated); got != same {
		t.Errorf("same person → portal row (office link), got %+v", got)
	}
	older := &OrgHead{Name: "Someone Else", UnitID: 9, AsOf: day("2026-09-01")}
	if got := preferHead(older, curated); got != curated {
		t.Errorf("older portal record must not override a newer official one, got %+v", got)
	}
	newer := &OrgHead{Name: "Someone Else", UnitID: 9, AsOf: day("2026-11-17")}
	if got := preferHead(newer, curated); got != newer {
		t.Errorf("newer portal record wins, got %+v", got)
	}
	// An unofficial source is never shown.
	if h := curatedHead(&policedata.OrgHolder{Name: "X", Title: "DGP", SourceLabel: "x", SourceURL: "https://en.wikipedia.org/wiki/X",
		AsOf: "2026-10-12", Seen: "2026-11-17"}, "DGP"); h != nil {
		t.Errorf("non-government source accepted: %+v", h)
	}

	// An undated directory listing: shown with the read date, flagged, and
	// never preferred over a different person in a dated portal record.
	hod := "https://www.tn.gov.in/detail_contact_hod.php?org_name=Njk0Ng==&category_value=NA=="
	undated := curatedHead(&policedata.OrgHolder{Name: "Garad Karun Uddhavrao", Title: "SP, Organised Crime Intelligence Unit",
		SourceURL: hod, SourceLabel: "tn.gov.in HOD directory", Seen: "2026-12-21", DateNotPublished: true}, "")
	if undated == nil || !undated.DateNotPublished || !undated.AsOf.Equal(day("2026-12-21")) || undated.RankAbbr != "SP" {
		t.Fatalf("undated head: %+v", undated)
	}
	if got := preferHead(older, undated); got != older {
		t.Errorf("undated listing must not override a dated portal record, got %+v", got)
	}
	if got := preferHead(nil, undated); got != undated {
		t.Errorf("no portal head → undated listing, got %+v", got)
	}
	// date_not_published needs an empty as_of; a dated holder still needs one.
	if h := curatedHead(&policedata.OrgHolder{Name: "X", Title: "SP", SourceLabel: "x", SourceURL: hod,
		AsOf: "2026-10-12", Seen: "2026-12-21", DateNotPublished: true}, "SP"); h != nil {
		t.Errorf("undated holder with an as_of accepted: %+v", h)
	}
	if h := curatedHead(&policedata.OrgHolder{Name: "X", Title: "SP", SourceLabel: "x", SourceURL: hod, Seen: "2026-12-21"}, "SP"); h != nil {
		t.Errorf("dated holder without as_of accepted: %+v", h)
	}
}

// Every mapped slug is a real node, and one block's officers are split by
// their exact published designation.
func TestPublicPosts(t *testing.T) {
	st, err := policedata.Structure()
	if err != nil {
		t.Fatal(err)
	}
	slugs := map[string]bool{}
	for _, u := range st.Units {
		slugs[u.Slug] = true
	}
	wholeBy := map[string]string{}
	for slug, p := range policedata.StructurePublicPosts() {
		if !slugs[slug] {
			t.Errorf("%s is not a structure node", slug)
		}
		if p.Whole {
			if other := wholeBy[p.Section]; other != "" {
				t.Errorf("block %q belongs to both %s and %s", p.Section, slug, other)
			}
			wholeBy[p.Section] = slug
		}
	}
	for _, u := range st.Units {
		if _, ok := policedata.StructurePublicPosts()[u.Slug]; !ok && (u.Kind == "zone" || u.Kind == "range") {
			t.Errorf("%s has no public post", u.Slug)
		}
	}

	hq := []OrgOfficer{{Name: "A", Designation: "ADGP Admin"}, {Name: "B", Designation: "IGP Admin"}, {Name: "C", Designation: "DIGP  Vellore"}, {Name: "D", Designation: "ADGP Hqrs"}}
	posts := policedata.StructurePublicPosts()
	if n := matchPublicPosts(posts["phq-administration"], hq); n.head == nil || n.head.Name != "A" || n.head.RankAbbr != "ADGP" || len(n.officers) != 2 {
		t.Errorf("administration: %+v", n)
	}
	if n := matchPublicPosts(posts["range-vellore"], hq); n.head == nil || n.head.Name != "C" || n.head.RankAbbr != "DIG" || len(n.officers) != 1 {
		t.Errorf("vellore range: %+v", n)
	}
	if n := matchPublicPosts(posts["zone-north"], hq); n.head != nil || len(n.officers) != 0 {
		t.Errorf("post not listed must stay empty: %+v", n)
	}
	// Two people in the head post: both listed, no head claimed.
	if n := matchPublicPosts(posts["grp"], []OrgOfficer{{Name: "A", Designation: "DGP"}, {Name: "B", Designation: "DGP"}, {Name: "C", Designation: "SP Chennai"}}); n.head != nil || len(n.officers) != 3 {
		t.Errorf("ambiguous head: %+v", n)
	}
}

func TestPlaceholderOfficer(t *testing.T) {
	for _, n := range []string{"", "Vacant", "Vacatn", "Vaccant", "Control Room"} {
		if !isPlaceholderOfficer(n) {
			t.Errorf("%q should be a placeholder", n)
		}
	}
	if isPlaceholderOfficer("Najmul Hoda") {
		t.Error("a real name is not a placeholder")
	}
}
