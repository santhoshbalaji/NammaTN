package store

import (
	"context"
	"errors"
	"strconv"
	"testing"
	"time"
)

// quotaRetryAfter at and around each boundary.
func TestQuotaRetryAfter(t *testing.T) {
	now := time.Date(2026, 12, 19, 12, 0, 0, 0, time.UTC)
	ago := func(d time.Duration) time.Time { return now.Add(-d) }
	day, week := 24*time.Hour, 7*24*time.Hour
	create := []quotaRule{{2, day}, {5, week}}
	cases := []struct {
		name  string
		times []time.Time
		rules []quotaRule
		want  time.Duration
	}{
		{"none yet", nil, create, 0},
		{"one today", []time.Time{ago(time.Hour)}, create, 0},
		// The second of the day fills it: the oldest must age out.
		{"two today", []time.Time{ago(time.Hour), ago(3 * time.Hour)}, create, 21 * time.Hour},
		{"one aged out of the day", []time.Time{ago(time.Hour), ago(day + time.Minute)}, create, 0},
		// Exactly 24 hours ago is outside the window.
		{"one exactly a day old", []time.Time{ago(time.Hour), ago(day)}, create, 0},
		{"four this week", []time.Time{ago(2 * day), ago(3 * day), ago(4 * day), ago(5 * day)}, create, 0},
		{"five this week", []time.Time{ago(time.Hour), ago(2 * day), ago(3 * day), ago(4 * day), ago(5 * day)}, create, 2 * day},
		// Both rules full: the longer wait wins.
		{"both full", []time.Time{ago(time.Hour), ago(2 * time.Hour), ago(3 * day), ago(4 * day), ago(6 * day)}, create, day},
		// Over the limit (a lowered quota): enough must age out to leave room.
		{"over", []time.Time{ago(time.Hour), ago(2 * time.Hour), ago(3 * time.Hour)}, []quotaRule{{1, day}}, 23 * time.Hour},
		{"rule off", []time.Time{ago(time.Hour), ago(2 * time.Hour)}, []quotaRule{{0, day}}, 0},
		{"under a second rounds up", []time.Time{ago(10*time.Minute - time.Millisecond)}, []quotaRule{{1, 10 * time.Minute}}, time.Second},
	}
	for _, c := range cases {
		if got := quotaRetryAfter(now, c.times, c.rules); got != c.want {
			t.Errorf("%s: %s, want %s", c.name, got, c.want)
		}
	}
}

func quotaErr(t *testing.T, err error, action string, min, max time.Duration) {
	t.Helper()
	var q *PetitionQuotaError
	if !errors.As(err, &q) || q.Action != action || q.RetryAfter < min || q.RetryAfter > max {
		t.Fatalf("want a %s quota error with RetryAfter in [%s, %s], got %v", action, min, max, err)
	}
}

// 2 a day and 5 a week per account; held posts count; a repeat does not.
func TestCreateQuota(t *testing.T) {
	f := newPetitionFixture(t)
	ctx := context.Background()
	here, _ := f.districts()
	titles := []string{"Evening library for students", "Bus shelter at the market", "Footpath along the lake road",
		"Drinking water kiosk at the bus stand", "Public toilet near the temple tank", "Night buses to the airport",
		"Ramp at the taluk office"}
	in := func(author string, i int) CreatePetitionInput {
		return CreatePetitionInput{Title: titles[i] + " " + f.word, Body: reviewBody, DistrictID: here,
			Area: "Ward " + strconv.Itoa(i) + " " + author[:8], AuthorID: author}
	}

	// A new account: its first post is held for review, and still counts.
	fresh := f.newUser("Anbu")
	first := f.create(in(fresh, 0))
	if h, _ := f.held(first); !h {
		t.Fatalf("the new account's first post should be held")
	}
	f.create(in(fresh, 1))
	_, _, err := f.s.CreatePetition(ctx, in(fresh, 2))
	quotaErr(t, err, "create", 23*time.Hour+59*time.Minute, 24*time.Hour)
	if err := f.s.CheckCreateQuota(ctx, fresh); err == nil {
		t.Error("CheckCreateQuota should refuse too")
	}
	// A double tap of the latest post returns it, quota or not.
	if id, created, err := f.s.CreatePetition(ctx, in(fresh, 1)); err != nil || created || id == 0 {
		t.Errorf("repeat at the quota: %d %v %v", id, created, err)
	}
	var n int
	if err := f.pool.QueryRow(ctx, `SELECT count(*) FROM proposals WHERE author_user_id=$1`, fresh).Scan(&n); err != nil || n != 2 {
		t.Errorf("saved %d posts, want 2 (%v)", n, err)
	}

	// The week: four posts from earlier days leave room for one more.
	author := f.user("Kavitha R")
	for i := range 4 {
		id := f.create(in(author, i))
		f.exec(`UPDATE proposals SET created_at = now() - make_interval(days => $2) WHERE id=$1`, id, i+2)
	}
	if err := f.s.CheckCreateQuota(ctx, author); err != nil {
		t.Fatalf("four this week: %v", err)
	}
	f.create(in(author, 4))
	// Five in seven days: the oldest (5 days ago) must age out, in 2 days.
	_, _, err = f.s.CreatePetition(ctx, in(author, 5))
	quotaErr(t, err, "create", 2*24*time.Hour-time.Minute, 2*24*time.Hour)

	// The limits are configurable, and 0 turns a rule off.
	f.s.SetQuotas(PetitionQuotas{CreatePerDay: 2})
	defer f.s.SetQuotas(DefaultPetitionQuotas())
	f.create(in(author, 5))
	_, _, err = f.s.CreatePetition(ctx, in(author, 6))
	quotaErr(t, err, "create", 23*time.Hour, 24*time.Hour)
}

// rawPetition is a published statewide petition by its own author, saved
// without the create path.
func (f *petitionFixture) rawPetition(i int) int {
	f.t.Helper()
	var id int
	if err := f.pool.QueryRow(context.Background(), `INSERT INTO proposals (title, body, statewide, author_user_id, upvotes)
		VALUES ($1, $2, true, $3, 0) RETURNING id`, "Quota petition "+strconv.Itoa(i)+" "+f.word, reviewBody, f.user("Selvi")).Scan(&id); err != nil {
		f.t.Fatalf("petition: %v", err)
	}
	return id
}

// 10 in 10 minutes and 40 a day per account, 5 a day for a new account; a
// repeat sign is not counted and withdrawing is never blocked.
func TestSignQuota(t *testing.T) {
	f := newPetitionFixture(t)
	ctx := context.Background()
	f.s.SetQuotas(PetitionQuotas{CreatePerDay: 2, CreatePerWeek: 5, SignPer10Min: 10, SignPerDay: 40, SignPerDayNewAccount: 5})
	defer f.s.SetQuotas(DefaultPetitionQuotas())
	ids := make([]int, 42)
	for i := range ids {
		ids[i] = f.rawPetition(i)
	}
	sign := func(user string, id int, signed bool) error {
		_, err := f.s.SetSignature(ctx, id, user, signed)
		return err
	}

	signer := f.user("Ravi")
	for i := range 10 {
		if err := sign(signer, ids[i], true); err != nil {
			t.Fatalf("signature %d: %v", i+1, err)
		}
	}
	quotaErr(t, sign(signer, ids[10], true), "sign", 9*time.Minute, 10*time.Minute)
	// The refused signature was not saved.
	if f.votes(ids[10]) != 0 {
		t.Errorf("a refused signature was counted")
	}
	// At the limit: signing again is a no-op, and withdrawing works.
	if err := sign(signer, ids[0], true); err != nil {
		t.Errorf("repeat sign at the limit: %v", err)
	}
	if err := sign(signer, ids[0], false); err != nil {
		t.Errorf("withdraw at the limit: %v", err)
	}
	if err := sign(signer, ids[1], false); err != nil {
		t.Errorf("second withdraw: %v", err)
	}
	// The withdrawn ones freed their places.
	if err := sign(signer, ids[10], true); err != nil {
		t.Errorf("sign after withdrawing: %v", err)
	}
	// The legacy toggle takes the same limit.
	f.exec(`INSERT INTO proposal_votes (proposal_id, user_id) VALUES ($1,$2)`, ids[1], signer)
	if _, err := f.s.ToggleUpvote(ctx, ids[11], signer); err == nil {
		t.Error("the legacy toggle signed past the limit")
	}

	// The day: 39 signatures an hour old leave room for one more.
	daily := f.user("Meena")
	for i := range 39 {
		f.exec(`INSERT INTO proposal_votes (proposal_id, user_id, created_at) VALUES ($1,$2, now() - interval '1 hour')`, ids[i], daily)
	}
	if err := sign(daily, ids[39], true); err != nil {
		t.Fatalf("the 40th of the day: %v", err)
	}
	quotaErr(t, sign(daily, ids[40], true), "sign", 22*time.Hour+59*time.Minute, 23*time.Hour)

	// A new account: 5 a day.
	fresh := f.newUser("Anbu")
	for i := range 5 {
		if err := sign(fresh, ids[i], true); err != nil {
			t.Fatalf("new account signature %d: %v", i+1, err)
		}
	}
	quotaErr(t, sign(fresh, ids[5], true), "sign", 23*time.Hour+59*time.Minute, 24*time.Hour)
	// With the new-account rule off, the 10-minute limit applies.
	f.s.SetNewAccountWindow(0)
	if err := sign(fresh, ids[5], true); err != nil {
		t.Errorf("new account with the rule off: %v", err)
	}
	f.s.SetNewAccountWindow(defaultNewAccountWindow)

	// Signatures on the account's own petitions are not counted, and it can
	// always sign its own again.
	author := f.newUser("Kavitha R")
	own := f.create(CreatePetitionInput{Title: "Ramp at the taluk office", Statewide: true, AuthorID: author})
	f.exec(`UPDATE proposals SET visibility='published', hidden_reason='' WHERE id=$1`, own) // held as a first post
	for i := range 5 {
		if err := sign(author, ids[20+i], true); err != nil {
			t.Fatalf("author signature %d: %v", i+1, err)
		}
	}
	if err := sign(author, own, false); err != nil {
		t.Fatalf("withdraw own: %v", err)
	}
	if err := sign(author, own, true); err != nil {
		t.Errorf("re-sign own at the limit: %v", err)
	}
	quotaErr(t, sign(author, ids[25], true), "sign", 23*time.Hour, 24*time.Hour)
}
