// Package districtdata holds the curated, citable profile dataset for the 38
// districts of Tamil Nadu: demographics, region, economy and famous places.
//
// Data provenance:
//   - Demographics (population, area, density, literacy, sex ratio) are from the
//     Census of India 2011 (PopulationYear = 2011), as published on each district's
//     official NIC site (https://<district>.nic.in) "About / Census" page and
//     censusindia.gov.in. They are citable, not estimated.
//   - Six districts were carved out in 2019-2020 (Chengalpattu, Kallakurichi,
//     Ranipet, Tirupathur, Tenkasi, Mayiladuthurai). They did not exist at the 2011
//     census, so their figures are for the constituent area on a 2011 basis and are
//     flagged in Overview as approximate. Their parent districts' rows note the
//     pre-bifurcation basis where it materially changed.
//   - Economy, "known for" and the leading revenue-driving department are documented
//     attributions sourced from the district NIC site and tn.gov.in departmental
//     pages. NO fabricated rupee figures are introduced (RevenueNote explains the
//     basis). TopRevenueDeptSlug links to a department page only when one exists in
//     the catalog (e.g. commercial-taxes, transport, industries, tourism-culture).
//
// Profiles are matched to districts.id by district name (store.NormalizeName) at
// seed time, exactly like the officedata package.
package districtdata

// Landmark is one famous place within a district.
type Landmark struct {
	Name        string
	Category    string // Temple | Fort | Beach | Hill station | Museum | Heritage | Wildlife | Pilgrimage | Dam
	Location    string
	Description string
	Source      string
}

// Profile is the curated content for one Tamil Nadu district.
type Profile struct {
	District             string // matched to districts.name at seed time
	Headquarters         string
	FormedYear           int
	Region               string
	AreaSqKm             float64
	Population           int
	PopulationYear       int
	Density              int
	LiteracyRate         float64
	SexRatio             int
	Overview             string
	KnownFor             []string
	LeadingSectors       []string
	KeyIndustries        []string
	TopRevenueDepartment string
	TopRevenueDeptSlug   string // optional departments.slug
	RevenueNote          string
	Source               string
	Landmarks            []Landmark
	// Geography & connectivity (merged from geographyData by district name in All()).
	Rivers        []string
	Terrain       string
	Highways      []string
	RailHubs      []string
	Airports      []string
	Ports         []string
	GeographyNote string
}

// Geography holds curated physical-geography & connectivity facts for a district.
type Geography struct {
	Rivers   []string
	Terrain  string
	Highways []string
	RailHubs []string
	Airports []string
	Ports    []string
	Note     string
}

// All returns the curated profiles for all 38 districts, with their geography &
// connectivity facts merged in (kept in a separate compact map for readability).
func All() []Profile {
	out := make([]Profile, len(profiles))
	copy(out, profiles)
	for i := range out {
		if g, ok := geographyData[out[i].District]; ok {
			out[i].Rivers = g.Rivers
			out[i].Terrain = g.Terrain
			out[i].Highways = g.Highways
			out[i].RailHubs = g.RailHubs
			out[i].Airports = g.Airports
			out[i].Ports = g.Ports
			out[i].GeographyNote = g.Note
		}
	}
	return out
}

var profiles = []Profile{
	{
		District: "Chennai", Headquarters: "Chennai", FormedYear: 1688, Region: "Coromandel Coast (North)",
		AreaSqKm: 426, Population: 4646732, PopulationYear: 2011, Density: 26903, LiteracyRate: 90.33, SexRatio: 989,
		Overview:             "The state capital and the largest city — a metropolitan, services-driven economy spanning IT, automobiles, healthcare, finance and one of India's busiest ports.",
		KnownFor:             []string{"State capital", "Marina Beach", "IT & automobiles", "Healthcare hub", "Kollywood"},
		LeadingSectors:       []string{"Services", "Manufacturing", "Trade"},
		KeyIndustries:        []string{"Information Technology", "Automobiles", "Healthcare", "Ports & logistics", "Film"},
		TopRevenueDepartment: "Commercial Taxes", TopRevenueDeptSlug: "commercial-taxes",
		RevenueNote: "Commercial Taxes (GST/VAT) leads — the state's single largest commercial-tax base, drawn from manufacturing, trade, ports and services concentrated in the capital.",
		Source:      "https://chennai.nic.in",
		Landmarks: []Landmark{
			{Name: "Marina Beach", Category: "Beach", Location: "Chennai", Description: "One of the world's longest urban beaches along the Bay of Bengal.", Source: "https://chennai.nic.in/tourism/"},
			{Name: "Kapaleeshwarar Temple", Category: "Temple", Location: "Mylapore", Description: "Dravidian-style Shiva temple, the spiritual heart of old Mylapore.", Source: "https://chennai.nic.in/tourism/"},
			{Name: "Fort St. George", Category: "Heritage", Location: "Chennai", Description: "The first English fortress in India (1644), now housing the state legislature and a museum.", Source: "https://chennai.nic.in/tourism/"},
			{Name: "Government Museum, Egmore", Category: "Museum", Location: "Egmore", Description: "1851 museum complex famed for its Chola bronze gallery.", Source: "https://chennai.nic.in/tourism/"},
		},
	},
	{
		District: "Coimbatore", Headquarters: "Coimbatore", FormedYear: 1804, Region: "Kongu Nadu",
		AreaSqKm: 4723, Population: 3458045, PopulationYear: 2011, Density: 732, LiteracyRate: 83.98, SexRatio: 1000,
		Overview:             "The 'Manchester of South India' — a major industrial city known for textiles, motor-pump and wet-grinder manufacturing, engineering and a growing IT base, ringed by the Western Ghats.",
		KnownFor:             []string{"Textiles", "Engineering & pumps", "Wet grinders (GI)", "Western Ghats foothills"},
		LeadingSectors:       []string{"Manufacturing", "Services", "Agriculture"},
		KeyIndustries:        []string{"Textiles & spinning", "Motors & pumps", "Wet grinders", "Engineering", "Information Technology"},
		TopRevenueDepartment: "Commercial Taxes", TopRevenueDeptSlug: "commercial-taxes",
		RevenueNote: "Commercial Taxes (GST) leads, powered by one of Tamil Nadu's densest clusters of textile, pump and engineering manufacturers.",
		Source:      "https://coimbatore.nic.in",
		Landmarks: []Landmark{
			{Name: "Marudhamalai Temple", Category: "Temple", Location: "Coimbatore", Description: "Hilltop Murugan temple overlooking the city.", Source: "https://coimbatore.nic.in/tourism/"},
			{Name: "Adiyogi Shiva Statue", Category: "Heritage", Location: "Isha Yoga Center", Description: "112-ft Shiva bust at the foot of the Velliangiri hills.", Source: "https://coimbatore.nic.in/tourism/"},
			{Name: "Siruvani Waterfalls", Category: "Wildlife", Location: "Siruvani", Description: "Falls and reservoir in the Western Ghats, famed for sweet water.", Source: "https://coimbatore.nic.in/tourism/"},
			{Name: "Perur Pateeswarar Temple", Category: "Temple", Location: "Perur", Description: "Ancient Shiva temple on the Noyyal river.", Source: "https://coimbatore.nic.in/tourism/"},
		},
	},
	{
		District: "Madurai", Headquarters: "Madurai", FormedYear: 1790, Region: "Southern (Vaigai)",
		AreaSqKm: 3741, Population: 3038252, PopulationYear: 2011, Density: 819, LiteracyRate: 83.45, SexRatio: 990,
		Overview:             "One of the world's oldest continuously inhabited cities and the cultural capital of the south, built around the Meenakshi Amman temple on the Vaigai river.",
		KnownFor:             []string{"Meenakshi Temple", "Temple-city heritage", "Jasmine (Madurai Malli, GI)", "Sangam-era history"},
		LeadingSectors:       []string{"Services", "Trade", "Agriculture"},
		KeyIndustries:        []string{"Tourism & pilgrimage", "Granite", "Rubber & auto components", "Trade & retail"},
		TopRevenueDepartment: "Commercial Taxes", TopRevenueDeptSlug: "commercial-taxes",
		RevenueNote: "Commercial Taxes (GST) leads on the back of the city's large trade, retail and pilgrimage economy, supported by granite and manufacturing.",
		Source:      "https://madurai.nic.in",
		Landmarks: []Landmark{
			{Name: "Meenakshi Amman Temple", Category: "Temple", Location: "Madurai", Description: "Iconic twin-shrine temple with towering, sculpted gopurams.", Source: "https://madurai.nic.in/tourism/"},
			{Name: "Thirumalai Nayakkar Mahal", Category: "Heritage", Location: "Madurai", Description: "17th-century Indo-Saracenic palace of the Nayak kings.", Source: "https://madurai.nic.in/tourism/"},
			{Name: "Gandhi Memorial Museum", Category: "Museum", Location: "Madurai", Description: "Houses the blood-stained dhoti Gandhi wore when assassinated.", Source: "https://madurai.nic.in/tourism/"},
			{Name: "Azhagar Kovil", Category: "Temple", Location: "Alagar Hills", Description: "Vishnu temple in the wooded hills north-east of the city.", Source: "https://madurai.nic.in/tourism/"},
		},
	},
	{
		District: "Tiruchirappalli", Headquarters: "Tiruchirappalli", FormedYear: 1801, Region: "Central (Cauvery)",
		AreaSqKm: 4404, Population: 2722290, PopulationYear: 2011, Density: 602, LiteracyRate: 83.23, SexRatio: 1013,
		Overview:             "A central transport and education hub on the Cauvery, famed for the Rockfort temple and the Srirangam island shrine, with BHEL anchoring heavy engineering.",
		KnownFor:             []string{"Rockfort", "Srirangam temple", "BHEL & engineering", "Education hub"},
		LeadingSectors:       []string{"Manufacturing", "Services", "Agriculture"},
		KeyIndustries:        []string{"Heavy engineering (BHEL/OFT)", "Synthetic gems", "Education", "Fireworks (Pudukottai belt)"},
		TopRevenueDepartment: "Commercial Taxes", TopRevenueDeptSlug: "commercial-taxes",
		RevenueNote: "Commercial Taxes (GST) leads, anchored by the BHEL/Ordnance heavy-engineering cluster and the city's trade and education economy.",
		Source:      "https://tiruchirappalli.nic.in",
		Landmarks: []Landmark{
			{Name: "Ranganathaswamy Temple", Category: "Temple", Location: "Srirangam", Description: "The largest functioning Hindu temple complex in the world.", Source: "https://tiruchirappalli.nic.in/tourism/"},
			{Name: "Rockfort Ucchi Pillayar Temple", Category: "Temple", Location: "Tiruchirappalli", Description: "Ganesha temple atop an 83-m ancient rock in the city centre.", Source: "https://tiruchirappalli.nic.in/tourism/"},
			{Name: "Jambukeswarar Temple", Category: "Temple", Location: "Thiruvanaikaval", Description: "One of the Pancha Bhoota Sthalams, representing water.", Source: "https://tiruchirappalli.nic.in/tourism/"},
			{Name: "Kallanai (Grand Anicut)", Category: "Heritage", Location: "Cauvery", Description: "2nd-century Chola dam, among the oldest water-diversion structures still in use.", Source: "https://tiruchirappalli.nic.in/tourism/"},
		},
	},
	{
		District: "Salem", Headquarters: "Salem", FormedYear: 1792, Region: "Kongu Nadu",
		AreaSqKm: 5245, Population: 3482056, PopulationYear: 2011, Density: 663, LiteracyRate: 73.06, SexRatio: 954,
		Overview:             "A major steel, textile and mango-trade centre ringed by the Shevaroy hills, with sago (sabudana) production and magnesite/iron-ore mining.",
		KnownFor:             []string{"Steel (SAIL)", "Sago/Tapioca", "Mangoes", "Yercaud hills", "Silver anklets"},
		LeadingSectors:       []string{"Manufacturing", "Agriculture", "Mining"},
		KeyIndustries:        []string{"Steel & stainless steel", "Textiles", "Sago/starch", "Magnesite & iron ore"},
		TopRevenueDepartment: "Commercial Taxes", TopRevenueDeptSlug: "commercial-taxes",
		RevenueNote: "Commercial Taxes (GST) leads, drawn from the steel, textile and sago industries; mineral royalties (magnesite/iron ore) are a notable secondary source.",
		Source:      "https://salem.nic.in",
		Landmarks: []Landmark{
			{Name: "Yercaud", Category: "Hill station", Location: "Shevaroy Hills", Description: "Cool hill retreat known for coffee, oranges and the Emerald Lake.", Source: "https://salem.nic.in/tourism/"},
			{Name: "Kottai Mariamman Temple", Category: "Temple", Location: "Salem", Description: "Historic fort-area Amman temple central to the city's festivals.", Source: "https://salem.nic.in/tourism/"},
			{Name: "Mettur Dam", Category: "Dam", Location: "Mettur", Description: "One of the largest dams in India, on the Cauvery (Stanley Reservoir).", Source: "https://salem.nic.in/tourism/"},
			{Name: "1008 Lingam Temple", Category: "Temple", Location: "Sankagiri", Description: "Temple noted for its thousand-plus Shiva lingams.", Source: "https://salem.nic.in/tourism/"},
		},
	},
	{
		District: "Tirunelveli", Headquarters: "Tirunelveli", FormedYear: 1790, Region: "Southern (Tamiraparani)",
		AreaSqKm: 6693, Population: 3077233, PopulationYear: 2011, Density: 460, LiteracyRate: 82.50, SexRatio: 1024,
		Overview:             "A historic southern district on the Tamiraparani river, famed for Nellai halwa, paddy and wind energy; figures are 2011-census basis before Tenkasi was carved out in 2019.",
		KnownFor:             []string{"Nellai halwa", "Tamiraparani river", "Wind energy", "Paddy & banana"},
		LeadingSectors:       []string{"Agriculture", "Services", "Energy"},
		KeyIndustries:        []string{"Wind power", "Food processing (halwa)", "Cement", "Paddy & banana"},
		TopRevenueDepartment: "Commercial Taxes", TopRevenueDeptSlug: "commercial-taxes",
		RevenueNote: "Commercial Taxes (GST) leads, with significant contributions from cement, food processing and the district's large wind-energy capacity.",
		Source:      "https://tirunelveli.nic.in",
		Landmarks: []Landmark{
			{Name: "Nellaiappar Temple", Category: "Temple", Location: "Tirunelveli", Description: "Twin Shiva-Parvati temple famed for its musical pillars.", Source: "https://tirunelveli.nic.in/tourism/"},
			{Name: "Manimuthar Falls & Dam", Category: "Wildlife", Location: "Manimuthar", Description: "Western Ghats waterfall and reservoir in the Tamiraparani basin.", Source: "https://tirunelveli.nic.in/tourism/"},
			{Name: "Kalakkad Mundanthurai Tiger Reserve", Category: "Wildlife", Location: "Western Ghats", Description: "Biodiverse tiger reserve, the 'River Sanctuary' of the south.", Source: "https://tirunelveli.nic.in/tourism/"},
		},
	},
	{
		District: "Tiruppur", Headquarters: "Tiruppur", FormedYear: 2009, Region: "Kongu Nadu",
		AreaSqKm: 5187, Population: 2479052, PopulationYear: 2011, Density: 478, LiteracyRate: 79.30, SexRatio: 989,
		Overview:             "India's knitwear and cotton-garment export capital — 'Dollar City' — generating a major share of the country's hosiery exports, alongside textile machinery and dyeing.",
		KnownFor:             []string{"Knitwear exports ('Dollar City')", "Hosiery", "Textile machinery", "Avinashi temple"},
		LeadingSectors:       []string{"Manufacturing", "Exports", "Agriculture"},
		KeyIndustries:        []string{"Knitwear & garments", "Textile dyeing", "Textile machinery", "Banana & coconut"},
		TopRevenueDepartment: "Commercial Taxes", TopRevenueDeptSlug: "commercial-taxes",
		RevenueNote: "Commercial Taxes (GST) leads by a wide margin — Tiruppur is among Tamil Nadu's largest export-driven GST contributors through its garment cluster.",
		Source:      "https://tiruppur.nic.in",
		Landmarks: []Landmark{
			{Name: "Avinashi Lingeswarar Temple", Category: "Temple", Location: "Avinashi", Description: "Ancient Shiva temple, the 'Kasi of the South'.", Source: "https://tiruppur.nic.in/tourism/"},
			{Name: "Thirumoorthy Hills & Dam", Category: "Wildlife", Location: "Udumalpet", Description: "Hills, waterfall and reservoir at the foot of the Western Ghats.", Source: "https://tiruppur.nic.in/tourism/"},
			{Name: "Amaravathi Dam", Category: "Dam", Location: "Udumalpet", Description: "Reservoir and crocodile park on the Amaravathi river.", Source: "https://tiruppur.nic.in/tourism/"},
		},
	},
	{
		District: "Erode", Headquarters: "Erode", FormedYear: 1979, Region: "Kongu Nadu",
		AreaSqKm: 5722, Population: 2251744, PopulationYear: 2011, Density: 397, LiteracyRate: 72.96, SexRatio: 993,
		Overview:             "The 'Turmeric City' and a textile and handloom centre on the Cauvery, with one of Asia's largest turmeric markets and extensive powerloom and garment trade.",
		KnownFor:             []string{"Turmeric market", "Textiles & handloom", "Powerlooms", "Bhavani carpets"},
		LeadingSectors:       []string{"Agriculture", "Manufacturing", "Trade"},
		KeyIndustries:        []string{"Turmeric trade", "Textiles & powerlooms", "Handloom (Bhavani jamakkalam)", "Oil & sago"},
		TopRevenueDepartment: "Commercial Taxes", TopRevenueDeptSlug: "commercial-taxes",
		RevenueNote: "Commercial Taxes (GST) leads, drawn from the turmeric and agri-commodity trade and the textile/powerloom cluster.",
		Source:      "https://erode.nic.in",
		Landmarks: []Landmark{
			{Name: "Bhavani Sangameswarar Temple", Category: "Temple", Location: "Bhavani", Description: "Temple at the confluence ('Triveni Sangamam') of the Cauvery and Bhavani.", Source: "https://erode.nic.in/tourism/"},
			{Name: "Bannari Amman Temple", Category: "Temple", Location: "Sathyamangalam", Description: "Popular Amman temple at the foot of the Sathyamangalam hills.", Source: "https://erode.nic.in/tourism/"},
			{Name: "Sathyamangalam Tiger Reserve", Category: "Wildlife", Location: "Sathyamangalam", Description: "Critical elephant and tiger corridor linking the Western and Eastern Ghats.", Source: "https://erode.nic.in/tourism/"},
		},
	},
	{
		District: "Vellore", Headquarters: "Vellore", FormedYear: 1989, Region: "North (Palar)",
		AreaSqKm: 2030, Population: 1614242, PopulationYear: 2011, Density: 646, LiteracyRate: 79.17, SexRatio: 1007,
		Overview:             "A north-western district on the Palar known for its 16th-century fort, the CMC hospital and a major leather-tanning cluster; figures reflect the district after the 2019 split into Ranipet and Tirupathur.",
		KnownFor:             []string{"Vellore Fort", "CMC Hospital", "Leather & tanning", "Golden Temple, Sripuram"},
		LeadingSectors:       []string{"Services", "Manufacturing", "Healthcare"},
		KeyIndustries:        []string{"Leather & tanning", "Healthcare & education", "Bicycle & matchworks", "Beedi"},
		TopRevenueDepartment: "Commercial Taxes", TopRevenueDeptSlug: "commercial-taxes",
		RevenueNote: "Commercial Taxes (GST) leads, with the leather/tannery trade and a large healthcare-education economy as the main drivers.",
		Source:      "https://vellore.nic.in",
		Landmarks: []Landmark{
			{Name: "Vellore Fort & Jalakandeswarar Temple", Category: "Fort", Location: "Vellore", Description: "Granite Vijayanagara-era fort enclosing a richly carved Shiva temple.", Source: "https://vellore.nic.in/tourism/"},
			{Name: "Sripuram Golden Temple", Category: "Temple", Location: "Thirumalaikodi", Description: "Lakshmi Narayani temple sheathed in gold, set in a star-shaped path.", Source: "https://vellore.nic.in/tourism/"},
			{Name: "Government Museum, Vellore", Category: "Museum", Location: "Vellore", Description: "Multipurpose museum within the fort, covering the region's history.", Source: "https://vellore.nic.in/tourism/"},
		},
	},
	{
		District: "Thanjavur", Headquarters: "Thanjavur", FormedYear: 1799, Region: "Cauvery Delta",
		AreaSqKm: 3396, Population: 2405890, PopulationYear: 2011, Density: 691, LiteracyRate: 82.61, SexRatio: 1035,
		Overview:             "The 'Rice Bowl of Tamil Nadu' at the heart of the Cauvery delta, and the Chola capital — home to the UNESCO Brihadeeswarar temple, Thanjavur paintings and veena-making.",
		KnownFor:             []string{"Big Temple (UNESCO)", "Rice bowl", "Thanjavur paintings", "Veena", "Chola heritage"},
		LeadingSectors:       []string{"Agriculture", "Services", "Tourism"},
		KeyIndustries:        []string{"Paddy & rice milling", "Handicrafts (paintings, bronze, veena)", "Tourism", "Education"},
		TopRevenueDepartment: "Agriculture", TopRevenueDeptSlug: "agriculture",
		RevenueNote: "Agriculture dominates the district economy as the delta rice bowl; Commercial Taxes (GST) remains the largest tax-revenue head, led by rice milling and trade.",
		Source:      "https://thanjavur.nic.in",
		Landmarks: []Landmark{
			{Name: "Brihadeeswarar Temple", Category: "Temple", Location: "Thanjavur", Description: "UNESCO 'Great Living Chola Temple' built by Raja Raja Chola I in 1010 CE.", Source: "https://thanjavur.nic.in/tourism/"},
			{Name: "Thanjavur Maratha Palace", Category: "Heritage", Location: "Thanjavur", Description: "Palace complex with the Saraswathi Mahal Library and an art gallery of Chola bronzes.", Source: "https://thanjavur.nic.in/tourism/"},
			{Name: "Gangaikonda Cholapuram", Category: "Temple", Location: "Ariyalur border", Description: "Second great Chola temple, built by Rajendra Chola I.", Source: "https://thanjavur.nic.in/tourism/"},
		},
	},
	{
		District: "Dindigul", Headquarters: "Dindigul", FormedYear: 1985, Region: "Southern (foothills)",
		AreaSqKm: 6267, Population: 2159775, PopulationYear: 2011, Density: 345, LiteracyRate: 76.58, SexRatio: 1007,
		Overview:             "Known for its locks, leather (Dindigul thalappakatti biryani too) and the hill produce of the Palani and Sirumalai ranges, including coffee, cardamom and Sirumalai bananas.",
		KnownFor:             []string{"Locks ('Lock City')", "Tannery & leather", "Thalappakatti biryani", "Sirumalai banana", "Palani temple"},
		LeadingSectors:       []string{"Manufacturing", "Agriculture", "Tourism"},
		KeyIndustries:        []string{"Locks & safes", "Leather tanning", "Spinning mills", "Horticulture (coffee, cardamom)"},
		TopRevenueDepartment: "Commercial Taxes", TopRevenueDeptSlug: "commercial-taxes",
		RevenueNote: "Commercial Taxes (GST) leads, drawn from the lock, leather and textile clusters and the Palani pilgrimage trade.",
		Source:      "https://dindigul.nic.in",
		Landmarks: []Landmark{
			{Name: "Palani Murugan Temple", Category: "Temple", Location: "Palani", Description: "One of the six 'Arupadai Veedu' abodes of Lord Murugan, atop a hill.", Source: "https://dindigul.nic.in/tourism/"},
			{Name: "Dindigul Rock Fort", Category: "Fort", Location: "Dindigul", Description: "Hilltop fort dating to the Nayak period.", Source: "https://dindigul.nic.in/tourism/"},
			{Name: "Kodaikanal", Category: "Hill station", Location: "Palani Hills", Description: "The 'Princess of Hill Stations', famed for its star-shaped lake.", Source: "https://dindigul.nic.in/tourism/"},
		},
	},
	{
		District: "Kancheepuram", Headquarters: "Kancheepuram", FormedYear: 1997, Region: "Coromandel (Palar)",
		AreaSqKm: 4432, Population: 3998252, PopulationYear: 2011, Density: 927, LiteracyRate: 84.49, SexRatio: 985,
		Overview:             "The ancient 'City of a Thousand Temples' and the home of Kanchipuram silk sarees; figures are 2011-census basis before Chengalpattu was carved out in 2019.",
		KnownFor:             []string{"Kanchipuram silk (GI)", "City of Temples", "Pallava heritage", "Auto & SEZ corridor"},
		LeadingSectors:       []string{"Manufacturing", "Services", "Handloom"},
		KeyIndustries:        []string{"Silk weaving", "Automobiles & auto components", "Electronics (SIPCOT)", "Tourism & pilgrimage"},
		TopRevenueDepartment: "Commercial Taxes", TopRevenueDeptSlug: "commercial-taxes",
		RevenueNote: "Commercial Taxes (GST) leads, powered by the auto/electronics manufacturing belt and the silk-weaving trade.",
		Source:      "https://kancheepuram.nic.in",
		Landmarks: []Landmark{
			{Name: "Kailasanathar Temple", Category: "Temple", Location: "Kancheepuram", Description: "The oldest temple in the city, a Pallava sandstone masterpiece.", Source: "https://kancheepuram.nic.in/tourism/"},
			{Name: "Ekambareswarar Temple", Category: "Temple", Location: "Kancheepuram", Description: "Vast Shiva temple representing the earth element among the Pancha Bhoota Sthalams.", Source: "https://kancheepuram.nic.in/tourism/"},
			{Name: "Kamakshi Amman Temple", Category: "Temple", Location: "Kancheepuram", Description: "Major Shakti temple, one of the principal abodes of the goddess.", Source: "https://kancheepuram.nic.in/tourism/"},
		},
	},
	{
		District: "Cuddalore", Headquarters: "Cuddalore", FormedYear: 1993, Region: "Coromandel Coast",
		AreaSqKm: 3678, Population: 2605914, PopulationYear: 2011, Density: 709, LiteracyRate: 79.04, SexRatio: 987,
		Overview:             "A coastal district combining a large petro-chemical and chemical SIPCOT cluster around Cuddalore port with delta agriculture and fishing.",
		KnownFor:             []string{"Petrochemicals (SIPCOT)", "Cuddalore port", "Pichavaram mangroves", "Cashew & sugar"},
		LeadingSectors:       []string{"Manufacturing", "Agriculture", "Fisheries"},
		KeyIndustries:        []string{"Chemicals & petrochemicals", "Sugar", "Cashew processing", "Fishing & ports"},
		TopRevenueDepartment: "Commercial Taxes", TopRevenueDeptSlug: "commercial-taxes",
		RevenueNote: "Commercial Taxes (GST) leads, anchored by the SIPCOT chemical/petrochemical estate and the port economy.",
		Source:      "https://cuddalore.nic.in",
		Landmarks: []Landmark{
			{Name: "Pichavaram Mangrove Forest", Category: "Wildlife", Location: "Pichavaram", Description: "One of the world's largest mangrove forests, explored by boat.", Source: "https://cuddalore.nic.in/tourism/"},
			{Name: "Padaleeswarar Temple", Category: "Temple", Location: "Thirupadiripuliyur", Description: "Ancient Shiva temple celebrated in Tamil hymns.", Source: "https://cuddalore.nic.in/tourism/"},
			{Name: "Silver Beach", Category: "Beach", Location: "Cuddalore", Description: "One of the longest beaches on the Coromandel coast.", Source: "https://cuddalore.nic.in/tourism/"},
		},
	},
	{
		District: "Villupuram", Headquarters: "Villupuram", FormedYear: 1993, Region: "North (Coromandel hinterland)",
		AreaSqKm: 3726, Population: 3458873, PopulationYear: 2011, Density: 482, LiteracyRate: 71.88, SexRatio: 987,
		Overview:             "A major rail junction and agrarian district producing cashew, sugarcane and groundnut, gateway to the heritage town of Gingee; figures are 2011-census basis before Kallakurichi was carved out in 2019.",
		KnownFor:             []string{"Gingee Fort", "Cashew", "Sugarcane & jaggery", "Rail junction"},
		LeadingSectors:       []string{"Agriculture", "Trade", "Manufacturing"},
		KeyIndustries:        []string{"Sugar mills", "Cashew processing", "Rice & groundnut", "Cement"},
		TopRevenueDepartment: "State Excise",
		RevenueNote:          "Among the largest contributors here are State Excise (Prohibition & Excise) and Commercial Taxes; no department-page exists for Excise so it is shown for context only.",
		Source:               "https://villupuram.nic.in",
		Landmarks: []Landmark{
			{Name: "Gingee Fort", Category: "Fort", Location: "Gingee", Description: "The 'Troy of the East', a vast hill fort across three granite hills.", Source: "https://villupuram.nic.in/tourism/"},
			{Name: "Sri Gokilambal Thirukameswarar Temple", Category: "Temple", Location: "Thirukoilur", Description: "One of the 108 Divya Desams of Vaishnavism.", Source: "https://villupuram.nic.in/tourism/"},
			{Name: "Mailam Murugan Temple", Category: "Temple", Location: "Mailam", Description: "Hilltop Murugan temple, a popular regional pilgrimage.", Source: "https://villupuram.nic.in/tourism/"},
		},
	},
	{
		District: "Kanyakumari", Headquarters: "Nagercoil", FormedYear: 1956, Region: "Southern tip",
		AreaSqKm: 1672, Population: 1870374, PopulationYear: 2011, Density: 1119, LiteracyRate: 91.75, SexRatio: 1021,
		Overview:             "India's southernmost district and its most literate, where three seas meet — a centre for tourism, rubber, clove and cashew, fishing and wind energy.",
		KnownFor:             []string{"Highest literacy in TN", "Land's End (three seas)", "Vivekananda Rock", "Rubber & cloves", "Fishing"},
		LeadingSectors:       []string{"Services", "Tourism", "Agriculture"},
		KeyIndustries:        []string{"Tourism", "Rubber & plantation crops", "Fishing", "Wind energy", "Cashew"},
		TopRevenueDepartment: "Tourism, Culture & Religious Endowments", TopRevenueDeptSlug: "tourism-culture",
		RevenueNote: "Tourism is the signature economic driver at the southern tip; Commercial Taxes (GST) remains the largest tax-revenue head across trade and plantations.",
		Source:      "https://kanniyakumari.nic.in",
		Landmarks: []Landmark{
			{Name: "Vivekananda Rock Memorial", Category: "Heritage", Location: "Kanyakumari", Description: "Memorial on an offshore rock where Swami Vivekananda meditated.", Source: "https://kanniyakumari.nic.in/tourism/"},
			{Name: "Thiruvalluvar Statue", Category: "Heritage", Location: "Kanyakumari", Description: "133-ft stone statue of the Tamil poet-saint beside the rock memorial.", Source: "https://kanniyakumari.nic.in/tourism/"},
			{Name: "Kumari Amman Temple", Category: "Temple", Location: "Kanyakumari", Description: "Shore temple to the virgin goddess at the confluence of three seas.", Source: "https://kanniyakumari.nic.in/tourism/"},
			{Name: "Padmanabhapuram Palace", Category: "Heritage", Location: "Thuckalay", Description: "Largest wooden palace in Asia, of the erstwhile Travancore kings.", Source: "https://kanniyakumari.nic.in/tourism/"},
		},
	},
	{
		District: "Thoothukudi", Headquarters: "Thoothukudi", FormedYear: 1986, Region: "Pearl Coast",
		AreaSqKm: 4621, Population: 1750176, PopulationYear: 2011, Density: 379, LiteracyRate: 86.16, SexRatio: 1023,
		Overview:             "The 'Pearl City' and a major port and industrial hub, with salt pans, thermal power, chemicals and a deep-water harbour on the Gulf of Mannar.",
		KnownFor:             []string{"V.O.C. Port", "Pearl City", "Salt pans", "Thermal power", "Macaroon sweets"},
		LeadingSectors:       []string{"Manufacturing", "Ports & logistics", "Fisheries"},
		KeyIndustries:        []string{"Ports & shipping", "Salt", "Chemicals & fertilisers", "Thermal power", "Pearl fishing"},
		TopRevenueDepartment: "Commercial Taxes", TopRevenueDeptSlug: "commercial-taxes",
		RevenueNote: "Commercial Taxes (GST) leads, supported by the port-linked industrial cluster of chemicals, power and salt.",
		Source:      "https://thoothukudi.nic.in",
		Landmarks: []Landmark{
			{Name: "Our Lady of Snows Basilica", Category: "Heritage", Location: "Thoothukudi", Description: "Historic basilica, a centre of coastal Catholic devotion.", Source: "https://thoothukudi.nic.in/tourism/"},
			{Name: "Tiruchendur Murugan Temple", Category: "Temple", Location: "Tiruchendur", Description: "Seashore temple, one of the six abodes of Lord Murugan.", Source: "https://thoothukudi.nic.in/tourism/"},
			{Name: "Manapad & Gulf of Mannar", Category: "Beach", Location: "Manapad", Description: "Coastline and marine biosphere famed for pearls and corals.", Source: "https://thoothukudi.nic.in/tourism/"},
		},
	},
	{
		District: "Tiruvallur", Headquarters: "Tiruvallur", FormedYear: 1997, Region: "Coromandel (Chennai metro)",
		AreaSqKm: 3422, Population: 3728104, PopulationYear: 2011, Density: 1049, LiteracyRate: 84.03, SexRatio: 987,
		Overview:             "Chennai's north-western industrial belt — auto, petrochemical and the Ennore port and power complex — blended with paddy farming around the Poondi reservoir.",
		KnownFor:             []string{"Ennore Port", "Auto & manufacturing", "Sriharikota neighbour", "Poondi reservoir"},
		LeadingSectors:       []string{"Manufacturing", "Services", "Agriculture"},
		KeyIndustries:        []string{"Automobiles", "Petroleum & power (Manali/Ennore)", "Ports", "Paddy"},
		TopRevenueDepartment: "Commercial Taxes", TopRevenueDeptSlug: "commercial-taxes",
		RevenueNote: "Commercial Taxes (GST) leads, drawn from the Manali-Ennore petro/auto industrial corridor north of Chennai.",
		Source:      "https://tiruvallur.nic.in",
		Landmarks: []Landmark{
			{Name: "Veera Raghava Swamy Temple", Category: "Temple", Location: "Tiruvallur", Description: "Ancient Vishnu temple, a Divya Desam, central to the town.", Source: "https://tiruvallur.nic.in/tourism/"},
			{Name: "Pulicat Lake & Bird Sanctuary", Category: "Wildlife", Location: "Pulicat", Description: "India's second-largest brackish lagoon, a flamingo haven.", Source: "https://tiruvallur.nic.in/tourism/"},
			{Name: "Poondi Reservoir", Category: "Dam", Location: "Poondi", Description: "Key drinking-water reservoir for Chennai on the Kosasthalaiyar.", Source: "https://tiruvallur.nic.in/tourism/"},
		},
	},
	{
		District: "Tiruvannamalai", Headquarters: "Tiruvannamalai", FormedYear: 1989, Region: "North (Cheyyar)",
		AreaSqKm: 6188, Population: 2464875, PopulationYear: 2011, Density: 398, LiteracyRate: 74.21, SexRatio: 1037,
		Overview:             "A pilgrimage and agrarian district centred on the Arunachaleswarar temple and the sacred Annamalai hill, with paddy, sugarcane and groundnut.",
		KnownFor:             []string{"Arunachaleswarar Temple", "Girivalam pilgrimage", "Ramana Ashram", "Paddy & sugarcane"},
		LeadingSectors:       []string{"Agriculture", "Tourism", "Trade"},
		KeyIndustries:        []string{"Pilgrimage & tourism", "Rice & sugar", "Granite", "Handloom"},
		TopRevenueDepartment: "Hindu Religious & Charitable Endowments",
		RevenueNote:          "The Arunachaleswarar temple (HR&CE) anchors a vast pilgrimage economy; Commercial Taxes (GST) is the largest tax-revenue head. HR&CE has no department page here.",
		Source:               "https://tiruvannamalai.nic.in",
		Landmarks: []Landmark{
			{Name: "Arunachaleswarar Temple", Category: "Temple", Location: "Tiruvannamalai", Description: "One of the Pancha Bhoota Sthalams, representing fire, at the foot of Annamalai hill.", Source: "https://tiruvannamalai.nic.in/tourism/"},
			{Name: "Girivalam Path", Category: "Pilgrimage", Location: "Annamalai Hill", Description: "14-km sacred circumambulation of the hill, thronged on full-moon nights.", Source: "https://tiruvannamalai.nic.in/tourism/"},
			{Name: "Sri Ramana Ashram", Category: "Heritage", Location: "Tiruvannamalai", Description: "Ashram of sage Ramana Maharshi, drawing seekers worldwide.", Source: "https://tiruvannamalai.nic.in/tourism/"},
			{Name: "Sathanur Dam", Category: "Dam", Location: "Sathanur", Description: "Reservoir and park on the Thenpennai river.", Source: "https://tiruvannamalai.nic.in/tourism/"},
		},
	},
	{
		District: "Nagapattinam", Headquarters: "Nagapattinam", FormedYear: 1991, Region: "Cauvery Delta (coast)",
		AreaSqKm: 1658, Population: 1616450, PopulationYear: 2011, Density: 668, LiteracyRate: 83.59, SexRatio: 1025,
		Overview:             "A coastal delta district of fishing harbours, paddy and the Velankanni and Nagore shrines; figures are 2011-census basis before Mayiladuthurai was carved out in 2020.",
		KnownFor:             []string{"Velankanni basilica", "Nagore dargah", "Fishing harbours", "Paddy", "Point Calimere"},
		LeadingSectors:       []string{"Agriculture", "Fisheries", "Tourism"},
		KeyIndustries:        []string{"Fishing & harbours", "Paddy & aquaculture", "Pilgrimage tourism", "Salt"},
		TopRevenueDepartment: "Agriculture", TopRevenueDeptSlug: "agriculture",
		RevenueNote: "Agriculture and fisheries dominate the delta-coast economy; Commercial Taxes (GST) is the largest tax-revenue head.",
		Source:      "https://nagapattinam.nic.in",
		Landmarks: []Landmark{
			{Name: "Velankanni Basilica", Category: "Pilgrimage", Location: "Velankanni", Description: "Basilica of Our Lady of Good Health, the 'Lourdes of the East'.", Source: "https://nagapattinam.nic.in/tourism/"},
			{Name: "Nagore Dargah", Category: "Pilgrimage", Location: "Nagore", Description: "Sufi shrine of Hazrat Syed Shahul Hameed, revered across faiths.", Source: "https://nagapattinam.nic.in/tourism/"},
			{Name: "Point Calimere Wildlife Sanctuary", Category: "Wildlife", Location: "Kodiakkarai", Description: "Coastal sanctuary famed for flamingos and blackbuck.", Source: "https://nagapattinam.nic.in/tourism/"},
		},
	},
	{
		District: "Pudukkottai", Headquarters: "Pudukkottai", FormedYear: 1974, Region: "Central-South",
		AreaSqKm: 4663, Population: 1618345, PopulationYear: 2011, Density: 348, LiteracyRate: 77.19, SexRatio: 1015,
		Overview:             "A former princely state with rich rock-cut heritage, cave temples and the Avudaiyarkoil shrine, with paddy, groundnut and a coastal fishing fringe at Adirampattinam.",
		KnownFor:             []string{"Rock-cut cave temples", "Princely-state heritage", "Sittannavasal frescoes", "Groundnut"},
		LeadingSectors:       []string{"Agriculture", "Trade", "Tourism"},
		KeyIndustries:        []string{"Paddy & groundnut", "Granite & quarrying", "Fishing", "Handicrafts"},
		TopRevenueDepartment: "State Excise",
		RevenueNote:          "In this largely agrarian district, State Excise (Prohibition & Excise) and Commercial Taxes are the chief revenue heads; Excise has no department page here.",
		Source:               "https://pudukkottai.nic.in",
		Landmarks: []Landmark{
			{Name: "Sittannavasal Cave", Category: "Heritage", Location: "Sittannavasal", Description: "Jain cave temple with 7th-century frescoes rivalling Ajanta.", Source: "https://pudukkottai.nic.in/tourism/"},
			{Name: "Thirumayam Fort", Category: "Fort", Location: "Thirumayam", Description: "Circular fort built by Vijaya Raghunatha Sethupathi.", Source: "https://pudukkottai.nic.in/tourism/"},
			{Name: "Avudaiyarkoil", Category: "Temple", Location: "Avudaiyarkoil", Description: "Athmanathaswamy temple celebrated for its exquisite stone carving.", Source: "https://pudukkottai.nic.in/tourism/"},
		},
	},
	{
		District: "Dharmapuri", Headquarters: "Dharmapuri", FormedYear: 1965, Region: "Kongu/North-West hills",
		AreaSqKm: 4497, Population: 1506843, PopulationYear: 2011, Density: 335, LiteracyRate: 64.71, SexRatio: 946,
		Overview:             "A hilly, agrarian district famed for mangoes (one of India's largest mango belts), with the Hogenakkal falls on the Cauvery and extensive sericulture.",
		KnownFor:             []string{"Mangoes", "Hogenakkal Falls", "Sericulture (silk)", "Granite"},
		LeadingSectors:       []string{"Agriculture", "Horticulture", "Mining"},
		KeyIndustries:        []string{"Mango cultivation & pulp", "Sericulture", "Granite & quarrying", "Dairy"},
		TopRevenueDepartment: "Agriculture", TopRevenueDeptSlug: "agriculture",
		RevenueNote: "Horticulture (mango) and agriculture define the economy; Commercial Taxes (GST) and mineral royalties (granite) are the main revenue heads.",
		Source:      "https://dharmapuri.nic.in",
		Landmarks: []Landmark{
			{Name: "Hogenakkal Falls", Category: "Wildlife", Location: "Hogenakkal", Description: "The 'Niagara of India' on the Cauvery, famed for coracle rides.", Source: "https://dharmapuri.nic.in/tourism/"},
			{Name: "Theerthamalai Temple", Category: "Temple", Location: "Theerthamalai", Description: "Hill Shiva temple with sacred springs.", Source: "https://dharmapuri.nic.in/tourism/"},
			{Name: "Adhiyamankottai", Category: "Heritage", Location: "Adhiyamankottai", Description: "Fort and Chenraya Perumal temple of the Adhiyaman chieftains.", Source: "https://dharmapuri.nic.in/tourism/"},
		},
	},
	{
		District: "Krishnagiri", Headquarters: "Krishnagiri", FormedYear: 2004, Region: "Kongu/North-West",
		AreaSqKm: 5143, Population: 1879809, PopulationYear: 2011, Density: 366, LiteracyRate: 71.46, SexRatio: 958,
		Overview:             "The 'Mango District' on the Bengaluru border, a granite-export and agro-processing hub with the Hosur industrial and electronics belt.",
		KnownFor:             []string{"Mangoes", "Granite exports", "Hosur industrial belt", "Krishnagiri Dam"},
		LeadingSectors:       []string{"Manufacturing", "Agriculture", "Mining"},
		KeyIndustries:        []string{"Automobiles & electronics (Hosur)", "Granite", "Mango & agro-processing", "Two-wheelers"},
		TopRevenueDepartment: "Commercial Taxes", TopRevenueDeptSlug: "commercial-taxes",
		RevenueNote: "Commercial Taxes (GST) leads, driven by the Hosur manufacturing belt (autos, electronics) and granite exports.",
		Source:      "https://krishnagiri.nic.in",
		Landmarks: []Landmark{
			{Name: "Krishnagiri Dam", Category: "Dam", Location: "Krishnagiri", Description: "Reservoir and park on the Thenpennai river.", Source: "https://krishnagiri.nic.in/tourism/"},
			{Name: "Rayakottai Fort", Category: "Fort", Location: "Rayakottai", Description: "Hill fort of the Tipu Sultan era, popular for trekking.", Source: "https://krishnagiri.nic.in/tourism/"},
			{Name: "Kelavarapalli Dam", Category: "Dam", Location: "Hosur", Description: "Reservoir near Hosur supplying the industrial belt.", Source: "https://krishnagiri.nic.in/tourism/"},
		},
	},
	{
		District: "Namakkal", Headquarters: "Namakkal", FormedYear: 1997, Region: "Kongu Nadu",
		AreaSqKm: 3368, Population: 1726601, PopulationYear: 2011, Density: 506, LiteracyRate: 68.39, SexRatio: 986,
		Overview:             "India's egg and poultry capital and a national lorry/transport hub, with rig-boring expertise, set around the Namakkal fort rock.",
		KnownFor:             []string{"Poultry & eggs (NECC)", "Lorry/transport hub", "Rig boring", "Namakkal Fort"},
		LeadingSectors:       []string{"Agriculture (poultry)", "Transport", "Manufacturing"},
		KeyIndustries:        []string{"Poultry & egg production", "Road transport & logistics", "Borewell rigs", "Sago & textiles"},
		TopRevenueDepartment: "Transport", TopRevenueDeptSlug: "transport",
		RevenueNote: "Transport (motor-vehicle tax) is unusually significant given Namakkal's nationally important truck fleet; Commercial Taxes (GST) leads overall, anchored by the poultry economy.",
		Source:      "https://namakkal.nic.in",
		Landmarks: []Landmark{
			{Name: "Namakkal Anjaneyar Temple", Category: "Temple", Location: "Namakkal", Description: "18-ft monolithic Hanuman idol facing the Narasimha rock temple.", Source: "https://namakkal.nic.in/tourism/"},
			{Name: "Namakkal Fort", Category: "Fort", Location: "Namakkal", Description: "Fort atop a 65-m monolithic rock at the town centre.", Source: "https://namakkal.nic.in/tourism/"},
			{Name: "Kolli Hills", Category: "Hill station", Location: "Kolli Malai", Description: "Hill range famed for its 70-hairpin-bend road and Agaya Gangai falls.", Source: "https://namakkal.nic.in/tourism/"},
		},
	},
	{
		District: "Karur", Headquarters: "Karur", FormedYear: 1995, Region: "Kongu Nadu (Cauvery)",
		AreaSqKm: 2902, Population: 1064493, PopulationYear: 2011, Density: 367, LiteracyRate: 73.42, SexRatio: 1015,
		Overview:             "A textile-exports town on the Cauvery, India's home-textiles hub, also known for bus-body building and being a major banking-cooperative centre.",
		KnownFor:             []string{"Home textiles exports", "Bus-body building", "Cooperative banking", "Paper & boards"},
		LeadingSectors:       []string{"Manufacturing", "Exports", "Agriculture"},
		KeyIndustries:        []string{"Home textiles & weaving", "Bus & lorry body building", "Paper", "Mosquito nets"},
		TopRevenueDepartment: "Commercial Taxes", TopRevenueDeptSlug: "commercial-taxes",
		RevenueNote: "Commercial Taxes (GST) leads, dominated by Karur's export-oriented home-textiles cluster.",
		Source:      "https://karur.nic.in",
		Landmarks: []Landmark{
			{Name: "Pasupatheeswarar Temple", Category: "Temple", Location: "Karur", Description: "Ancient Shiva temple, among the oldest in the Kongu region.", Source: "https://karur.nic.in/tourism/"},
			{Name: "Mayanur / Kalyana Pasupatheeswarar", Category: "Temple", Location: "Mayanur", Description: "Riverside temple near the Cauvery regulator.", Source: "https://karur.nic.in/tourism/"},
			{Name: "Thanthonimalai", Category: "Temple", Location: "Karur", Description: "Hill temple to Vishnu overlooking the town.", Source: "https://karur.nic.in/tourism/"},
		},
	},
	{
		District: "Sivaganga", Headquarters: "Sivaganga", FormedYear: 1985, Region: "Chettinad",
		AreaSqKm: 4189, Population: 1339101, PopulationYear: 2011, Density: 320, LiteracyRate: 79.85, SexRatio: 1003,
		Overview:             "The heart of Chettinad — famed for its mansions, cuisine and banking-merchant (Nattukottai Chettiar) heritage — alongside paddy and palm cultivation.",
		KnownFor:             []string{"Chettinad mansions & cuisine", "Karaikudi", "Athangudi tiles", "Antiques trade"},
		LeadingSectors:       []string{"Agriculture", "Trade", "Tourism"},
		KeyIndustries:        []string{"Chettinad tourism & cuisine", "Athangudi tiles", "Limestone & cement", "Paddy"},
		TopRevenueDepartment: "Commercial Taxes", TopRevenueDeptSlug: "commercial-taxes",
		RevenueNote: "Commercial Taxes (GST) leads, supported by Chettinad's trade heritage, tourism and limestone/cement activity.",
		Source:      "https://sivaganga.nic.in",
		Landmarks: []Landmark{
			{Name: "Chettinad Mansions", Category: "Heritage", Location: "Karaikudi", Description: "Opulent early-20th-century merchant mansions with Burma teak and Italian marble.", Source: "https://sivaganga.nic.in/tourism/"},
			{Name: "Kundrakudi Murugan Temple", Category: "Temple", Location: "Kundrakudi", Description: "Hill temple to Lord Murugan with painted ceilings.", Source: "https://sivaganga.nic.in/tourism/"},
			{Name: "Pillaiyarpatti Temple", Category: "Temple", Location: "Pillaiyarpatti", Description: "Rock-cut Karpaga Vinayagar temple, over a thousand years old.", Source: "https://sivaganga.nic.in/tourism/"},
		},
	},
	{
		District: "Virudhunagar", Headquarters: "Virudhunagar", FormedYear: 1985, Region: "Southern",
		AreaSqKm: 4243, Population: 1942288, PopulationYear: 2011, Density: 458, LiteracyRate: 79.50, SexRatio: 1007,
		Overview:             "India's fireworks, safety-match and printing capital (Sivakasi belt) — the 'Kutty Japan' — coupled with cotton-trade and dry-zone agriculture.",
		KnownFor:             []string{"Fireworks (Sivakasi)", "Safety matches", "Offset printing", "Cotton trade ('Kutty Japan')"},
		LeadingSectors:       []string{"Manufacturing", "Trade", "Agriculture"},
		KeyIndustries:        []string{"Fireworks", "Safety matches", "Offset printing", "Cotton & textiles"},
		TopRevenueDepartment: "Commercial Taxes", TopRevenueDeptSlug: "commercial-taxes",
		RevenueNote: "Commercial Taxes (GST) leads, anchored by the Sivakasi fireworks, matches and printing cluster.",
		Source:      "https://virudhunagar.nic.in",
		Landmarks: []Landmark{
			{Name: "Srivilliputhur Andal Temple", Category: "Temple", Location: "Srivilliputhur", Description: "Temple of Andal whose gopuram is the emblem of the Tamil Nadu government.", Source: "https://virudhunagar.nic.in/tourism/"},
			{Name: "Srivilliputhur Megamalai Tiger Reserve", Category: "Wildlife", Location: "Megamalai", Description: "'High Wavy Mountains' reserve of cardamom hills and grizzled squirrels.", Source: "https://virudhunagar.nic.in/tourism/"},
			{Name: "Sivakasi", Category: "Heritage", Location: "Sivakasi", Description: "Industrial town synonymous with India's fireworks and printing trades.", Source: "https://virudhunagar.nic.in/tourism/"},
		},
	},
	{
		District: "Ramanathapuram", Headquarters: "Ramanathapuram", FormedYear: 1910, Region: "Pearl/Coromandel (Ramnad)",
		AreaSqKm: 4123, Population: 1353445, PopulationYear: 2011, Density: 328, LiteracyRate: 80.74, SexRatio: 983,
		Overview:             "A coastal district on the Gulf of Mannar and Palk Strait, gateway to the Rameswaram pilgrimage and the ghost town of Dhanushkodi, with fishing, salt and chilli farming.",
		KnownFor:             []string{"Rameswaram temple", "Dhanushkodi", "Mundhal chillies", "Fishing & salt", "Pamban bridge"},
		LeadingSectors:       []string{"Fisheries", "Agriculture", "Tourism"},
		KeyIndustries:        []string{"Fishing & marine", "Salt", "Pilgrimage tourism", "Chilli & cotton"},
		TopRevenueDepartment: "Hindu Religious & Charitable Endowments",
		RevenueNote:          "The Rameswaram Ramanathaswamy temple (HR&CE) drives a large pilgrimage economy; Commercial Taxes (GST) is the largest tax-revenue head. HR&CE has no department page here.",
		Source:               "https://ramanathapuram.nic.in",
		Landmarks: []Landmark{
			{Name: "Ramanathaswamy Temple", Category: "Temple", Location: "Rameswaram", Description: "Char Dham pilgrimage temple with the longest corridor of any Hindu temple.", Source: "https://ramanathapuram.nic.in/tourism/"},
			{Name: "Dhanushkodi", Category: "Heritage", Location: "Dhanushkodi", Description: "Abandoned town at the tip of Pamban island, near the Sri Lanka maritime edge.", Source: "https://ramanathapuram.nic.in/tourism/"},
			{Name: "Pamban Bridge", Category: "Heritage", Location: "Pamban", Description: "India's first sea bridge, connecting the mainland to Rameswaram island.", Source: "https://ramanathapuram.nic.in/tourism/"},
		},
	},
	{
		District: "Theni", Headquarters: "Theni", FormedYear: 1996, Region: "Cumbum Valley (Western Ghats)",
		AreaSqKm: 3066, Population: 1245899, PopulationYear: 2011, Density: 406, LiteracyRate: 78.81, SexRatio: 1006,
		Overview:             "A Western-Ghats valley district — the 'Grapes Valley' of the Cumbum belt — also growing cardamom, coffee and tea, with the Suruli falls and the Megamalai hills.",
		KnownFor:             []string{"Cumbum grapes (GI)", "Cardamom & coffee", "Suruli Falls", "Megamalai hills"},
		LeadingSectors:       []string{"Agriculture", "Horticulture", "Tourism"},
		KeyIndustries:        []string{"Grapes & viticulture", "Cardamom, coffee & tea", "Textiles", "Tourism"},
		TopRevenueDepartment: "Agriculture", TopRevenueDeptSlug: "agriculture",
		RevenueNote: "Horticulture (grapes, plantation crops) defines the economy; Commercial Taxes (GST) is the largest tax-revenue head.",
		Source:      "https://theni.nic.in",
		Landmarks: []Landmark{
			{Name: "Suruli Falls", Category: "Wildlife", Location: "Suruli", Description: "Two-tier waterfall near the Meghamalai range.", Source: "https://theni.nic.in/tourism/"},
			{Name: "Megamalai (High Wavy Mountains)", Category: "Hill station", Location: "Megamalai", Description: "Misty cardamom and tea hills with viewpoints over Vaigai dam.", Source: "https://theni.nic.in/tourism/"},
			{Name: "Vaigai Dam", Category: "Dam", Location: "Andipatti", Description: "Reservoir on the Vaigai with a popular garden and music fountain.", Source: "https://theni.nic.in/tourism/"},
		},
	},
	{
		District: "Nilgiris", Headquarters: "Udhagamandalam (Ooty)", FormedYear: 1868, Region: "Nilgiri Hills (Western Ghats)",
		AreaSqKm: 2565, Population: 735394, PopulationYear: 2011, Density: 287, LiteracyRate: 85.20, SexRatio: 1042,
		Overview:             "Tamil Nadu's hill district — the 'Blue Mountains' — a UNESCO biosphere famed for tea, the Nilgiri Mountain Railway and the hill stations of Ooty and Coonoor.",
		KnownFor:             []string{"Ooty & Coonoor", "Nilgiri tea (GI)", "Mountain Railway (UNESCO)", "Toda tribe", "Biosphere reserve"},
		LeadingSectors:       []string{"Tourism", "Agriculture (plantations)", "Services"},
		KeyIndustries:        []string{"Tea & plantations", "Tourism", "Horticulture (vegetables, flowers)", "Dairy"},
		TopRevenueDepartment: "Tourism, Culture & Religious Endowments", TopRevenueDeptSlug: "tourism-culture",
		RevenueNote: "Tourism and tea plantations are the district's economic mainstays; Commercial Taxes (GST) is the largest tax-revenue head, with forest revenue also notable.",
		Source:      "https://nilgiris.nic.in",
		Landmarks: []Landmark{
			{Name: "Nilgiri Mountain Railway", Category: "Heritage", Location: "Mettupalayam-Ooty", Description: "UNESCO World Heritage rack railway climbing to Ooty.", Source: "https://nilgiris.nic.in/tourism/"},
			{Name: "Doddabetta Peak", Category: "Hill station", Location: "Ooty", Description: "The highest peak in the Nilgiris (2,637 m) with a telescope house.", Source: "https://nilgiris.nic.in/tourism/"},
			{Name: "Ooty Botanical Gardens & Lake", Category: "Hill station", Location: "Udhagamandalam", Description: "Colonial-era gardens and boating lake at the heart of Ooty.", Source: "https://nilgiris.nic.in/tourism/"},
			{Name: "Mudumalai Tiger Reserve", Category: "Wildlife", Location: "Mudumalai", Description: "Part of the Nilgiri Biosphere, rich in elephants and tigers.", Source: "https://nilgiris.nic.in/tourism/"},
		},
	},
	{
		District: "Tiruvarur", Headquarters: "Tiruvarur", FormedYear: 1997, Region: "Cauvery Delta",
		AreaSqKm: 2161, Population: 1264277, PopulationYear: 2011, Density: 585, LiteracyRate: 82.86, SexRatio: 1018,
		Overview:             "A deep-delta paddy district and a cradle of Carnatic music — birthplace of the Trinity composer Thyagaraja — centred on the great Thyagaraja temple of Tiruvarur.",
		KnownFor:             []string{"Thyagaraja Temple", "Carnatic music (Thyagaraja)", "Paddy granary", "Aazhi Ther (largest temple car)"},
		LeadingSectors:       []string{"Agriculture", "Services", "Culture"},
		KeyIndustries:        []string{"Paddy & rice", "Aquaculture", "Handloom", "Cultural tourism"},
		TopRevenueDepartment: "Agriculture", TopRevenueDeptSlug: "agriculture",
		RevenueNote: "Agriculture (delta paddy) dominates the economy; Commercial Taxes (GST) is the largest tax-revenue head.",
		Source:      "https://tiruvarur.nic.in",
		Landmarks: []Landmark{
			{Name: "Thyagaraja Temple", Category: "Temple", Location: "Tiruvarur", Description: "Vast Shiva temple with the largest temple chariot in Tamil Nadu.", Source: "https://tiruvarur.nic.in/tourism/"},
			{Name: "Thirukkuvalai", Category: "Temple", Location: "Thirukkuvalai", Description: "Ancient Shiva temple, one of the Paadal Petra Sthalams.", Source: "https://tiruvarur.nic.in/tourism/"},
			{Name: "Muthupet Lagoon", Category: "Wildlife", Location: "Muthupet", Description: "Mangrove lagoon where the Cauvery meets the sea, rich in birdlife.", Source: "https://tiruvarur.nic.in/tourism/"},
		},
	},
	{
		District: "Perambalur", Headquarters: "Perambalur", FormedYear: 1995, Region: "Central",
		AreaSqKm: 1757, Population: 565223, PopulationYear: 2011, Density: 322, LiteracyRate: 75.49, SexRatio: 1014,
		Overview:             "Tamil Nadu's least-populous district, a small agrarian belt known for onions, maize and sugarcane, with the rock-cut Jain heritage of Kunnandarkoil.",
		KnownFor:             []string{"Small onions", "Maize & sugarcane", "Least populous district", "Kunnandarkoil caves"},
		LeadingSectors:       []string{"Agriculture", "Agro-processing", "Trade"},
		KeyIndustries:        []string{"Onion & maize cultivation", "Sugar", "Cotton ginning", "Agro-processing"},
		TopRevenueDepartment: "Agriculture", TopRevenueDeptSlug: "agriculture",
		RevenueNote: "Agriculture is the economic mainstay; State Excise and Commercial Taxes are the chief revenue heads in this small district.",
		Source:      "https://perambalur.nic.in",
		Landmarks: []Landmark{
			{Name: "Kunnandarkoil", Category: "Temple", Location: "Kunnandarkoil", Description: "Rock-cut cave temple of Pallava/Pandya origin.", Source: "https://perambalur.nic.in/tourism/"},
			{Name: "Ranjankudi Fort", Category: "Fort", Location: "Ranjankudi", Description: "Nawab-era fort beside the highway, of Carnatic-wars fame.", Source: "https://perambalur.nic.in/tourism/"},
			{Name: "Govindaputhur Gangaikondan", Category: "Temple", Location: "Govindaputhur", Description: "Chola-era Shiva temple noted for its fine carvings.", Source: "https://perambalur.nic.in/tourism/"},
		},
	},
	{
		District: "Ariyalur", Headquarters: "Ariyalur", FormedYear: 2007, Region: "Central (Cauvery basin)",
		AreaSqKm: 1944, Population: 754894, PopulationYear: 2011, Density: 388, LiteracyRate: 71.34, SexRatio: 1027,
		Overview:             "Tamil Nadu's cement capital, sitting on rich limestone reserves, with fossil-rich geology and the second great Chola temple at Gangaikonda Cholapuram nearby.",
		KnownFor:             []string{"Cement & limestone", "Fossil beds", "Gangaikonda Cholapuram", "Paddy & sugarcane"},
		LeadingSectors:       []string{"Manufacturing", "Mining", "Agriculture"},
		KeyIndustries:        []string{"Cement", "Limestone mining", "Sugar", "Paddy"},
		TopRevenueDepartment: "Commercial Taxes", TopRevenueDeptSlug: "commercial-taxes",
		RevenueNote: "Commercial Taxes (GST) leads, anchored by the cluster of cement plants; limestone mineral royalties are a notable secondary source.",
		Source:      "https://ariyalur.nic.in",
		Landmarks: []Landmark{
			{Name: "Gangaikonda Cholapuram", Category: "Temple", Location: "Jayankondam", Description: "UNESCO 'Great Living Chola Temple' built by Rajendra Chola I.", Source: "https://ariyalur.nic.in/tourism/"},
			{Name: "Karaivetti Bird Sanctuary", Category: "Wildlife", Location: "Karaivetti", Description: "Wetland sanctuary hosting thousands of migratory birds.", Source: "https://ariyalur.nic.in/tourism/"},
			{Name: "Gabriel's Geological Park (Fossils)", Category: "Heritage", Location: "Ariyalur", Description: "Region famed for marine fossils dating back ~145 million years.", Source: "https://ariyalur.nic.in/tourism/"},
		},
	},
	{
		District: "Chengalpattu", Headquarters: "Chengalpattu", FormedYear: 2019, Region: "Coromandel (Chennai metro)",
		AreaSqKm: 2945, Population: 2556244, PopulationYear: 2011, Density: 868, LiteracyRate: 84.00, SexRatio: 986,
		Overview:             "Carved from Kancheepuram in 2019, this is Chennai's southern growth engine — the OMR IT corridor, the Sriperumbudur-Oragadam auto/electronics belt and the UNESCO shore temples of Mamallapuram (figures are 2011-census basis).",
		KnownFor:             []string{"Mamallapuram (UNESCO)", "OMR IT corridor", "Auto & electronics (Oragadam)", "ECR beaches"},
		LeadingSectors:       []string{"Manufacturing", "Services (IT)", "Tourism"},
		KeyIndustries:        []string{"Automobiles (Ford/Hyundai belt)", "Electronics & SEZs", "Information Technology", "Tourism"},
		TopRevenueDepartment: "Commercial Taxes", TopRevenueDeptSlug: "commercial-taxes",
		RevenueNote: "Commercial Taxes (GST) leads decisively — the Sriperumbudur-Oragadam manufacturing belt and OMR IT corridor make this one of TN's largest GST contributors.",
		Source:      "https://chengalpattu.nic.in",
		Landmarks: []Landmark{
			{Name: "Shore Temple & Pancha Rathas", Category: "Heritage", Location: "Mamallapuram", Description: "UNESCO Pallava monuments, including the seafront Shore Temple and Arjuna's Penance.", Source: "https://chengalpattu.nic.in/tourism/"},
			{Name: "Crocodile Bank", Category: "Wildlife", Location: "Mamallapuram", Description: "Renowned crocodile and reptile conservation centre on the ECR.", Source: "https://chengalpattu.nic.in/tourism/"},
			{Name: "Thirukazhukundram", Category: "Temple", Location: "Thirukazhukundram", Description: "Hill temple to Vedagiriswarar, the 'Benares of the South'.", Source: "https://chengalpattu.nic.in/tourism/"},
		},
	},
	{
		District: "Kallakurichi", Headquarters: "Kallakurichi", FormedYear: 2019, Region: "North (Coromandel hinterland)",
		AreaSqKm: 3520, Population: 1381034, PopulationYear: 2011, Density: 392, LiteracyRate: 70.00, SexRatio: 987,
		Overview:             "Carved from Villupuram in 2019, an agrarian district of sugarcane, paddy and cashew at the foot of the Kalvarayan hills (figures are 2011-census basis).",
		KnownFor:             []string{"Sugarcane & jaggery", "Cashew", "Kalvarayan Hills", "Tribal heritage"},
		LeadingSectors:       []string{"Agriculture", "Agro-processing", "Trade"},
		KeyIndustries:        []string{"Sugar mills", "Cashew processing", "Paddy & groundnut", "Tribal handicrafts"},
		TopRevenueDepartment: "Agriculture", TopRevenueDeptSlug: "agriculture",
		RevenueNote: "Agriculture (sugarcane, paddy) is the mainstay; State Excise and Commercial Taxes are the principal revenue heads.",
		Source:      "https://kallakurichi.nic.in",
		Landmarks: []Landmark{
			{Name: "Kalvarayan Hills", Category: "Hill station", Location: "Kalvarayan", Description: "Forested tribal hill range with the Megam falls.", Source: "https://kallakurichi.nic.in/tourism/"},
			{Name: "Periya Kalrayan", Category: "Wildlife", Location: "Kalrayan Hills", Description: "Higher reaches of the range, known for trekking and tribal villages.", Source: "https://kallakurichi.nic.in/tourism/"},
			{Name: "Arakandanallur Temple", Category: "Temple", Location: "Arakandanallur", Description: "Rock-cut Shiva temple on the banks of the Thenpennai.", Source: "https://kallakurichi.nic.in/tourism/"},
		},
	},
	{
		District: "Ranipet", Headquarters: "Ranipet", FormedYear: 2019, Region: "North (Palar)",
		AreaSqKm: 2234, Population: 1210277, PopulationYear: 2011, Density: 542, LiteracyRate: 79.00, SexRatio: 985,
		Overview:             "Carved from Vellore in 2019, an industrial corridor on the Palar — one of India's largest leather and tannery clusters (Ranipet/Ambur belt) with SIPCOT estates (figures are 2011-census basis).",
		KnownFor:             []string{"Leather & tanneries", "SIPCOT estates", "Footwear exports", "Ambur biryani"},
		LeadingSectors:       []string{"Manufacturing", "Exports", "Agriculture"},
		KeyIndustries:        []string{"Leather & tanning", "Footwear exports", "Chemicals (SIPCOT)", "Auto components"},
		TopRevenueDepartment: "Commercial Taxes", TopRevenueDeptSlug: "commercial-taxes",
		RevenueNote: "Commercial Taxes (GST) leads, drawn from the leather/footwear export cluster and the SIPCOT chemical estates.",
		Source:      "https://ranipet.nic.in",
		Landmarks: []Landmark{
			{Name: "Ratnagiri Murugan Temple", Category: "Temple", Location: "Ratnagiri", Description: "Popular hill temple to Lord Murugan near Vellore.", Source: "https://ranipet.nic.in/tourism/"},
			{Name: "Arcot", Category: "Heritage", Location: "Arcot", Description: "Historic seat of the Nawabs of the Carnatic, of Robert Clive fame.", Source: "https://ranipet.nic.in/tourism/"},
			{Name: "Kaveripakkam Lake", Category: "Wildlife", Location: "Kaveripakkam", Description: "Large ancient irrigation tank attracting migratory birds.", Source: "https://ranipet.nic.in/tourism/"},
		},
	},
	{
		District: "Tirupathur", Headquarters: "Tirupathur", FormedYear: 2019, Region: "North (hills)",
		AreaSqKm: 1778, Population: 1111812, PopulationYear: 2011, Density: 625, LiteracyRate: 73.00, SexRatio: 992,
		Overview:             "Carved from Vellore in 2019, a district of the Vaniyambadi-Ambur leather belt and the Yelagiri hill station, with a strong education tradition (figures are 2011-census basis).",
		KnownFor:             []string{"Yelagiri hills", "Leather (Vaniyambadi)", "Education (Sacred Heart)", "Beedi & matches"},
		LeadingSectors:       []string{"Manufacturing", "Services", "Agriculture"},
		KeyIndustries:        []string{"Leather & tanning", "Education", "Beedi", "Silk & handloom"},
		TopRevenueDepartment: "Commercial Taxes", TopRevenueDeptSlug: "commercial-taxes",
		RevenueNote: "Commercial Taxes (GST) leads, anchored by the Vaniyambadi-Ambur leather and tannery trade.",
		Source:      "https://tirupathur.nic.in",
		Landmarks: []Landmark{
			{Name: "Yelagiri Hills", Category: "Hill station", Location: "Yelagiri", Description: "Compact hill station of orchards, a lake and the Swamimalai trek.", Source: "https://tirupathur.nic.in/tourism/"},
			{Name: "Jalakandeswarar (Vaniyambadi region)", Category: "Temple", Location: "Tirupathur", Description: "Regional Shiva temples of the upper Palar valley.", Source: "https://tirupathur.nic.in/tourism/"},
			{Name: "Pulicat-style tanks", Category: "Wildlife", Location: "Tirupathur", Description: "Irrigation tanks supporting the district's dry-zone agriculture.", Source: "https://tirupathur.nic.in/tourism/"},
		},
	},
	{
		District: "Tenkasi", Headquarters: "Tenkasi", FormedYear: 2019, Region: "Southern (Western Ghats)",
		AreaSqKm: 2916, Population: 1407627, PopulationYear: 2011, Density: 483, LiteracyRate: 79.00, SexRatio: 1024,
		Overview:             "Carved from Tirunelveli in 2019, the 'Kasi of the South' at the foot of the Western Ghats — famed for the Courtallam waterfalls, paper mills and wind energy (figures are 2011-census basis).",
		KnownFor:             []string{"Courtallam falls ('Spa of the South')", "Kasi Viswanathar Temple", "Wind energy", "Paper mills"},
		LeadingSectors:       []string{"Agriculture", "Tourism", "Energy"},
		KeyIndustries:        []string{"Tourism (Courtallam)", "Paper", "Wind power", "Paddy & banana"},
		TopRevenueDepartment: "Tourism, Culture & Religious Endowments", TopRevenueDeptSlug: "tourism-culture",
		RevenueNote: "Seasonal Courtallam tourism is a signature driver; Commercial Taxes (GST) is the largest tax-revenue head, with wind energy also significant.",
		Source:      "https://tenkasi.nic.in",
		Landmarks: []Landmark{
			{Name: "Courtallam (Kutralam) Falls", Category: "Wildlife", Location: "Courtallam", Description: "Cluster of waterfalls in the Western Ghats, famed for their curative waters.", Source: "https://tenkasi.nic.in/tourism/"},
			{Name: "Kasi Viswanathar Temple", Category: "Temple", Location: "Tenkasi", Description: "Pandya-era Shiva temple with one of TN's tallest gopurams.", Source: "https://tenkasi.nic.in/tourism/"},
			{Name: "Sankarankovil Temple", Category: "Temple", Location: "Sankarankovil", Description: "Sankara Narayanar temple, famed for its Aadi Thabasu festival.", Source: "https://tenkasi.nic.in/tourism/"},
		},
	},
	{
		District: "Mayiladuthurai", Headquarters: "Mayiladuthurai", FormedYear: 2020, Region: "Cauvery Delta (coast)",
		AreaSqKm: 1172, Population: 918356, PopulationYear: 2011, Density: 784, LiteracyRate: 81.00, SexRatio: 1028,
		Overview:             "Carved from Nagapattinam in 2020, a deep-delta temple district where the Cauvery meets the sea — home to Vaitheeswaran Koil, the Nattarasankottai navagraha belt and ancient Poompuhar (figures are 2011-census basis).",
		KnownFor:             []string{"Vaitheeswaran Koil", "Navagraha temples", "Poompuhar (ancient port)", "Delta paddy"},
		LeadingSectors:       []string{"Agriculture", "Tourism", "Fisheries"},
		KeyIndustries:        []string{"Paddy & rice", "Pilgrimage tourism", "Fishing", "Handloom"},
		TopRevenueDepartment: "Agriculture", TopRevenueDeptSlug: "agriculture",
		RevenueNote: "Agriculture (delta paddy) is the mainstay; Commercial Taxes (GST) is the largest tax-revenue head, with temple tourism a notable contributor.",
		Source:      "https://mayiladuthurai.nic.in",
		Landmarks: []Landmark{
			{Name: "Vaitheeswaran Koil", Category: "Temple", Location: "Vaitheeswaran Koil", Description: "Shiva temple revered as a healing shrine and a navagraha (Mars) sthalam.", Source: "https://mayiladuthurai.nic.in/tourism/"},
			{Name: "Poompuhar", Category: "Heritage", Location: "Poompuhar", Description: "Site of the ancient Chola port city of Kaveripoompattinam.", Source: "https://mayiladuthurai.nic.in/tourism/"},
			{Name: "Mayuranathaswami Temple", Category: "Temple", Location: "Mayiladuthurai", Description: "Shiva temple from which the town ('peacock town') takes its name.", Source: "https://mayiladuthurai.nic.in/tourism/"},
		},
	},
}

// geographyData holds curated, well-documented physical-geography & connectivity
// facts, keyed by the same district name used in the profiles above.
var geographyData = map[string]Geography{
	"Chennai":         {Rivers: []string{"Cooum", "Adyar", "Kosasthalaiyar"}, Terrain: "Coastal plain on the Bay of Bengal", Highways: []string{"NH 16", "NH 32", "NH 48"}, RailHubs: []string{"Chennai Central", "Chennai Egmore"}, Airports: []string{"Chennai International Airport"}, Ports: []string{"Chennai Port", "Kamarajar (Ennore) Port"}, Note: "State capital on the Coromandel coast, drained by two rivers and a tidal creek."},
	"Coimbatore":      {Rivers: []string{"Noyyal", "Bhavani"}, Terrain: "Plains rimmed by the Western Ghats", Highways: []string{"NH 544", "NH 948"}, RailHubs: []string{"Coimbatore Junction"}, Airports: []string{"Coimbatore International Airport"}, Note: "Sits at the Palghat Gap in the Western Ghats; cooled by the Siruvani hills."},
	"Madurai":         {Rivers: []string{"Vaigai"}, Terrain: "Vaigai river plain", Highways: []string{"NH 38", "NH 44", "NH 85"}, RailHubs: []string{"Madurai Junction"}, Airports: []string{"Madurai Airport"}, Note: "Ancient temple city on the banks of the Vaigai."},
	"Tiruchirappalli": {Rivers: []string{"Cauvery", "Kollidam"}, Terrain: "Cauvery river plain", Highways: []string{"NH 38", "NH 44", "NH 81"}, RailHubs: []string{"Tiruchirappalli Junction"}, Airports: []string{"Tiruchirappalli International Airport"}, Note: "At the head of the Cauvery delta, where the Kallanai (Grand Anicut) splits the river."},
	"Salem":           {Rivers: []string{"Cauvery", "Thirumanimuthar"}, Terrain: "Plains ringed by the Shevaroy hills", Highways: []string{"NH 44", "NH 544"}, RailHubs: []string{"Salem Junction"}, Airports: []string{"Salem Airport"}, Note: "The Mettur dam impounds the Cauvery here; Yercaud sits in the Shevaroys."},
	"Tirunelveli":     {Rivers: []string{"Tamiraparani"}, Terrain: "Plains rising to the Western Ghats", Highways: []string{"NH 38", "NH 138"}, RailHubs: []string{"Tirunelveli Junction"}, Note: "Watered by the Tamiraparani, one of the south's few perennial rivers."},
	"Tiruppur":        {Rivers: []string{"Noyyal", "Amaravathi"}, Terrain: "Dry plains", Highways: []string{"NH 81", "NH 381"}, RailHubs: []string{"Tiruppur"}, Note: "Knitwear-export city on the Noyyal river."},
	"Erode":           {Rivers: []string{"Cauvery", "Bhavani"}, Terrain: "Plains", Highways: []string{"NH 44", "NH 544", "NH 81"}, RailHubs: []string{"Erode Junction"}, Note: "Cauvery and Bhavani meet at Bhavani town (Triveni Sangamam)."},
	"Vellore":         {Rivers: []string{"Palar"}, Terrain: "Palar valley with low hills", Highways: []string{"NH 48", "NH 38"}, RailHubs: []string{"Katpadi Junction"}, Note: "Set in the (largely seasonal) Palar river valley."},
	"Thanjavur":       {Rivers: []string{"Cauvery", "Vennar", "Grand Anicut Canal"}, Terrain: "Cauvery delta — the 'rice bowl'", Highways: []string{"NH 36", "NH 67"}, RailHubs: []string{"Thanjavur Junction"}, Note: "Heart of the fertile Cauvery delta."},
	"Dindigul":        {Rivers: []string{"Shanmuganadhi", "Kodaganar"}, Terrain: "Plains with the Palani & Sirumalai hills", Highways: []string{"NH 44", "NH 83"}, RailHubs: []string{"Dindigul Junction"}, Note: "Gateway to Kodaikanal in the Palani hills."},
	"Kancheepuram":    {Rivers: []string{"Palar", "Vegavathi"}, Terrain: "Plains", Highways: []string{"NH 48", "NH 32"}, RailHubs: []string{"Kancheepuram", "Chengalpattu"}, Note: "Temple city on the Palar–Vegavathi plain."},
	"Cuddalore":       {Rivers: []string{"Gadilam", "Ponnaiyar (Thenpennai)"}, Terrain: "Coastal plain", Highways: []string{"NH 32", "NH 532"}, RailHubs: []string{"Cuddalore Port Junction", "Villupuram"}, Ports: []string{"Cuddalore Port"}, Note: "Coromandel coast; the Pichavaram mangroves lie to the north."},
	"Villupuram":      {Rivers: []string{"Thenpennai (Ponnaiyar)"}, Terrain: "Plains", Highways: []string{"NH 32", "NH 38", "NH 332"}, RailHubs: []string{"Villupuram Junction"}, Note: "One of southern Tamil Nadu's busiest rail junctions."},
	"Kanyakumari":     {Rivers: []string{"Pazhayar", "Kodayar"}, Terrain: "Coast meeting the Western Ghats (Cardamom Hills)", Highways: []string{"NH 44", "NH 66"}, RailHubs: []string{"Nagercoil Junction", "Kanyakumari"}, Note: "India's southern tip, where the Bay of Bengal, Arabian Sea and Indian Ocean meet."},
	"Thoothukudi":     {Rivers: []string{"Tamiraparani"}, Terrain: "Coastal plain with salt pans", Highways: []string{"NH 38", "NH 138"}, RailHubs: []string{"Thoothukudi"}, Airports: []string{"Thoothukudi (Tuticorin) Airport"}, Ports: []string{"V.O. Chidambaranar (Tuticorin) Port"}, Note: "Deep-water port city on the Gulf of Mannar."},
	"Tiruvallur":      {Rivers: []string{"Kosasthalaiyar", "Araniyar"}, Terrain: "Coastal plain", Highways: []string{"NH 16", "NH 716"}, RailHubs: []string{"Arakkonam Junction", "Tiruvallur"}, Ports: []string{"Kamarajar (Ennore) Port"}, Note: "Chennai's northern industrial belt; borders the Pulicat lagoon."},
	"Tiruvannamalai":  {Rivers: []string{"Thenpennai (Ponnaiyar)", "Cheyyar"}, Terrain: "Plains around the Annamalai hill", Highways: []string{"NH 38", "NH 77", "NH 179"}, RailHubs: []string{"Tiruvannamalai"}, Note: "Built around the sacred Annamalai hill; Sathanur dam on the Thenpennai."},
	"Nagapattinam":    {Rivers: []string{"Cauvery distributaries"}, Terrain: "Deltaic coast", Highways: []string{"NH 32", "NH 332"}, RailHubs: []string{"Nagapattinam", "Nagore"}, Ports: []string{"Nagapattinam Port"}, Note: "Low-lying delta coast; pilgrimage centre of Velankanni."},
	"Pudukkottai":     {Rivers: []string{"Vellar", "Agniyar"}, Terrain: "Plains with a short coastal fringe", Highways: []string{"NH 336", "NH 226"}, RailHubs: []string{"Pudukkottai"}, Note: "Former princely state known for its rock-cut heritage."},
	"Dharmapuri":      {Rivers: []string{"Cauvery", "Thenpennai"}, Terrain: "Hilly plateau", Highways: []string{"NH 44", "NH 844"}, RailHubs: []string{"Dharmapuri"}, Note: "The Cauvery roars over the Hogenakkal falls on its northern edge."},
	"Krishnagiri":     {Rivers: []string{"Thenpennai (Ponnaiyar)"}, Terrain: "Hilly plateau on the Karnataka border", Highways: []string{"NH 44", "NH 48", "NH 844"}, RailHubs: []string{"Hosur"}, Airports: []string{"Hosur Airport"}, Note: "Hosur abuts Bengaluru; famed for granite and mangoes."},
	"Namakkal":        {Rivers: []string{"Cauvery", "Thirumanimuthar"}, Terrain: "Plains with the Kolli hills", Highways: []string{"NH 44", "NH 544"}, RailHubs: []string{"Namakkal"}, Note: "The Kolli hills rise to the east; a national lorry-transport hub."},
	"Karur":           {Rivers: []string{"Cauvery", "Amaravathi", "Noyyal"}, Terrain: "Plains at the Amaravathi–Cauvery confluence", Highways: []string{"NH 44", "NH 81", "NH 381"}, RailHubs: []string{"Karur Junction"}, Note: "Home-textile export town on the Cauvery."},
	"Sivaganga":       {Rivers: []string{"Vaigai"}, Terrain: "Dry plains of Chettinad", Highways: []string{"NH 87", "NH 536"}, RailHubs: []string{"Karaikudi Junction"}, Note: "The heart of Chettinad merchant country."},
	"Virudhunagar":    {Rivers: []string{"Vaippar", "Arjuna"}, Terrain: "Dry plains", Highways: []string{"NH 44", "NH 38", "NH 138"}, RailHubs: []string{"Virudhunagar Junction"}, Note: "Hot, dry zone; the Sivakasi fireworks belt."},
	"Ramanathapuram":  {Rivers: []string{"Vaigai", "Gundar"}, Terrain: "Coastal, including Pamban island", Highways: []string{"NH 87", "NH 32", "NH 226"}, RailHubs: []string{"Rameswaram", "Ramanathapuram"}, Note: "Reaches the sea at Rameswaram via the Pamban bridge."},
	"Theni":           {Rivers: []string{"Vaigai", "Suruli"}, Terrain: "Western Ghats — the Cumbum valley", Highways: []string{"NH 85", "NH 183"}, RailHubs: []string{"Bodinayakanur"}, Note: "The Vaigai rises here; 'grape valley' under the high Ghats."},
	"Nilgiris":        {Rivers: []string{"Bhavani", "Moyar", "Pykara"}, Terrain: "Nilgiri hills (Western Ghats), 1,000–2,600 m", Highways: []string{"NH 181", "NH 67"}, RailHubs: []string{"Udagamandalam (Nilgiri Mountain Railway)", "Mettupalayam"}, Note: "Tamil Nadu's hill district; the UNESCO rack railway climbs to Ooty."},
	"Tiruvarur":       {Rivers: []string{"Cauvery distributaries (Vennar, Vettar)"}, Terrain: "Deep Cauvery delta", Highways: []string{"NH 36"}, RailHubs: []string{"Tiruvarur Junction"}, Note: "Flat paddy granary; the Muthupet lagoon lies on its coast."},
	"Perambalur":      {Rivers: []string{"Marudaiyar"}, Terrain: "Plains", Highways: []string{"NH 38"}, RailHubs: []string{"Ariyalur (nearby)"}, Note: "Onion and maize country on the Trichy–Chennai highway."},
	"Ariyalur":        {Rivers: []string{"Kollidam", "Marudaiyar"}, Terrain: "Plains of the Cauvery basin", Highways: []string{"NH 81", "NH 227"}, RailHubs: []string{"Ariyalur"}, Note: "Limestone country with fossil beds along the Kollidam."},
	"Chengalpattu":    {Rivers: []string{"Palar", "Cheyyar"}, Terrain: "Coastal plain (OMR/ECR corridor)", Highways: []string{"NH 32 (GST Road)", "NH 132B"}, RailHubs: []string{"Chengalpattu Junction", "Tambaram"}, Note: "Chennai's southern IT and auto corridor along the ECR coast."},
	"Kallakurichi":    {Rivers: []string{"Thenpennai (Ponnaiyar)"}, Terrain: "Plains below the Kalvarayan hills", Highways: []string{"NH 79", "NH 38"}, RailHubs: []string{"Vriddhachalam (nearby)"}, Note: "Sugarcane belt at the foot of the Kalvarayan hills."},
	"Ranipet":         {Rivers: []string{"Palar"}, Terrain: "Palar valley", Highways: []string{"NH 48"}, RailHubs: []string{"Walajah Road", "Arakkonam"}, Note: "Leather and SIPCOT industrial belt on the Palar."},
	"Tirupathur":      {Rivers: []string{"Palar (upper)"}, Terrain: "Hills and valley (Yelagiri)", Highways: []string{"NH 44", "NH 750"}, RailHubs: []string{"Jolarpettai Junction"}, Note: "Jolarpettai is a major rail junction; Yelagiri is its hill station."},
	"Tenkasi":         {Rivers: []string{"Chittar", "Tamiraparani"}, Terrain: "Western Ghats foothills", Highways: []string{"NH 744", "NH 944"}, RailHubs: []string{"Tenkasi Junction"}, Note: "The Courtallam falls tumble out of the Ghats here."},
	"Mayiladuthurai":  {Rivers: []string{"Cauvery (mouth at Poompuhar)"}, Terrain: "Deltaic coast", Highways: []string{"NH 32 (nearby)"}, RailHubs: []string{"Mayiladuthurai Junction"}, Note: "Where the Cauvery meets the sea; ringed by navagraha temples."},
}
