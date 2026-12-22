package handler

// Search metadata and server-written text of "Who runs my ward now?"
// (/my-ward) and its place pages (/my-ward/:slug). Titles and descriptions
// mirror wardPlaceMeta in src/app/core/meta/page-meta.ts.

import (
	"strconv"
	"strings"
	"time"

	"nammatn/backend/internal/heritagedata"
	"nammatn/backend/internal/warddata"
)

const (
	seoWardHubPath        = "/my-ward"
	seoWardHubTitle       = "Who runs my ward now? Councillors of every town in Tamil Nadu"
	seoWardHubDescription = "Find your ward councillor, or the officer in charge, in 650 towns and 12,500 village panchayats of Tamil Nadu, and see until when they are in charge."
	seoWardTownTitle      = "{place}: ward councillors and who is in charge"
	seoWardNewTownTitle   = "{place}: who is in charge now"
	seoWardUnionTitle     = "{place}: who runs the villages now"
	seoWardTownDesc       = "The {n} ward councillors of {place}, {district} district, with their parties, and who is in charge of the town now and until when."
	seoWardNewTownDesc    = "Who is in charge of {place}, {district} district, now, and who your councillor will be once wards elect one."
	seoWardUnionDesc      = "Who is in charge of the {n} village panchayats of {place}, {district} district, now that the elected terms are over, and until when."
)

var wardKindName = map[string]heritagedata.Text{
	warddata.Corporation:   {En: "Corporation", Ta: "மாநகராட்சி"},
	warddata.Municipality:  {En: "Municipality", Ta: "நகராட்சி"},
	warddata.TownPanchayat: {En: "Town Panchayat", Ta: "பேரூராட்சி"},
	warddata.Union:         {En: "Panchayat Union", Ta: "ஊராட்சி ஒன்றியம்"},
}

// wardPlaceName is a place's full name: "Ambur Municipality".
func wardPlaceName(name, ta, kind string, l seoI18n) string {
	return l.pick(name, ta) + " " + l.text(wardKindName[kind])
}

// wardDay writes a YYYY-MM-DD date for people.
func wardDay(day string, l seoI18n) string {
	t, err := time.Parse(time.DateOnly, day)
	if err != nil {
		return day
	}
	if !l.ta {
		return t.Format("2 January 2006")
	}
	months := strings.Fields("ஜனவரி பிப்ரவரி மார்ச் ஏப்ரல் மே ஜூன் ஜூலை ஆகஸ்ட் செப்டம்பர் அக்டோபர் நவம்பர் டிசம்பர்")
	return strconv.Itoa(t.Day()) + " " + months[t.Month()-1] + " " + strconv.Itoa(t.Year())
}

// seoWardHubBody lists the cities and municipalities; the smaller towns and the
// unions are in the sitemap.
func seoWardHubBody(page *seoPage, l seoI18n) {
	body := &seoPlaceBodyData{Title: l.t("Who runs my ward now?"), Text: []string{page.Description}, Hub: seoLink{seoHref("/tamil-nadu/districts", l), l.t("Districts")}}
	for _, kind := range []string{warddata.Corporation, warddata.Municipality} {
		for _, b := range warddata.Bodies() {
			if b.Kind == kind {
				body.Stops = append(body.Stops, seoStop{URL: seoHref(seoWardHubPath+"/"+b.Slug, l), Label: wardPlaceName(b.Name, b.NameTa, b.Kind, l)})
			}
		}
	}
	page.Body = body
}

// seoWardPage describes a town or a panchayat union; nil when there is none.
func seoWardPage(slug, day string, l seoI18n) *seoPage {
	page := &seoPage{Path: seoWardHubPath + "/" + slug, Type: "article"}
	body := &seoPlaceBodyData{Hub: seoLink{seoHref(seoWardHubPath, l), l.t("Who runs my ward now?")}}
	inCharge := func(charge, until string) {
		who := map[string]heritagedata.Text{
			chargeCouncil: {En: "The council elected in 2022", Ta: "2022-இல் தேர்ந்தெடுக்கப்பட்ட மன்றம்"},
			chargeOfficer: {En: "Special Officers named by the Government", Ta: "அரசு நியமித்த தனி அலுவலர்கள்"},
			chargeEnded:   {En: "The term is over", Ta: "பதவிக்காலம் முடிந்தது"},
			chargeNone:    {En: "No council elected yet", Ta: "இன்னும் மன்றம் தேர்ந்தெடுக்கப்படவில்லை"},
		}[charge]
		body.Facts = append(body.Facts, seoFact{l.pick("In charge", "பொறுப்பில்"), l.text(who)})
		if until != "" {
			body.Facts = append(body.Facts, seoFact{l.pick("Until", "வரை"), wardDay(until, l)})
		}
	}
	params := func(name, district string, n int) map[string]string {
		return map[string]string{"place": name, "district": l.pick(district, warddata.DistrictTa[district]), "n": strconv.Itoa(n)}
	}
	if b, ok := warddata.BodyBySlug(slug); ok {
		body.Title = wardPlaceName(b.Name, b.NameTa, b.Kind, l)
		title, desc := seoWardTownTitle, seoWardTownDesc
		if len(b.Wards) == 0 {
			title, desc = seoWardNewTownTitle, seoWardNewTownDesc
		}
		p := params(body.Title, b.District, len(b.Wards))
		page.Title, page.Description = l.tf(title, p), l.tf(desc, p)
		inCharge(urbanCharge(b, day))
		for _, w := range b.Wards {
			note := w.Name
			if note != "" && w.Party != "" {
				note += " (" + w.Party + ")"
			}
			body.Stops = append(body.Stops, seoStop{Label: l.pick("Ward ", "வார்டு ") + strconv.Itoa(w.No), Note: note})
		}
	} else if u, ok := warddata.UnionBySlug(slug); ok {
		body.Title = wardPlaceName(u.Name, u.NameTa, warddata.Union, l)
		p := params(body.Title, u.District, len(u.Panchayats)+len(u.New))
		page.Title, page.Description = l.tf(seoWardUnionTitle, p), l.tf(seoWardUnionDesc, p)
		inCharge(ruralCharge(day))
		body.Facts = append(body.Facts, seoFact{l.pick("Union", "ஒன்றியம்"), l.pick("Assistant Director (Panchayats and Audit), "+u.Division, "உதவி இயக்குநர் (ஊராட்சிகள் மற்றும் தணிக்கை), "+u.Division)},
			seoFact{l.pick("Each village panchayat", "ஒவ்வொரு கிராம ஊராட்சி"), l.pick("Zonal Deputy Block Development Officer", "மண்டல துணை வட்டார வளர்ச்சி அலுவலர்")})
		for _, v := range u.Panchayats {
			body.Stops = append(body.Stops, seoStop{Label: v.Name})
		}
		for _, n := range u.New {
			body.Stops = append(body.Stops, seoStop{Label: n})
		}
	} else {
		return nil
	}
	page.Title, page.Description = seoClip(page.Title, 66), seoClip(page.Description, 158)
	body.Text, page.Body = []string{page.Description}, body
	return page
}
