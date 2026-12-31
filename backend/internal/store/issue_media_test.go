package store

import (
	"context"
	"errors"
	"strings"
	"sync"
	"testing"
	"time"

	"nammatn/backend/internal/storage"
)

// fakeMedia is an in-memory two-bucket store for SyncIssueMedia tests.
type fakeMedia struct {
	mu   sync.Mutex
	pub  map[string]bool
	priv map[string]bool
	// onPublic runs once, just before a photo is made public.
	onPublic func()
	// leaveCopy makes the next move fail after copying, like a failed delete.
	leaveCopy bool
}

const (
	fakePub  = "https://media.test/uploads"
	fakePriv = "https://media.test/uploads-private"
)

func (f *fakeMedia) PublicKey(u string) (string, bool)  { return cutKey(fakePub, u) }
func (f *fakeMedia) PrivateKey(u string) (string, bool) { return cutKey(fakePriv, u) }
func (f *fakeMedia) PublicURL(k string) string          { return fakePub + "/" + k }
func (f *fakeMedia) PrivateURL(k string) string         { return fakePriv + "/" + k }
func (f *fakeMedia) MakePrivate(_ context.Context, k string) error {
	return f.move(f.pub, f.priv, k)
}
func (f *fakeMedia) MakePublic(_ context.Context, k string) error {
	if run := f.onPublic; run != nil {
		f.onPublic = nil
		run()
	}
	return f.move(f.priv, f.pub, k)
}
func (f *fakeMedia) SignedURL(_ context.Context, k string) (string, error) {
	return fakePriv + "/" + k + "?sig=1", nil
}
func (f *fakeMedia) move(from, to map[string]bool, k string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if from[k] {
		to[k] = true
		if f.leaveCopy {
			f.leaveCopy = false
			return errors.New("delete failed")
		}
		delete(from, k)
		return nil
	}
	if to[k] {
		return nil
	}
	return storage.ErrMediaMissing
}

func cutKey(base, u string) (string, bool) {
	if !strings.HasPrefix(u, base+"/") || strings.Contains(u, "?") {
		return "", false
	}
	return strings.TrimPrefix(u, base+"/"), true
}

// TestIssueMediaFollowsVisibility: hiding a report moves its photo, fix photo
// and update photos to the private bucket (stored URLs switch, readers get
// signed links); publishing moves them back; the reconcile catches a report
// hidden behind the store's back.
func TestIssueMediaFollowsVisibility(t *testing.T) {
	pool := testPool(t)
	ctx := context.Background()
	s := NewIssueStore(pool)
	fm := &fakeMedia{pub: map[string]bool{}, priv: map[string]bool{}}
	SetPrivateMedia(fm)
	t.Cleanup(func() { SetPrivateMedia(nil) })

	var districtID int
	if err := pool.QueryRow(ctx, `SELECT id FROM districts ORDER BY id LIMIT 1`).Scan(&districtID); err != nil {
		t.Fatalf("need a seeded district: %v", err)
	}
	var reporterID string
	if err := pool.QueryRow(ctx, `SELECT id::text FROM users LIMIT 1`).Scan(&reporterID); err != nil {
		t.Fatalf("need a seeded user: %v", err)
	}
	for _, k := range []string{"issues/a.jpg", "issues/b.jpg", "issues/c.jpg", "issues/d.jpg"} {
		fm.pub[k] = true
	}
	id, err := s.Create(ctx, CreateIssueInput{
		Title: "media-test report", CategorySlug: "other", DistrictID: districtID,
		ReporterID: reporterID, ReporterName: "Media Test", IsPublic: true, PhotoURL: fakePub + "/issues/a.jpg",
	})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	t.Cleanup(func() { _ = s.Delete(context.Background(), id) })
	if _, err := s.AddUpdate(ctx, AddUpdateInput{IssueID: id, UserID: reporterID, Body: "photo", PhotoURL: fakePub + "/issues/b.jpg"}); err != nil {
		t.Fatalf("add update: %v", err)
	}
	if _, err := pool.Exec(ctx, `UPDATE issues SET fixed_photo_url = $2 WHERE id = $1`, id, fakePub+"/issues/c.jpg"); err != nil {
		t.Fatal(err)
	}

	stored := func() (photo, fixed, upd string) {
		t.Helper()
		_ = pool.QueryRow(ctx, `SELECT photo_url, fixed_photo_url, (SELECT photo_url FROM issue_updates WHERE issue_id=$1 AND photo_url<>'' LIMIT 1) FROM issues WHERE id=$1`, id).Scan(&photo, &fixed, &upd)
		return
	}

	// Moderator hide → all three photos private.
	if err := s.AdminSetVisibility(ctx, id, false, ""); err != nil {
		t.Fatalf("admin hide: %v", err)
	}
	p, f, u := stored()
	if p != fakePriv+"/issues/a.jpg" || f != fakePriv+"/issues/c.jpg" || u != fakePriv+"/issues/b.jpg" {
		t.Fatalf("after hide stored = %s | %s | %s", p, f, u)
	}
	if fm.pub["issues/a.jpg"] || !fm.priv["issues/a.jpg"] || fm.pub["issues/b.jpg"] || fm.pub["issues/c.jpg"] {
		t.Fatalf("objects not moved: pub=%v priv=%v", fm.pub, fm.priv)
	}
	d, err := s.Get(ctx, id, reporterID)
	if err != nil || d.PhotoURL != fakePriv+"/issues/a.jpg?sig=1" || d.FixedPhotoURL != fakePriv+"/issues/c.jpg?sig=1" {
		t.Fatalf("reader should get signed links: %+v, %v", d, err)
	}
	ups, _ := s.ListUpdates(ctx, id)
	if len(ups) == 0 || ups[0].PhotoURL != fakePriv+"/issues/b.jpg?sig=1" {
		t.Fatalf("update photo not signed: %+v", ups)
	}

	// A photo added while hidden goes straight to the private bucket.
	if _, err := s.AddUpdate(ctx, AddUpdateInput{IssueID: id, UserID: reporterID, Body: "more", PhotoURL: fakePub + "/issues/d.jpg"}); err != nil {
		t.Fatalf("add update while hidden: %v", err)
	}
	if fm.pub["issues/d.jpg"] || !fm.priv["issues/d.jpg"] {
		t.Fatal("new photo on a hidden report stayed public")
	}

	// Admin publish → everything public again, plain URLs.
	if err := s.AdminSetVisibility(ctx, id, true, ""); err != nil {
		t.Fatalf("admin publish: %v", err)
	}
	p, f, u = stored()
	if !strings.HasPrefix(p, fakePub+"/") || !strings.HasPrefix(f, fakePub+"/") || !strings.HasPrefix(u, fakePub+"/") || len(fm.priv) != 0 {
		t.Fatalf("after publish stored = %s | %s | %s, private = %v", p, f, u, fm.priv)
	}

	// Hidden behind the store's back (e.g. a SQL fix) → the reconcile moves it.
	if _, err := pool.Exec(ctx, `UPDATE issues SET is_public = FALSE WHERE id = $1`, id); err != nil {
		t.Fatal(err)
	}
	if n, err := s.ReconcileIssueMedia(ctx); err != nil || n < 1 {
		t.Fatalf("reconcile: n=%d err=%v", n, err)
	}
	if p, _, _ = stored(); p != fakePriv+"/issues/a.jpg" {
		t.Fatalf("reconcile left photo at %s", p)
	}
	// Nothing left to do on a second pass.
	if n, err := s.ReconcileIssueMedia(ctx); err != nil || n != 0 {
		t.Fatalf("second reconcile: n=%d err=%v", n, err)
	}
}

func TestSignMediaURL(t *testing.T) {
	SetPrivateMedia(&fakeMedia{pub: map[string]bool{}, priv: map[string]bool{}})
	t.Cleanup(func() { SetPrivateMedia(nil) })
	if got := signMediaURL(fakePriv + "/issues/x.jpg"); got != fakePriv+"/issues/x.jpg?sig=1" {
		t.Errorf("private: %s", got)
	}
	if got := signMediaURL(fakePub + "/issues/x.jpg"); got != fakePub+"/issues/x.jpg" {
		t.Errorf("public must stay as is: %s", got)
	}
	SetPrivateMedia(nil)
	if got := signMediaURL(fakePriv + "/issues/x.jpg"); got != fakePriv+"/issues/x.jpg" {
		t.Errorf("no media: %s", got)
	}
}

// TestIssueMediaHiddenWhilePublishing: a moderator hides the report while its photo
// is on the way to the public bucket. The photo must end up private.
func TestIssueMediaHiddenWhilePublishing(t *testing.T) {
	t.Run("moved", func(t *testing.T) { hiddenWhilePublishing(t, false) })
	t.Run("copied, delete failed", func(t *testing.T) { hiddenWhilePublishing(t, true) })
}

func hiddenWhilePublishing(t *testing.T, failedDelete bool) {
	f := newReviewFixture(t)
	ctx := context.Background()
	fm := &fakeMedia{pub: map[string]bool{"issues/race.jpg": true}, priv: map[string]bool{}}
	SetPrivateMedia(fm)
	t.Cleanup(func() { SetPrivateMedia(nil) })
	id := f.issue(CreateIssueInput{PhotoURL: fakePub + "/issues/race.jpg"})
	if err := f.s.AdminSetVisibility(ctx, id, false, f.admin); err != nil {
		t.Fatal(err)
	}
	hidden := make(chan error, 1)
	fm.onPublic = func() {
		go func() { hidden <- f.s.AdminSetVisibility(ctx, id, false, f.admin) }()
		select {
		case err := <-hidden:
			t.Errorf("the hide did not wait for the photo to arrive: %v", err)
			hidden <- err
		case <-time.After(300 * time.Millisecond):
		}
	}
	fm.leaveCopy = failedDelete
	if err := f.s.AdminSetVisibility(ctx, id, true, f.admin); err != nil {
		t.Fatal(err)
	}
	if err := <-hidden; err != nil {
		t.Fatal(err)
	}
	if d := f.get(id); d.IsPublic || fm.pub["issues/race.jpg"] || !fm.priv["issues/race.jpg"] {
		t.Errorf("hidden report %v, photo public %v", !d.IsPublic, fm.pub["issues/race.jpg"])
	}
}

// TestIssuePhotoHidden: a photo with private details leaves public view while its
// report stays, also when the report is hidden and published again.
func TestIssuePhotoHidden(t *testing.T) {
	f := newReviewFixture(t)
	ctx := context.Background()
	const key = "issues/private-details.jpg"
	fm := &fakeMedia{pub: map[string]bool{key: true}, priv: map[string]bool{}}
	SetPrivateMedia(fm)
	t.Cleanup(func() { SetPrivateMedia(nil) })
	id := f.issue(CreateIssueInput{ReporterID: f.user("anna"), PhotoURL: fakePub + "/" + key})

	// The file could not be taken away: the page already hides it, and asking again finishes it.
	fm.leaveCopy = true
	if err := f.s.SetIssuePhotoHidden(ctx, id, true, f.admin); err == nil {
		t.Fatal("a public copy left behind must be reported")
	}
	if d := f.get(id); d.PhotoURL != "" || !d.PhotoHidden || !d.IsPublic {
		t.Fatalf("hidden = %q %v %v", d.PhotoURL, d.PhotoHidden, d.IsPublic)
	}
	if err := f.s.SetIssuePhotoHidden(ctx, id, true, f.admin); err != nil {
		t.Fatal(err)
	}
	if fm.pub[key] || !fm.priv[key] {
		t.Fatalf("file not private: %v %v", fm.pub, fm.priv)
	}

	for _, public := range []bool{false, true} {
		if err := f.s.AdminSetVisibility(ctx, id, public, f.admin); err != nil {
			t.Fatal(err)
		}
		if d := f.get(id); fm.pub[key] || d.PhotoURL != "" {
			t.Fatalf("public=%v brought the photo back", public)
		}
	}

	if err := f.s.SetIssuePhotoHidden(ctx, id, false, f.admin); err != nil {
		t.Fatal(err)
	}
	if d := f.get(id); d.PhotoURL != fakePub+"/"+key || d.PhotoHidden || !fm.pub[key] {
		t.Fatalf("put back = %q %v", d.PhotoURL, d.PhotoHidden)
	}
	var notes int
	if err := f.s.pool.QueryRow(ctx, `SELECT count(*) FROM issue_updates WHERE issue_id = $1 AND official_kind = 'platform'`, id).Scan(&notes); err != nil || notes != 2 {
		t.Errorf("notes = %d, %v", notes, err)
	}

	var review IssueReviewError
	if err := f.s.SetIssuePhotoHidden(ctx, f.issue(CreateIssueInput{ReporterID: f.user("bala")}), true, f.admin); !errors.As(err, &review) {
		t.Errorf("no photo: %v", err)
	}
}
