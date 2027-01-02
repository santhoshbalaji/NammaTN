package handler

// The server-written body of the pages in seoHasBody: nginx SSI-includes it into
// the client-render shell's <app-root>, so the text is in the raw HTML, on the
// screen before the app has loaded, and there for readers and crawlers that run
// no JavaScript. The app keeps it up until its own page is ready
// (src/app/core/first-paint.ts).
//
// Every word of a petition or report is citizen-written: it goes through
// html/template only. nginx does not parse this fragment for SSI commands.

import (
	"context"
	"html/template"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"nammatn/backend/internal/store"
)

// ServeBody serves GET /seo/body?<request-uri>. An empty 204 means "nothing to
// add", for unknown paths, noindex pages, portal hosts and any failure.
func (h *SEOHeadHandler) ServeBody(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	raw := r.URL.RawQuery
	// Every page asks; a page without a body never costs a lookup.
	if r.Header.Get("X-Portal-Host") == "1" || len(raw) > 2048 || !seoHasBody(raw) {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 1200*time.Millisecond)
	defer cancel()
	e, err := h.fragments(ctx, raw)
	if err != nil || e.body == "" {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write([]byte(e.body))
}

func seoHasBody(requestURI string) bool {
	u, err := url.ParseRequestURI(requestURI)
	if err != nil {
		return false
	}
	// The issue list is prerendered, so only a single report has a body.
	return u.Path == seoPetitionHubPath || strings.HasPrefix(u.Path, seoPetitionHubPath+"/") ||
		strings.HasPrefix(u.Path, seoIssueHubPath+"/") ||
		strings.HasPrefix(u.Path, "/police/stations/") || strings.HasPrefix(u.Path, "/police/offices/") ||
		strings.HasPrefix(u.Path, seoSubstationPrefix) ||
		u.Path == seoHospitalHubPath || strings.HasPrefix(u.Path, seoHospitalHubPath+"/") ||
		strings.HasPrefix(u.Path, "/heritage/") || u.Path == seoVisitPath || strings.HasPrefix(u.Path, seoVisitPath+"/") ||
		u.Path == seoWardHubPath || strings.HasPrefix(u.Path, seoWardHubPath+"/") ||
		u.Path == seoDamHubPath || strings.HasPrefix(u.Path, seoDamHubPath+"/") ||
		u.Path == seoJobHubPath || strings.HasPrefix(u.Path, seoJobHubPath+"/") ||
		u.Path == seoExamHubPath || strings.HasPrefix(u.Path, seoExamHubPath+"/") ||
		u.Path == seoBenefitHubPath || strings.HasPrefix(u.Path, seoBenefitHubPath+"/") ||
		u.Path == seoAreaPath || strings.HasPrefix(u.Path, "/districts/")
}

// seoBodyTA mirrors the app's Tamil for the body's own strings
// (translations.ts, else petitions.i18n.ts); seoTA covers the rest.
var seoBodyTA = map[string]string{
	"NammaTN is independent of the Government. A petition here is public, but it is not an official complaint, and a reply is not guaranteed.": "நம்ம TN அரசைச் சாராத சுயாதீனத் தளம். இங்குள்ள மனு அனைவரும் பார்க்கக்கூடியது; ஆனால் அது அதிகாரப்பூர்வப் புகார் அல்ல, பதில் கிடைக்கும் என்ற உறுதியும் இல்லை.",
	"Citizen":                "குடிமக்களில் ஒருவர்",
	"Statewide":              "மாநிலம் முழுவதும்",
	"signature":              "கையெழுத்து",
	"signatures":             "கையெழுத்துகள்",
	"Petitions":              "மனுக்கள்",
	"All petitions":          "அனைத்து மனுக்கள்",
	"Collecting signatures":  "கையெழுத்து திரட்டப்படுகிறது",
	"Community goal reached": "சமூக இலக்கு எட்டப்பட்டது",
	"Independent — not the Government’s Makkal Arangam portal.": "சுயாதீனத் தளம் — அரசின் மக்கள் அரங்கம் இணையதளம் அல்ல.",
	"Reply recorded":        "பதில் பதிவாகியுள்ளது",
	"Accepted":              "ஏற்கப்பட்டது",
	"Implemented":           "செயல்படுத்தப்பட்டது",
	"Declined":              "நிராகரிக்கப்பட்டது",
	"Reply":                 "பதில்",
	"Source":                "ஆதாரம்",
	"Recorded by NammaTN":   "நம்ம TN பதிவு செய்தது",
	"{department} official": "{department} அலுவலர்",
	"Department official":   "துறை அலுவலர்",

	// Issue pages.
	"Citizen issues":              "குடிமக்கள் புகார்கள்",
	"Status":                      "நிலை",
	"Unverified":                  "சரிபார்க்கப்படாதது",
	"Verified":                    "சரிபார்க்கப்பட்டது",
	"Disputed":                    "மறுக்கப்பட்டது",
	"Fix reported":                "சரிசெய்ததாக அறிவிப்பு",
	"Resolved":                    "தீர்க்கப்பட்டது",
	"Fix disputed":                "சரிசெய்தல் மறுக்கப்பட்டது",
	"Updates":                     "புதுப்பிப்புகள்",
	"No updates yet.":             "இன்னும் புதுப்பிப்புகள் இல்லை.",
	"Photo of the reported issue": "பதிவான புகாரின் புகைப்படம்",

	// The girivalam page.
	"Next full moon: {from} to {to}.": "அடுத்த பௌர்ணமி: {from} முதல் {to} வரை.",
	"Full moon now: {from} to {to}.":  "இப்போது பௌர்ணமி: {from} முதல் {to} வரை.",
	"{from} to {to}":                  "{from} முதல் {to} வரை",

	// Substation pages.
	"Power & energy":          "மின்சாரம் & ஆற்றல்",
	"Report an issue here":    "இங்கே புகார் தெரிவி",
	"Transmission substation": "பரிமாற்ற துணை மின்நிலையம்",
	"Distribution substation": "விநியோக துணை மின்நிலையம்",
	"Steps the voltage down to supply the local feeders that reach homes and businesses.":          "வீடுகள் மற்றும் வணிகங்களை அடையும் உள்ளூர் ஊட்டிகளுக்கு வழங்க மின்னழுத்தத்தைக் குறைக்கிறது.",
	"Carries bulk power across the state at high voltage and steps it down for regional networks.": "உயர் மின்னழுத்தத்தில் மாநிலம் முழுவதும் மொத்த மின்சாரத்தை எடுத்துச்சென்று பிராந்திய வலையமைப்புகளுக்காகக் குறைக்கிறது.",
	"Power cut? Call Minnagam, day and night":                                                      "மின் தடையா? மின்னகத்தை எந்நேரமும் அழைக்கலாம்",

	// Hospital pages.
	"Hospitals":        "மருத்துவமனைகள்",
	"Districts":        "மாவட்டங்கள்",
	"Medical Colleges": "மருத்துவக் கல்லூரிகள்",
	"PHCs":             "ஆரம்ப சுகாதார நிலையங்கள்",
	"Tamil Nadu government hospitals — Medical Colleges, District Headquarters, Taluk Hospitals, PHCs, ESI, and AYUSH facilities across all 38 districts.":                                           "தமிழ்நாடு அரசு மருத்துவமனைகள் — 38 மாவட்டங்களிலும் மருத்துவக் கல்லூரிகள், மாவட்டத் தலைமையக மருத்துவமனைகள், வட்ட மருத்துவமனைகள், ஆரம்ப சுகாதார நிலையங்கள், ESI மற்றும் ஆயுஷ் வசதிகள்.",
	"Official facility names and locations were reviewed on 13 October 2026. The GIS source does not publish a survey date; it does not verify current staffing, bed availability or opening hours.": "அதிகாரப்பூர்வ மருத்துவமனைப் பெயர்களும் இருப்பிடங்களும் 13 அக்டோபர் 2026 அன்று சரிபார்க்கப்பட்டன. GIS ஆதாரம் கணக்கெடுப்புத் தேதியை வெளியிடவில்லை; தற்போதைய பணியாளர்கள், படுக்கை இருப்பு அல்லது திறப்பு நேரங்களை அது உறுதிப்படுத்தவில்லை.",
	"Source dates and coverage": "ஆதாரத் தேதிகளும் உள்ளடக்கமும்",
	"Medical College":           "மருத்துவக் கல்லூரி",
	"District":                  "மாவட்டம்",
	"Taluk":                     "வட்டம்",
	"CHC":                       "சமூக சுகாதார மையம்",
	"PHC":                       "ஆரம்ப சுகாதார நிலையம்",
	"AYUSH":                     "ஆயுஷ்",
	"Government Hospital":       "அரசு மருத்துவமனை",
	"Total Beds":                "மொத்த படுக்கைகள்",
	"Beds Available":            "கிடைக்கும் படுக்கைகள்",
	"24 Hours":                  "24 மணி நேரம்",
	"Emergency":                 "அவசரம்",
	"Yes":                       "ஆம்",
	"Reported issues":           "தெரிவிக்கப்பட்ட புகார்கள்",
	"No issues reported about this hospital yet.":                                                   "இந்த மருத்துவமனை குறித்து இதுவரை புகார்கள் இல்லை.",
	"Beds, timings and emergency services are not published for this hospital":                      "இந்த மருத்துவமனையின் படுக்கைகள், நேரம், அவசர சேவை விவரங்கள் வெளியிடப்படவில்லை",
	"The official facility list gives only its name, type and location. In an emergency, call 108.": "அதிகாரப்பூர்வ மருத்துவமனைப் பட்டியல் பெயர், வகை, இருப்பிடத்தை மட்டுமே தருகிறது. அவசரத்தில் 108 ஐ அழையுங்கள்.",

	// Police station and office pages.
	"Police directory":                            "காவல்துறை அடைவு",
	"Police stations":                             "காவல் நிலையங்கள்",
	"Police office":                               "காவல் அலுவலகம்",
	"Report a problem":                            "சிக்கலைப் புகாரளி",
	"Officers at this station":                    "இந்த நிலையத்தில் உள்ள அதிகாரிகள்",
	"No officers on record for this station yet.": "இந்த நிலையத்துக்கு இன்னும் அதிகாரிகள் பதிவில் இல்லை.",
	"Senior officers":                             "மூத்த அதிகாரிகள்",
	"Officers":                                    "அதிகாரிகள்",
	"officers":                                    "அதிகாரிகள்",
	"command":                                     "கட்டளை",
	"IPS":                                         "IPS",
	"stations mapped":                             "பதிவான நிலையங்கள்",
	"District police":                             "மாவட்ட காவல்துறை",
	"City commissionerate":                        "நகர காவல் ஆணையரகம்",
	"Special unit":                                "சிறப்புப் பிரிவு",
	"Covers":                                      "உள்ளடக்கும் பகுதிகள்",
	"district":                                    "மாவட்டம்",
	"Zone":                                        "மண்டலம்",
	"Law & Order":                                 "சட்டம் & ஒழுங்கு",
	"All-Women Police":                            "அனைத்து மகளிர் காவல்",
	"Traffic":                                     "போக்குவரத்து",
	"Cyber Crime":                                 "இணையக் குற்றம்",
	"Railway":                                     "ரயில்வே",
	"Coastal Security":                            "கடலோரப் பாதுகாப்பு",
	"Armed Reserve":                               "ஆயுதப்படை",
	"Outpost":                                     "புறக்காவல் நிலையம்",
	"For a crime in progress, call 112. You can file a complaint at any/nearest station (Zero-FIR) — accurate station mapping is for guidance only.": "நடந்துகொண்டிருக்கும் குற்றத்திற்கு 112 ஐ அழைக்கவும். நீங்கள் எந்த/அருகிலுள்ள நிலையத்திலும் புகார் அளிக்கலாம் (Zero-FIR) — துல்லியமான நிலைய வரைபடம் வழிகாட்டுதலுக்கு மட்டுமே.",
}

// bt is t for the body's own strings.
func (l seoI18n) bt(key string) string {
	if v, ok := seoBodyTA[key]; ok && l.ta {
		return v
	}
	return l.t(key)
}

// seoStatusLabel mirrors the status pills in petition-view.ts. The wire value
// response_requested is a NammaTN community goal reached: nothing was requested
// from the Government.
var seoStatusLabel = map[string]string{
	store.PetitionGathering:         "Collecting signatures",
	store.PetitionResponseRequested: "Community goal reached",
	store.PetitionReplied:           "Reply recorded",
	store.PetitionAccepted:          "Accepted",
	store.PetitionImplemented:       "Implemented",
	store.PetitionDeclined:          "Declined",
}

const seoIndependenceNotice = "NammaTN is independent of the Government. A petition here is public, but it is not an official complaint, and a reply is not guaranteed."

// seoIndependenceLabel mirrors INDEPENDENCE_LABEL in petition-view.ts.
const seoIndependenceLabel = "Independent — not the Government’s Makkal Arangam portal."

type seoPetitionBodyData struct {
	Title, Byline, Place, Status, Signatures, Label, Notice string
	Text                                                    []string
	Reply                                                   *seoReplyData
	Hub                                                     seoLink
}

type seoReplyData struct {
	Heading, Responder, SourceURL, SourceLabel string
	Text                                       []string
}

type seoHubBodyData struct {
	Title, Description, Label, Notice, ListHeading string
	Items                                          []seoHubItem
}

type seoHubItem struct {
	seoLink
	Signatures string
}

type seoLink struct{ URL, Label string }

// seoHref is a link that keeps the reader in the language they came in.
func seoHref(path string, l seoI18n) string {
	if l.ta {
		return path + "?lang=ta"
	}
	return path
}

func seoSignatures(n int, l seoI18n) string {
	word := "signatures"
	if n == 1 {
		word = "signature"
	}
	return strconv.Itoa(n) + " " + l.bt(word)
}

func seoParagraphs(s string) []string {
	var out []string
	for _, line := range strings.Split(s, "\n") {
		if line = strings.TrimSpace(line); line != "" {
			out = append(out, line)
		}
	}
	return out
}

func seoJoin(sep string, parts ...string) string {
	var out []string
	for _, p := range parts {
		if p != "" {
			out = append(out, p)
		}
	}
	return strings.Join(out, sep)
}

func seoPetitionBody(p *store.SEOPetition, l seoI18n) *seoPetitionBodyData {
	name := p.AuthorFirstName
	if name == "" || name == "Citizen" {
		name = l.bt("Citizen")
	}
	// As the petition page: its districts by name, else "Statewide", else the
	// area and district.
	place := l.bt("Statewide")
	switch {
	case len(p.Districts) > 0:
		names := make([]string, len(p.Districts))
		for i, d := range p.Districts {
			names[i] = l.pick(d.Name, d.NameLocal)
		}
		place = strings.Join(names, ", ")
	case !p.Statewide:
		place = seoJoin(", ", p.Area, l.pick(p.DistrictName, p.DistrictNameLocal))
	}
	d := &seoPetitionBodyData{
		Title:      p.Title,
		Byline:     seoJoin(" · ", name, l.pick(p.AuthorDistrict, p.AuthorDistrictLocal)),
		Place:      place,
		Status:     l.bt(seoStatusLabel[p.DisplayStatus]),
		Signatures: seoSignatures(p.SignatureCount, l),
		Label:      l.bt(seoIndependenceLabel),
		Notice:     l.bt(seoIndependenceNotice),
		Text:       seoParagraphs(p.Body),
		Hub:        seoLink{seoHref(seoPetitionHubPath, l), l.bt("All petitions")},
	}
	if p.Response != "" {
		d.Reply = &seoReplyData{Heading: l.bt("Reply"), Responder: seoResponder(p, l), Text: seoParagraphs(p.Response)}
		if strings.HasPrefix(p.ResponseURL, "https://") {
			d.Reply.SourceURL, d.Reply.SourceLabel = p.ResponseURL, l.bt("Source")
		}
	}
	return d
}

// seoResponder mirrors responder() in petition-detail.component.ts.
func seoResponder(p *store.SEOPetition, l seoI18n) string {
	switch {
	case p.ResponseSource == "recorded":
		return l.bt("Recorded by NammaTN")
	case p.DepartmentName != "" && p.ResponderName == p.DepartmentName+" official":
		return strings.Replace(l.bt("{department} official"), "{department}", l.pick(p.DepartmentName, p.DepartmentNameLocal), 1)
	case p.ResponderName == "" || p.ResponderName == "Department official":
		return l.bt("Department official")
	}
	return p.ResponderName
}

func seoPetitionHubBody(description string, top []store.SEOPetition, l seoI18n) *seoHubBodyData {
	d := &seoHubBodyData{
		Title: l.t("NammaTN Makkal Arangam"), Description: description, Label: l.bt(seoIndependenceLabel),
		Notice: l.bt(seoIndependenceNotice), ListHeading: l.bt("Petitions"),
	}
	for _, p := range top {
		d.Items = append(d.Items, seoHubItem{seoLink{seoHref(seoPetitionPath(p.ID), l), p.Title}, seoSignatures(p.SignatureCount, l)})
	}
	return d
}

var seoBodyTemplates = template.Must(template.New("body").Parse(`
{{- define "petition" -}}
<main class="seo-body"><p><strong>{{.Label}}</strong></p><article><h1>{{.Title}}</h1><p>{{.Byline}}</p>{{with .Place}}<p>{{.}}</p>{{end}}<p>{{.Status}} · {{.Signatures}}</p>
{{- range .Text}}<p>{{.}}</p>{{end}}
{{- with .Reply}}<section><h2>{{.Heading}}</h2><p><strong>{{.Responder}}</strong></p>{{range .Text}}<p>{{.}}</p>{{end}}{{if .SourceURL}}<p><a href="{{.SourceURL}}" rel="noopener noreferrer">{{.SourceLabel}}</a></p>{{end}}</section>{{end -}}
</article><p>{{.Notice}}</p><p><a href="{{.Hub.URL}}">{{.Hub.Label}}</a></p></main>
{{- end -}}
{{- define "hub" -}}
<main class="seo-body"><h1>{{.Title}}</h1><p><strong>{{.Label}}</strong></p><p>{{.Description}}</p><p>{{.Notice}}</p>
{{- if .Items}}<h2>{{.ListHeading}}</h2><ul>{{range .Items}}<li><a href="{{.URL}}">{{.Label}}</a> · {{.Signatures}}</li>{{end}}</ul>{{end -}}
</main>
{{- end -}}
{{- define "issue" -}}
<main class="seo-body"><article><h1>{{.Title}}</h1>{{with .Place}}<p>{{.}}</p>{{end}}<p>{{.Status}}</p>
{{- if .PhotoURL}}<img src="{{.PhotoURL}}" alt="{{.PhotoAlt}}" referrerpolicy="no-referrer">{{end}}
{{- range .Text}}<p>{{.}}</p>{{end -}}
<p>{{.Updates}}</p></article><p><a href="{{.Hub.URL}}">{{.Hub.Label}}</a></p></main>
{{- end -}}
{{- define "place" -}}
<main class="seo-body"><article><h1>{{.Title}}</h1>{{range .Text}}<p>{{.}}</p>{{end}}
{{- if .Facts}}<dl>{{range .Facts}}<dt>{{.Name}}</dt><dd>{{.Value}}</dd>{{end}}</dl>{{end}}
{{- if .Stops}}<ol>{{range .Stops}}<li>{{if .URL}}<a href="{{.URL}}">{{.Label}}</a>{{else}}{{.Label}}{{end}}{{with .Note}} — {{.}}{{end}}</li>{{end}}</ol>{{end -}}
</article><p><a href="{{.Hub.URL}}">{{.Hub.Label}}</a></p></main>
{{- end -}}
{{- define "record" -}}
<div class="seo-body seo-rec">{{range .Data}}<link rel="preload" as="fetch" href="{{.}}" crossorigin="use-credentials">{{end}}<div class="sr-top"><img src="/assets/logo/logo-mark.svg?v=cs1" alt="" width="28" height="28">NammaTN</div><main>
{{with .Crumbs}}<nav class="sr-crumbs">{{range .}}{{if .URL}}<a href="{{.URL}}">{{.Label}}</a>{{else}}<span>{{.Label}}</span>{{end}}{{end}}</nav>{{end}}
<h1>{{.Title}}</h1>{{with .TitleLocal}}<p class="sr-ta" lang="ta">{{.}}</p>{{end}}
{{- if or .Place .Office.URL}}<p class="sr-meta">{{with .Place}}<span>{{.}}</span>{{end}}{{if .Office.URL}}<a href="{{.Office.URL}}">{{.Office.Label}}</a>{{end}}</p>{{end}}
{{- with .Intro}}<p class="sr-intro">{{.}}</p>{{end}}
{{- with .Badges}}<p class="sr-badges">{{range .}}<span>{{.}}</span>{{end}}</p>{{end}}
{{- if .Report.URL}}<p class="sr-act"><a href="{{.Report.URL}}" rel="nofollow">{{.Report.Label}}</a></p>{{end}}<hr>
{{- if .CallNumber}}<a class="sr-call" href="tel:{{.CallDigits}}"><i aria-hidden="true"></i><span>{{.CallLabel}}<b>{{.CallNumber}}</b></span></a>{{else if .CallLater}}<div class="sr-call" aria-hidden="true"></div>{{end}}
{{- with .Notice}}<p class="sr-note{{if $.Plain}} sr-note--plain{{end}}{{if $.Muted}} sr-note--muted{{end}}{{if $.Strip}} sr-note--icon{{end}}">{{with $.NoticeTitle}}<b>{{.}}</b>{{end}}<span>{{.}}{{with $.NoticeLink.URL}} <a href="{{.}}">{{$.NoticeLink.Label}}</a>{{end}}</span></p>{{end}}
{{- if .Tiles}}<dl class="sr-tiles{{if .Strip}} sr-tiles--strip{{end}}">{{range .Tiles}}<div><dt>{{.Name}}</dt><dd>{{.Value}}</dd></div>{{end}}</dl>{{end}}
{{- range .Sections}}<section><h2>{{.Heading}}{{if .Count}} <span>({{.Count}})</span>{{end}}</h2>{{with .Note}}<p>{{.}}</p>{{end}}
{{- range .Groups}}{{with .Heading}}<h3>{{.}}</h3>{{end}}<ul>{{range .Officers}}<li><span class="sr-ini" aria-hidden="true">{{.Initials}}</span><div><strong>{{.Name}}</strong><span>{{.Post}}</span><i aria-hidden="true"></i></div></li>{{end}}</ul>{{end}}</section>{{end -}}
</main></div>
{{- end -}}
`))

// renderSEOBody is the body fragment of a page: "" unless it is indexed and has one.
func renderSEOBody(p *seoPage) (string, error) {
	name := ""
	switch p.Body.(type) {
	case *seoPetitionBodyData:
		name = "petition"
	case *seoHubBodyData:
		name = "hub"
	case *seoIssueBodyData:
		name = "issue"
	case *seoPlaceBodyData:
		name = "place"
	case *seoRecordBodyData:
		name = "record"
	}
	if name == "" || p.NoIndex {
		return "", nil
	}
	var b strings.Builder
	if err := seoBodyTemplates.ExecuteTemplate(&b, name, p.Body); err != nil {
		return "", err
	}
	return b.String(), nil
}
