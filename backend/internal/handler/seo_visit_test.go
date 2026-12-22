package handler

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"nammatn/backend/internal/heritagedata"
	"nammatn/backend/internal/store"
)

func TestPlacePageMetadata(t *testing.T) {
	rec := &store.SEOHeritage{Slug: "palani-murugan-temple", Name: "Dhandayuthapani Temple, Palani", NameLocal: "பழனி கோயில்", Summary: "Third <b>abode</b>.", SummaryLocal: "மூன்றாம் படைவீடு.", Lat: 10.4388, Lng: 77.5204}
	p := seoHeritagePage("https://nammatn.in", rec, seoI18n{})
	if p.Title != "Dhandayuthapani Temple, Palani: timings and how to reach" || !strings.HasPrefix(p.Description, "Timings: 05:45–20:00. Third") {
		t.Errorf("title %q, description %q", p.Title, p.Description)
	}
	body, err := renderSEOBody(&p)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"<h1>Dhandayuthapani Temple, Palani</h1>", "Third &lt;b&gt;abode", "05:45–20:00 Opens at 04:00", "<dd>Palani</dd>", `href="/visit"`} {
		if !strings.Contains(body, want) {
			t.Errorf("body has no %q:\n%s", want, body)
		}
	}
	ta := seoHeritagePage("", rec, seoI18n{ta: true})
	if !strings.HasPrefix(ta.Title, "பழனி கோயில்: ") || !strings.HasPrefix(ta.Description, "நேரம்: ") {
		t.Errorf("Tamil title %q, description %q", ta.Title, ta.Description)
	}
	rec.Slug = "no-hours"
	if p := seoHeritagePage("", rec, seoI18n{}); strings.Contains(p.Title+p.Description, "imings") {
		t.Errorf("a place without hours claims timings: %q %q", p.Title, p.Description)
	}
}

func TestTripPagesAndEndpoints(t *testing.T) {
	for _, trip := range heritagedata.Trips {
		for _, l := range []seoI18n{{}, {ta: true}} {
			p := seoTripPage("https://nammatn.in", trip, l)
			body, err := renderSEOBody(&p)
			if err != nil || p.Title == "" || p.Description == "" || strings.Count(body, "<li>") != len(trip.Stops) {
				t.Errorf("%s: %v %+v", trip.Slug, err, p)
			}
		}
	}
	h := NewHeritageHandler(nil, nil, nil)
	w := httptest.NewRecorder()
	h.Trips(w, httptest.NewRequest(http.MethodGet, "/", nil))
	if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), `"slug":"six-murugan-temples"`) {
		t.Errorf("trips: %d %.200s", w.Code, w.Body)
	}
	trip, _ := heritagedata.TripBySlug("navagraha-temples")
	stops := tripStops(trip)
	if last := stops[len(stops)-1]; last.Slug != "" || last.Station != nil || last.KmBefore != 0 || stops[1].KmBefore == 0 || stops[0].KmBefore != 0 {
		t.Errorf("stops %+v", stops)
	}
}

func TestCalendarDropsWhatIsOver(t *testing.T) {
	if got := comingFullMoons("2027-01-22T17:48"); got[0].Start != "2027-02-20T07:59" {
		t.Errorf("next full moon %+v", got[0])
	}
	if got := comingDays("2027-01-17T23:00"); got[0].From != "2027-01-15" {
		t.Errorf("a holiday was dropped on its last day: %+v", got[0])
	}
	if got := comingDays("2030-01-01T00:00"); got == nil || len(got) != 0 {
		t.Errorf("past calendar %v", got)
	}
}
