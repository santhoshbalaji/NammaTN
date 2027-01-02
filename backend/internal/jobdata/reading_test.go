package jobdata

import (
	"strings"
	"testing"
)

func aReading() (*Notice, *Reading) {
	n := &Notice{ID: "x", Source: "district-karur", Title: "DCPU", URL: SourceByKey("district-karur").URL, Posted: "2026-12-30", LastDate: "2027-02-28"}
	mbc := 37
	return n, &Reading{
		Kind: ReadPosts, Document: n.URL, LastDate: "2027-01-13", LastTime: "17:00", Apply: []string{"post"},
		Posts: []Post{{
			Name: Text{En: "Probation Officer", Ta: "நன்னடத்தை அலுவலர்"}, Vacancies: 1, Pay: &Pay{Min: 27804, Per: "month"},
			Age:    &Age{Min: 21, Others: 35, BC: &mbc, SC: new(int)},
			Routes: []Route{{Level: "degree", UG: []string{"law"}, Years: 2, Text: Text{En: "LL.B. and 2 years of work", Ta: "சட்டப் பட்டம், 2 ஆண்டு அனுபவம்"}}},
		}},
	}
}

func TestReadingCheck(t *testing.T) {
	n, r := aReading()
	if err := r.Check(n); err != nil {
		t.Fatal(err)
	}
	for want, spoil := range map[string]func(*Reading){
		"kind":                 func(r *Reading) { r.Kind = "job" },
		"0 posts":              func(r *Reading) { r.Posts = nil },
		"1 posts":              func(r *Reading) { r.Kind = ReadNotJob },
		"document":             func(r *Reading) { r.Document = "https://example.com/a.pdf" },
		"does not fit":         func(r *Reading) { r.LastDate = "2026-01-13" },
		"lastTime":             func(r *Reading) { r.LastTime = "5 pm" },
		"\"fax\"":              func(r *Reading) { r.Apply = []string{"fax"} },
		"\"lawyer\"":           func(r *Reading) { r.Posts[0].Routes[0].UG = []string{"lawyer"} },
		"needs the level pg":   func(r *Reading) { r.Posts[0].Routes[0].PG = []string{"law"} },
		"needs the level deg":  func(r *Reading) { r.Posts[0].Routes[0].Level = "12" },
		"level \"below10\"":    func(r *Reading) { r.Posts[0].Routes[0].Level = "below10" },
		"most \"8\"":           func(r *Reading) { r.Posts[0].Routes[0].Most = "8" },
		"asks for nothing":     func(r *Reading) { r.Posts[0].Routes[0] = Route{Text: r.Posts[0].Name} },
		"no rule":              func(r *Reading) { r.Posts[0].Routes = nil },
		"pay":                  func(r *Reading) { r.Posts[0].Pay.Per = "year" },
		"not above 21":         func(r *Reading) { r.Posts[0].Age.Others = 20 },
		"gender":               func(r *Reading) { r.Posts[0].Gender = "female" },
		"needs English":        func(r *Reading) { r.Posts[0].Name.Ta = "" },
		"no Tamil":             func(r *Reading) { r.Posts[0].Name.Ta = "Probation Officer, children" },
		"Tamil in the English": func(r *Reading) { r.Posts[0].Name.En = "அலுவலர்" },
		"no phone number":      func(r *Reading) { r.Note = &Text{En: "Call 9876543210", Ta: "அழைக்கவும்"} },
	} {
		_, r := aReading()
		spoil(r)
		if err := r.Check(n); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("want %q, got %v", want, err)
		}
	}
}

func TestAgeRule(t *testing.T) {
	_, r := aReading()
	a := r.Posts[0].Age.Rule()
	if a.Others != 35 || a.BC != 37 || a.SC != 0 || a.Text.En != "Age 21 to 34. BC and MBC: up to 36. SC and ST: no upper limit" {
		t.Errorf("%+v", a)
	}
	if a := (&Age{Others: 42}).Rule(); a.BC != 42 || a.SC != 42 || a.Text.En != "Age up to 41" {
		t.Errorf("%+v", a)
	}
	if a := (&Age{Min: 25, Relaxed: true}).Rule(); a.SomeOwn != anyAge || !strings.HasPrefix(a.Text.En, "Age 25 or above. Some communities") {
		t.Errorf("%+v", a)
	}
	if a := (&Age{Others: 36, Women: 46, Some: 40}).Rule(); a.Women != 46 || a.SomeOthers != 40 || a.Text.En != "Age up to 35. Women: up to 45. In some cases: up to 39" {
		t.Errorf("%+v", a)
	}
	if (&Age{Others: 36, Women: 30}).check() == nil {
		t.Error("a lower limit for women")
	}
	if (*Age)(nil).Rule() != nil {
		t.Error("no limit")
	}
}

func TestKeyFollowsTheNotice(t *testing.T) {
	a, _ := aReading()
	b := *a
	b.Posts = []Text{{En: "x", Ta: "x"}}
	if a.Key() != b.Key() {
		t.Error("the office changed nothing")
	}
	if b.LastDate = "2027-03-01"; a.Key() == b.Key() {
		t.Error("a new last date must be read again")
	}
}
