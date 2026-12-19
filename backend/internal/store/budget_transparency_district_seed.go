package store

// This second-pass registry is deliberately kept separate from the workbook
// generated seed. The workbook has a 40-item seed list; the official speech
// contains additional named places and multi-district programmes that are
// needed for a useful district view.

type budgetAnnouncementDistrictMapping struct {
	DistrictSlugs      []string
	DistrictAllocation *float64
	Basis              string
	Note               string
}

var allTamilNaduDistrictSlugs = []string{
	"ariyalur", "chengalpattu", "chennai", "coimbatore", "cuddalore", "dharmapuri", "dindigul", "erode",
	"kallakurichi", "kanchipuram", "kanniyakumari", "karur", "krishnagiri", "madurai", "mayiladuthurai", "nagapattinam",
	"namakkal", "perambalur", "pudukkottai", "ramanathapuram", "ranipet", "salem", "sivaganga", "tenkasi",
	"thanjavur", "theni", "the-nilgiris", "thiruvallur", "thiruvarur", "tiruchirappalli", "tirunelveli", "tirupathur",
	"tiruppur", "tiruvannamalai", "tuticorin", "vellore", "villupuram", "virudhunagar",
}

// DistrictAllocation is populated only where the speech gives a standalone
// amount for the named district item. A programme total covering several
// districts remains pooled and is intentionally left nil.
var budgetAnnouncementDistrictMappings = map[string]budgetAnnouncementDistrictMapping{
	"A-035": {DistrictSlugs: []string{"chennai"}, Basis: "named_place", Note: "The speech names the Broadway project in Chennai and gives a ₹10 crore preliminary project allocation; this is not a Chennai district budget total."},
	"A-041": {DistrictSlugs: allTamilNaduDistrictSlugs, Basis: "explicit_all_districts", Note: "The speech explicitly says 38 district central libraries; the ₹10 crore redesign allocation is pooled statewide and is not divided equally or by district."},
	"A-042": {DistrictSlugs: []string{"madurai"}, Basis: "named_place", Note: "The speech names Madurai as the location of the new Government Law College; no standalone construction allocation is stated."},
	"A-043": {DistrictSlugs: []string{"thanjavur", "tiruvannamalai", "salem", "cuddalore", "virudhunagar"}, Basis: "explicit_districts", Note: "The speech explicitly names five districts and gives ₹4 crore for the programme as a whole; no district split is published."},
	"A-044": {DistrictSlugs: []string{"chennai"}, Basis: "named_city", Note: "The speech names Chennai city for this smart-meter scope; no administrative district allocation is published."},
	"A-045": {DistrictSlugs: []string{"coimbatore", "ariyalur"}, Basis: "named_route_endpoints", Note: "The speech names the Coimbatore-Ariyalur transmission-line endpoints; ₹4,000 crore is a whole-project estimate, not two district allocations."},
	"A-046": {DistrictSlugs: []string{"virudhunagar", "coimbatore"}, Basis: "named_route_endpoints", Note: "The speech names the Virudhunagar-Coimbatore transmission-line endpoints; ₹1,640 crore is a whole-project estimate, not two district allocations."},
	"A-049": {DistrictSlugs: []string{"chennai"}, Basis: "named_city", Note: "The speech names Chennai city; ₹3,108 crore is the whole Ring Main Pipeline estimate, not a Chennai district budget total."},
	"A-050": {DistrictSlugs: []string{"cuddalore", "villupuram", "chengalpattu", "mayiladuthurai", "nagapattinam", "thiruvarur", "thanjavur", "kanniyakumari"}, Basis: "explicit_districts", Note: "The speech explicitly lists eight TN-SHORE districts; the speech amount and verified current-year provision are pooled across them, with no district split."},
	"A-051": {DistrictSlugs: []string{"coimbatore", "dharmapuri", "dindigul", "erode", "krishnagiri", "the-nilgiris", "salem", "theni", "tirunelveli", "tenkasi", "tiruppur"}, Basis: "explicit_districts", Note: "The speech explicitly lists eleven conflict-prone districts; the ₹20 crore allocation is pooled across them, with no district split."},
	"A-052": {DistrictSlugs: []string{"tuticorin", "tirunelveli"}, Basis: "named_places", Note: "The speech names Thoothukudi and Tirunelveli for the Space Industrial Investment Zone; no standalone district allocation is stated."},
	"A-053": {DistrictSlugs: []string{"pudukkottai", "perambalur"}, Basis: "explicit_districts", Note: "The speech explicitly names Pudukkottai and Perambalur districts for granite polishing and design centres; the DPR is pending."},
	"A-054": {DistrictSlugs: []string{"tiruppur"}, Basis: "named_place", Note: "The speech names Tiruppur and gives the centre a ₹10 crore project outlay; this is not a Tiruppur district budget total."},
	"A-055": {DistrictSlugs: []string{"dharmapuri", "tiruchirappalli", "madurai", "tirunelveli"}, Basis: "resolved_named_places", Note: "Hogenakkal, Srirangam, Madurai, Papanasam and Tirunelveli are resolved to their districts for discovery; ₹53 crore remains a pooled river-tourism allocation."},
	"A-056": {DistrictSlugs: []string{"mayiladuthurai", "nagapattinam"}, Basis: "resolved_named_places", Note: "Thirukkadaiyur, Nagore and Velankanni are resolved to their districts for discovery; ₹60 crore remains a pooled project estimate."},
	"A-057": {DistrictSlugs: []string{"chengalpattu"}, Basis: "resolved_named_place", Note: "Mahabalipuram is resolved to Chengalpattu district for discovery; the speech describes a proposed ₹200 crore Union grant, not a State district allocation."},
}

// Additional district-relevant rows found in the official speech after the
// workbook's 40-row seed registry. These preserve the speech paragraph and do
// not replace the original workbook-derived records.
var budgetAnnouncementSupplementSeeds = []budgetAnnouncementSeed{
	{ID: "A-041", DepartmentGroup: "School Education / 43", DepartmentSlug: "school-education", DemandNo: 43, Title: "38 district central libraries redesign", RBEAmount: 10, HasRBE: true, TargetScope: "38 district central libraries", Geography: "38 district central libraries", Type: "Public library infrastructure", InitialStatus: "Budgeted", TrackingFields: "Library, connectivity, digital collection, membership, Wi-Fi, co-working space, expenditure", SpeechReference: "Para 17, p. 13", URL: rbeSpeechURL},
	{ID: "A-042", DepartmentGroup: "Higher Education / 20", DepartmentSlug: "higher-education", DemandNo: 20, Title: "Government Law College at Madurai", TargetScope: "Academic year 2027–28; intake 300", Geography: "Madurai", Type: "Institution programme", InitialStatus: "Announced", TrackingFields: "Site, DPR, intake, faculty, construction, admissions, opening date", SpeechReference: "Para 23, pp. 15–16", URL: rbeSpeechURL},
	{ID: "A-043", DepartmentGroup: "Differently Abled / 52", DepartmentSlug: "differently-abled", DemandNo: 52, Title: "Nambikkai Illam institutions", RBEAmount: 4, HasRBE: true, TargetScope: "Five day schools; 50 students each initially", Geography: "Thanjavur, Tiruvannamalai, Salem, Cuddalore and Virudhunagar", Type: "Disability inclusion infrastructure", InitialStatus: "Budgeted", TrackingFields: "District, site, students, special education, rehabilitation, vocational training, residential upgrade", SpeechReference: "Para 48, p. 27", URL: rbeSpeechURL},
	{ID: "A-044", DepartmentGroup: "Energy / 14", DepartmentSlug: "energy", DemandNo: 14, Title: "Smart meters for Chennai city consumers", TargetScope: "All consumers in Chennai city", Geography: "Chennai city", Type: "Energy infrastructure", InitialStatus: "Announced", TrackingFields: "Consumer, meter, installation, uptime, billing accuracy, complaint", SpeechReference: "Para 98, pp. 48–49", URL: rbeSpeechURL},
	{ID: "A-045", DepartmentGroup: "Energy / 14", DepartmentSlug: "energy", DemandNo: 14, Title: "Coimbatore–Ariyalur 765 KV transmission line", TotalProjectCost: 4000, HasTotalProjectCost: true, TargetScope: "PPP transmission project", Geography: "Coimbatore and Ariyalur", Type: "Transmission project", InitialStatus: "Announced", TrackingFields: "Route, land, DPR, tender, towers, commissioning, outages", SpeechReference: "Para 99, pp. 49–50", URL: rbeSpeechURL},
	{ID: "A-046", DepartmentGroup: "Energy / 14", DepartmentSlug: "energy", DemandNo: 14, Title: "Virudhunagar–Coimbatore 765 KV transmission project", TotalProjectCost: 1640, HasTotalProjectCost: true, TargetScope: "765 KV transmission project", Geography: "Virudhunagar and Coimbatore", Type: "Transmission project", InitialStatus: "Announced", TrackingFields: "Route, land, DPR, tender, towers, commissioning, outages", SpeechReference: "Para 99, pp. 49–50", URL: rbeSpeechURL},
	{ID: "A-047", DepartmentGroup: "Housing & Urban Development / 26", DepartmentSlug: "housing-urban-development", DemandNo: 26, Title: "Third and expanded Chennai Metropolitan Area master plans", RBEAmount: 25, HasRBE: true, TargetScope: "1,189 sq.km third plan and 5,904 sq.km expanded metropolitan area", Geography: "Chennai Metropolitan Area", Type: "Metropolitan planning", InitialStatus: "Budgeted", TrackingFields: "Plan area, public consultation, zoning, permissions, infrastructure, milestones", SpeechReference: "Para 102, pp. 51–52", URL: rbeSpeechURL},
	{ID: "A-048", DepartmentGroup: "Housing & Urban Development / 26", DepartmentSlug: "housing-urban-development", DemandNo: 26, Title: "MY-HOME metropolitan youth and family housing", RBEAmount: 3500, HasRBE: true, TotalProjectCost: 15000, HasTotalProjectCost: true, TargetScope: "1 lakh housing units over seven years", Geography: "Chennai Metropolitan Area", Type: "PPP housing programme", InitialStatus: "Announced", TrackingFields: "Site, units, VGF, rental vouchers, beneficiaries, construction, occupancy", SpeechReference: "Para 105, pp. 52–53", URL: rbeSpeechURL},
	{ID: "A-049", DepartmentGroup: "Municipal Administration / 34", DepartmentSlug: "municipal-administration", DemandNo: 34, Title: "Chennai Ring Main Pipeline", TotalProjectCost: 3108, HasTotalProjectCost: true, TargetScope: "Round-the-clock drinking-water supply across Chennai city", Geography: "Chennai city", Type: "Water infrastructure", InitialStatus: "Announced", TrackingFields: "Source, pipeline, station, land, tender, construction, supply hours, quality", SpeechReference: "Para 110, pp. 55–56", URL: rbeSpeechURL},
	{ID: "A-050", DepartmentGroup: "Environment & Forests / 15 and 54", DepartmentSlug: "environment-forests", DemandNo: 15, RBEAmount: 322, HasRBE: true, TargetScope: "2,500 hectares in eight named districts", Geography: "Cuddalore, Viluppuram, Chengalpattu, Mayiladuthurai, Nagapattinam, Tiruvarur, Thanjavur and Kanniyakumari", Type: "Climate and coastal restoration", InitialStatus: "Budgeted", TrackingFields: "District, hectares, mangrove survival, community, expenditure, coastal risk", SpeechReference: "Para 127, p. 63", URL: rbeSpeechURL},
	{ID: "A-051", DepartmentGroup: "Environment & Forests / 15 and 54", DepartmentSlug: "environment-forests", DemandNo: 54, RBEAmount: 20, HasRBE: true, TargetScope: "100 conflict-prone villages in eleven named districts", Geography: "Coimbatore, Dharmapuri, Dindigul, Erode, Krishnagiri, The Nilgiris, Salem, Theni, Tirunelveli, Tenkasi and Tiruppur", Type: "Human-wildlife conflict mitigation", InitialStatus: "Budgeted", TrackingFields: "District, village, fence, patrol, incident, response, expenditure", SpeechReference: "Para 128, p. 64", URL: rbeSpeechURL},
	{ID: "A-052", DepartmentGroup: "Industries / 27", DepartmentSlug: "industries", DemandNo: 27, Title: "Space Industrial Investment Zone", TargetScope: "Spaceport-linked industrial zone and common technical facility", Geography: "Thoothukudi and Tirunelveli", Type: "Industrial investment zone", InitialStatus: "Announced", TrackingFields: "Zone, land, facility, approvals, investment, jobs, startups", SpeechReference: "Para 82, pp. 41–42", URL: rbeSpeechURL},
	{ID: "A-053", DepartmentGroup: "Natural Resources / 55", DepartmentSlug: "natural-resources", DemandNo: 55, Title: "Granite polishing and design centres", TargetScope: "Two district centres; DPR during 2026–27", Geography: "Pudukkottai and Perambalur", Type: "Industrial support infrastructure", InitialStatus: "Announced", TrackingFields: "District, site, DPR, equipment, units served, jobs, exports", SpeechReference: "Para 161, p. 77", URL: rbeSpeechURL},
	{ID: "A-054", DepartmentGroup: "Handlooms & Textiles / 17 and 18", DepartmentSlug: "textiles", DemandNo: 17, Title: "Tiruppur Textiles Technology Centre", RBEAmount: 10, HasRBE: true, TargetScope: "Environmentally sustainable textile production", Geography: "Tiruppur", Type: "Textile infrastructure", InitialStatus: "Announced", TrackingFields: "Site, technology, units served, energy, water, waste, jobs", SpeechReference: "Para 91, pp. 45–46", URL: rbeSpeechURL},
	{ID: "A-055", DepartmentGroup: "Tourism / 29", DepartmentSlug: "tourism-culture", DemandNo: 29, Title: "Riverfront tourism development", RBEAmount: 53, HasRBE: true, TargetScope: "Kaveri Hogenakkal-Srirangam, Vaigai Madurai and Thamirabarani Papanasam-Tirunelveli", Geography: "Hogenakkal-Srirangam, Madurai and Papanasam-Tirunelveli riverfront anchors", Type: "Riverfront tourism", InitialStatus: "Announced", TrackingFields: "River stretch, land, DPR, amenities, ecology, visitors, expenditure", SpeechReference: "Para 167, p. 80", URL: rbeSpeechURL},
	{ID: "A-056", DepartmentGroup: "Tourism / 29", DepartmentSlug: "tourism-culture", DemandNo: 29, Title: "Pilgrimage rest houses at Thirukkadaiyur, Nagore and Velankanni", TotalProjectCost: 60, HasTotalProjectCost: true, TargetScope: "Modern pilgrim accommodation at three named locations", Geography: "Thirukkadaiyur, Nagore and Velankanni", Type: "Pilgrimage infrastructure", InitialStatus: "Announced", TrackingFields: "Location, rooms, amenities, construction, occupancy, maintenance", SpeechReference: "Para 168, pp. 80-81", URL: rbeSpeechURL},
	{ID: "A-057", DepartmentGroup: "Tourism / 29", DepartmentSlug: "tourism-culture", DemandNo: 29, Title: "Mahabalipuram iconic destination development", TotalProjectCost: 200, HasTotalProjectCost: true, TargetScope: "World-class visitor amenities and connectivity", Geography: "Mahabalipuram", Type: "Tourism infrastructure", InitialStatus: "Announced", TrackingFields: "Grant proposal, site, amenities, connectivity, visitors, conservation", SpeechReference: "Para 166, pp. 79-80", URL: rbeSpeechURL},
	{ID: "A-058", DepartmentGroup: "Tourism / 29", DepartmentSlug: "tourism-culture", DemandNo: 29, Title: "East Coast Road heritage-site DPR", RBEAmount: 5, HasRBE: true, TargetScope: "Heritage sites along the East Coast Road", Geography: "East Coast Road", Type: "Heritage infrastructure", InitialStatus: "Budgeted", TrackingFields: "Site, DPR, conservation, visitor amenities, expenditure", SpeechReference: "Para 170, p. 81", URL: rbeSpeechURL},
}

func allBudgetAnnouncementSeeds() []budgetAnnouncementSeed {
	p0Seeds := materializedBudgetP0AnnouncementSeeds()
	seeds := make([]budgetAnnouncementSeed, 0, len(budgetAnnouncementSeeds)+len(budgetAnnouncementSupplementSeeds)+len(budgetAnnouncementAuditSupplementSeeds)+len(p0Seeds))
	seeds = append(seeds, budgetAnnouncementSeeds...)
	seeds = append(seeds, budgetAnnouncementSupplementSeeds...)
	seeds = append(seeds, budgetAnnouncementAuditSupplementSeeds...)
	seeds = append(seeds, p0Seeds...)
	for i := range seeds {
		seeds[i].DepartmentSlug = canonicalBudgetDepartmentSlug(seeds[i].DepartmentSlug)
	}
	return seeds
}

// Historical workbook tabs used several department labels that do not match
// the canonical department registry. Normalise them before seeding so filters,
// department drill-downs and scheme relationships do not split one department
// into duplicate public options.
func canonicalBudgetDepartmentSlug(slug string) string {
	switch slug {
	case "housing-urban-development":
		return "housing-urban"
	case "municipal-administration":
		return "municipal-admin"
	case "textiles":
		return "handlooms"
	default:
		return slug
	}
}

func districtMappingForAnnouncement(id, geography string) budgetAnnouncementDistrictMapping {
	if mapping, ok := budgetAnnouncementDistrictMappings[id]; ok {
		return mapping
	}
	return budgetAnnouncementDistrictMapping{}
}
