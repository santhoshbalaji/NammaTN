package store

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
	"testing"
)

func TestNormalizeDistrictList(t *testing.T) {
	if got, err := normalizeDistrictList([]int{9, 3, 9, 5}); err != nil || !slices.Equal(got, []int{3, 5, 9}) {
		t.Errorf("sorted and de-duplicated: %v %v", got, err)
	}
	if got, err := normalizeDistrictList(nil); err != nil || got != nil {
		t.Errorf("empty list: %v %v", got, err)
	}
	for name, ids := range map[string][]int{
		"one district":    {4},
		"one, repeated":   {4, 4},
		"eleven":          {1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11},
		"zero id":         {0, 3},
		"negative id":     {-1, 3},
		"beyond int32 id": {1 << 31, 3},
	} {
		var input PetitionInputError
		if _, err := normalizeDistrictList(ids); !errors.As(err, &input) {
			t.Errorf("%s: %v", name, err)
		}
	}
}

func TestPetitionTopics(t *testing.T) {
	want := []string{"health", "water", "roads-transport", "education", "local-amenities", "safety", "livelihood", "other"}
	got := PetitionTopics()
	if len(got) != len(want) {
		t.Fatalf("topics = %v", got)
	}
	for i, tp := range got {
		if tp.Slug != want[i] || tp.Name == "" || tp.NameLocal == "" {
			t.Errorf("topic %d = %+v", i, tp)
		}
	}
	got[0].Slug = "changed"
	if _, ok := petitionTopic("health"); !ok {
		t.Error("PetitionTopics must return a copy")
	}
	if _, ok := petitionTopic(""); ok {
		t.Error(`"" is not a topic`)
	}
}

// scopeFixture: three districts by id, and a petition with a department.
func scopeFixture(t *testing.T) (*petitionFixture, []int) {
	t.Helper()
	f, _ := moderationFixture(t)
	var ids []int
	rows, err := f.pool.Query(context.Background(), `SELECT id FROM districts ORDER BY id LIMIT 3`)
	if err != nil {
		t.Fatalf("districts: %v", err)
	}
	for rows.Next() {
		var id int
		if err := rows.Scan(&id); err != nil {
			t.Fatalf("district: %v", err)
		}
		ids = append(ids, id)
	}
	if rows.Close(); len(ids) < 3 {
		t.Skip("the test database needs three districts")
	}
	return f, ids
}

// lastEdit is the detail of a petition's newest "edit" log row.
func (f *petitionFixture) lastEdit(id int) map[string]any {
	f.t.Helper()
	var raw []byte
	if err := f.pool.QueryRow(context.Background(), `SELECT detail FROM proposal_moderation_log
		WHERE proposal_id = $1 AND action = 'edit' ORDER BY id DESC LIMIT 1`, id).Scan(&raw); err != nil {
		f.t.Fatalf("log: %v", err)
	}
	out := map[string]any{}
	if err := json.Unmarshal(raw, &out); err != nil {
		f.t.Fatalf("log detail: %v", err)
	}
	return out
}

func (f *petitionFixture) milestone(id int) (level int, at bool) {
	f.t.Helper()
	if err := f.pool.QueryRow(context.Background(), `SELECT milestone_level, milestone_at IS NOT NULL FROM proposals WHERE id = $1`,
		id).Scan(&level, &at); err != nil {
		f.t.Fatalf("milestone: %v", err)
	}
	return level, at
}

func TestPetitionAcrossSeveralDistricts(t *testing.T) {
	f, d := scopeFixture(t)
	ctx := context.Background()
	admin := f.user("Admin Person")
	id := f.petition(f.user("Kavitha R"), "Cardiac surgery in district hospitals")
	other := f.petition(f.user("Arun K"), "Bus shelter on the main road")
	f.exec(`UPDATE proposals SET district_id = $2 WHERE id = $1`, other, d[1])
	before := f.get(id)

	// A district list makes it statewide, with no single district.
	list, no, yes := []int{d[2], d[0], d[1], d[0]}, false, true
	if err := f.s.UpdatePetitionPlace(ctx, id, PetitionPlaceUpdate{DistrictIDs: &list}, admin); err != nil {
		t.Fatalf("set list: %v", err)
	}
	p := f.get(id)
	if !p.Statewide || p.DistrictID != nil || len(p.Districts) != 3 || p.Title != before.Title || p.Body != before.Body {
		t.Fatalf("after list: %+v", p)
	}
	got := []int{p.Districts[0].ID, p.Districts[1].ID, p.Districts[2].ID}
	slices.Sort(got)
	if !slices.Equal(got, []int{d[0], d[1], d[2]}) || p.Districts[0].Name == "" {
		t.Errorf("districts = %+v", p.Districts)
	}
	if detail := f.lastEdit(id); detail["scope"] == nil || detail["districtIds"] == nil {
		t.Errorf("log detail = %v", detail)
	}

	// Listed under each of its districts, and still under statewide.
	listed := func(f2 PetitionFilter) []int {
		f2.Query = f.word
		page, err := f.s.ListPetitions(ctx, f2)
		if err != nil {
			t.Fatalf("list: %v", err)
		}
		var ids []int
		for _, it := range page.Items {
			ids = append(ids, it.ID)
		}
		return ids
	}
	if ids := listed(PetitionFilter{DistrictID: d[1]}); !slices.Contains(ids, id) || !slices.Contains(ids, other) {
		t.Errorf("district %d lists %v", d[1], ids)
	}
	if ids := listed(PetitionFilter{DistrictID: d[2]}); !slices.Equal(ids, []int{id}) {
		t.Errorf("district %d lists %v", d[2], ids)
	}
	if ids := listed(PetitionFilter{Statewide: true}); !slices.Equal(ids, []int{id}) {
		t.Errorf("statewide lists %v", ids)
	}

	// Held or hidden, it is in no public district list.
	f.exec(`UPDATE proposals SET visibility = 'hidden', hidden_reason = 'review' WHERE id = $1`, id)
	if ids := listed(PetitionFilter{DistrictID: d[2]}); len(ids) != 0 {
		t.Errorf("held petition listed: %v", ids)
	}
	f.exec(`UPDATE proposals SET visibility = 'published', hidden_reason = '' WHERE id = $1`, id)

	// A district petition repeating its title is a duplicate of it, in any of
	// its districts and whatever its area; elsewhere it is not.
	title := f.get(id).Title
	if dup, err := f.s.FindDuplicatePetition(ctx, title, false, d[2], "Anna Nagar"); err != nil || dup != id {
		t.Errorf("duplicate in a listed district = %d %v", dup, err)
	}
	if dup, err := f.s.FindDuplicatePetition(ctx, title, true, 0, ""); err != nil || dup != id {
		t.Errorf("duplicate statewide = %d %v", dup, err)
	}
	var elsewhere int
	if err := f.pool.QueryRow(ctx, `SELECT id FROM districts WHERE id <> ALL($1) ORDER BY id LIMIT 1`, d).Scan(&elsewhere); err == nil {
		if dup, err := f.s.FindDuplicatePetition(ctx, title, false, elsewhere, ""); err != nil || dup != 0 {
			t.Errorf("duplicate in another district = %d %v", dup, err)
		}
	}
	similar, err := f.s.SimilarPetitions(ctx, title, false, d[0])
	if err != nil || len(similar) == 0 || similar[0].ID != id || similar[0].DistrictCount != 3 || !similar[0].Statewide {
		t.Errorf("similar = %+v %v", similar, err)
	}

	// Refused: a list with statewide false, with a single district, too short,
	// or with an unknown district.
	one, two, missing := []int{d[0]}, []int{d[0], d[1]}, []int{d[0], 1<<31 - 1}
	for name, in := range map[string]PetitionPlaceUpdate{
		"statewide false with a list": {DistrictIDs: &two, Statewide: &no},
		"district and list":           {DistrictIDs: &two, DistrictID: &d[0]},
		"one district":                {DistrictIDs: &one},
		"unknown district":            {DistrictIDs: &missing},
	} {
		var input PetitionInputError
		if err := f.s.UpdatePetitionPlace(ctx, id, in, admin); !errors.As(err, &input) {
			t.Errorf("%s: %v", name, err)
		}
	}
	if p := f.get(id); len(p.Districts) != 3 {
		t.Errorf("a refused change kept %d districts", len(p.Districts))
	}

	// One district again drops the list; so does plain statewide.
	if err := f.s.UpdatePetitionPlace(ctx, id, PetitionPlaceUpdate{DistrictID: &d[0]}, admin); err != nil {
		t.Fatalf("one district: %v", err)
	}
	if p := f.get(id); p.Statewide || p.DistrictID == nil || *p.DistrictID != d[0] || p.Districts != nil {
		t.Errorf("one district: %+v", p)
	}
	if err := f.s.UpdatePetitionPlace(ctx, id, PetitionPlaceUpdate{DistrictIDs: &two}, admin); err != nil {
		t.Fatalf("two districts: %v", err)
	}
	empty := []int{}
	if err := f.s.UpdatePetitionPlace(ctx, id, PetitionPlaceUpdate{DistrictIDs: &empty, Statewide: &yes}, admin); err != nil {
		t.Fatalf("plain statewide: %v", err)
	}
	if p := f.get(id); !p.Statewide || p.DistrictID != nil || p.Districts != nil {
		t.Errorf("plain statewide: %+v", p)
	}
	var rows int
	if err := f.pool.QueryRow(ctx, `SELECT count(*) FROM proposal_districts WHERE proposal_id = $1`, id).Scan(&rows); err != nil || rows != 0 {
		t.Errorf("district rows left: %d %v", rows, err)
	}
}

func TestScopeChangeRecomputesMilestone(t *testing.T) {
	f, d := scopeFixture(t)
	ctx := context.Background()
	admin := f.user("Admin Person")
	id := f.petition(f.user("Kavitha R"), "More doctors at the district hospital")

	// 30 signatures in a district: the first district goal (25) is reached.
	f.exec(`UPDATE proposals SET district_id = $2, statewide = false, upvotes = 30, milestone_level = 1, milestone_at = now()
		WHERE id = $1`, id, d[0])
	list := []int{d[0], d[1]}
	if err := f.s.UpdatePetitionPlace(ctx, id, PetitionPlaceUpdate{DistrictIDs: &list}, admin); err != nil {
		t.Fatalf("to several districts: %v", err)
	}
	// On the statewide ladder (100, 500, 2,000) 30 reaches nothing.
	if level, at := f.milestone(id); level != 0 || at {
		t.Errorf("after moving to the statewide ladder: level %d, milestone_at set %v", level, at)
	}
	if s := f.get(id).DisplayStatus; s != PetitionGathering {
		t.Errorf("display status = %s", s)
	}
	detail := f.lastEdit(id)
	scope, _ := detail["scope"].(map[string]any)
	levels, _ := detail["milestoneLevel"].(map[string]any)
	if scope == nil || levels == nil || scope["signatures"] != float64(30) ||
		levels["before"] != float64(1) || levels["after"] != float64(0) {
		t.Fatalf("log detail = %v", detail)
	}
	beforeScope, _ := scope["before"].(map[string]any)
	afterScope, _ := scope["after"].(map[string]any)
	if beforeScope["statewide"] != false || beforeScope["districtId"] != float64(d[0]) ||
		afterScope["statewide"] != true || afterScope["districtId"] != float64(0) || len(afterScope["districtIds"].([]any)) != 2 {
		t.Errorf("scope before %v after %v", beforeScope, afterScope)
	}

	// 150 signatures statewide (one goal, 100); back in one district the
	// district ladder (25, 100, 500) gives two.
	f.exec(`UPDATE proposals SET upvotes = 150, milestone_level = 1, milestone_at = now() WHERE id = $1`, id)
	if err := f.s.UpdatePetitionPlace(ctx, id, PetitionPlaceUpdate{DistrictID: &d[1]}, admin); err != nil {
		t.Fatalf("to one district: %v", err)
	}
	if level, at := f.milestone(id); level != 2 || !at {
		t.Errorf("after moving to the district ladder: level %d, milestone_at set %v", level, at)
	}

	// The same ladder keeps the level earned.
	list = []int{d[1], d[2]}
	f.exec(`UPDATE proposals SET statewide = true, district_id = NULL, upvotes = 90, milestone_level = 1 WHERE id = $1`, id)
	if err := f.s.UpdatePetitionPlace(ctx, id, PetitionPlaceUpdate{DistrictIDs: &list}, admin); err != nil {
		t.Fatalf("statewide to several districts: %v", err)
	}
	if level, _ := f.milestone(id); level != 1 {
		t.Errorf("same ladder: level %d", level)
	}
	if detail := f.lastEdit(id); detail["milestoneLevel"] != nil || detail["scope"] == nil {
		t.Errorf("same ladder log detail = %v", detail)
	}
}

func TestPetitionTopicUpdate(t *testing.T) {
	f, _ := moderationFixture(t)
	ctx := context.Background()
	admin := f.user("Admin Person")
	id := f.petition(f.user("Kavitha R"), "Clean drinking water in schools")
	if p := f.get(id); p.Topic != "" || p.TopicName != "" {
		t.Errorf("new petition topic = %q", p.Topic)
	}
	water, empty, unknown := "water", "", "weather"
	if err := f.s.UpdatePetitionPlace(ctx, id, PetitionPlaceUpdate{Topic: &water}, admin); err != nil {
		t.Fatalf("set topic: %v", err)
	}
	if p := f.get(id); p.Topic != "water" || p.TopicName != "Water" || p.TopicNameLocal == "" {
		t.Errorf("topic = %q %q %q", p.Topic, p.TopicName, p.TopicNameLocal)
	}
	if detail := f.lastEdit(id); detail["topic"] != "water" || detail["scope"] != nil {
		t.Errorf("log detail = %v", detail)
	}
	var input PetitionInputError
	if err := f.s.UpdatePetitionPlace(ctx, id, PetitionPlaceUpdate{Topic: &unknown}, admin); !errors.As(err, &input) {
		t.Errorf("unknown topic: %v", err)
	}
	if err := f.s.UpdatePetitionPlace(ctx, id, PetitionPlaceUpdate{Topic: &empty}, admin); err != nil {
		t.Fatalf("clear topic: %v", err)
	}
	if p := f.get(id); p.Topic != "" {
		t.Errorf("cleared topic = %q", p.Topic)
	}
}
