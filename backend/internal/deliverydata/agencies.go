// Package deliverydata is the curated catalog of the statewide boards and
// undertakings that DELIVER a service on behalf of a policy department — the
// civil counterpart of policedata's specialised police wings. A citizen
// electricity complaint is worked by TANGEDCO, not the Energy secretariat; a
// pollution complaint by the TNPCB, not the Environment department. Routing to
// the delivery agency tells the citizen who actually acts.
//
// This is reference data (not from any sync), mirroring policedata.Wings(): the
// issue stores only the agency slug (issues.delivery_agency_slug) and the
// name/abbr are resolved from this catalog at read time.
package deliverydata

import "strings"

// Agency is one service-delivery board / undertaking under a department.
type Agency struct {
	Slug           string `json:"slug"`
	Name           string `json:"name"`
	NameLocal      string `json:"nameLocal,omitempty"`
	Abbr           string `json:"abbr,omitempty"`
	DepartmentSlug string `json:"departmentSlug"` // the policy parent department
	Function       string `json:"function"`
	Helpline       string `json:"helpline,omitempty"`
	URL            string `json:"url,omitempty"`
}

// Agencies returns the curated delivery agencies. URLs are official domains;
// helplines are included only where a stable, nationally-standard citizen number
// exists — otherwise left blank rather than guessed (drift-prone), mirroring the
// policedata.Wings() policy and the repo data-sources rule.
func Agencies() []Agency {
	return []Agency{
		{
			Slug: "tangedco", Name: "Tamil Nadu Generation and Distribution Corporation",
			NameLocal: "தமிழ்நாடு மின் உற்பத்தி மற்றும் பகிர்மான கழகம்", Abbr: "TANGEDCO",
			DepartmentSlug: "energy",
			Function:       "Electricity distribution — power cuts, faulty lines, transformers, billing and new connections.",
			Helpline:       "1912", URL: "https://www.tangedco.gov.in/",
		},
		{
			Slug: "tnpcb", Name: "Tamil Nadu Pollution Control Board",
			NameLocal: "தமிழ்நாடு மாசுக் கட்டுப்பாட்டு வாரியம்", Abbr: "TNPCB",
			DepartmentSlug: "environment-forests",
			Function:       "Air, water and noise pollution — industrial effluent, emissions and hazardous waste.",
			Helpline:       "1800 425 6750", URL: "https://tnpcb.gov.in/",
		},
		{
			Slug: "tncsc", Name: "Tamil Nadu Civil Supplies Corporation",
			NameLocal: "தமிழ்நாடு சிவில் சப்ளைஸ் கார்ப்பரேஷன்", Abbr: "TNCSC",
			DepartmentSlug: "cooperation-food",
			Function:       "Public Distribution System — ration shops, commodity supply and procurement.",
			Helpline:       "1967", URL: "https://www.tncsc.tn.gov.in/",
		},
		{
			Slug: "twad", Name: "Tamil Nadu Water Supply and Drainage Board",
			NameLocal: "தமிழ்நாடு குடிநீர் வடிகால் வாரியம்", Abbr: "TWAD",
			DepartmentSlug: "municipal-admin",
			Function:       "Protected water supply and underground sewerage for local bodies outside the Chennai metro.",
			URL:            "https://www.twadboard.tn.gov.in/",
		},
		{
			Slug: "cmwssb", Name: "Chennai Metropolitan Water Supply and Sewerage Board",
			NameLocal: "சென்னை பெருநகர குடிநீர் மற்றும் கழிவுநீர் வாரியம்", Abbr: "CMWSSB",
			DepartmentSlug: "municipal-admin",
			Function:       "Water supply and sewerage within the Chennai metropolitan area (Metrowater).",
			URL:            "https://chennaimetrowater.tn.gov.in/",
		},
	}
}

// bySlug is the catalog indexed for O(1) read-time lookup.
var bySlug = func() map[string]Agency {
	m := make(map[string]Agency)
	for _, a := range Agencies() {
		m[a.Slug] = a
	}
	return m
}()

// AgencyBySlug resolves a slug to its agency (false when unknown).
func AgencyBySlug(slug string) (Agency, bool) {
	a, ok := bySlug[strings.TrimSpace(slug)]
	return a, ok
}

// AgencyForCategory returns the unambiguous statewide delivery agency for a
// category, or "" when none applies. Water/sewerage is deliberately excluded
// here — it is locality-dependent (a corporation runs its own, else the board),
// so it is resolved separately via WaterBoard only when no urban local body owns
// the location.
func AgencyForCategory(category string) string {
	switch category {
	case "electricity":
		return "tangedco"
	case "environment":
		return "tnpcb"
	case "ration-pds":
		return "tncsc"
	}
	return ""
}

// WaterBoardCategory reports whether a category is water-supply / sewerage work a
// board delivers (when no urban local body owns the location).
func WaterBoardCategory(category string) bool {
	return category == "water-supply" || category == "drainage-sewage"
}

// WaterBoard picks the water/sewerage board for a district: CMWSSB inside the
// Chennai metro (approximated as Chennai district), TWAD everywhere else. An
// empty/unknown district falls back to TWAD (the statewide board).
func WaterBoard(districtName string) string {
	if strings.EqualFold(strings.TrimSpace(districtName), "Chennai") {
		return "cmwssb"
	}
	return "twad"
}
