package industrydata

import "testing"

func TestStructureMatchesPolicyNotes(t *testing.T) {
	s, err := LoadStructure()
	if err != nil {
		t.Fatalf("structure: %v", err)
	}
	want := map[string]int{"iipc": 7, "msme": 8}
	for _, d := range s.Departments {
		if got := len(d.Agencies); got != want[d.Slug] {
			t.Errorf("%s agencies = %d, want %d", d.Slug, got, want[d.Slug])
		}
		delete(want, d.Slug)
	}
	if len(want) != 0 {
		t.Fatalf("missing departments: %v", want)
	}
	var dics int
	for _, d := range s.Departments {
		for _, a := range d.Agencies {
			for _, u := range a.Units {
				if u.Name == "District Industries Centres" {
					dics = u.Count
				}
			}
		}
	}
	if dics != 38 {
		t.Fatalf("District Industries Centres = %d, want 38 (MSME note PDF p.11)", dics)
	}
}
