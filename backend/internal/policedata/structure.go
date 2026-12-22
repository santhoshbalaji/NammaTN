package policedata

import "strings"

// RankAbbr returns the common abbreviation for a TN Police designation string
// (e.g. "DEPUTY SUPERINTENDENT OF POLICE" → "DSP"). Mirrors RankOrder's matching;
// returns "" for an unrecognised designation. The official portal stores ALL-CAPS
// full titles with an "OF POLICE" suffix.
func RankAbbr(designation string) string {
	if a, ok := shortRank(designation); ok {
		return a.abbr
	}
	d := strings.ToUpper(designation)
	switch {
	case strings.Contains(d, "ASSISTANT INSPECTOR GENERAL"):
		return "AIG"
	case strings.Contains(d, "DIRECTOR GENERAL") && strings.Contains(d, "ADDITIONAL"):
		return "ADGP"
	case strings.Contains(d, "DIRECTOR GENERAL"):
		return "DGP"
	case strings.Contains(d, "DEPUTY INSPECTOR GENERAL"):
		return "DIG"
	case strings.Contains(d, "INSPECTOR GENERAL"):
		return "IGP"
	case strings.Contains(d, "ADDITIONAL DEPUTY COMMISSIONER"):
		return "Addl. DCP"
	case strings.Contains(d, "JOINT COMMISSIONER"):
		return "Jt. CP"
	case strings.Contains(d, "ADDITIONAL COMMISSIONER"):
		return "Addl. CP"
	case strings.Contains(d, "DEPUTY COMMISSIONER"):
		return "DCP"
	case strings.Contains(d, "ASSISTANT COMMISSIONER"):
		return "ACP"
	case strings.Contains(d, "COMMISSIONER"):
		return "CP"
	case strings.Contains(d, "ADDITIONAL SUPERINTENDENT"):
		return "Addl. SP"
	case strings.Contains(d, "ASSISTANT SUPERINTENDENT"):
		return "ASP"
	case strings.Contains(d, "DEPUTY SUPERINTENDENT"):
		return "DSP"
	case strings.Contains(d, "SUPERINTENDENT"):
		return "SP"
	case strings.Contains(d, "CIRCLE INSPECTOR"):
		return "CI"
	case strings.Contains(d, "SPECIAL SUB INSPECTOR"):
		return "SSI"
	case strings.Contains(d, "ASSISTANT SUB INSPECTOR"):
		return "ASI"
	case strings.Contains(d, "SUB INSPECTOR"):
		return "SI"
	case strings.Contains(d, "INSPECTOR"):
		return "Insp."
	case strings.Contains(d, "HEAD CONSTABLE"):
		return "HC"
	case strings.Contains(d, "CONSTABLE") && (strings.Contains(d, "GRADE II") || strings.Contains(d, "GRADE 2")):
		return "PC Gr.II"
	case strings.Contains(d, "CONSTABLE") && (strings.Contains(d, "GRADE I") || strings.Contains(d, "GRADE 1")):
		return "PC Gr.I"
	case strings.Contains(d, "CONSTABLE"):
		return "PC"
	default:
		return ""
	}
}

// UnitClass is the richer classification of a police organisation: the top-level
// type (kept for grouping), a machine category (the wing), a display abbreviation,
// and a friendly expansion ("" when the expansion is unconfirmed — e.g. CCD/CWC/IPREC).
type UnitClass struct {
	UnitType    string // "District" | "City" | "Special Unit"
	Category    string // machine key: district | commissionerate | crime_branch | ...
	Abbr        string // display abbreviation, "" for a plain district/city
	DisplayName string // friendly expansion, "" when uncertain or a plain district/city
}

// ClassifyWing classifies a police organisation name from the official portal into
// the TN Police wing taxonomy. matchedDistrict reports whether the org name resolved
// to a revenue district. Wing patterns are checked before the District/City fallback
// so sub-units like "IS AVADI CITY" (Internal Security) or "AVADI CITY CCB" (Central
// Crime Branch) are NOT miscounted as commissionerates.
func ClassifyWing(name string, matchedDistrict bool) UnitClass {
	up := strings.ToUpper(strings.TrimSpace(name))
	u := " " + up + " "
	has := func(s string) bool { return strings.Contains(u, s) }
	sp := func(cat, abbr, disp string) UnitClass {
		return UnitClass{UnitType: "Special Unit", Category: cat, Abbr: abbr, DisplayName: disp}
	}
	switch {
	case has(" CBCID ") || has(" CB CID ") || has(" CB-CID "):
		return sp("crime_branch", "CB-CID", "Crime Branch CID")
	case has(" CSGCID ") || has(" CSG CID ") || has(" CSG-CID ") || has(" CSG ") || has(" COASTAL SECURITY "):
		return sp("coastal", "CSG-CID", "Coastal Security Group CID")
	case has(" CSCID ") || has(" CS CID ") || has(" CS-CID ") || has(" CIVIL SUPPLIES "):
		return sp("civil_supplies", "CSCID", "Civil Supplies CID")
	case has(" CCB "):
		return sp("central_crime_branch", "CCB", "Central Crime Branch")
	case has(" CCD "):
		return sp("city_crime", "CCD", "") // expansion unconfirmed
	case has(" PEW ") || has(" PROHIBITION "):
		return sp("prohibition", "PEW", "Prohibition Enforcement Wing")
	case has(" EOW ") || has(" ECONOMIC OFFENCES "):
		return sp("economic_offences", "EOW", "Economic Offences Wing")
	case has(" GRP ") || has(" RAILWAY ") || has(" RAILWAYS "):
		return sp("railway", "GRP", "Government Railway Police")
	case has(" NIB ") || has(" NARCOTIC "):
		return sp("narcotics", "NIB-CID", "Narcotic Intelligence Bureau CID")
	case has(" Q BRANCH ") || has(" Q-BRANCH "):
		return sp("intelligence", "Q", "Q Branch (Intelligence)")
	case has(" SBCID ") || has(" SB CID ") || has(" SB-CID ") || has(" SECURITY BRANCH "):
		return sp("special_branch", "SB-CID", "Special Branch CID")
	case has(" OCIU "):
		return sp("organised_crime", "OCIU", "Organised Crime Intelligence Unit")
	case has(" ATS ") || has(" ANTI TERRORISM "):
		return sp("anti_terrorism", "ATS", "Anti-Terrorism Squad")
	case has(" IDOL "):
		return sp("idol_wing", "Idol Wing", "Idol Wing CID")
	case has(" STF ") || has(" SPECIAL TASK FORCE "):
		return sp("stf", "STF", "Special Task Force")
	case has(" CYBER "):
		return sp("cyber", "Cyber", "Cyber Crime")
	case has(" TSP ") || has(" BATTALION ") || has(" ARMED "):
		return sp("armed", "TSP", "Special / Armed Police")
	case has(" EB CID ") || has(" EB-CID ") || has(" ENFORCEMENT "):
		return sp("enforcement", "EB-CID", "Enforcement Bureau CID")
	case has(" IPREC "):
		return sp("other", "IPREC", "") // expansion unconfirmed
	case has(" CWC "):
		return sp("other", "CWC", "") // expansion unconfirmed
	case strings.HasPrefix(up, "IS ") || strings.HasPrefix(up, "IS-"):
		return sp("internal_security", "IS", "Internal Security")
	case strings.HasPrefix(up, "DSP"):
		return sp("sub_division", "DSP", "Deputy Superintendent office")
	}
	if strings.HasSuffix(up, " CITY") || strings.HasSuffix(up, " CITY POLICE") {
		return UnitClass{UnitType: "City", Category: "commissionerate"}
	}
	if matchedDistrict {
		return UnitClass{UnitType: "District", Category: "district"}
	}
	return UnitClass{UnitType: "Special Unit", Category: "other"}
}

// --- Zones (the vertical structure: State → Zone → Range → District) ---

// normDist reduces a district name to A–Z letters only for variant-insensitive
// matching (so "The Nilgiris", "Tiruchirappalli"/"Trichy" etc. resolve).
func normDist(s string) string {
	var b strings.Builder
	for _, r := range strings.ToUpper(s) {
		if r >= 'A' && r <= 'Z' {
			b.WriteRune(r)
		}
	}
	return b.String()
}

// districtZone maps a normalised district name → its TN Police zone (the 4 zones are
// headed by an IGP: North/West/Central/South). Multiple spellings map to one zone.
var districtZone = func() map[string]string {
	z := map[string][]string{
		"North":   {"Chennai", "Kancheepuram", "Kanchipuram", "Tiruvallur", "Thiruvallur", "Chengalpattu", "Vellore", "Ranipet", "Tirupathur", "Tirupattur", "Tiruvannamalai", "Villupuram", "Viluppuram", "Kallakurichi", "Cuddalore"},
		"West":    {"Coimbatore", "Tiruppur", "Tirupur", "Erode", "Salem", "Namakkal", "Dharmapuri", "Krishnagiri", "Nilgiris", "The Nilgiris"},
		"Central": {"Tiruchirappalli", "Trichy", "Karur", "Perambalur", "Ariyalur", "Thanjavur", "Tiruvarur", "Thiruvarur", "Nagapattinam", "Mayiladuthurai", "Pudukkottai"},
		"South":   {"Madurai", "Theni", "Dindigul", "Sivaganga", "Sivagangai", "Ramanathapuram", "Virudhunagar", "Tirunelveli", "Tenkasi", "Thoothukudi", "Tuticorin", "Kanyakumari", "Kanniyakumari"},
	}
	m := map[string]string{}
	for zone, ds := range z {
		for _, d := range ds {
			m[normDist(d)] = zone
		}
	}
	return m
}()

// ZoneForDistrict returns the police zone (North/West/Central/South) for a district
// name, or "" if unknown.
func ZoneForDistrict(name string) string {
	return districtZone[normDist(name)]
}
