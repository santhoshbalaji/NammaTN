package cagappropriation

import (
	"fmt"
	"strings"
)

// Correction is one image-checked fix to a page of the text: `Find` must
// occur exactly once on page `Page` (1-based, pages split on form feeds) and
// is replaced by `Replace`. `Why` records what the page image shows.
type Correction struct {
	Page    int    `json:"page"`
	Find    string `json:"find"`
	Replace string `json:"replace"`
	Why     string `json:"why"`
}

// ApplyCorrections applies the corrections in order and fails when any
// `Find` is not on its page exactly once, so a correction can never land on
// the wrong text after the source changes.
func ApplyCorrections(text string, cs []Correction) (string, error) {
	pages := strings.Split(text, "\f")
	for _, c := range cs {
		if c.Page < 1 || c.Page > len(pages) {
			return "", fmt.Errorf("correction on page %d: no such page (%d pages)", c.Page, len(pages))
		}
		if c.Why == "" {
			return "", fmt.Errorf("correction on page %d: no reason given", c.Page)
		}
		p := pages[c.Page-1]
		if n := strings.Count(p, c.Find); n != 1 {
			return "", fmt.Errorf("correction on page %d: %q found %d times (want 1)", c.Page, c.Find, n)
		}
		pages[c.Page-1] = strings.Replace(p, c.Find, c.Replace, 1)
	}
	return strings.Join(pages, "\f"), nil
}
