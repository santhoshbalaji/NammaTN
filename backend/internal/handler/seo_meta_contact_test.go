package handler

import (
	"strings"
	"testing"

	"nammatn/backend/internal/store"
)

func TestSEOIssuePageMasksContactDetails(t *testing.T) {
	p := seoIssuePage("https://nammatn.in", &store.SEOIssue{ID: 7, Title: "Water motor broken, call 9488253981", Description: "Village pump down. Contact 9488253981 or me@example.com"}, seoI18n{})
	for _, s := range []string{p.Title, p.Description} {
		if strings.Contains(s, "9488253981") || strings.Contains(s, "@example.com") {
			t.Fatalf("contact details reached the search snippet: %q", s)
		}
	}
}
