package handler

// Search metadata, structured data and server-written text of the place pages
// (/heritage/:slug) and the trip pages (/visit/:slug). Titles and descriptions
// mirror heritageMeta and tripMeta in src/app/core/meta/page-meta.ts.

import (
	"strings"
	"time"

	"nammatn/backend/internal/heritagedata"
	"nammatn/backend/internal/store"
)

const (
	seoVisitTitle       = "Visit Tamil Nadu: temple timings, trips and festival dates"
	seoVisitDescription = "Opening hours, pilgrim circuits, day trips, festival dates and girivalam times for Tamil Nadu, with how to reach each place and what visitors say about it."
	seoVisitPath        = "/visit"
	seoVisitImage       = "/visit-photos/navagraha-temples.jpg"
	seoToursPath        = "/visit/tours"
	seoToursTitle       = "Government tours in Tamil Nadu: TTDC, TNSTC and IRCTC"
	seoToursDescription = "Tour packages within Tamil Nadu sold by TTDC, TNSTC and IRCTC, with today’s fares, days and starting city, and the official page to book each one."
)

type seoFact struct{ Name, Value string }

type seoStop struct{ URL, Label, Note string }

type seoPlaceBodyData struct {
	Title string
	Text  []string
	Facts []seoFact
	Stops []seoStop
	Hub   seoLink
}

func (l seoI18n) text(t heritagedata.Text) string { return l.pick(t.En, t.Ta) }

func seoHeritagePage(base string, h *store.SEOHeritage, l seoI18n) seoPage {
	name, summary := l.pick(h.Name, h.NameLocal), l.pick(h.Summary, h.SummaryLocal)
	visit := heritagedata.VisitFor(h.Slug)
	hours, note := l.pick(visit.Hours, visit.HoursTa), l.pick(visit.Note, visit.NoteTa)
	page := seoPage{
		Title:       seoClip(l.tf("{name}: how to reach", map[string]string{"name": name}), 66),
		Description: seoClip(summary, 158),
		Path:        "/heritage/" + h.Slug, Type: "article",
	}
	body := &seoPlaceBodyData{Title: name, Text: []string{summary}, Hub: seoLink{seoHref("/visit", l), l.t("Visit Tamil Nadu")}}
	if hours != "" {
		page.Title = seoClip(l.tf("{name}: timings and how to reach", map[string]string{"name": name}), 66)
		page.Description = seoClip(l.t("Timings")+": "+strings.TrimSuffix(hours, ".")+". "+summary, 158)
		body.Facts = append(body.Facts, seoFact{l.t("Timings"), seoJoin(" ", hours, note)})
	}
	ld := ldObject{
		"@context": "https://schema.org", "@type": "TouristAttraction",
		"name": name, "description": summary, "url": base + page.Path,
	}
	if h.Lat != 0 {
		station := heritagedata.StationFor(h.Slug, h.Lat, h.Lng)
		body.Facts = append(body.Facts, seoFact{l.t("Railway station"), l.pick(station.Name, station.NameTa)})
		ld["geo"] = ldObject{"@type": "GeoCoordinates", "latitude": h.Lat, "longitude": h.Lng}
	}
	page.JSONLD, page.Body = ld, body
	return page
}

// seoNextMoon says when the coming full moon is, or the one on now. Mirrors
// nextMoon in src/app/pages/visit/visit-format.ts.
func seoNextMoon(m heritagedata.FullMoon, now string, l seoI18n) string {
	if m.Start <= now {
		return seoMoonTimes("Full moon now: {from} to {to}.", m, l)
	}
	return seoMoonTimes("Next full moon: {from} to {to}.", m, l)
}

func seoMoonTimes(key string, m heritagedata.FullMoon, l seoI18n) string {
	return strings.NewReplacer("{from}", seoMoment(m.Start, l), "{to}", seoMoment(m.End, l)).Replace(l.bt(key))
}

// seoMoment writes "2027-01-21T21:30" as people say it: "21 January 2027, 9:30 pm".
func seoMoment(at string, l seoI18n) string {
	t, err := time.Parse("2006-01-02T15:04", at)
	if err != nil {
		return at
	}
	clock := t.Format("3:04 pm")
	if l.ta {
		part := "இரவு"
		switch h := t.Hour(); {
		case h >= 3 && h < 6:
			part = "அதிகாலை"
		case h >= 6 && h < 12:
			part = "காலை"
		case h >= 12 && h < 16:
			part = "பிற்பகல்"
		case h >= 16 && h < 19:
			part = "மாலை"
		}
		clock = part + " " + t.Format("3:04")
	}
	return wardDay(at[:10], l) + ", " + clock
}

func seoTripPage(base string, t heritagedata.Trip, l seoI18n) seoPage {
	page := seoPage{
		Title: seoClip(l.text(t.Title), 66), Description: seoClip(l.text(t.Summary), 158),
		Path: "/visit/" + t.Slug, Type: "article", Image: "/visit-photos/" + t.Slug + ".jpg",
	}
	summary := l.text(t.Summary)
	body := &seoPlaceBodyData{Title: l.text(t.Title), Text: []string{summary}, Hub: seoLink{seoHref("/visit", l), l.t("Visit Tamil Nadu")}}
	if t.Slug == heritagedata.GirivalamTrip {
		now := istNow()
		for i, m := range comingFullMoons(now) {
			if i == 0 {
				next := seoNextMoon(m, now, l)
				body.Text = []string{next, summary}
				page.Description = seoClip(next+" "+summary, 158)
			}
			body.Facts = append(body.Facts, seoFact{wardDay(m.Start[:10], l), seoMoonTimes("{from} to {to}", m, l)})
		}
	}
	items := []ldObject{}
	for i, s := range tripStops(t) {
		stop := seoStop{Label: l.text(s.Name), Note: l.text(s.Note)}
		item := ldObject{"@type": "ListItem", "position": i + 1, "name": stop.Label}
		if s.Slug != "" {
			stop.URL = seoHref("/heritage/"+s.Slug, l)
			item["url"] = base + "/heritage/" + s.Slug
		}
		body.Stops, items = append(body.Stops, stop), append(items, item)
	}
	for _, tip := range t.Tips {
		body.Text = append(body.Text, l.text(tip))
	}
	page.JSONLD = ldObject{
		"@context": "https://schema.org", "@type": "TouristTrip", "name": body.Title, "description": summary,
		"url": base + page.Path, "itinerary": ldObject{"@type": "ItemList", "itemListElement": items},
	}
	page.Body = body
	return page
}

// seoAddTrips writes every trip with its page into /visit, and gives the page a
// photo for when it is shared.
func seoAddTrips(base string, page *seoPage, l seoI18n) {
	body := &seoPlaceBodyData{Title: l.t("Visit Tamil Nadu"), Text: []string{page.Description}, Hub: seoLink{seoHref(seoToursPath, l), l.t("Government tours in Tamil Nadu")}}
	items := []ldObject{}
	for i, t := range heritagedata.Trips {
		body.Stops = append(body.Stops, seoStop{seoHref("/visit/"+t.Slug, l), l.text(t.Title), l.text(t.Summary)})
		items = append(items, ldObject{"@type": "ListItem", "position": i + 1, "name": l.text(t.Title), "url": base + "/visit/" + t.Slug})
	}
	page.JSONLD = ldObject{"@context": "https://schema.org", "@type": "ItemList", "name": body.Title, "url": base + page.Path, "itemListElement": items}
	page.Body, page.Image = body, seoVisitImage
}

// seoAddTours writes every government tour with its official page into /visit/tours.
func seoAddTours(base string, page *seoPage, l seoI18n) {
	body := &seoPlaceBodyData{Title: l.t("Government tours in Tamil Nadu"), Text: []string{page.Description}, Hub: seoLink{seoHref("/visit", l), l.t("Visit Tamil Nadu")}}
	items := []ldObject{}
	for i, t := range shownTours(heritagedata.Tours, istNow()[:10]) {
		body.Stops = append(body.Stops, seoStop{t.URL, l.text(t.Title), l.text(t.Route)})
		items = append(items, ldObject{"@type": "ListItem", "position": i + 1, "name": l.text(t.Title), "url": t.URL})
	}
	page.JSONLD = ldObject{"@context": "https://schema.org", "@type": "ItemList", "name": body.Title, "url": base + page.Path, "itemListElement": items}
	page.Body = body
}
