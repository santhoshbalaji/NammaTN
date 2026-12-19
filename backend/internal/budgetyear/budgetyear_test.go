package budgetyear

import (
	"reflect"
	"testing"
	"time"
)

func at(s string) time.Time {
	t, err := time.Parse(time.RFC3339, s)
	if err != nil {
		panic(err)
	}
	return t
}

func TestParseFormat(t *testing.T) {
	for _, fy := range []string{"2026-27", "2009-10", "1999-00"} {
		start, err := Parse(fy)
		if err != nil {
			t.Fatalf("Parse(%q): %v", fy, err)
		}
		if got := Format(start); got != fy {
			t.Errorf("Format(Parse(%q)) = %q", fy, got)
		}
	}
	for _, bad := range []string{"", "2026", "2026-28", "2026/27", "26-27", "abcd-ef", "2026-27 "} {
		if Valid(bad) {
			t.Errorf("Valid(%q) = true", bad)
		}
	}
	if p, _ := Previous("2027-28"); p != "2026-27" {
		t.Errorf("Previous(2027-28) = %q", p)
	}
	if p, _ := Previous("2000-01"); p != "1999-00" {
		t.Errorf("Previous(2000-01) = %q", p)
	}
}

func TestRunningTurnsOverAtMidnightIST(t *testing.T) {
	cases := map[string]string{
		"2027-03-31T18:29:59Z": "2026-27", // 23:59:59 IST on 31 March
		"2027-03-31T18:30:00Z": "2027-28", // 00:00 IST on 1 April
		"2027-02-15T06:00:00Z": "2026-27",
		"2026-12-04T10:00:00Z": "2026-27",
		"2027-01-01T00:00:00Z": "2026-27",
	}
	for now, want := range cases {
		if got := Running(at(now)); got != want {
			t.Errorf("Running(%s) = %q, want %q", now, got, want)
		}
	}
}

func TestCurrent(t *testing.T) {
	pub := []string{"2025-26", "2026-27"}
	// Today: the newest published year that has started.
	if got := Current(at("2026-12-04T10:00:00Z"), pub); got != "2026-27" {
		t.Errorf("Dec 2026 = %q", got)
	}
	// Budget 2027-28 presented and published in February: still 2026-27
	// until 1 April, then 2027-28 with no deploy.
	pub2 := append(pub, "2027-28")
	if got := Current(at("2027-02-20T10:00:00Z"), pub2); got != "2026-27" {
		t.Errorf("Feb 2027 = %q", got)
	}
	if got := Current(at("2027-03-31T18:30:00Z"), pub2); got != "2027-28" {
		t.Errorf("1 Apr 2027 = %q", got)
	}
	// April 2027 but 2027-28 not published yet: keep the last published year.
	if got := Current(at("2027-04-10T10:00:00Z"), pub); got != "2026-27" {
		t.Errorf("Apr 2027 without 2027-28 = %q", got)
	}
	// Nothing published: the running year.
	if got := Current(at("2026-12-04T10:00:00Z"), nil); got != "2026-27" {
		t.Errorf("nothing published = %q", got)
	}
	// Junk is ignored.
	if got := Current(at("2026-12-04T10:00:00Z"), []string{"bad", "2024-25"}); got != "2024-25" {
		t.Errorf("junk = %q", got)
	}
}

func TestUpcoming(t *testing.T) {
	now := at("2027-02-20T10:00:00Z")
	got := Upcoming(now, []string{"2028-29", "2026-27", "2027-28", "2027-28", "x"})
	if want := []string{"2027-28", "2028-29"}; !reflect.DeepEqual(got, want) {
		t.Errorf("Upcoming = %v, want %v", got, want)
	}
	if got := Upcoming(now, []string{"2026-27"}); len(got) != 0 {
		t.Errorf("Upcoming with none = %v", got)
	}
}
