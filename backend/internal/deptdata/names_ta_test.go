package deptdata

import (
	"net/url"
	"strings"
	"testing"
	"unicode"
)

// Every Tamil name belongs to a seeded department, is written in Tamil and
// cites a Government of Tamil Nadu page.
func TestTamilNamesAreSourced(t *testing.T) {
	seeded := map[string]bool{}
	for _, d := range All() {
		seeded[d.Slug] = true
		if d.NameLocal != tamilNames[d.Slug].name || d.NameLocalSource != tamilNames[d.Slug].source {
			t.Errorf("%s: seed does not carry its Tamil name", d.Slug)
		}
	}
	for slug, n := range tamilNames {
		if !seeded[slug] {
			t.Errorf("%s: no such department in the seed", slug)
		}
		if strings.TrimSpace(n.name) != n.name || n.name == "" {
			t.Errorf("%s: blank or padded name %q", slug, n.name)
		}
		for _, r := range n.name {
			if unicode.IsLetter(r) && !unicode.Is(unicode.Tamil, r) {
				t.Errorf("%s: %q has a letter that is not Tamil", slug, n.name)
				break
			}
		}
		u, err := url.Parse(n.source)
		if err != nil || u.Scheme != "https" || !strings.HasSuffix(u.Hostname(), ".tn.gov.in") {
			t.Errorf("%s: source %q is not a tn.gov.in page", slug, n.source)
		}
	}
}
