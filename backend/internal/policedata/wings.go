package policedata

// Wing is a specialised Tamil Nadu Police wing or a separate state directorate that
// a citizen issue can be routed to (and browse). This is curated reference data
// (not from the portal sync, which only carries the contact-directory orgs) so the
// app can route e.g. corruption → DVAC, women-safety → Singappenn Padai, cyber → CCW.
type Wing struct {
	Slug      string `json:"slug"`
	Name      string `json:"name"`
	NameLocal string `json:"nameLocal,omitempty"`
	Abbr      string `json:"abbr,omitempty"`
	Kind      string `json:"kind"` // "police_wing" | "directorate" (separate body)
	Function  string `json:"function"`
	HeadRank  string `json:"headRank,omitempty"`
	Helpline  string `json:"helpline,omitempty"`
	URL       string `json:"url,omitempty"`
}

// Wings returns the curated specialised wings + separate directorates. Helplines /
// URLs are from official sources (dvac.tn.gov.in, tneow.tn.gov.in, cybercrime.gov.in);
// where a citizen number is not officially published it is left blank rather than guessed.
func Wings() []Wing {
	return []Wing{
		// ── Separate directorates (NOT part of the police force / DGP chain) ──
		{
			Slug: "dvac", Name: "Directorate of Vigilance & Anti-Corruption", NameLocal: "ஊழல் தடுப்பு & கண்காணிப்புத் துறை",
			Abbr: "DVAC", Kind: "directorate",
			Function: "Investigates bribery and corruption by public servants (Prevention of Corruption Act).",
			HeadRank: "ADGP", Helpline: "1064", URL: "https://www.dvac.tn.gov.in/",
		},
		{
			Slug: "tnusrb", Name: "Uniformed Services Recruitment Board", NameLocal: "சீருடைப் பணியாளர் தேர்வு வாரியம்",
			Abbr: "TNUSRB", Kind: "directorate",
			Function: "Recruits constables and sub-inspectors for the Police, Fire and Prison services.",
			HeadRank: "DGP", URL: "https://www.tnusrb.tn.gov.in/",
		},
		{
			Slug: "forensic-sciences", Name: "Forensic Sciences Department", NameLocal: "தடயவியல் அறிவியல் துறை",
			Abbr: "FSD", Kind: "directorate",
			Function: "Forensic-science support to investigations (a Home-Dept agency, not the police force).",
			URL:      "https://www.forensic.tn.gov.in/",
		},

		// ── Tamil Nadu Police specialised wings ──
		{
			Slug: "singappenn-padai", Name: "Singappenn Special Task Force", NameLocal: "சிங்கப்பெண் சிறப்புப் படை",
			Abbr: "Singappenn Padai", Kind: "police_wing",
			Function: "All-women task force for women & child safety — patrols, hotspot watch and school/college outreach.",
			HeadRank: "IGP", Helpline: "1091",
		},
		{
			Slug: "cyber-crime-wing", Name: "Cyber Crime Wing", NameLocal: "இணைய குற்றப் பிரிவு",
			Abbr: "CCW", Kind: "police_wing",
			Function: "Cybercrime and online / financial fraud — report within the golden hour.",
			HeadRank: "ADGP", Helpline: "1930", URL: "https://www.cybercrime.gov.in/",
		},
		{
			Slug: "eow", Name: "Economic Offences Wing", NameLocal: "பொருளாதார குற்றப் பிரிவு",
			Abbr: "EOW", Kind: "police_wing",
			Function: "Chit-fund, Ponzi, deposit and large financial frauds (TNPID & BUDS Acts).",
			HeadRank: "ADGP", Helpline: "1800 599 0050", URL: "https://tneow.tn.gov.in/",
		},
		{
			Slug: "nib-cid", Name: "Enforcement Bureau CID — Narcotics", NameLocal: "போதைப்பொருள் புலனாய்வுப் பிரிவு",
			Abbr: "EB-CID / NIB", Kind: "police_wing",
			Function: "Anti-narcotics enforcement & drug-trafficking intelligence (Narcotic Intelligence Bureau, under EB-CID).",
			HeadRank: "ADGP",
		},
		{
			Slug: "cb-cid", Name: "Crime Branch CID", NameLocal: "குற்றப் பிரிவு புலனாய்வுத் துறை",
			Abbr: "CB-CID", Kind: "police_wing",
			Function: "Premier crime-investigation wing; includes the Anti-Human-Trafficking units.",
			HeadRank: "ADGP",
		},
		{
			Slug: "idol-wing", Name: "Idol Wing CID", NameLocal: "சிலை பிரிவு",
			Abbr: "Idol Wing", Kind: "police_wing",
			Function: "Investigates and recovers stolen idols, antiques and temple artefacts.",
			HeadRank: "IGP", URL: "https://www.tnpoliceidolwing.com/",
		},
		{
			Slug: "sb-cid", Name: "Special Branch CID", NameLocal: "சிறப்புப் பிரிவு புலனாய்வுத் துறை",
			Abbr: "SB-CID", Kind: "police_wing",
			Function: "State intelligence on communal, political and extremist activity.",
			HeadRank: "ADGP",
		},
		{
			Slug: "coastal-security", Name: "Coastal Security Group", NameLocal: "கடலோர பாதுகாப்புக் குழு",
			Abbr: "CSG", Kind: "police_wing",
			Function: "Secures Tamil Nadu's coastline and marine police stations.",
			HeadRank: "ADGP", Helpline: "112",
		},
		{
			Slug: "social-justice", Name: "Social Justice & Human Rights Wing", NameLocal: "சமூக நீதி & மனித உரிமைப் பிரிவு",
			Abbr: "SJ&HR", Kind: "police_wing",
			Function: "Atrocities against SC/ST communities and human-rights cases.",
			HeadRank: "ADGP", Helpline: "14566",
		},
		{
			Slug: "stf", Name: "Special Task Force", NameLocal: "சிறப்புப் பணிக்குழு",
			Abbr: "STF", Kind: "police_wing",
			Function: "Counter-insurgency and high-risk special operations.",
			HeadRank: "IGP", Helpline: "112",
		},
		{
			Slug: "traffic", Name: "Traffic Police", NameLocal: "போக்குவரத்து காவல்",
			Abbr: "Traffic", Kind: "police_wing",
			Function: "Traffic regulation, enforcement and accident investigation.",
			HeadRank: "ADGP", Helpline: "103",
		},
	}
}

var wingBySlug = func() map[string]Wing {
	m := map[string]Wing{}
	for _, w := range Wings() {
		m[w.Slug] = w
	}
	return m
}()

// WingBySlug returns the wing for a slug, or (Wing{}, false).
func WingBySlug(slug string) (Wing, bool) {
	w, ok := wingBySlug[slug]
	return w, ok
}

// wingUnitCategory maps curated wing slugs to the ClassifyWing category string that
// the synced police_units row carries. Wings with no synced portal counterpart (DVAC,
// TNUSRB, forensics, singappenn-padai) are deliberately absent — they return "".
// Only include mappings where there is a clear 1:1 relationship between the wing and
// a portal-synced unit category.
var wingUnitCategory = map[string]string{
	"cb-cid":           "crime_branch",
	"eow":              "economic_offences",
	"nib-cid":          "narcotics",
	"cyber-crime-wing": "cyber",
	"idol-wing":        "idol_wing",
	"sb-cid":           "special_branch",
	"coastal-security": "coastal",
	"stf":              "stf",
	"traffic":          "traffic", // may not exist in portal; returns not-found gracefully
}

// WingUnitCategory returns the ClassifyWing category key for a wing slug, or ""
// when the wing has no synced portal counterpart (DVAC, TNUSRB, forensics, etc.).
func WingUnitCategory(slug string) string {
	return wingUnitCategory[slug]
}

// WingForIssue routes an issue to the specialised wing/directorate slug that should
// handle it, from the category and its sub-type attributes (crimeType / incidentType).
// Returns "" when no specialised wing applies (the issue stays with the department +
// local station). Bribery → DVAC; women-safety → Singappenn Padai (with sub-type
// overrides); crime-reporting → wing by crime type.
func WingForIssue(category, crimeType, incidentType string) string {
	switch category {
	case "corruption-bribery":
		return "dvac"
	case "women-safety":
		switch incidentType {
		case "Cyber harassment":
			return "cyber-crime-wing"
		case "Trafficking":
			return "cb-cid"
		default:
			return "singappenn-padai"
		}
	case "crime-reporting":
		switch crimeType {
		case "Cybercrime / Online fraud":
			return "cyber-crime-wing"
		case "Drug trafficking / Peddling":
			return "nib-cid"
		case "Chit fund / Ponzi / Deposit fraud":
			// EOW is for large financial-establishment fraud; plain land/property
			// cheating stays with the local police, so it is not routed here.
			return "eow"
		case "Idol / antique / temple theft":
			return "idol-wing"
		default:
			// Theft, assault, communal tension, weapons, etc. → local station + Home
			// dept. (Communal/extremism intelligence wings are not citizen desks.)
			return ""
		}
	}
	return ""
}
