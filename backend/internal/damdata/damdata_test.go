package damdata

import (
	"os"
	"slices"
	"testing"
	"time"
)

func TestParseReport(t *testing.T) {
	raw, err := os.ReadFile("testdata/reservoir_22-12-2026.pdf")
	if err != nil {
		t.Fatal(err)
	}
	day, got, err := Parse(raw)
	if err != nil {
		t.Fatal(err)
	}
	if d := day.Format(time.DateOnly); d != "2026-12-22" {
		t.Errorf("day = %s", d)
	}
	if len(got) != len(Dams) {
		t.Errorf("read %d of %d dams", len(got), len(Dams))
	}
	want := map[string]Reading{
		"mettur-dam": {"mettur-dam", 62.21, 120, 26362, 93470},
		// The report's full depth of this lake is wrong, so it is left out.
		"veeranam-lake": {"veeranam-lake", 10.47, 0, 404, 1465},
	}
	for slug, w := range want {
		i := slices.IndexFunc(got, func(r Reading) bool { return r.Dam == slug })
		if i < 0 || got[i] != w {
			t.Errorf("%s: got %+v, want %+v", slug, got, w)
		}
	}
	for _, r := range got {
		if r.StorageMcft < 0 || r.CapacityMcft <= 0 || r.StorageMcft > 1.1*r.CapacityMcft {
			t.Errorf("%s: impossible figures %+v", r.Dam, r)
		}
	}
}

func TestParseRejectsOtherFiles(t *testing.T) {
	for _, raw := range [][]byte{nil, []byte("<html>not found</html>"), []byte("%PDF-1.4\nbroken")} {
		if _, rs, err := Parse(raw); err == nil || len(rs) > 0 {
			t.Errorf("Parse(%q) took it: %v", raw, rs)
		}
	}
}

func TestURL(t *testing.T) {
	got := URL(time.Date(2026, 12, 5, 0, 0, 0, 0, time.UTC))
	if want := "https://beta-tnsmart.rimes.int/DATA/Rainfall/daily_reservoir/reservoir_05-12-2026.pdf"; got != want {
		t.Errorf("got %s", got)
	}
}

func TestDamsAreComplete(t *testing.T) {
	if len(Dams) != 89 {
		t.Errorf("%d dams; the pages say 89", len(Dams))
	}
	for i := range Dams {
		e := &Dams[i]
		if BySlug(e.Slug) != e {
			t.Errorf("%s: slug used twice", e.Slug)
		}
		if e.Name.En == "" || e.Name.Ta == "" || Rivers[e.River].Ta == "" || KindName[e.Kind].Ta == "" || !slices.Contains(RiverOrder, e.River) {
			t.Errorf("%s: incomplete entry %+v", e.Slug, e)
		}
	}
}
