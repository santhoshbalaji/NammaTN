package handler

// The server-written body of the police station and office pages, in the order
// and the look of the page the app renders (police-station-detail.component.ts,
// police-office-detail.component.ts), so a slow phone shows the name and the
// officers at once. Phone numbers are not in it: the page reads them live from
// the official directory, and they stay out of search snippets.

import (
	"net/url"
	"regexp"
	"strconv"
	"strings"

	"nammatn/backend/internal/policedata"
	"nammatn/backend/internal/store"
)

// seoRecordBodyData is a record page's body ("record" in seoBodyTemplates).
type seoRecordBodyData struct {
	Crumbs                           []seoLink
	Title, TitleLocal, Place, Notice string
	Office, Report                   seoLink
	Badges                           []string
	Tiles                            []seoFact
	Sections                         []seoRecordSection
	Data                             []string // what the app will ask for first, fetched ahead of it
}

type seoRecordSection struct {
	Heading, Note string
	Count         int
	Groups        []seoOfficerGroup
}

type seoOfficerGroup struct {
	Heading  string
	Officers []seoOfficerItem
}

type seoOfficerItem struct{ Name, Post, Initials string }

func seoOfficerItems(list []store.SEOOfficer) []seoOfficerItem {
	out := make([]seoOfficerItem, len(list))
	for i, o := range list {
		out[i] = seoOfficerItem{seoDisplayCase(o.Name), seoDisplayCase(o.Designation), seoInitials(o.Name)}
	}
	return out
}

// seoStationTypes mirrors POLICE_STATION_TYPE_LABELS in police.models.ts.
var seoStationTypes = map[string]string{
	"law_and_order": "Law & Order",
	"all_women":     "All-Women Police",
	"traffic":       "Traffic",
	"cyber":         "Cyber Crime",
	"railway":       "Railway",
	"coastal":       "Coastal Security",
	"armed":         "Armed Reserve",
	"outpost":       "Outpost",
}

const seoStationNotice = "For a crime in progress, call 112. You can file a complaint at any/nearest station (Zero-FIR) — accurate station mapping is for guidance only."

func seoStationBody(s *store.SEOStation, l seoI18n) *seoRecordBodyData {
	title := seoDisplayCase(l.pick(s.Name, s.NameLocal))
	kind := seoStationTypes[s.StationType]
	if kind == "" {
		kind = strings.ReplaceAll(s.StationType, "_", " ")
	}
	place := []string{}
	for _, p := range []string{s.TalukName, s.DistrictName} {
		if p = seoDisplayCase(strings.TrimSpace(p)); p != "" && (len(place) == 0 || !strings.EqualFold(place[0], p)) {
			place = append(place, p)
		}
	}
	report := url.Values{"policeStationId": {strconv.Itoa(s.ID)}, "station": {s.Name}, "facility": {s.Name}, "locationText": {s.Name}}
	if s.DistrictID > 0 {
		report.Set("districtId", strconv.Itoa(s.DistrictID))
	}
	d := &seoRecordBodyData{
		Crumbs: []seoLink{{seoHref("/government/police", l), l.bt("Police directory")}, {seoHref("/police/stations", l), l.bt("Police stations")}, {"", title}},
		Title:  title, Place: strings.Join(place, " · "), Notice: l.bt(seoStationNotice),
		Report: seoReportLink(report, l),
		Badges: []string{l.bt(kind)},
		Data:   []string{"/api/v1/police/stations/" + strconv.Itoa(s.ID)},
	}
	if !l.ta {
		d.TitleLocal = s.NameLocal
	}
	if s.UnitID > 0 {
		d.Data = append(d.Data, seoContactsAPI(s.UnitID))
		d.Office = seoLink{seoHref("/police/offices/"+strconv.Itoa(s.UnitID), l), l.bt("Police office")}
	}
	own := seoRecordSection{Heading: l.bt("Officers at this station"), Count: len(s.Officers)}
	if len(s.Officers) == 0 {
		own.Note = l.bt("No officers on record for this station yet.")
	} else {
		own.Groups = []seoOfficerGroup{{"", seoOfficerItems(s.Officers)}}
	}
	d.Sections = append(d.Sections, own)
	if len(s.Contacts) > 0 {
		d.Sections = append(d.Sections, seoRecordSection{Heading: l.bt("Senior officers"), Note: seoDisplayCase(s.UnitName),
			Count: len(s.Contacts), Groups: []seoOfficerGroup{{"", seoOfficerItems(s.Contacts)}}})
	}
	return d
}

// seoRankTitles mirrors RANK_TITLES in police-office-detail.component.ts.
var seoRankTitles = map[string]string{
	"DGP":      "Director General of Police",
	"ADGP":     "Additional Director General of Police",
	"IGP":      "Inspector General of Police",
	"DIG":      "Deputy Inspector General of Police",
	"AIG":      "Assistant Inspector General of Police",
	"SP":       "Superintendent of Police",
	"ADDL. SP": "Additional Superintendent of Police",
	"DSP":      "Deputy Superintendent of Police",
	"DCP":      "Deputy Commissioner of Police",
	"ACP":      "Assistant Commissioner of Police",
}

func seoPoliceOfficeBody(u *store.SEOPoliceOffice, l seoI18n) *seoRecordBodyData {
	title := seoDisplayCase(u.Name)
	kind := u.DisplayName
	switch {
	case u.UnitType == "District":
		kind = l.bt("District police")
	case u.UnitType == "City":
		kind = l.bt("City commissionerate")
	case kind == "":
		kind = l.bt("Special unit")
	}
	d := &seoRecordBodyData{
		Crumbs: []seoLink{{seoHref("/government/police", l), l.bt("Police directory")}, {"", title}},
		Title:  title,
		Data:   []string{"/api/v1/police/units/" + strconv.Itoa(u.ID), seoContactsAPI(u.ID)},
	}
	if u.Abbreviation != "" {
		d.Badges = append(d.Badges, u.Abbreviation)
	}
	d.Badges = append(d.Badges, kind)
	zone, covers := "", ""
	if u.Zone != "" {
		zone = u.Zone + " " + l.bt("Zone")
	}
	if u.DistrictName != "" {
		covers = l.bt("Covers") + " " + u.DistrictName + " " + l.bt("district")
	}
	d.Place = seoJoin(" · ", zone, covers)
	if u.DistrictID > 0 {
		d.Report = seoReportLink(url.Values{"districtId": {strconv.Itoa(u.DistrictID)}}, l)
	}

	var command []store.SEOOfficer
	ips := 0
	for _, o := range u.Officers {
		if o.IsCommand {
			command = append(command, o)
		}
		if o.IsIPS {
			ips++
		}
	}
	d.Tiles = []seoFact{
		{l.bt("officers"), strconv.Itoa(len(u.Officers))}, {l.bt("command"), strconv.Itoa(len(command))},
		{l.bt("IPS"), strconv.Itoa(ips)}, {l.bt("stations mapped"), strconv.Itoa(u.StationCount)},
	}
	if len(command) > 0 {
		d.Sections = []seoRecordSection{{Heading: l.bt("Officers"), Count: len(command), Groups: seoRankGroups(command)}}
	}
	return d
}

// seoRankGroups mirrors rankGroups in police-office-detail.component.ts:
// officers in rank order, one group for each rank.
func seoRankGroups(list []store.SEOOfficer) []seoOfficerGroup {
	var out []seoOfficerGroup
	at := map[string]int{}
	for _, o := range list {
		abbr := policedata.RankAbbr(o.Designation)
		key := abbr
		if key == "" {
			key = o.Designation
		}
		key = strings.ToUpper(strings.TrimSpace(key))
		i, ok := at[key]
		if !ok {
			name := seoRankTitles[key]
			if name == "" {
				name = seoDisplayCase(o.Designation)
			}
			if abbr != "" && abbr != name {
				name += " (" + abbr + ")"
			}
			i = len(out)
			at[key] = i
			out = append(out, seoOfficerGroup{Heading: name})
		}
		it := seoOfficerItems([]store.SEOOfficer{o})[0]
		it.Post = seoJoin(" · ", it.Post, o.Station)
		out[i].Officers = append(out[i].Officers, it)
	}
	for i := range out {
		out[i].Heading += " · " + strconv.Itoa(len(out[i].Officers))
	}
	return out
}

func seoContactsAPI(unitID int) string {
	return "/api/v1/contacts/police-units/" + strconv.Itoa(unitID)
}

func seoReportLink(q url.Values, l seoI18n) seoLink {
	if l.ta {
		q.Set("lang", "ta")
	}
	return seoLink{"/report?" + q.Encode(), l.bt("Report a problem")}
}

// The Go side of src/app/ui/display-text.ts: displayCase and nameInitials.
var (
	seoCaseWord  = regexp.MustCompile(`[A-Za-z0-9]+(?:['’][A-Za-z]+)?`)
	seoLongWord  = regexp.MustCompile(`[A-Z]{4,}`)
	seoRoman     = regexp.MustCompile(`^[IVXL]{1,5}$`)
	seoNotLetter = regexp.MustCompile(`[^A-Za-z\s]`)
	seoAcronyms  = seoWordSet("ACS ADGP ADSP AIS APC AWPS AYUSH CBCID CEO CHC CID CMDA CSCID CSGCID EOW IPREC OCIU PEW SBCID DGP DIG DSP DVAC ESI " +
		"GOI IAS IFS IGP IPS MLA MP NIB PHC SIPCOT SIDCO TANGEDCO TANSI TANTRANSCO TIDCO TNPSC TNUSRB UHP UPSC USA UK EU")
	seoSmallWords = seoWordSet("a an and as at by for in of on or the to via with")
)

func seoWordSet(s string) map[string]bool {
	m := map[string]bool{}
	for _, w := range strings.Fields(s) {
		m[w] = true
	}
	return m
}

func seoDisplayCase(s string) string {
	if strings.ContainsAny(s, "abcdefghijklmnopqrstuvwxyz") || !seoLongWord.MatchString(s) {
		return s
	}
	first := true
	return seoCaseWord.ReplaceAllStringFunc(s, func(w string) string {
		was := first
		first = false
		switch {
		case w == "JR" || w == "SR":
			return w[:1] + "r"
		case seoAcronyms[w], seoRoman.MatchString(w), strings.ContainsAny(w, "0123456789"), len(w) == 1, !strings.ContainsAny(w, "AEIOUY"):
			return w
		}
		lower := strings.ToLower(w)
		if !was && seoSmallWords[lower] {
			return lower
		}
		return w[:1] + lower[1:]
	})
}

func seoInitials(name string) string {
	var parts []string
	for _, p := range strings.Fields(seoNotLetter.ReplaceAllString(name, " ")) {
		if len(p) > 1 {
			parts = append(parts, p)
		}
	}
	switch len(parts) {
	case 0:
		return "?"
	case 1:
		return strings.ToUpper(parts[0][:2])
	}
	return strings.ToUpper(parts[0][:1] + parts[1][:1])
}
