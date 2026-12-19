package store

// budgetP0AnnouncementSeed is the reviewed P0 subset of the 2026-08-07 gap
// workbook. These 63 rows were absent from the original public register and
// were checked against the cited paragraphs in the official RBE speech before
// inclusion. The remaining 45 P1 candidates stay in the editorial review queue.
type budgetP0AnnouncementSeed struct {
	ID, AuditCandidateID, DepartmentGroup, DepartmentSlug string
	DemandNo                                              int
	Title                                                 string
	RBEAmount                                             float64
	HasRBE                                                bool
	TotalProjectCost                                      float64
	HasTotalProjectCost                                   bool
	TargetScope, Geography, Type, SpeechReference         string
}

var budgetP0AnnouncementSeeds = []budgetP0AnnouncementSeed{
	{ID: "A-059", AuditCandidateID: "M-001", DepartmentGroup: "School Education / 43", DepartmentSlug: "school-education", DemandNo: 43, Title: "Anti-Drug Clubs, helpline and mobile app", RBEAmount: 7, HasRBE: true, TargetScope: "School Anti-Drug Clubs, student volunteers, helpline 10581 and confidential reporting app", Geography: "Tamil Nadu", Type: "Student safety initiative", SpeechReference: "Para 16, p. 12"},
	{ID: "A-060", AuditCandidateID: "M-002", DepartmentGroup: "School Education / 43", DepartmentSlug: "school-education", DemandNo: 43, Title: "Branded bicycles, helmets and water bottles for Class XI students", RBEAmount: 277, HasRBE: true, TargetScope: "Approximately 5.32 lakh Class XI students in Government and Government-aided schools", Geography: "Tamil Nadu", Type: "Student welfare scheme", SpeechReference: "Para 18, p. 13"},
	{ID: "A-061", AuditCandidateID: "M-007", DepartmentGroup: "Youth Welfare and Sports / 49", DepartmentSlug: "youth-sports", DemandNo: 49, Title: "Ten Olympic Centres of Excellence", RBEAmount: 50, HasRBE: true, TargetScope: "10 Olympic Centres of Excellence across the State", Geography: "Tamil Nadu; centre locations not stated", Type: "Sports infrastructure", SpeechReference: "Para 33, pp. 20-21"},
	{ID: "A-062", AuditCandidateID: "M-009", DepartmentGroup: "Youth Welfare and Sports / 49", DepartmentSlug: "youth-sports", DemandNo: 49, Title: "Support for 500 high-potential athletes", RBEAmount: 22, HasRBE: true, TargetScope: "Financial assistance to 500 athletes excelling in national and international events", Geography: "Tamil Nadu", Type: "Athlete support", SpeechReference: "Para 33, pp. 20-21"},
	{ID: "A-063", AuditCandidateID: "M-010", DepartmentGroup: "Youth Welfare and Sports / 49", DepartmentSlug: "youth-sports", DemandNo: 49, Title: "Tamil Nadu Rural Sports Competition", RBEAmount: 42, HasRBE: true, TargetScope: "Traditional Tamil sports competitions", Geography: "Rural Tamil Nadu; districts not stated", Type: "Sports programme", SpeechReference: "Para 33, pp. 20-21"},
	{ID: "A-064", AuditCandidateID: "M-013", DepartmentGroup: "Social Justice / 4", DepartmentSlug: "social-justice", DemandNo: 4, Title: "Annal Ambedkar Overseas Higher Education Scholarship", RBEAmount: 131, HasRBE: true, TargetScope: "Estimated support for 362 students; maximum assistance of Rs.36 lakh per student", Geography: "Tamil Nadu", Type: "Higher education scholarship", SpeechReference: "Para 36, p. 22"},
	{ID: "A-065", AuditCandidateID: "M-014", DepartmentGroup: "Social Justice / 4", DepartmentSlug: "social-justice", DemandNo: 4, Title: "Vetri Entrepreneur Scheme", RBEAmount: 75, HasRBE: true, TargetScope: "Capital subsidy and interest subvention for eligible Adi Dravidar and Tribal entrepreneurs", Geography: "Tamil Nadu", Type: "Entrepreneurship scheme", SpeechReference: "Para 37, pp. 22-23"},
	{ID: "A-066", AuditCandidateID: "M-015", DepartmentGroup: "Social Justice / 4", DepartmentSlug: "social-justice", DemandNo: 4, Title: "Annal Ambedkar Business Champions Scheme", RBEAmount: 165, HasRBE: true, TargetScope: "Loans and capital subsidy for Adi Dravidar and Tribal entrepreneurs", Geography: "Tamil Nadu", Type: "Entrepreneurship scheme", SpeechReference: "Para 38, p. 23"},
	{ID: "A-067", AuditCandidateID: "M-016", DepartmentGroup: "Social Justice / 4", DepartmentSlug: "social-justice", DemandNo: 4, Title: "Mannin Magal Thittam", RBEAmount: 20, HasRBE: true, TargetScope: "Land ownership and modern agriculture support for Adi Dravidar and Tribal women agricultural labourers", Geography: "Tamil Nadu", Type: "Women farmers scheme", SpeechReference: "Para 39, p. 23"},
	{ID: "A-068", AuditCandidateID: "M-017", DepartmentGroup: "Social Justice / 4", DepartmentSlug: "social-justice", DemandNo: 4, Title: "Iyothee Thass Pandithar Habitation Development Scheme", RBEAmount: 300, HasRBE: true, TargetScope: "Basic infrastructure in urban and rural Adi Dravidar habitations", Geography: "Tamil Nadu; habitations not named", Type: "Habitation development", SpeechReference: "Para 40, pp. 23-24"},
	{ID: "A-069", AuditCandidateID: "M-018", DepartmentGroup: "Social Justice / 4", DepartmentSlug: "social-justice", DemandNo: 4, Title: "Aandror Membattu Thittam", RBEAmount: 250, HasRBE: true, TargetScope: "Housing, roads, water, lighting, livelihoods, health and education amenities in Tribal habitations", Geography: "Tamil Nadu; habitations not named", Type: "Habitation development", SpeechReference: "Para 41, p. 24"},
	{ID: "A-070", AuditCandidateID: "M-019", DepartmentGroup: "BC, MBC and Minorities Welfare / 9", DepartmentSlug: "bc-mbc", DemandNo: 9, Title: "BC, MBC and DNC educational scholarships", RBEAmount: 372, HasRBE: true, TargetScope: "Pre-matric and post-matric educational scholarships", Geography: "Tamil Nadu", Type: "Education scholarship", SpeechReference: "Para 43, p. 25"},
	{ID: "A-071", AuditCandidateID: "M-020", DepartmentGroup: "BC, MBC and Minorities Welfare / 9", DepartmentSlug: "bc-mbc", DemandNo: 9, Title: "Medical and dental tuition-fee support", RBEAmount: 77, HasRBE: true, TargetScope: "Tuition fees for eligible students pursuing medicine and dentistry under the 7.5 per cent reservation", Geography: "Tamil Nadu", Type: "Higher education support", SpeechReference: "Para 43, p. 25"},
	{ID: "A-072", AuditCandidateID: "M-024", DepartmentGroup: "BC, MBC and Minorities Welfare / 9", DepartmentSlug: "bc-mbc", DemandNo: 9, Title: "Burial-ground and Kabarsthan infrastructure", RBEAmount: 34, HasRBE: true, TargetScope: "Infrastructure improvement for minority burial grounds and Kabarsthans", Geography: "Tamil Nadu; sites not stated", Type: "Minority welfare infrastructure", SpeechReference: "Para 44, pp. 25-26"},
	{ID: "A-073", AuditCandidateID: "M-025", DepartmentGroup: "Welfare of Differently Abled / 52", DepartmentSlug: "differently-abled", DemandNo: 52, Title: "AI-based assistive-device subsidy", TargetScope: "50 per cent of equipment cost, capped at Rs.30,000, for eligible modern assistive devices", Geography: "Tamil Nadu", Type: "Assistive-device subsidy", SpeechReference: "Para 47, p. 27"},
	{ID: "A-074", AuditCandidateID: "M-026", DepartmentGroup: "Social Welfare and Women Empowerment / 45", DepartmentSlug: "social-welfare", DemandNo: 45, Title: "Annan's Seer marriage-assistance scheme", RBEAmount: 812, HasRBE: true, TargetScope: "Eight-gram gold coin and silk saree for eligible brides", Geography: "Tamil Nadu", Type: "Marriage assistance", SpeechReference: "Para 50, p. 28"},
	{ID: "A-075", AuditCandidateID: "M-027", DepartmentGroup: "Social Welfare and Women Empowerment / 45", DepartmentSlug: "social-welfare", DemandNo: 45, Title: "Perunthalaivar Kamarajar Breakfast Scheme expansion", RBEAmount: 710, HasRBE: true, TargetScope: "Additional 15.14 lakh Classes VI-VIII students across 15,414 Government and Government-aided schools", Geography: "Tamil Nadu", Type: "School nutrition scheme", SpeechReference: "Para 51, pp. 28-29"},
	{ID: "A-076", AuditCandidateID: "M-030", DepartmentGroup: "Social Welfare and Women Empowerment / 45", DepartmentSlug: "social-welfare", DemandNo: 45, Title: "Construction of 500 Anganwadi centres", TargetScope: "500 centres with safe water, toilets and electricity during 2026-27", Geography: "Tamil Nadu; centre locations not stated", Type: "Early-childhood infrastructure", SpeechReference: "Para 53, pp. 29-30"},
	{ID: "A-077", AuditCandidateID: "M-031", DepartmentGroup: "Social Welfare and Women Empowerment / 45", DepartmentSlug: "social-welfare", DemandNo: 45, Title: "Transgender skills, credit and enterprise subsidy", TargetScope: "Skills, subsidy-linked credit and self-employment subsidy capped at Rs.50,000", Geography: "Tamil Nadu; five shelter-home and 15 short-stay districts not named", Type: "Livelihood support", SpeechReference: "Para 54, p. 30"},
	{ID: "A-078", AuditCandidateID: "M-034", DepartmentGroup: "Health and Family Welfare / 19", DepartmentSlug: "health", DemandNo: 19, Title: "Thai Maaman Thanga Mothiram newborn gold-ring scheme", RBEAmount: 560, HasRBE: true, TargetScope: "One-gram gold ring for every eligible newborn delivered in a Government hospital", Geography: "Tamil Nadu", Type: "Maternal and child health scheme", SpeechReference: "Para 56, p. 31"},
	{ID: "A-079", AuditCandidateID: "M-035", DepartmentGroup: "Health and Family Welfare / 19", DepartmentSlug: "health", DemandNo: 19, Title: "1,000 mobile geriatric treatment centres", RBEAmount: 33, HasRBE: true, TargetScope: "Phased rollout of 1,000 mobile teams serving every Village Panchayat", Geography: "Tamil Nadu; phased locations not stated", Type: "Geriatric health service", SpeechReference: "Para 57, pp. 31-32"},
	{ID: "A-080", AuditCandidateID: "M-036", DepartmentGroup: "Health and Family Welfare / 19", DepartmentSlug: "health", DemandNo: 19, Title: "Telemedicine hub-and-spoke network", RBEAmount: 18.5, HasRBE: true, TargetScope: "Initial five hubs and 200 spokes, progressively expanding to 1,000 hubs and spokes over five years", Geography: "Remote and rural Tamil Nadu; sites not stated", Type: "Digital health network", SpeechReference: "Para 59, p. 32"},
	{ID: "A-081", AuditCandidateID: "M-037", DepartmentGroup: "Health and Family Welfare / 19", DepartmentSlug: "health", DemandNo: 19, Title: "Additional medicines provision", RBEAmount: 100, HasRBE: true, TargetScope: "Incremental medicine allocation for NCD and cancer treatment", Geography: "Tamil Nadu", Type: "Medicine provision", SpeechReference: "Para 61, p. 33"},
	{ID: "A-082", AuditCandidateID: "M-038", DepartmentGroup: "Co-operation / 12", DepartmentSlug: "cooperation-food", DemandNo: 12, Title: "Co-operative crop-loan waiver", TotalProjectCost: 5932, HasTotalProjectCost: true, TargetScope: "Waiver ordered for 14.43 lakh eligible farmers", Geography: "Tamil Nadu", Type: "Debt waiver", SpeechReference: "Para 63, p. 34"},
	{ID: "A-083", AuditCandidateID: "M-039", DepartmentGroup: "Agriculture and Farmers Welfare / 5", DepartmentSlug: "agriculture", DemandNo: 5, Title: "Kuruvai Special Package", TotalProjectCost: 134, HasTotalProjectCost: true, TargetScope: "Cultivation support in delta and non-delta districts during Kar, Kuruvai and Sornavari seasons", Geography: "Delta and non-delta districts; districts not named", Type: "Agriculture package", SpeechReference: "Para 65, pp. 34-35"},
	{ID: "A-084", AuditCandidateID: "M-040", DepartmentGroup: "Animal Husbandry / 6", DepartmentSlug: "animal-husbandry", DemandNo: 6, Title: "Vetri Magalir Goat Rearing Scheme", RBEAmount: 110, HasRBE: true, TargetScope: "Five goats or sheep at 100 per cent subsidy for about 30,000 eligible people", Geography: "Rural Tamil Nadu; beneficiary locations not stated", Type: "Livestock livelihood scheme", SpeechReference: "Para 67, pp. 35-36"},
	{ID: "A-085", AuditCandidateID: "M-041", DepartmentGroup: "Animal Husbandry / 6", DepartmentSlug: "animal-husbandry", DemandNo: 6, Title: "Veterinary hospital buildings", TotalProjectCost: 47, HasTotalProjectCost: true, TargetScope: "41 new buildings required for veterinary hospitals", Geography: "Tamil Nadu; sites not stated", Type: "Veterinary infrastructure", SpeechReference: "Para 68, p. 36"},
	{ID: "A-086", AuditCandidateID: "M-044", DepartmentGroup: "Animal Husbandry / 6", DepartmentSlug: "animal-husbandry", DemandNo: 6, Title: "Kaalnadaigal Kaappom livestock insurance", RBEAmount: 31, HasRBE: true, TargetScope: "Financial protection against livestock mortality, disease and disaster", Geography: "Tamil Nadu", Type: "Livestock insurance", SpeechReference: "Para 69, p. 36"},
	{ID: "A-087", AuditCandidateID: "M-047", DepartmentGroup: "Fisheries and Fishermen Welfare / 7", DepartmentSlug: "fisheries", DemandNo: 7, Title: "Fishing lean-period assistance increase", RBEAmount: 135, HasRBE: true, TargetScope: "Rs.7,000 per family for 1.93 lakh traditional fishing families", Geography: "Tamil Nadu; beneficiary districts not stated", Type: "Fisherfolk welfare", SpeechReference: "Para 72, p. 38"},
	{ID: "A-088", AuditCandidateID: "M-049", DepartmentGroup: "Dairy Development / 8", DepartmentSlug: "animal-husbandry", DemandNo: 8, Title: "Free milch-cow distribution to women", RBEAmount: 57, HasRBE: true, TargetScope: "10,000 eligible women every year", Geography: "Rural Tamil Nadu; beneficiary districts not stated", Type: "Dairy livelihood scheme", SpeechReference: "Para 74, p. 38"},
	{ID: "A-089", AuditCandidateID: "M-056", DepartmentGroup: "Industries, Investment Promotion and Commerce / 27", DepartmentSlug: "industries", DemandNo: 27, Title: "SIPCOT industrial parks in backward districts", TotalProjectCost: 3200, HasTotalProjectCost: true, TargetScope: "District-specific industrial parks over five years", Geography: "Industrially backward districts; districts not named", Type: "Industrial infrastructure programme", SpeechReference: "Para 81, p. 41"},
	{ID: "A-090", AuditCandidateID: "M-058", DepartmentGroup: "MSME / 44", DepartmentSlug: "msme", DemandNo: 44, Title: "Tamil Nadu Women Entrepreneurs Empowerment Scheme", RBEAmount: 225, HasRBE: true, TargetScope: "Eligible women-led enterprises", Geography: "Tamil Nadu", Type: "Entrepreneurship support", SpeechReference: "Para 85, p. 43"},
	{ID: "A-091", AuditCandidateID: "M-059", DepartmentGroup: "MSME / 44", DepartmentSlug: "msme", DemandNo: 44, Title: "MSME Capital Subsidy Scheme", RBEAmount: 352, HasRBE: true, TargetScope: "Eligible micro, small and medium enterprises", Geography: "Tamil Nadu", Type: "Capital subsidy", SpeechReference: "Para 85, p. 43"},
	{ID: "A-092", AuditCandidateID: "M-060", DepartmentGroup: "MSME / 44", DepartmentSlug: "msme", DemandNo: 44, Title: "Green Steel Production Initiative", RBEAmount: 60, HasRBE: true, TotalProjectCost: 300, HasTotalProjectCost: true, TargetScope: "Environmentally sustainable steel rolling mills over five years", Geography: "Tamil Nadu; project locations not stated", Type: "Industrial transition programme", SpeechReference: "Para 86, p. 43"},
	{ID: "A-093", AuditCandidateID: "M-063", DepartmentGroup: "Khadi, Village Industries and Handicrafts / 18", DepartmentSlug: "handlooms", DemandNo: 18, Title: "Tamil Nadu Palmyra Development Corporation", RBEAmount: 16, HasRBE: true, TargetScope: "Neera, palm jaggery and value-added palmyra product support", Geography: "Tamil Nadu", Type: "Sector development corporation", SpeechReference: "Para 90, p. 45"},
	{ID: "A-094", AuditCandidateID: "M-066", DepartmentGroup: "Energy / 14", DepartmentSlug: "energy", DemandNo: 14, Title: "Chennai ultra-high-voltage transmission strengthening", TotalProjectCost: 1390, HasTotalProjectCost: true, TargetScope: "Ultra-high-voltage transmission capacity", Geography: "Chennai and surrounding areas; administrative districts not stated", Type: "Transmission project", SpeechReference: "Para 99, pp. 49-50"},
	{ID: "A-095", AuditCandidateID: "M-067", DepartmentGroup: "Energy / 14", DepartmentSlug: "energy", DemandNo: 14, Title: "Green Energy Corridor Phase II", TotalProjectCost: 1187, HasTotalProjectCost: true, TargetScope: "Renewable-energy evacuation from southern Tamil Nadu", Geography: "Southern Tamil Nadu; districts not stated", Type: "Transmission project", SpeechReference: "Para 99, pp. 49-50"},
	{ID: "A-096", AuditCandidateID: "M-068", DepartmentGroup: "Energy / 14", DepartmentSlug: "energy", DemandNo: 14, Title: "Green Energy Corridor Phase III", TotalProjectCost: 6884, HasTotalProjectCost: true, TargetScope: "Proposed 11,760 MW renewable-energy evacuation capacity", Geography: "Tamil Nadu; alignment not stated", Type: "Proposed transmission project", SpeechReference: "Para 99, pp. 49-50"},
	{ID: "A-097", AuditCandidateID: "M-069", DepartmentGroup: "Energy / 14", DepartmentSlug: "energy", DemandNo: 14, Title: "Construction of 178 substations", TotalProjectCost: 1543, HasTotalProjectCost: true, TargetScope: "178 new substations", Geography: "Tamil Nadu; sites not stated", Type: "Distribution infrastructure", SpeechReference: "Para 100, p. 50"},
	{ID: "A-098", AuditCandidateID: "M-070", DepartmentGroup: "Energy / 14", DepartmentSlug: "energy", DemandNo: 14, Title: "Replacement of 40,000 distribution transformers", TotalProjectCost: 2000, HasTotalProjectCost: true, TargetScope: "Phased replacement of 40,000 old transformers", Geography: "Tamil Nadu; sites not stated", Type: "Distribution infrastructure", SpeechReference: "Para 100, p. 50"},
	{ID: "A-099", AuditCandidateID: "M-071", DepartmentGroup: "Energy / 14", DepartmentSlug: "energy", DemandNo: 14, Title: "20,000 public EV charging stations", RBEAmount: 50, HasRBE: true, TargetScope: "20,000 public charging stations under PPP over five years", Geography: "Tamil Nadu; sites not stated", Type: "EV charging programme", SpeechReference: "Para 100, p. 50"},
	{ID: "A-100", AuditCandidateID: "M-073", DepartmentGroup: "Energy / 14", DepartmentSlug: "energy", DemandNo: 14, Title: "Enhanced free-power entitlement provision", RBEAmount: 1545, HasRBE: true, TargetScope: "Increase from 100 to 200 free units for eligible domestic consumers", Geography: "Tamil Nadu", Type: "Consumer subsidy component", SpeechReference: "Para 101, p. 50"},
	{ID: "A-101", AuditCandidateID: "M-074", DepartmentGroup: "Energy / 14", DepartmentSlug: "energy", DemandNo: 14, Title: "Electricity consumer subsidy", RBEAmount: 18860, HasRBE: true, TargetScope: "Subsidies for eligible domestic, agricultural and other electricity consumers", Geography: "Tamil Nadu", Type: "Consumer subsidy", SpeechReference: "Para 101, pp. 50-51"},
	{ID: "A-102", AuditCandidateID: "M-075", DepartmentGroup: "Energy / 14", DepartmentSlug: "energy", DemandNo: 14, Title: "TANGEDCO compensation", RBEAmount: 5000, HasRBE: true, TargetScope: "Compensation to Tamil Nadu Generation and Distribution Corporation", Geography: "Tamil Nadu", Type: "Utility compensation", SpeechReference: "Para 101, pp. 50-51"},
	{ID: "A-103", AuditCandidateID: "M-076", DepartmentGroup: "Housing and Urban Development / 26", DepartmentSlug: "housing-urban", DemandNo: 26, Title: "SPEED planning-approval reform", RBEAmount: 40, HasRBE: true, TargetScope: "AI-enabled single planning-permission platform integrating CMDA, DTCP and local bodies", Geography: "Tamil Nadu", Type: "Digital planning reform", SpeechReference: "Para 103, pp. 51-52"},
	{ID: "A-104", AuditCandidateID: "M-077", DepartmentGroup: "Housing and Urban Development / 26", DepartmentSlug: "housing-urban", DemandNo: 26, Title: "Urban tenement construction programme", RBEAmount: 1253, HasRBE: true, TargetScope: "Complete 24,131 multi-storey tenements and commence another 14,194 during 2026-27", Geography: "Urban Tamil Nadu; project locations not stated", Type: "Urban housing programme", SpeechReference: "Para 104, p. 52"},
	{ID: "A-105", AuditCandidateID: "M-078", DepartmentGroup: "Municipal Administration and Water Supply / 34", DepartmentSlug: "municipal-admin", DemandNo: 34, Title: "Chief Minister's Integrated Urban Development Mission", RBEAmount: 2117, HasRBE: true, TargetScope: "Integrated urban infrastructure and services in urban local bodies", Geography: "Urban Tamil Nadu; local-body split not stated", Type: "Urban development mission", SpeechReference: "Para 107, pp. 53-54"},
	{ID: "A-106", AuditCandidateID: "M-082", DepartmentGroup: "Municipal Administration and Water Supply / 34", DepartmentSlug: "municipal-admin", DemandNo: 34, Title: "Cooum and Adyar restoration feasibility and DPR", TargetScope: "Global tender, Detailed Feasibility Report and Detailed Project Report for river restoration", Geography: "Cooum and Adyar rivers, Chennai; district footprint not stated", Type: "River restoration planning", SpeechReference: "Para 112, pp. 56-57"},
	{ID: "A-107", AuditCandidateID: "M-083", DepartmentGroup: "Highways and Minor Ports / 21", DepartmentSlug: "highways", DemandNo: 21, Title: "Comprehensive Road Infrastructure Development Programme", RBEAmount: 9300, HasRBE: true, TargetScope: "State highways, bypasses, safety works, bridges, district-road upgrades and riding-quality improvements", Geography: "Tamil Nadu; project split not stated", Type: "Road infrastructure programme", SpeechReference: "Para 114, pp. 57-58"},
	{ID: "A-108", AuditCandidateID: "M-084", DepartmentGroup: "Highways and Minor Ports / 21", DepartmentSlug: "highways", DemandNo: 21, Title: "Safe Roads Mission", TargetScope: "Road design, construction, maintenance, AI enforcement, patrols and trauma care", Geography: "Tamil Nadu", Type: "Road safety mission", SpeechReference: "Para 115, p. 58"},
	{ID: "A-109", AuditCandidateID: "M-087", DepartmentGroup: "Water Resources / 40", DepartmentSlug: "water-resources", DemandNo: 40, Title: "Cauvery-Vaigai-Gundar river-linking project", RBEAmount: 150, HasRBE: true, TargetScope: "Initial allocation to commence the project during 2026-27", Geography: "Cauvery-Vaigai-Gundar corridor; district footprint not stated", Type: "River-linking project", SpeechReference: "Para 123, pp. 61-62"},
	{ID: "A-110", AuditCandidateID: "M-088", DepartmentGroup: "Water Resources / 40", DepartmentSlug: "water-resources", DemandNo: 40, Title: "DPRs for three additional river-linking projects", RBEAmount: 50, HasRBE: true, TargetScope: "Pennaiyar-Cheyyar, Pennaiyar-Palar and Thamirabarani-Vaippar DPRs", Geography: "River corridors; district footprints not stated", Type: "River-linking planning", SpeechReference: "Para 123, pp. 61-62"},
	{ID: "A-111", AuditCandidateID: "M-089", DepartmentGroup: "Water Resources / 40", DepartmentSlug: "water-resources", DemandNo: 40, Title: "River-pollution restoration feasibility studies", RBEAmount: 25, HasRBE: true, TargetScope: "Preliminary and feasibility studies for Cauvery, Vaigai and Thamirabarani restoration", Geography: "Cauvery, Vaigai and Thamirabarani corridors; district footprints not stated", Type: "River restoration planning", SpeechReference: "Para 124, p. 62"},
	{ID: "A-112", AuditCandidateID: "M-092", DepartmentGroup: "Rural Development and Panchayat Raj / 42", DepartmentSlug: "rural-development", DemandNo: 42, Title: "Vetri 150 additional rural-employment days", RBEAmount: 100, HasRBE: true, TargetScope: "Additional 25 days for eligible vulnerable households completing 125 days of work", Geography: "Rural Tamil Nadu", Type: "Employment guarantee extension", SpeechReference: "Para 136, pp. 67-68"},
	{ID: "A-113", AuditCandidateID: "M-093", DepartmentGroup: "Rural Development and Panchayat Raj / 42", DepartmentSlug: "rural-development", DemandNo: 42, Title: "SHG enterprise subsidy and annual credit target", TargetScope: "Investment subsidy of Rs.5 lakh for qualifying SHG enterprises and Rs.38,000 crore Annual Credit Plan target", Geography: "Tamil Nadu", Type: "SHG enterprise finance", SpeechReference: "Para 137, p. 68"},
	{ID: "A-114", AuditCandidateID: "M-095", DepartmentGroup: "Food and Consumer Protection / 13", DepartmentSlug: "cooperation-food", DemandNo: 13, Title: "Packaged wheat-flour PDS pilot", RBEAmount: 18, HasRBE: true, TargetScope: "Pilot supply of packaged wheat flour through the Public Distribution System", Geography: "Tamil Nadu; pilot locations not stated", Type: "PDS pilot", SpeechReference: "Para 141, p. 69"},
	{ID: "A-115", AuditCandidateID: "M-096", DepartmentGroup: "Police / 22", DepartmentSlug: "home", DemandNo: 22, Title: "Singapenn Special Task Force", RBEAmount: 354, HasRBE: true, TargetScope: "Women-centric policing, emergency response and proactive prevention", Geography: "Tamil Nadu", Type: "Women's safety initiative", SpeechReference: "Para 143, pp. 69-70"},
	{ID: "A-116", AuditCandidateID: "M-097", DepartmentGroup: "Police / 22", DepartmentSlug: "home", DemandNo: 22, Title: "STING anti-narcotics units", TargetScope: "65 units: one in each of 37 districts and 28 in urban areas", Geography: "37 districts and 28 urban areas; individual units not named", Type: "Anti-narcotics enforcement", SpeechReference: "Para 144, p. 70"},
	{ID: "A-117", AuditCandidateID: "M-098", DepartmentGroup: "Police / 22", DepartmentSlug: "home", DemandNo: 22, Title: "Drug rehabilitation fund", RBEAmount: 70, HasRBE: true, TargetScope: "Rehabilitation for people seeking help with drug and substance abuse", Geography: "Tamil Nadu", Type: "Rehabilitation fund", SpeechReference: "Para 145, p. 70"},
	{ID: "A-118", AuditCandidateID: "M-099", DepartmentGroup: "Police / 22", DepartmentSlug: "home", DemandNo: 22, Title: "Chief Minister's Accident Relief Fund provision", RBEAmount: 200, HasRBE: true, TargetScope: "Accident-relief fund provision", Geography: "Tamil Nadu", Type: "Road-accident relief", SpeechReference: "Para 146, p. 71"},
	{ID: "A-119", AuditCandidateID: "M-100", DepartmentGroup: "Police / 22", DepartmentSlug: "home", DemandNo: 22, Title: "Road Safety Fund provision", RBEAmount: 130, HasRBE: true, TargetScope: "Road-safety works during 2026-27", Geography: "Tamil Nadu", Type: "Road safety provision", SpeechReference: "Para 146, p. 71"},
	{ID: "A-120", AuditCandidateID: "M-102", DepartmentGroup: "Human Resources Management / 35", DepartmentSlug: "hr-management", DemandNo: 35, Title: "Annual Government recruitment planner", TargetScope: "Annual planner published by all recruitment agencies", Geography: "Government-wide", Type: "Recruitment transparency reform", SpeechReference: "Para 152, p. 73"},
	{ID: "A-121", AuditCandidateID: "M-107", DepartmentGroup: "Tourism - Art and Culture / 29", DepartmentSlug: "tourism-culture", DemandNo: 29, Title: "Tamil Nadu Eco-Tourism Mission", RBEAmount: 25, HasRBE: true, TargetScope: "Nature circuits, trekking, safaris, birding, boating, eco-stays and visitor centres with community participation", Geography: "Tamil Nadu; destinations not stated", Type: "Eco-tourism mission", SpeechReference: "Para 169, p. 81"},
}

func materializedBudgetP0AnnouncementSeeds() []budgetAnnouncementSeed {
	seeds := make([]budgetAnnouncementSeed, 0, len(budgetP0AnnouncementSeeds))
	for _, row := range budgetP0AnnouncementSeeds {
		status := "Announced"
		if row.HasRBE {
			status = "Budgeted"
		}
		seeds = append(seeds, budgetAnnouncementSeed{
			ID: row.ID, DepartmentGroup: row.DepartmentGroup, DepartmentSlug: row.DepartmentSlug, DemandNo: row.DemandNo,
			Title: row.Title, RBEAmount: row.RBEAmount, HasRBE: row.HasRBE,
			TotalProjectCost: row.TotalProjectCost, HasTotalProjectCost: row.HasTotalProjectCost,
			TargetScope: row.TargetScope, Geography: row.Geography, Type: row.Type, InitialStatus: status,
			TrackingFields:  "Sanction, implementing agency, beneficiary or asset target, geography, release, expenditure, milestone and outcome",
			SpeechReference: row.SpeechReference, URL: rbeSpeechURL,
		})
	}
	return seeds
}

func budgetAnnouncementAuditCandidateFor(registryID string) (string, string) {
	for _, row := range budgetP0AnnouncementSeeds {
		if row.ID == registryID {
			return row.AuditCandidateID, "P0"
		}
	}
	switch registryID {
	case "A-007-B":
		return "M-003", "P0"
	case "A-055-B":
		return "M-105", "P0"
	case "A-056-B":
		return "M-106", "P0"
	case "A-038-B":
		return "M-112", "P0"
	default:
		return "", ""
	}
}

func budgetAnnouncementP0AuditFor(a budgetAnnouncementSeed) (budgetAnnouncementAuditMetadata, bool) {
	candidateID, priority := budgetAnnouncementAuditCandidateFor(a.ID)
	if candidateID == "" || priority != "P0" || len(a.ID) != 5 {
		return budgetAnnouncementAuditMetadata{}, false
	}
	m := budgetAnnouncementAuditMetadata{
		AmountType: "not_stated", AmountPurpose: a.Title, FundingSource: "not_stated", FundingStatus: "not_stated",
		ProgrammePeriod: transparencyFY, ReconciliationStatus: "aligned", ComponentType: "primary",
		AuditCandidateID: candidateID, CurationPriority: priority,
	}
	if a.HasRBE {
		m.AmountType, m.FundingSource, m.FundingStatus = "current_year_rbe", "state_rbe", "confirmed"
		m.CurrentYearProvision = ptr(a.RBEAmount)
	}
	if a.HasTotalProjectCost {
		m.AmountType, m.FundingSource, m.FundingStatus = "programme_total", "not_stated", "published_estimate"
		m.CurrentYearProvision = nil
	}
	switch a.ID {
	case "A-064":
		m.AmountType, m.FundingSource, m.FundingStatus = "estimated_cost", "state_rbe", "published_estimate"
		m.CurrentYearProvision = nil
		m.ReconciliationNote = "The speech calls Rs.131 crore an estimated cost for 362 students; it is not treated as a separately verified current-year provision."
	case "A-082":
		m.AmountType, m.FundingSource, m.FundingStatus = "waiver_amount", "cooperative_loan_waiver", "ordered"
		m.ReconciliationStatus = "not_current_year_rbe"
		m.ReconciliationNote = "Rs.5,932 crore is the crop-loan waiver amount ordered for eligible farmers, not a standalone 2026-27 demand provision."
	case "A-083":
		m.AmountType, m.FundingSource, m.FundingStatus = "sanctioned_package_outlay", "state_government", "sanctioned"
		m.ReconciliationStatus = "not_current_year_rbe"
		m.ReconciliationNote = "Rs.134 crore is the sanctioned Kuruvai package outlay; the speech does not identify a separate current-year demand-book provision."
	case "A-085":
		m.AmountType, m.FundingSource, m.FundingStatus = "estimated_project_cost", "not_stated", "published_estimate"
		m.ReconciliationNote = "Rs.47 crore is the estimated cost for 41 new veterinary-hospital buildings, not a published district allocation."
	case "A-089":
		m.AmountType, m.FundingSource, m.FundingStatus, m.ProgrammePeriod = "five_year_estimated_cost", "sipcot", "programme_estimate", "five years"
		m.ReconciliationStatus = "not_current_year_rbe"
		m.ReconciliationNote = "Rs.3,200 crore is an approximate five-year programme cost; no 2026-27 provision or district split is stated."
	case "A-092":
		m.AmountType, m.FundingSource, m.FundingStatus, m.ProgrammePeriod = "current_year_rbe_with_programme_total", "state_rbe", "confirmed", "2026-27 within a five-year programme"
		m.CurrentYearProvision = ptr(60)
		m.ReconciliationNote = "Rs.60 crore is the 2026-27 provision within a Rs.300 crore five-year programme; the two figures are not additive."
	case "A-094", "A-095", "A-097", "A-098":
		m.AmountType, m.FundingSource, m.FundingStatus = "estimated_project_cost", "not_stated", "published_estimate"
		m.ReconciliationStatus = "not_current_year_rbe"
	case "A-096":
		m.AmountType, m.FundingSource, m.FundingStatus = "project_value_funding_sought", "funding_to_be_secured", "funding_sought"
		m.ReconciliationStatus = "not_current_year_rbe"
		m.ReconciliationNote = "The speech says steps will be taken to secure financial assistance for the Rs.6,884 crore project; it is not confirmed current-year State funding."
	case "A-099":
		m.ProgrammePeriod = "2026-27 within a five-year PPP programme"
		m.ReconciliationNote = "Rs.50 crore is the current-year allocation for a five-year PPP rollout of 20,000 charging stations."
	case "A-100":
		m.NonAdditive, m.ParentRegistryID, m.ComponentType = true, "A-101", "component"
		m.ReconciliationStatus = "non_additive"
		m.ReconciliationNote = "The Rs.1,545 crore enhancement is a component within the broader electricity-consumer subsidy provision and must not be added to A-101."
	case "A-113":
		m.AmountType, m.FundingSource, m.FundingStatus = "subsidy_cap_and_credit_target", "bank_credit_and_state_subsidy", "target_not_state_rbe"
		m.ReconciliationStatus = "not_current_year_rbe"
		m.ReconciliationNote = "Rs.5 lakh is a per-enterprise subsidy cap and Rs.38,000 crore is an Annual Credit Plan lending target; neither is recorded as a State budget provision."
	}
	return m, true
}
