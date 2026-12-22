package heritagedata

// Operators whose tours we list. All are owned by the Government of Tamil Nadu
// or the Government of India.
const (
	OperatorTTDC  = "ttdc"  // Tamil Nadu Tourism Development Corporation
	OperatorTNSTC = "tnstc" // Tamil Nadu State Transport Corporation
	OperatorIRCTC = "irctc" // Indian Railway Catering and Tourism Corporation
)

// ToursCheckedOn is when the list below was last read from the operators' pages.
const ToursCheckedOn = "2026-12-22"

// Tour is one tour sold by a government operator. Fares are never stored here:
// they change, so the page reads them from the operator (internal/tourfares).
type Tour struct {
	Operator string
	// Code is the operator's own code: the TTDC tour number, the IRCTC package
	// code, or a word of the package heading on the TNSTC page.
	Code   string
	Title  Text
	Route  Text
	When   Text
	From   []string // starting cities, see TourCities
	Days   int
	For    []string // interests, see Interests
	Places []string // slugs of catalog places on the route
	Trip   string   // our own guide for the same route
	Until  string   // YYYY-MM-DD, for a tour that runs for a season
}

// ID is stable and unique across operators.
func (t Tour) ID() string { return t.Operator + "-" + t.Code }

// URL is the operator's page where the tour is described and booked.
func (t Tour) URL() string {
	switch t.Operator {
	case OperatorTTDC:
		return "https://www.ttdcbooking.com/tours/" + t.Code
	case OperatorIRCTC:
		return "https://www.irctctourism.com/pacakage_description?packageCode=" + t.Code // their spelling
	default:
		return "https://www.tnstc.in/OTRSOnline/jqreq.do?hiddenAction=Package"
	}
}

// Interest and city ids shared with the page.
var (
	Interests  = []string{"pilgrim", "hills", "sea", "heritage", "city", "trek"}
	TourCities = map[string]Text{
		"chennai":     {"Chennai", "சென்னை"},
		"kumbakonam":  {"Kumbakonam", "கும்பகோணம்"},
		"madurai":     {"Madurai", "மதுரை"},
		"tiruchendur": {"Tiruchendur", "திருச்செந்தூர்"},
		"tirunelveli": {"Tirunelveli", "திருநெல்வேலி"},
		"kanyakumari": {"Kanyakumari", "கன்னியாகுமரி"},
		"coimbatore":  {"Coimbatore", "கோயம்புத்தூர்"},
		"bengaluru":   {"Bengaluru", "பெங்களூரு"},
		"hyderabad":   {"Hyderabad", "ஹைதராபாத்"},
	}
)

// ToursForTrip returns the tours that follow one of our trips.
func ToursForTrip(slug string) []Tour {
	return toursWhere(func(t Tour) bool { return t.Trip == slug })
}

// ToursForPlace returns the tours that stop at a place.
func ToursForPlace(slug string) []Tour {
	return toursWhere(func(t Tour) bool {
		for _, p := range t.Places {
			if p == slug {
				return true
			}
		}
		return false
	})
}

func toursWhere(keep func(Tour) bool) []Tour {
	out := []Tour{}
	for _, t := range Tours {
		if keep(t) {
			out = append(out, t)
		}
	}
	return out
}

var (
	askDates   = Text{"Dates on the TTDC page", "நாட்கள் TTDC பக்கத்தில்"}
	satSun     = Text{"Saturday and Sunday", "சனி, ஞாயிறு"}
	thursdays  = Text{"Every Thursday", "ஒவ்வொரு வியாழக்கிழமையும்"}
	monToWed   = Text{"Monday to Wednesday", "திங்கள் முதல் புதன் வரை"}
	chennai    = []string{"chennai"}
	pilgrim    = []string{"pilgrim"}
	hills      = []string{"hills"}
	pilgrimSea = []string{"pilgrim", "sea"}
	trekHills  = []string{"trek", "hills"}

	sixMurugan = []string{"tiruttani-murugan-temple", "swamimalai-murugan-temple", "palani-murugan-temple", "tiruchendur-murugan-temple", "thiruparankundram-murugan-temple", "pazhamudircholai-murugan-temple"}
	nineGraha  = []string{"thingalur-kailasanathar-temple", "alangudi-apatsahayesvarar-temple", "thirunageswaram-naganathar-temple", "suriyanar-koil", "kanjanur-agniswarar-temple", "vaitheeswaran-koil", "thiruvenkadu-swetharanyeswarar-temple", "keezhaperumpallam-naganathar-temple"}
	mamalla    = []string{"shore-temple-mamallapuram", "pancha-rathas-mamallapuram", "arjunas-penance-mamallapuram"}
	kanchi     = []string{"kamakshi-amman-temple-kanchipuram", "ekambareswarar-temple-kanchipuram", "varadharaja-perumal-temple-kanchipuram"}
	ooty       = []string{"ooty-botanical-gardens", "doddabetta-peak"}
	southTip   = []string{"kumari-amman-temple-kanyakumari", "vivekananda-rock-memorial", "tiruchendur-murugan-temple", "ramanathaswamy-temple-rameswaram", "dhanushkodi", "meenakshi-amman-temple-madurai"}
)

// Tours within Tamil Nadu, in display order: shortest first for each operator.
// Left out: tours that mostly visit other states, one-off departures, and
// tours whose page does not say where they go.
var Tours = []Tour{
	// ── TTDC ── https://www.ttdcbooking.com/tours
	{Operator: OperatorTTDC, Code: "51", Title: Text{"Chennai double-decker ride", "சென்னை இரட்டை அடுக்குப் பேருந்துப் பயணம்"}, Route: Text{"Marina, Santhome, the lighthouse, High Court, war memorial and Egmore side landmarks from the top deck", "மெரினா, சாந்தோம், கலங்கரை விளக்கம், உயர் நீதிமன்றம், போர் நினைவுச்சின்னம் — மேல் தளத்திலிருந்து"}, When: askDates, From: chennai, Days: 1, For: []string{"city"}, Places: []string{"marina-beach-chennai", "santhome-basilica", "madras-high-court", "fort-st-george-chennai"}, Trip: "chennai-one-day"},
	{Operator: OperatorTTDC, Code: "8", Title: Text{"Mamallapuram in a day", "ஒரு நாள் மாமல்லபுரம்"}, Route: Text{"Mamallapuram monuments, Muttukadu boat house", "மாமல்லபுரம் சின்னங்கள், முட்டுக்காடு படகு இல்லம்"}, When: askDates, From: chennai, Days: 1, For: []string{"heritage", "sea"}, Places: mamalla, Trip: "mamallapuram-day-trip"},
	{Operator: OperatorTTDC, Code: "10", Title: Text{"Kanchipuram and Mamallapuram in a day", "ஒரு நாள் காஞ்சிபுரம், மாமல்லபுரம்"}, Route: Text{"Kamakshi Amman, Ekambaranathar, Varadharaja Perumal, Shore Temple, Five Rathas, Muttukadu", "காமாட்சி அம்மன், ஏகாம்பரநாதர், வரதராஜப் பெருமாள், கடற்கரைக் கோயில், ஐந்து ரதங்கள், முட்டுக்காடு"}, When: askDates, From: chennai, Days: 1, For: []string{"pilgrim", "heritage"}, Places: append(append([]string{}, kanchi...), mamalla...), Trip: "kanchipuram-day-trip"},
	{Operator: OperatorTTDC, Code: "13", Title: Text{"Girivalam bus to Tiruvannamalai", "திருவண்ணாமலை கிரிவலப் பேருந்து"}, Route: Text{"Chennai to the Arunachala hill and back for the full moon walk", "பௌர்ணமி கிரிவலத்திற்குச் சென்னையிலிருந்து சென்று திரும்புதல்"}, When: Text{"Full moon days", "பௌர்ணமி நாட்கள்"}, From: chennai, Days: 1, For: pilgrim, Places: []string{"annamalaiyar-temple-tiruvannamalai"}, Trip: GirivalamTrip},
	{Operator: OperatorTTDC, Code: "50", Title: Text{"Murugan temples of south Chennai", "தென் சென்னை முருகன் கோயில்கள்"}, Route: Text{"Vallakottai, Kundrathur, Thiruporur, Thiruvanmiyur", "வல்லக்கோட்டை, குன்றத்தூர், திருப்போரூர், திருவான்மியூர்"}, When: askDates, From: chennai, Days: 1, For: pilgrim},
	{Operator: OperatorTTDC, Code: "49", Title: Text{"Murugan temples of north Chennai", "வட சென்னை முருகன் கோயில்கள்"}, Route: Text{"Kandakottam, Mint, Siruvapuri, Vadapalani, Teynampet", "கந்தகோட்டம், மின்ட், சிறுவாபுரி, வடபழனி, தேனாம்பேட்டை"}, When: askDates, From: chennai, Days: 1, For: pilgrim, Places: []string{"vadapalani-murugan-temple"}},
	{Operator: OperatorTTDC, Code: "11", Title: Text{"Sakthi temples around Chennai", "சென்னையைச் சுற்றிச் சக்தி தலங்கள்"}, Route: Text{"Tiruvottiyur, Melur, Panjetty, Thirumullaivoyal, Thiruverkadu, Mangadu", "திருவொற்றியூர், மேலூர், பஞ்செட்டி, திருமுல்லைவாயில், திருவேற்காடு, மாங்காடு"}, When: askDates, From: chennai, Days: 1, For: pilgrim, Places: []string{"mangadu-kamakshi-amman-temple"}},
	{Operator: OperatorTTDC, Code: "15", Title: Text{"Narasimha temples on Swathi day", "சுவாதி நாளில் நரசிம்மர் தலங்கள்"}, Route: Text{"Poovarasankuppam, Singirikudi, Parikkal", "பூவரசன்குப்பம், சிங்கிரிகுடி, பரிக்கல்"}, When: Text{"Swathi star days", "சுவாதி நட்சத்திர நாட்கள்"}, From: chennai, Days: 1, For: pilgrim},
	{Operator: OperatorTTDC, Code: "16", Title: Text{"Sripuram Golden Temple and Vellore", "ஸ்ரீபுரம் பொற்கோயிலும் வேலூரும்"}, Route: Text{"Rathinagiri Murugan, Jalakandeswarar in Vellore fort, Sripuram", "இரத்தினகிரி முருகன், வேலூர்க் கோட்டை ஜலகண்டேசுவரர், ஸ்ரீபுரம்"}, When: satSun, From: chennai, Days: 1, For: []string{"pilgrim", "heritage"}, Places: []string{"sripuram-golden-temple", "vellore-fort"}},
	{Operator: OperatorTTDC, Code: "54", Title: Text{"Nava Tirupati in half a day", "அரை நாளில் நவ திருப்பதி"}, Route: Text{"The nine Vishnu temples along the Thamirabarani", "தாமிரபரணிக் கரையின் ஒன்பது பெருமாள் கோயில்கள்"}, When: askDates, From: []string{"tiruchendur"}, Days: 1, For: pilgrim},
	{Operator: OperatorTTDC, Code: "53", Title: Text{"Nava Kailayam in a day", "ஒரு நாளில் நவ கைலாயம்"}, Route: Text{"The nine Shiva temples from Papanasam to Serndhapoomangalam", "பாபநாசம் முதல் சேர்ந்தபூமங்கலம் வரை ஒன்பது சிவன் கோயில்கள்"}, When: askDates, From: []string{"tiruchendur"}, Days: 1, For: pilgrim},
	{Operator: OperatorTTDC, Code: "56", Title: Text{"Kanchipuram, Sholingur and Vellore", "காஞ்சிபுரம், சோளிங்கர், வேலூர்"}, Route: Text{"Kanchipuram temples, Sholingur by cable car, Vellore fort, Rathinagiri, Melpadi", "காஞ்சிக் கோயில்கள், கம்பிவட ஊர்தியில் சோளிங்கர், வேலூர்க் கோட்டை, இரத்தினகிரி, மேல்பாடி"}, When: askDates, From: chennai, Days: 2, For: []string{"pilgrim", "heritage"}, Places: []string{"kamakshi-amman-temple-kanchipuram", "vellore-fort", "sripuram-golden-temple"}},
	{Operator: OperatorTTDC, Code: "57", Title: Text{"Mailam, Gingee and Tiruvannamalai", "மயிலம், செஞ்சி, திருவண்ணாமலை"}, Route: Text{"Mailam Murugan, Gingee fort, Tiruvannamalai, Aadhi Thiruvarangam", "மயிலம் முருகன், செஞ்சிக் கோட்டை, திருவண்ணாமலை, ஆதி திருவரங்கம்"}, When: askDates, From: chennai, Days: 2, For: []string{"pilgrim", "heritage"}, Places: []string{"gingee-fort", "annamalaiyar-temple-tiruvannamalai"}},
	{Operator: OperatorTTDC, Code: "58", Title: Text{"Pichavaram, Chidambaram and Pondicherry", "பிச்சாவரம், சிதம்பரம், புதுச்சேரி"}, Route: Text{"Auroville, Pondicherry, sunrise boating at Pichavaram, Chidambaram, Gangaikonda Cholapuram", "ஆரோவில், புதுச்சேரி, பிச்சாவரத்தில் சூரியோதயப் படகுப் பயணம், சிதம்பரம், கங்கைகொண்ட சோழபுரம்"}, When: askDates, From: chennai, Days: 2, For: []string{"sea", "heritage"}, Places: []string{"pichavaram-mangroves", "nataraja-temple-chidambaram", "gangaikonda-cholapuram"}},
	{Operator: OperatorTTDC, Code: "59", Title: Text{"Yercaud by the Kalvarayan hills", "கல்வராயன் மலை வழியே ஏற்காடு"}, Route: Text{"Tiruvannamalai, Kalvarayan hills, Yercaud viewpoints, Karumanthurai fruit farm", "திருவண்ணாமலை, கல்வராயன் மலை, ஏற்காடு காட்சிமுனைகள், கருமந்துறை பழப்பண்ணை"}, When: askDates, From: chennai, Days: 2, For: hills, Places: []string{"annamalaiyar-temple-tiruvannamalai", "kalvarayan-hills", "yercaud-lake"}},
	{Operator: OperatorTTDC, Code: "6", Title: Text{"The nine Navagraha temples", "ஒன்பது நவக்கிரகத் தலங்கள்"}, Route: Text{"All nine planet temples, with nights at Thirukkadaiyur and Thanjavur", "ஒன்பது நவக்கிரகத் தலங்களும்; திருக்கடையூர், தஞ்சாவூரில் தங்கல்"}, When: askDates, From: chennai, Days: 3, For: pilgrim, Places: nineGraha, Trip: "navagraha-temples"},
	{Operator: OperatorTTDC, Code: "55", Title: Text{"Chola heritage trail with a historian", "வரலாற்றாளருடன் சோழர் பாரம்பரியப் பயணம்"}, Route: Text{"Chola temples around Thanjavur, with talks on the way", "தஞ்சாவூர்ப் பகுதிச் சோழர் கோயில்கள், வழியில் உரைகளுடன்"}, When: askDates, From: chennai, Days: 3, For: []string{"heritage"}, Trip: "chola-temples"},
	{Operator: OperatorTTDC, Code: "22", Title: Text{"Tiruchendur and Rameswaram", "திருச்செந்தூர், இராமேசுவரம்"}, Route: Text{"Tiruchendur, Uthirakosamangai, Rameswaram, Dhanushkodi, Thirupullani", "திருச்செந்தூர், உத்திரகோசமங்கை, இராமேசுவரம், தனுஷ்கோடி, திருப்புல்லாணி"}, When: askDates, From: chennai, Days: 3, For: pilgrimSea, Places: []string{"tiruchendur-murugan-temple", "ramanathaswamy-temple-rameswaram", "dhanushkodi", "pamban-bridge"}, Trip: "rameswaram-two-days"},
	{Operator: OperatorTTDC, Code: "5", Title: Text{"Ooty", "ஊட்டி"}, Route: Text{"Botanical garden, boat house, Doddabetta, tea estate, rose garden", "தாவரவியல் பூங்கா, படகு இல்லம், தொட்டபெட்டா, தேயிலைத் தோட்டம், ரோஜாப் பூங்கா"}, When: askDates, From: chennai, Days: 3, For: hills, Places: ooty},
	{Operator: OperatorTTDC, Code: "4", Title: Text{"Kodaikanal", "கொடைக்கானல்"}, Route: Text{"Pillar Rocks, Green Valley View, Coaker's Walk, the lake, Silver Cascade", "தூண் பாறைகள், பசுமைப் பள்ளத்தாக்கு, கோக்கர்ஸ் நடைபாதை, ஏரி, வெள்ளி அருவி"}, When: askDates, From: chennai, Days: 3, For: hills, Places: []string{"kodaikanal-lake"}},
	{Operator: OperatorTTDC, Code: "20", Title: Text{"Yercaud and Hogenakkal", "ஏற்காடு, ஒகேனக்கல்"}, Route: Text{"Yercaud viewpoints and lake, Hogenakkal falls", "ஏற்காடு காட்சிமுனைகள், ஏரி, ஒகேனக்கல் அருவி"}, When: askDates, From: chennai, Days: 3, For: hills, Places: []string{"yercaud-lake", "hogenakkal-falls"}},
	{Operator: OperatorTTDC, Code: "25", Title: Text{"Courtallam falls", "குற்றாலம் அருவிகள்"}, Route: Text{"Courtallam, Tenkasi, Srivilliputhur", "குற்றாலம், தென்காசி, ஸ்ரீவில்லிபுத்தூர்"}, When: askDates, From: chennai, Days: 3, For: []string{"hills", "pilgrim"}, Places: []string{"courtallam-falls", "kasi-viswanathar-temple-tenkasi", "srivilliputhur-andal-temple"}},
	{Operator: OperatorTTDC, Code: "60", Title: Text{"Kolli Hills", "கொல்லிமலை"}, Route: Text{"Agaya Gangai falls, spice farm, Dark Sky Park, Namakkal, Thiruvakkarai fossil park", "ஆகாய கங்கை அருவி, வாசனைப் பயிர்த் தோட்டம், இருள்வான் பூங்கா, நாமக்கல், திருவக்கரை கல்மரப் பூங்கா"}, When: askDates, From: chennai, Days: 3, For: hills, Places: []string{"kolli-hills"}},
	{Operator: OperatorTTDC, Code: "42", Title: Text{"Ooty with a shola forest walk", "சோலைக்காட்டு நடையுடன் ஊட்டி"}, Route: Text{"Doddabetta, botanical garden, trek at Longwood Shola, Coonoor", "தொட்டபெட்டா, தாவரவியல் பூங்கா, லாங்வுட் சோலை நடை, குன்னூர்"}, When: askDates, From: chennai, Days: 3, For: trekHills, Places: ooty},
	{Operator: OperatorTTDC, Code: "47", Title: Text{"Nilgiri trek to the Porivarai rock paintings", "பொறிவரை பாறை ஓவியங்களுக்கு நீலகிரி மலையேற்றம்"}, Route: Text{"Doddabetta, Pykara, Coonoor, trek from Karikaiyur, Dolphin's Nose", "தொட்டபெட்டா, பைக்காரா, குன்னூர், கரிக்கையூர் மலையேற்றம், டால்ஃபின் நோஸ்"}, When: askDates, From: chennai, Days: 3, For: trekHills, Places: ooty},
	{Operator: OperatorTTDC, Code: "44", Title: Text{"Courtallam with the Theerthaparai trek", "தீர்த்தப்பாறை மலையேற்றத்துடன் குற்றாலம்"}, Route: Text{"Main Falls, Five Falls, Thalayanai forest camp, Srivilliputhur", "பேரருவி, ஐந்தருவி, தலையணை வன முகாம், ஸ்ரீவில்லிபுத்தூர்"}, When: askDates, From: chennai, Days: 3, For: trekHills, Places: []string{"courtallam-falls", "srivilliputhur-andal-temple"}},
	{Operator: OperatorTTDC, Code: "48", Title: Text{"Madurai with the Kutladampatti falls trek", "குட்லாடம்பட்டி அருவி மலையேற்றத்துடன் மதுரை"}, Route: Text{"Madurai temples, Thadagai forest trail, Kutladampatti falls", "மதுரைக் கோயில்கள், தாடகை வனப் பாதை, குட்லாடம்பட்டி அருவி"}, When: askDates, From: chennai, Days: 3, For: []string{"trek", "heritage"}, Places: []string{"meenakshi-amman-temple-madurai"}},
	{Operator: OperatorTTDC, Code: "2", Title: Text{"The six Murugan temples (Arupadai Veedu)", "முருகனின் அறுபடை வீடுகள்"}, Route: Text{"Tiruttani, Swamimalai, Palani, Thiruparankundram, Tiruchendur, Pazhamudircholai", "திருத்தணி, சுவாமிமலை, பழனி, திருப்பரங்குன்றம், திருச்செந்தூர், பழமுதிர்சோலை"}, When: askDates, From: chennai, Days: 4, For: pilgrim, Places: sixMurugan, Trip: "six-murugan-temples"},
	{Operator: OperatorTTDC, Code: "61", Title: Text{"Madurai, Keeladi and Kodaikanal", "மதுரை, கீழடி, கொடைக்கானல்"}, Route: Text{"Meenakshi temple, Keeladi museum, the jallikattu arena, Kodaikanal, Poombarai, Mannavanur", "மீனாட்சி அம்மன் கோயில், கீழடி அருங்காட்சியகம், ஜல்லிக்கட்டு அரங்கம், கொடைக்கானல், பூம்பாறை, மன்னவனூர்"}, When: askDates, From: []string{"chennai", "madurai"}, Days: 4, For: []string{"hills", "heritage"}, Places: []string{"meenakshi-amman-temple-madurai", "keeladi-excavation-site", "kodaikanal-lake"}, Trip: "madurai-two-days"},
	{Operator: OperatorTTDC, Code: "62", Title: Text{"Temples from Mamallapuram to Kanchipuram", "மாமல்லபுரம் முதல் காஞ்சிபுரம் வரை கோயில்கள்"}, Route: Text{"Mylapore, Triplicane, Mamallapuram, Pondicherry, Tiruvannamalai, Kanchipuram", "மயிலாப்பூர், திருவல்லிக்கேணி, மாமல்லபுரம், புதுச்சேரி, திருவண்ணாமலை, காஞ்சிபுரம்"}, When: askDates, From: chennai, Days: 4, For: []string{"pilgrim", "heritage"}, Places: append([]string{"kapaleeshwarar-temple-mylapore", "parthasarathy-temple-triplicane", "annamalaiyar-temple-tiruvannamalai", "kamakshi-amman-temple-kanchipuram"}, mamalla...)},
	{Operator: OperatorTTDC, Code: "36", Title: Text{"Madurai, Rameswaram and Kanyakumari", "மதுரை, இராமேசுவரம், கன்னியாகுமரி"}, Route: Text{"Meenakshi temple, Keeladi, Rameswaram, Kalam memorial, Kanyakumari", "மீனாட்சி அம்மன் கோயில், கீழடி, இராமேசுவரம், கலாம் நினைவகம், கன்னியாகுமரி"}, When: askDates, From: []string{"madurai"}, Days: 5, For: pilgrimSea, Places: []string{"meenakshi-amman-temple-madurai", "keeladi-excavation-site", "ramanathaswamy-temple-rameswaram", "kumari-amman-temple-kanyakumari", "vivekananda-rock-memorial"}, Trip: "kanyakumari-two-days"},
	{Operator: OperatorTTDC, Code: "63", Title: Text{"Northern circuit: temples, forts and hills", "வட தமிழகம்: கோயில்கள், கோட்டைகள், மலைகள்"}, Route: Text{"Kanchipuram, Vellore, Yelagiri, Tiruvannamalai, Gingee, Pondicherry, Mamallapuram", "காஞ்சிபுரம், வேலூர், ஏலகிரி, திருவண்ணாமலை, செஞ்சி, புதுச்சேரி, மாமல்லபுரம்"}, When: askDates, From: chennai, Days: 6, For: []string{"heritage", "hills"}, Places: append([]string{"vellore-fort", "yelagiri-hills", "annamalaiyar-temple-tiruvannamalai", "gingee-fort"}, mamalla...)},
	{Operator: OperatorTTDC, Code: "1", Title: Text{"Tamil Nadu in 8 days", "8 நாட்களில் தமிழ்நாடு"}, Route: Text{"Pichavaram, Chidambaram, Nagore, Velankanni, Thanjavur, Rameswaram, Kanyakumari, Madurai, Kodaikanal, Tiruchirappalli", "பிச்சாவரம், சிதம்பரம், நாகூர், வேளாங்கண்ணி, தஞ்சாவூர், இராமேசுவரம், கன்னியாகுமரி, மதுரை, கொடைக்கானல், திருச்சிராப்பள்ளி"}, When: askDates, From: chennai, Days: 8, For: []string{"pilgrim", "heritage", "hills", "sea"}, Places: []string{"pichavaram-mangroves", "nataraja-temple-chidambaram", "vaitheeswaran-koil", "nagore-dargah", "velankanni-basilica", "brihadisvara-temple-thanjavur", "ramanathaswamy-temple-rameswaram", "suchindram-thanumalayan-temple", "kumari-amman-temple-kanyakumari", "meenakshi-amman-temple-madurai", "kodaikanal-lake", "sri-ranganathaswamy-temple-srirangam"}, Trip: "coromandel-shrines"},
	{Operator: OperatorTTDC, Code: "64", Title: Text{"Tamil Nadu in 9 days, coast to hills", "9 நாட்களில் கடல் முதல் மலை வரை"}, Route: Text{"Mamallapuram, Pichavaram, Thanjavur, Chettinad, Rameswaram, Kanyakumari, Madurai, Kodaikanal, Tiruchirappalli", "மாமல்லபுரம், பிச்சாவரம், தஞ்சாவூர், செட்டிநாடு, இராமேசுவரம், கன்னியாகுமரி, மதுரை, கொடைக்கானல், திருச்சிராப்பள்ளி"}, When: askDates, From: chennai, Days: 9, For: []string{"heritage", "sea", "hills"}, Places: append([]string{"pichavaram-mangroves", "nataraja-temple-chidambaram", "brihadisvara-temple-thanjavur", "kallanai-grand-anicut", "rockfort-tiruchirappalli", "sri-ranganathaswamy-temple-srirangam", "ramanathaswamy-temple-rameswaram", "dhanushkodi", "tiruchendur-murugan-temple", "meenakshi-amman-temple-madurai", "kodaikanal-lake"}, mamalla...)},
	{Operator: OperatorTTDC, Code: "65", Title: Text{"Tamil Nadu in 10 days, with the Western Ghats", "10 நாட்களில் மேற்குத் தொடர்ச்சி மலையுடன்"}, Route: Text{"Mamallapuram, Pichavaram, Kumbakonam, Thanjavur, Chettinad, Rameswaram, Madurai, Kodaikanal, Palani, Anamalai, Coimbatore", "மாமல்லபுரம், பிச்சாவரம், கும்பகோணம், தஞ்சாவூர், செட்டிநாடு, இராமேசுவரம், மதுரை, கொடைக்கானல், பழனி, ஆனைமலை, கோயம்புத்தூர்"}, When: askDates, From: chennai, Days: 10, For: []string{"heritage", "hills"}, Places: append([]string{"pichavaram-mangroves", "nataraja-temple-chidambaram", "brihadisvara-temple-thanjavur", "kanadukathan-chettinad", "ramanathaswamy-temple-rameswaram", "dhanushkodi", "meenakshi-amman-temple-madurai", "kodaikanal-lake", "palani-murugan-temple", "anamalai-tiger-reserve"}, mamalla...)},

	// ── TNSTC ── https://www.tnstc.in/OTRSOnline/jqreq.do?hiddenAction=Package
	{Operator: OperatorTNSTC, Code: "navagraha", Title: Text{"Nine Navagraha temples in one day by bus", "ஒரே நாளில் ஒன்பது நவக்கிரகத் தலங்கள், பேருந்தில்"}, Route: Text{"Thingalur, Alangudi, Thirunageswaram, Suriyanar Koil, Kanjanur, Vaitheeswaran Koil, Keezhaperumpallam, Thiruvenkadu, Thirunallar", "திங்களூர், ஆலங்குடி, திருநாகேசுவரம், சூரியனார் கோயில், கஞ்சனூர், வைத்தீசுவரன் கோயில், கீழப்பெரும்பள்ளம், திருவெண்காடு, திருநள்ளாறு"}, When: Text{"Every day at 05:00; AC bus Thursday to Sunday at 05:15", "தினமும் 05:00; குளிர்சாதனப் பேருந்து வியாழன் முதல் ஞாயிறு வரை 05:15"}, From: []string{"kumbakonam"}, Days: 1, For: pilgrim, Places: nineGraha, Trip: "navagraha-temples"},
	{Operator: OperatorTNSTC, Code: "murugan", Title: Text{"Murugan temples of the delta by bus", "டெல்டா முருகன் தலங்கள், பேருந்தில்"}, Route: Text{"Swamimalai, Ettukudi, Enkan, Poravachery, Sikkal, Eragaram", "சுவாமிமலை, எட்டுக்குடி, எண்கண், பொரவச்சேரி, சிக்கல், ஏரகரம்"}, When: Text{"Saturday and Sunday at 06:30", "சனி, ஞாயிறு 06:30"}, From: []string{"kumbakonam"}, Days: 1, For: pilgrim, Places: []string{"swamimalai-murugan-temple"}},
	{Operator: OperatorTNSTC, Code: "divya", Title: Text{"Divya Desam temples of Thirunangur by bus", "திருநாங்கூர் திவ்ய தேசங்கள், பேருந்தில்"}, Route: Text{"14 Vishnu temples around Sirkazhi and Kumbakonam", "சீர்காழி, கும்பகோணம் பகுதியின் 14 பெருமாள் கோயில்கள்"}, When: Text{"Saturday and Sunday at 05:00", "சனி, ஞாயிறு 05:00"}, From: []string{"kumbakonam"}, Days: 1, For: pilgrim},
	{Operator: OperatorTNSTC, Code: "navakailayam", Title: Text{"Nava Kailayam temples by bus, Margazhi season", "மார்கழி நவ கைலாயம், பேருந்தில்"}, Route: Text{"The nine Shiva temples along the Thamirabarani, from Papanasam", "பாபநாசம் முதல் தாமிரபரணிக் கரையின் ஒன்பது சிவன் கோயில்கள்"}, When: Text{"Until 10 January 2027, from 06:15", "10 ஜனவரி 2027 வரை, 06:15 முதல்"}, From: []string{"tirunelveli"}, Days: 1, For: pilgrim, Until: "2027-01-10"},

	// ── IRCTC ── https://www.irctctourism.com
	{Operator: OperatorIRCTC, Code: "SMH110", Title: Text{"Mamallapuram and Pondicherry by car", "மாமல்லபுரம், புதுச்சேரி, காரில்"}, Route: Text{"Pondicherry, Auroville, Shore Temple, Five Rathas", "புதுச்சேரி, ஆரோவில், கடற்கரைக் கோயில், ஐந்து ரதங்கள்"}, When: monToWed, From: chennai, Days: 2, For: []string{"heritage", "sea"}, Places: []string{"shore-temple-mamallapuram", "pancha-rathas-mamallapuram"}, Trip: "mamallapuram-day-trip"},
	{Operator: OperatorIRCTC, Code: "SMR107", Title: Text{"Madurai and Rameswaram weekend by Vande Bharat", "வந்தே பாரத்தில் மதுரை, இராமேசுவரம் வார இறுதி"}, Route: Text{"Meenakshi temple, Nayakkar palace, Kalam memorial, Dhanushkodi, Rameswaram", "மீனாட்சி அம்மன் கோயில், நாயக்கர் மகால், கலாம் நினைவகம், தனுஷ்கோடி, இராமேசுவரம்"}, When: Text{"Every Friday", "ஒவ்வொரு வெள்ளிக்கிழமையும்"}, From: chennai, Days: 3, For: pilgrimSea, Places: []string{"meenakshi-amman-temple-madurai", "thirumalai-nayakkar-mahal", "gandhi-memorial-museum-madurai", "dhanushkodi", "ramanathaswamy-temple-rameswaram"}, Trip: "rameswaram-two-days"},
	{Operator: OperatorIRCTC, Code: "SMH54", Title: Text{"Kanyakumari, Rameswaram and Madurai by car", "கன்னியாகுமரி, இராமேசுவரம், மதுரை, காரில்"}, Route: Text{"Kanyakumari, Tiruchendur, Rameswaram, Madurai", "கன்னியாகுமரி, திருச்செந்தூர், இராமேசுவரம், மதுரை"}, When: monToWed, From: []string{"kanyakumari"}, Days: 3, For: pilgrimSea, Places: southTip, Trip: "kanyakumari-two-days"},
	{Operator: OperatorIRCTC, Code: "SMH18", Title: Text{"Kodaikanal from Madurai", "மதுரையிலிருந்து கொடைக்கானல்"}, Route: Text{"Pillar Rocks, Coaker's Walk, the lake, pine forest, then Madurai", "தூண் பாறைகள், கோக்கர்ஸ் நடைபாதை, ஏரி, பைன் காடு, பின் மதுரை"}, When: monToWed, From: []string{"madurai"}, Days: 3, For: hills, Places: []string{"kodaikanal-lake", "meenakshi-amman-temple-madurai", "thirumalai-nayakkar-mahal"}},
	{Operator: OperatorIRCTC, Code: "SEH051", Title: Text{"Ooty and Coonoor from Coimbatore", "கோயம்புத்தூரிலிருந்து ஊட்டி, குன்னூர்"}, Route: Text{"Botanical garden, Doddabetta, Pykara, Mudumalai, Coonoor", "தாவரவியல் பூங்கா, தொட்டபெட்டா, பைக்காரா, முதுமலை, குன்னூர்"}, When: Text{"Every day", "தினமும்"}, From: []string{"coimbatore"}, Days: 4, For: hills, Places: append([]string{"mudumalai-tiger-reserve"}, ooty...)},
	{Operator: OperatorIRCTC, Code: "SMR007", Title: Text{"Ooty and Mudumalai by train", "இரயிலில் ஊட்டி, முதுமலை"}, Route: Text{"Nilgiri Express, Doddabetta, Ooty lake, Pykara, Mudumalai, Coonoor", "நீலகிரி விரைவு இரயில், தொட்டபெட்டா, ஊட்டி ஏரி, பைக்காரா, முதுமலை, குன்னூர்"}, When: thursdays, From: chennai, Days: 5, For: hills, Places: append([]string{"mudumalai-tiger-reserve"}, ooty...)},
	{Operator: OperatorIRCTC, Code: "SMR008", Title: Text{"Ooty by the Nilgiri mountain train", "நீலகிரி மலை இரயிலில் ஊட்டி"}, Route: Text{"The heritage train from Mettupalayam, Ooty, Pykara, Mudumalai, Coonoor", "மேட்டுப்பாளையத்திலிருந்து பாரம்பரிய மலை இரயில், ஊட்டி, பைக்காரா, முதுமலை, குன்னூர்"}, When: thursdays, From: []string{"chennai", "coimbatore"}, Days: 5, For: []string{"hills", "heritage"}, Places: append([]string{"nilgiri-mountain-railway", "mudumalai-tiger-reserve"}, ooty...)},
	{Operator: OperatorIRCTC, Code: "SMR072", Title: Text{"Kodaikanal and Madurai by train", "இரயிலில் கொடைக்கானல், மதுரை"}, Route: Text{"Kodaikanal viewpoints, the lake, Silver Cascade, Meenakshi temple", "கொடைக்கானல் காட்சிமுனைகள், ஏரி, வெள்ளி அருவி, மீனாட்சி அம்மன் கோயில்"}, When: thursdays, From: chennai, Days: 5, For: hills, Places: []string{"kodaikanal-lake", "meenakshi-amman-temple-madurai", "thirumalai-nayakkar-mahal"}},
	{Operator: OperatorIRCTC, Code: "SMR023", Title: Text{"Kanyakumari, Tiruchendur, Rameswaram and Madurai by train", "இரயிலில் கன்னியாகுமரி, திருச்செந்தூர், இராமேசுவரம், மதுரை"}, Route: Text{"Kanyakumari, Tiruchendur, Rameswaram, Madurai", "கன்னியாகுமரி, திருச்செந்தூர், இராமேசுவரம், மதுரை"}, When: thursdays, From: chennai, Days: 5, For: pilgrimSea, Places: southTip, Trip: "kanyakumari-two-days"},
	{Operator: OperatorIRCTC, Code: "SBR034", Title: Text{"Kanyakumari, Rameswaram and Madurai from Bengaluru", "பெங்களூருவிலிருந்து கன்னியாகுமரி, இராமேசுவரம், மதுரை"}, Route: Text{"Kanyakumari, Tiruchendur, Rameswaram, Madurai", "கன்னியாகுமரி, திருச்செந்தூர், இராமேசுவரம், மதுரை"}, When: thursdays, From: []string{"bengaluru"}, Days: 5, For: pilgrimSea, Places: southTip, Trip: "kanyakumari-two-days"},
	{Operator: OperatorIRCTC, Code: "SHR094", Title: Text{"Ooty and Coonoor from Hyderabad", "ஹைதராபாத்திலிருந்து ஊட்டி, குன்னூர்"}, Route: Text{"Botanical garden, Doddabetta, Pykara, Coonoor", "தாவரவியல் பூங்கா, தொட்டபெட்டா, பைக்காரா, குன்னூர்"}, When: Text{"Every Tuesday", "ஒவ்வொரு செவ்வாய்க்கிழமையும்"}, From: []string{"hyderabad"}, Days: 6, For: hills, Places: ooty},
}
