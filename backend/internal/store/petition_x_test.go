package store

import (
	"context"
	"slices"
	"strings"
	"testing"

	"nammatn/backend/internal/xsocial"
)

func recipientHandles(rs []XRecipient) []string {
	out := []string{}
	for _, r := range rs {
		out = append(out, r.Handle)
	}
	return out
}

func TestPetitionTagOrder(t *testing.T) {
	one := func(h string) XRecipient { return XRecipient{Handle: h} }
	district, cm := one("collector"), one("cmo")
	r := xRecipients{
		Institutions: []XRecipient{one("dept"), one("DeptTwo")},
		District:     &district,
		MLA:          &XRecipient{Handle: "mla"},
		Ministers:    []XRecipient{one("min1"), one("min2")},
		CMOffice:     &cm,
	}
	if got, want := recipientHandles(r.forPetition(1)), []string{"min1", "min2", "dept", "DeptTwo", "collector"}; !slices.Equal(got, want) {
		t.Errorf("level 1 = %v, want %v", got, want)
	}
	for _, level := range []int{2, 3} {
		// The CM's Office goes first and the cap drops the last tag.
		if got, want := recipientHandles(r.forPetition(level)), []string{"cmo", "min1", "min2", "dept", "DeptTwo"}; !slices.Equal(got, want) {
			t.Errorf("level %d = %v, want %v", level, got, want)
		}
	}
	dup := xRecipients{Institutions: []XRecipient{one("Health"), one("other")}, Ministers: []XRecipient{one("health")}, CMOffice: &cm}
	if got, want := recipientHandles(dup.forPetition(1)), []string{"health", "other"}; !slices.Equal(got, want) {
		t.Errorf("duplicates = %v, want %v", got, want)
	}
	// Nobody else to ask: the CM's Office, and nobody if that is unverified too.
	if got := recipientHandles(xRecipients{CMOffice: &cm}.forPetition(1)); !slices.Equal(got, []string{"cmo"}) {
		t.Errorf("fallback = %v", got)
	}
	if got := (xRecipients{}).forPetition(1); got == nil || len(got) != 0 {
		t.Errorf("no recipients must encode as [], got %#v", got)
	}
}

func TestPetitionDraft(t *testing.T) {
	s := socialFixture(t)
	ctx := context.Background()
	if _, err := s.pool.Exec(ctx, `CREATE TABLE proposals(id int PRIMARY KEY, milestone_level int NOT NULL DEFAULT 0);
		INSERT INTO proposals VALUES (1,0),(2,1),(3,2)`); err != nil {
		t.Fatal(err)
	}
	district := 1
	petition := func(id int, department string) *Petition {
		return &Petition{ID: id, Title: "Open the public library on Sundays.", DepartmentSlug: department, DepartmentName: "Planning",
			DistrictID: &district, DistrictName: "Chennai", DistrictNameLocal: "சென்னை", Area: "Adyar",
			SignatureCount: 27, DisplayStatus: PetitionResponseRequested}
	}
	draft := func(p *Petition, lang string) PetitionX {
		t.Helper()
		out, err := s.PetitionDraft(ctx, p, lang)
		if err != nil {
			t.Fatal(err)
		}
		if out.Recipients == nil || out.Missing == nil {
			t.Fatalf("lists must encode as []: %+v", out)
		}
		if out.Eligible != (out.Draft != nil) {
			t.Fatalf("eligible and draft disagree: %+v", out)
		}
		return out
	}

	// planning has no handle of its own, and nobody is verified yet.
	got := draft(petition(2, "planning"), "en")
	if got.Draft == nil || len(got.Draft.Mentions) != 0 || strings.Contains(got.Draft.Text, "@") {
		t.Fatalf("without any handle: %+v", got.Draft)
	}
	if !slices.ContainsFunc(got.Missing, func(r XRecipient) bool { return r.Role == "cm_office" }) {
		t.Fatalf("missing offices: %+v", got.Missing)
	}

	// With only the CM's Office verified, it is the fallback.
	seedOfficials(t, s)
	got = draft(petition(2, "planning"), "en")
	if !slices.Equal(got.Draft.Mentions, []string{"CMOTamilnadu"}) {
		t.Fatalf("planning falls back to the CM's Office: %+v", got.Draft)
	}
	if want := "27 people signed on NammaTN Makkal Arangam: Open the public library on Sundays, Adyar, Chennai. @CMOTamilnadu please respond. #NammaTN"; got.Draft.Text != want {
		t.Fatalf("text = %q, want %q", got.Draft.Text, want)
	}
	if got.Draft.URL != "https://nammatn.in/makkal-arangam/2" || got.Draft.Stage != xsocial.StageInitial ||
		!strings.Contains(got.Draft.IntentURL, "x.com/intent/post") || !slices.Equal(recipientHandles(got.Recipients), got.Draft.Mentions) {
		t.Fatalf("draft = %+v", got)
	}

	// Its minister, once verified, is asked instead; the CM's Office joins at level 2.
	ministers := ministersForDepartment("planning")
	if len(ministers) == 0 {
		t.Fatal("no minister holds planning; pick another department for this test")
	}
	seedOfficials(t, s, XOfficialHandle{Kind: "minister", Name: ministers[0], Handle: "PlanMinister", Status: "verified",
		SourceURLs: []string{"https://www.tn.gov.in/"}, Evidence: "Official site links the account."})
	if got = draft(petition(2, "planning"), "en"); got.Draft.Mentions[0] != "PlanMinister" || slices.Contains(got.Draft.Mentions, "CMOTamilnadu") {
		t.Fatalf("level 1: %v", got.Draft.Mentions)
	}
	if got = draft(petition(3, "planning"), "en"); !slices.Equal(got.Draft.Mentions[:2], []string{"CMOTamilnadu", "PlanMinister"}) {
		t.Fatalf("level 2: %v", got.Draft.Mentions)
	}

	// Tamil uses the district's Tamil name; a statewide petition names no place.
	if ta := draft(petition(2, "planning"), "ta").Draft.Text; !strings.Contains(ta, "நம்ம TN மக்கள் அரங்கத்தில் 27 பேர் கையெழுத்திட்டுள்ளனர்") || !strings.Contains(ta, "Adyar, சென்னை") {
		t.Fatalf("ta = %q", ta)
	}
	wide := petition(2, "")
	wide.Statewide, wide.DistrictID, wide.DistrictName, wide.DistrictNameLocal, wide.Area = true, nil, "", "", ""
	got = draft(wide, "en")
	if !strings.Contains(got.Draft.Text, "on Sundays. @CMOTamilnadu") || len(got.Missing) != 0 {
		t.Fatalf("statewide, no department: %q missing %+v", got.Draft.Text, got.Missing)
	}

	// Below the milestone, closed, or with an open report there is no draft.
	if got := draft(petition(1, "planning"), "en"); got.Eligible || len(got.Recipients) != 0 {
		t.Fatalf("below the milestone: %+v", got)
	}
	for _, status := range []string{PetitionDeclined, PetitionImplemented, PetitionHidden, PetitionMerged} {
		p := petition(2, "planning")
		p.DisplayStatus = status
		if draft(p, "en").Eligible {
			t.Errorf("%s petition offered for X", status)
		}
	}
	if _, err := s.pool.Exec(ctx, `INSERT INTO content_flags VALUES('proposal','2','open')`); err != nil {
		t.Fatal(err)
	}
	if draft(petition(2, "planning"), "en").Eligible {
		t.Error("flagged petition offered for X")
	}
}

// A petition tags the department's own account, not the first directorate
// listed, and never a Union ministry. Issues keep their two institutions.
func TestPetitionTagsTheDepartmentAccount(t *testing.T) {
	s := socialFixture(t)
	ctx := context.Background()
	if _, err := s.pool.Exec(ctx, `CREATE TABLE proposals(id int PRIMARY KEY, milestone_level int NOT NULL DEFAULT 0);
		INSERT INTO proposals VALUES (1,1)`); err != nil {
		t.Fatal(err)
	}
	handles := []struct{ handle, data string }{
		{"UnionHealth", `{"kind":"ministry","governmentLevel":"union"}`},
		{"UnionBoard", `{"kind":"board","governmentLevel":"union"}`},
		{"DMER_TN", `{"kind":"agency","governmentLevel":"state","parentName":"Health Department"}`},
		{"TNPHD", `{"kind":"agency","governmentLevel":"state","parentName":"Government of Tamil Nadu"}`},
		{"TNHealthDept", `{"kind":"department","governmentLevel":"state"}`},
	}
	add := func(handle, data string) {
		t.Helper()
		var agency int
		if err := s.pool.QueryRow(ctx, `INSERT INTO social_x_agencies(seed_key,data,seed_hash) VALUES($1,$2,'x') RETURNING id`,
			"test-"+handle, data).Scan(&agency); err != nil {
			t.Fatal(err)
		}
		if _, err := s.pool.Exec(ctx, `INSERT INTO social_x_handles(handle,label,department_slug,source_url,agency_id)
			VALUES($1,$1,'health','https://www.tn.gov.in/',$2)`, handle, agency); err != nil {
			t.Fatal(err)
		}
	}
	tags := func() []string {
		t.Helper()
		got, err := s.PetitionDraft(ctx, &Petition{ID: 1, Title: "More doctors at night in government hospitals.",
			DepartmentSlug: "health", DepartmentName: "Health", Statewide: true, SignatureCount: 120,
			DisplayStatus: PetitionResponseRequested}, "en")
		if err != nil || got.Draft == nil {
			t.Fatalf("draft: %+v %v", got, err)
		}
		return got.Draft.Mentions
	}
	for _, h := range handles[:4] {
		add(h.handle, h.data)
	}
	// Without the department's own account: the body reporting to the government.
	if got := tags(); !slices.Equal(got, []string{"TNPHD"}) {
		t.Fatalf("petition tags without the department = %v", got)
	}
	add(handles[4].handle, handles[4].data)
	if got := tags(); !slices.Equal(got, []string{"TNHealthDept"}) {
		t.Fatalf("petition tags = %v", got)
	}

	rec, err := s.recipients(ctx, xIssue{DepartmentSlug: "health", DeptName: "Health"})
	if err != nil {
		t.Fatal(err)
	}
	if h := recipientHandles(rec.Institutions); !slices.Equal(h, []string{"UnionHealth", "UnionBoard"}) {
		t.Fatalf("issue institutions changed: %v", h)
	}
}
