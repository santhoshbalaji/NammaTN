package store

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

func TestIssueTitleFromAnswers(t *testing.T) {
	for name, tc := range map[string]struct {
		slug  string
		attrs map[string]any
		place string
		want  string
	}{
		"road":            {"roads-potholes", map[string]any{"damageType": "Pothole", "roadClass": "Village / panchayat road"}, "Omalur", "Pothole – village / panchayat road, Omalur"},
		"no road class":   {"roads-potholes", map[string]any{"damageType": "Broken pavement / shoulder"}, "", "Broken pavement / shoulder"},
		"problem unknown": {"roads-potholes", map[string]any{"roadClass": "State highway"}, "Omalur", ""},
		"named lake":      {"water-bodies", map[string]any{"issueType": "Illegal dumping", "waterbodyName": "Kallapuliyur", "waterbodyType": "Lake"}, "Mailam", "Illegal dumping – Kallapuliyur, Mailam"},
		"prefixed":        {"stray-animals", map[string]any{"animalType": "Dog"}, "", "Stray animals – dog"},
		"other":           {"public-safety-hazards", map[string]any{"hazardType": "Other"}, "", ""},
		"not sure":        {"flooding-drainage", map[string]any{"cause": "Not sure"}, "", ""},
		"no rule":         {"public-health", map[string]any{"facility": "GH"}, "", ""},
		"confidential":    {"women-safety", map[string]any{"incidentType": "Stalking"}, "", ""},
	} {
		if got := issueTitleFromAnswers(tc.slug, tc.attrs, tc.place); got != tc.want {
			t.Errorf("%s: %q, want %q", name, got, tc.want)
		}
	}
	// Every key a rule reads must exist in the category's form.
	for slug, rule := range autoTitleRules {
		for _, key := range append([]string{rule.problem}, rule.context...) {
			if !slices.ContainsFunc(categoryFields[slug], func(f CategoryField) bool { return f.Key == key }) {
				t.Errorf("%s has no field %q", slug, key)
			}
		}
	}
}

func TestIsAutoTitle(t *testing.T) {
	for title, want := range map[string]bool{
		"Roads & Potholes":           true,
		"Roads & Potholes — Omalur":  true,
		"Roads & Potholes — my road": false,
		"Pothole":                    false,
		"":                           false,
	} {
		if got := isAutoTitle(title, "Roads & Potholes", "Omalur"); got != want {
			t.Errorf("%q: %v", title, got)
		}
	}
}

type reviewFixture struct {
	t     *testing.T
	pool  *pgxpool.Pool
	s     *IssueStore
	admin string
}

func newReviewFixture(t *testing.T) *reviewFixture {
	t.Helper()
	pool := testPool(t)
	s := NewIssueStore(pool)
	for range 2 { // must be repeatable
		if err := s.ensureReviewSchema(context.Background()); err != nil {
			t.Fatalf("schema: %v", err)
		}
	}
	f := &reviewFixture{t: t, pool: pool, s: s}
	f.admin = f.user("admin")
	return f
}

func (f *reviewFixture) user(name string) string {
	f.t.Helper()
	var id string
	if err := f.pool.QueryRow(context.Background(), `INSERT INTO users (email, password_hash, display_name)
		VALUES ('review-' || $1 || '@test.local', 'x', $1)
		ON CONFLICT (email) DO UPDATE SET display_name = EXCLUDED.display_name RETURNING id::text`, name).Scan(&id); err != nil {
		f.t.Fatalf("user: %v", err)
	}
	return id
}

func (f *reviewFixture) issue(in CreateIssueInput) int {
	f.t.Helper()
	if in.CategorySlug == "" {
		in.CategorySlug = "other"
	}
	if in.Title == "" {
		in.Title = "Broken bench"
	}
	in.IsPublic = !SensitiveCategory(in.CategorySlug)
	id, err := f.s.Create(context.Background(), in)
	if err != nil {
		f.t.Fatalf("create: %v", err)
	}
	f.t.Cleanup(func() { _ = f.s.Delete(context.Background(), id) })
	return id
}

func (f *reviewFixture) get(id int) *IssueDetail {
	f.t.Helper()
	d, err := f.s.Get(context.Background(), id, "")
	if err != nil {
		f.t.Fatalf("get: %v", err)
	}
	return d
}

func (f *reviewFixture) follows(id int, user string) bool {
	f.t.Helper()
	d, err := f.s.Get(context.Background(), id, user)
	if err != nil {
		f.t.Fatalf("get: %v", err)
	}
	return d.IsFollowing
}

func TestIssueDuplicateLinkAndUndo(t *testing.T) {
	f := newReviewFixture(t)
	ctx := context.Background()
	anna, bala, chitra, deepa := f.user("anna"), f.user("bala"), f.user("chitra"), f.user("deepa")
	orig := f.issue(CreateIssueInput{ReporterID: anna})
	dup := f.issue(CreateIssueInput{ReporterID: bala})
	older := f.issue(CreateIssueInput{})

	// Chitra backs only the duplicate; Deepa already backs both; Anna, who filed
	// the original, confirmed the duplicate.
	for _, v := range []struct {
		id   int
		user string
	}{{dup, chitra}, {dup, deepa}, {orig, deepa}, {dup, anna}} {
		if _, err := f.s.Vote(ctx, v.id, v.user, "report", "confirm"); err != nil {
			t.Fatalf("vote: %v", err)
		}
	}
	if err := f.s.MarkIssueDuplicate(ctx, older, dup, f.admin); err != nil {
		t.Fatalf("link older: %v", err)
	}
	for range 2 { // repeating the link is harmless
		if err := f.s.MarkIssueDuplicate(ctx, dup, orig, f.admin); err != nil {
			t.Fatalf("link: %v", err)
		}
	}

	d := f.get(dup)
	if d.IsPublic || !d.VisibilityLocked || d.DuplicateOfID != orig {
		t.Errorf("duplicate = public %v, locked %v, of %d", d.IsPublic, d.VisibilityLocked, d.DuplicateOfID)
	}
	if got := f.get(older).DuplicateOfID; got != orig {
		t.Errorf("a chain must lead to the original, got %d", got)
	}
	if got := f.get(orig).ReportConfirms; got != 2 {
		t.Errorf("confirms = %d, want 2 (Deepa and Chitra, never the original's own reporter)", got)
	}
	if !f.follows(orig, bala) || !f.follows(orig, chitra) {
		t.Error("the duplicate's reporter and supporters must follow the original")
	}
	var replies int
	if err := f.pool.QueryRow(ctx, `SELECT count(*) FROM issue_updates WHERE issue_id = $1 AND official_kind = 'platform'`, dup).Scan(&replies); err != nil || replies != 1 {
		t.Errorf("replies = %d, %v", replies, err)
	}

	// Publishing it from the page undoes everything the link added, and only that.
	if err := f.s.AdminSetVisibility(ctx, dup, true, f.admin); err != nil {
		t.Fatalf("publish: %v", err)
	}
	d = f.get(dup)
	if !d.IsPublic || d.VisibilityLocked || d.DuplicateOfID != 0 {
		t.Errorf("after undo = public %v, locked %v, of %d", d.IsPublic, d.VisibilityLocked, d.DuplicateOfID)
	}
	if got := f.get(orig).ReportConfirms; got != 1 {
		t.Errorf("confirms after undo = %d, want 1", got)
	}
	if f.follows(orig, bala) || !f.follows(orig, deepa) {
		t.Error("undo must remove only the followers it added")
	}
	if got := f.get(older).DuplicateOfID; got != dup {
		t.Errorf("older leads to %d after undo, want %d", got, dup)
	}
}

func TestIssueDuplicateRefusals(t *testing.T) {
	f := newReviewFixture(t)
	ctx := context.Background()
	a, b := f.issue(CreateIssueInput{}), f.issue(CreateIssueInput{})
	secret := f.issue(CreateIssueInput{CategorySlug: "women-safety", Title: "x"})
	var review IssueReviewError
	for name, pair := range map[string][2]int{"itself": {a, a}, "to confidential": {a, secret}, "from confidential": {secret, a}} {
		if err := f.s.MarkIssueDuplicate(ctx, pair[0], pair[1], f.admin); !errors.As(err, &review) {
			t.Errorf("%s: %v", name, err)
		}
	}
	if err := f.s.MarkIssueDuplicate(ctx, a, 1<<30, f.admin); !errors.Is(err, ErrIssueNotFound) {
		t.Errorf("unknown original: %v", err)
	}
	if err := f.s.AdminSetVisibility(ctx, b, false, f.admin); err != nil {
		t.Fatal(err)
	}
	if err := f.s.MarkIssueDuplicate(ctx, a, b, f.admin); !errors.As(err, &review) {
		t.Errorf("hidden original: %v", err)
	}
}

func TestNeedsDetails(t *testing.T) {
	f := newReviewFixture(t)
	ctx := context.Background()
	anna, other := f.user("anna"), f.user("bala")
	id := f.issue(CreateIssueInput{ReporterID: anna})
	if err := f.s.SetNeedsDetails(ctx, id, true, true, f.admin); err != nil {
		t.Fatalf("mark: %v", err)
	}
	if d := f.get(id); d.IsPublic || !d.NeedsDetails || !d.VisibilityLocked {
		t.Fatalf("marked = %v %v %v", d.IsPublic, d.NeedsDetails, d.VisibilityLocked)
	}
	add := func(user, body, photo string) *IssueDetail {
		t.Helper()
		if _, err := f.s.AddUpdate(ctx, AddUpdateInput{IssueID: id, UserID: user, Body: body, PhotoURL: photo}); err != nil {
			t.Fatalf("update: %v", err)
		}
		return f.get(id)
	}
	if d := add(anna, "ok", ""); d.IsPublic {
		t.Error("two letters are not details")
	}
	if d := add(other, "The drain near the bus stand is blocked", ""); d.IsPublic {
		t.Error("only the reporter's own details put it back")
	}
	if d := add(anna, "The drain near the bus stand is blocked", ""); !d.IsPublic || d.NeedsDetails || d.VisibilityLocked {
		t.Errorf("answered = %v %v %v", d.IsPublic, d.NeedsDetails, d.VisibilityLocked)
	}

	// A report a moderator hid stays hidden whatever its reporter adds.
	if err := f.s.AdminSetVisibility(ctx, id, false, f.admin); err != nil {
		t.Fatal(err)
	}
	if err := f.s.SetNeedsDetails(ctx, id, true, true, f.admin); err != nil {
		t.Fatal(err)
	}
	if d := add(anna, "It is the drain opposite the bus stand", ""); d.IsPublic || d.NeedsDetails {
		t.Errorf("moderated = public %v, needs %v", d.IsPublic, d.NeedsDetails)
	}
}

func TestCorrectIssue(t *testing.T) {
	f := newReviewFixture(t)
	ctx := context.Background()
	type ac struct {
		id, district int
		name         string
	}
	var acs []ac
	rows, err := f.pool.Query(ctx, `SELECT DISTINCT ON (district_id) id, district_id, name FROM assembly_constituencies
		WHERE district_id IS NOT NULL ORDER BY district_id, id LIMIT 2`)
	if err != nil {
		t.Fatal(err)
	}
	for rows.Next() {
		var a ac
		if err := rows.Scan(&a.id, &a.district, &a.name); err != nil {
			t.Fatal(err)
		}
		acs = append(acs, a)
	}
	if len(acs) < 2 {
		t.Skip("needs two seeded constituencies in different districts")
	}
	slug := func(v string) *string { return &v }
	var review IssueReviewError

	// The app's title follows the category and place; the routing follows too.
	id := f.issue(CreateIssueInput{Title: "Street Lights — " + acs[0].name, CategorySlug: "streetlights", AcID: acs[0].id})
	d, err := f.s.CorrectIssue(ctx, id, IssueCorrection{CategorySlug: slug("electricity"), AcID: &acs[1].id}, f.admin)
	if err != nil {
		t.Fatalf("correct: %v", err)
	}
	if d.CategorySlug != "electricity" || d.DistrictID != acs[1].district || d.AcID != acs[1].id || d.DepartmentSlug != "energy" ||
		!strings.HasSuffix(d.Title, " — "+acs[1].name) || strings.HasPrefix(d.Title, "Street") {
		t.Errorf("corrected = %q %s %s district %d ac %d", d.Title, d.CategorySlug, d.DepartmentSlug, d.DistrictID, d.AcID)
	}

	// A department somebody chose is kept; the reporter's title always is.
	id = f.issue(CreateIssueInput{Title: "Lamp post leaning", CategorySlug: "streetlights", AcID: acs[0].id, DepartmentSlug: "highways"})
	if d, err = f.s.CorrectIssue(ctx, id, IssueCorrection{CategorySlug: slug("electricity")}, f.admin); err != nil {
		t.Fatal(err)
	}
	if d.DepartmentSlug != "highways" || d.Title != "Lamp post leaning" {
		t.Errorf("kept = %s %q", d.DepartmentSlug, d.Title)
	}
	if _, err := f.s.CorrectIssue(ctx, id, IssueCorrection{AutoTitle: true}, f.admin); !errors.As(err, &review) {
		t.Errorf("a written title: %v", err)
	}

	for name, c := range map[string]IssueCorrection{
		"nothing":          {},
		"two places":       {PlaceFromGPS: true, DropGPS: true},
		"no GPS":           {PlaceFromGPS: true},
		"unknown category": {CategorySlug: slug("nope")},
		"confidential":     {CategorySlug: slug("women-safety")},
	} {
		if _, err := f.s.CorrectIssue(ctx, id, c, f.admin); !errors.As(err, &review) {
			t.Errorf("%s: %v", name, err)
		}
	}
	var unknown ErrUnknownDepartment
	if _, err := f.s.CorrectIssue(ctx, id, IssueCorrection{DepartmentSlug: slug("nope")}, f.admin); !errors.As(err, &unknown) {
		t.Errorf("unknown department: %v", err)
	}
}

func TestCreateImprovesAppTitle(t *testing.T) {
	f := newReviewFixture(t)
	ctx := context.Background()
	var category string
	if err := f.pool.QueryRow(ctx, `SELECT name FROM issue_categories WHERE slug = 'roads-potholes'`).Scan(&category); err != nil {
		t.Fatal(err)
	}
	attrs := map[string]any{"damageType": "Pothole", "roadClass": "State highway"}
	if got := f.get(f.issue(CreateIssueInput{Title: category, CategorySlug: "roads-potholes", Attributes: attrs})).Title; got != "Pothole – state highway" {
		t.Errorf("app title = %q", got)
	}
	if got := f.get(f.issue(CreateIssueInput{Title: "Big hole", CategorySlug: "roads-potholes", Attributes: attrs})).Title; got != "Big hole" {
		t.Errorf("reporter title = %q", got)
	}
}

// TestCorrectPlaceFromGPS draws a square at sea as one constituency's boundary, so
// no seeded polygon can interfere.
func TestCorrectPlaceFromGPS(t *testing.T) {
	f := newReviewFixture(t)
	ctx := context.Background()
	var wrongAC, rightAC, rightDistrict int
	if err := f.pool.QueryRow(ctx, `SELECT a.id, b.id, b.district_id FROM assembly_constituencies a, assembly_constituencies b
		WHERE a.district_id IS NOT NULL AND b.district_id IS NOT NULL AND a.district_id <> b.district_id
		  AND a.geom IS NULL AND b.geom IS NULL ORDER BY a.id, b.id LIMIT 1`).Scan(&wrongAC, &rightAC, &rightDistrict); err != nil {
		t.Skipf("needs two seeded constituencies without boundaries: %v", err)
	}
	const square = `ST_Multi(ST_MakeEnvelope(81.0, 6.0, 81.1, 6.1, 4326))`
	t.Cleanup(func() {
		_, _ = f.pool.Exec(context.Background(), `UPDATE assembly_constituencies SET geom = NULL WHERE id = $1`, rightAC)
		_, _ = f.pool.Exec(context.Background(), `UPDATE districts SET geom = NULL WHERE id = $1`, rightDistrict)
	})
	for query, id := range map[string]int{
		`UPDATE assembly_constituencies SET geom = ` + square + ` WHERE id = $1`: rightAC,
		`UPDATE districts SET geom = ` + square + ` WHERE id = $1`:               rightDistrict,
	} {
		if _, err := f.pool.Exec(ctx, query, id); err != nil {
			t.Fatal(err)
		}
	}
	at := CreateIssueInput{AcID: wrongAC, Latitude: 6.05, Longitude: 81.05}

	d, err := f.s.CorrectIssue(ctx, f.issue(at), IssueCorrection{PlaceFromGPS: true}, f.admin)
	if err != nil {
		t.Fatalf("from GPS: %v", err)
	}
	if d.AcID != rightAC || d.DistrictID != rightDistrict || d.Latitude == 0 {
		t.Errorf("from GPS = ac %d district %d lat %v", d.AcID, d.DistrictID, d.Latitude)
	}

	if d, err = f.s.CorrectIssue(ctx, f.issue(at), IssueCorrection{DropGPS: true}, f.admin); err != nil {
		t.Fatalf("drop GPS: %v", err)
	}
	if d.AcID != wrongAC || d.Latitude != 0 {
		t.Errorf("drop GPS = ac %d lat %v", d.AcID, d.Latitude)
	}

	// A point inside the chosen constituency is kept, one outside it is dropped.
	if d, err = f.s.CorrectIssue(ctx, f.issue(at), IssueCorrection{AcID: &rightAC}, f.admin); err != nil || d.Latitude == 0 {
		t.Errorf("inside = %v, lat %v", err, d.Latitude)
	}
	inside := at
	inside.AcID = rightAC
	if d, err = f.s.CorrectIssue(ctx, f.issue(inside), IssueCorrection{AcID: &wrongAC}, f.admin); err != nil || d.Latitude != 0 {
		t.Errorf("outside = %v, lat %v", err, d.Latitude)
	}

	elsewhere := at
	elsewhere.Latitude = 5.0
	var review IssueReviewError
	if _, err := f.s.CorrectIssue(ctx, f.issue(elsewhere), IssueCorrection{PlaceFromGPS: true}, f.admin); !errors.As(err, &review) {
		t.Errorf("outside every district: %v", err)
	}
}

// TestReviewNeverPublishesAPersonsHide: once a moderator or the reporter hides a
// report, no review action brings it back.
func TestReviewNeverPublishesAPersonsHide(t *testing.T) {
	f := newReviewFixture(t)
	ctx := context.Background()
	anna := f.user("anna")
	orig := f.issue(CreateIssueInput{})
	hides := map[string]func(id int) error{
		"flag queue": func(id int) error { return NewModerationStore(f.pool).HideIssue(ctx, id) },
		"admin":      func(id int) error { return f.s.AdminSetVisibility(ctx, id, false, f.admin) },
		"reporter":   func(id int) error { _, err := f.s.SetVisibility(ctx, id, anna, false); return err },
	}
	for name, hide := range hides {
		dup := f.issue(CreateIssueInput{ReporterID: anna})
		if err := f.s.MarkIssueDuplicate(ctx, dup, orig, f.admin); err != nil {
			t.Fatal(err)
		}
		if !f.get(dup).HiddenAsDuplicate {
			t.Errorf("%s: a linked report must lead to the original", name)
		}
		if err := hide(dup); err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if f.get(dup).HiddenAsDuplicate {
			t.Errorf("%s: a hidden report must not lead anywhere", name)
		}
		if _, err := f.s.SetVisibility(ctx, dup, anna, true); !errors.Is(err, ErrVisibilityLocked) {
			t.Errorf("%s: the reporter published a linked duplicate: %v", name, err)
		}
		if undone, err := f.s.UndoIssueDuplicate(ctx, dup, f.admin); err != nil || !undone {
			t.Fatalf("%s: undo %v %v", name, undone, err)
		}
		if d := f.get(dup); d.IsPublic || d.DuplicateOfID != 0 {
			t.Errorf("%s: undo left public %v, of %d", name, d.IsPublic, d.DuplicateOfID)
		}

		vague := f.issue(CreateIssueInput{ReporterID: anna})
		if err := f.s.SetNeedsDetails(ctx, vague, true, true, f.admin); err != nil {
			t.Fatal(err)
		}
		if err := hide(vague); err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if _, err := f.s.AddUpdate(ctx, AddUpdateInput{IssueID: vague, UserID: anna, PhotoURL: "https://example.org/a.jpg"}); err != nil {
			t.Fatal(err)
		}
		if d := f.get(vague); d.IsPublic || d.NeedsDetails {
			t.Errorf("%s: answered = public %v, needs %v", name, d.IsPublic, d.NeedsDetails)
		}
	}

	// Hidden and shown again by an admin: the link goes with it.
	dup := f.issue(CreateIssueInput{ReporterID: anna})
	if err := f.s.MarkIssueDuplicate(ctx, dup, orig, f.admin); err != nil {
		t.Fatal(err)
	}
	for _, public := range []bool{false, true} {
		if err := f.s.AdminSetVisibility(ctx, dup, public, f.admin); err != nil {
			t.Fatal(err)
		}
	}
	if d := f.get(dup); !d.IsPublic || d.VisibilityLocked || d.DuplicateOfID != 0 {
		t.Errorf("published = %v %v %d", d.IsPublic, d.VisibilityLocked, d.DuplicateOfID)
	}
}

func TestHiddenOriginalStaysPrivate(t *testing.T) {
	f := newReviewFixture(t)
	ctx := context.Background()
	anna, chitra := f.user("anna"), f.user("chitra")
	orig, dup := f.issue(CreateIssueInput{ReporterID: anna}), f.issue(CreateIssueInput{})
	if _, err := f.s.Follow(ctx, dup, chitra); err != nil {
		t.Fatal(err)
	}
	if err := f.s.MarkIssueDuplicate(ctx, dup, orig, f.admin); err != nil {
		t.Fatal(err)
	}
	listed := func(user string) (ids []int) {
		t.Helper()
		items, _, _, err := f.s.ListFollowed(ctx, user, 200, 0, "")
		if err != nil {
			t.Fatal(err)
		}
		for _, i := range items {
			ids = append(ids, i.ID)
		}
		return ids
	}
	if got := listed(chitra); !slices.Contains(got, orig) || slices.Contains(got, dup) {
		t.Errorf("followed = %v, want %d and not %d", got, orig, dup)
	}
	if got := f.s.followerIDs(ctx, dup); len(got) != 0 {
		t.Errorf("followers of a hidden report are still told about it: %v", got)
	}
	if _, err := f.s.SetVisibility(ctx, orig, anna, false); err != nil {
		t.Fatal(err)
	}
	if got := f.get(dup).DuplicateOfID; got != 0 {
		t.Errorf("the hidden original is still named: %d", got)
	}
	if got := listed(chitra); slices.Contains(got, orig) {
		t.Error("a follower still sees the hidden original")
	}
	var named int
	if err := f.pool.QueryRow(ctx, `SELECT count(*) FROM issue_updates WHERE issue_id = $1 AND body ~ '#[0-9]'`, dup).Scan(&named); err != nil || named != 0 {
		t.Errorf("thread names the original: %d %v", named, err)
	}
}

// TestUndoDuplicateChain: A was linked to B, and B to C. Undoing one link takes
// back its own support and nothing a person did.
func TestUndoDuplicateChain(t *testing.T) {
	f := newReviewFixture(t)
	ctx := context.Background()
	bala, chitra, deepa, ezhil := f.user("bala"), f.user("chitra"), f.user("deepa"), f.user("ezhil")
	vote := func(id int, user, value string) {
		t.Helper()
		if _, err := f.s.Vote(ctx, id, user, "report", value); err != nil {
			t.Fatal(err)
		}
	}
	link := func(id, of int) {
		t.Helper()
		if err := f.s.MarkIssueDuplicate(ctx, id, of, f.admin); err != nil {
			t.Fatal(err)
		}
	}
	undo := func(id int) {
		t.Helper()
		if _, err := f.s.UndoIssueDuplicate(ctx, id, f.admin); err != nil {
			t.Fatal(err)
		}
	}
	confirms := func(id, want int, when string) {
		t.Helper()
		if got := f.get(id).ReportConfirms; got != want {
			t.Errorf("%s: #%d confirms = %d, want %d", when, id, got, want)
		}
	}
	a, b, c := f.issue(CreateIssueInput{ReporterID: bala}), f.issue(CreateIssueInput{}), f.issue(CreateIssueInput{})
	vote(a, chitra, "confirm")
	vote(a, ezhil, "confirm")
	vote(b, deepa, "confirm")
	link(a, b)
	link(b, c)
	confirms(c, 3, "linked")

	// Ezhil then disputes the original, which is Ezhil's own vote from now on.
	vote(c, ezhil, "dispute")
	undo(a)
	confirms(c, 1, "A undone")
	if d := f.get(c); d.ReportDisputes != 1 {
		t.Errorf("a person's own dispute was removed")
	}
	if f.follows(c, bala) || f.follows(b, bala) || !f.follows(c, deepa) || !f.follows(c, ezhil) {
		t.Error("A undone: wrong followers")
	}
	if got := f.get(b).DuplicateOfID; got != c {
		t.Errorf("B leads to %d", got)
	}

	link(a, c)
	undo(b) // A was linked to C by itself since, so it stays there.
	if got := f.get(a).DuplicateOfID; got != c {
		t.Errorf("A leads to %d after B was undone, want %d", got, c)
	}
	confirms(c, 1, "B undone")
	confirms(b, 1, "B undone")
}

func TestUndoCorrectionRestoresEverything(t *testing.T) {
	f := newReviewFixture(t)
	ctx := context.Background()
	snapshot := func(id int) (out string) {
		t.Helper()
		if err := f.pool.QueryRow(ctx, `SELECT (`+correctedSnapshot+`)::text`, id).Scan(&out); err != nil {
			t.Fatal(err)
		}
		return out
	}
	var acID int
	if err := f.pool.QueryRow(ctx, `SELECT id FROM assembly_constituencies WHERE district_id IS NOT NULL ORDER BY id DESC LIMIT 1`).Scan(&acID); err != nil {
		t.Skip("needs a seeded constituency")
	}
	slug := "electricity"
	id := f.issue(CreateIssueInput{CategorySlug: "roads-potholes", Latitude: 11.123456789, Longitude: 78.987654321,
		Attributes: map[string]any{"damageType": "Pothole", "roadClass": "State highway"}})
	first := snapshot(id)
	if _, err := f.s.CorrectIssue(ctx, id, IssueCorrection{CategorySlug: &slug}, f.admin); err != nil {
		t.Fatal(err)
	}
	second := snapshot(id)
	if _, err := f.s.CorrectIssue(ctx, id, IssueCorrection{AcID: &acID}, f.admin); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{second, first} {
		if _, err := f.s.CorrectIssue(ctx, id, IssueCorrection{Undo: true}, f.admin); err != nil {
			t.Fatal(err)
		}
		if got := snapshot(id); got != want {
			t.Errorf("undo:\n got %s\nwant %s", got, want)
		}
	}
	var review IssueReviewError
	if _, err := f.s.CorrectIssue(ctx, id, IssueCorrection{Undo: true}, f.admin); !errors.As(err, &review) {
		t.Errorf("nothing left to undo: %v", err)
	}

	// Somebody reassigned it after the correction: undo must not lose that.
	if _, err := f.s.CorrectIssue(ctx, id, IssueCorrection{CategorySlug: &slug}, f.admin); err != nil {
		t.Fatal(err)
	}
	if _, err := f.pool.Exec(ctx, `UPDATE issues SET department_slug = 'health' WHERE id = $1`, id); err != nil {
		t.Fatal(err)
	}
	if _, err := f.s.CorrectIssue(ctx, id, IssueCorrection{Undo: true}, f.admin); !errors.As(err, &review) {
		t.Errorf("undo over a later change: %v", err)
	}
}

func TestLinkedDuplicateLeavesDepartmentQueue(t *testing.T) {
	f := newReviewFixture(t)
	ctx := context.Background()
	orig, dup := f.issue(CreateIssueInput{DepartmentSlug: "health"}), f.issue(CreateIssueInput{DepartmentSlug: "health"})
	total := func() int {
		t.Helper()
		sum, err := f.s.PortalSummary(ctx, DepartmentScopeWhere("i", 1), []any{"health"})
		if err != nil {
			t.Fatal(err)
		}
		return sum.Total
	}
	before := total()
	if err := f.s.MarkIssueDuplicate(ctx, dup, orig, f.admin); err != nil {
		t.Fatal(err)
	}
	if got := total(); got != before-1 {
		t.Errorf("department count = %d, want %d", got, before-1)
	}
}

// TestUndoDuplicateKeepsSharedSupport: Chitra backed two duplicates of the same
// report; undoing one leaves the support that came with the other.
func TestUndoDuplicateKeepsSharedSupport(t *testing.T) {
	f := newReviewFixture(t)
	ctx := context.Background()
	chitra := f.user("chitra")
	a, b, orig := f.issue(CreateIssueInput{}), f.issue(CreateIssueInput{}), f.issue(CreateIssueInput{})
	for _, id := range []int{a, b} {
		if _, err := f.s.Vote(ctx, id, chitra, "report", "confirm"); err != nil {
			t.Fatal(err)
		}
		if err := f.s.MarkIssueDuplicate(ctx, id, orig, f.admin); err != nil {
			t.Fatal(err)
		}
	}
	for i, id := range []int{a, b} {
		if _, err := f.s.UndoIssueDuplicate(ctx, id, f.admin); err != nil {
			t.Fatal(err)
		}
		want := 1 - i
		if got := f.get(orig).ReportConfirms; got != want || f.follows(orig, chitra) != (want == 1) {
			t.Errorf("after undoing %d: confirms %d, follows %v, want %d", i+1, got, f.follows(orig, chitra), want)
		}
	}
}

// TestUndoDuplicateCountsAVoteInProgress: a vote on the original that is being
// saved while a link is undone is counted.
func TestUndoDuplicateCountsAVoteInProgress(t *testing.T) {
	f := newReviewFixture(t)
	ctx := context.Background()
	chitra, deepa := f.user("chitra"), f.user("deepa")
	dup, orig := f.issue(CreateIssueInput{}), f.issue(CreateIssueInput{})
	if _, err := f.s.Vote(ctx, dup, chitra, "report", "confirm"); err != nil {
		t.Fatal(err)
	}
	if err := f.s.MarkIssueDuplicate(ctx, dup, orig, f.admin); err != nil {
		t.Fatal(err)
	}
	tx, err := f.pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if _, err := lockReviewIssue(ctx, tx, orig); err != nil {
		t.Fatal(err)
	}
	if _, err := tx.Exec(ctx, `INSERT INTO issue_votes (issue_id, user_id, gate, value) VALUES ($1, $2, 'report', 'confirm')`, orig, deepa); err != nil {
		t.Fatal(err)
	}
	if err := recomputeGate(ctx, tx, orig, "report"); err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() { _, err := f.s.UndoIssueDuplicate(ctx, dup, f.admin); done <- err }()
	select {
	case err := <-done:
		t.Fatalf("undo did not wait for the vote: %v", err)
	case <-time.After(300 * time.Millisecond):
	}
	if err := tx.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	if got := f.get(orig).ReportConfirms; got != 1 {
		t.Errorf("confirms = %d, want Deepa's 1", got)
	}
}

// TestUndoCorrectionRespectsSecrecy: a category made confidential after a report
// left it does not get the public report back.
func TestUndoCorrectionRespectsSecrecy(t *testing.T) {
	f := newReviewFixture(t)
	ctx := context.Background()
	slug := "electricity"
	id := f.issue(CreateIssueInput{CategorySlug: "stray-animals"})
	if _, err := f.s.CorrectIssue(ctx, id, IssueCorrection{CategorySlug: &slug}, f.admin); err != nil {
		t.Fatal(err)
	}
	secret := func(v bool) {
		if _, err := f.pool.Exec(context.Background(), `UPDATE issue_categories SET confidential = $1 WHERE slug = 'stray-animals'`, v); err != nil {
			t.Fatal(err)
		}
	}
	t.Cleanup(func() { secret(false) })
	secret(true)
	if _, err := f.s.CorrectIssue(ctx, id, IssueCorrection{Undo: true}, f.admin); !errors.Is(err, errSecretCategory) {
		t.Errorf("undo into a confidential category: %v", err)
	}
	// The same for a report that had no category.
	none := f.issue(CreateIssueInput{})
	if _, err := f.pool.Exec(ctx, `UPDATE issues SET category_id = NULL WHERE id = $1`, none); err != nil {
		t.Fatal(err)
	}
	secret(false)
	stray := "stray-animals"
	if _, err := f.s.CorrectIssue(ctx, none, IssueCorrection{CategorySlug: &stray}, f.admin); err != nil {
		t.Fatal(err)
	}
	secret(true)
	if _, err := f.s.CorrectIssue(ctx, none, IssueCorrection{Undo: true}, f.admin); !errors.Is(err, errSecretCategory) {
		t.Errorf("undo out of a confidential category: %v", err)
	}
	secret(false)
	if d, err := f.s.CorrectIssue(ctx, id, IssueCorrection{Undo: true}, f.admin); err != nil || d.CategorySlug != "stray-animals" {
		t.Errorf("undo: %v", err)
	}
}

// TestUndoChainWithSharedSupport: Chitra backed A and B, both linked to C, and C to
// D. After A and then C are undone, B leads to C again with Chitra's support.
func TestUndoChainWithSharedSupport(t *testing.T) {
	f := newReviewFixture(t)
	ctx := context.Background()
	chitra := f.user("chitra")
	a, b, c, d := f.issue(CreateIssueInput{}), f.issue(CreateIssueInput{}), f.issue(CreateIssueInput{}), f.issue(CreateIssueInput{})
	for _, id := range []int{a, b} {
		if _, err := f.s.Vote(ctx, id, chitra, "report", "confirm"); err != nil {
			t.Fatal(err)
		}
	}
	for _, link := range [][2]int{{a, c}, {b, c}, {c, d}} {
		if err := f.s.MarkIssueDuplicate(ctx, link[0], link[1], f.admin); err != nil {
			t.Fatal(err)
		}
	}
	for _, id := range []int{a, c} {
		if _, err := f.s.UndoIssueDuplicate(ctx, id, f.admin); err != nil {
			t.Fatal(err)
		}
	}
	if got := f.get(b).DuplicateOfID; got != c {
		t.Fatalf("B leads to %d, want %d", got, c)
	}
	if n := f.get(c).ReportConfirms; n != 1 || !f.follows(c, chitra) {
		t.Errorf("C: confirms %d, follows %v", n, f.follows(c, chitra))
	}
	if n := f.get(d).ReportConfirms; n != 0 || f.follows(d, chitra) {
		t.Errorf("D: confirms %d, follows %v", n, f.follows(d, chitra))
	}
}

// TestUndoKeepsAnUnfollow: Chitra backed A and B, both linked to C, then stopped
// following C. Undoing A must not start it again.
func TestUndoKeepsAnUnfollow(t *testing.T) {
	f := newReviewFixture(t)
	ctx := context.Background()
	chitra := f.user("chitra")
	a, b, c := f.issue(CreateIssueInput{}), f.issue(CreateIssueInput{}), f.issue(CreateIssueInput{})
	for _, id := range []int{a, b} {
		if _, err := f.s.Vote(ctx, id, chitra, "report", "confirm"); err != nil {
			t.Fatal(err)
		}
		if err := f.s.MarkIssueDuplicate(ctx, id, c, f.admin); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := f.s.Unfollow(ctx, c, chitra); err != nil {
		t.Fatal(err)
	}
	if _, err := f.s.UndoIssueDuplicate(ctx, a, f.admin); err != nil {
		t.Fatal(err)
	}
	if n := f.get(c).ReportConfirms; n != 1 || f.follows(c, chitra) {
		t.Errorf("confirms %d, follows %v", n, f.follows(c, chitra))
	}
}

// TestUndoLinksAtOnce undoes both links of a chain at the same moment.
func TestUndoLinksAtOnce(t *testing.T) {
	f := newReviewFixture(t)
	ctx := context.Background()
	for range 15 {
		a, b, c := f.issue(CreateIssueInput{}), f.issue(CreateIssueInput{}), f.issue(CreateIssueInput{})
		for _, link := range [][2]int{{a, b}, {b, c}} {
			if err := f.s.MarkIssueDuplicate(ctx, link[0], link[1], f.admin); err != nil {
				t.Fatal(err)
			}
		}
		done := make(chan error, 2)
		for _, id := range []int{a, b} {
			go func() {
				_, err := f.s.UndoIssueDuplicate(ctx, id, f.admin)
				if errors.Is(err, errReportChanged) { // the other undo came first: ask again
					_, err = f.s.UndoIssueDuplicate(ctx, id, f.admin)
				}
				done <- err
			}()
		}
		for range 2 {
			if err := <-done; err != nil {
				t.Fatal(err)
			}
		}
		for _, id := range []int{a, b, c} {
			if d := f.get(id); !d.IsPublic || d.DuplicateOfID != 0 {
				t.Fatalf("#%d: public %v, of %d", id, d.IsPublic, d.DuplicateOfID)
			}
		}
	}
}
