package warddata

import (
	"regexp"
	"strings"
	"testing"
)

func TestRegistryIsComplete(t *testing.T) {
	kinds, wards, empty := map[string]int{}, 0, 0
	slugs := map[string]bool{}
	for _, b := range Bodies() {
		kinds[b.Kind]++
		if slugs[b.Slug] || b.Name == "" || b.NameTa == "" || b.District == "" {
			t.Errorf("bad body %+v", b.Slug)
		}
		slugs[b.Slug] = true
		for i, w := range b.Wards {
			wards++
			if w.No != i+1 {
				t.Errorf("%s: ward %d is listed at %d", b.Slug, w.No, i+1)
			}
			if w.Name == "" {
				empty++
			} else if w.Party == "" || !regexp.MustCompile(`^[\p{Tamil}. ]+$`).MatchString(w.Name) {
				t.Errorf("%s ward %d: odd councillor %q (%s)", b.Slug, w.No, w.Name, w.Party)
			}
		}
	}
	// The Commission's own totals for the February 2022 polls: 12,838 wards.
	if len(Bodies()) != 650 || kinds[Corporation] != 25 || wards != 12838 || empty != 1 {
		t.Errorf("bodies %d %v, wards %d, without a councillor %d", len(Bodies()), kinds, wards, empty)
	}
	villages, fresh := 0, 0
	for _, u := range Unions() {
		if slugs[u.Slug] || u.Division == "" || u.NameTa == "" || len(u.Panchayats) == 0 {
			t.Errorf("bad union %s", u.Slug)
		}
		slugs[u.Slug] = true
		villages, fresh = villages+len(u.Panchayats), fresh+len(u.New)
	}
	// G.O. 166 lists 388 unions and G.O. 131 names 93 new panchayats.
	if len(Unions()) != 388 || villages != 12525 || fresh != 93 {
		t.Errorf("unions %d, panchayats %d, new %d", len(Unions()), villages, fresh)
	}
	n := 0
	if err := EachVillageShape(func(lgd int, wkt string) error {
		n++
		if _, ok := UnionOfVillage(lgd); !ok || !strings.HasPrefix(wkt, "MULTIPOLYGON (((") {
			t.Fatalf("village %d: no union, or a bad outline", lgd)
		}
		return nil
	}); err != nil || n != villages {
		t.Errorf("%d outlines, err %v", n, err)
	}
}

func TestSearch(t *testing.T) {
	for _, c := range []struct {
		q, slug string
		ward    int
	}{
		{"madurai 52", "madurai-corporation", 52},
		{"Ward 5, Ambur", "ambur-municipality", 5},
		{"chennai", "greater-chennai-corporation", 0},
		{"trichy 3", "tiruchirappalli-corporation", 3},
		{"Ooty", "udhagamandalam-municipality", 0},
		{"tiruvallur", "tiruvallur-municipality", 0},
		{"Thiruvallur", "tiruvallur-municipality", 0},
		{"மதுரை", "madurai-corporation", 0},
		{"arittapatti", "melur-panchayat-union", 0},
		{"ambur 999", "ambur-municipality", 0},
	} {
		got := Search(c.q, 5)
		if len(got) == 0 || got[0].Slug != c.slug || got[0].Ward != c.ward {
			t.Errorf("%q: got %+v", c.q, got)
		}
	}
	if got := Search("52", 5); len(got) != 0 {
		t.Errorf("a bare number found %v", got)
	}
}

func TestTermDates(t *testing.T) {
	if UrbanTermOver("2027-03-01") || !UrbanTermOver("2027-03-02") || RuralOrderOver("2027-04-19") || !RuralOrderOver("2027-04-20") {
		t.Error("a term ends after its last day")
	}
}

func TestEveryDistrictHasATamilName(t *testing.T) {
	seen := map[string]bool{}
	for _, b := range Bodies() {
		seen[b.District] = true
	}
	for _, u := range Unions() {
		seen[u.District] = true
	}
	for d := range NewUnions {
		if !seen[d] {
			t.Errorf("new union in unknown district %q", d)
		}
	}
	for d := range seen {
		if DistrictTa[d] == "" {
			t.Errorf("%q has no Tamil name", d)
		}
	}
	if len(seen) != 38 || DistrictSlug("The Nilgiris") != "the-nilgiris" {
		t.Errorf("%d districts, slug %q", len(seen), DistrictSlug("The Nilgiris"))
	}
}
