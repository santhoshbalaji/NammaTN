package handler

// Search metadata and server-written text of the dam pages (/dams, /dams/:slug)
// and of "My Area". Titles and descriptions mirror damMeta in
// src/app/core/meta/page-meta.ts.

import (
	"context"
	"maps"
	"math"
	"slices"
	"strconv"
	"strings"

	"nammatn/backend/internal/damdata"
	"nammatn/backend/internal/heritagedata"
	"nammatn/backend/internal/store"
)

const (
	seoDamHubPath        = "/dams"
	seoDamHubTitle       = "Dam water levels in Tamil Nadu today: Mettur, Vaigai and 87 more"
	seoDamHubDescription = "Today’s water level and storage in 89 dams and lakes of Tamil Nadu, from the Government’s daily report, with the change since yesterday and last year."
	seoDamTitle          = "{dam} water level today"
	seoDamDesc           = "{dam} water level on {day}: {level} ft. It holds {pct}% of its capacity. See the change since yesterday and the level a year ago."
	seoDamNoneDesc       = "Water level and storage of {dam}, {district} district, from the Government’s daily report."

	seoAreaPath        = "/my-area"
	seoAreaTitle       = "My Area: dam levels, holidays and news of your district"
	seoAreaDescription = "Follow your district in Tamil Nadu: dam levels, government holidays, new officers, petitions and citizen reports, with an alert when something is new."
)

type seoDamSource interface {
	Latest(ctx context.Context) (*store.DamDay, error)
}

// SetDams gives the pages the daily dam levels.
func (h *SEOHeadHandler) SetDams(d seoDamSource) { h.dams = d }

func (h *SEOHeadHandler) damDay(ctx context.Context) *store.DamDay {
	if h.dams == nil {
		return nil
	}
	day, err := h.dams.Latest(ctx)
	if err != nil {
		return nil
	}
	return day
}

func damText(t damdata.Text, l seoI18n) string { return l.text(heritagedata.Text(t)) }

// feet writes a level the way the page does: at most two decimals.
func feet(v float64) string { return strconv.FormatFloat(round(v, 2), 'f', -1, 64) }

func seoDamNote(l *store.DamLevel, i seoI18n) string {
	return feet(l.LevelFt) + i.pick(" ft", " அடி") + ", " + strconv.Itoa(int(math.Round(l.Pct))) + "%"
}

func seoDamHubBody(page *seoPage, day *store.DamDay, l seoI18n) {
	body := &seoPlaceBodyData{Title: l.t("Dam levels today"), Text: []string{page.Description}, Hub: seoLink{seoHref("/tamil-nadu/districts", l), l.t("Districts")}}
	if day != nil {
		body.Facts = []seoFact{{l.pick("Report of", "அறிக்கை நாள்"), wardDay(day.Day, l)}}
	}
	for i := range damdata.Dams {
		e := &damdata.Dams[i]
		s := seoStop{URL: seoHref(seoDamHubPath+"/"+e.Slug, l), Label: damText(e.FullName(), l)}
		if day != nil && day.Dams[e.Slug] != nil {
			s.Note = seoDamNote(day.Dams[e.Slug], l)
		}
		body.Stops = append(body.Stops, s)
	}
	page.Body = body
}

// seoDamPage describes one dam; nil when there is none.
func seoDamPage(slug string, day *store.DamDay, l seoI18n) *seoPage {
	e := damdata.BySlug(slug)
	if e == nil {
		return nil
	}
	name := damText(e.FullName(), l)
	district := damText(damDistrict[e.District], l)
	p := map[string]string{"dam": name, "district": district}
	body := &seoPlaceBodyData{Title: l.tf("{dam} water level today", p), Hub: seoLink{seoHref(seoDamHubPath, l), l.t("Dam levels today")}}
	desc := seoDamNoneDesc
	if day != nil && day.Dams[slug] != nil {
		v := day.Dams[slug]
		desc = seoDamDesc
		p["day"], p["level"], p["pct"] = wardDay(v.Day, l), feet(v.LevelFt), strconv.Itoa(int(math.Round(v.Pct)))
		ft, mcft := l.pick(" ft", " அடி"), l.pick(" million cubic feet", " மில்லியன் கன அடி")
		body.Facts = []seoFact{{l.pick("Water level", "நீர்மட்டம்"), feet(v.LevelFt) + ft}}
		if v.FullFt > 0 {
			body.Facts = append(body.Facts, seoFact{l.pick("Full level", "முழுக் கொள்ளளவு மட்டம்"), feet(v.FullFt) + ft})
		}
		body.Facts = append(body.Facts,
			seoFact{l.pick("Water held", "நீர் இருப்பு"), feet(v.StorageMcft) + mcft + " (" + p["pct"] + "%)"},
			seoFact{l.pick("Capacity", "கொள்ளளவு"), feet(v.CapacityMcft) + mcft})
		if v.LastYear != nil {
			body.Facts = append(body.Facts, seoFact{l.pick("Same day last year", "கடந்த ஆண்டு இதே நாள்"), strconv.Itoa(int(math.Round(*v.LastYear))) + "%"})
		}
	}
	body.Facts = append(body.Facts, seoFact{l.pick("District", "மாவட்டம்"), district}, seoFact{l.pick("River basin", "ஆற்றுப் படுகை"), damText(damdata.Rivers[e.River], l)})
	for _, o := range damdata.OfDistrict(e.District) {
		if o != e {
			s := seoStop{URL: seoHref(seoDamHubPath+"/"+o.Slug, l), Label: damText(o.FullName(), l)}
			if day != nil && day.Dams[o.Slug] != nil {
				s.Note = seoDamNote(day.Dams[o.Slug], l)
			}
			body.Stops = append(body.Stops, s)
		}
	}
	page := &seoPage{Path: seoDamHubPath + "/" + slug, Type: "article", Title: seoClip(l.tf(seoDamTitle, p), 66), Description: seoClip(l.tf(desc, p), 158), Body: body}
	body.Text = []string{page.Description}
	return page
}

// seoAreaBody links the districts; the news itself needs the reader's choice.
func seoAreaBody(page *seoPage, l seoI18n) {
	body := &seoPlaceBodyData{Title: l.t("My Area"), Text: []string{page.Description}, Hub: seoLink{seoHref(seoDamHubPath, l), l.t("Dam levels today")}}
	for _, slug := range slices.Sorted(maps.Keys(damDistrict)) {
		body.Stops = append(body.Stops, seoStop{URL: seoHref("/districts/"+slug, l), Label: damText(damDistrict[slug], l)})
	}
	page.Body = body
}

// seoDistrictDams adds the district's dams to its page.
func seoDistrictDams(page *seoPage, slug string, day *store.DamDay, name string, l seoI18n) {
	dams := damdata.OfDistrict(slug)
	if day == nil || len(dams) == 0 {
		return
	}
	body := &seoPlaceBodyData{Title: strings.TrimSuffix(page.Title, " · NammaTN"), Text: []string{page.Description}, Hub: seoLink{seoHref(seoDamHubPath, l), l.t("Dam levels today")}}
	body.Facts = []seoFact{{l.tf("Dam levels in {name} district", map[string]string{"name": name}), wardDay(day.Day, l)}}
	for _, e := range dams {
		if v := day.Dams[e.Slug]; v != nil {
			body.Stops = append(body.Stops, seoStop{URL: seoHref(seoDamHubPath+"/"+e.Slug, l), Label: damText(e.FullName(), l), Note: seoDamNote(v, l)})
		}
	}
	page.Body = body
}
