package handler

// The server-written body of the hospital list and hospital pages, in the order
// and the look of the pages the app renders (hospitals-list, hospital-detail):
// on a slow phone they stayed blank for about four seconds.

import (
	"context"
	"log/slog"
	"net/url"
	"strconv"

	"nammatn/backend/internal/store"
)

const seoHospitalHubPath = "/hospitals"

func seoHospitalBody(h *store.SEOHospital, l seoI18n) *seoRecordBodyData {
	title, id := seoDisplayCase(h.Name), strconv.Itoa(h.ID)
	report := url.Values{"category": {"public-health"}, "hospitalId": {id}, "facility": {h.Name}, "locationText": {h.Name}}
	if h.DistrictID > 0 {
		report.Set("districtId", strconv.Itoa(h.DistrictID))
	}
	if h.Lat != nil && h.Lng != nil {
		report.Set("lat", strconv.FormatFloat(*h.Lat, 'f', -1, 64))
		report.Set("lng", strconv.FormatFloat(*h.Lng, 'f', -1, 64))
	}
	d := &seoRecordBodyData{
		Crumbs: []seoLink{{seoHref(seoHospitalHubPath, l), l.bt("Hospitals")}, {"", title}},
		Title:  title, Place: seoPlace(h.DistrictName, h.TalukName),
		Report: seoReportLink(report, "Report an issue here", l),
		Badges: []string{l.bt(h.HospitalType)},
		Data:   []string{"/api/v1/hospitals/" + id},
	}
	if !l.ta {
		d.TitleLocal = h.NameLocal
	}
	// The official list has no beds, timings or emergency data: what nobody has
	// recorded is unknown, never "No".
	if h.BedsTotal > 0 {
		d.Tiles = append(d.Tiles, seoFact{l.bt("Total Beds"), strconv.Itoa(h.BedsTotal)})
	}
	if h.BedsAvailable != nil {
		d.Tiles = append(d.Tiles, seoFact{l.bt("Beds Available"), strconv.Itoa(*h.BedsAvailable)})
	}
	for _, f := range []struct {
		on    bool
		label string
	}{{h.Is24h, "24 Hours"}, {h.IsEmergency, "Emergency"}} {
		if f.on {
			d.Badges = append(d.Badges, l.bt(f.label))
			d.Tiles = append(d.Tiles, seoFact{l.bt(f.label), l.bt("Yes")})
		}
	}
	if len(d.Tiles) == 0 && len(h.Accreditation) == 0 {
		d.Muted = true
		d.NoticeTitle = l.bt("Beds, timings and emergency services are not published for this hospital")
		d.Notice = l.bt("The official facility list gives only its name, type and location. In an emergency, call 108.")
	}
	issues := seoRecordSection{Heading: l.bt("Reported issues"), Count: h.Issues}
	if h.Issues == 0 {
		issues.Note = l.bt("No issues reported about this hospital yet.")
	}
	d.Sections = []seoRecordSection{issues}
	return d
}

// addHospitalHub writes the top of the hospital list: everything above the
// search box. Without the counts it is still worth showing.
func (h *SEOHeadHandler) addHospitalHub(ctx context.Context, p *seoPage, l seoI18n) {
	d := &seoRecordBodyData{
		Title: l.bt("Hospitals"),
		Intro: l.bt("Tamil Nadu government hospitals — Medical Colleges, District Headquarters, Taluk Hospitals, PHCs, ESI, and AYUSH facilities across all 38 districts."),
		Muted: true, Strip: true,
		Notice:     l.bt("Official facility names and locations were reviewed on 13 October 2026. The GIS source does not publish a survey date; it does not verify current staffing, bed availability or opening hours."),
		NoticeLink: seoLink{"/open-data#reference-sources", l.bt("Source dates and coverage")},
		Data:       []string{"/api/v1/hospitals/stats", "/api/v1/hospitals"},
	}
	if !l.ta {
		d.TitleLocal = "அரசு மருத்துவமனைகள்"
	}
	p.Body = d
	st, err := h.src.HospitalTotals(ctx)
	if err != nil {
		slog.Error("seo hospital totals", "error", err)
		p.retry = true
		return
	}
	d.Tiles = []seoFact{
		{l.bt("Hospitals"), seoThousands(st.Total)}, {l.bt("Districts"), strconv.Itoa(st.Districts)},
		{l.bt("Medical Colleges"), strconv.Itoa(st.MedicalColleges)}, {l.bt("PHCs"), seoThousands(st.PHCs)},
	}
}

// seoThousands writes 2621 as "2,621", as the app's number pipe does.
func seoThousands(n int) string {
	s := strconv.Itoa(n)
	for i := len(s) - 3; i > 0; i -= 3 {
		s = s[:i] + "," + s[i:]
	}
	return s
}
