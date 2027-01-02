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
		strings.HasPrefix(u.Path, seoBudgetPrefix) ||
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

	// Budget pages and demands for grants.
	"Figure types:":          "எண்ணிக்கை வகைகள்:",
	"Published estimate":     "வெளியிடப்பட்ட மதிப்பீடு",
	"Mapped allocation":      "வரைபடமாக்கப்பட்ட ஒதுக்கீடு",
	"Evidence-linked actual": "ஆதாரத்துடன் இணைந்த உண்மைச் செலவு",
	"CAG compares actuals with the Interim Budget Estimates 2026-27 (February 2026), not the Revised Budget Estimates presented in August 2026.":                                                                                                 "CAG உண்மை வரவு-செலவை இடைக்கால பட்ஜெட் மதிப்பீடுகள் 2026-27 (பிப்ரவரி 2026) உடன் ஒப்பிடுகிறது; ஆகஸ்ட் 2026-ல் தாக்கல் செய்யப்பட்ட திருத்திய பட்ஜெட் மதிப்பீடுகளுடன் அல்ல.",
	"CAG now compares actuals with the Revised Budget Estimates 2026-27 (August 2026). Its earlier monthly reports used the Interim Budget Estimates (February 2026), so the month-by-month percentages change basis part-way through the year.": "CAG இப்போது உண்மை வரவு-செலவை திருத்திய பட்ஜெட் மதிப்பீடுகள் 2026-27 (ஆகஸ்ட் 2026) உடன் ஒப்பிடுகிறது. அதன் முந்தைய மாத அறிக்கைகள் இடைக்கால பட்ஜெட் மதிப்பீடுகளை (பிப்ரவரி 2026) பயன்படுத்தின; எனவே மாதவாரி சதவீதங்களின் அடிப்படை ஆண்டின் இடையில் மாறுகிறது.",
	"% of budget":                             "பட்ஜெட்டில் %",
	"2026-27 RBE closing liability":           "2026-27 RBE இறுதிப் பொறுப்பு",
	"Account heads that add up":               "கூட்டுத்தொகை பொருந்தும் கணக்குத் தலைப்புகள்",
	"Accounts 2024-25":                        "கணக்குகள் 2024-25",
	"Across the three works books":            "மூன்று பணிகள் புத்தகங்களிலும்",
	"Actual to date":                          "இதுவரை உண்மை",
	"Actuals to the end of":                   "உண்மை வரவு-செலவு — முடிவு வரை",
	"Administered by":                         "நிர்வகிப்பது",
	"All demands (net)":                       "அனைத்து மானியக் கோரிக்கைகள் (நிகர)",
	"As of":                                   "தேதி வரை",
	"Being compiled":                          "தொகுக்கப்படுகிறது",
	"Borrowed so far":                         "இதுவரை கடன்",
	"Borrowings and other liabilities":        "கடன்கள் மற்றும் பிற பொறுப்புகள்",
	"Budget & spending":                       "நிதி & செலவினம்",
	"Budget Estimate (BE)":                    "பட்ஜெட் மதிப்பீடு (BE)",
	"Budget allocations by major sector":      "முக்கியத் துறைவாரியான பட்ஜெட் ஒதுக்கீடுகள்",
	"Budget estimate":                         "பட்ஜெட் மதிப்பீடு",
	"Budget for the year":                     "ஆண்டுக்கான பட்ஜெட்",
	"Budget highlights":                       "பட்ஜெட் சிறப்பம்சங்கள்",
	"Budgeted for the year":                   "ஆண்டுக்கான பட்ஜெட்",
	"By major head (net)":                     "முதன்மைத் தலைப்பு வாரியாக (நிகர)",
	"Capital":                                 "மூலதனம்",
	"Capital expenditure":                     "மூலதனச் செலவு",
	"Capital vs revenue budget":               "மூலதனம் மற்றும் வருவாய்ப் பட்ஜெட்",
	"Central devolution":                      "மத்திய பங்கீடு",
	"Change":                                  "மாற்று",
	"Charged (not voted)":                     "சுமத்தப்பட்டது (வாக்கெடுப்பு இல்லை)",
	"Citizen Budget":                          "குடிமக்கள் பட்ஜெட்",
	"Commercial taxes (GST/VAT)":              "வணிக வரிகள் (GST/VAT)",
	"Debt repayment":                          "கடன் திருப்பிச் செலுத்தல்",
	"Demand":                                  "கோரிக்கை",
	"Demand book":                             "மானியக் கோரிக்கை நூல்",
	"Demands for grants 2026-27":              "மானியக் கோரிக்கைகள் 2026-27",
	"Department programmes":                   "துறைத் திட்டங்கள்",
	"Departments":                             "துறைகள்",
	"Direct state liability at 31 March 2026": "31 மார்ச் 2026 நிலவரப்படி நேரடி மாநிலப் பொறுப்பு",
	"Estimate":                                "மதிப்பீடு",
	"Every figure on Budget & Spending is read from an official document. Download the data as CSV, or open the document it came from.":                                                            "நிதிநிலை & செலவினம் பக்கத்திலுள்ள ஒவ்வொரு எண்ணும் ஓர் அதிகாரப்பூர்வ ஆவணத்திலிருந்து படிக்கப்படுகிறது. தரவை CSV ஆகப் பதிவிறக்குங்கள், அல்லது அது வந்த ஆவணத்தைத் திறவுங்கள்.",
	"Every headline delta is traceable to the reviewed source figures.":                                                                                                                            "ஒவ்வொரு முக்கிய மாற்றத்தையும் மறுஆய்வு செய்யப்பட்ட ஆதாரப் புள்ளிவிவரங்களுடன் சரிபார்க்கலாம்.",
	"Every work listed in the 2026-27 works books of Public Works (buildings), Highways and Water Resources: its estimate, what was spent to 31 March 2025, and what this year’s budget gives it.": "பொதுப்பணி (கட்டடங்கள்), நெடுஞ்சாலைகள், நீர்வளத் துறைகளின் 2026-27 பணிகள் புத்தகங்களில் உள்ள ஒவ்வொரு பணியும்: அதன் மதிப்பீடு, 31 மார்ச் 2025 வரை செலவு, இந்த ஆண்டு பட்ஜெட் அதற்கு வழங்குவது.",
	"Final RBE speech":      "இறுதி RBE உரை",
	"Fiscal deficit":        "நிதிப் பற்றாக்குறை",
	"Fiscal deficit (−)":    "நிதிப் பற்றாக்குறை (−)",
	"Fiscal deficit so far": "இதுவரை நிதிப் பற்றாக்குறை",
	"Fiscal deficit to {month}; {planned} planned for the year": "{month} வரை நிதிப் பற்றாக்குறை; ஆண்டுக்குத் திட்டமிட்டது {planned}",
	"Fiscal health":                          "நிதி ஆரோக்கியம்",
	"For these works, in the revised budget": "இந்தப் பணிகளுக்கு, திருத்திய பட்ஜெட்டில்",
	"Four-year trend (net expenditure)":      "நான்கு ஆண்டுப் போக்கு (நிகரச் செலவு)",
	"GSDP":                                   "GSDP",
	"Grants":                                 "மானியங்கள்",
	"Grants from the Union":                  "ஒன்றிய அரசின் மானியங்கள்",
	"Gross borrowings planned":               "திட்டமிடப்பட்ட மொத்தக் கடன்கள்",
	"Head of department":                     "துறைத் தலைமை",
	"Heads of department":                    "துறைத் தலைமைகள்",
	"How planned outlay is used":             "திட்டமிடப்பட்ட செலவு எவ்வாறு பயன்படுத்தப்படுகிறது",
	"How ₹1 is mobilised":                    "₹1 எவ்வாறு திரட்டப்படுகிறது",
	"IBE 2026-27":                            "இடைக்கால பட்ஜெட் 2026-27",
	"Interest payments":                      "வட்டிச் செலுத்தல்கள்",
	"Interim Budget 2026-27":                 "இடைக்கால பட்ஜெட் 2026-27",
	"Item":                                   "விவரம்",
	"Liability measures from different source periods": "வெவ்வேறு ஆதாரக் காலங்களின் பொறுப்பு அளவீடுகள்",
	"Loan disbursals":                      "கடன் வழங்கல்கள்",
	"Loans":                                "கடன்கள்",
	"Loans and advances given":             "வழங்கிய கடன்கள் மற்றும் முன்பணங்கள்",
	"Major PSU debt at 31 March 2026":      "31 மார்ச் 2026 நிலவரப்படி முக்கியப் பொதுத்துறை நிறுவனக் கடன்",
	"Major head":                           "முதன்மைத் தலைப்பு",
	"Mapped announcements":                 "வரைபடமாக்கப்பட்ட அறிவிப்புகள்",
	"Metric":                               "அளவீடு",
	"Motor vehicles":                       "மோட்டார் வாகனங்கள்",
	"My district":                          "என் மாவட்டம்",
	"My district budget":                   "என் மாவட்ட பட்ஜெட்",
	"Net loans disbursed":                  "நிகர கடன் வழங்கப்பட்டது",
	"Net public-debt increase":             "நிகரப் பொதுக்கடன் அதிகரிப்பு",
	"Non-tax revenue":                      "வரி அல்லாத வருவாய்",
	"Official state fiscal position":       "அதிகாரப்பூர்வ மாநில நிதி நிலை",
	"Operations & maintenance":             "செயல்பாடுகள் & பராமரிப்பு",
	"Others":                               "பிற",
	"Outstanding debt":                     "நிலுவைக் கடன்",
	"Overview":                             "மேலோட்டம்",
	"Own non-tax":                          "சொந்த வரி அல்லாத",
	"Own tax":                              "சொந்த வரி",
	"Pension, interest and debt repayment": "ஓய்வூதியம், வட்டி மற்றும் கடன் திருப்பிச் செலுத்துதல்",
	"Pensions":                             "ஓய்வூதியங்கள்",
	"Public debt":                          "பொதுக் கடன்",
	"Published fiscal indicators":          "வெளியிடப்பட்ட நிதிக் குறிகாட்டிகள்",
	"Published revenue sources":            "வெளியிடப்பட்ட வருவாய் ஆதாரங்கள்",
	"Published {stage} figures, mapped demand allocations and evidence-linked delivery updates. Unverified reports are excluded from public totals.": "வெளியிடப்பட்ட {stage} புள்ளிவிவரங்கள், வரைபடமாக்கப்பட்ட கோரிக்கை ஒதுக்கீடுகள் மற்றும் ஆதாரத்துடன் இணைந்த செயலாக்கப் புதுப்பிப்புகள். சரிபார்க்கப்படாத அறிக்கைகள் பொது மொத்தங்களில் சேர்க்கப்படுவதில்லை.",
	"RBE 2026-27":                    "திருத்திய பட்ஜெட் 2026-27",
	"RBE versus IBE fiscal position": "RBE மற்றும் IBE நிதி நிலை",
	"RE 2025-26":                     "திருத்திய மதிப்பீடு 2025-26",
	"Receipts & spending":            "வருவாய் & செலவு",
	"Revenue":                        "வருவாய்",
	"Revenue deficit":                "வருவாய்ப் பற்றாக்குறை",
	"Revenue deficit (−)":            "வருவாய்ப் பற்றாக்குறை (−)",
	"Revenue expenditure":            "வருவாய்ச் செலவு",
	"Revenue expenditure exceeds revenue receipts by the published amount; this is a fiscal pressure indicator, not an audit finding.": "வெளியிடப்பட்ட தொகை அளவுக்கு வருவாய்ச் செலவு வருவாய் வரவுகளை விட அதிகம்; இது நிதி அழுத்தக் குறிகாட்டி, தணிக்கைக் கண்டுபிடிப்பு அல்ல.",
	"Revenue receipts":              "வருவாய் வரவுகள்",
	"Revenue received so far":       "இதுவரை பெற்ற வருவாய்",
	"Revised Budget 2026-27":        "திருத்திய பட்ஜெட் 2026-27",
	"Revised Budget Estimate (RBE)": "திருத்திய பட்ஜெட் மதிப்பீடு (RBE)",
	"Revised Estimate 2025-26":      "திருத்திய மதிப்பீடு 2025-26",
	"Revised budget 2026-27":        "திருத்திய பட்ஜெட் 2026-27",
	"Revision comparison":           "திருத்த ஒப்பீடு",
	"Salaries":                      "சம்பளங்கள்",
	"Salaries and wages":            "சம்பளம் மற்றும் ஊதியம்",
	"Same period last year":         "கடந்த ஆண்டு இதே காலம்",
	"See the announcements whose speech wording names your district, including multi-district programmes, exact named-item amounts and verified works. A complete district budget is never inferred from a statewide total.": "பட்ஜெட் உரையில் உங்கள் மாவட்டத்தின் பெயர் இடம்பெறும் அறிவிப்புகளைப் பாருங்கள் — பல மாவட்டத் திட்டங்கள், பெயரிடப்பட்ட இனங்களின் சரியான தொகைகள் மற்றும் சரிபார்க்கப்பட்ட பணிகள் உட்பட. மாநில மொத்தத்திலிருந்து முழு மாவட்ட பட்ஜெட் ஒருபோதும் ஊகிக்கப்படுவதில்லை.",
	"Shared announcements":      "பகிரப்பட்ட அறிவிப்புகள்",
	"Sources & downloads":       "மூலங்கள் & பதிவிறக்கங்கள்",
	"Spending so far this year": "இந்த ஆண்டு இதுவரை செலவு",
	"Spent so far":              "இதுவரை செலவு",
	"Spent without an Assembly vote, e.g. debt and constitutional posts": "சட்டமன்ற வாக்கெடுப்பின்றி செலவிடப்படுவது — எ.கா. கடன், அரசியலமைப்புப் பதவிகள்",
	"Stamps & registration":             "முத்திரை & பதிவு",
	"State excise":                      "மாநில கலால்",
	"State's own-tax revenue breakdown": "மாநிலத்தின் சொந்த வரி வருவாய் விவரம்",
	"Statewide charge":                  "மாநில அளவிலான செலவு",
	"Statewide charge administered by the Finance Department":  "நிதித் துறை நிர்வகிக்கும் மாநில அளவிலான செலவு",
	"Statewide charges administered by the Finance Department": "நிதித் துறை நிர்வகிக்கும் மாநில அளவிலான செலவுகள்",
	"Subsidies": "மானியங்கள்",
	"Tamil Nadu budget — where the money goes": "தமிழ்நாடு பட்ஜெட் — பணம் எங்கே செல்கிறது",
	"Tax revenue (incl. share of Union taxes)": "வரி வருவாய் (ஒன்றிய வரிப் பங்கு உட்பட)",
	"The selected {stage} reports this fiscal-deficit ratio. This dashboard does not independently determine statutory compliance.":                "தேர்ந்தெடுத்த {stage} இந்த நிதிப் பற்றாக்குறை விகிதத்தைத் தெரிவிக்கிறது. சட்டப்பூர்வ இணக்கத்தை இந்தத் தளம் தனியாகத் தீர்மானிப்பதில்லை.",
	"This comparison view keeps unavailable demand-book amounts blank and marks combined parent allocations so citizens do not double-count them.": "குடிமக்கள் இருமுறை கணக்கிடாமல் இருக்க, இந்த ஒப்பீட்டுப் பார்வை கிடைக்காத கோரிக்கைப் புத்தகத் தொகைகளைக் காலியாக விட்டு, ஒருங்கிணைந்த ஒதுக்கீடுகளைக் குறிக்கிறது.",
	"This is the selected year-end liability estimate stated in the {stage}, shown without an unsupported pass/fail threshold.":                    "இது {stage} இல் குறிப்பிடப்பட்டுள்ள தேர்ந்தெடுத்த ஆண்டின் இறுதிப் பொறுப்பு மதிப்பீடு; ஆதாரமற்ற தேர்ச்சி/தோல்வி வரம்பின்றிக் காட்டப்படுகிறது.",
	"Total":                                      "மொத்தம்",
	"Total (RBE 2026-27)":                        "மொத்தம் (திருத்திய பட்ஜெட் 2026-27)",
	"Total (incl. loans and charged)":            "மொத்தம் (கடன்கள், சுமத்தப்பட்டவை உட்பட)",
	"Track budget announcements and delivery":    "பட்ஜெட் அறிவிப்புகளையும் நிறைவேற்றத்தையும் கண்காணிக்கவும்",
	"What changed after the interim budget?":     "இடைக்கால பட்ஜெட்டுக்குப் பின் என்ன மாறியது?",
	"Where every figure comes from":              "ஒவ்வொரு எண்ணும் எங்கிருந்து வருகிறது",
	"Where the money comes from & goes":          "பணம் எங்கிருந்து வருகிறது & செல்கிறது",
	"Works":                                      "பணிகள்",
	"Works in the budget":                        "பட்ஜெட்டில் உள்ள பணிகள்",
	"Works listed":                               "பட்டியலிடப்பட்ட பணிகள்",
	"Works under a head match its printed total": "ஒரு தலைப்பின் கீழ் உள்ள பணிகள் அதன் அச்சிட்ட மொத்தத்துடன் பொருந்துகின்றன",
	"of GSDP":                          "GSDP-யில்",
	"of budget":                        "பட்ஜெட்டில்",
	"ratios with source-stage labels":  "ஆதார நிலைக் குறிப்புகளுடன் விகிதங்கள்",
	"to the end of {month}":            "{month} இறுதி வரை",
	"vs RE 2025-26":                    "திருத்திய மதிப்பீடு 2025-26 உடன் ஒப்பிட",
	"{name} budget {year}":             "{name} — பட்ஜெட் {year}",
	"{name} budget {year}, Tamil Nadu": "{name} — தமிழ்நாடு பட்ஜெட் {year}",
	"{name} in the Tamil Nadu budget {year}: {amount} in the revised budget. Revenue, capital, who spends it and the change since 2024-25.": "தமிழ்நாடு பட்ஜெட் {year}-இல் {name}: திருத்திய பட்ஜெட்டில் {amount}. வருவாய், மூலதனம், யார் செலவிடுகிறார்கள், 2024-25 முதலான மாற்றம்.",
	"{n}-district announcement and allocation coverage":  "{n} மாவட்ட அறிவிப்பு மற்றும் ஒதுக்கீட்டு உள்ளடக்கம்",
	"{pct}% of the year’s budget, to the end of {month}": "ஆண்டு பட்ஜெட்டில் {pct}%, {month} இறுதி வரை",
	"{stage} total outlay, {year}":                       "{stage} மொத்த ஒதுக்கீடு, {year}",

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
{{- define "source" -}}
<p class="sr-src">{{.Label}} <strong>{{.Value}}</strong>{{range .Links}} · {{if .URL}}<a href="{{.URL}}" rel="noopener noreferrer">{{.Label}}</a>{{else}}{{.Label}}{{end}}{{end}}</p>
{{- end -}}
{{- define "record" -}}
<div class="seo-body seo-rec"{{with .Until}} data-until="{{.}}"{{end}}>{{range .Data}}<link rel="preload" as="fetch" href="{{.}}" crossorigin="use-credentials">{{end}}<div class="sr-top"><img src="/assets/logo/logo-mark.svg?v=cs1" alt="" width="28" height="28">NammaTN</div><main>
{{with .Crumbs}}<nav class="sr-crumbs">{{range .}}{{if .URL}}<a href="{{.URL}}">{{.Label}}</a>{{else}}<span>{{.Label}}</span>{{end}}{{end}}</nav>{{end}}
<h1>{{.Title}}</h1>{{with .TitleLocal}}<p class="sr-ta" lang="ta">{{.}}</p>{{end}}
{{- if or .Place .Office.URL}}<p class="sr-meta">{{with .Place}}<span>{{.}}</span>{{end}}{{if .Office.URL}}<a href="{{.Office.URL}}">{{.Office.Label}}</a>{{end}}</p>{{end}}
{{- with .Intro}}<p class="sr-intro">{{.}}</p>{{end}}
{{- with .Source}}{{template "source" .}}{{end}}
{{- if .Link.URL}}<p class="sr-act sr-act--line"><a href="{{.Link.URL}}">{{.Link.Label}}</a></p>{{end}}
{{- with .Badges}}<p class="sr-badges">{{range .}}<span>{{.}}</span>{{end}}</p>{{end}}
{{- if .Report.URL}}<p class="sr-act"><a href="{{.Report.URL}}" rel="nofollow">{{.Report.Label}}</a></p>{{end}}
{{- with .Tabs}}<nav class="sr-tabs">{{range .}}<a href="{{.URL}}"{{if .On}} aria-current="page"{{end}}>{{.Label}}</a>{{end}}</nav>{{else}}<hr>{{end}}
{{- with .Lead}}<p class="sr-lead"><strong>{{$.LeadTitle}}</strong> {{.}}</p>{{end}}
{{- if .CallNumber}}<a class="sr-call" href="tel:{{.CallDigits}}"><i aria-hidden="true"></i><span>{{.CallLabel}}<b>{{.CallNumber}}</b></span></a>{{else if .CallLater}}<div class="sr-call" aria-hidden="true"></div>{{end}}
{{- with .Notice}}<p class="sr-note{{if $.Plain}} sr-note--plain{{end}}{{if $.Muted}} sr-note--muted{{end}}{{if $.Strip}} sr-note--icon{{end}}">{{with $.NoticeTitle}}<b>{{.}}</b>{{end}}<span>{{.}}{{with $.NoticeLink.URL}} <a href="{{.}}">{{$.NoticeLink.Label}}</a>{{end}}</span></p>{{end}}
{{- if .Tiles}}<dl class="sr-tiles{{if .Strip}} sr-tiles--strip{{end}}">{{range .Tiles}}<div><dt>{{.Name}}</dt><dd>{{.Value}}</dd></div>{{end}}</dl>{{end}}
{{- range .Sections}}<section{{if .Bare}} class="sr-bare"{{end}}>{{if .Heading}}<h2>{{.Heading}}{{if .Count}} <span>({{.Count}})</span>{{end}}</h2>{{end}}{{with .Note}}<p>{{.}}</p>{{end}}{{with .Notice}}<p class="sr-note sr-note--info">{{.}}</p>{{end}}
{{- if .Tiles}}<dl class="sr-tiles">{{range .Tiles}}<div>{{with .Hint}}<dd class="sr-hint">{{.}}</dd>{{end}}<dt>{{.Name}}</dt><dd>{{.Value}}</dd></div>{{end}}</dl>{{end}}
{{- range .Facts}}<h3>{{.Name}}</h3><p><strong>{{.Value}}</strong></p><p>{{.Hint}}</p>{{end}}
{{- with .Table}}<div class="sr-table"><table>{{with .Head}}<thead><tr>{{range .}}<th scope="col">{{.}}</th>{{end}}</tr></thead>{{end}}<tbody>{{range .Rows}}<tr><th scope="row">{{if .URL}}<a href="{{.URL}}">{{.Label}}</a>{{else}}{{.Label}}{{end}}{{with .Sub}}<small>{{.}}</small>{{end}}</th>{{range .Cells}}<td>{{.}}</td>{{end}}</tr>{{end}}</tbody></table></div>{{end}}
{{- range .Groups}}{{with .Heading}}<h3>{{.}}</h3>{{end}}<ul>{{range .Officers}}<li><span class="sr-ini" aria-hidden="true">{{.Initials}}</span><div><strong>{{.Name}}</strong><span>{{.Post}}</span><i aria-hidden="true"></i></div></li>{{end}}</ul>{{end}}</section>{{end -}}
{{with .Foot}}{{template "source" .}}{{end -}}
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
