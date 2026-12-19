package store

import (
	"context"
	"encoding/json"
	"errors"
	"reflect"
	"strconv"
	"strings"
	"testing"
)

func TestOfficialSourceURL(t *testing.T) {
	for _, u := range []string{
		"https://tnhealth.tn.gov.in/tngovin/dph/dph.php",
		"https://x.nic.in/",
		"https://www.tn.gov.in/scheme/data_view/123",
		"https://cms.tn.gov.in/cms_migrated/document/docfiles/hfw_e_pn_2026_27.pdf",
		"https://parivesh.nic.in/",
		"https://TNGIS.TN.GOV.IN/tngismaps",
	} {
		if !OfficialSourceURL(u) {
			t.Errorf("OfficialSourceURL(%q) = false, want true", u)
		}
	}
	for _, u := range []string{
		"https://evil.com/",
		"https://gov.in.evil.com/",
		"https://tn.gov.in.evil.com/x",
		"https://evilgov.in/",
		"https://evilnic.in/",
		"http://tnhealth.tn.gov.in/",
		"//tnhealth.tn.gov.in/",
		"https://user:pw@tnhealth.tn.gov.in/",
		"https://gov.in/",
		"https://xn--tn-gov.in.evil.com/",
		"javascript:alert(1)",
		"",
	} {
		if OfficialSourceURL(u) {
			t.Errorf("OfficialSourceURL(%q) = true, want false", u)
		}
	}
}

func TestMentionsMoney(t *testing.T) {
	for _, s := range []string{"₹3,000 monthly pension", "Rs. 2 crore for roads", "Rs 500", "10 lakh houses", "ரூ.500 உதவித்தொகை",
		"ரூ 500", "100 கோடி திட்டம்", "ரூபாய் 500", "Pay 300 rupees", "INR 500", "Table 3.7 (Rs in lakh)",
		"Table 3.7: Budget Allocation under FC-XV", "Capital outlay on health", "Grants to local bodies", "நிதி ஒதுக்கீடு", "செலவினம்"} {
		if !MentionsMoney(s) {
			t.Errorf("MentionsMoney(%q) = false", s)
		}
	}
	for _, s := range []string{"Government Hospital, Karur", "கரூர் அரசு மருத்துவமனை", "திருவாரூர்", "பேரூராட்சி",
		"Officers should visit", "Primary health centres in every block", "Table 3.7: Doctors in position", "வரவேற்பு மையம்", "Fundamental rights"} {
		if MentionsMoney(s) {
			t.Errorf("MentionsMoney(%q) = true", s)
		}
	}
}

// TestPetitionLinkHasNoMoneyFields: neither the public link nor the admin
// link has a field that could carry an amount.
func TestPetitionLinkHasNoMoneyFields(t *testing.T) {
	for _, ty := range []reflect.Type{reflect.TypeOf(PetitionContextLink{}), reflect.TypeOf(PetitionLink{}), reflect.TypeOf(PetitionLinkInput{})} {
		for i := range ty.NumField() {
			f := ty.Field(i)
			tag := strings.Split(f.Tag.Get("json"), ",")[0]
			if moneyFieldName.MatchString(f.Name) || moneyFieldName.MatchString(tag) {
				t.Errorf("%s.%s (json %q) looks like a money field", ty.Name(), f.Name, tag)
			}
		}
	}
}

func TestPetitionLinks(t *testing.T) {
	f := newPetitionFixture(t)
	ctx := context.Background()
	if err := NewProgressStore(f.pool).EnsureSchema(ctx); err != nil {
		t.Fatalf("progress schema: %v", err)
	}
	if err := NewPolicyNoteStore(f.pool).EnsureSchema(ctx); err != nil {
		t.Fatalf("policy note schema: %v", err)
	}
	var hospital int
	if err := f.pool.QueryRow(ctx, `SELECT id FROM hospitals ORDER BY id LIMIT 1`).Scan(&hospital); err != nil {
		t.Skipf("needs a hospital: %v", err)
	}
	admin := f.user("Admin")
	author := f.user("Kavitha R")
	pid := f.petition(author, "More doctors at the district hospital")
	f.exec(`UPDATE proposals SET statewide=true, department_slug='health', topic='health' WHERE id=$1`, pid)

	var clean, money int
	if err := f.pool.QueryRow(ctx, `INSERT INTO commitments (department_slug, title, target, source_url)
		VALUES ('health', 'Doctors in every PHC '||$1, 'All PHCs by 2027', 'https://www.tn.gov.in/') RETURNING id`, f.word).Scan(&clean); err != nil {
		t.Fatalf("commitment: %v", err)
	}
	if err := f.pool.QueryRow(ctx, `INSERT INTO commitments (department_slug, title, source_url)
		VALUES ('health', '₹25 lakh family health insurance '||$1, 'https://www.tn.gov.in/') RETURNING id`, f.word).Scan(&money); err != nil {
		t.Fatalf("commitment: %v", err)
	}
	var table int64
	if err := f.pool.QueryRow(ctx, `INSERT INTO policy_note_tables (source_key, content_hash, department_slug, note_url, note_year,
			pdf_page, printed_page, title, columns, rows)
		VALUES ($1, 'h', 'health', 'https://cms.tn.gov.in/x.pdf', '2026-27', 12, '10', 'Doctors in position', '[]', '[]') RETURNING id`,
		"test:"+f.word).Scan(&table); err != nil {
		t.Fatalf("policy table: %v", err)
	}
	t.Cleanup(func() {
		_, _ = f.pool.Exec(context.Background(), `DELETE FROM commitments WHERE id = ANY($1)`, []int{clean, money})
		_, _ = f.pool.Exec(context.Background(), `DELETE FROM policy_note_tables WHERE id = $1`, table)
	})

	src := "https://tnhealth.tn.gov.in/tngovin/dph/dph.php"
	add := func(in PetitionLinkInput) (*PetitionLink, error) {
		t.Helper()
		if in.SourceURL == "" {
			in.SourceURL = src
		}
		if in.Relation == "" {
			in.Relation = "related_programme"
		}
		return f.s.AddPetitionLink(ctx, pid, in, admin)
	}
	public := func() []PetitionContextLink {
		t.Helper()
		c, err := f.s.PetitionContext(ctx, pid, "", false)
		if err != nil {
			t.Fatalf("context: %v", err)
		}
		return c.Links
	}
	var input PetitionInputError

	// Refused at insert: money in a title or note, an unofficial source, a
	// record that does not exist, a commitment whose title is about money, a
	// Policy Note table not yet approved, an unknown type or relation.
	for name, in := range map[string]PetitionLinkInput{
		"money title":      {TargetType: LinkSource, SourceTitle: "Rs. 500 crore for PHCs"},
		"money note":       {TargetType: LinkSource, SourceTitle: "Directorate of Public Health", Note: "₹5,000 a month"},
		"evil host":        {TargetType: LinkSource, SourceTitle: "DPH", SourceURL: "https://gov.in.evil.com/"},
		"http":             {TargetType: LinkSource, SourceTitle: "DPH", SourceURL: "http://tnhealth.tn.gov.in/"},
		"missing hospital": {TargetType: LinkHospital, TargetID: "2147483000", Relation: "serves_area"},
		"bad id":           {TargetType: LinkHospital, TargetID: "abc", Relation: "serves_area"},
		"money commitment": {TargetType: LinkCommitment, TargetID: strconv.Itoa(money)},
		"pending table":    {TargetType: LinkPolicyTable, TargetID: strconv.FormatInt(table, 10)},
		"unknown type":     {TargetType: "budget_line", TargetID: "1"},
		"unknown relation": {TargetType: LinkSource, SourceTitle: "DPH", Relation: "funds"},
		"rule origin":      {TargetType: LinkSource, SourceTitle: "DPH", Origin: LinkOriginRule},
		"source with id":   {TargetType: LinkSource, TargetID: "3", SourceTitle: "DPH"},
	} {
		if _, err := add(in); !errors.As(err, &input) {
			t.Errorf("%s: err = %v, want a PetitionInputError", name, err)
		}
	}

	// Proposed by the review: not public.
	proposed, err := add(PetitionLinkInput{TargetType: LinkCommitment, TargetID: strconv.Itoa(clean), Origin: LinkOriginReview})
	if err != nil {
		t.Fatalf("propose: %v", err)
	}
	if proposed.Status != LinkProposed || proposed.Label == "" || proposed.Problem != "" {
		t.Errorf("proposed = %+v", proposed)
	}
	if _, err := add(PetitionLinkInput{TargetType: LinkCommitment, TargetID: strconv.Itoa(clean), Origin: LinkOriginReview}); !errors.Is(err, ErrPetitionLinkExists) {
		t.Errorf("duplicate: err = %v, want ErrPetitionLinkExists", err)
	}
	page, err := f.s.ListPetitions(ctx, PetitionFilter{Admin: true, Links: true, PageSize: 48})
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, p := range page.Items {
		if p.ID == pid {
			found = p.ProposedLinks != nil && *p.ProposedLinks == 1
		}
	}
	if !found || page.LinksToReview == nil || *page.LinksToReview < 1 {
		t.Errorf("admin list with links=true: petition %d found=%v, linksToReview=%v", pid, found, page.LinksToReview)
	}
	if got := public(); len(got) != 0 {
		t.Errorf("proposed link is public: %+v", got)
	}

	// Added by an admin: approved at once and public, with an in-app link.
	byAdmin, err := add(PetitionLinkInput{TargetType: LinkHospital, TargetID: strconv.Itoa(hospital), Relation: "serves_area",
		SourceDate: "2026-10-13", Origin: LinkOriginAdmin})
	if err != nil {
		t.Fatalf("admin add: %v", err)
	}
	if byAdmin.Status != LinkApproved {
		t.Errorf("admin link status = %q", byAdmin.Status)
	}
	got := public()
	if len(got) != 1 || got[0].Kind != LinkHospital || got[0].URL != "/hospitals/"+strconv.Itoa(hospital) ||
		got[0].SourceURL != src || got[0].AsOf != "2026-10-13" || got[0].Title == "" {
		t.Errorf("public links = %+v", got)
	}

	// Rejected never public; approved public; withdrawn (rejected) gone again.
	if _, err := f.s.ReviewPetitionLink(ctx, proposed.ID, LinkRejected, admin); err != nil {
		t.Fatal(err)
	}
	if got := public(); len(got) != 1 {
		t.Errorf("after reject: %+v", got)
	}
	if _, err := f.s.ReviewPetitionLink(ctx, proposed.ID, LinkApproved, admin); err != nil {
		t.Fatal(err)
	}
	if got := public(); len(got) != 2 {
		t.Errorf("after approve: %+v", got)
	}
	for _, l := range public() {
		if l.Kind == LinkCommitment && (l.Status == "" || l.Target != "All PHCs by 2027" || !strings.HasPrefix(l.URL, "/announcements?type=commitment")) {
			t.Errorf("commitment link = %+v", l)
		}
	}
	if _, err := f.s.ReviewPetitionLink(ctx, proposed.ID, "deleted", admin); !errors.As(err, &input) {
		t.Errorf("bad status: err = %v", err)
	}
	if _, err := f.s.ReviewPetitionLink(ctx, 1<<40, LinkApproved, admin); !errors.Is(err, ErrNotFound) {
		t.Errorf("missing link: err = %v", err)
	}

	// An approved Policy Note table: title, page and the document.
	f.exec(`UPDATE policy_note_tables SET status='approved' WHERE id=$1`, table)
	if _, err := add(PetitionLinkInput{TargetType: LinkPolicyTable, TargetID: strconv.FormatInt(table, 10),
		SourceURL: "https://cms.tn.gov.in/x.pdf", Origin: LinkOriginAdmin}); err != nil {
		t.Fatalf("approved table: %v", err)
	}
	for _, l := range public() {
		if l.Kind == LinkPolicyTable && (l.Page != "10" || l.URL != "https://cms.tn.gov.in/x.pdf#page=12") {
			t.Errorf("table link = %+v", l)
		}
	}

	// A money link stored behind the store's back is never shown; nor a link
	// whose source is not official.
	f.exec(`INSERT INTO petition_links (proposal_id, target_type, target_id, relation, source_url, source_title, status, origin)
		VALUES ($1, 'commitment', $2, 'related_programme', $3, '', 'approved', 'admin'),
		       ($1, 'source', '', 'official_statement', 'https://evil.example.com/x', 'Statement', 'approved', 'admin'),
		       ($1, 'source', '', 'official_statement', $3, 'Rs. 100 crore released', 'approved', 'admin')`, pid, strconv.Itoa(money), src)
	got = public()
	if len(got) != 3 {
		t.Errorf("with stored bad links: %d public, want 3: %+v", len(got), got)
	}
	raw, _ := json.Marshal(got)
	if MentionsMoney(string(raw)) || strings.Contains(string(raw), "evil") {
		t.Errorf("public links carry money or an unofficial source: %s", raw)
	}
	all, err := f.s.PetitionLinks(ctx, pid)
	if err != nil {
		t.Fatal(err)
	}
	problems := 0
	for _, l := range all {
		if l.Problem != "" {
			problems++
		}
	}
	if len(all) != 6 || problems != 3 {
		t.Errorf("admin links = %d with %d problems, want 6 with 3", len(all), problems)
	}
	// Approving a stored money link is refused.
	var moneyLink int64
	if err := f.pool.QueryRow(ctx, `SELECT id FROM petition_links WHERE proposal_id=$1 AND target_id=$2`, pid, strconv.Itoa(money)).Scan(&moneyLink); err != nil {
		t.Fatal(err)
	}
	if _, err := f.s.ReviewPetitionLink(ctx, moneyLink, LinkApproved, admin); !errors.As(err, &input) {
		t.Errorf("approve a money link: err = %v", err)
	}

	// Held, hidden or merged: no links anywhere. Its author and admins still
	// see the page of a held petition, without links.
	f.exec(`UPDATE proposals SET visibility='hidden', hidden_reason='review' WHERE id=$1`, pid)
	if _, err := f.s.PetitionContext(ctx, pid, "", false); !errors.Is(err, ErrNotFound) {
		t.Errorf("held, visitor: err = %v", err)
	}
	for _, viewer := range []struct {
		id    string
		admin bool
	}{{author, false}, {"", true}} {
		c, err := f.s.PetitionContext(ctx, pid, viewer.id, viewer.admin)
		if err != nil || len(c.Links) != 0 {
			t.Errorf("held, author/admin: links = %v, err = %v", c, err)
		}
	}
	if links, err := f.s.contextLinks(ctx, pid); err != nil || len(links) != 0 {
		t.Errorf("held: contextLinks = %v, %v", links, err)
	}
	f.exec(`UPDATE proposals SET visibility='published', hidden_reason='' WHERE id=$1`, pid)
	if got := public(); len(got) != 3 {
		t.Errorf("published again: %d links", len(got))
	}

	// Every decision is in the moderation log.
	var logged int
	if err := f.pool.QueryRow(ctx, `SELECT count(*) FROM proposal_moderation_log WHERE proposal_id=$1 AND action='link'`, pid).Scan(&logged); err != nil {
		t.Fatal(err)
	}
	if logged != 5 { // propose, admin add, reject, approve, admin add (table)
		t.Errorf("logged %d link actions, want 5", logged)
	}

	// Merged: no new links.
	other := f.petition(author, "Another petition")
	f.exec(`UPDATE proposals SET visibility='merged', merged_into_id=$2 WHERE id=$1`, other, pid)
	if _, err := f.s.AddPetitionLink(ctx, other, PetitionLinkInput{TargetType: LinkSource, SourceTitle: "DPH", SourceURL: src,
		Relation: "official_statement"}, admin); !errors.Is(err, ErrPetitionMerged) {
		t.Errorf("merged: err = %v", err)
	}
	if _, err := f.s.AddPetitionLink(ctx, 2147483000, PetitionLinkInput{TargetType: LinkSource, SourceTitle: "DPH", SourceURL: src,
		Relation: "official_statement"}, admin); !errors.Is(err, ErrNotFound) {
		t.Errorf("missing petition: err = %v", err)
	}
}
