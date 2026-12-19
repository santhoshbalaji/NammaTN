package store

import (
	"context"
	"crypto/md5" //nolint:gosec // the same digest Postgres md5() gives
	"encoding/hex"
	"fmt"
	"math/rand/v2"
	"slices"
	"strings"
	"testing"
	"time"
)

var cleanupReasons = map[string][]int{
	"vague":            {1, 7, 8, 29},
	"place_problem":    {10, 11, 17},
	"personal_request": {25, 26, 27, 28},
}

// The reviewed list itself, checked without a database.
func TestPetitionCleanupList(t *testing.T) {
	c := PetitionCleanup20261216
	if len(c.Posts) != 34 {
		t.Fatalf("%d posts, want 34", len(c.Posts))
	}
	byID := map[int]PetitionCleanupPost{}
	for i, p := range c.Posts {
		if p.ID != i+1 || len(p.TitleHash) != 32 {
			t.Fatalf("entry %d: %+v", i, p)
		}
		byID[p.ID] = p
	}
	kept, merged, hidden := 0, 0, map[string][]int{}
	for _, p := range c.Posts {
		switch {
		case p.Hide != "":
			hidden[p.Hide] = append(hidden[p.Hide], p.ID)
			if _, ok := petitionHiddenText[p.Hide]; !ok || p.MergeInto != 0 || p.District != "" || p.Statewide {
				t.Errorf("post %d: bad hide entry", p.ID)
			}
		case p.MergeInto != 0:
			merged++
			into := byID[p.MergeInto]
			if into.Hide != "" || into.MergeInto != 0 || into.TitleHash != p.TitleHash {
				t.Errorf("post %d: merge target %d", p.ID, p.MergeInto)
			}
		default:
			kept++
			if (p.District != "") == p.Statewide {
				t.Errorf("post %d needs a district or statewide", p.ID)
			}
		}
	}
	if kept != 21 || merged != 2 || fmt.Sprint(hidden) != fmt.Sprint(cleanupReasons) {
		t.Errorf("kept=%d merged=%d hidden=%v", kept, merged, hidden)
	}
}

// cleanupFixture is the reviewed list over synthetic posts: the same actions,
// identical titles where the real hashes are identical, and the same grouping
// of authors, signatures and departments, in an id range nothing else uses.
type cleanupFixture struct {
	*petitionFixture
	notif *NotificationStore
	base  int
	list  PetitionCleanup
	users map[int]string // pseudonym -> user id
}

func cleanupAuthor(id int) int {
	return []int{11, 7, 9, 9, 9, 9, 6, 6, 1, 14, 14, 2, 16, 3, 3, 18, 13, 3, 3, 17, 17,
		4, 4, 10, 8, 8, 8, 8, 8, 5, 15, 19, 12, 1}[id-1]
}

// cleanupSigners mirrors the signature counts; posts 9 and 34 share a signer.
var cleanupSigners = map[int]int{1: 3, 2: 2, 4: 4, 7: 1, 9: 1, 10: 3, 11: 1, 12: 1, 13: 4,
	14: 3, 15: 3, 16: 1, 18: 1, 19: 1, 22: 1, 23: 1, 34: 1}

func newCleanupFixture(t *testing.T) *cleanupFixture {
	t.Helper()
	pf, notif := moderationFixture(t)
	f := &cleanupFixture{petitionFixture: pf, notif: notif,
		base: 1_000_000 + rand.IntN(1_000_000)*100, users: map[int]string{}}
	ctx := context.Background()
	f.list = PetitionCleanup{Version: "cleanup-test-" + f.word}
	t.Cleanup(func() {
		_, _ = f.pool.Exec(ctx, `DELETE FROM reference_data_refreshes WHERE version = $1`, f.list.Version)
	})

	depts := map[int]string{2: "planning", 9: "", 34: "health", 10: "water-resources", 20: "highways", 21: "highways", 25: "rural-development"}
	signers := []string{}
	for range 4 {
		signers = append(signers, f.user("Signer"))
	}
	for _, p := range PetitionCleanup20261216.Posts {
		author := cleanupAuthor(p.ID)
		if f.users[author] == "" {
			f.users[author] = f.user(fmt.Sprintf("Author %c", 'A'+author))
		}
		// One title per real hash, so duplicates stay duplicates.
		title := "Synthetic post " + p.TitleHash[:8] + " " + f.word
		sum := md5.Sum([]byte(title)) //nolint:gosec
		p.ID += f.base
		p.TitleHash = hex.EncodeToString(sum[:])
		if p.MergeInto != 0 {
			p.MergeInto += f.base
		}
		f.list.Posts = append(f.list.Posts, p)
		f.exec(`INSERT INTO proposals (id, title, body, author_user_id, author_name, department_slug, updated_at)
			VALUES ($1,$2,'',$3,'Synthetic',NULLIF($4,''), '2026-01-01')`,
			p.ID, title, f.users[author], depts[p.ID-f.base])
		for i := range cleanupSigners[p.ID-f.base] {
			f.exec(`INSERT INTO proposal_votes (proposal_id, user_id) VALUES ($1,$2)`, p.ID, signers[i])
		}
		f.exec(`UPDATE proposals SET upvotes = $2 WHERE id = $1`, p.ID, cleanupSigners[p.ID-f.base])
	}
	return f
}

func (f *cleanupFixture) apply() *PetitionCleanupResult {
	f.t.Helper()
	res, err := f.s.ApplyPetitionCleanupOnce(context.Background(), f.list)
	if err != nil {
		f.t.Fatalf("clean-up: %v", err)
	}
	return res
}

// state is every listed row as one string, to show what a run left alone.
func (f *cleanupFixture) state() string {
	f.t.Helper()
	var s string
	if err := f.pool.QueryRow(context.Background(), `SELECT string_agg(concat_ws('|', id - $1, visibility,
		hidden_reason, merged_into_id - $1, statewide, district_id, department_slug, upvotes, updated_at), E'\n' ORDER BY id)
		FROM proposals WHERE id BETWEEN $1 + 1 AND $1 + 34`, f.base).Scan(&s); err != nil {
		f.t.Fatalf("state: %v", err)
	}
	return s
}

// sent is each notice as "author type", sorted.
func (f *cleanupFixture) sent() []string {
	f.t.Helper()
	var out []string
	for pseudonym, id := range f.users {
		rows, err := f.pool.Query(context.Background(), `SELECT type FROM notifications
			WHERE user_id = $1 AND entity_type = '' AND entity_id IS NULL AND issue_id IS NULL`, id)
		if err != nil {
			f.t.Fatalf("notices: %v", err)
		}
		for rows.Next() {
			var ntype string
			if err := rows.Scan(&ntype); err != nil {
				f.t.Fatalf("scan: %v", err)
			}
			out = append(out, fmt.Sprintf("%02d %s", pseudonym, strings.TrimPrefix(ntype, "petition_")))
		}
		rows.Close()
	}
	slices.Sort(out)
	return out
}

func (f *cleanupFixture) pending() (n int) {
	f.t.Helper()
	if err := f.pool.QueryRow(context.Background(), `SELECT count(*) FROM proposal_moderation_log
		WHERE notice_pending AND detail->>'cleanup' = $1`, f.list.Version).Scan(&n); err != nil {
		f.t.Fatalf("pending: %v", err)
	}
	return n
}

var cleanupNotices = []string{
	"01 merged", "06 cleanup_vague", "08 cleanup_helpline", "08 cleanup_vague",
	"11 cleanup_vague", "13 cleanup_report", "14 cleanup_report", "17 merged",
}

func TestApplyPetitionCleanup(t *testing.T) {
	f := newCleanupFixture(t)
	ctx := context.Background()
	res := f.apply()
	if res == nil {
		t.Fatal("nothing applied")
	}
	if got := res.String(); got != "hidden=11 merged=2 placed=21 notices=8 skipped=0" {
		t.Fatalf("result: %s", got)
	}

	districts := map[string]string{}
	for _, p := range PetitionCleanup20261216.Posts {
		got := f.get(f.base + p.ID)
		var updated time.Time
		if err := f.pool.QueryRow(ctx, `SELECT updated_at FROM proposals WHERE id = $1`, f.base+p.ID).Scan(&updated); err != nil {
			t.Fatal(err)
		}
		outcome := got.DisplayStatus
		switch {
		case p.Hide != "":
			if outcome != PetitionHidden || got.HiddenReason != p.Hide {
				t.Errorf("post %d: %s %q, want hidden %q", p.ID, outcome, got.HiddenReason, p.Hide)
			}
		case p.MergeInto != 0:
			if outcome != PetitionMerged || got.MergedIntoID == nil || *got.MergedIntoID != f.base+p.MergeInto {
				t.Errorf("post %d: %s into %v", p.ID, outcome, got.MergedIntoID)
			}
		default:
			districts[got.DistrictName] += fmt.Sprintf(" %d", p.ID)
			if outcome != PetitionGathering || got.Statewide != p.Statewide || got.DistrictName != p.District {
				t.Errorf("post %d: %s statewide=%v district=%q", p.ID, outcome, got.Statewide, got.DistrictName)
			}
			if updated.Year() != 2026 || updated.Month() != time.January {
				t.Errorf("post %d: a kept post's updated_at moved", p.ID)
			}
		}
		// Every post keeps its own signatures; the shared signer counts once.
		if n := f.votes(f.base + p.ID); n != cleanupSigners[p.ID] {
			t.Errorf("post %d: %d signatures, want %d", p.ID, n, cleanupSigners[p.ID])
		}
	}
	t.Logf("places (\"\" is statewide): %v", districts)
	if d := f.get(f.base + 9).DepartmentSlug; d != "health" {
		t.Errorf("post 9 department = %q", d)
	}

	if got := f.sent(); !slices.Equal(got, cleanupNotices) {
		t.Fatalf("notices: %v", got)
	}
	var plural, ta string
	if err := f.pool.QueryRow(ctx, `SELECT body, body_ta FROM notifications
		WHERE user_id = $1 AND type = 'petition_cleanup_helpline'`, f.users[8]).Scan(&plural, &ta); err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(plural, "Your posts are") || !strings.Contains(plural, "1100") || !strings.Contains(ta, "உங்கள் பதிவுகள்") {
		t.Errorf("plural text: %q / %q", plural, ta)
	}
	if f.pending() != 0 {
		t.Errorf("%d rows still pending", f.pending())
	}

	// A second boot changes nothing.
	before := f.state()
	if again := f.apply(); again != nil {
		t.Fatalf("second run applied: %s", again)
	}
	if after := f.state(); after != before {
		t.Errorf("second run changed rows:\n%s\n---\n%s", before, after)
	}
	if got := f.sent(); !slices.Equal(got, cleanupNotices) {
		t.Errorf("second run notices: %v", got)
	}

	// An admin's later decision stays, and every action can be undone.
	admin := f.user("Admin Person")
	for _, id := range []int{1, 21, 34} {
		if err := f.s.SetPetitionVisibility(ctx, f.base+id, "published", "", admin); err != nil {
			t.Fatalf("undo %d: %v", id, err)
		}
	}
	f.apply()
	for _, id := range []int{1, 21, 34} {
		if got := f.get(f.base + id).DisplayStatus; got != PetitionGathering {
			t.Errorf("republished post %d: %s", id, got)
		}
	}
	if n := f.votes(f.base + 9); n != 1 {
		t.Errorf("post 9 after unmerge: %d", n)
	}
}

func TestPetitionCleanupLeavesOtherDatabasesAlone(t *testing.T) {
	f := newCleanupFixture(t)
	for i := range f.list.Posts {
		f.list.Posts[i].TitleHash = strings.Repeat("0", 32)
	}
	before := f.state()
	if res := f.apply(); res != nil {
		t.Fatalf("applied on unmatched titles: %s", res)
	}
	var recorded bool
	if err := f.pool.QueryRow(context.Background(), `SELECT EXISTS (SELECT 1 FROM reference_data_refreshes WHERE version = $1)`,
		f.list.Version).Scan(&recorded); err != nil || recorded {
		t.Errorf("version recorded=%v %v", recorded, err)
	}
	if after := f.state(); after != before || len(f.sent()) != 0 {
		t.Errorf("rows or notices changed")
	}
}

func TestPetitionCleanupSkipsChangedPosts(t *testing.T) {
	f := newCleanupFixture(t)
	ctx := context.Background()
	admin := f.user("Admin Person")
	// Retitled: a hide target and a merge target (so its duplicate stays too).
	f.exec(`UPDATE proposals SET title = title || ' edited' WHERE id = ANY($1)`, []int{f.base + 10, f.base + 20})
	// Already decided by an admin, and already given a place.
	if err := f.s.SetPetitionVisibility(ctx, f.base+25, "hidden", "moderation", admin); err != nil {
		t.Fatal(err)
	}
	f.exec(`UPDATE proposals SET district_id = (SELECT id FROM districts WHERE name = 'Madurai') WHERE id = $1`, f.base+2)
	f.exec(`DELETE FROM notifications WHERE user_id = $1`, f.users[8])

	res := f.apply()
	want := []int{f.base + 10, f.base + 20, f.base + 25, f.base + 21}
	slices.Sort(want)
	slices.Sort(res.Skipped)
	if res.Hidden != 9 || res.Merged != 1 || res.Placed != 19 || !slices.Equal(res.Skipped, want) {
		t.Fatalf("result: %s", res)
	}
	if got := f.get(f.base + 10).DisplayStatus; got != PetitionGathering {
		t.Errorf("retitled post: %s", got)
	}
	if got := f.get(f.base + 21).DisplayStatus; got != PetitionGathering {
		t.Errorf("duplicate of a retitled post: %s", got)
	}
	if got := f.get(f.base + 25).HiddenReason; got != "moderation" {
		t.Errorf("admin's reason replaced: %q", got)
	}
	if got := f.get(f.base + 2).DistrictName; got != "Madurai" {
		t.Errorf("place replaced: %q", got)
	}
}

func TestPetitionCleanupNoticesSurviveARestart(t *testing.T) {
	f := newCleanupFixture(t)
	ctx := context.Background()
	f.s.SetNotifier(nil) // as if the process died right after the commit
	if res := f.apply(); res == nil || res.Notices != 0 || res.Hidden != 11 {
		t.Fatalf("result: %v", res)
	}
	if n := f.pending(); n != 13 {
		t.Fatalf("pending = %d, want 13", n)
	}
	// An admin undoes one before the notices go: that author is not told.
	admin := f.user("Admin Person")
	if err := f.s.SetPetitionVisibility(ctx, f.base+1, "published", "", admin); err != nil {
		t.Fatal(err)
	}

	// Next boot, with the worker pool running as in production.
	f.notif.Start()
	t.Cleanup(f.notif.Close)
	f.s.SetNotifier(f.notif)
	f.apply()
	want := slices.DeleteFunc(slices.Clone(cleanupNotices), func(s string) bool { return s == "11 cleanup_vague" })
	for deadline := time.Now().Add(10 * time.Second); f.pending() > 0 && time.Now().Before(deadline); {
		time.Sleep(20 * time.Millisecond)
	}
	if got := f.sent(); !slices.Equal(got, want) || f.pending() != 0 {
		t.Fatalf("notices: %v, pending %d", got, f.pending())
	}

	// Written but not yet marked when the process died: not sent twice, even
	// once the reader has opened it.
	f.exec(`UPDATE proposal_moderation_log SET notice_pending = true WHERE detail->>'cleanup' = $1 AND action <> 'edit'`, f.list.Version)
	f.exec(`UPDATE notifications SET read_at = now() WHERE user_id = ANY($1::uuid[])`, []string{f.users[8], f.users[14]})
	f.apply()
	if got := f.sent(); !slices.Equal(got, want) || f.pending() != 0 {
		t.Errorf("resent: %v, pending %d", got, f.pending())
	}
}
