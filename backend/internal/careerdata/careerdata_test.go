package careerdata

import (
	"testing"

	"nammatn/backend/internal/jobdata"
)

func TestBoards(t *testing.T) {
	seen := map[string]bool{}
	used := map[string]bool{}
	for _, c := range careers {
		used[c.Board] = true
	}
	for _, b := range boards {
		if seen[b.Key] || !reID.MatchString(b.Key) || b.URL == "" {
			t.Errorf("board %+v", b)
		}
		seen[b.Key] = true
		if err := jobdata.CheckText("name", b.Name, 160); err != nil {
			t.Errorf("%s: %v", b.Key, err)
		}
		if !used[b.Key] {
			t.Errorf("%s recruits for no post", b.Key)
		}
	}
}

func TestCareers(t *testing.T) {
	seen := map[string]bool{}
	group := map[string]int{}
	for _, c := range careers {
		if seen[c.ID] {
			t.Errorf("%s is there twice", c.ID)
		}
		seen[c.ID] = true
		group[c.Group]++
		if err := c.Check(); err != nil {
			t.Errorf("%s: %v", c.ID, err)
		}
	}
	for _, g := range Groups {
		if group[g.Key] == 0 {
			t.Errorf("no post in %s", g.Key)
		}
	}
}
