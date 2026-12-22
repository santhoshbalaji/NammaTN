package holidays

import (
	"testing"
	"time"
)

func TestAll(t *testing.T) {
	prev, inYear := "", 0
	for _, d := range All {
		at, err := time.Parse(time.DateOnly, d.Date)
		if err != nil || d.Date <= prev || d.Date > ListUntil || d.Name == "" || d.NameLocal == "" {
			t.Errorf("bad or unordered entry: %+v", d)
		}
		prev = d.Date
		if at.Year() == 2027 {
			inYear++
		}
	}
	// The order lists 24, two of them on one day (Independence Day and Milad-un-Nabi).
	if inYear != 23 {
		t.Errorf("%d holidays in 2027", inYear)
	}
}

func TestComing(t *testing.T) {
	got := Coming("2026-12-26", 2)
	if len(got) != 2 || got[0].Date != "2027-01-01" || got[1].Name != "Pongal" {
		t.Errorf("got %+v", got)
	}
	if got := Coming("2028-01-01", 3); got == nil || len(got) != 0 {
		t.Errorf("after the list: %v (must be an empty list, not null)", got)
	}
	if d, ok := On("2027-01-26"); !ok || d.Name != "Republic Day" {
		t.Errorf("On = %+v, %v", d, ok)
	}
}
