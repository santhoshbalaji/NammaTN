package heritagedata

import (
	"net/url"
	"strings"
	"testing"
	"unicode"
)

func hasTamil(s string) bool {
	return strings.ContainsFunc(s, func(r rune) bool { return unicode.Is(unicode.Tamil, r) })
}

func TestCatalogIsComplete(t *testing.T) {
	seen := map[string]bool{}
	for _, s := range Sites {
		if s.Slug == "" || seen[s.Slug] {
			t.Errorf("slug %q is empty or used twice", s.Slug)
		}
		seen[s.Slug] = true
		if s.Name == "" || s.Summary == "" || s.District == "" || s.Category == "" || s.Era == "" {
			t.Errorf("%s: a required field is empty", s.Slug)
		}
		if !hasTamil(s.NameTa) || !hasTamil(s.SummaryTa) {
			t.Errorf("%s: no Tamil name or summary", s.Slug)
		}
		if s.Lat < 8 || s.Lat > 13.6 || s.Lng < 76.2 || s.Lng > 80.4 {
			t.Errorf("%s: %v, %v is outside Tamil Nadu", s.Slug, s.Lat, s.Lng)
		}
		if s.SourceURL != "" && !strings.HasPrefix(s.SourceURL, "https://") {
			t.Errorf("%s: source %q", s.Slug, s.SourceURL)
		}
	}
	for slug := range hillStation {
		if !seen[slug] {
			t.Errorf("hill station for unknown place %q", slug)
		}
	}
	for slug := range reviewedVisitInfo {
		if !seen[slug] {
			t.Errorf("visiting hours for unknown place %q", slug)
		}
	}
}

func TestVisitInfoHasTamilAndSource(t *testing.T) {
	for slug := range reviewedVisitInfo {
		v := VisitFor(slug)
		if v.Hours == "" || v.HoursTa == "" || (v.Note == "") != (v.NoteTa == "") || (v.Entry == "") != (v.EntryTa == "") {
			t.Errorf("%s: English and Tamil do not match up", slug)
		}
		if u, err := url.Parse(v.SourceURL); err != nil || u.Scheme != "https" || v.CheckedOn == "" {
			t.Errorf("%s: hours without a source or date", slug)
		}
	}
	if VisitFor("nowhere") != (VisitInfo{}) {
		t.Error("an unknown place must have no hours")
	}
}

func TestNearestStops(t *testing.T) {
	for slug, want := range map[string]string{
		"meenakshi-amman-temple-madurai": "MDU", "tiruchendur-murugan-temple": "TCN",
		"kodaikanal-lake": "KQN", "swamimalai-murugan-temple": "KMU", "marina-beach-chennai": "MTCN",
	} {
		for _, s := range Sites {
			if s.Slug != slug {
				continue
			}
			got := StationFor(s.Slug, s.Lat, s.Lng)
			if got.Code != want {
				t.Errorf("%s: station %s, want %s", slug, got.Code, want)
			}
			if _, hill := hillStation[slug]; hill != (got.Km == 0) {
				t.Errorf("%s: distance %v", slug, got.Km)
			}
		}
	}
	if a := AirportFor(9.9195, 78.1193); a.Code != "IXM" || a.Km > 15 {
		t.Errorf("Madurai airport: %+v", a)
	}
	for slug, code := range hillStation {
		if StationFor(slug, 0, 0).Code != code {
			t.Errorf("%s: station %s is not in the list", slug, code)
		}
	}
}
