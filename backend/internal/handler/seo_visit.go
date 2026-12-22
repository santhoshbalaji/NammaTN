package handler

// Search metadata, structured data and server-written text of the place pages
// (/heritage/:slug) and the trip pages (/visit/:slug). Titles and descriptions
// mirror heritageMeta and tripMeta in src/app/core/meta/page-meta.ts.

import (
	"strings"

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

func seoTripPage(base string, t heritagedata.Trip, l seoI18n) seoPage {
	page := seoPage{
		Title: seoClip(l.text(t.Title), 66), Description: seoClip(l.text(t.Summary), 158),
		Path: "/visit/" + t.Slug, Type: "article", Image: "/visit-photos/" + t.Slug + ".jpg",
	}
	body := &seoPlaceBodyData{Title: l.text(t.Title), Text: []string{l.text(t.Summary)}, Hub: seoLink{seoHref("/visit", l), l.t("Visit Tamil Nadu")}}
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
	if t.Slug == heritagedata.GirivalamTrip {
		for _, m := range comingFullMoons(istNow()) {
			body.Facts = append(body.Facts, seoFact{m.Start[:10], strings.Replace(m.Start, "T", " ", 1) + " – " + strings.Replace(m.End, "T", " ", 1)})
		}
	}
	page.JSONLD = ldObject{
		"@context": "https://schema.org", "@type": "TouristTrip", "name": body.Title, "description": body.Text[0],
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
