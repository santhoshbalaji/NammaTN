package store

import (
	"context"
	"errors"
	"slices"
	"sync"
	"testing"
)

// districts returns two different district ids.
func (f *petitionFixture) districts() (int, int) {
	f.t.Helper()
	var a, b int
	if err := f.pool.QueryRow(context.Background(),
		`SELECT min(id), max(id) FROM districts`).Scan(&a, &b); err != nil || a == b {
		f.t.Fatalf("districts: %d %d %v", a, b, err)
	}
	return a, b
}

func similarIDs(t *testing.T, s *ParticipationStore, title string, statewide bool, district int) []int {
	t.Helper()
	got, err := s.SimilarPetitions(context.Background(), title, statewide, district)
	if err != nil {
		t.Fatalf("similar %q: %v", title, err)
	}
	ids := []int{}
	for _, p := range got {
		ids = append(ids, p.ID)
	}
	return ids
}

// Both paths: pg_trgm similarity, and the shared-words fallback without it.
func TestSimilarPetitions(t *testing.T) {
	f := newPetitionFixture(t)
	if !f.s.trigramOK {
		t.Skip("pg_trgm is not available in the test database")
	}
	here, there := f.districts()
	// The unique word is in every title, so only this run's rows are close.
	title := "Library reading room " + f.word
	author := f.user("Kavitha")
	add := func(suffix string) int { return f.petition(author, "Library reading room"+suffix) }
	local, wide, unplaced, elsewhere, hidden, merged, phone :=
		add(""), add(""), add(""), add(""), add(""), add(""), add(" 9000000000")
	unrelated := f.petition(author, "Drinking water supply")
	f.exec(`UPDATE proposals SET district_id=$2 WHERE id = ANY($1)`, []int{local, hidden, merged, phone, unrelated}, here)
	f.exec(`UPDATE proposals SET statewide=true, upvotes=5 WHERE id=$1`, wide)
	f.exec(`UPDATE proposals SET district_id=$2 WHERE id=$1`, elsewhere, there)
	f.exec(`UPDATE proposals SET visibility='hidden' WHERE id=$1`, hidden)
	f.exec(`UPDATE proposals SET visibility='merged' WHERE id=$1`, merged)

	for _, trigram := range []bool{true, false} {
		f.s.trigramOK = trigram
		// Ties on score go to the most signed. Not another district, hidden,
		// merged, or a title carrying a number.
		if got := similarIDs(t, f.s, title, false, here); !slices.Equal(got, []int{wide, local, unplaced}) {
			t.Errorf("trigram=%v district: %v, want %v", trigram, got, []int{wide, local, unplaced})
		}
		// A statewide draft is compared with every place, three at most.
		if got := similarIDs(t, f.s, title, true, 0); !slices.Equal(got, []int{wide, local, unplaced}) {
			t.Errorf("trigram=%v statewide: %v", trigram, got)
		}
		if got := similarIDs(t, f.s, "Night bus for nurses", false, here); len(got) != 0 {
			t.Errorf("trigram=%v unrelated: %v", trigram, got)
		}
		// Wildcards in a title are text.
		if got := similarIDs(t, f.s, "%%%%% _____ \\\\\\\\\\", true, 0); len(got) != 0 {
			t.Errorf("trigram=%v wildcards: %v", trigram, got)
		}
	}

	f.s.trigramOK = false
	percent := f.petition(author, "Cut the 100%fees hostel_rent")
	f.exec(`UPDATE proposals SET statewide=true WHERE id=$1`, percent)
	if got := similarIDs(t, f.s, "100%fees hostel_rent", true, 0); !slices.Equal(got, []int{percent}) {
		t.Errorf("escaped words: %v", got)
	}
	// One shared word is not enough; % must not stand for anything.
	if got := similarIDs(t, f.s, "Library tickets", true, 0); len(got) != 0 {
		t.Errorf("one word: %v", got)
	}
	if got := similarIDs(t, f.s, "libr%room host%rent", true, 0); len(got) != 0 {
		t.Errorf("wildcard as text: %v", got)
	}

	out, err := f.s.SimilarPetitions(context.Background(), title, false, here)
	if err != nil || len(out) != 3 || out[0].SignatureCount != 5 || !out[0].Statewide || out[1].DistrictName == "" {
		t.Errorf("similar fields: %+v %v", out, err)
	}
}

// Tamil titles must match themselves whatever the database's locale does with
// vowel signs.
func TestSimilarAndDuplicateTamil(t *testing.T) {
	f := newPetitionFixture(t)
	ctx := context.Background()
	author := f.user("Kavitha")
	id := f.petition(author, "ஒவ்வொரு வட்டத்திலும் பொது நூலகம் வேண்டும்")
	f.exec(`UPDATE proposals SET statewide=true WHERE id=$1`, id)
	title := "ஒவ்வொரு வட்டத்திலும் பொது நூலகம் வேண்டும் " + f.word
	for _, trigram := range []bool{f.s.trigramOK, false} {
		f.s.trigramOK = trigram
		if got := similarIDs(t, f.s, title, true, 0); !slices.Contains(got, id) {
			t.Errorf("trigram=%v: %v, want %d", trigram, got, id)
		}
	}
	if got, err := f.s.FindDuplicatePetition(ctx, title+"!", true, 0, ""); err != nil || got != id {
		t.Errorf("duplicate = %d %v, want %d", got, err, id)
	}
	other := "ஒவ்வொரு வட்டத்திலும் பொது நூலகம் வேண்டம் " + f.word // one vowel sign fewer
	if got, err := f.s.FindDuplicatePetition(ctx, other, true, 0, ""); err != nil || got != 0 {
		t.Errorf("a different word matched: %d %v", got, err)
	}
}

func TestCreatePetition(t *testing.T) {
	f := newPetitionFixture(t)
	ctx := context.Background()
	here, there := f.districts()
	author, other := f.user("Kavitha R"), f.user("Ravi")
	in := CreatePetitionInput{
		Title: "Night library for students " + f.word, Body: "Open late.", Area: "Old town",
		DistrictID: here, AuthorID: author,
	}

	// A double tap: one petition, signed once by its author.
	var wg sync.WaitGroup
	ids, created, errs := make([]int, 2), make([]bool, 2), make([]error, 2)
	for i := range 2 {
		wg.Go(func() { ids[i], created[i], errs[i] = f.s.CreatePetition(ctx, in) })
	}
	wg.Wait()
	if errs[0] != nil || errs[1] != nil || ids[0] != ids[1] || created[0] == created[1] {
		t.Fatalf("double tap: %v %v %v", ids, created, errs)
	}
	id := ids[0]
	p, err := f.s.GetPetition(ctx, id, author, false)
	if err != nil {
		t.Fatal(err)
	}
	if p.SignatureCount != 1 || !p.Signed || !p.Mine || p.DisplayStatus != PetitionGathering ||
		p.Area != "Old town" || p.DistrictID == nil || *p.DistrictID != here || p.MilestoneAt != nil {
		t.Fatalf("created: %+v", p)
	}
	if r := f.sign(id, author, true); r.SignatureCount != 1 {
		t.Fatalf("author counted twice: %+v", r)
	}

	// The same title again, however it is punctuated, is the same petition.
	again := in
	again.Title = "night  LIBRARY for students, " + f.word + "!"
	if got, err := f.s.RecentOwnPetition(ctx, author, again.Title); err != nil || got != id {
		t.Errorf("recent own = %d %v", got, err)
	}
	if got, err := f.s.RecentOwnPetition(ctx, other, again.Title); err != nil || got != 0 {
		t.Errorf("someone else's recent own = %d %v", got, err)
	}

	// Someone else cannot start it again in the same place.
	theirs := again
	theirs.AuthorID = other
	var duplicate *DuplicatePetitionError
	if _, _, err := f.s.CreatePetition(ctx, theirs); !errors.As(err, &duplicate) || duplicate.ID != id {
		t.Fatalf("duplicate: %v", err)
	}
	for name, c := range map[string]struct {
		statewide bool
		district  int
		area      string
		want      int
	}{
		"same place":                     {false, here, "Old town", id},
		"same area, written differently": {false, here, " OLD-town ", id},
		"another area":                   {false, here, "New town", 0},
		"the whole district":             {false, here, "", 0},
		"another district":               {false, there, "Old town", 0},
		"statewide":                      {true, 0, "", 0},
	} {
		if got, err := f.s.FindDuplicatePetition(ctx, theirs.Title, c.statewide, c.district, c.area); err != nil || got != c.want {
			t.Errorf("%s: %d %v, want %d", name, got, err, c.want)
		}
	}
	// The same ask for another locality in the district is its own petition.
	elsewhere := theirs
	elsewhere.Area, elsewhere.AuthorID = "New town", f.user("Selvi")
	if next, made, err := f.s.CreatePetition(ctx, elsewhere); err != nil || !made || next == id {
		t.Fatalf("another area: %d %v %v", next, made, err)
	}
	theirs.DistrictID, theirs.Statewide, theirs.Area = 0, true, ""
	wide, made, err := f.s.CreatePetition(ctx, theirs)
	if err != nil || !made || wide == id {
		t.Fatalf("statewide twin: %d %v %v", wide, made, err)
	}

	// Ten minutes later the author's own copy is just a duplicate.
	f.exec(`UPDATE proposals SET created_at = now() - interval '11 minutes' WHERE id=$1`, id)
	if _, _, err := f.s.CreatePetition(ctx, in); !errors.As(err, &duplicate) || duplicate.ID != id {
		t.Errorf("late repeat: %v", err)
	}
	// Only published petitions block.
	f.exec(`UPDATE proposals SET visibility='hidden' WHERE id=$1`, id)
	if got, err := f.s.FindDuplicatePetition(ctx, in.Title, false, here, in.Area); err != nil || got != 0 {
		t.Errorf("hidden blocks: %d %v", got, err)
	}

	// A ladder that starts at 1 is reached by the author alone.
	f.s.SetMilestones(PetitionMilestones{District: []int{1, 5}})
	in.Title = "A second petition " + f.word
	first, _, err := f.s.CreatePetition(ctx, in)
	if err != nil {
		t.Fatal(err)
	}
	if p, err = f.s.GetPetition(ctx, first, "", false); err != nil || p.DisplayStatus != PetitionResponseRequested || *p.NextMilestone != 5 {
		t.Errorf("milestone at creation: %+v %v", p, err)
	}
}

func TestPetitionRefs(t *testing.T) {
	f := newPetitionFixture(t)
	here, _ := f.districts()
	var slug string
	if err := f.pool.QueryRow(context.Background(), `SELECT slug FROM departments LIMIT 1`).Scan(&slug); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		slug       string
		district   int
		okD, okDis bool
	}{{"", 0, true, true}, {slug, here, true, true}, {"no-such", 0, false, true}, {"", 2_000_000_000, true, false}} {
		d, dis, err := f.s.PetitionRefs(context.Background(), c.slug, c.district)
		if err != nil || d != c.okD || dis != c.okDis {
			t.Errorf("%q %d: %v %v %v", c.slug, c.district, d, dis, err)
		}
	}
}
