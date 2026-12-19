package store

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"
)

// The list's conditions: the default view adds nothing to "published", and
// every filter is one parameterised condition.
func TestPetitionWhereFilters(t *testing.T) {
	where, args := petitionWhere(PetitionFilter{})
	if where != ` WHERE p.visibility = 'published'` || len(args) != 0 {
		t.Fatalf("default view: %q %v", where, args)
	}
	where, args = petitionWhere(PetitionFilter{Topic: "water", Stage: PetitionStageOfficial10k, DistrictID: 7, Department: "health"})
	for _, want := range []string{`p.department_slug = $1`, `p.topic = $2`, `p.upvotes >= $3`, `x.district_id = $4`} {
		if !strings.Contains(where, want) {
			t.Errorf("missing %q in %s", want, where)
		}
	}
	if !slices.Equal(args, []any{"health", "water", 10000, 7}) {
		t.Errorf("args %v", args)
	}
	for stage, want := range map[string]string{
		PetitionStageBelowGoal:  `p.milestone_level = 0`,
		PetitionStageCommunity:  `p.milestone_level > 0`,
		PetitionStageOfficial5l: `p.upvotes >= $1`,
	} {
		where, args := petitionWhere(PetitionFilter{Stage: stage})
		if !strings.Contains(where, want) || (stage == PetitionStageOfficial5l) != (len(args) == 1) {
			t.Errorf("%s: %q %v", stage, where, args)
		}
	}
	// An unknown stage never reaches SQL (ListPetitions refuses it first).
	if where, _ := petitionWhere(PetitionFilter{Stage: "viral"}); where != ` WHERE p.visibility = 'published'` {
		t.Errorf("unknown stage: %q", where)
	}
}

func TestPetitionGoal(t *testing.T) {
	if g := petitionGoal(nil, 30); g != nil {
		t.Errorf("no next goal: %+v", g)
	}
	n := 25
	if g := petitionGoal(&n, 6); g == nil || *g != (PetitionGoal{Target: 25, Remaining: 19}) {
		t.Errorf("6 of 25: %+v", g)
	}
}

func TestPetitionStageMatchesSQL(t *testing.T) {
	pool := testPool(t)
	for _, stage := range []string{PetitionStageBelowGoal, PetitionStageCommunity, PetitionStageOfficial10k, PetitionStageOfficial5l} {
		for _, level := range []int{0, 1, 3} {
			for _, count := range []int{0, 24, 9999, 10000, 499999, 500000} {
				args := []any{level, count}
				cond := petitionStageSQL(stage, func(v any) string {
					args = append(args, v)
					return "$3"
				})
				var got bool
				if err := pool.QueryRow(context.Background(), `SELECT `+cond+`
					FROM (SELECT $1::int AS milestone_level, $2::int AS upvotes) p`, args...).Scan(&got); err != nil {
					t.Fatalf("%s: %v", stage, err)
				}
				if want := petitionInStage(stage, level, count); got != want {
					t.Errorf("%s level %d count %d: SQL %v, Go %v", stage, level, count, got, want)
				}
			}
		}
	}
}

func TestPetitionDashboardFilters(t *testing.T) {
	f := newPetitionFixture(t)
	ctx := context.Background()
	// Two districts with no published petition yet, so the summary's
	// district count moves by exactly what this test adds.
	var d []int
	rows, err := f.pool.Query(ctx, `SELECT id FROM districts dd WHERE NOT EXISTS (SELECT 1 FROM proposals p
		WHERE p.visibility = 'published' AND p.district_id = dd.id) AND NOT EXISTS (SELECT 1 FROM proposal_districts x
		JOIN proposals p ON p.id = x.proposal_id AND p.visibility = 'published' WHERE x.district_id = dd.id) ORDER BY id LIMIT 2`)
	if err != nil {
		t.Fatal(err)
	}
	for rows.Next() {
		var id int
		if err := rows.Scan(&id); err != nil {
			t.Fatal(err)
		}
		d = append(d, id)
	}
	rows.Close()
	if len(d) < 2 {
		t.Skip("needs two districts without a published petition")
	}
	base, err := f.s.ListPetitions(ctx, PetitionFilter{})
	if err != nil {
		t.Fatal(err)
	}

	author := f.user("Kavitha R")
	fresh := f.petition(author, "Fresh water petition")       // 6 signatures, district d0
	community := f.petition(author, "Community bus petition") // a goal reached, then withdrawn below it
	big := f.petition(author, "Large hospital petition")      // past 10,000, across d0 and d1
	held := f.petition(author, "Held water petition")         // held for review: never listed
	f.exec(`UPDATE proposals SET district_id = $2, topic = 'water', upvotes = 6 WHERE id = $1`, fresh, d[0])
	f.exec(`UPDATE proposals SET topic = 'roads-transport', upvotes = 20, milestone_level = 1, milestone_at = now() WHERE id = $1`, community)
	f.exec(`UPDATE proposals SET statewide = true, topic = 'health', upvotes = 12000, milestone_level = 3, milestone_at = now() WHERE id = $1`, big)
	f.exec(`INSERT INTO proposal_districts (proposal_id, district_id) VALUES ($1, $2), ($1, $3)`, big, d[0], d[1])
	f.exec(`UPDATE proposals SET visibility = 'hidden', hidden_reason = 'review', topic = 'water', upvotes = 15000,
		milestone_level = 1, district_id = $2 WHERE id = $1`, held, d[1])

	list := func(filter PetitionFilter) []int {
		t.Helper()
		filter.Query = f.word
		page, err := f.s.ListPetitions(ctx, filter)
		if err != nil {
			t.Fatalf("list %+v: %v", filter, err)
		}
		ids := []int{}
		for _, p := range page.Items {
			ids = append(ids, p.ID)
		}
		if page.Total != len(ids) {
			t.Fatalf("total %d, items %v", page.Total, ids)
		}
		return ids
	}
	eq := func(what string, got []int, want ...int) {
		t.Helper()
		if !slices.Equal(got, want) {
			t.Errorf("%s = %v, want %v", what, got, want)
		}
	}
	eq("default", list(PetitionFilter{}), big, community, fresh)
	eq("topic water", list(PetitionFilter{Topic: "water"}), fresh)
	eq("topic health", list(PetitionFilter{Topic: "health"}), big)
	eq("below goal", list(PetitionFilter{Stage: PetitionStageBelowGoal}), fresh)
	eq("community", list(PetitionFilter{Stage: PetitionStageCommunity}), big, community)
	eq("10,000", list(PetitionFilter{Stage: PetitionStageOfficial10k}), big)
	eq("5,00,000", list(PetitionFilter{Stage: PetitionStageOfficial5l}))
	eq("district + stage", list(PetitionFilter{DistrictID: d[0], Stage: PetitionStageCommunity}), big)
	eq("second district", list(PetitionFilter{DistrictID: d[1]}), big)
	eq("topic + stage + newest", list(PetitionFilter{Topic: "water", Stage: PetitionStageBelowGoal, Sort: "new"}), fresh)
	// The author's own list still shows the held post; the stage applies there too.
	eq("mine, 10,000", list(PetitionFilter{Mine: true, ViewerID: author, Stage: PetitionStageOfficial10k}), held, big)

	for name, filter := range map[string]PetitionFilter{
		"topic": {Topic: "parks"}, "stage": {Stage: "viral"},
	} {
		if _, err := f.s.ListPetitions(ctx, filter); !errors.Is(err, ErrInvalidPetitionTopic) && !errors.Is(err, ErrInvalidPetitionStage) {
			t.Errorf("unknown %s: %v", name, err)
		}
	}

	page, err := f.s.ListPetitions(ctx, PetitionFilter{Query: f.word})
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range page.Items {
		switch p.ID {
		case fresh:
			if p.Goal == nil || *p.Goal != (PetitionGoal{Target: 25, Remaining: 19}) || p.TopicName != "Water" {
				t.Errorf("fresh: goal %+v topic %q", p.Goal, p.TopicName)
			}
		case community:
			// Reached 25 then fell to 20: the next goal is 100.
			if p.Goal == nil || *p.Goal != (PetitionGoal{Target: 100, Remaining: 80}) {
				t.Errorf("community: goal %+v", p.Goal)
			}
		case big:
			// Past the statewide ladder's last goal (2,000).
			if p.Goal != nil || p.NextMilestone != nil {
				t.Errorf("big: goal %+v", p.Goal)
			}
		}
	}
	s := page.Summary
	if s.Petitions-base.Summary.Petitions != 3 || s.ReachedGoal-base.Summary.ReachedGoal != 2 ||
		s.Districts-base.Summary.Districts != 2 || s.Signatures-base.Summary.Signatures != 12026 {
		t.Errorf("summary %+v, was %+v", s, base.Summary)
	}
}
