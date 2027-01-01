package benefitdata

import (
	_ "embed"
	"encoding/json"
	"reflect"
	"testing"
)

//go:embed sources.json
var keptPages []byte

func TestPageLinesAndChanges(t *testing.T) {
	lines := PageLines("<style>p{}</style><h1>Pension</h1><p>₹1,200 a&nbsp;month</p><p>Pension</p><i>12,345</i><p>Last Updated On: 31.12.2026</p><script>x()</script>")
	if want := []string{"Pension", "₹1,200 a month"}; !reflect.DeepEqual(lines, want) {
		t.Fatalf("%q", lines)
	}
	kept := Prints(lines)
	if added, gone := Changed(kept, lines); len(added)+gone != 0 {
		t.Errorf("the same page changed: %q, %d", added, gone)
	}
	if added, gone := Changed(kept, []string{"Pension", "₹1,500 a month"}); len(added) != 1 || added[0] != "₹1,500 a month" || gone != 1 {
		t.Errorf("%q, %d", added, gone)
	}
}

func TestNextNote(t *testing.T) {
	if got := NextNote("https://cms.tn.gov.in/x/swwe_e_pn_2026_27.pdf"); got != "https://cms.tn.gov.in/x/swwe_e_pn_2027_28.pdf" {
		t.Error(got)
	}
	if got := NextNote("https://pmkisan.gov.in"); got != "" {
		t.Error(got)
	}
}

// Every page behind a rule is watched: run `go run ./cmd/benefitcheck -update`
// after adding a source.
func TestEverySourceIsKept(t *testing.T) {
	var kept map[string][]string
	if err := json.Unmarshal(keptPages, &kept); err != nil {
		t.Fatal(err)
	}
	for u, slugs := range SourceURLs() {
		if len(kept[u]) == 0 {
			t.Errorf("%s (%v) is not in sources.json", u, slugs)
		}
	}
}
