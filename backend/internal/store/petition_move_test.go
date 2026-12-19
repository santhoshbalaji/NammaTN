package store

import (
	"context"
	"errors"
	"testing"
)

func TestPetitionMoveIssueInput(t *testing.T) {
	src := &PetitionMoveSource{ID: 7, Title: "Streetlight out", Body: "Dark for a month.",
		AuthorID: "u1", ReporterName: "Kavitha · Chennai", DistrictID: 3, Area: "Anna Nagar 2nd Avenue"}

	in, err := PetitionMoveIssue(src, PetitionMoveInput{CategorySlug: "streetlights"})
	if err != nil {
		t.Fatalf("defaults: %v", err)
	}
	if in.Title != src.Title || in.DistrictID != 3 || in.LocationText != src.Area || in.ReporterID != "u1" ||
		in.ReporterName != src.ReporterName || !in.IsPublic || in.IdempotencyKey != "petition-move-7" {
		t.Errorf("defaults not taken from the petition: %+v", in)
	}

	five := 5
	in, err = PetitionMoveIssue(src, PetitionMoveInput{CategorySlug: "streetlights", DistrictID: &five,
		LocationText: " Near the bus stand ", Title: " Streetlight at the bus stand "})
	if err != nil {
		t.Fatalf("overrides: %v", err)
	}
	if in.DistrictID != 5 || in.LocationText != "Near the bus stand" || in.Title != "Streetlight at the bus stand" {
		t.Errorf("admin choices not used: %+v", in)
	}

	if in, _ := PetitionMoveIssue(src, PetitionMoveInput{CategorySlug: "women-safety"}); in.IsPublic {
		t.Error("a confidential category must not become a public report")
	}

	var bad PetitionInputError
	if _, err := PetitionMoveIssue(src, PetitionMoveInput{}); !errors.As(err, &bad) {
		t.Errorf("no category: got %v, want an input error", err)
	}
	placeless := &PetitionMoveSource{ID: 8, Title: "t", Body: "b"}
	if _, err := PetitionMoveIssue(placeless, PetitionMoveInput{CategorySlug: "other"}); !errors.As(err, &bad) {
		t.Errorf("no place at all: got %v, want an input error", err)
	}
	zero := 0
	if _, err := PetitionMoveIssue(src, PetitionMoveInput{CategorySlug: "other", DistrictID: &zero}); !errors.As(err, &bad) {
		t.Errorf("districtId 0: got %v, want an input error", err)
	}
}

func TestMovePetitionToReport(t *testing.T) {
	f, _ := moderationFixture(t)
	ctx := context.Background()
	issues := NewIssueStore(f.pool)

	var districtID int
	if err := f.pool.QueryRow(ctx, `SELECT id FROM districts ORDER BY id LIMIT 1`).Scan(&districtID); err != nil {
		t.Skipf("needs a seeded district: %v", err)
	}
	author := f.user("Kavitha R")
	id := f.petition(author, "Drain overflowing on 3rd street")
	f.exec(`UPDATE proposals SET district_id = $2, area = 'Kamaraj Nagar 3rd Street', body = 'Water stands for days.' WHERE id = $1`,
		id, districtID)

	move := func() int {
		t.Helper()
		src, err := f.s.PetitionMoveSource(ctx, id)
		if err != nil {
			t.Fatalf("source: %v", err)
		}
		in, err := PetitionMoveIssue(src, PetitionMoveInput{CategorySlug: "other"})
		if err != nil {
			t.Fatalf("input: %v", err)
		}
		issueID, err := issues.Create(ctx, in)
		if err != nil {
			t.Fatalf("create report: %v", err)
		}
		if err := f.s.FinishPetitionMove(ctx, id, issueID, ""); err != nil {
			t.Fatalf("finish: %v", err)
		}
		return issueID
	}
	issueID := move()
	t.Cleanup(func() {
		_, _ = f.pool.Exec(context.Background(), `DELETE FROM issue_idempotency WHERE key = $1`, PetitionMoveIdempotencyKey(id))
		_ = issues.Delete(context.Background(), issueID)
	})

	p := f.get(id)
	if p.HiddenReason != "place_problem" || p.MovedIssueID == nil || *p.MovedIssueID != issueID {
		t.Fatalf("petition after move: hidden %q, moved %v; want place_problem and %d", p.HiddenReason, p.MovedIssueID, issueID)
	}
	if _, err := f.s.GetPetition(ctx, id, "", false); !errors.Is(err, ErrNotFound) {
		t.Errorf("moved petition still public: %v", err)
	}

	var reporter, location, title string
	var gotDistrict *int
	if err := f.pool.QueryRow(ctx, `SELECT COALESCE(reporter_user_id::text,''), location_text, title, district_id
		FROM issues WHERE id = $1`, issueID).Scan(&reporter, &location, &title, &gotDistrict); err != nil {
		t.Fatalf("read report: %v", err)
	}
	if reporter != author || location != "Kamaraj Nagar 3rd Street" || gotDistrict == nil || *gotDistrict != districtID {
		t.Errorf("report: reporter %q location %q district %v", reporter, location, gotDistrict)
	}

	countMoved := func() (n int) {
		if err := f.pool.QueryRow(ctx, `SELECT count(*) FROM notifications WHERE user_id = $1 AND type = 'petition_moved' AND issue_id = $2`,
			author, issueID).Scan(&n); err != nil {
			t.Fatalf("notices: %v", err)
		}
		return n
	}
	if n := countMoved(); n != 1 {
		t.Errorf("author notices = %d, want 1", n)
	}

	// A retry finds the same report and tells nobody twice.
	if again := move(); again != issueID {
		t.Errorf("retry made report %d, want the same %d", again, issueID)
	}
	if n := countMoved(); n != 1 {
		t.Errorf("after retry author notices = %d, want 1", n)
	}

	// Publishing again undoes the move on the board; the report stays.
	if err := f.s.SetPetitionVisibility(ctx, id, "published", "", ""); err != nil {
		t.Fatalf("publish: %v", err)
	}
	if p := f.get(id); p.MovedIssueID != nil {
		t.Errorf("published petition still links report %d", *p.MovedIssueID)
	}

	// A merged petition cannot be moved.
	other := f.petition(author, "Same drain again")
	if err := f.s.MergePetitions(ctx, other, id, ""); err != nil {
		t.Fatalf("merge: %v", err)
	}
	if _, err := f.s.PetitionMoveSource(ctx, other); !errors.Is(err, ErrPetitionMerged) {
		t.Errorf("merged petition: got %v, want ErrPetitionMerged", err)
	}
}
