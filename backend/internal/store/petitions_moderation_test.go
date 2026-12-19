package store

import (
	"context"
	"errors"
	"strconv"
	"strings"
	"testing"
)

// moderationFixture is a petition fixture with notices switched on.
func moderationFixture(t *testing.T) (*petitionFixture, *NotificationStore) {
	t.Helper()
	f := newPetitionFixture(t)
	notif := NewNotificationStore(f.pool)
	if err := notif.EnsureSchema(context.Background()); err != nil {
		t.Fatalf("notification schema: %v", err)
	}
	if err := NewModerationStore(f.pool).EnsureSchema(context.Background()); err != nil {
		t.Fatalf("moderation schema: %v", err)
	}
	f.s.SetNotifier(notif)
	return f, notif
}

// votes is who has signed a petition, and the stored count must agree.
func (f *petitionFixture) votes(id int) int {
	f.t.Helper()
	var rows, stored int
	if err := f.pool.QueryRow(context.Background(), `SELECT
		(SELECT count(*) FROM proposal_votes WHERE proposal_id = $1),
		(SELECT upvotes FROM proposals WHERE id = $1)`, id).Scan(&rows, &stored); err != nil {
		f.t.Fatalf("count: %v", err)
	}
	if rows != stored {
		f.t.Errorf("petition %d: %d votes but upvotes = %d", id, rows, stored)
	}
	return rows
}

// notices counts the notifications of a type a user has about a petition.
func (f *petitionFixture) notices(user, ntype string, id int) int {
	f.t.Helper()
	var n int
	if err := f.pool.QueryRow(context.Background(), `SELECT count(*) FROM notifications
		WHERE user_id = $1 AND type = $2 AND entity_type = 'petition' AND entity_id = $3 AND issue_id IS NULL`,
		user, ntype, id).Scan(&n); err != nil {
		f.t.Fatalf("notices: %v", err)
	}
	return n
}

func (f *petitionFixture) get(id int) *Petition {
	f.t.Helper()
	p, err := f.s.GetPetition(context.Background(), id, "", true)
	if err != nil {
		f.t.Fatalf("get: %v", err)
	}
	return p
}

func TestNoticesCollapseByEntity(t *testing.T) {
	f, notif := moderationFixture(t)
	ctx := context.Background()
	user := f.user("Kavitha R")
	emit := func(in NotifyInput) {
		in.RecipientID, in.Title = user, "t"
		if err := notif.Emit(ctx, in); err != nil {
			t.Fatalf("emit: %v", err)
		}
	}
	count := func(ntype string) (n int) {
		if err := f.pool.QueryRow(ctx, `SELECT count(*) FROM notifications WHERE user_id=$1 AND type=$2`, user, ntype).Scan(&n); err != nil {
			t.Fatalf("count: %v", err)
		}
		return n
	}
	one := NotifyInput{Type: "petition_reply", EntityType: "petition", EntityID: 1, Body: "first"}
	emit(one)
	emit(NotifyInput{Type: "petition_reply", EntityType: "petition", EntityID: 2})
	one.Body = "second"
	emit(one)
	if got := count("petition_reply"); got != 2 {
		t.Fatalf("two petitions, one repeated: %d notices, want 2", got)
	}
	var body string
	if err := f.pool.QueryRow(ctx, `SELECT body FROM notifications WHERE user_id=$1 AND entity_id=1`, user).Scan(&body); err != nil || body != "second" {
		t.Fatalf("repeat should refresh in place: %q %v", body, err)
	}
	// An entity notice and a plain one of the same type do not merge.
	emit(NotifyInput{Type: "petition_reply"})
	emit(NotifyInput{Type: "petition_reply"})
	if got := count("petition_reply"); got != 3 {
		t.Fatalf("notices without an entity: %d, want 3", got)
	}

	list, err := notif.List(ctx, user, 10, 0, false)
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	seen := map[int]string{}
	for _, n := range list {
		seen[n.EntityID] = n.EntityType
	}
	if seen[1] != "petition" || seen[2] != "petition" || seen[0] != "" {
		t.Errorf("listed entities: %v", seen)
	}
	if c := unread(t, ctx, notif, user); c != 3 {
		t.Errorf("unread = %d, want 3", c)
	}
}

func TestPetitionPushDataHasNoIssueID(t *testing.T) {
	m := buildPushMessage(pushMessage{ntype: "petition_reply", entityType: "petition", entityID: 9, title: "t", body: "b"})
	if _, ok := m.Data["issueId"]; ok || m.Data["entityType"] != "petition" || m.Data["entityId"] != "9" {
		t.Errorf("data = %v", m.Data)
	}
}

func TestHideAndPublishPetition(t *testing.T) {
	f, _ := moderationFixture(t)
	ctx := context.Background()
	author, signer, admin := f.user("Kavitha R"), f.user("Murugan"), f.user("Admin Person")
	id := f.petition(author, "Public library needed 9488253981")
	f.sign(id, author, true)
	f.sign(id, signer, true)
	f.exec(`INSERT INTO content_flags (reporter_user_id, target_type, target_id, reason) VALUES ($1,'proposal',$2,'spam')`, signer, strconv.Itoa(id))
	t.Cleanup(func() { _, _ = f.pool.Exec(ctx, `DELETE FROM content_flags WHERE reporter_user_id = $1`, signer) })

	page, err := f.s.ListPetitions(ctx, PetitionFilter{Admin: true, Flagged: true, Query: f.word, ViewerID: admin})
	if err != nil || page.Total != 1 || page.Items[0].OpenFlags == nil || *page.Items[0].OpenFlags != 1 {
		t.Fatalf("flagged list: %+v %v", page, err)
	}

	for name, err := range map[string]error{
		"no reason":   f.s.SetPetitionVisibility(ctx, id, "hidden", "", admin),
		"bad reason":  f.s.SetPetitionVisibility(ctx, id, "hidden", "rude", admin),
		"merged here": f.s.SetPetitionVisibility(ctx, id, "merged", "", admin),
	} {
		var input PetitionInputError
		if !errors.As(err, &input) {
			t.Errorf("%s: err = %v", name, err)
		}
	}
	for range 2 { // repeating changes nothing
		if err := f.s.SetPetitionVisibility(ctx, id, "hidden", "vague", admin); err != nil {
			t.Fatalf("hide: %v", err)
		}
	}
	p := f.get(id)
	if p.DisplayStatus != PetitionHidden || p.HiddenReason != "vague" || p.SignatureCount != 2 || f.votes(id) != 2 {
		t.Fatalf("hidden: %+v", p)
	}
	if got := f.notices(author, "petition_hidden", id); got != 1 {
		t.Errorf("author notices = %d", got)
	}
	if got := f.notices(signer, "petition_hidden", id); got != 0 {
		t.Errorf("signers are not told: %d", got)
	}
	var text string
	if err := f.pool.QueryRow(ctx, `SELECT body || body_ta FROM notifications WHERE user_id=$1 AND entity_id=$2`, author, id).Scan(&text); err != nil {
		t.Fatalf("notice: %v", err)
	}
	if strings.Contains(text, "9488253981") || !strings.Contains(text, petitionHiddenText["vague"].en) {
		t.Errorf("notice text: %q", text)
	}
	var open, logged int
	if err := f.pool.QueryRow(ctx, `SELECT (SELECT count(*) FROM content_flags WHERE target_type='proposal' AND target_id=$3 AND status='open'),
		(SELECT count(*) FROM proposal_moderation_log WHERE proposal_id=$1 AND action='hide' AND actor_id=$2)`, id, admin, strconv.Itoa(id)).Scan(&open, &logged); err != nil || open != 0 || logged != 1 {
		t.Errorf("open flags = %d, hide log rows = %d (%v)", open, logged, err)
	}

	admins, err := f.s.ListPetitions(ctx, PetitionFilter{Admin: true, Status: PetitionHidden, Query: f.word, ViewerID: admin})
	if err != nil || admins.Total != 1 || admins.Items[0].HiddenReason != "vague" {
		t.Fatalf("admin hidden list: %+v %v", admins, err)
	}
	public, err := f.s.ListPetitions(ctx, PetitionFilter{Query: f.word, Flagged: true})
	if err != nil || public.Total != 0 {
		t.Fatalf("public list: %+v %v", public, err)
	}

	if err := f.s.SetPetitionVisibility(ctx, id, "published", "", admin); err != nil {
		t.Fatalf("publish: %v", err)
	}
	p = f.get(id)
	if p.DisplayStatus != PetitionGathering || p.HiddenReason != "" || p.SignatureCount != 2 || f.votes(id) != 2 {
		t.Errorf("published again: %+v", p)
	}
	if got := f.notices(author, "petition_restored", id); got != 1 {
		t.Errorf("restored notices after unhide = %d, want 1", got)
	}
	if err := f.s.SetPetitionVisibility(ctx, 1<<30, "published", "", admin); !errors.Is(err, ErrNotFound) {
		t.Errorf("missing: %v", err)
	}
}

func TestMergeAndUnmerge(t *testing.T) {
	f, _ := moderationFixture(t)
	ctx := context.Background()
	f.s.SetMilestones(PetitionMilestones{District: []int{3, 10}})
	author, admin := f.user("Kavitha R"), f.user("Admin Person")
	shared, onlySource, onlyTarget := f.user("Shared One"), f.user("Source Signer"), f.user("Target Signer")
	source := f.petition(author, "Library for our town")
	target := f.petition(f.user("Other Author"), "Town library please")
	f.sign(source, shared, true)
	f.sign(source, onlySource, true)
	f.sign(target, shared, true)
	f.sign(target, onlyTarget, true)

	var input PetitionInputError
	if err := f.s.MergePetitions(ctx, source, source, admin); !errors.As(err, &input) {
		t.Errorf("self merge: %v", err)
	}
	if err := f.s.MergePetitions(ctx, source, 1<<30, admin); !errors.As(err, &input) {
		t.Errorf("missing target: %v", err)
	}

	for range 2 { // repeating changes nothing
		if err := f.s.MergePetitions(ctx, source, target, admin); err != nil {
			t.Fatalf("merge: %v", err)
		}
	}
	// The person who signed both counts once; the source keeps its own.
	if got, kept := f.votes(target), f.votes(source); got != 3 || kept != 2 {
		t.Fatalf("after merge: target %d, source %d", got, kept)
	}
	p := f.get(target)
	if p.DisplayStatus != PetitionResponseRequested || p.MilestoneAt == nil {
		t.Errorf("the merge crossed a milestone: %+v", p)
	}
	if s := f.get(source); s.DisplayStatus != PetitionMerged || s.MergedIntoID == nil || *s.MergedIntoID != target || s.Title != "" {
		t.Errorf("source: %+v", s)
	}
	for user, want := range map[string]int{author: 1, onlySource: 1, shared: 0, onlyTarget: 0} {
		if got := f.notices(user, "petition_merged", source); got != want {
			t.Errorf("merge notices for %s = %d, want %d", user, got, want)
		}
	}
	if got := f.notices(onlyTarget, "petition_milestone", target); got != 1 {
		t.Errorf("milestone notices = %d", got)
	}
	if _, err := f.s.SetSignature(ctx, source, onlyTarget, true); !errors.Is(err, ErrPetitionClosed) {
		t.Errorf("sign a merged petition: %v", err)
	}
	if err := f.s.MergePetitions(ctx, target, source, admin); !errors.As(err, &input) {
		t.Errorf("merge into a merged petition: %v", err)
	}
	if err := f.s.SetPetitionVisibility(ctx, source, "hidden", "vague", admin); !errors.Is(err, ErrPetitionMerged) {
		t.Errorf("hide a merged petition: %v", err)
	}

	if err := f.s.SetPetitionVisibility(ctx, source, "published", "", admin); err != nil {
		t.Fatalf("unmerge: %v", err)
	}
	if got, kept := f.votes(target), f.votes(source); got != 2 || kept != 2 {
		t.Errorf("after unmerge: target %d, source %d, want 2 and 2", got, kept)
	}
	if s := f.get(source); s.DisplayStatus != PetitionGathering || s.MergedIntoID != nil || s.Title == "" {
		t.Errorf("source restored: %+v", s)
	}
	for user, want := range map[string]int{author: 1, onlySource: 0} {
		if got := f.notices(user, "petition_restored", source); got != want {
			t.Errorf("restored notices for %s = %d, want %d", user, got, want)
		}
	}
	// A reached milestone stays reached.
	if p := f.get(target); p.DisplayStatus != PetitionResponseRequested {
		t.Errorf("sticky milestone: %+v", p)
	}
}

func TestUnmergeKeepsSignersOfOtherMergesAndGoesNewestFirst(t *testing.T) {
	f, _ := moderationFixture(t)
	ctx := context.Background()
	admin, both := f.user("Admin Person"), f.user("Signed Both")
	author := f.user("Kavitha R")
	a, b := f.petition(author, "Bus stand one"), f.petition(author, "Bus stand two")
	target, final := f.petition(author, "Bus stand three"), f.petition(author, "Bus stand four")
	f.sign(a, both, true)
	f.sign(b, both, true)
	for _, source := range []int{a, b} {
		if err := f.s.MergePetitions(ctx, source, target, admin); err != nil {
			t.Fatalf("merge: %v", err)
		}
	}
	// Signed a and b, so undoing a must not drop the signature b brought.
	if err := f.s.SetPetitionVisibility(ctx, a, "published", "", admin); err != nil {
		t.Fatalf("unmerge a: %v", err)
	}
	if got := f.votes(target); got != 1 {
		t.Fatalf("target = %d, want 1", got)
	}
	if err := f.s.MergePetitions(ctx, target, final, admin); err != nil {
		t.Fatalf("merge onward: %v", err)
	}
	if err := f.s.SetPetitionVisibility(ctx, b, "published", "", admin); !errors.Is(err, ErrPetitionTargetMerged) {
		t.Fatalf("out of order: %v", err)
	}
	for _, id := range []int{target, b} {
		if err := f.s.SetPetitionVisibility(ctx, id, "published", "", admin); err != nil {
			t.Fatalf("unmerge %d: %v", id, err)
		}
	}
	for id, want := range map[int]int{a: 1, b: 1, target: 0, final: 0} {
		if got := f.votes(id); got != want {
			t.Errorf("petition %d = %d, want %d", id, got, want)
		}
	}
}

func TestMilestoneAndReplyNotices(t *testing.T) {
	f, _ := moderationFixture(t)
	ctx := context.Background()
	f.s.SetMilestones(PetitionMilestones{District: []int{2}})
	author, signer, admin := f.user("Kavitha R"), f.user("Murugan"), f.user("Secret Fullname")
	id := f.petition(author, "Public library needed")
	f.sign(id, author, true)
	if got := f.notices(author, "petition_milestone", id); got != 0 {
		t.Fatalf("one signature is not a notice: %d", got)
	}
	f.sign(id, signer, true)
	for _, u := range []string{author, signer} {
		if got := f.notices(u, "petition_milestone", id); got != 1 {
			t.Errorf("milestone notices = %d", got)
		}
	}

	reply := PetitionReply{Outcome: "replied", Response: "The department has asked for a site."}
	bad := []PetitionReply{
		reply, // an admin needs a source
		{Outcome: "replied", Response: reply.Response, SourceURL: "http://tn.gov.in/go"},
		{Outcome: "replied", Response: reply.Response, SourceURL: "https://someone@tn.gov.in/go"},
		{Outcome: "replied", Response: "too short", SourceURL: "https://tn.gov.in/go"},
		{Outcome: "replied", Response: strings.Repeat("a", 4001), SourceURL: "https://tn.gov.in/go"},
		{Outcome: "under_review", Response: reply.Response, SourceURL: "https://tn.gov.in/go"},
	}
	for i, in := range bad {
		var input PetitionInputError
		if err := f.s.ReplyPetition(ctx, id, admin, true, in); !errors.As(err, &input) {
			t.Errorf("bad reply %d: %v", i, err)
		}
	}
	reply.SourceURL = "https://tn.gov.in/go"
	if err := f.s.ReplyPetition(ctx, id, admin, true, reply); err != nil {
		t.Fatalf("reply: %v", err)
	}
	p := f.get(id)
	if p.DisplayStatus != PetitionReplied || p.ResponderName != "Recorded by NammaTN" || p.ResponseSource != "recorded" ||
		p.ResponseURL != reply.SourceURL || p.RespondedAt == nil {
		t.Errorf("recorded reply: %+v", p)
	}
	for _, u := range []string{author, signer} {
		if got := f.notices(u, "petition_reply", id); got != 1 {
			t.Errorf("reply notices = %d", got)
		}
	}
	// The old route: no source link, the same role labels, never a name.
	old, err := f.s.RespondProposal(ctx, id, "accepted", "Accepted for next year.", admin, true)
	if err != nil {
		t.Fatalf("respond: %v", err)
	}
	if old.ResponderName != "Recorded by NammaTN" || old.Status != "accepted" || f.get(id).ResponseURL != "" {
		t.Errorf("old route as admin: %+v", old)
	}
	f.exec(`UPDATE proposals SET department_slug = (SELECT slug FROM departments ORDER BY slug LIMIT 1) WHERE id = $1`, id)
	old, err = f.s.RespondProposal(ctx, id, "declined", "Not possible this year.", admin, false)
	if err != nil || !strings.HasSuffix(old.ResponderName, " official") || old.ResponderName != old.DepartmentName+" official" {
		t.Errorf("official label: %+v %v", old, err)
	}
	// A status with no text is not a reply and names nobody.
	old, err = f.s.RespondProposal(ctx, id, "under_review", "", admin, true)
	if err != nil || old.ResponderName != "" {
		t.Errorf("status only: %+v %v", old, err)
	}
	// A label stored before role labels could be a full name; it is not shown.
	f.exec(`UPDATE proposals SET response = 'Noted by the office.', responder_name = 'Ravi Kumar', response_source = '' WHERE id = $1`, id)
	if got := f.get(id).ResponderName; got != "Department official" {
		t.Errorf("legacy label = %q", got)
	}

	if err := f.s.SetPetitionVisibility(ctx, id, "hidden", "moderation", admin); err != nil {
		t.Fatalf("hide: %v", err)
	}
	if err := f.s.ReplyPetition(ctx, id, admin, true, reply); !errors.Is(err, ErrPetitionNotPublic) {
		t.Errorf("reply to a hidden petition: %v", err)
	}
}

func TestUpdatePetitionPlace(t *testing.T) {
	f, _ := moderationFixture(t)
	ctx := context.Background()
	admin := f.user("Admin Person")
	id := f.petition(f.user("Kavitha R"), "Public library needed")
	var district int
	var slug string
	if err := f.pool.QueryRow(ctx, `SELECT (SELECT id FROM districts ORDER BY id LIMIT 1),
		(SELECT slug FROM departments ORDER BY slug LIMIT 1)`).Scan(&district, &slug); err != nil {
		t.Fatalf("reference rows: %v", err)
	}
	before := f.get(id)
	yes, area, zero, unknown, long := true, " Anna Nagar ", 0, "no-such-department", strings.Repeat("a", 81)
	if err := f.s.UpdatePetitionPlace(ctx, id, PetitionPlaceUpdate{DistrictID: &district, DepartmentSlug: &slug, Area: &area}, admin); err != nil {
		t.Fatalf("set: %v", err)
	}
	p := f.get(id)
	if p.DistrictID == nil || *p.DistrictID != district || p.Statewide || p.DepartmentSlug != slug || p.Area != "Anna Nagar" ||
		p.Title != before.Title || p.Body != before.Body {
		t.Errorf("after set: %+v", p)
	}
	if err := f.s.UpdatePetitionPlace(ctx, id, PetitionPlaceUpdate{Statewide: &yes}, admin); err != nil {
		t.Fatalf("statewide: %v", err)
	}
	if p = f.get(id); !p.Statewide || p.DistrictID != nil || p.DepartmentSlug != slug {
		t.Errorf("statewide: %+v", p)
	}
	unplaced := func() int {
		page, err := f.s.ListPetitions(ctx, PetitionFilter{Admin: true, Unplaced: true, Query: f.word})
		if err != nil {
			t.Fatalf("list: %v", err)
		}
		return page.Total
	}
	if got := unplaced(); got != 0 {
		t.Errorf("unplaced = %d", got)
	}
	empty, no := "", false
	if err := f.s.UpdatePetitionPlace(ctx, id, PetitionPlaceUpdate{DepartmentSlug: &empty, Statewide: &no, DistrictID: &zero}, admin); err != nil {
		t.Fatalf("clear: %v", err)
	}
	if got := unplaced(); got != 1 {
		t.Errorf("unplaced after clearing = %d", got)
	}
	for name, in := range map[string]PetitionPlaceUpdate{
		"nothing":            {},
		"unknown department": {DepartmentSlug: &unknown},
		"both places":        {Statewide: &yes, DistrictID: &district},
		"long area":          {Area: &long},
	} {
		var input PetitionInputError
		if err := f.s.UpdatePetitionPlace(ctx, id, in, admin); !errors.As(err, &input) {
			t.Errorf("%s: %v", name, err)
		}
	}
}
