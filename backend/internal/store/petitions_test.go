package store

import (
	"context"
	"errors"
	"fmt"
	"math/rand/v2"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

func TestPublicAuthorLabel(t *testing.T) {
	none := LabelDistrict{}
	for name, want := range map[string]string{
		"Kavitha R":                  "Kavitha",
		"R. Kavitha":                 "Kavitha",
		"K.S. RAVI KUMAR":            "Ravi",
		"kavitha":                    "Kavitha",
		"McDonald":                   "McDonald",
		"Dr Kavitha":                 "Kavitha",
		"Thiru. Murugan":             "Murugan",
		"திருமதி கவிதா":              "கவிதா",
		"கவிதா":                      "கவிதா",
		"கா. ரவி":                    "ரவி",
		"A Om":                       "Om", // nothing long enough: the longest token
		"a@example.com":              "Citizen",
		"Kavitha 98":                 "Citizen",
		"":                           "Citizen",
		"   ":                        "Citizen",
		"...":                        "Citizen",
		"Abcdefghijklmnopqrstuvwxyz": "Abcdefghijklmnopqrst",
	} {
		if got := PublicAuthorLabel(name, none, none); got.FirstName != want || got.Name != want {
			t.Errorf("PublicAuthorLabel(%q) = %q / %q, want %q", name, got.FirstName, got.Name, want)
		}
	}

	home := LabelDistrict{"Villupuram", "விழுப்புரம்"}
	other := LabelDistrict{"Chennai", "சென்னை"}
	got := PublicAuthorLabel("Kavitha R", home, other)
	if got.Name != "Kavitha · Villupuram" || got.DistrictLocal != "விழுப்புரம்" {
		t.Errorf("profile district: %+v", got)
	}
	if got := PublicAuthorLabel("Kavitha R", none, other); got.Name != "Kavitha · Chennai" {
		t.Errorf("petition district fallback: %+v", got)
	}
}

func TestPetitionMilestones(t *testing.T) {
	var m PetitionMilestones // defaults
	if got := m.reached(false, 24); got != 0 {
		t.Errorf("reached(24) = %d", got)
	}
	if got := m.reached(false, 25); got != 1 {
		t.Errorf("reached(25) = %d", got)
	}
	if got := m.reached(true, 99); got != 0 {
		t.Errorf("statewide reached(99) = %d", got)
	}
	next := func(statewide bool, level, count int) int {
		if n := m.next(statewide, level, count); n != nil {
			return *n
		}
		return 0
	}
	// A reached level stays reached after signatures are withdrawn.
	if got := next(false, 1, 24); got != 100 {
		t.Errorf("sticky next = %d, want 100", got)
	}
	if got := next(true, 0, 1); got != 100 {
		t.Errorf("statewide next = %d", got)
	}
	if got := next(false, 3, 600); got != 0 {
		t.Errorf("after the last level next = %d, want none", got)
	}
	m = PetitionMilestones{District: []int{3}}
	if got := next(false, 0, 1); got != 3 {
		t.Errorf("override next = %d", got)
	}
	if got := next(true, 0, 1); got != 100 {
		t.Errorf("unset statewide ladder = %d, want the default", got)
	}
}

// The G.O.(Ms) No.31 numbers are compared with the count, whatever the scope
// or the community goals reached.
func TestPetitionOfficialMarks(t *testing.T) {
	for count, want := range map[int][2]bool{
		0: {false, false}, 9999: {false, false}, 10000: {true, false},
		499999: {true, false}, 500000: {true, true}, 2000000: {true, true},
	} {
		got := petitionOfficialMarks(count)
		if len(got) != 2 || got[0].Signatures != 10000 || got[1].Signatures != 500000 ||
			got[0].Reached != want[0] || got[1].Reached != want[1] {
			t.Errorf("petitionOfficialMarks(%d) = %+v", count, got)
		}
	}
}

// A community goal is NammaTN's own: the notice never says a response was
// requested, and says nothing went to the Government.
func TestMilestoneNoticeWording(t *testing.T) {
	n := milestoneNotice(4, "Open libraries on Sundays", 25, PetitionResponseRequested)
	if n.Title != "Goal reached: Open libraries on Sundays" || n.TitleTa != "இலக்கு எட்டப்பட்டது: Open libraries on Sundays" {
		t.Errorf("title = %q / %q", n.Title, n.TitleTa)
	}
	if !strings.HasPrefix(n.Body, "25 people signed.") || !strings.Contains(n.Body, "Nothing is sent to the Government") ||
		!strings.Contains(n.BodyTa, "அரசுக்கு எதுவும் அனுப்பப்படுவதில்லை") {
		t.Errorf("body = %q / %q", n.Body, n.BodyTa)
	}
	for _, status := range []string{PetitionResponseRequested, PetitionReplied, PetitionAccepted} {
		n := milestoneNotice(4, "x", 1, status)
		all := n.Title + n.TitleTa + n.Body + n.BodyTa
		if strings.Contains(strings.ToLower(all), "response requested") || strings.Contains(all, "பதில் கோரப்பட்டுள்ளது") {
			t.Errorf("%s: %q", status, all)
		}
	}
	if n := milestoneNotice(4, "x", 1, PetitionReplied); n.Title != "More signatures: x" || !strings.HasPrefix(n.Body, "1 person signed.") {
		t.Errorf("answered: %+v", n)
	}
}

func TestPetitionIndexable(t *testing.T) {
	title := "Public library needed"
	body := strings.TrimSpace(strings.Repeat("reading ", 20))
	if !petitionIndexable("published", title, body) {
		t.Fatal("want indexable")
	}
	for name, ok := range map[string]bool{
		"hidden":      petitionIndexable("hidden", title, body),
		"short title": petitionIndexable("published", "Library needed", body),
		"19 words":    petitionIndexable("published", title, strings.TrimSpace(strings.Repeat("reading ", 19))),
		"few letters": petitionIndexable("published", title, strings.TrimSpace(strings.Repeat("ab ", 20))),
	} {
		if ok {
			t.Errorf("%s: want not indexable", name)
		}
	}
}

// refusedTrigramDB refuses CREATE EXTENSION and reports the extension absent.
type refusedTrigramDB struct{ statements []string }

func (d *refusedTrigramDB) Exec(_ context.Context, sql string, _ ...any) (pgconn.CommandTag, error) {
	d.statements = append(d.statements, sql)
	return pgconn.CommandTag{}, errors.New("permission denied to create extension")
}

func (d *refusedTrigramDB) QueryRow(context.Context, string, ...any) pgx.Row { return falseRow{} }

type falseRow struct{}

func (falseRow) Scan(dest ...any) error {
	*(dest[0].(*bool)) = false
	return nil
}

func TestEnsureTrigramSurvivesRefusal(t *testing.T) {
	db := &refusedTrigramDB{}
	s := &ParticipationStore{}
	s.ensureTrigram(context.Background(), db)
	if s.trigramOK {
		t.Fatal("trigramOK = true with pg_trgm refused")
	}
	if len(db.statements) != 1 {
		t.Fatalf("must not build the index without the extension: %v", db.statements)
	}
}

type petitionFixture struct {
	t    *testing.T
	pool *pgxpool.Pool
	s    *ParticipationStore
	word string // letters only, unique per run, to scope searches
}

func newPetitionFixture(t *testing.T) *petitionFixture {
	t.Helper()
	pool := testPool(t)
	// Petition reads join departments, which boots first.
	if err := NewDepartmentStore(pool).EnsureSchema(context.Background()); err != nil {
		t.Fatalf("departments schema: %v", err)
	}
	s := NewParticipationStore(pool)
	for range 2 { // EnsureSchema must be repeatable
		if err := s.EnsureSchema(context.Background()); err != nil {
			t.Fatalf("schema: %v", err)
		}
	}
	word := []byte("zz")
	for range 10 {
		word = append(word, byte('a'+rand.IntN(26)))
	}
	f := &petitionFixture{t: t, pool: pool, s: s, word: string(word)}
	t.Cleanup(func() {
		ctx := context.Background()
		_, _ = pool.Exec(ctx, `DELETE FROM proposals WHERE title LIKE '%' || $1 || '%'`, f.word)
		_, _ = pool.Exec(ctx, `DELETE FROM users WHERE email LIKE $1 || '%'`, f.word)
	})
	return f
}

// user is an account a month old, so the review gate's new-account rule
// leaves its posts alone; newUser is one made just now.
func (f *petitionFixture) user(name string) string {
	f.t.Helper()
	return f.userAged(name, "30 days")
}

func (f *petitionFixture) newUser(name string) string {
	f.t.Helper()
	return f.userAged(name, "0 seconds")
}

func (f *petitionFixture) userAged(name, age string) string {
	f.t.Helper()
	var id string
	if err := f.pool.QueryRow(context.Background(),
		`INSERT INTO users (email, display_name, created_at)
		 VALUES ($1 || gen_random_uuid()::text || '@example.com', $2, now() - $3::interval) RETURNING id`,
		f.word, name, age).Scan(&id); err != nil {
		f.t.Fatalf("user: %v", err)
	}
	return id
}

func (f *petitionFixture) petition(author, title string) int {
	f.t.Helper()
	p, err := f.s.CreateProposal(context.Background(), CreateProposalInput{Title: title + " " + f.word, AuthorID: author})
	if err != nil {
		f.t.Fatalf("create: %v", err)
	}
	return p.ID
}

func (f *petitionFixture) exec(sql string, args ...any) {
	f.t.Helper()
	if _, err := f.pool.Exec(context.Background(), sql, args...); err != nil {
		f.t.Fatalf("exec: %v", err)
	}
}

func (f *petitionFixture) sign(id int, user string, signed bool) *PetitionSignResult {
	f.t.Helper()
	r, err := f.s.SetSignature(context.Background(), id, user, signed)
	if err != nil {
		f.t.Fatalf("sign: %v", err)
	}
	return r
}

func TestPetitionDisplayStatusMatchesSQL(t *testing.T) {
	pool := testPool(t)
	now := time.Now()
	seen := map[string]bool{}
	for _, visibility := range []string{"published", "hidden", "merged"} {
		for _, status := range []string{"under_review", "accepted", "implemented", "declined"} {
			for _, response := range []string{"", "We will look."} {
				for _, at := range []*time.Time{nil, &now} {
					var got string
					if err := pool.QueryRow(context.Background(), `SELECT `+petitionDisplayStatusSQL+`
						FROM (SELECT $1::text AS visibility, $2::text AS status, $3::text AS response,
						             $4::timestamptz AS milestone_at) p`,
						visibility, status, response, at).Scan(&got); err != nil {
						t.Fatalf("sql: %v", err)
					}
					want := petitionDisplayStatus(visibility, status, response, at)
					if got != want {
						t.Errorf("%s/%s/%q/%v: SQL %q, Go %q", visibility, status, response, at != nil, got, want)
					}
					seen[want] = true
				}
			}
		}
	}
	if len(seen) != len(petitionStatuses) {
		t.Errorf("statuses covered: %v", seen)
	}
}

func TestSetSignature(t *testing.T) {
	f := newPetitionFixture(t)
	ctx := context.Background()
	// districts must exist before this schema runs.
	f.exec(`SELECT id FROM districts LIMIT 1`)
	author := f.user("Kavitha R")
	id := f.petition(author, "Public library needed")
	users := make([]string, 27)
	for i := range users {
		users[i] = f.user("Signer")
	}
	var before time.Time
	if err := f.pool.QueryRow(ctx, `SELECT updated_at FROM proposals WHERE id=$1`, id).Scan(&before); err != nil {
		t.Fatal(err)
	}

	r := f.sign(id, users[0], true)
	r = f.sign(id, users[0], true)
	if r.SignatureCount != 1 || !r.Signed || r.DisplayStatus != PetitionGathering || r.NextMilestone == nil || *r.NextMilestone != 25 {
		t.Fatalf("signing twice: %+v", r)
	}
	for _, u := range users[1:24] {
		r = f.sign(id, u, true)
	}
	var after time.Time
	if err := f.pool.QueryRow(ctx, `SELECT updated_at FROM proposals WHERE id=$1`, id).Scan(&after); err != nil {
		t.Fatal(err)
	}
	if r.SignatureCount != 24 || r.MilestoneReached || !after.Equal(before) {
		t.Fatalf("24 signatures: %+v, updated_at moved=%v", r, !after.Equal(before))
	}

	// Two signers race across the milestone: exactly one crosses it.
	var wg sync.WaitGroup
	results := make([]*PetitionSignResult, 2)
	errs := make([]error, 2)
	for i := range 2 {
		wg.Go(func() { results[i], errs[i] = f.s.SetSignature(ctx, id, users[24+i], true) })
	}
	wg.Wait()
	if errs[0] != nil || errs[1] != nil {
		t.Fatalf("concurrent: %v %v", errs[0], errs[1])
	}
	counts := []int{results[0].SignatureCount, results[1].SignatureCount}
	slices.Sort(counts)
	if !slices.Equal(counts, []int{25, 26}) || results[0].MilestoneReached == results[1].MilestoneReached {
		t.Fatalf("concurrent: counts %v, reached %v %v", counts, results[0].MilestoneReached, results[1].MilestoneReached)
	}
	p, err := f.s.GetPetition(ctx, id, users[0], false)
	if err != nil {
		t.Fatal(err)
	}
	if p.DisplayStatus != PetitionResponseRequested || p.MilestoneAt == nil || !p.Signed || p.Mine || !p.UpdatedAt.After(before) {
		t.Fatalf("after the milestone: %+v", p)
	}
	reachedAt := *p.MilestoneAt

	// Withdrawing keeps the milestone.
	for _, u := range users[:3] {
		r = f.sign(id, u, false)
	}
	r = f.sign(id, users[0], false)
	if r.SignatureCount != 23 || r.Signed || r.DisplayStatus != PetitionResponseRequested || *r.NextMilestone != 100 {
		t.Fatalf("after withdrawing: %+v", r)
	}
	// Signing back past 25 is not a new milestone.
	for _, u := range users[:3] {
		r = f.sign(id, u, true)
		if r.MilestoneReached {
			t.Fatalf("milestone crossed twice: %+v", r)
		}
	}
	if p, err = f.s.GetPetition(ctx, id, "", false); err != nil || !p.MilestoneAt.Equal(reachedAt) {
		t.Fatalf("milestone_at moved: %v %v", p, err)
	}

	// A count left high (a deleted account's vote cascaded away) heals.
	f.exec(`DELETE FROM users WHERE id=$1`, users[5])
	if r = f.sign(id, users[0], true); r.SignatureCount != 25 {
		t.Fatalf("recount = %d, want 25", r.SignatureCount)
	}

	// The legacy toggle goes through the same path.
	v, err := f.s.ToggleUpvote(ctx, id, users[0])
	if err != nil || v.Voted || v.Upvotes != 24 {
		t.Fatalf("toggle off: %+v %v", v, err)
	}
	v, err = f.s.ToggleUpvote(ctx, id, users[0])
	if err != nil || !v.Voted || v.Upvotes != 25 {
		t.Fatalf("toggle on: %+v %v", v, err)
	}

	for name, c := range map[string]struct {
		sql  string
		want error
	}{
		"declined":    {`UPDATE proposals SET status='declined' WHERE id=$1`, ErrPetitionClosed},
		"implemented": {`UPDATE proposals SET status='implemented' WHERE id=$1`, ErrPetitionClosed},
		"merged":      {`UPDATE proposals SET status='under_review', visibility='merged' WHERE id=$1`, ErrPetitionClosed},
		"hidden":      {`UPDATE proposals SET visibility='hidden' WHERE id=$1`, ErrNotFound},
	} {
		f.exec(c.sql, id)
		for _, signed := range []bool{true, false} {
			if _, err := f.s.SetSignature(ctx, id, users[0], signed); !errors.Is(err, c.want) {
				t.Errorf("%s: %v, want %v", name, err, c.want)
			}
		}
		f.exec(`UPDATE proposals SET status='under_review', visibility='published' WHERE id=$1`, id)
	}
	if _, err := f.s.SetSignature(ctx, 2_000_000_000, users[0], true); !errors.Is(err, ErrNotFound) {
		t.Errorf("missing petition: %v", err)
	}
	for _, status := range []string{"accepted", "under_review"} {
		f.exec(`UPDATE proposals SET status=$2, response='Noted.' WHERE id=$1`, id, status)
		f.sign(id, users[0], true)
	}
}

func TestPetitionReads(t *testing.T) {
	f := newPetitionFixture(t)
	ctx := context.Background()
	var districtID int
	var district, districtLocal string
	if err := f.pool.QueryRow(ctx, `SELECT id, name, COALESCE(name_local,'') FROM districts ORDER BY id LIMIT 1`).Scan(&districtID, &district, &districtLocal); err != nil {
		t.Fatalf("district: %v", err)
	}
	base, err := f.s.ListPetitions(ctx, PetitionFilter{})
	if err != nil {
		t.Fatalf("list: %v", err)
	}

	author, other := f.user("Kavitha R"), f.user("Ravi")
	placed := f.petition(author, "Placed library petition")
	wide := f.petition(other, "Statewide water petition")
	replied := f.petition(other, "Replied bus petition")
	hidden := f.petition(author, "Hidden road petition")
	merged := f.petition(author, "Merged road petition")
	f.exec(`UPDATE proposals SET district_id=$2, area='Call 9488253981',
		body='Write to someone@example.com or 94882 53981 about it' WHERE id=$1`, placed, districtID)
	f.exec(`UPDATE proposals SET statewide=true WHERE id=$1`, wide)
	f.exec(`UPDATE proposals SET response='Noted, ring +91 94882-53981', responded_at=now() WHERE id=$1`, replied)
	f.exec(`UPDATE proposals SET visibility='hidden', hidden_reason='vague' WHERE id=$1`, hidden)
	f.exec(`UPDATE proposals SET visibility='merged', merged_into_id=$2 WHERE id=$1`, merged, placed)
	f.sign(wide, author, true)
	f.sign(wide, other, true)
	f.sign(replied, author, true)

	list := func(filter PetitionFilter) []int {
		t.Helper()
		if filter.Query == "" {
			filter.Query = f.word
		}
		page, err := f.s.ListPetitions(ctx, filter)
		if err != nil {
			t.Fatalf("list %+v: %v", filter, err)
		}
		ids := []int{}
		for _, p := range page.Items {
			ids = append(ids, p.ID)
		}
		if page.Total != len(ids) && page.Total <= page.PageSize {
			t.Fatalf("total %d, items %v", page.Total, ids)
		}
		return ids
	}
	eq := func(what string, got []int, want ...int) {
		t.Helper()
		if !slices.Equal(got, want) {
			t.Errorf("%s = %v, want %v", what, got, want)
		}
	}
	eq("top", list(PetitionFilter{}), wide, replied, placed)
	eq("new", list(PetitionFilter{Sort: "new"}), replied, wide, placed)
	// Gaps: placed 25, replied 24, statewide 98.
	eq("near", list(PetitionFilter{Sort: "near"}), replied, placed, wide)
	f.exec(`UPDATE proposals SET status='declined' WHERE id=$1`, replied)
	eq("near with a closed one", list(PetitionFilter{Sort: "near"}), placed, wide, replied)
	f.exec(`UPDATE proposals SET status='under_review' WHERE id=$1`, replied)
	eq("status", list(PetitionFilter{Status: PetitionReplied}), replied)
	eq("district", list(PetitionFilter{DistrictID: districtID}), placed)
	eq("statewide", list(PetitionFilter{Statewide: true}), wide)
	eq("mine", list(PetitionFilter{Mine: true, ViewerID: author, Sort: "new"}), hidden, placed)
	eq("escaped wildcard", list(PetitionFilter{Query: "%" + f.word}))
	eq("phone search", list(PetitionFilter{Query: "94882"}))
	eq("email search", list(PetitionFilter{Query: "someone@"}))
	if _, err := f.s.ListPetitions(ctx, PetitionFilter{Status: "under_review"}); !errors.Is(err, ErrInvalidPetitionStatus) {
		t.Errorf("status filter must be derived: %v", err)
	}

	page, err := f.s.ListPetitions(ctx, PetitionFilter{Query: f.word, ViewerID: author, Page: 2, PageSize: 7})
	if err != nil || page.PageSize != 12 || page.Page != 2 || page.Total != 3 || len(page.Items) != 0 {
		t.Fatalf("page 2: %+v %v", page, err)
	}
	s := page.Summary
	if s.Petitions-base.Summary.Petitions != 3 || s.Signatures-base.Summary.Signatures != 3 || s.Replied-base.Summary.Replied != 1 ||
		s.Answered-base.Summary.Answered != 1 {
		t.Errorf("summary %+v, was %+v", s, base.Summary)
	}

	page, err = f.s.ListPetitions(ctx, PetitionFilter{Query: f.word, ViewerID: author})
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range page.Items {
		all := fmt.Sprintf("%s %s %s %s", p.Title, p.Body, p.Area, p.Response)
		if strings.Contains(all, "53981") || strings.Contains(all, "@") {
			t.Errorf("contact details published: %q", all)
		}
		if len(p.OfficialMarks) != 2 || p.OfficialMarks[0] != (PetitionOfficialMark{10000, false}) ||
			p.OfficialMarks[1] != (PetitionOfficialMark{500000, false}) {
			t.Errorf("official marks(%d) = %+v", p.ID, p.OfficialMarks)
		}
		if p.Signed != (p.ID != placed) {
			t.Errorf("signed(%d) = %v", p.ID, p.Signed)
		}
		if p.ID == placed {
			if !p.Mine || p.AuthorName != "Kavitha · "+district || p.AuthorDistrictLocal != districtLocal ||
				p.DistrictName != district || *p.DistrictID != districtID {
				t.Errorf("placed: %+v", p)
			}
		}
	}

	for _, viewer := range []struct {
		id    string
		admin bool
		found bool
	}{{"", false, false}, {other, false, false}, {author, false, true}, {other, true, true}} {
		p, err := f.s.GetPetition(ctx, hidden, viewer.id, viewer.admin)
		if viewer.found != (err == nil) {
			t.Fatalf("hidden for %+v: %v", viewer, err)
		}
		if !viewer.found && !errors.Is(err, ErrNotFound) {
			t.Fatalf("hidden: %v", err)
		}
		if viewer.found && (p.HiddenReason != "vague" || p.DisplayStatus != PetitionHidden || p.NextMilestone != nil || p.Indexable) {
			t.Fatalf("hidden: %+v", p)
		}
	}
	p, err := f.s.GetPetition(ctx, merged, "", false)
	if err != nil || p.Title != "" || p.Body != "" || p.MergedIntoID == nil || *p.MergedIntoID != placed || p.DisplayStatus != PetitionMerged {
		t.Fatalf("merged: %+v %v", p, err)
	}

	legacy, err := f.s.ListProposals(ctx, "", "", "", author)
	if err != nil {
		t.Fatal(err)
	}
	ids := map[int]Proposal{}
	for _, v := range legacy {
		ids[v.ID] = v
	}
	if _, ok := ids[hidden]; ok {
		t.Error("legacy list shows a hidden idea")
	}
	if _, ok := ids[merged]; ok {
		t.Error("legacy list shows a merged idea")
	}
	if v := ids[wide]; !v.Voted || v.Upvotes != 2 || v.AuthorName != "Ravi" {
		t.Errorf("legacy row: %+v", v)
	}
	if v := ids[replied]; strings.Contains(v.Response, "53981") {
		t.Errorf("legacy response: %q", v.Response)
	}
}

func TestConsultationCommentNamesAreFirstNames(t *testing.T) {
	f := newPetitionFixture(t)
	ctx := context.Background()
	named, emailed := f.user("Kavitha Raman"), f.user("someone@example.com")
	c, err := f.s.CreateConsultation(ctx, CreateConsultationInput{Title: "Consultation " + f.word})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _, _ = f.pool.Exec(ctx, `DELETE FROM consultations WHERE id=$1`, c.ID) })
	for _, u := range []string{named, emailed} {
		if _, err := f.s.RespondConsultation(ctx, c.ID, u, "support", "call 9488253981"); err != nil {
			t.Fatal(err)
		}
	}
	d, err := f.s.GetConsultation(ctx, c.ID, "")
	if err != nil {
		t.Fatal(err)
	}
	names := []string{}
	for _, cm := range d.Comments {
		names = append(names, cm.UserName)
		if strings.Contains(cm.Comment, "9488253981") {
			t.Errorf("comment not masked: %q", cm.Comment)
		}
	}
	slices.Sort(names)
	if !slices.Equal(names, []string{"Citizen", "Kavitha"}) {
		t.Errorf("names = %v", names)
	}
}
