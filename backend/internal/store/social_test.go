package store

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"nammatn/backend/internal/deptdata"
	"nammatn/backend/internal/xsocial"
)

const socialReporter = "00000000-0000-4000-8000-000000000001"
const socialAdminID = "00000000-0000-4000-8000-000000000002"
const socialStranger = "00000000-0000-4000-8000-000000000003"

// fakePosts stands in for X's oEmbed endpoint.
type fakePosts map[string]xsocial.PostInfo

func (f fakePosts) Fetch(_ context.Context, id string) (xsocial.PostInfo, error) {
	p, ok := f[id]
	if !ok {
		return p, xsocial.ErrPostNotFound
	}
	p.ID = id
	return p, nil
}
func (f fakePosts) ReferencesIssue(_ context.Context, p xsocial.PostInfo, base string, id int) bool {
	for _, l := range p.Links {
		if l == fmt.Sprintf("%s/i/%d", base, id) {
			return true
		}
	}
	return false
}

func socialFixture(t *testing.T) *SocialStore {
	t.Helper()
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL is required for social integration tests")
	}
	ctx := context.Background()
	root, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	schema := fmt.Sprintf("social_test_%d", time.Now().UnixNano())
	if _, err = root.Exec(ctx, "CREATE SCHEMA "+schema); err != nil {
		root.Close()
		t.Fatal(err)
	}
	cfg, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		t.Fatal(err)
	}
	cfg.ConnConfig.RuntimeParams["search_path"] = schema + ",public"
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		pool.Close()
		_, _ = root.Exec(context.Background(), "DROP SCHEMA "+schema+" CASCADE")
		root.Close()
	})
	_, err = pool.Exec(ctx, `
      CREATE TABLE users(id uuid PRIMARY KEY);
      CREATE TABLE departments(slug text PRIMARY KEY,name text);
      CREATE TABLE districts(id int PRIMARY KEY,name text);
      CREATE TABLE local_bodies(id int PRIMARY KEY,district_id int,name text NOT NULL DEFAULT 'Fixture municipality',kind text NOT NULL DEFAULT 'municipality');
      CREATE TABLE issue_categories(id int PRIMARY KEY,slug text,confidential bool NOT NULL DEFAULT false);
      CREATE TABLE assembly_constituencies(id int PRIMARY KEY,ac_number int,name text,mla_name text);
      CREATE TABLE issues(id serial PRIMARY KEY,title text,description text DEFAULT '',photo_url text DEFAULT '',category_id int,department_slug text,district_id int,local_body_id int,ac_id int,
        reporter_user_id uuid REFERENCES users(id) ON DELETE SET NULL,is_public bool NOT NULL DEFAULT true,report_status text NOT NULL DEFAULT 'pending',
        fix_status text NOT NULL DEFAULT 'none',fixed_at timestamptz,created_at timestamptz NOT NULL DEFAULT now());
      CREATE TABLE content_flags(target_type text,target_id text,status text);
      INSERT INTO users VALUES('00000000-0000-4000-8000-000000000001'),('00000000-0000-4000-8000-000000000002'),('00000000-0000-4000-8000-000000000003');
      INSERT INTO departments VALUES('municipal','Municipal Administration'),('health','Health');
      INSERT INTO districts VALUES(1,'Chennai'),(2,'Madurai');
      INSERT INTO local_bodies(id,district_id,name) VALUES(10,1,'Greater Chennai Corporation'),(20,2,'Madurai Corporation');
      INSERT INTO issue_categories VALUES(1,'streetlights',false),(2,'women-safety',true),(3,'custom-confidential',true);
      INSERT INTO assembly_constituencies VALUES(1,12,'Perambur');
    `)
	if err != nil {
		t.Fatal(err)
	}
	s := NewSocialStore(pool, "https://nammatn.in", fakePosts{}, nil)
	if err = s.EnsureSchema(ctx); err != nil {
		t.Fatal(err)
	}
	return s
}

func socialIssue(t *testing.T, s *SocialStore, category string, public bool) int {
	t.Helper()
	var id int
	err := s.pool.QueryRow(context.Background(), `INSERT INTO issues(title,category_id,department_slug,district_id,local_body_id,ac_id,reporter_user_id,is_public)
	  VALUES('Streetlight not working near the bus stop',(SELECT id FROM issue_categories WHERE slug=$1),'municipal',1,10,1,$2,$3) RETURNING id`, category, socialReporter, public).Scan(&id)
	if err != nil {
		t.Fatal(err)
	}
	return id
}

func ageIssue(t *testing.T, s *SocialStore, id, days int) {
	t.Helper()
	if _, err := s.pool.Exec(context.Background(), `UPDATE issues SET created_at=now()-make_interval(days=>$2)-interval '1 hour' WHERE id=$1`, id, days); err != nil {
		t.Fatal(err)
	}
}

func seedOfficials(t *testing.T, s *SocialStore, extra ...XOfficialHandle) {
	t.Helper()
	recs := append([]XOfficialHandle{
		{Kind: "cm_office", Name: "Chief Minister's Office", Handle: "CMOTamilnadu", Status: "verified", SourceURLs: []string{"https://www.tn.gov.in/"}, Evidence: "Official site links the account."},
		{Kind: "chief_minister", Name: "C. Joseph Vijay", ACNumber: 12, Handle: "FixtureCM", Status: "verified", SourceURLs: []string{"https://www.tn.gov.in/"}, Evidence: "Official site links the account."},
		{Kind: "mla", Name: "Unverified Person", ACNumber: 13, Handle: "maybe_mla", Status: "candidate"},
	}, extra...)
	if _, err := s.SeedOfficialHandles(context.Background(), recs); err != nil {
		t.Fatal(err)
	}
}

func verifiedMunicipalAgency(t *testing.T, s *SocialStore) {
	t.Helper()
	in := SocialAgencySave{SocialAgency: SocialAgency{Name: "Greater Chennai Corporation", Kind: "municipal_corporation", GovernmentLevel: "local", OfficialWebsite: "https://chennaicorporation.gov.in/", DepartmentSlugs: []string{"municipal"}, Scope: "local_body", DistrictID: 1, LocalBodyID: 10, Handle: "chennaicorp", VerificationStatus: "verified", SourceURLs: []string{"https://chennaicorporation.gov.in/gcc/"}, EvidenceNote: "Official footer links the account.", Active: true}, VerifyNow: true}
	if _, err := s.SaveAgency(context.Background(), in, socialAdminID); err != nil {
		t.Fatal(err)
	}
}

func TestXTrackerInitialDraftTagsVerifiedRecipientsOnly(t *testing.T) {
	s := socialFixture(t)
	ctx := context.Background()
	verifiedMunicipalAgency(t, s)
	seedOfficials(t, s)
	id := socialIssue(t, s, "streetlights", true)

	tr, err := s.Tracker(ctx, id, socialReporter, false, "en")
	if err != nil {
		t.Fatal(err)
	}
	if !tr.Eligible || !tr.IsReporter || tr.DueStage != xsocial.StageInitial || tr.Draft == nil {
		t.Fatalf("unexpected tracker %+v", tr)
	}
	// Corporation (institution) + Perambur MLA (the CM's own seat) on the first post.
	if !strings.Contains(tr.Draft.Text, "@chennaicorp") || !strings.Contains(tr.Draft.Text, "@FixtureCM") {
		t.Fatalf("missing tags: %q", tr.Draft.Text)
	}
	if strings.Contains(tr.Draft.Text, "@CMOTamilnadu") {
		t.Fatalf("CM's office tagged before escalation: %q", tr.Draft.Text)
	}
	if !strings.Contains(tr.Draft.IntentURL, "x.com/intent/post") || tr.Draft.URL != fmt.Sprintf("https://nammatn.in/i/%d", id) {
		t.Fatalf("bad intent %+v", tr.Draft.Draft)
	}
	if tr.NextStage == nil || tr.NextStage.Stage != xsocial.StageFollowup {
		t.Fatalf("next stage should be the 7-day follow-up: %+v", tr.NextStage)
	}
	if tr.Missing == nil {
		t.Fatal("missing must encode as [] even when every office has a handle")
	}
	// The page lists every verified account, including the CM's Office that
	// is only tagged on escalation.
	roles := map[string]string{}
	for _, a := range tr.Authorities {
		roles[a.Role] = a.Handle
	}
	if roles["institution"] != "chennaicorp" || roles["mla"] != "FixtureCM" || roles["cm_office"] != "CMOTamilnadu" {
		t.Fatalf("authorities: %+v", tr.Authorities)
	}

	// A non-reporter gets the supporter draft with the same recipients.
	tr, err = s.Tracker(ctx, id, socialStranger, false, "ta")
	if err != nil || tr.Draft == nil || tr.Draft.Stage != xsocial.StageSupporter || !strings.Contains(tr.Draft.Text, "நானும்") {
		t.Fatalf("supporter draft: %v %+v", err, tr.Draft)
	}
}

func TestXTrackerHidesSensitiveAndPrivateReports(t *testing.T) {
	s := socialFixture(t)
	ctx := context.Background()
	sensitive := socialIssue(t, s, "women-safety", true)
	tr, err := s.Tracker(ctx, sensitive, socialReporter, false, "en")
	if err != nil || tr.Eligible || tr.Draft != nil {
		t.Fatalf("sensitive report offered for X: %v %+v", err, tr)
	}
	if tr.Authorities == nil || len(tr.Missing) != 0 {
		t.Fatalf("ineligible report still lists authorities, without handle prompts: %+v", tr)
	}
	private := socialIssue(t, s, "streetlights", false)
	if _, err = s.Tracker(ctx, private, socialStranger, false, "en"); err == nil {
		t.Fatal("private report visible to a stranger")
	}
	if _, err = s.RecordPost(ctx, sensitive, socialReporter, "https://x.com/citizen/status/1", ""); !errors.Is(err, ErrXIneligible) {
		t.Fatalf("sensitive post recorded: %v", err)
	}
}

func TestXRecordPostAndEscalationLadder(t *testing.T) {
	s := socialFixture(t)
	ctx := context.Background()
	verifiedMunicipalAgency(t, s)
	seedOfficials(t, s)
	id := socialIssue(t, s, "streetlights", true)
	link := fmt.Sprintf("https://nammatn.in/i/%d", id)
	s.posts = fakePosts{
		"101": {AuthorHandle: "citizen_a", AuthorName: "A", Text: "Streetlight out @chennaicorp", Links: []string{link}},
		"102": {AuthorHandle: "neighbour", Text: "Me too", Links: []string{link}},
		"103": {AuthorHandle: "spammer", Text: "unrelated", Links: []string{"https://example.com"}},
		"104": {AuthorHandle: "citizen_a", Text: "Day 14", Links: []string{link}},
	}

	if _, err := s.RecordPost(ctx, id, socialReporter, "https://x.com/someoneelse/status/101", "initial"); !errors.Is(err, ErrXWrongAuthor) {
		t.Fatalf("author mismatch accepted: %v", err)
	}
	if _, err := s.RecordPost(ctx, id, socialReporter, "https://x.com/spammer/status/103", "initial"); !errors.Is(err, ErrXUnrelated) {
		t.Fatalf("unrelated post accepted: %v", err)
	}
	p, err := s.RecordPost(ctx, id, socialReporter, "https://x.com/citizen_a/status/101?s=20", "initial")
	if err != nil || p.Stage != xsocial.StageInitial || !p.ByReporter || len(p.Mentions) != 1 {
		t.Fatalf("record initial: %v %+v", err, p)
	}
	if _, err = s.RecordPost(ctx, id, socialStranger, "https://x.com/citizen_a/status/101", ""); !errors.Is(err, ErrXDuplicate) {
		t.Fatalf("duplicate accepted: %v", err)
	}
	sp, err := s.RecordPost(ctx, id, socialStranger, "https://x.com/neighbour/status/102", "escalation_cm")
	if err != nil || sp.Stage != xsocial.StageSupporter || sp.ByReporter {
		t.Fatalf("supporter stage not forced: %v %+v", err, sp)
	}

	// Day 3: nothing due, follow-up next.
	tr, _ := s.Tracker(ctx, id, socialReporter, false, "en")
	if tr.DueStage != "" || tr.NextStage == nil || tr.NextStage.Stage != xsocial.StageFollowup {
		t.Fatalf("day-0 plan: due=%q next=%+v", tr.DueStage, tr.NextStage)
	}
	// Day 15 with only the initial post: jump to the minister escalation, threaded under the reporter's post.
	ageIssue(t, s, id, 15)
	tr, _ = s.Tracker(ctx, id, socialReporter, false, "en")
	if tr.DueStage != xsocial.StageEscalationMinister || tr.Draft == nil || tr.Draft.InReplyTo != "101" {
		t.Fatalf("day-15 plan: %q %+v", tr.DueStage, tr.Draft)
	}
	if _, err = s.RecordPost(ctx, id, socialReporter, "https://x.com/citizen_a/status/104", xsocial.StageEscalationMinister); err != nil {
		t.Fatal(err)
	}
	// Day 31: CM's office is tagged.
	ageIssue(t, s, id, 31)
	tr, _ = s.Tracker(ctx, id, socialReporter, false, "en")
	if tr.DueStage != xsocial.StageEscalationCM || !strings.Contains(tr.Draft.Text, "@CMOTamilnadu") {
		t.Fatalf("day-31 plan: %q %+v", tr.DueStage, tr.Draft)
	}
	// Resolved: thank-you post is due, resolution cannot be recorded before then.
	if _, err = s.pool.Exec(ctx, `UPDATE issues SET fix_status='verified', fixed_at=now() WHERE id=$1`, id); err != nil {
		t.Fatal(err)
	}
	tr, _ = s.Tracker(ctx, id, socialReporter, false, "en")
	if tr.DueStage != xsocial.StageResolution || !strings.Contains(tr.Draft.Text, "Resolved") {
		t.Fatalf("resolution plan: %q %+v", tr.DueStage, tr.Draft)
	}

	// Removal: only the contributor or an admin.
	if err = s.Remove(ctx, id, "posts", sp.ID, socialReporter, false, ""); !errors.Is(err, ErrXForbidden) {
		t.Fatalf("other user removed a post: %v", err)
	}
	if err = s.Remove(ctx, id, "posts", sp.ID, socialAdminID, true, "spam"); err != nil {
		t.Fatal(err)
	}
	tr, _ = s.Tracker(ctx, id, "", false, "en")
	if len(tr.Posts) != 2 {
		t.Fatalf("removed post still listed: %d", len(tr.Posts))
	}
}

func TestXRecordResponseOnlyFromOfficials(t *testing.T) {
	s := socialFixture(t)
	ctx := context.Background()
	verifiedMunicipalAgency(t, s)
	seedOfficials(t, s)
	id := socialIssue(t, s, "streetlights", true)
	link := fmt.Sprintf("https://nammatn.in/i/%d", id)
	s.posts = fakePosts{
		"201": {AuthorHandle: "citizen_a", Text: "post", Links: []string{link}},
		"202": {AuthorHandle: "chennaicorp", AuthorName: "Greater Chennai Corporation", Text: "Forwarded to the zonal engineer."},
		"203": {AuthorHandle: "random_user", Text: "lol"},
		"204": {AuthorHandle: "maybe_mla", Text: "Looking into it"},
	}
	if _, err := s.RecordResponse(ctx, id, socialStranger, "https://x.com/chennaicorp/status/202"); !errors.Is(err, ErrXNoThread) {
		t.Fatalf("response before any post: %v", err)
	}
	if _, err := s.RecordPost(ctx, id, socialReporter, "https://x.com/citizen_a/status/201", "initial"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.RecordResponse(ctx, id, socialStranger, "https://x.com/random_user/status/203"); !errors.Is(err, ErrXNotOfficial) {
		t.Fatalf("non-official response accepted: %v", err)
	}
	r, err := s.RecordResponse(ctx, id, socialStranger, "https://x.com/chennaicorp/status/202")
	if err != nil || !r.Official || r.OfficialRole != "Greater Chennai Corporation" {
		t.Fatalf("official response: %v %+v", err, r)
	}
	// A candidate (unverified) official account is still recognised as a response, but never tagged.
	if r, err = s.RecordResponse(ctx, id, socialStranger, "https://x.com/maybe_mla/status/204"); err != nil || r.OfficialRole != "Unverified Person" {
		t.Fatalf("candidate response: %v %+v", err, r)
	}
	tr, _ := s.Tracker(ctx, id, socialStranger, false, "en")
	if len(tr.Responses) != 2 || strings.Contains(tr.Draft.Text, "maybe_mla") {
		t.Fatalf("timeline %+v", tr)
	}
}

func TestXMinisterEscalationUsesPortfolioMap(t *testing.T) {
	s := socialFixture(t)
	ctx := context.Background()
	var minister, dept string
	for _, m := range deptdata.Ministers() {
		if m.Position == "Chief Minister" {
			continue
		}
		if slugs := publicMinisterDepartmentSlugs(m.Name); len(slugs) > 0 {
			minister, dept = m.Name, slugs[0]
			break
		}
	}
	if minister == "" {
		t.Skip("no minister with a mapped department")
	}
	if _, err := s.pool.Exec(ctx, `INSERT INTO departments VALUES($1,'Fixture dept') ON CONFLICT DO NOTHING`, dept); err != nil {
		t.Fatal(err)
	}
	seedOfficials(t, s, XOfficialHandle{Kind: "minister", Name: minister, Handle: "FixtureMinister", Status: "verified", SourceURLs: []string{"https://www.tn.gov.in/"}, Evidence: "Listed."})
	id := socialIssue(t, s, "streetlights", true)
	if _, err := s.pool.Exec(ctx, `UPDATE issues SET department_slug=$2 WHERE id=$1`, id, dept); err != nil {
		t.Fatal(err)
	}
	s.posts = fakePosts{"301": {AuthorHandle: "citizen_a", Links: []string{fmt.Sprintf("https://nammatn.in/i/%d", id)}}}
	if _, err := s.RecordPost(ctx, id, socialReporter, "https://x.com/citizen_a/status/301", "initial"); err != nil {
		t.Fatal(err)
	}
	ageIssue(t, s, id, 14)
	tr, err := s.Tracker(ctx, id, socialReporter, false, "en")
	if err != nil || tr.Draft == nil || !strings.Contains(tr.Draft.Text, "@FixtureMinister") {
		t.Fatalf("minister not tagged at day 14: %v %+v", err, tr.Draft)
	}
	if tr.Draft.Recipients[0].Role != "minister" {
		t.Fatalf("minister should lead the escalation: %+v", tr.Draft.Recipients)
	}
}

func TestXRemindersOncePerStage(t *testing.T) {
	s := socialFixture(t)
	ctx := context.Background()
	n := NewNotificationStore(s.pool)
	if err := n.EnsureSchema(ctx); err != nil {
		t.Fatal(err)
	}
	s.notify = n
	id := socialIssue(t, s, "streetlights", true)
	s.posts = fakePosts{"401": {AuthorHandle: "citizen_a", Links: []string{fmt.Sprintf("https://nammatn.in/i/%d", id)}}}
	if _, err := s.RecordPost(ctx, id, socialReporter, "https://x.com/citizen_a/status/401", "initial"); err != nil {
		t.Fatal(err)
	}
	if sent, err := s.SendReminders(ctx); err != nil || sent != 0 {
		t.Fatalf("reminder before day 7: %d %v", sent, err)
	}
	ageIssue(t, s, id, 8)
	if sent, err := s.SendReminders(ctx); err != nil || sent != 1 {
		t.Fatalf("day-7 reminder: %d %v", sent, err)
	}
	if sent, _ := s.SendReminders(ctx); sent != 0 {
		t.Fatal("reminder repeated")
	}
}

func TestOfficialHandleValidationAndSeedRespectsAdminEdits(t *testing.T) {
	s := socialFixture(t)
	ctx := context.Background()
	for _, bad := range []XOfficialHandle{
		{Kind: "mla", Name: "No AC", Status: "unresolved"},
		{Kind: "minister", Name: "X", Handle: "has space", Status: "candidate"},
		{Kind: "minister", Name: "X", Handle: "ok", Status: "verified"},
		{Kind: "minister", Name: "X", Handle: "ok", Status: "unresolved"},
		{Kind: "senator", Name: "X", Status: "unresolved"},
	} {
		if _, err := s.SaveOfficialHandle(ctx, bad, socialAdminID); err == nil {
			t.Fatalf("accepted %+v", bad)
		}
	}
	seedOfficials(t, s)
	hs, _ := s.OfficialHandles(ctx)
	if len(hs) != 3 || hs[0].Kind != "cm_office" {
		t.Fatalf("seeded %+v", hs)
	}
	cmo := hs[0]
	cmo.Handle = "AdminChosen"
	if _, err := s.SaveOfficialHandle(ctx, cmo, socialAdminID); err != nil {
		t.Fatal(err)
	}
	seedOfficials(t, s, XOfficialHandle{Kind: "mla", Name: "New Person", ACNumber: 20, Status: "unresolved"})
	hs, _ = s.OfficialHandles(ctx)
	if hs[0].Handle != "AdminChosen" || len(hs) != 4 {
		t.Fatalf("seed overwrote admin edit or missed new row: %+v", hs)
	}
	dup := XOfficialHandle{Kind: "cm_office", Name: "chief minister's office", Status: "unresolved"}
	if _, err := s.SaveOfficialHandle(ctx, dup, socialAdminID); err == nil {
		t.Fatal("duplicate office accepted")
	}
}

// The bundled office-holder research must stay importable and complete.
func TestBundledOfficialHandleSeed(t *testing.T) {
	var seed struct {
		Records []XOfficialHandle `json:"records"`
	}
	if err := json.Unmarshal(officialHandleSeed, &seed); err != nil {
		t.Fatal(err)
	}
	offices := map[string]bool{}
	handles := map[string]string{}
	names := map[string]bool{}
	for _, r := range seed.Records {
		r.Active = true
		if err := validateOfficialHandle(&r); err != nil {
			t.Fatalf("%s %q: %v", r.Kind, r.Name, err)
		}
		key := fmt.Sprintf("%s|%d|%s", r.Kind, r.ACNumber, strings.ToLower(r.Name))
		if offices[key] {
			t.Fatalf("duplicate office %s", key)
		}
		offices[key] = true
		if r.Handle != "" {
			if prev, ok := handles[strings.ToLower(r.Handle)]; ok {
				t.Fatalf("handle @%s used by %s and %s", r.Handle, prev, r.Name)
			}
			handles[strings.ToLower(r.Handle)] = r.Name
		}
		if r.Kind == "minister" || r.Kind == "chief_minister" {
			names[strings.ToLower(r.Name)] = true
		}
	}
	// Every minister in the canonical directory has a record (even if unresolved),
	// so escalation can say who should answer.
	for _, m := range deptdata.Ministers() {
		if !names[strings.ToLower(m.Name)] {
			t.Errorf("no X record for minister %q", m.Name)
		}
	}
}

func TestXShareCardRegistration(t *testing.T) {
	s := socialFixture(t)
	ctx := context.Background()
	id := socialIssue(t, s, "streetlights", true)
	good := "https://media.test/b/issues/" + socialReporter + "/0123456789abcdef0123456789abcdef.png"
	if err := s.SetCard(ctx, id, socialReporter, false, good, "initial"); !errors.Is(err, ErrXCardInvalid) {
		t.Fatalf("card accepted with storage disabled: %v", err)
	}
	s.SetMediaURL(func(k string) string { return "https://media.test/b/" + k })
	for _, bad := range []string{
		"https://evil.test/issues/" + socialReporter + "/0123456789abcdef0123456789abcdef.png",
		"https://media.test/b/issues/" + socialStranger + "/0123456789abcdef0123456789abcdef.png", // someone else's upload
		"https://media.test/b/issues/" + socialReporter + "/../x.png",
		"https://media.test/b/issues/" + socialReporter + "/0123456789abcdef0123456789abcdef.svg",
	} {
		if err := s.SetCard(ctx, id, socialReporter, false, bad, "initial"); !errors.Is(err, ErrXCardInvalid) {
			t.Fatalf("accepted %s: %v", bad, err)
		}
	}
	if err := s.SetCard(ctx, id, socialStranger, false, good, "initial"); !errors.Is(err, ErrXCardForbidden) {
		t.Fatalf("non-reporter set the card: %v", err)
	}
	if err := s.SetCard(ctx, id, socialReporter, false, good, "followup"); err != nil {
		t.Fatal(err)
	}
	tr, _ := s.Tracker(ctx, id, socialReporter, false, "en")
	if tr.CardStage != "followup" || tr.CardURL != good {
		t.Fatalf("card not reported: %+v", tr)
	}
	c, err := s.ShareCard(ctx, id)
	if err != nil || !c.Branded || c.Image != good {
		t.Fatalf("share card should use the branded image: %v %+v", err, c)
	}
}

func TestXEvidencePostRule(t *testing.T) {
	cases := map[string]bool{
		"/TNDIPRNEWS/status/2117554846266171789": true,
		"/MtcChennai/status/2117554846266171789": false, // self-attestation
		"/mtcchennai/status/1":                   false,
		"/TNDIPRNEWS":                            false,
		"/i/status/1":                            false,
	}
	for path, want := range cases {
		if got := xEvidencePost(path, "MtcChennai"); got != want {
			t.Errorf("%s: got %v", path, got)
		}
	}
}

func TestLocalBodyNameKeyMatchesGenericSuffixes(t *testing.T) {
	s := socialFixture(t)
	for _, c := range []struct {
		a, b string
		same bool
	}{
		{"Chennai", "Greater Chennai Corporation", true},
		{"Coimbatore", "Coimbatore City Municipal Corporation", true},
		{"Tiruttani", "Tiruttani Municipality", true},
		{"Salem", "Sivakasi Corporation", false},
	} {
		var same bool
		if err := s.pool.QueryRow(context.Background(), `SELECT `+localBodyNameKey("$1::text")+`=`+localBodyNameKey("$2::text"), c.a, c.b).Scan(&same); err != nil {
			t.Fatal(err)
		}
		if same != c.same {
			t.Errorf("%q vs %q: got %v", c.a, c.b, same)
		}
	}
}

func TestXInstitutionCategoryNarrowing(t *testing.T) {
	s := socialFixture(t)
	ctx := context.Background()
	verifiedMunicipalAgency(t, s)
	water := SocialAgencySave{SocialAgency: SocialAgency{Name: "Metro Water", Kind: "utility", GovernmentLevel: "state", OfficialWebsite: "https://water.test/", DepartmentSlugs: []string{"municipal"}, CategorySlugs: []string{"water-supply"}, Scope: "district", DistrictID: 1, Handle: "FixtureWaterBd", VerificationStatus: "verified", SourceURLs: []string{"https://water.test/"}, EvidenceNote: "Official site links it.", Active: true}, VerifyNow: true}
	if _, err := s.SaveAgency(ctx, water, socialAdminID); err != nil {
		t.Fatal(err)
	}
	if _, err := s.pool.Exec(ctx, `INSERT INTO issue_categories VALUES(4,'water-supply',false)`); err != nil {
		t.Fatal(err)
	}
	streetlight := socialIssue(t, s, "streetlights", true)
	tr, _ := s.Tracker(ctx, streetlight, socialReporter, false, "en")
	if strings.Contains(tr.Draft.Text, "@FixtureWaterBd") || !strings.Contains(tr.Draft.Text, "@chennaicorp") {
		t.Fatalf("water board tagged on a streetlight issue: %q", tr.Draft.Text)
	}
	waterIssue := socialIssue(t, s, "water-supply", true)
	tr, _ = s.Tracker(ctx, waterIssue, socialReporter, false, "en")
	if !strings.Contains(tr.Draft.Text, "@FixtureWaterBd") {
		t.Fatalf("water board missing on a water issue: %q", tr.Draft.Text)
	}
}

func TestXHandleFeedbackLoop(t *testing.T) {
	s := socialFixture(t)
	ctx := context.Background()
	verifiedMunicipalAgency(t, s)
	seedOfficials(t, s, XOfficialHandle{Kind: "mla", Name: "Fixture MLA", ACNumber: 14, Status: "unresolved"})
	if _, err := s.pool.Exec(ctx, `INSERT INTO assembly_constituencies VALUES(2,14,'Kolathur')`); err != nil {
		t.Fatal(err)
	}
	id := socialIssue(t, s, "streetlights", true)
	if _, err := s.pool.Exec(ctx, `UPDATE issues SET ac_id=2 WHERE id=$1`, id); err != nil {
		t.Fatal(err)
	}
	tr, _ := s.Tracker(ctx, id, socialReporter, false, "en")
	var mla XRecipient
	for _, m := range tr.Missing {
		if m.Role == "mla" {
			mla = m
		}
	}
	if mla.Label == "" {
		t.Fatalf("MLA should be listed as missing: %+v", tr.Missing)
	}
	// Explicit reports.
	in := XHandleSuggestionInput{Kind: "missing", OfficeRole: "mla", OfficeLabel: mla.Label, Handle: "@KolathurMLA", SourceURL: "https://party.example/mla"}
	if err := s.SuggestHandle(ctx, id, socialReporter, in); err != nil {
		t.Fatal(err)
	}
	if err := s.SuggestHandle(ctx, id, socialReporter, in); !errors.Is(err, ErrXDuplicateReport) {
		t.Fatalf("duplicate report accepted: %v", err)
	}
	if err := s.SuggestHandle(ctx, id, socialStranger, in); err != nil {
		t.Fatal(err)
	}
	for _, bad := range []XHandleSuggestionInput{
		{Kind: "missing", OfficeRole: "mla", OfficeLabel: "MLA, Somewhere else", Handle: "x"},
		{Kind: "missing", OfficeRole: "mla", OfficeLabel: mla.Label, Handle: "bad handle!"},
		{Kind: "wrong", CurrentHandle: "not_suggested"},
		{Kind: "nonsense"},
	} {
		if err := s.SuggestHandle(ctx, id, socialReporter, bad); err == nil {
			t.Fatalf("accepted %+v", bad)
		}
	}
	if err := s.SuggestHandle(ctx, id, socialStranger, XHandleSuggestionInput{Kind: "wrong", CurrentHandle: "chennaicorp", Handle: "chennaicorp_new", Note: "renamed"}); err != nil {
		t.Fatal(err)
	}
	if err := s.SuggestHandle(ctx, id, socialStranger, XHandleSuggestionInput{Kind: "missing", OfficeRole: "other", OfficeLabel: "Zone 6 office", Handle: "gcc_zone6"}); err != nil {
		t.Fatal(err)
	}
	// A wrong-tag report without a replacement handle (must not match empty directory handles).
	if err := s.SuggestHandle(ctx, id, socialReporter, XHandleSuggestionInput{Kind: "wrong", CurrentHandle: "chennaicorp", Note: "stopped replying"}); err != nil {
		t.Fatal(err)
	}

	// Tag edits: the composer removed @chennaicorp and added @gcc_zone6; the
	// linked post (authoritative) did the same.
	if err := s.RecordTagEdit(ctx, id, socialReporter, "initial", []string{"@gcc_zone6"}); err != nil {
		t.Fatal(err)
	}
	s.posts = fakePosts{"501": {AuthorHandle: "citizen_a", Text: "Dark road @gcc_zone6 @CMOTamilnadu", Links: []string{fmt.Sprintf("https://nammatn.in/i/%d", id)}}}
	if _, err := s.RecordPost(ctx, id, socialReporter, "https://x.com/citizen_a/status/501", "initial"); err != nil {
		t.Fatal(err)
	}

	fb, err := s.Feedback(ctx, "new")
	if err != nil {
		t.Fatal(err)
	}
	if len(fb.Reports) != 4 {
		t.Fatalf("reports %+v", fb.Reports)
	}
	top := fb.Reports[0]
	if top.Handle != "KolathurMLA" || top.Users != 2 || top.Reports != 2 || len(top.SourceURLs) != 1 {
		t.Fatalf("grouping wrong: %+v", top)
	}
	added := map[string]XFeedbackTag{}
	for _, a := range fb.Added {
		added[a.Handle] = a
	}
	if added["gcc_zone6"].Times != 1 || added["CMOTamilnadu"].KnownAs == "" {
		t.Fatalf("added tags (post should override composer, known handles labelled): %+v", fb.Added)
	}
	for _, r := range fb.Reports {
		if r.Handle == "" && r.KnownAs != "" {
			t.Fatalf("empty handle labelled as a directory entry: %+v", r)
		}
	}
	if len(fb.Removed) != 1 || fb.Removed[0].Handle != "chennaicorp" || fb.Removed[0].Times != 1 || fb.Removed[0].Suggested != 1 {
		t.Fatalf("removed tags: %+v", fb.Removed)
	}

	// Accepting fills the unresolved MLA as a candidate (never verified).
	applied, err := s.ReviewFeedback(ctx, XFeedbackReview{IDs: top.IDs, Status: "accepted", ApplyAsCandidate: true}, socialAdminID)
	if err != nil || !applied {
		t.Fatalf("apply: %v %v", applied, err)
	}
	hs, _ := s.OfficialHandles(ctx)
	for _, h := range hs {
		if h.ACNumber == 14 && (h.Handle != "KolathurMLA" || h.Status != "candidate") {
			t.Fatalf("MLA not filled as candidate: %+v", h)
		}
	}
	fb, _ = s.Feedback(ctx, "new")
	if len(fb.Reports) != 3 {
		t.Fatalf("reviewed reports still listed as new: %d", len(fb.Reports))
	}
	// A later report never overwrites an existing handle.
	if err := s.SuggestHandle(ctx, id, socialAdminID, XHandleSuggestionInput{Kind: "missing", OfficeRole: "other", OfficeLabel: "Other", Handle: "y"}); err != nil {
		t.Fatal(err)
	}
}

func TestXVacantSeatTagsNoMLA(t *testing.T) {
	s := socialFixture(t)
	ctx := context.Background()
	verifiedMunicipalAgency(t, s)
	seedOfficials(t, s)
	id := socialIssue(t, s, "streetlights", true)
	if _, err := s.pool.Exec(ctx, `UPDATE assembly_constituencies SET mla_name='Vacant' WHERE id=1`); err != nil {
		t.Fatal(err)
	}
	tr, err := s.Tracker(ctx, id, socialReporter, false, "en")
	if err != nil || tr.Draft == nil {
		t.Fatalf("tracker: %v %+v", err, tr)
	}
	for _, a := range append(append([]XRecipient{}, tr.Authorities...), tr.Draft.Recipients...) {
		if a.Role == "mla" {
			t.Fatalf("vacant seat tagged an MLA: %+v", a)
		}
	}
	for _, m := range tr.Missing {
		if m.Role == "mla" {
			t.Fatalf("vacant seat asked for an MLA handle: %+v", m)
		}
	}
}
