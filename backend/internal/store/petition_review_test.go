package store

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"
)

const reviewBody = "Students in our district travel very far to read. Please open a public library with evening hours for everyone."

// create starts a petition through the gated path.
func (f *petitionFixture) create(in CreatePetitionInput) int {
	f.t.Helper()
	if !strings.Contains(in.Title, f.word) {
		in.Title += " " + f.word
	}
	if in.Body == "" {
		in.Body = reviewBody
	}
	id, created, err := f.s.CreatePetition(context.Background(), in)
	if err != nil || !created {
		f.t.Fatalf("create %q: %d %v %v", in.Title, id, created, err)
	}
	return id
}

// held reports whether a petition is held for review, and why.
func (f *petitionFixture) held(id int) (bool, []string) {
	f.t.Helper()
	var visibility, reason string
	var reasons []string
	if err := f.pool.QueryRow(context.Background(), `SELECT visibility, hidden_reason, review_reasons FROM proposals WHERE id=$1`, id).
		Scan(&visibility, &reason, &reasons); err != nil {
		f.t.Fatalf("held: %v", err)
	}
	return visibility == "hidden" && reason == reviewHiddenReason, reasons
}

// Each risky kind of post is held, with its reason; an ordinary one and a
// place problem are public at once.
func TestReviewGateHolds(t *testing.T) {
	f := newPetitionFixture(t)
	here, there := f.districts()
	old := f.user("Kavitha R")

	normal := f.create(CreatePetitionInput{Title: "Evening library for students", Statewide: true, AuthorID: old})
	place := f.create(CreatePetitionInput{Title: "Repair the broken road near our street", DistrictID: here, Area: "Old town",
		Body: "The road near our street is broken and full of potholes; it floods every monsoon and nobody repairs it.", AuthorID: f.user("Ravi")})
	for name, id := range map[string]int{"normal": normal, "place problem": place} {
		if h, reasons := f.held(id); h || len(reasons) > 0 {
			t.Errorf("%s: held %v %v", name, h, reasons)
		}
	}

	cases := []struct {
		name string
		in   CreatePetitionInput
		want string
	}{
		{"personal", CreatePetitionInput{Title: "Pension application pending",
			Body: "Pension application pending for months and nobody at the taluk office answers any question.", Statewide: true}, ReviewPersonal},
		{"privacy", CreatePetitionInput{Title: "Speech therapy at the district hospital",
			Body: "My son, age 9, cannot speak. The district hospital has no speech therapist for children like him.", DistrictID: here}, ReviewPrivacy},
		// The same title as a statewide petition, asked for one district.
		{"near duplicate", CreatePetitionInput{Title: "Evening library for students", DistrictID: there, Area: "New town"}, ReviewNearDuplicate},
	}
	for _, c := range cases {
		c.in.AuthorID = f.user("Selvi")
		id := f.create(c.in)
		if h, reasons := f.held(id); !h || !slices.Contains(reasons, c.want) {
			t.Errorf("%s: held %v %v, want %s", c.name, h, reasons, c.want)
		}
	}

	// A brand-new account's first post is held; its second is not, for that.
	fresh := f.newUser("Anbu")
	first := f.create(CreatePetitionInput{Title: "Bus shelter at the market", DistrictID: here, Area: "Market", AuthorID: fresh})
	if h, reasons := f.held(first); !h || !slices.Equal(reasons, []string{ReviewNewAccount}) {
		t.Errorf("new account: %v %v", h, reasons)
	}
	second := f.create(CreatePetitionInput{Title: "Drinking water kiosk at the bus stand", DistrictID: here, Area: "Bus stand", AuthorID: fresh})
	if h, _ := f.held(second); h {
		t.Errorf("a new account's second post was held")
	}
	f.s.SetNewAccountWindow(0)
	off := f.create(CreatePetitionInput{Title: "Footpath along the lake road", DistrictID: here, AuthorID: f.newUser("Mani")})
	if h, _ := f.held(off); h {
		t.Errorf("held with the rule off")
	}
	f.s.SetNewAccountWindow(defaultNewAccountWindow)

	// Three accounts posting the same ask within the hour: the third is held.
	burst := []int{}
	for i, area := range []string{"North", "South", "East"} {
		district := here
		if i == 1 {
			district = there
		}
		burst = append(burst, f.create(CreatePetitionInput{Title: "Sodium vapour lamps on the bypass", DistrictID: district,
			Area: area, AuthorID: f.user("Arun")}))
	}
	if h, reasons := f.held(burst[2]); !h || !slices.Contains(reasons, ReviewBurst) {
		t.Errorf("burst: %v %v", h, reasons)
	}
	if h, _ := f.held(burst[0]); h {
		t.Errorf("the first post of a burst was held")
	}
	var detail string
	if err := f.pool.QueryRow(context.Background(), `SELECT detail::text FROM proposal_moderation_log
		WHERE proposal_id=$1 AND action='hold'`, burst[2]).Scan(&detail); err != nil || !strings.Contains(detail, `"burst"`) {
		t.Errorf("hold log: %q %v", detail, err)
	}
}

// The calibration cases from the live posts: #34/#35 repeat #9's statewide
// ask; #4 and #5 are two areas' asks in similar template wording.
func TestReviewNearDuplicateCalibration(t *testing.T) {
	f := newPetitionFixture(t)
	if !f.s.trigramOK {
		t.Skip("pg_trgm is not available in the test database")
	}
	here, _ := f.districts()
	nine := f.create(CreatePetitionInput{Statewide: true, AuthorID: f.user("Kavitha"),
		Title: "திருச்சி, தஞ்சாவூர், விழுப்புரம் மாவட்டங்களில் இருதய அறுவை சிகிச்சை (இருதய பைப்பாஸ் அறுவை சிகிச்சை)கிடைக்க ஏற்பாடு செய்ய வேண்டுதல்"})
	if h, _ := f.held(nine); h {
		t.Fatalf("#9 held")
	}
	for _, statewide := range []bool{true, false} {
		in := CreatePetitionInput{AuthorID: f.user("Selvi"),
			Title: "திருச்சி, தஞ்சாவூர், விழுப்புரம் மாவட்டங்களில் இருதய அறுவை சிகிச்சை (இருதய பைப்பாஸ் அறுவை சிகிச்சை) கிடைக்க ஏற்பாடு செய்ய வேண்டும் " + f.word}
		if statewide {
			in.Statewide = true
		} else {
			in.DistrictID = here
		}
		id := f.create(in)
		// The second one is also the third account in the hour: a burst too.
		if h, reasons := f.held(id); !h || !slices.Contains(reasons, ReviewNearDuplicate) {
			t.Errorf("#34 (statewide=%v): %v %v", statewide, h, reasons)
		}
	}

	four := f.create(CreatePetitionInput{DistrictID: here, Area: "Perungavoor", AuthorID: f.user("Ravi"),
		Title: "Build roads and essential infrastructure first, so that population growth, businesses, and economic development follow naturally."})
	five := f.create(CreatePetitionInput{DistrictID: here, Area: "Rajiv Gandhi Nagar", AuthorID: f.user("Mani"),
		Title: "Develop essential infrastructure first to create a better living environment and accelerate the natural growth of Rajiv Gandhi Nagar General"})
	for name, id := range map[string]int{"#4": four, "#5": five} {
		if h, reasons := f.held(id); h {
			t.Errorf("%s held: %v", name, reasons)
		}
	}
}

// A held post is the author's and the admins' alone: no list, search,
// suggestion, sitemap, SEO page, X draft or signature reaches it.
func TestHeldPetitionIsPrivate(t *testing.T) {
	f, _ := moderationFixture(t)
	ctx := context.Background()
	here, _ := f.districts()
	author, visitor := f.newUser("Anbu"), f.user("Ravi")
	title := "Reading room at the panchayat office " + f.word
	id := f.create(CreatePetitionInput{Title: title, DistrictID: here, Area: "Panchayat", AuthorID: author})
	if h, _ := f.held(id); !h {
		t.Fatalf("not held")
	}

	if _, err := f.s.GetPetition(ctx, id, "", false); !errors.Is(err, ErrNotFound) {
		t.Errorf("anonymous get: %v", err)
	}
	if _, err := f.s.GetPetition(ctx, id, visitor, false); !errors.Is(err, ErrNotFound) {
		t.Errorf("visitor get: %v", err)
	}
	mine, err := f.s.GetPetition(ctx, id, author, false)
	if err != nil || mine.DisplayStatus != PetitionHidden || mine.HiddenReason != reviewHiddenReason ||
		!slices.Equal(mine.ReviewReasons, []string{ReviewNewAccount}) || mine.Indexable {
		t.Fatalf("author get: %+v %v", mine, err)
	}
	if p, err := f.s.GetPetition(ctx, id, visitor, true); err != nil || len(p.ReviewReasons) != 1 {
		t.Errorf("admin get: %+v %v", p, err)
	}

	listed := func(fl PetitionFilter) bool {
		t.Helper()
		page, err := f.s.ListPetitions(ctx, fl)
		if err != nil {
			t.Fatalf("list %+v: %v", fl, err)
		}
		for _, p := range page.Items {
			if p.ID == id {
				return true
			}
		}
		return false
	}
	for name, fl := range map[string]PetitionFilter{
		"list": {Query: f.word, PageSize: 48}, "new": {Sort: "new", PageSize: 48}, "district": {DistrictID: here, Query: f.word},
		"signed-in": {Query: f.word, ViewerID: visitor}, "author without mine": {Query: f.word, ViewerID: author},
		"mine for someone else": {Mine: true, ViewerID: visitor},
	} {
		if listed(fl) {
			t.Errorf("%s lists the held post", name)
		}
	}
	if !listed(PetitionFilter{Mine: true, ViewerID: author}) {
		t.Errorf("the author's own list misses it")
	}
	if !listed(PetitionFilter{Admin: true, Held: true, PageSize: 48}) {
		t.Errorf("the admin held list misses it")
	}
	if page, err := f.s.ListPetitions(ctx, PetitionFilter{Admin: true, Held: true}); err != nil || page.Held == nil || *page.Held < 1 {
		t.Errorf("held count: %+v %v", page, err)
	}
	if page, err := f.s.ListPetitions(ctx, PetitionFilter{}); err != nil || page.Held != nil {
		t.Errorf("public page carries the held count: %v", err)
	}

	proposals, err := f.s.ListProposals(ctx, "", "", "new", "")
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range proposals {
		if p.ID == id {
			t.Errorf("ListProposals lists the held post")
		}
	}
	if slices.Contains(similarIDs(t, f.s, title, false, here), id) {
		t.Errorf("similar suggests the held post")
	}
	if slices.Contains(similarIDs(t, f.s, title, true, 0), id) {
		t.Errorf("similar (statewide) suggests the held post")
	}
	seo := NewSEOStore(f.pool)
	if p, err := seo.Petition(ctx, id); err != nil || p != nil {
		t.Errorf("SEO petition: %v %v", p, err)
	}
	top, err := seo.TopPetitions(ctx)
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range top {
		if p.ID == id {
			t.Errorf("SEO hub lists the held post")
		}
	}
	sitemap, err := IndexablePetitions(ctx, f.pool)
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range sitemap {
		if p.ID == id {
			t.Errorf("sitemap lists the held post")
		}
	}
	// Even at a goal, a held post has no X draft.
	f.exec(`UPDATE proposals SET milestone_level=1, milestone_at=now() WHERE id=$1`, id)
	social := NewSocialStore(f.pool, "https://nammatn.in", nil, nil)
	if err := social.EnsureSchema(ctx); err != nil {
		t.Fatalf("social schema: %v", err)
	}
	mine, _ = f.s.GetPetition(ctx, id, author, false)
	if x, err := social.PetitionDraft(ctx, mine, "en"); err != nil || x.Draft != nil || x.Eligible {
		t.Errorf("X draft: %+v %v", x, err)
	}

	if _, err := f.s.SetSignature(ctx, id, visitor, true); !errors.Is(err, ErrNotFound) {
		t.Errorf("signing a held post: %v", err)
	}
	if _, err := f.s.ToggleUpvote(ctx, id, visitor); !errors.Is(err, ErrNotFound) {
		t.Errorf("legacy upvote of a held post: %v", err)
	}
}

// An admin publishes a held post (after the duplicate check) or hides it with
// a reason; either way the author is told, and review is never a reason an
// admin can pick.
func TestReviewDecisions(t *testing.T) {
	f, _ := moderationFixture(t)
	ctx := context.Background()
	here, _ := f.districts()
	admin := f.user("Admin")

	author := f.newUser("Anbu")
	id := f.create(CreatePetitionInput{Title: "Shade trees along the school road", DistrictID: here, Area: "School road", AuthorID: author})
	if err := f.s.SetPetitionVisibility(ctx, id, "hidden", reviewHiddenReason, admin); err == nil {
		t.Errorf("an admin hid with the review reason")
	}
	if err := f.s.SetPetitionVisibility(ctx, id, "published", "", admin); err != nil {
		t.Fatalf("publish: %v", err)
	}
	p := f.get(id)
	if p.DisplayStatus != PetitionGathering || len(p.ReviewReasons) != 0 {
		t.Errorf("published: %+v", p)
	}
	if f.notices(author, "petition_published", id) != 1 || f.notices(author, "petition_restored", id) != 0 {
		t.Errorf("publish notices: %d published, %d restored",
			f.notices(author, "petition_published", id), f.notices(author, "petition_restored", id))
	}
	var reviewed bool
	if err := f.pool.QueryRow(ctx, `SELECT reviewed_at IS NOT NULL FROM proposals WHERE id=$1`, id).Scan(&reviewed); err != nil || !reviewed {
		t.Errorf("reviewed_at: %v %v", reviewed, err)
	}
	// Publishing again is a no-op and sends nothing more.
	if err := f.s.SetPetitionVisibility(ctx, id, "published", "", admin); err != nil || f.notices(author, "petition_published", id) != 1 {
		t.Errorf("repeat publish: %v", err)
	}

	// Rejected from review: the author hears it was not published.
	rejected := f.newUser("Mani")
	no := f.create(CreatePetitionInput{Title: "Tree planting in every ward", DistrictID: here, AuthorID: rejected})
	if err := f.s.SetPetitionVisibility(ctx, no, "hidden", "vague", admin); err != nil {
		t.Fatalf("reject: %v", err)
	}
	var title string
	if err := f.pool.QueryRow(ctx, `SELECT title FROM notifications WHERE user_id=$1 AND type='petition_hidden' AND entity_id=$2`,
		rejected, no).Scan(&title); err != nil || title != "Your petition was not published" {
		t.Errorf("reject notice: %q %v", title, err)
	}
	if h, _ := f.held(no); h {
		t.Errorf("still held after the rejection")
	}

	// Published meanwhile by someone else in the same place: publishing the held
	// one is refused, and it can be merged instead.
	dupAuthor := f.newUser("Selvi")
	dup := f.create(CreatePetitionInput{Title: "Night buses to the medical college", DistrictID: here, Area: "College", AuthorID: dupAuthor})
	first := f.create(CreatePetitionInput{Title: "Night buses to the medical college", DistrictID: here, Area: "College", AuthorID: f.user("Ravi")})
	if h, _ := f.held(first); h {
		t.Fatalf("an old account's post was held")
	}
	var duplicate *DuplicatePetitionError
	if err := f.s.SetPetitionVisibility(ctx, dup, "published", "", admin); !errors.As(err, &duplicate) || duplicate.ID != first {
		t.Fatalf("publish over a duplicate: %v", err)
	}
	if h, _ := f.held(dup); !h {
		t.Errorf("the refused publish changed the post")
	}
	if err := f.s.MergePetitions(ctx, dup, first, admin); err != nil {
		t.Fatalf("merge a held post: %v", err)
	}
	if got := f.get(first); got.SignatureCount != 2 {
		t.Errorf("merge moved %d signatures", got.SignatureCount)
	}
	if f.notices(dupAuthor, "petition_merged", dup) != 1 {
		t.Errorf("merge notice missing")
	}
}
