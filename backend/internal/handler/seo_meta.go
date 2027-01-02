package handler

import (
	"encoding/json"
	"html"
	"math"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"unicode"

	"nammatn/backend/internal/policedata"
	"nammatn/backend/internal/store"
)

// Server-side twin of src/app/core/meta/page-meta.ts (plus the per-page
// meta.set calls of the hub and detail components). The CSR app shell is
// identical for every client-rendered URL, so without this Google saw
// thousands of byte-identical pages ("Duplicate without user-selected
// canonical"). nginx SSI-includes the fragment rendered here into the shell's
// <head>; the client MetaService then updates the very same tags in place.
//
// Wording MUST stay in step with page-meta.ts and translations.ts so the raw
// HTML and the rendered page agree. Keep drift-prone facts out of snippets.

const (
	seoSiteName           = "NammaTN"
	seoDefaultDescription = "NammaTN — report civic issues and track government progress across Tamil Nadu."
	seoDefaultImage       = "/assets/logo/icon-512.png"
)

// seoPage is everything the head fragment needs for one URL.
type seoPage struct {
	Title       string // without the " · NammaTN" suffix
	Description string
	Path        string // canonical path, English (no query)
	Query       string // canonical filter params without lang (hubs only), seoCanonicalQuery form
	Type        string // website | article
	Image       string // path or absolute URL; "" → brand logo
	NoIndex     bool   // record does not exist / is not public
	JSONLD      any    // structured data; never written on a NoIndex page
	Body        any    // data for the server-written body (seo_body.go)
	retry       bool   // part of the page could not be loaded; cache briefly
}

// seoTA mirrors the Tamil entries in src/app/core/i18n/translations.ts for the
// keys the meta builders use. A key with no entry falls back to English, as
// I18nService.t does.
var seoTA = map[string]string{
	// Police structure
	"How Tamil Nadu Police is organised": "தமிழ்நாடு காவல்துறை எவ்வாறு அமைக்கப்பட்டுள்ளது",
	"Zones, ranges, police districts, commissionerates, wings and sanctioned strength of Tamil Nadu Police, from the Home Department’s Police Policy Note 2026-27.": "தமிழ்நாடு காவல்துறையின் மண்டலங்கள், சரகங்கள், காவல் மாவட்டங்கள், மாநகரக் காவல் ஆணையரகங்கள், பிரிவுகள் மற்றும் அனுமதிக்கப்பட்ட பணியிடங்கள் — உள்துறையின் காவல்துறைக் கொள்கை விளக்கக் குறிப்பு 2026-27-இலிருந்து.",
	"{name} — Tamil Nadu Police structure":           "{name} — தமிழ்நாடு காவல்துறை அமைப்பு",
	"{abbr}: {name}, Tamil Nadu Police":              "{abbr}: {name}, தமிழ்நாடு காவல்துறை",
	"{name}, Tamil Nadu Police: role & who heads it": "{name}, தமிழ்நாடு காவல்துறை: பணியும் தலைமையும்",
	"{name}: role & who heads it":                    "{name}: பணியும் தலைமையும்",
	"{name}, Tamil Nadu Police":                      "{name}, தமிழ்நாடு காவல்துறை",
	"{name}: headed by the {head}, under {parent}. Chain of command, posts and police stations from the Police Policy Note {year}.": "{name}: {head} தலைமையில், {parent} கீழ். கட்டளைச் சங்கிலி, பணியிடங்கள் மற்றும் காவல் நிலையங்கள் — காவல்துறைக் கொள்கை விளக்கக் குறிப்பு {year}.",
	"{name}, under {parent}. Chain of command, posts and police stations from the Police Policy Note {year}.":                       "{name}, {parent} கீழ். கட்டளைச் சங்கிலி, பணியிடங்கள் மற்றும் காவல் நிலையங்கள் — காவல்துறைக் கொள்கை விளக்கக் குறிப்பு {year}.",
	// Hospitals
	"{hospital}, {district} — departments, beds & facilities": "{hospital}, {district} — துறைகள், படுக்கைகள் & வசதிகள்",
	"{hospital} — departments, beds & facilities":             "{hospital} — துறைகள், படுக்கைகள் & வசதிகள்",
	"{n} beds":          "{n} படுக்கைகள்",
	"24-hour emergency": "24 மணி நேர அவசர சிகிச்சை",
	" in {place}":       " — {place}",
	"{kind}{where}{facts}. Departments, facilities and patient issues on NammaTN.": "{kind}{where}{facts}. துறைகள், வசதிகள் மற்றும் நோயாளர் புகார்கள் நம்ம TN-இல்.",
	"Government medical college hospital":                                          "அரசு மருத்துவக் கல்லூரி மருத்துவமனை",
	"Government district headquarters hospital":                                    "அரசு மாவட்டத் தலைமை மருத்துவமனை",
	"Government taluk hospital":                                                    "அரசு வட்ட மருத்துவமனை",
	"Government community health centre":                                           "அரசு சமுதாய சுகாதார நிலையம்",
	"Government primary health centre":                                             "அரசு ஆரம்ப சுகாதார நிலையம்",
	"ESI hospital":                                                                 "இ.எஸ்.ஐ மருத்துவமனை",
	"Government AYUSH hospital":                                                    "அரசு ஆயுஷ் மருத்துவமனை",
	// Petitions
	"Tamil Nadu":                  "தமிழ்நாடு",
	"{title} — petition, {place}": "{title} — மனு, {place}",
	"{title} — petition":          "{title} — மனு",
	// Police offices
	"{place} district police officers list — SP, DSPs & contacts": "{place} மாவட்டக் காவல் அதிகாரிகள் பட்டியல் — SP, DSP & தொடர்புகள்",
	"{place} police officers list — DCPs, ACPs & contacts":        "{place} காவல் அதிகாரிகள் பட்டியல் — DCP, ACP & தொடர்புகள்",
	"{unit} officers list & contacts":                             "{unit} அதிகாரிகள் பட்டியல் & தொடர்புகள்",
	" and {n} police stations":                                    " மற்றும் {n} காவல் நிலையங்கள்",
	"{place} police: {n} officers led by {head}{stations}, with designations and office contacts. Independent public record on NammaTN.": "{place} காவல்துறை: {head} தலைமையில் {n} அதிகாரிகள்{stations}, பதவிகள் மற்றும் அலுவலகத் தொடர்புகளுடன். நம்ம TN-இன் சுயாதீன பொதுப் பதிவு.",
	"{place} police: {n} officers{stations}, with designations and office contacts. Independent public record on NammaTN.":               "{place} காவல்துறை: {n} அதிகாரிகள்{stations}, பதவிகள் மற்றும் அலுவலகத் தொடர்புகளுடன். நம்ம TN-இன் சுயாதீன பொதுப் பதிவு.",
	// Police stations
	"{station}, {district} — location & officers": "{station}, {district} — இருப்பிடம் & அதிகாரிகள்",
	"{station}, {district} — location & map":      "{station}, {district} — இருப்பிடம் & வரைபடம்",
	"{station}{where}: location, police officers in charge and civic issues reported there. Independent public record on NammaTN.": "{station}{where}: இருப்பிடம், பொறுப்புக் காவல் அதிகாரிகள் மற்றும் அங்கு புகாரளிக்கப்பட்ட குடிமைப் பிரச்சினைகள். நம்ம TN-இன் சுயாதீன பொதுப் பதிவு.",
	"{station}{where}: location on the map and civic issues reported there. Independent public record on NammaTN.":                 "{station}{where}: வரைபடத்தில் இருப்பிடம் மற்றும் அங்கு புகாரளிக்கப்பட்ட குடிமைப் பிரச்சினைகள். நம்ம TN-இன் சுயாதீன பொதுப் பதிவு.",
	"All Women Police Station":   "அனைத்து மகளிர் காவல் நிலையம்",
	"Traffic Police Station":     "போக்குவரத்துக் காவல் நிலையம்",
	"Cyber Crime Police Station": "இணையக் குற்றக் காவல் நிலையம்",
	"Railway Police Station":     "இருப்புப்பாதைக் காவல் நிலையம்",
	"Coastal Police Station":     "கடலோரக் காவல் நிலையம்",
	"Police Outpost":             "காவல் புறக்காவல் நிலையம்",
	// Assemblies + ministers
	"{name} assembly constituency (No. {n}) — MLA & civic issues": "{name} சட்டமன்றத் தொகுதி (எண் {n}) — எம்எல்ஏ & குடிமைப் பிரச்சினைகள்",
	", {district} district": ", {district} மாவட்டம்",
	"{name}{district}: MLA {mla}, and {total} citizen-reported civic issues ({open} open) — independently tracked on NammaTN.": "{name}{district}: எம்எல்ஏ {mla}, மக்கள் புகாரளித்த {total} குடிமைப் பிரச்சினைகள் ({open} நிலுவையில்) — நம்ம TN-இல் சுயாதீனமாகக் கண்காணிக்கப்படுகிறது.",
	"{name}{district}: {total} citizen-reported civic issues ({open} open) — independently tracked on NammaTN.":                "{name}{district}: மக்கள் புகாரளித்த {total} குடிமைப் பிரச்சினைகள் ({open} நிலுவையில்) — நம்ம TN-இல் சுயாதீனமாகக் கண்காணிக்கப்படுகிறது.",
	"{name} — portfolio & public record": "{name} — துறைகள் & பொதுப் பதிவு",
	"{name}, {ministry} — public record": "{name}, {ministry} — பொதுப் பதிவு",
	", MLA for {seat}":                   ", {seat} சட்டமன்ற உறுப்பினர்",
	"{name}{seat}: {position}. Departments: {depts}. Citizen issues in their portfolio, tracked publicly on NammaTN.": "{name}{seat}: {position}. துறைகள்: {depts}. அவர்களின் துறைகளில் மக்கள் புகார்கள், நம்ம TN-இல் பொதுவில் கண்காணிக்கப்படுகின்றன.",
	// Districts + departments
	"{name} district": "{name} மாவட்டம்",
	"{name} district, Tamil Nadu on NammaTN — elected representatives, departments, offices and citizen issues.": "தமிழ்நாடு, {name} மாவட்டம் — மக்கள் பிரதிநிதிகள், துறைகள், அலுவலகங்கள் மற்றும் மக்கள் புகார்கள், நம்ம TN-இல்.",
	"{name}, Government of Tamil Nadu on NammaTN — leadership, promises, delivery and related citizen issues.":   "{name}, தமிழ்நாடு அரசு — தலைமை, வாக்குறுதிகள், செயலாக்கம் மற்றும் தொடர்புடைய மக்கள் புகார்கள், நம்ம TN-இல்.",
	// Water bodies, mineral assets, substations, department records
	"{name}, {district} — {kind} profile & citizen issues": "{name}, {district} — {kind} விவரம் & மக்கள் புகார்கள்",
	"{name} — {kind} profile & citizen issues":             "{name} — {kind} விவரம் & மக்கள் புகார்கள்",
	"{name} basin":      "{name} படுகை",
	"{n} mcft capacity": "{n} மி.க.அடி கொள்ளளவு",
	"{n} ha":            "{n} ஹெக்டேர்",
	"Reservoir":         "நீர்த்தேக்கம்",
	"Tank":              "ஏரி / குளம்",
	"{kind}{where}{facts}. Location, custodian and citizen-reported issues, including encroachment, on NammaTN.":                             "{kind}{where}{facts}. இருப்பிடம், பராமரிப்புப் பொறுப்பு மற்றும் ஆக்கிரமிப்பு உள்ளிட்ட மக்கள் புகார்கள், நம்ம TN-இல்.",
	"{name}, {district} — mining register record & complaints":                                                                               "{name}, {district} — சுரங்கப் பதிவேட்டுப் பதிவு & புகார்கள்",
	"{name} — mining register record & complaints":                                                                                           "{name} — சுரங்கப் பதிவேட்டுப் பதிவு & புகார்கள்",
	"{kind}{mineral}{where} in the public mining register: validity dates, record freshness and confidential citizen complaints on NammaTN.": "{kind}{mineral}{where} — பொதுச் சுரங்கப் பதிவேட்டில்: செல்லுபடி தேதிகள், பதிவின் புதுமை மற்றும் ரகசிய மக்கள் புகார்கள், நம்ம TN-இல்.",
	"Quarry":      "குவாரி",
	"Lease":       "குத்தகை",
	"DMF work":    "மாவட்ட கனிம நிதி பணி",
	"River sand":  "ஆற்று மணல்",
	"Rough stone": "கருங்கல்",
	"Gravel":      "சரளை",
	"Limestone":   "சுண்ணாம்புக்கல்",
	"Granite":     "கிரானைட்",
	"{substation}, {district} — power cut number & details": "{substation}, {district} — மின்தடை புகார் எண் & விவரங்கள்",
	"{substation} — power cut number & details":             "{substation} — மின்தடை புகார் எண் & விவரங்கள்",
	"{n} MVA capacity":   "{n} MVA திறன்",
	"{kv} kV substation": "{kv} kV துணை மின்நிலையம்",
	"Substation":         "துணை மின்நிலையம்",
	"{kind}{where}{facts}. Complaint number for a power cut, planned cuts and reported power problems.": "{kind}{where}{facts}. மின் தடைக்கான புகார் எண், திட்டமிட்ட மின் நிறுத்தங்கள், பதிவான மின்சாரப் பிரச்சினைகள்.",
	"{name} — public issue record": "{name} — பொதுப் புகார் பதிவு",
	"Citizen-reported civic issues classified to {name}: twelve-month trend, issue categories and districts. Independent public record on NammaTN.": "{name} — இத்துறைக்கு வகைப்படுத்தப்பட்ட மக்கள் புகார்கள்: பன்னிரண்டு மாதப் போக்கு, புகார் வகைகள் மற்றும் மாவட்டங்கள். நம்ம TN-இன் சுயாதீன பொதுப் பதிவு.",
	"{name} — budget and spending": "{name} — நிதிநிலையும் செலவினமும்",
	"{name}: 2026-27 budget by demand and office, four budget stages, budget announcements, schemes, Policy Note and CAG audit reports, from official documents. On NammaTN.": "{name}: 2026-27 நிதிநிலை — மானியக் கோரிக்கை மற்றும் அலுவலக வாரியாக, நான்கு நிதிநிலைக் கட்டங்கள், நிதிநிலை அறிவிப்புகள், திட்டங்கள், கொள்கை விளக்கக் குறிப்பு மற்றும் CAG தணிக்கை அறிக்கைகள், அதிகாரப்பூர்வ ஆவணங்களிலிருந்து. நம்ம TN-இல்.",
	// Hubs
	"Government hospitals in Tamil Nadu — directory, beds & departments": "தமிழ்நாட்டின் அரசு மருத்துவமனைகள் — அடைவு, படுக்கைகள் & துறைகள்",
	"Find government hospitals across Tamil Nadu — medical colleges, district and taluk hospitals, CHCs and PHCs — with departments, beds and facilities. Independent directory on NammaTN.": "தமிழ்நாடு முழுவதும் உள்ள அரசு மருத்துவமனைகளைக் கண்டறியுங்கள் — மருத்துவக் கல்லூரிகள், மாவட்ட மற்றும் வட்ட மருத்துவமனைகள், சமுதாய மற்றும் ஆரம்ப சுகாதார நிலையங்கள் — துறைகள், படுக்கைகள் மற்றும் வசதிகளுடன். நம்ம TN-இன் சுயாதீன அடைவு.",
	"Police stations in Tamil Nadu — find your nearest station": "தமிழ்நாட்டின் காவல் நிலையங்கள் — உங்கள் அருகிலுள்ள நிலையத்தைக் கண்டறியுங்கள்",
	"Find any police station in Tamil Nadu by name, district or your location — addresses, jurisdiction and officers in charge. Independent public directory on NammaTN.": "தமிழ்நாட்டின் எந்தக் காவல் நிலையத்தையும் பெயர், மாவட்டம் அல்லது உங்கள் இருப்பிடம் மூலம் கண்டறியுங்கள் — முகவரிகள், எல்லை மற்றும் பொறுப்பு அதிகாரிகள். நம்ம TN-இன் சுயாதீன பொது அடைவு.",
	"Heritage of Tamil Nadu":                 "தமிழ்நாட்டின் மரபு",
	seoVisitTitle:                            "தமிழ்நாடு சுற்றுலா: கோயில் நேரம், பயணங்கள், விழா நாட்கள்",
	seoVisitDescription:                      "தமிழ்நாட்டுக் கோயில்கள் திறக்கும் நேரம், புனிதப் பயணங்கள், ஒருநாள் சுற்றுலா, விழா நாட்கள், கிரிவல நேரம் — செல்லும் வழியும் பார்வையாளர் கருத்தும்.",
	"Government jobs open now":               "இப்போது விண்ணப்பிக்கக்கூடிய அரசு வேலைகள்",
	"Government jobs in {district} district": "{district} மாவட்ட அரசு வேலைகள்",
	seoJobHubTitle:                           "தமிழ்நாடு அரசு வேலைவாய்ப்பு: இப்போது விண்ணப்பிக்கக்கூடியவை",
	seoJobHubDescription:                     "தமிழ்நாட்டில் இன்று விண்ணப்பிக்கக்கூடிய அரசு வேலைகள்: 38 மாவட்டங்கள், TNPSC, TRB. கடைசி நாளும் அதிகாரப்பூர்வ அறிவிப்பும் உடன்.",
	seoJobTitle:                              "{district} மாவட்ட அரசு வேலைவாய்ப்பு: கடைசி நாள், அறிவிப்பு",
	seoJobDesc:                               "{district} மாவட்டத்தில் இப்போது விண்ணப்பிக்கக்கூடிய அரசு வேலைகள்: கடைசி நாள், அதிகாரப்பூர்வ அறிவிப்பு. TNPSC, TRB தேர்வுகளும் உடன்.",
	"Which government jobs suit me?":         "எனக்கு ஏற்ற அரசு வேலைகள் எவை?",
	seoExamHubTitle:                          "படிப்புக்கு ஏற்ற அரசு வேலைகள்: எவற்றுக்கு விண்ணப்பிக்கலாம்?",
	seoExamHubDescription:                    "சில கேள்விகளுக்குப் பதில் சொல்லுங்கள்; உங்கள் பட்டம், டிப்ளோமா அல்லது வகுப்புக்கு ஏற்ற தமிழ்நாடு, ஒன்றிய அரசுப் பணிகளை வயது வரம்பு, அதிகாரப்பூர்வ விதியுடன் பாருங்கள்.",
	seoExamTitle:                             "{exam}: வயது வரம்பு, கல்வித் தகுதி, தேர்வு நிலைகள்",
	seoExamDesc:                              "{exam}: {posts}. வயது வரம்பு, கல்வித் தகுதி, தேர்வு நிலைகள், விண்ணப்பிக்கும் முறை. அதிகாரப்பூர்வ அறிவிப்பிலிருந்து.",
	"Age limit":                              "வயது வரம்பு",
	"What you need":                          "தேவையானவை",
	"Stages of the exam":                     "தேர்வு நிலைகள்",
	"Which benefits can I get?":              "எனக்கு எந்த அரசு உதவிகள் கிடைக்கும்?",
	seoBenefitHubTitle:                       "தமிழக அரசுத் திட்டங்கள்: எனக்கு எந்த உதவி கிடைக்கும்?",
	seoBenefitHubDescription:                 "சில கேள்விகளுக்குப் பதில் சொல்லுங்கள்; உங்களுக்குக் கிடைக்கக்கூடிய ஓய்வூதியம், கல்வி உதவித்தொகை, கடன், பிற அரசு உதவிகளைப் பாருங்கள். ஆவணங்கள், விண்ணப்பிக்கும் முறையுடன்.",
	seoBenefitTitle:                          "{scheme}: யாருக்குக் கிடைக்கும், எப்படி விண்ணப்பிப்பது",
	seoBenefitDesc:                           "{scheme}: {get}. யாருக்குக் கிடைக்கும், தேவையான ஆவணங்கள், விண்ணப்பிக்கும் முறை, அதிகாரப்பூர்வ ஆதாரம்.",
	"Who can get it":                         "யாருக்குக் கிடைக்கும்",
	"Papers":                                 "ஆவணங்கள்",
	"How to apply":                           "எப்படி விண்ணப்பிப்பது",
	"Where to ask":                           "எங்கே கேட்பது",
	"Dam levels today":                       "இன்றைய அணை நீர்மட்டம்",
	"My Area":                                "என் பகுதி",
	"Dam levels in {name} district":          "{name} மாவட்ட அணைகளின் நீர்மட்டம்",
	seoDamHubTitle:                           "தமிழ்நாடு அணைகளின் இன்றைய நீர்மட்டம்: மேட்டூர், வைகை, மேலும் 87",
	seoDamHubDescription:                     "தமிழ்நாட்டின் 89 அணைகள், ஏரிகளின் இன்றைய நீர்மட்டம், நீர் இருப்பு. அரசின் தினசரி அறிக்கையிலிருந்து; நேற்றும் கடந்த ஆண்டும் ஒப்பீடு.",
	seoDamTitle:                              "{dam} இன்றைய நீர்மட்டம்",
	seoDamDesc:                               "{day} அன்று {dam} நீர்மட்டம் {level} அடி. கொள்ளளவில் {pct}% நீர் உள்ளது. நேற்றும் கடந்த ஆண்டும் ஒப்பிட்டுப் பாருங்கள்.",
	seoDamNoneDesc:                           "{dam} ({district} மாவட்டம்): நீர்மட்டம், நீர் இருப்பு. அரசின் தினசரி அறிக்கையிலிருந்து.",
	seoAreaTitle:                             "என் பகுதி: அணை நீர்மட்டம், விடுமுறை, உங்கள் மாவட்டச் செய்திகள்",
	seoAreaDescription:                       "உங்கள் மாவட்டத்தைப் பின்தொடருங்கள்: அணை நீர்மட்டம், அரசு விடுமுறை, புதிய அலுவலர்கள், மனுக்கள், குடிமக்கள் புகார்கள். புதிதாக ஏதாவது இருந்தால் அறிவிப்பு வரும்.",
	"Who runs my ward now?":                  "என் வார்டு இப்போது யார் பொறுப்பில்?",
	seoWardHubTitle:                          "என் வார்டு இப்போது யார் பொறுப்பில்? கவுன்சிலர்கள் பட்டியல்",
	seoWardHubDescription:                    "தமிழ்நாட்டின் 650 நகரங்கள், 12,500 கிராம ஊராட்சிகளில் உங்கள் வார்டு கவுன்சிலர் அல்லது பொறுப்பு அலுவலர் யார், எப்போது வரை என்பதைப் பாருங்கள்.",
	seoWardTownTitle:                         "{place}: வார்டு கவுன்சிலர்கள், பொறுப்பில் யார்",
	seoWardNewTownTitle:                      "{place}: இப்போது பொறுப்பில் யார்",
	seoWardUnionTitle:                        "{place}: ஊராட்சிகள் இப்போது யார் பொறுப்பில்",
	seoWardTownDesc:                          "{place}, {district} மாவட்டம்: {n} வார்டுகளின் கவுன்சிலர்கள், அவர்களின் கட்சி, இப்போது பொறுப்பில் இருப்பவர், எப்போது வரை.",
	seoWardNewTownDesc:                       "{place}, {district} மாவட்டம்: இப்போது பொறுப்பில் இருப்பவர் யார், கவுன்சிலர்கள் எப்போது வருவார்கள்.",
	seoWardUnionDesc:                         "{place}, {district} மாவட்டம்: {n} கிராம ஊராட்சிகளை இப்போது நடத்தும் அலுவலர் யார், எப்போது வரை.",
	seoToursTitle:                            "தமிழ்நாடு அரசு சுற்றுலாக்கள்: TTDC, TNSTC, IRCTC",
	seoToursDescription:                      "TTDC, TNSTC, IRCTC வழங்கும் தமிழ்நாட்டுச் சுற்றுலாத் திட்டங்கள் — இன்றைய கட்டணம், நாட்கள், புறப்படும் ஊர், பதிவு செய்யும் அதிகாரப்பூர்வப் பக்கம்.",
	"Government tours in Tamil Nadu":         "தமிழ்நாட்டில் அரசு சுற்றுலாக்கள்",
	"My plan":                                "என் பயணத் திட்டம்",
	"Visit Tamil Nadu":                       "தமிழ்நாட்டைக் காணுங்கள்",
	"{name}: how to reach":                   "{name}: செல்லும் வழி",
	"{name}: timings and how to reach":       "{name}: நேரமும் செல்லும் வழியும்",
	"Timings":                                "நேரம்",
	"Railway station":                        "இரயில் நிலையம்",
	"Explore Tamil Nadu’s monuments, temples, forts, archaeological sites and natural landmarks on a live map — filtered by historical era, from the Sangam age to today.": "தமிழ்நாட்டின் நினைவுச்சின்னங்கள், கோயில்கள், கோட்டைகள், தொல்லியல் தளங்கள் மற்றும் இயற்கை அடையாளங்களை நேரடி வரைபடத்தில் ஆராயுங்கள் — சங்க காலம் முதல் இன்று வரை, வரலாற்றுக் காலம் வாரியாக.",
	"Tamil Nadu through time": "காலப்பயணத்தில் தமிழ்நாடு",
	"Two thousand years in one scroll — the Sangam age, Pallavas, Cholas, Pandyas, Nayaks, the colonial centuries and modern Tamil Nadu, each linked to the monuments it left behind.": "ஒரே பக்கத்தில் இரண்டாயிரம் ஆண்டுகள் — சங்க காலம், பல்லவர், சோழர், பாண்டியர், நாயக்கர், காலனித்துவ நூற்றாண்டுகள் மற்றும் நவீன தமிழ்நாடு, ஒவ்வொன்றும் அது விட்டுச்சென்ற நினைவுச்சின்னங்களுடன்.",
	"Departments":            "துறைகள்",
	"Districts":              "மாவட்டங்கள்",
	"Report an issue":        "புகார் தெரிவி",
	"Commitments & delivery": "வாக்குறுதிகள் & செயலாக்கம்",
	"Police":                 "காவல்துறை",
	// Hubs, prerendered pages (Tamil URLs), noindex routes, record titles
	"Report civic issues · Track your government": "குடிமைப் பிரச்சினைகளைப் புகாரளியுங்கள் · உங்கள் அரசைக் கண்காணியுங்கள்",
	"NammaTN is an independent civic platform for Tamil Nadu — publish and track citizen reports, verify fixes with the community, and explore public records district by district.": "நம்ம TN தமிழ்நாட்டுக்கான சுயாதீன குடிமைத் தளம் — மக்கள் புகார்களை வெளியிட்டுக் கண்காணியுங்கள், சமூகத்துடன் தீர்வுகளை உறுதிசெய்யுங்கள், மாவட்ட வாரியாகப் பொதுப் பதிவுகளை ஆராயுங்கள்.",
	"Citizen issues": "குடிமக்கள் புகார்கள்",
	"Browse and track citizen-reported civic issues across Tamil Nadu on NammaTN — independently published, community-verified and classified for public reference.": "தமிழ்நாடு முழுவதும் மக்கள் புகாரளித்த குடிமைப் பிரச்சினைகளைப் பார்த்துக் கண்காணியுங்கள் — சுயாதீனமாக வெளியிடப்பட்டு, சமூகத்தால் உறுதிசெய்யப்பட்டு, பொதுக் குறிப்புக்காக வகைப்படுத்தப்பட்டவை.",
	"About": "எங்களைப் பற்றி",
	"NammaTN is an independent, self-funded civic platform for Tamil Nadu, built and maintained solely by Santhosh Balaji S. Not a government website and not aligned with any political party.": "நம்ம TN தமிழ்நாட்டுக்கான சுயாதீன, சுய நிதியிலான குடிமைத் தளம்; சந்தோஷ் பாலாஜி எஸ் அவர்களால் மட்டுமே உருவாக்கப்பட்டுப் பராமரிக்கப்படுகிறது. இது அரசு இணையதளம் அல்ல; எந்த அரசியல் கட்சியுடனும் இணைந்ததல்ல.",
	"Open Data": "திறந்த தரவு",
	"Download NammaTN’s open civic and budget dataset for Tamil Nadu — citizen issues, 2026–27 RBE demands, announcements, works and fiscal transparency data.": "தமிழ்நாட்டுக்கான நம்ம TN-இன் திறந்த குடிமை மற்றும் வரவுசெலவுத் தரவுகளைப் பதிவிறக்குங்கள் — மக்கள் புகார்கள், 2026–27 திருத்திய மதிப்பீட்டுக் கோரிக்கைகள், அறிவிப்புகள், பணிகள் மற்றும் நிதி வெளிப்படைத் தரவு.",
	"Privacy":    "தனியுரிமை",
	"Terms":      "விதிமுறைகள்",
	"Disclaimer": "மறுப்பு",
	"Explore":    "ஆராய்க",
	"Every NammaTN civic module in one place — government, districts, hospitals, police, water bodies, the state budget and more, across Tamil Nadu.": "நம்ம TN-இன் அனைத்துக் குடிமைப் பகுதிகளும் ஒரே இடத்தில் — அரசு, மாவட்டங்கள், மருத்துவமனைகள், காவல்துறை, நீர்நிலைகள், மாநில பட்ஜெட் மற்றும் பல, தமிழ்நாடு முழுவதும்.",
	"Assembly constituencies": "சட்டமன்றத் தொகுதிகள்",
	"All 234 assembly constituencies of Tamil Nadu — the MLA and citizen-reported civic issues for each seat, independently tracked on NammaTN.": "தமிழ்நாட்டின் 234 சட்டமன்றத் தொகுதிகளும் — ஒவ்வொரு தொகுதியின் எம்எல்ஏ மற்றும் மக்கள் புகாரளித்த குடிமைப் பிரச்சினைகள், நம்ம TN-இல் சுயாதீனமாகக் கண்காணிக்கப்படுகின்றன.",
	"Departments of the Government of Tamil Nadu — leadership, commitments, delivery and related citizen issues, on NammaTN.":                    "தமிழ்நாடு அரசின் துறைகள் — தலைமை, வாக்குறுதிகள், செயலாக்கம் மற்றும் தொடர்புடைய மக்கள் புகார்கள், நம்ம TN-இல்.",
	"Ministers public records": "அமைச்சர்களின் பொதுப் பதிவுகள்",
	"Public records of Tamil Nadu ministers — portfolios, departments and the citizen issues in each portfolio, on NammaTN.": "தமிழ்நாடு அமைச்சர்களின் பொதுப் பதிவுகள் — பொறுப்புகள், துறைகள் மற்றும் ஒவ்வொரு பொறுப்பிலும் உள்ள மக்கள் புகார்கள், நம்ம TN-இல்.",
	"IAS · IPS · IFS officers": "IAS · IPS · IFS அதிகாரிகள்",
	"IAS, IPS and IFS officers serving in Tamil Nadu — postings and departments from official sources, on NammaTN.":                                               "தமிழ்நாட்டில் பணியாற்றும் IAS, IPS மற்றும் IFS அதிகாரிகள் — அதிகாரப்பூர்வ ஆதாரங்களிலிருந்து பணியிடங்கள் மற்றும் துறைகள், நம்ம TN-இல்.",
	"Tamil Nadu Police on NammaTN — how the force is organised, police stations, district police offices and officers.":                                           "நம்ம TN-இல் தமிழ்நாடு காவல்துறை — அமைப்பு முறை, காவல் நிலையங்கள், மாவட்டக் காவல் அலுவலகங்கள் மற்றும் அதிகாரிகள்.",
	"Government of Tamil Nadu commitments, budget announcements and schemes, each with source-linked evidence of delivery. Independent public record on NammaTN.": "தமிழ்நாடு அரசின் வாக்குறுதிகள், பட்ஜெட் அறிவிப்புகள் மற்றும் திட்டங்கள் — ஒவ்வொன்றும் செயலாக்கத்துக்கான ஆதார இணைப்புடன். நம்ம TN-இன் சுயாதீன பொதுப் பதிவு.",
	"District delivery map": "மாவட்ட நிறைவேற்ற வரைபடம்",
	"District-by-district map of Tamil Nadu government commitments and budget announcements and how far each has been delivered, on NammaTN.": "தமிழ்நாடு அரசின் வாக்குறுதிகள் மற்றும் பட்ஜெட் அறிவிப்புகளின் மாவட்ட வாரியான வரைபடம் — ஒவ்வொன்றும் எந்த அளவு நிறைவேறியுள்ளது, நம்ம TN-இல்.",
	"Every district of Tamil Nadu — elected representatives, departments, offices and citizen issues, district by district, on NammaTN.":      "தமிழ்நாட்டின் அனைத்து மாவட்டங்களும் — மக்கள் பிரதிநிதிகள், துறைகள், அலுவலகங்கள் மற்றும் மக்கள் புகார்கள், மாவட்ட வாரியாக, நம்ம TN-இல்.",
	"{name} district map: taluks & villages": "{name} மாவட்ட வரைபடம்: வட்டங்கள் & கிராமங்கள்",
	"Map of {name} district: its revenue divisions, taluks and villages, with the offices of the Collector, RDO, Tahsildar and VAO, on NammaTN.": "{name} மாவட்ட வரைபடம்: வருவாய் கோட்டங்கள், வட்டங்கள், கிராமங்கள்; ஆட்சியர், கோட்டாட்சியர், வட்டாட்சியர், கிராம நிர்வாக அலுவலர் அலுவலகங்கள் — நம்ம TN-இல்.",
	"Tamil Nadu district map: taluks & villages": "தமிழ்நாடு மாவட்ட வரைபடம்: வட்டங்கள் & கிராமங்கள்",
	"Map of Tamil Nadu’s 38 districts with their revenue divisions, taluks and villages, and the offices of the Collector, RDO, Tahsildar and VAO, on NammaTN.":           "தமிழ்நாட்டின் 38 மாவட்டங்களின் வரைபடம்: வருவாய் கோட்டங்கள், வட்டங்கள், கிராமங்கள்; ஆட்சியர், கோட்டாட்சியர், வட்டாட்சியர், கிராம நிர்வாக அலுவலர் அலுவலகங்கள் — நம்ம TN-இல்.",
	"Report a civic issue anywhere in Tamil Nadu — potholes, garbage, water supply, streetlights and more — with a photo and location, and track it to a fix on NammaTN.": "தமிழ்நாட்டில் எங்கும் உள்ள குடிமைப் பிரச்சினையைப் புகாரளியுங்கள் — சாலைப் பள்ளங்கள், குப்பை, குடிநீர், தெருவிளக்குகள் மற்றும் பல — புகைப்படம் மற்றும் இருப்பிடத்துடன்; தீர்வு வரை நம்ம TN-இல் கண்காணியுங்கள்.",
	"Water bodies & dams": "நீர்நிலைகள் & அணைகள்",
	"Reservoirs, dams and tanks of Tamil Nadu on a map — location, custodian and citizen-reported issues such as encroachment, on NammaTN.": "தமிழ்நாட்டின் நீர்த்தேக்கங்கள், அணைகள் மற்றும் ஏரிகள் வரைபடத்தில் — இருப்பிடம், பராமரிப்புப் பொறுப்பு மற்றும் ஆக்கிரமிப்பு போன்ற மக்கள் புகார்கள், நம்ம TN-இல்.",
	"Roads & highways": "சாலைகள் & நெடுஞ்சாலைகள்",
	"Roads and highways in Tamil Nadu — district road scorecards, highway divisions, minor ports and citizen-reported road issues, on NammaTN.": "தமிழ்நாட்டின் சாலைகள் மற்றும் நெடுஞ்சாலைகள் — மாவட்டச் சாலை மதிப்பீடுகள், நெடுஞ்சாலைக் கோட்டங்கள், சிறு துறைமுகங்கள் மற்றும் மக்கள் சாலைப் புகார்கள், நம்ம TN-இல்.",
	"Mines & minerals": "சுரங்கங்கள் & கனிமங்கள்",
	"Report illegal mining in Tamil Nadu in confidence, and see public mining complaints by district, the department’s budget, schemes and officers, on NammaTN.": "தமிழ்நாட்டில் சட்டவிரோதச் சுரங்கத்தை ரகசியமாகப் புகாரளியுங்கள்; மாவட்ட வாரியான பொதுச் சுரங்கப் புகார்கள், துறையின் நிதிநிலை, திட்டங்கள் மற்றும் அதிகாரிகளைப் பாருங்கள், நம்ம TN-இல்.",
	"Power & energy": "மின்சாரம் & ஆற்றல்",
	"Tamil Nadu’s power sector in public view — grid indicators, generation mix, substations and citizen-reported power issues, on NammaTN.": "தமிழ்நாட்டின் மின்துறை பொதுப் பார்வையில் — மின் கட்டமைப்புக் குறியீடுகள், உற்பத்திக் கலவை, துணை மின்நிலையங்கள் மற்றும் மக்கள் மின் புகார்கள், நம்ம TN-இல்.",
	"Industries & Investment Observatory": "தொழில்கள் மற்றும் முதலீட்டு கண்காணிப்பகம்",
	"Industries and investment in Tamil Nadu — district economies, evidence-linked investment MoUs, implementation stages and industrial land, on NammaTN.": "தமிழ்நாட்டின் தொழில்கள் மற்றும் முதலீடுகள் — மாவட்டப் பொருளாதாரம், ஆதாரத்துடன் கூடிய முதலீட்டுப் புரிந்துணர்வு ஒப்பந்தங்கள், செயலாக்க நிலைகள் மற்றும் தொழில் நிலங்கள், நம்ம TN-இல்.",
	"Government workforce": "அரசு பணியாளர்கள்",
	"Tamil Nadu government workforce — All India Services cadre, state establishment and key-post eligibility by department, on NammaTN.":                                                    "தமிழ்நாடு அரசுப் பணியாளர்கள் — அகில இந்தியப் பணிகள் தொகுப்பு, மாநிலப் பணியிடங்கள் மற்றும் துறை வாரியாக முக்கியப் பதவிகளுக்கான தகுதி, நம்ம TN-இல்.",
	"Every official document behind Tamil Nadu’s budget figures on NammaTN — Finance Department publications, CAG accounts and audit reports, Policy Notes — and the data as CSV downloads.": "நம்ம TN-இல் உள்ள தமிழ்நாடு பட்ஜெட் எண்ணிக்கைகளின் அதிகாரப்பூர்வ ஆவணங்கள் அனைத்தும் — நிதித்துறை வெளியீடுகள், CAG கணக்குகள் மற்றும் தணிக்கை அறிக்கைகள், கொள்கை விளக்கக் குறிப்புகள் — தரவுகளின் CSV பதிவிறக்கங்களுடன்.",
	"Tamil Nadu budget: overview":                      "தமிழ்நாடு பட்ஜெட்: மேலோட்டம்",
	"Tamil Nadu budget: receipts & spending":           "தமிழ்நாடு பட்ஜெட்: வருவாய் & செலவு",
	"Tamil Nadu budget: deficit, debt & fiscal health": "தமிழ்நாடு பட்ஜெட்: பற்றாக்குறை, கடன் & நிதி ஆரோக்கியம்",
	"Tamil Nadu budget by department":                  "தமிழ்நாடு பட்ஜெட்: துறை வாரியாக",
	"Tamil Nadu budget: RBE versus IBE":                "தமிழ்நாடு பட்ஜெட்: RBE மற்றும் IBE ஒப்பீடு",
	"Tamil Nadu budget: list of works":                 "தமிழ்நாடு பட்ஜெட்: பணிகளின் பட்டியல்",
	"Tamil Nadu budget by district":                    "தமிழ்நாடு பட்ஜெட்: மாவட்ட வாரியாக",
	"Tamil Nadu budget: sources & downloads":           "தமிழ்நாடு பட்ஜெட்: ஆதாரங்கள் & பதிவிறக்கங்கள்",
	"The Tamil Nadu state budget at a glance — receipts, spending, deficits and debt from official budget documents, on NammaTN.":                         "தமிழ்நாடு மாநில பட்ஜெட் ஒரு பார்வையில் — அதிகாரப்பூர்வ பட்ஜெட் ஆவணங்களிலிருந்து வருவாய், செலவு, பற்றாக்குறை மற்றும் கடன், நம்ம TN-இல்.",
	"Where Tamil Nadu’s money comes from and where it goes — receipts and spending from the state budget, on NammaTN.":                                    "தமிழ்நாட்டின் வருவாய் எங்கிருந்து வருகிறது, எங்கே செலவாகிறது — மாநில பட்ஜெட்டிலிருந்து வருவாய் மற்றும் செலவு, நம்ம TN-இல்.",
	"Tamil Nadu’s fiscal health — deficits, debt and key fiscal indicators from official budget documents, on NammaTN.":                                   "தமிழ்நாட்டின் நிதி ஆரோக்கியம் — அதிகாரப்பூர்வ பட்ஜெட் ஆவணங்களிலிருந்து பற்றாக்குறை, கடன் மற்றும் முக்கிய நிதிக் குறியீடுகள், நம்ம TN-இல்.",
	"Tamil Nadu budget allocations by department and demand for grants, from official budget documents, on NammaTN.":                                      "துறை வாரியான தமிழ்நாடு பட்ஜெட் ஒதுக்கீடுகள் மற்றும் மானியக் கோரிக்கைகள் — அதிகாரப்பூர்வ பட்ஜெட் ஆவணங்களிலிருந்து, நம்ம TN-இல்.",
	"Revised budget estimates (RBE) compared with interim budget estimates (IBE) for Tamil Nadu, with the official demand books behind them, on NammaTN.": "தமிழ்நாட்டின் திருத்திய பட்ஜெட் மதிப்பீடுகள் (RBE) மற்றும் இடைக்கால பட்ஜெட் மதிப்பீடுகள் (IBE) ஒப்பீடு — அவற்றுக்கான அதிகாரப்பூர்வ மானியக் கோரிக்கை நூல்களுடன், நம்ம TN-இல்.",
	"Works listed in Tamil Nadu’s budget works books, with their source-backed locations, on NammaTN.":                                                    "தமிழ்நாடு பட்ஜெட் பணி நூல்களில் இடம்பெற்ற பணிகள் — ஆதாரத்துடன் கூடிய இருப்பிடங்களுடன், நம்ம TN-இல்.",
	"The Tamil Nadu budget for your district — key figures and the budget announcements for each district, on NammaTN.":                                   "உங்கள் மாவட்டத்துக்கான தமிழ்நாடு பட்ஜெட் — ஒவ்வொரு மாவட்டத்துக்குமான முக்கிய எண்ணிக்கைகள் மற்றும் பட்ஜெட் அறிவிப்புகள், நம்ம TN-இல்.",
	"NammaTN Makkal Arangam": "நம்ம TN மக்கள் அரங்கம்",
	"NammaTN Makkal Arangam — start or sign a public petition for Tamil Nadu and see replies recorded from departments. Independent: not the Government’s portal.": "நம்ம TN மக்கள் அரங்கம் — தமிழ்நாட்டுக்கான பொது மனுவைத் தொடங்குங்கள் அல்லது கையெழுத்திடுங்கள், துறைகளிடமிருந்து பதிவான பதில்களைப் பாருங்கள். சுயாதீனத் தளம்: அரசின் இணையதளம் அல்ல.",
	"Share feedback":    "கருத்தைப் பகிரவும்",
	"Sign in":           "உள்நுழை",
	"Staff login":       "பணியாளர் உள்நுழைவு",
	"Design system":     "வடிவமைப்பு அமைப்பு",
	"Start a petition":  "மனுவைத் தொடங்கு",
	"Demand for grants": "மானியக் கோரிக்கை",
	"{hospital}, {district} — address & patient issues": "{hospital}, {district} — முகவரி & நோயாளர் புகார்கள்",
	"{hospital} — address & patient issues":             "{hospital} — முகவரி & நோயாளர் புகார்கள்",
	"{name} — department profile":                       "{name} — துறை விவரம்",
	// Districts, ministers and police offices (search-demand titles)
	"{name} district — Collector, police, MLAs & taluks": "{name} மாவட்டம் — ஆட்சியர், காவல்துறை, எம்எல்ஏக்கள் & வட்டங்கள்",
	"{name} district, Tamil Nadu: who is the District Collector, the police leadership, the MLAs and MPs, its taluks, and the civic issues citizens report.": "{name} மாவட்டம், தமிழ்நாடு: மாவட்ட ஆட்சியர், காவல்துறைத் தலைமை, எம்எல்ஏக்கள் மற்றும் எம்பிக்கள், வட்டங்கள், மக்கள் புகாரளிக்கும் குடிமைப் பிரச்சினைகள்.",
	"{name} — {ministry}": "{name} — {ministry}",
	// Mudhalvarin Mugavari (CM Helpline)
	"Mudhalvarin Mugavari (CM Helpline 1100) — how to petition": "முதல்வரின் முகவரி (முதல்வர் உதவி மையம் 1100) — மனு அளிப்பது எப்படி",
	"How to petition Mudhalvarin Mugavari, the Chief Minister’s grievance cell: file on the official CM Helpline portal, call 1100 and track your grievance ID.": "முதல்வரின் குறைதீர் பிரிவான முதல்வரின் முகவரிக்கு மனு அளிப்பது எப்படி: அதிகாரப்பூர்வ முதல்வர் உதவி மைய இணையதளத்தில் பதிவு செய்யுங்கள், 1100-ஐ அழையுங்கள், குறை எண் மூலம் நிலையை அறியுங்கள்.",
}

// seoI18n is the server-side I18nService: t / tf / pick for one language.
type seoI18n struct{ ta bool }

func (l seoI18n) t(key string) string {
	if l.ta {
		if v, ok := seoTA[key]; ok {
			return v
		}
	}
	return key
}

var seoPlaceholder = regexp.MustCompile(`\{(\w+)\}`)

func (l seoI18n) tf(key string, params map[string]string) string {
	return seoFill(l.t(key), params)
}

func seoFill(text string, params map[string]string) string {
	return seoPlaceholder.ReplaceAllStringFunc(text, func(m string) string {
		if v, ok := params[m[1:len(m)-1]]; ok {
			return v
		}
		return m
	})
}

func (l seoI18n) pick(en, local string) string {
	if l.ta && local != "" {
		return local
	}
	return en
}

// seoTitleCase mirrors page-meta.ts titleCase: "COIMBATORE CITY" → "Coimbatore
// City"; text with any lower-case ASCII letter is left alone.
func seoTitleCase(s string) string {
	v := strings.TrimSpace(s)
	if v == "" || strings.ContainsAny(v, "abcdefghijklmnopqrstuvwxyz") {
		return v
	}
	lower := []rune(strings.ToLower(v))
	for i, r := range lower {
		if r >= 'a' && r <= 'z' && (i == 0 || strings.ContainsRune(" \t\n\r\f\v-(/.", lower[i-1])) {
			lower[i] = r - 'a' + 'A'
		}
	}
	// Minor words stay lower-case mid-title ("Inspector General of Police").
	words := strings.Split(string(lower), " ")
	for i := 1; i < len(words)-1; i++ {
		switch words[i] {
		case "Of", "And", "The", "For", "In", "At", "On", "To":
			words[i] = strings.ToLower(words[i])
		}
	}
	return strings.Join(words, " ")
}

var seoSpaces = regexp.MustCompile(`\s+`)

// seoClip mirrors page-meta.ts clip: keep snippets inside ~160 characters,
// cutting at a word boundary.
func seoClip(s string, max int) string {
	v := strings.TrimSpace(seoSpaces.ReplaceAllString(s, " "))
	r := []rune(v)
	if len(r) <= max {
		return v
	}
	cut := r[:max-1]
	end := max - 20
	for i := len(cut) - 1; i >= 0; i-- {
		if cut[i] == ' ' {
			if i > end {
				end = i
			}
			break
		}
	}
	if end > len(cut) {
		end = len(cut)
	}
	return strings.TrimRightFunc(string(cut[:end]), func(c rune) bool {
		return unicode.IsSpace(c) || strings.ContainsRune(",;:—-", c)
	}) + "…"
}

// seoPlaces joins place parts, title-cased, dropping case-insensitive repeats.
func seoPlaces(parts ...string) string {
	var out []string
	for _, p := range parts {
		v := seoTitleCase(p)
		if v == "" {
			continue
		}
		dup := false
		for _, o := range out {
			if strings.EqualFold(o, v) {
				dup = true
				break
			}
		}
		if !dup {
			out = append(out, v)
		}
	}
	return strings.Join(out, ", ")
}

var seoHospitalKind = map[string]string{
	"Medical College": "Government medical college hospital",
	"District":        "Government district headquarters hospital",
	"Taluk":           "Government taluk hospital",
	"CHC":             "Government community health centre",
	"PHC":             "Government primary health centre",
	"ESI":             "ESI hospital",
	"AYUSH":           "Government AYUSH hospital",
}

func seoHospitalPage(h *store.SEOHospital, l seoI18n) seoPage {
	name := seoTitleCase(h.Name)
	district := seoTitleCase(h.DistrictName)
	// Promise "beds & facilities" only when the record has them; many PHC rows
	// carry just a name and an address.
	withDistrict, plain := "{hospital}, {district} — address & patient issues", "{hospital} — address & patient issues"
	if h.BedsTotal > 0 || len(h.Specialties) > 0 {
		withDistrict, plain = "{hospital}, {district} — departments, beds & facilities", "{hospital} — departments, beds & facilities"
	}
	var title string
	if district != "" && !strings.Contains(strings.ToLower(name), strings.ToLower(district)) {
		title = l.tf(withDistrict, map[string]string{"hospital": name, "district": district})
	} else {
		title = l.tf(plain, map[string]string{"hospital": name})
	}
	var facts []string
	if h.BedsTotal > 0 {
		facts = append(facts, l.tf("{n} beds", map[string]string{"n": strconv.Itoa(h.BedsTotal)}))
	}
	if h.IsEmergency || h.Is24h {
		facts = append(facts, l.t("24-hour emergency"))
	}
	if len(h.Specialties) > 0 {
		sp := h.Specialties
		if len(sp) > 3 {
			sp = sp[:3]
		}
		facts = append(facts, strings.Join(sp, ", "))
	}
	kind, ok := seoHospitalKind[h.HospitalType]
	if !ok {
		kind = "Government hospital"
	}
	where := ""
	if p := seoPlaces(h.TalukName, district); p != "" {
		where = l.tf(" in {place}", map[string]string{"place": p})
	}
	factStr := ""
	if len(facts) > 0 {
		factStr = " — " + strings.Join(facts, "; ")
	}
	desc := l.tf("{kind}{where}{facts}. Departments, facilities and patient issues on NammaTN.", map[string]string{
		"kind": l.t(kind), "where": where, "facts": factStr,
	})
	return seoPage{Title: title, Description: seoClip(desc, 158), Path: "/hospitals/" + strconv.Itoa(h.ID), Type: "article", Body: seoHospitalBody(h, l)}
}

// seoPoliceOfficePage mirrors page-meta.ts policeOfficeMeta.
func seoPoliceOfficePage(u *store.SEOPoliceOffice, l seoI18n) seoPage {
	place := seoTitleCase(u.Name)
	var title string
	switch u.UnitType {
	case "District":
		title = l.tf("{place} district police officers list — SP, DSPs & contacts", map[string]string{"place": place})
	case "City":
		title = l.tf("{place} police officers list — DCPs, ACPs & contacts", map[string]string{"place": place})
	default:
		unit := u.DisplayName
		if unit == "" {
			unit = place
		}
		title = l.tf("{unit} officers list & contacts", map[string]string{"unit": unit})
	}
	head := ""
	if u.HeadName != "" || u.HeadDesignation != "" {
		head = strings.TrimSpace(seoTitleCase(u.HeadDesignation) + " " + u.HeadName)
	}
	stations := ""
	if u.StationCount > 0 {
		stations = l.tf(" and {n} police stations", map[string]string{"n": strconv.Itoa(u.StationCount)})
	}
	params := map[string]string{"place": place, "n": strconv.Itoa(u.OfficerCount), "head": head, "stations": stations}
	var desc string
	if head != "" {
		desc = l.tf("{place} police: {n} officers led by {head}{stations}, with designations and office contacts. Independent public record on NammaTN.", params)
	} else {
		desc = l.tf("{place} police: {n} officers{stations}, with designations and office contacts. Independent public record on NammaTN.", params)
	}
	return seoPage{Title: title, Description: seoClip(desc, 158), Path: "/police/offices/" + strconv.Itoa(u.ID), Type: "article"}
}

var seoStationKind = map[string]string{
	"all_women": "All Women Police Station",
	"traffic":   "Traffic Police Station",
	"cyber":     "Cyber Crime Police Station",
	"railway":   "Railway Police Station",
	"coastal":   "Coastal Police Station",
	"outpost":   "Police Outpost",
}

func seoStationPage(s *store.SEOStation, l seoI18n) seoPage {
	name := seoTitleCase(s.Name)
	kindKey, ok := seoStationKind[s.StationType]
	if !ok {
		kindKey = "Police Station"
	}
	kind := l.t(kindKey)
	district := seoTitleCase(s.DistrictName)
	lname := strings.ToLower(name)
	label := name
	if !strings.Contains(lname, "police") && !strings.Contains(lname, "station") {
		label = name + " " + kind
	}
	title := label
	if district != "" {
		// Officers are promised only when the page names some.
		tail := "{station}, {district} — location & map"
		if s.HasOfficers() {
			tail = "{station}, {district} — location & officers"
		}
		title = l.tf(tail, map[string]string{"station": label, "district": district})
	}
	where := ""
	if p := seoPlaces(s.TalukName, district); p != "" {
		where = " (" + p + ")"
	}
	what := "{station}{where}: location on the map and civic issues reported there. Independent public record on NammaTN."
	if s.HasOfficers() {
		what = "{station}{where}: location, police officers in charge and civic issues reported there. Independent public record on NammaTN."
	}
	desc := l.tf(what, map[string]string{
		"station": label, "where": where,
	})
	return seoPage{Title: title, Description: seoClip(desc, 158), Path: "/police/stations/" + strconv.Itoa(s.ID), Type: "article"}
}

func seoAssemblyPage(a *store.PublicAssemblyRow, l seoI18n) seoPage {
	title := l.tf("{name} assembly constituency (No. {n}) — MLA & civic issues", map[string]string{"name": a.Name, "n": strconv.Itoa(a.ACNumber)})
	district := ""
	if a.District != "" {
		district = l.tf(", {district} district", map[string]string{"district": a.District})
	}
	params := map[string]string{
		"name":     a.Name,
		"district": district,
		"mla":      seoTitleCase(a.MLAName),
		"total":    strconv.Itoa(a.PublicIssues.Total),
		"open":     strconv.Itoa(a.PublicIssues.Open),
	}
	var desc string
	if a.MLAName != "" {
		desc = l.tf("{name}{district}: MLA {mla}, and {total} citizen-reported civic issues ({open} open) — independently tracked on NammaTN.", params)
	} else {
		desc = l.tf("{name}{district}: {total} citizen-reported civic issues ({open} open) — independently tracked on NammaTN.", params)
	}
	return seoPage{Title: title, Description: seoClip(desc, 158), Path: "/assemblies/" + a.Slug, Type: "article"}
}

func seoMinisterPage(m *store.PublicMinisterRow, l seoI18n) seoPage {
	ministry := m.Ministry
	if ministry == "" {
		ministry = m.Position
	}
	// Searchers ask which department a minister holds: the title answers with
	// the portfolio (long multi-subject ones clipped). Mirrors ministerMeta.
	title := seoClip(l.tf("{name} — portfolio & public record", map[string]string{"name": m.Name}), 62)
	if m.Position != "" {
		title = seoClip(l.tf("{name} — {ministry}", map[string]string{"name": m.Name, "ministry": m.Position}), 66)
	}
	var depts []string
	for i, d := range m.Departments {
		if i == 3 {
			break
		}
		if d.ShortName != "" {
			depts = append(depts, d.ShortName)
		} else {
			depts = append(depts, d.Name)
		}
	}
	deptStr := strings.Join(depts, ", ")
	if deptStr == "" {
		deptStr = "—"
	}
	seat := ""
	if m.Constituency != "" {
		seat = l.tf(", MLA for {seat}", map[string]string{"seat": m.Constituency})
	}
	position := m.Position
	if position == "" {
		position = ministry
	}
	desc := l.tf("{name}{seat}: {position}. Departments: {depts}. Citizen issues in their portfolio, tracked publicly on NammaTN.", map[string]string{
		"name": m.Name, "seat": seat, "position": position, "depts": deptStr,
	})
	return seoPage{Title: title, Description: seoClip(desc, 158), Path: "/government/ministers/" + m.Slug, Type: "article"}
}

var seoTamilScript = regexp.MustCompile(`[\x{0B80}-\x{0BFF}]`)

// seoDistrictName is the district in the page's language. Some districts'
// name_local holds the English name in capitals; only use it when it really is
// Tamil script (as district-detail.component does).
func seoDistrictName(d *store.SEODistrict, l seoI18n) string {
	local := ""
	if seoTamilScript.MatchString(d.NameLocal) {
		local = d.NameLocal
	}
	return l.pick(d.Name, local)
}

const seoMapPath = "/tamil-nadu/map"

// seoDistrictMapPage words /tamil-nadu/map?district=… for the open district;
// mirrors page-meta.ts districtMapMeta.
func seoDistrictMapPage(p *seoPage, d *store.SEODistrict, l seoI18n) {
	params := map[string]string{"name": seoDistrictName(d, l)}
	p.Title = l.tf("{name} district map: taluks & villages", params)
	p.Description = seoClip(l.tf("Map of {name} district: its revenue divisions, taluks and villages, with the offices of the Collector, RDO, Tahsildar and VAO, on NammaTN.", params), 158)
}

func seoDistrictPage(d *store.SEODistrict, l seoI18n) seoPage {
	name := seoDistrictName(d, l)
	// The page holds the Collector, police leadership, MLAs/MPs and taluks:
	// say so (the bare "<name> district" title drew almost no clicks).
	return seoPage{
		Title:       l.tf("{name} district — Collector, police, MLAs & taluks", map[string]string{"name": name}),
		Description: seoClip(l.tf("{name} district, Tamil Nadu: who is the District Collector, the police leadership, the MLAs and MPs, its taluks, and the civic issues citizens report.", map[string]string{"name": name}), 158),
		Path:        "/districts/" + d.Slug,
		Type:        "article",
	}
}

// seoCMHelplineSlug is the Chief Minister's grievance cell; mirrors
// page-meta.ts cmHelplineMeta (searchers want how to petition, not the name).
const seoCMHelplineSlug = "mudhalvarin-mugavari"

func seoDepartmentPage(d *store.SEODepartment, l seoI18n) seoPage {
	if d.Slug == seoCMHelplineSlug {
		return seoPage{
			Title:       l.t("Mudhalvarin Mugavari (CM Helpline 1100) — how to petition"),
			Description: seoClip(l.t("How to petition Mudhalvarin Mugavari, the Chief Minister’s grievance cell: file on the official CM Helpline portal, call 1100 and track your grievance ID."), 158),
			Path:        "/departments/" + d.Slug,
			Type:        "article",
		}
	}
	desc := ""
	if !l.ta {
		desc = strings.TrimSpace(d.Description)
	}
	if desc == "" {
		desc = l.tf("{name}, Government of Tamil Nadu on NammaTN — leadership, promises, delivery and related citizen issues.", map[string]string{"name": d.Name})
	}
	// Department names are English-only data: give the Tamil page a Tamil title
	// of its own instead of a copy of the English one.
	title := d.Name
	if l.ta {
		title = l.tf("{name} — department profile", map[string]string{"name": d.Name})
	}
	return seoPage{Title: title, Description: desc, Path: "/departments/" + d.Slug, Type: "article"}
}

// seoPlaceholderNames mirrors page-meta.ts PLACEHOLDER_NAMES: generic tokens
// some source layers use instead of a real name. Keys are upper-cased with
// everything but letters and digits stripped ("N/A" → "NA").
var seoPlaceholderNames = map[string]bool{
	"NA": true, "NONE": true, "NIL": true, "NULL": true, "UNNAMED": true, "UNKNOWN": true, "NONAME": true, "NAME": true,
	"TANK": true, "ERI": true, "KULAM": true, "POND": true, "LAKE": true, "RESERVOIR": true, "WATERBODY": true,
	"SUBSTATION": true, "SS": true, "QUARRY": true, "LEASE": true,
}

// seoPlaceholderName mirrors page-meta.ts isPlaceholderName: a record named
// only a placeholder (or nothing with a letter in it) is too thin to index —
// noindex on the page and in the head, and left out of the sitemap.
func seoPlaceholderName(name string) bool {
	hasLetter := false
	var key strings.Builder
	for _, r := range strings.ToUpper(strings.TrimSpace(name)) {
		if unicode.IsLetter(r) {
			hasLetter = true
		}
		if unicode.IsLetter(r) || unicode.IsNumber(r) {
			key.WriteRune(r)
		}
	}
	return !hasLetter || seoPlaceholderNames[key.String()]
}

// seoRound mirrors Math.round for the non-negative figures used in snippets.
func seoRound(v float64) int { return int(math.Round(v)) }

// seoWaterAssetPage mirrors page-meta.ts waterAssetMeta. Like the asset page,
// it is noindex without a public citizen report (or with a placeholder name).
func seoWaterAssetPage(w *store.SEOWaterAsset, l seoI18n) seoPage {
	enName := seoTitleCase(w.Name)
	name := l.pick(enName, w.NameLocal)
	district := seoTitleCase(w.DistrictName)
	kindKey := "Tank"
	if w.AssetType == "reservoir" {
		kindKey = "Reservoir"
	}
	kind := l.t(kindKey)
	var title string
	if district != "" && !strings.Contains(strings.ToLower(enName), strings.ToLower(district)) {
		title = l.tf("{name}, {district} — {kind} profile & citizen issues", map[string]string{"name": name, "district": district, "kind": kind})
	} else {
		title = l.tf("{name} — {kind} profile & citizen issues", map[string]string{"name": name, "kind": kind})
	}
	var facts []string
	if w.BasinName != "" {
		facts = append(facts, l.tf("{name} basin", map[string]string{"name": seoTitleCase(w.BasinName)}))
	}
	if n := seoRound(w.CapacityMcft); n > 0 {
		facts = append(facts, l.tf("{n} mcft capacity", map[string]string{"n": strconv.Itoa(n)}))
	}
	if n := seoRound(w.AreaHa); n > 0 {
		facts = append(facts, l.tf("{n} ha", map[string]string{"n": strconv.Itoa(n)}))
	}
	desc := l.tf("{kind}{where}{facts}. Location, custodian and citizen-reported issues, including encroachment, on NammaTN.", map[string]string{
		"kind": kind, "where": seoWhere(l, w.TalukName, district), "facts": seoFacts(facts),
	})
	return seoPage{Title: title, Description: seoClip(desc, 158), Path: "/water-resources/" + strconv.Itoa(w.ID), Type: "article",
		NoIndex: seoPlaceholderName(w.Name) || !w.HasPublicIssues}
}

var seoMineralKind = map[string]string{"quarry": "Quarry", "lease": "Lease"}

var seoMineralLabel = map[string]string{
	"river_sand": "River sand", "rough_stone": "Rough stone", "gravel": "Gravel", "limestone": "Limestone", "granite": "Granite",
}

// seoMineralAssetPage mirrors page-meta.ts mineralAssetMeta.
func seoMineralAssetPage(a *store.SEOMineralAsset, l seoI18n) seoPage {
	enName := seoTitleCase(a.Name)
	name := l.pick(enName, a.NameLocal)
	district := seoTitleCase(a.DistrictName)
	var title string
	if district != "" && !strings.Contains(strings.ToLower(enName), strings.ToLower(district)) {
		title = l.tf("{name}, {district} — mining register record & complaints", map[string]string{"name": name, "district": district})
	} else {
		title = l.tf("{name} — mining register record & complaints", map[string]string{"name": name})
	}
	kind, ok := seoMineralKind[a.Kind]
	if !ok {
		kind = "DMF work"
	}
	mineral := ""
	if m, ok := seoMineralLabel[a.Mineral]; ok {
		mineral = " (" + l.t(m) + ")"
	}
	desc := l.tf("{kind}{mineral}{where} in the public mining register: validity dates, record freshness and confidential citizen complaints on NammaTN.", map[string]string{
		"kind": l.t(kind), "mineral": mineral, "where": seoWhere(l, a.TalukName, district),
	})
	return seoPage{Title: title, Description: seoClip(desc, 158), Path: "/natural-resources/assets/" + strconv.Itoa(a.ID), Type: "article",
		NoIndex: seoPlaceholderName(a.Name)}
}

var (
	seoKV           = regexp.MustCompile(`(\d)\s*(?i:kv)\b`)
	seoSS           = regexp.MustCompile(`\bSs\b`)
	seoHasSubstKind = regexp.MustCompile(`(?i)\b(ss|sub[- ]?station)\b`)
)

// seoSubstationName mirrors page-meta.ts substationName:
// "110/11KV V.K.PATTY SS" → "110/11 kV V.K.Patty SS".
func seoSubstationName(s string) string {
	return seoSS.ReplaceAllString(seoKV.ReplaceAllString(seoTitleCase(s), "${1} kV"), "SS")
}

// seoSubstationPage mirrors page-meta.ts substationMeta.
func seoSubstationPage(s *store.SEOSubstation, l seoI18n) seoPage {
	raw := seoSubstationName(s.Name)
	label := raw
	if !seoHasSubstKind.MatchString(raw) {
		label = raw + " " + l.t("Substation")
	}
	label = l.pick(label, s.NameLocal)
	district := seoTitleCase(s.DistrictName)
	var title string
	if district != "" {
		title = l.tf("{substation}, {district} — power cut number & details", map[string]string{"substation": label, "district": district})
	} else {
		title = l.tf("{substation} — power cut number & details", map[string]string{"substation": label})
	}
	var facts []string
	if s.Utility != "" {
		facts = append(facts, s.Utility)
	}
	if n := seoRound(s.CapacityMVA); n > 0 {
		facts = append(facts, l.tf("{n} MVA capacity", map[string]string{"n": strconv.Itoa(n)}))
	}
	kind := l.t("Substation")
	if s.VoltageKV > 0 {
		kind = l.tf("{kv} kV substation", map[string]string{"kv": strconv.Itoa(s.VoltageKV)})
	}
	desc := l.tf("{kind}{where}{facts}. Complaint number for a power cut, planned cuts and reported power problems.", map[string]string{
		"kind": kind, "where": seoWhere(l, s.TalukName, district), "facts": seoFacts(facts),
	})
	return seoPage{Title: title, Description: seoClip(desc, 158), Path: "/energy/substations/" + strconv.Itoa(s.ID), Type: "article",
		NoIndex: seoPlaceholderName(s.Name)}
}

// seoDepartmentDashboardPage mirrors page-meta.ts departmentDashboardMeta.
func seoDepartmentDashboardPage(d *store.SEODepartment, l seoI18n) seoPage {
	return seoPage{
		Title:       l.tf("{name} — public issue record", map[string]string{"name": d.Name}),
		Description: seoClip(l.tf("Citizen-reported civic issues classified to {name}: twelve-month trend, issue categories and districts. Independent public record on NammaTN.", map[string]string{"name": d.Name}), 158),
		Path:        "/departments/" + d.Slug + "/dashboard",
		Type:        "article",
	}
}

// seoDepartmentBudgetPage mirrors page-meta.ts departmentBudgetMeta.
func seoDepartmentBudgetPage(d *store.SEODepartment, l seoI18n) seoPage {
	return seoPage{
		Title:       l.tf("{name} — budget and spending", map[string]string{"name": d.Name}),
		Description: seoClip(l.tf("{name}: 2026-27 budget by demand and office, four budget stages, budget announcements, schemes, Policy Note and CAG audit reports, from official documents. On NammaTN.", map[string]string{"name": d.Name}), 158),
		Path:        "/departments/" + d.Slug + "/budget",
		Type:        "article",
	}
}

func seoWhere(l seoI18n, parts ...string) string {
	if p := seoPlaces(parts...); p != "" {
		return l.tf(" in {place}", map[string]string{"place": p})
	}
	return ""
}

func seoFacts(facts []string) string {
	if len(facts) == 0 {
		return ""
	}
	return " — " + strings.Join(facts, "; ")
}

// seoIssueTitle mirrors issueMetaTitle (page-meta.ts). Many reports keep the
// category as their title ("Garbage & Sanitation"), so the place and the
// report number make each issue's title its own.
func seoIssueTitle(title, where string, id int) string {
	t := strings.TrimSpace(title)
	if t == "" {
		t = "Issue"
	}
	if where != "" {
		t += " in " + where
	}
	return t + " (#" + strconv.Itoa(id) + ")"
}

// seoHub is one list/landing page: its English title and description keys
// (seoTA translates them), and whether the client pins its canonical to the
// bare path (meta.set with a url) or keeps the filter params.
type seoHub struct {
	title, desc string
	fixed       bool
}

// seoHubs are the list and landing pages: static wording copied from each
// component's meta.set call, or — where the component sets none — the route's
// title and its `data.description` (MetaService applies it), exactly what the
// client renders. The prerendered pages are here for their Tamil URLs, which
// nginx serves from the client-render shell (the prerender is English).
var seoHubs = map[string]seoHub{
	// Prerendered (English) — listed for /x?lang=ta.
	"/welcome":    {"Report civic issues · Track your government", "NammaTN is an independent civic platform for Tamil Nadu — publish and track citizen reports, verify fixes with the community, and explore public records district by district.", true},
	"/issues":     {"Citizen issues", "Browse and track citizen-reported civic issues across Tamil Nadu on NammaTN — independently published, community-verified and classified for public reference.", true},
	"/about":      {"About", "NammaTN is an independent, self-funded civic platform for Tamil Nadu, built and maintained solely by Santhosh Balaji S. Not a government website and not aligned with any political party.", true},
	"/open-data":  {"Open Data", "Download NammaTN’s open civic and budget dataset for Tamil Nadu — citizen issues, 2026–27 RBE demands, announcements, works and fiscal transparency data.", true},
	"/privacy":    {"Privacy", "", false},
	"/terms":      {"Terms", "", false},
	"/disclaimer": {"Disclaimer", "", false},

	"/hospitals": {
		"Government hospitals in Tamil Nadu — directory, beds & departments",
		"Find government hospitals across Tamil Nadu — medical colleges, district and taluk hospitals, CHCs and PHCs — with departments, beds and facilities. Independent directory on NammaTN.",
		false,
	},
	"/police/structure": {
		"How Tamil Nadu Police is organised",
		"Zones, ranges, police districts, commissionerates, wings and sanctioned strength of Tamil Nadu Police, from the Home Department’s Police Policy Note 2026-27.",
		true,
	},
	"/police/stations": {
		"Police stations in Tamil Nadu — find your nearest station",
		"Find any police station in Tamil Nadu by name, district or your location — addresses, jurisdiction and officers in charge. Independent public directory on NammaTN.",
		false,
	},
	"/heritage": {
		"Heritage of Tamil Nadu",
		"Explore Tamil Nadu’s monuments, temples, forts, archaeological sites and natural landmarks on a live map — filtered by historical era, from the Sangam age to today.",
		false,
	},
	"/visit": {
		seoVisitTitle,
		seoVisitDescription,
		false,
	},
	seoWardHubPath: {
		seoWardHubTitle,
		seoWardHubDescription,
		false,
	},
	seoExamHubPath: {
		seoExamHubTitle,
		seoExamHubDescription,
		false,
	},
	seoBenefitHubPath: {
		seoBenefitHubTitle,
		seoBenefitHubDescription,
		false,
	},
	seoJobHubPath: {
		seoJobHubTitle,
		seoJobHubDescription,
		false,
	},
	seoDamHubPath: {
		seoDamHubTitle,
		seoDamHubDescription,
		false,
	},
	seoAreaPath: {
		seoAreaTitle,
		seoAreaDescription,
		true,
	},
	seoToursPath: {
		seoToursTitle,
		seoToursDescription,
		true,
	},
	"/heritage/timeline": {
		"Tamil Nadu through time",
		"Two thousand years in one scroll — the Sangam age, Pallavas, Cholas, Pandyas, Nayaks, the colonial centuries and modern Tamil Nadu, each linked to the monuments it left behind.",
		false,
	},

	// Route title + route data.description (app.routes.ts).
	"/explore":                {"Explore", "Every NammaTN civic module in one place — government, districts, hospitals, police, water bodies, the state budget and more, across Tamil Nadu.", false},
	"/assemblies":             {"Assembly constituencies", "All 234 assembly constituencies of Tamil Nadu — the MLA and citizen-reported civic issues for each seat, independently tracked on NammaTN.", false},
	"/government/departments": {"Departments", "Departments of the Government of Tamil Nadu — leadership, commitments, delivery and related citizen issues, on NammaTN.", false},
	"/government/ministers":   {"Ministers public records", "Public records of Tamil Nadu ministers — portfolios, departments and the citizen issues in each portfolio, on NammaTN.", false},
	"/government/officers":    {"IAS · IPS · IFS officers", "IAS, IPS and IFS officers serving in Tamil Nadu — postings and departments from official sources, on NammaTN.", false},
	"/government/police":      {"Police", "Tamil Nadu Police on NammaTN — how the force is organised, police stations, district police offices and officers.", false},
	"/announcements":          {"Commitments & delivery", "Government of Tamil Nadu commitments, budget announcements and schemes, each with source-linked evidence of delivery. Independent public record on NammaTN.", false},
	"/announcements/map":      {"District delivery map", "District-by-district map of Tamil Nadu government commitments and budget announcements and how far each has been delivered, on NammaTN.", false},
	"/tamil-nadu/districts":   {"Districts", "Every district of Tamil Nadu — elected representatives, departments, offices and citizen issues, district by district, on NammaTN.", false},
	"/tamil-nadu/map":         {"Tamil Nadu district map: taluks & villages", "Map of Tamil Nadu’s 38 districts with their revenue divisions, taluks and villages, and the offices of the Collector, RDO, Tahsildar and VAO, on NammaTN.", false},
	"/report":                 {"Report an issue", "Report a civic issue anywhere in Tamil Nadu — potholes, garbage, water supply, streetlights and more — with a photo and location, and track it to a fix on NammaTN.", false},
	"/water-resources":        {"Water bodies & dams", "Reservoirs, dams and tanks of Tamil Nadu on a map — location, custodian and citizen-reported issues such as encroachment, on NammaTN.", false},
	"/roads":                  {"Roads & highways", "Roads and highways in Tamil Nadu — district road scorecards, highway divisions, minor ports and citizen-reported road issues, on NammaTN.", false},
	"/natural-resources":      {"Mines & minerals", "Report illegal mining in Tamil Nadu in confidence, and see public mining complaints by district, the department’s budget, schemes and officers, on NammaTN.", false},
	"/energy":                 {"Power & energy", "Tamil Nadu’s power sector in public view — grid indicators, generation mix, substations and citizen-reported power issues, on NammaTN.", false},
	"/industries":             {"Industries & Investment Observatory", "Industries and investment in Tamil Nadu — district economies, evidence-linked investment MoUs, implementation stages and industrial land, on NammaTN.", false},
	"/workforce":              {"Government workforce", "Tamil Nadu government workforce — All India Services cadre, state establishment and key-post eligibility by department, on NammaTN.", false},
	"/budget/overview":        {"Tamil Nadu budget: overview", "The Tamil Nadu state budget at a glance — receipts, spending, deficits and debt from official budget documents, on NammaTN.", false},
	"/budget/spending":        {"Tamil Nadu budget: receipts & spending", "Where Tamil Nadu’s money comes from and where it goes — receipts and spending from the state budget, on NammaTN.", false},
	"/budget/fiscal-health":   {"Tamil Nadu budget: deficit, debt & fiscal health", "Tamil Nadu’s fiscal health — deficits, debt and key fiscal indicators from official budget documents, on NammaTN.", false},
	"/budget/departments":     {"Tamil Nadu budget by department", "Tamil Nadu budget allocations by department and demand for grants, from official budget documents, on NammaTN.", false},
	"/budget/revisions":       {"Tamil Nadu budget: RBE versus IBE", "Revised budget estimates (RBE) compared with interim budget estimates (IBE) for Tamil Nadu, with the official demand books behind them, on NammaTN.", false},
	"/budget/works":           {"Tamil Nadu budget: list of works", "Works listed in Tamil Nadu’s budget works books, with their source-backed locations, on NammaTN.", false},
	"/budget/local":           {"Tamil Nadu budget by district", "The Tamil Nadu budget for your district — key figures and the budget announcements for each district, on NammaTN.", false},
	"/budget/sources":         {"Tamil Nadu budget: sources & downloads", "Every official document behind Tamil Nadu’s budget figures on NammaTN — Finance Department publications, CAG accounts and audit reports, Policy Notes — and the data as CSV downloads.", false},
	"/makkal-arangam":         {"NammaTN Makkal Arangam", "NammaTN Makkal Arangam — start or sign a public petition for Tamil Nadu and see replies recorded from departments. Independent: not the Government’s portal.", false},
	"/feedback":               {"Share feedback", "", false},
}

// seoNoIndexRoutes are public routes the client marks noindex (route data
// robots: 'noindex'): sign-in pages, forms and the design-system reference.
var seoNoIndexRoutes = map[string]string{
	"/login":         "Sign in",
	"/admin-login":   "Staff login",
	"/design-system": "Design system",
	// The petition start form (/makkal-arangam/new).
	"/makkal-arangam/new": "Start a petition",
	// The reader's own trip, kept on their device; a shared one is in ?p=.
	"/visit/plan": "My plan",
}

// seoCanonicalParams mirrors CANONICAL_PARAMS (meta.service.ts) after lang:
// query parameters that select different content and so stay in a hub's
// canonical URL, in this order.
var seoCanonicalParams = []string{"district", "districtId", "acId", "category", "type", "era"}

// seoCanonicalQuery mirrors canonicalPath's query (without lang): the kept
// params in CANONICAL_PARAMS order, encoded as URLSearchParams.toString does.
func seoCanonicalQuery(q url.Values) string {
	var parts []string
	for _, k := range seoCanonicalParams {
		if v := q.Get(k); v != "" {
			parts = append(parts, k+"="+seoFormEncode(v))
		}
	}
	return strings.Join(parts, "&")
}

// seoFormEncode is application/x-www-form-urlencoded as the URL standard
// (URLSearchParams) writes it: space → "+", and only *-._ and alphanumerics
// left bare. url.QueryEscape also keeps "~" and escapes "*".
func seoFormEncode(s string) string {
	e := url.QueryEscape(s)
	e = strings.ReplaceAll(e, "~", "%7E")
	return strings.ReplaceAll(e, "%2A", "*")
}

// renderSEOHead renders the head fragment: title, description, canonical,
// hreflang en/ta/x-default and the Open Graph / Twitter tags — the same tags
// (same selectors) MetaService maintains, so the client updates them in
// place. Everything is HTML-escaped.
func renderSEOHead(base string, p seoPage, ta bool) string {
	var b strings.Builder
	esc := html.EscapeString
	meta := func(attr, key, content string) {
		b.WriteString(`<meta ` + attr + `="` + key + `" content="` + esc(content) + `">`)
	}
	title := seoSiteName
	if p.Title != "" {
		title = p.Title + " · " + seoSiteName
	}
	desc := strings.TrimSpace(p.Description)
	if desc == "" {
		desc = seoDefaultDescription
	}
	b.WriteString("<title>" + esc(title) + "</title>")
	meta("name", "description", desc)
	if p.NoIndex {
		meta("name", "robots", "noindex, follow")
		return b.String()
	}
	en := base + seoEscapePath(p.Path)
	taURL := en + "?lang=ta"
	if p.Query != "" {
		// lang leads, as in canonicalPath (CANONICAL_PARAMS order).
		taURL += "&" + p.Query
		en += "?" + p.Query
	}
	canonical := en
	if ta {
		canonical = taURL
	}
	image := p.Image
	if image == "" {
		image = seoDefaultImage
	}
	if !strings.HasPrefix(image, "http://") && !strings.HasPrefix(image, "https://") {
		image = base + "/" + strings.TrimPrefix(image, "/")
	}
	typ := p.Type
	if typ == "" {
		typ = "website"
	}
	b.WriteString(`<link rel="canonical" href="` + esc(canonical) + `">`)
	b.WriteString(`<link rel="alternate" hreflang="en" href="` + esc(en) + `">`)
	b.WriteString(`<link rel="alternate" hreflang="ta" href="` + esc(taURL) + `">`)
	b.WriteString(`<link rel="alternate" hreflang="x-default" href="` + esc(en) + `">`)
	meta("property", "og:site_name", seoSiteName)
	meta("property", "og:title", title)
	meta("property", "og:description", desc)
	meta("property", "og:type", typ)
	meta("property", "og:image", image)
	meta("property", "og:url", canonical)
	meta("name", "twitter:card", "summary_large_image")
	meta("name", "twitter:title", title)
	meta("name", "twitter:description", desc)
	meta("name", "twitter:image", image)
	if p.JSONLD != nil {
		// json.Marshal escapes <, > and &, so citizen-written text can neither
		// close the script element nor start an SSI command. A data block, so
		// the CSP's script-src does not apply.
		if ld, err := json.Marshal(p.JSONLD); err == nil {
			b.WriteString(`<script type="application/ld+json" id="seo-ld">`)
			b.Write(ld)
			b.WriteString(`</script>`)
		}
	}
	return b.String()
}

// seoEscapePath percent-encodes each segment the way the browser and the
// sitemap (url.PathEscape) spell the URL.
func seoEscapePath(p string) string {
	segs := strings.Split(p, "/")
	for i, s := range segs {
		segs[i] = url.PathEscape(s)
	}
	return strings.Join(segs, "/")
}

// seoPoliceStructurePage describes /police/structure/{slug} from the embedded
// dataset (mirrors policeStructureNodeMeta in page-meta.ts).
func seoPoliceStructurePage(slug string, l seoI18n) *seoPage {
	st, err := policedata.Structure()
	if err != nil {
		return nil
	}
	var node *policedata.OrgNode
	parents := map[string]string{}
	for i, u := range st.Units {
		parents[u.Slug] = u.Name
		if u.Slug == slug {
			node = &st.Units[i]
		}
	}
	if node == nil {
		return seoNotFound()
	}
	if node.Parent == "" {
		return &seoPage{Title: l.t("How Tamil Nadu Police is organised"), Description: l.t(seoHubs["/police/structure"].desc), Path: "/police/structure", Type: "website"}
	}
	// 'Singappen' Special Task Force → Singappen Special Task Force, as people search it.
	params := map[string]string{"name": strings.ReplaceAll(node.Name, "'", ""), "abbr": node.Abbr, "parent": parents[node.Parent], "head": node.HeadTitle, "summary": node.Summary, "year": st.NoteYear}
	desc := l.tf("{name}, under {parent}. Chain of command, posts and police stations from the Police Policy Note {year}.", params)
	if node.HeadTitle != "" {
		desc = l.tf("{name}: headed by the {head}, under {parent}. Chain of command, posts and police stations from the Police Policy Note {year}.", params)
	}
	title := l.tf("{name} — Tamil Nadu Police structure", params)
	if seoWingKinds[node.Kind] {
		title = seoWingTitle(params, l)
		// The dataset's summaries are English only.
		if node.Summary != "" && !l.ta {
			desc = "{name}: {summary}"
			if node.HeadTitle != "" {
				desc = "{name}: headed by the {head}. {summary}"
			}
			desc = seoClip(l.tf(desc, params), 158)
		}
	}
	return &seoPage{Title: title, Description: desc, Path: "/police/structure/" + slug, Type: "article"}
}

// seoWingKinds are the units people look up by name or short name; the rest
// are places (zones, ranges, districts, cities).
var seoWingKinds = map[string]bool{"wing": true, "sub_wing": true, "unit": true, "battalion": true}

// seoWingTitle mirrors page-meta.ts wingTitle: "OCIU: Organised Crime
// Intelligence Unit, Tamil Nadu Police".
func seoWingTitle(p map[string]string, l seoI18n) string {
	own := strings.Contains(p["name"], "Tamil Nadu")
	switch {
	case p["abbr"] != "" && !strings.Contains(strings.ToLower(p["name"]), strings.ToLower(p["abbr"])):
		if own {
			return p["abbr"] + ": " + p["name"]
		}
		return l.tf("{abbr}: {name}, Tamil Nadu Police", p)
	case p["head"] != "" && p["summary"] != "":
		if own {
			return l.tf("{name}: role & who heads it", p)
		}
		return l.tf("{name}, Tamil Nadu Police: role & who heads it", p)
	case own:
		return p["name"]
	}
	return l.tf("{name}, Tamil Nadu Police", p)
}
