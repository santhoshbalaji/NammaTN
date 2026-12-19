package store

import (
	"regexp"
	"testing"
)

var tamilScript = regexp.MustCompile(`[\x{0B80}-\x{0BFF}]`)

func TestBaseDistrictsHaveOfficialTamilNames(t *testing.T) {
	if len(baseDistricts) != 38 {
		t.Fatalf("want 38 districts, got %d", len(baseDistricts))
	}
	seenCode, seenTa := map[int]bool{}, map[string]bool{}
	for _, d := range baseDistricts {
		if seenCode[d.lgdCode] {
			t.Errorf("duplicate LGD code %d", d.lgdCode)
		}
		seenCode[d.lgdCode] = true
		if !tamilScript.MatchString(d.nameLocal) {
			t.Errorf("%s (%d): name_local %q is not Tamil script", d.name, d.lgdCode, d.nameLocal)
		}
		if seenTa[d.nameLocal] {
			t.Errorf("duplicate Tamil name %q", d.nameLocal)
		}
		seenTa[d.nameLocal] = true
	}
	for lgd, ta := range talukTamilFixes {
		if !tamilScript.MatchString(ta) {
			t.Errorf("taluk %d: %q is not Tamil script", lgd, ta)
		}
	}
}
