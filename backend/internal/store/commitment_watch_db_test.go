package store

import (
	"context"
	"errors"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// progressFixture runs the real commitment schema (EnsureSchema, evidence,
// watch) and the manifesto + evidence seeds in a throwaway Postgres schema.
// Needs TEST_DATABASE_URL; CI has no database, so this is the check that the
// SQL itself is valid (see #251).
func progressFixture(t *testing.T) *ProgressStore {
	t.Helper()
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL is required for commitment integration tests")
	}
	ctx := context.Background()
	root, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	schema := fmt.Sprintf("commit_test_%d", time.Now().UnixNano())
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
	// departments and districts share column names (id, name, created_at…)
	// with commitments on purpose: an unqualified join must fail here.
	if _, err = pool.Exec(ctx, `
		CREATE TABLE departments(id serial PRIMARY KEY, slug text UNIQUE, name text, created_at timestamptz DEFAULT now(), updated_at timestamptz DEFAULT now());
		CREATE TABLE districts(id int PRIMARY KEY, name text);
		INSERT INTO departments(slug, name) VALUES ('agriculture','Agriculture'), ('social-welfare','Social Welfare'), ('health','Health');`); err != nil {
		t.Fatal(err)
	}
	ps := NewProgressStore(pool)
	for _, f := range []func(context.Context) error{ps.EnsureSchema, ps.EnsureEvidenceSchema, ps.EnsureWatchSchema, ps.Seed} {
		if err := f(ctx); err != nil {
			t.Fatal(err)
		}
	}
	if n, err := ps.SeedCommitmentEvidence(ctx); err != nil || n != 41 {
		t.Fatalf("seed evidence: %d, %v", n, err)
	}
	return ps
}

func TestCommitmentReadsAgainstPostgres(t *testing.T) {
	ps := progressFixture(t)
	ctx := context.Background()

	all, err := ps.AllCommitments(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(all) != 24 || all[0].Stage != StageDelivering || all[0].DepartmentName == "" {
		t.Fatalf("AllCommitments: %d, first %+v", len(all), all[0])
	}
	sc, err := ps.GovernmentScorecard(ctx)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]int{StagePledged: 12, StageAnnounced: 3, StageFunded: 1, StageOrdered: 3, StageLaunched: 3, StageDelivering: 2}
	for k, v := range want {
		if sc.Overall.Stages[k] != v {
			t.Errorf("stage %s = %d, want %d", k, sc.Overall.Stages[k], v)
		}
	}
	if sc.Overall.WithOfficialStep != 12 || sc.LatestEvidenceDate != "2026-11-20" {
		t.Errorf("withStep %d latest %s", sc.Overall.WithOfficialStep, sc.LatestEvidenceDate)
	}
	d, err := ps.DepartmentAnnouncements(ctx, "agriculture")
	if err != nil || len(d.Commitments) != 2 {
		t.Fatalf("department: %v %+v", err, d)
	}
}

func TestCommitmentReviewQueueAgainstPostgres(t *testing.T) {
	ps := progressFixture(t)
	ctx := context.Background()
	if err := ps.UpsertWatchSource(ctx, "tn-press-releases", "Press releases", "https://www.tn.gov.in/press_release.php"); err != nil {
		t.Fatal(err)
	}
	ids, err := ps.ManifestoPledges(ctx)
	if err != nil || len(ids) != 24 {
		t.Fatalf("pledges: %d %v", len(ids), err)
	}
	lpg := ids["Six free LPG cylinders a year"]
	day := time.Date(2026, 11, 26, 0, 0, 0, 0, time.UTC)

	// A URL already used as evidence is never queued; a new one is, once.
	if ok, err := ps.QueueCandidate(ctx, "tn-press-releases", "https://cms.tn.gov.in/cms_migrated/document/press_release/pr240826_TNLA_12.pdf", "LPG", day, []int{lpg}, "", nil, []string{"lpg"}); err != nil || ok {
		t.Fatalf("evidence URL queued: %v %v", ok, err)
	}
	url := "https://cms.tn.gov.in/cms_migrated/document/press_release/pr261126_9999.pdf"
	for i, want := range []bool{true, false} {
		ok, err := ps.QueueCandidate(ctx, "tn-press-releases", url, "Annapoorani Super-6 LPG reimbursement begins", day, []int{lpg}, "", nil, []string{"annapoorani", "lpg"})
		if err != nil || ok != want {
			t.Fatalf("queue #%d: %v %v", i, ok, err)
		}
	}
	other := "https://cms.tn.gov.in/cms_migrated/document/press_release/pr261126_9998.pdf"
	if _, err := ps.QueueCandidate(ctx, "tn-press-releases", other, "Unrelated LPG safety drive", day, []int{lpg}, "", nil, []string{"lpg"}); err != nil {
		t.Fatal(err)
	}
	pending, err := ps.ListCandidates(ctx, "pending", 0)
	if err != nil || len(pending) != 2 || pending[0].Pledges[0] != "Six free LPG cylinders a year" || pending[0].SourceName != "Press releases" {
		t.Fatalf("pending: %v %+v", err, pending)
	}
	var cand, junk CommitmentCandidate
	for _, c := range pending {
		if c.URL == url {
			cand = c
		} else {
			junk = c
		}
	}

	bad := ApproveInput{CommitmentID: lpg, Stage: "pledged", Date: "2026-11-26", Summary: "too short", Publisher: "DIPR"}
	if _, err := ps.ApproveCandidate(ctx, cand.ID, bad, "u1"); err == nil {
		t.Fatal("invalid approval accepted")
	}
	in := ApproveInput{CommitmentID: lpg, Stage: StageLaunched, Date: "2026-11-26", Publisher: "DIPR", Coverage: "partial",
		Summary: "The first LPG reimbursements under Annapoorani Super-6 were credited."}
	e, err := ps.ApproveCandidate(ctx, cand.ID, in, "u1")
	if err != nil || e.ID == 0 || e.URL != url {
		t.Fatalf("approve: %v %+v", err, e)
	}
	if _, err := ps.ApproveCandidate(ctx, cand.ID, in, "u1"); !errors.Is(err, ErrCandidateNotPending) {
		t.Fatalf("second approve: %v", err)
	}
	if err := ps.RejectCandidate(ctx, junk.ID, "Safety drive, not the scheme", "u1"); err != nil {
		t.Fatal(err)
	}
	if err := ps.RejectCandidate(ctx, junk.ID, "again", "u1"); !errors.Is(err, ErrCandidateNotPending) {
		t.Fatalf("second reject: %v", err)
	}

	// The approved document is now public evidence and moves the pledge on.
	all, err := ps.AllCommitments(ctx)
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range all {
		if c.ID == lpg && (c.Stage != StageLaunched || !c.StagePartial) {
			t.Errorf("LPG pledge stage %s partial %v", c.Stage, c.StagePartial)
		}
	}
	approved, _ := ps.ListCandidates(ctx, "approved", 0)
	rejected, _ := ps.ListCandidates(ctx, "rejected", 0)
	if len(approved) != 1 || approved[0].EvidenceID == nil || len(rejected) != 1 || rejected[0].ReviewNote == "" {
		t.Errorf("approved %+v rejected %+v", approved, rejected)
	}
	if err := ps.MarkWatchRun(ctx, "tn-press-releases", 34, 2, nil); err != nil {
		t.Fatal(err)
	}
	src, err := ps.WatchSources(ctx)
	if err != nil || len(src) != 1 || src[0].LastSuccessAt == nil || src[0].LastItems != 34 {
		t.Errorf("sources: %v %+v", err, src)
	}
}

// A document matched to a budget announcement is published on the announcement.
func TestAnnouncementReviewAgainstPostgres(t *testing.T) {
	ps := progressFixture(t)
	ctx := context.Background()
	if _, err := ps.pool.Exec(ctx, `CREATE TABLE budget_announcements_registry(fiscal_year text, registry_id text, title text);
		INSERT INTO budget_announcements_registry VALUES ('2026-27','A-006','Vetri Laptop Scheme'), ('2026-27','A-049','Chennai Ring Main Pipeline')`); err != nil {
		t.Fatal(err)
	}
	if err := ps.UpsertWatchSource(ctx, "tn-press-releases", "Press releases", "https://www.tn.gov.in/press_release.php"); err != nil {
		t.Fatal(err)
	}
	fy, titles, err := ps.AnnouncementTitles(ctx)
	if err != nil || fy != "2026-27" || titles["A-006"] != "Vetri Laptop Scheme" {
		t.Fatalf("titles: %v %s %v", err, fy, titles)
	}
	url := "https://cms.tn.gov.in/cms_migrated/document/press_release/pr071126_9999.pdf"
	if ok, err := ps.QueueCandidate(ctx, "tn-press-releases", url, "CM orders implementation of the Vetri Laptop Scheme", time.Date(2026, 11, 7, 0, 0, 0, 0, time.UTC), nil, fy, []string{"A-006"}, []string{"vetri laptop"}); err != nil || !ok {
		t.Fatalf("queue: %v %v", ok, err)
	}
	pending, err := ps.ListCandidates(ctx, "pending", 0)
	if err != nil || len(pending) != 1 || pending[0].Announcements[0] != "A-006 · Vetri Laptop Scheme" || len(pending[0].CommitmentIDs) != 0 {
		t.Fatalf("pending: %v %+v", err, pending)
	}
	if _, err := ps.ApproveCandidate(ctx, pending[0].ID, ApproveInput{Target: "announcement", RegistryID: "A-999", Stage: StageOrdered, Date: "2026-11-07",
		Publisher: "DIPR", Summary: "The Chief Minister ordered the Vetri Laptop Scheme at ₹2,000 crore."}, "u1"); err == nil {
		t.Fatal("unknown announcement accepted")
	}
	e, err := ps.ApproveCandidate(ctx, pending[0].ID, ApproveInput{Target: "announcement", RegistryID: "A-006", Stage: StageOrdered, Date: "2026-11-07",
		Publisher: "DIPR", Summary: "The Chief Minister ordered the Vetri Laptop Scheme at ₹2,000 crore."}, "u1")
	if err != nil || e.ID == 0 {
		t.Fatalf("approve: %v", err)
	}
	var n int
	if err := ps.pool.QueryRow(ctx, `SELECT count(*) FROM announcement_evidence WHERE registry_id='A-006' AND stage='ordered'`).Scan(&n); err != nil || n != 1 {
		t.Fatalf("announcement evidence rows %d %v", n, err)
	}
	if st, _ := AnnouncementStage(true, []AnnouncementEvidence{{Stage: StageOrdered, Coverage: "full"}}); st != StageOrdered {
		t.Errorf("stage %s", st)
	}
	if st, _ := AnnouncementStage(true, nil); st != StageFunded {
		t.Errorf("funded base %s", st)
	}
	if st, _ := AnnouncementStage(false, nil); st != StageAnnounced {
		t.Errorf("announced base %s", st)
	}
}

// Budget announcements carry their stage and evidence from announcement_evidence.
func TestBudgetAnnouncementStagesAgainstPostgres(t *testing.T) {
	ps := progressFixture(t)
	ctx := context.Background()
	bs := NewBudgetTransparencyStore(ps.pool)
	if err := bs.EnsureSchema(ctx); err != nil {
		t.Fatal(err)
	}
	if err := bs.Seed(ctx); err != nil {
		t.Fatal(err)
	}
	if n, err := ps.SeedAnnouncementEvidence(ctx); err != nil || n != 40 {
		t.Fatalf("seed announcement evidence: %d %v", n, err)
	}
	list, err := bs.ListAnnouncements(ctx, "2026-27", "", "")
	if err != nil || len(list) < 100 {
		t.Fatalf("announcements: %d %v", len(list), err)
	}
	by := map[string]BudgetAnnouncement{}
	for _, a := range list {
		by[a.RegistryID] = a
	}
	if a := by["A-006"]; a.Stage != StageOrdered || len(a.Evidence) != 1 {
		t.Errorf("A-006 stage %s evidence %d", a.Stage, len(a.Evidence))
	}
	if a := by["A-075"]; a.Stage != StageDelivering || !a.StagePartial {
		t.Errorf("A-075 breakfast stage %s partial %v", a.Stage, a.StagePartial)
	}
	if a := by["A-001"]; a.Stage != StageFunded {
		t.Errorf("A-001 (money this year) stage %s", a.Stage)
	}
	if a := by["A-005"]; a.Stage != StageAnnounced {
		t.Errorf("A-005 (no amount) stage %s", a.Stage)
	}
}
