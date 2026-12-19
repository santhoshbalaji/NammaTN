// Package heritagedata is the curated seed catalog for Tamil Nadu's heritage
// layer: monuments, temples, forts, archaeological sites and natural landmarks,
// geocoded and classified by historical era so the citizen map can render them
// as a filterable GIS layer.
//
// Curation rules (mirrors the platform's data-sources principle):
//   - Every entry carries an official source URL (ASI / UNESCO / *.nic.in /
//     TN Tourism / HR&CE / forest department). On conflict the government
//     source wins.
//   - Coordinates are the monument's own location where precisely known,
//     otherwise the centre of the town/site it stands in — good to well under
//     a kilometre, which is exact at the state-map zoom this layer serves.
//   - Era framing is archaeological/literary, never religious or political.
//     Categories deliberately span temples, churches, mosques, forts, museums
//     and natural sites.
package heritagedata

// Era identifiers — the timeline band the UI renders. Order matters: it is the
// chronological display order.
const (
	EraSangam   = "sangam"   // c. 300 BCE – 300 CE (Sangam age, early Cholas/Cheras/Pandyas)
	EraPallava  = "pallava"  // c. 600 – 900 CE
	EraChola    = "chola"    // c. 848 – 1279 CE (imperial Cholas)
	EraPandya   = "pandya"   // c. 1190 – 1345 CE (later Pandyas; also earlier Pandya rock-cut work)
	EraNayak    = "nayak"    // c. 1336 – 1736 CE (Vijayanagara & Nayak, Marathas of Thanjavur)
	EraColonial = "colonial" // c. 1600 – 1947 CE
	EraModern   = "modern"   // 1947 – today
	EraNatural  = "natural"  // timeless — natural heritage
)

// Eras lists every era in chronological order (natural last, outside time).
var Eras = []string{EraSangam, EraPallava, EraChola, EraPandya, EraNayak, EraColonial, EraModern, EraNatural}

// Site is one curated heritage entry.
type Site struct {
	Slug       string
	Name       string
	NameTa     string
	Category   string // temple | fort | palace | museum | memorial | archaeology | natural | railway | church | mosque | dam | beach | library | town | observatory | bridge
	Era        string
	Dynasty    string
	BuiltLabel string // human period label, e.g. "c. 1010 CE"
	Protection string // UNESCO | ASI | State | HR&CE | Ramsar | ""
	District   string // canonical district name (matched to the districts table at seed time)
	Location   string
	Summary    string
	SummaryTa  string // Tamil summary — flagship sites; others fall back to English
	SourceURL  string
	Lat, Lng   float64
	Flagship   bool // featured in the welcome-page treasures strip
}

// GIProduct is a Geographical Indication–tagged product of one district — the
// "made only here" identity layer on district pages.
type GIProduct struct {
	District string
	Products []string
}

// Sites is the full curated catalog. Grouped by era for review-ability.
var Sites = []Site{
	// ── Sangam & early historic (c. 300 BCE – 300 CE) ────────────────────────
	{
		Slug: "keeladi-excavation-site", Name: "Keeladi Excavation Site & Museum", NameTa: "கீழடி அகழாய்வுத் தளம்",
		Category: "archaeology", Era: EraSangam, Dynasty: "Sangam-age Pandya", BuiltLabel: "c. 6th century BCE – 1st century CE",
		Protection: "State", District: "Sivaganga", Location: "Keeladi, near Madurai",
		Summary:   "An urban Sangam-age settlement on the Vaigai, whose brick structures, Tamil-Brahmi inscribed potsherds and industrial finds pushed the dated history of Tamil urbanism back to at least the 6th century BCE. The on-site museum displays the excavated artefacts.",
		SummaryTa: "வைகைக் கரையில் அமைந்த சங்ககால நகர நாகரிகத் தளம் — தமிழ்-பிராமி பொறிக்கப்பட்ட பானை ஓடுகளும் செங்கல் கட்டமைப்புகளும் தமிழ் நகர வாழ்வின் தொன்மையை கி.மு. 6-ஆம் நூற்றாண்டுக்கு முன்னகர்த்தின.",
		SourceURL: "https://www.tnarch.gov.in/", Lat: 9.8580, Lng: 78.1946, Flagship: true,
	},
	{
		Slug: "adichanallur-urn-burial-site", Name: "Adichanallur Urn-Burial Site", NameTa: "ஆதிச்சநல்லூர் முதுமக்கள் தாழி தளம்",
		Category: "archaeology", Era: EraSangam, Dynasty: "Iron Age Tamil", BuiltLabel: "c. 1000 – 600 BCE",
		Protection: "ASI", District: "Tuticorin", Location: "Adichanallur, on the Tamiraparani",
		Summary:   "One of India's largest Iron Age urn-burial grounds, where hundreds of terracotta burial urns with bronze and gold grave goods were unearthed on the Tamiraparani river — evidence of a sophisticated pre-Sangam society.",
		SourceURL: "https://asi.nic.in/", Lat: 8.6247, Lng: 77.8730,
	},
	{
		Slug: "kallanai-grand-anicut", Name: "Kallanai (Grand Anicut)", NameTa: "கல்லணை",
		Category: "dam", Era: EraSangam, Dynasty: "Early Chola (Karikala)", BuiltLabel: "c. 2nd century CE",
		Protection: "State", District: "Thanjavur", Location: "Kallanai, across the Kaveri",
		Summary:   "A run-of-river dam across the Kaveri attributed to Karikala Chola — among the world's oldest water-regulation structures still in everyday use, still irrigating the delta it created two millennia ago.",
		SummaryTa: "கரிகால் சோழன் காவிரியின் குறுக்கே எழுப்பிய கல்லணை — இரண்டாயிரம் ஆண்டுகளுக்குப் பிறகும் இன்று வரை டெல்டாவுக்கு நீர்ப்பாசனம் வழங்கும், உலகின் மிகப் பழைய நீர்த்தேக்கக் கட்டமைப்புகளில் ஒன்று.",
		SourceURL: "https://www.tn.gov.in/", Lat: 10.8306, Lng: 78.8189, Flagship: true,
	},
	{
		Slug: "poompuhar", Name: "Poompuhar (Kaveripoompattinam)", NameTa: "பூம்புகார் (காவிரிப்பூம்பட்டினம்)",
		Category: "archaeology", Era: EraSangam, Dynasty: "Early Chola", BuiltLabel: "c. 300 BCE – 300 CE",
		Protection: "State", District: "Mayiladuthurai", Location: "Poompuhar, Kaveri river mouth",
		Summary:   "The great port-capital of the early Cholas celebrated in the Silappathikaram; offshore excavation has traced submerged structures of the ancient harbour town. A modern art gallery retells the epic on shore.",
		SourceURL: "https://www.tnarch.gov.in/", Lat: 11.1420, Lng: 79.8520,
	},
	{
		Slug: "korkai", Name: "Korkai — Ancient Pandya Port", NameTa: "கொற்கை",
		Category: "archaeology", Era: EraSangam, Dynasty: "Sangam-age Pandya", BuiltLabel: "c. 300 BCE onwards",
		Protection: "State", District: "Tuticorin", Location: "Korkai, Tamiraparani delta",
		Summary:   "The Sangam-era pearl-fishery port of the Pandyas, named in Greek and Roman geographies; the coastline has since receded, leaving the old harbour town several kilometres inland.",
		SourceURL: "https://www.tnarch.gov.in/", Lat: 8.6333, Lng: 78.0560,
	},
	{
		Slug: "kodumanal", Name: "Kodumanal Archaeological Site", NameTa: "கொடுமணல்",
		Category: "archaeology", Era: EraSangam, Dynasty: "Sangam-age Chera", BuiltLabel: "c. 400 BCE – 200 CE",
		Protection: "State", District: "Erode", Location: "Kodumanal, on the Noyyal",
		Summary:   "A Sangam-period industrial town (the Kodumanam of Pathitrupathu) on the ancient trade route linking the Chera coast to the east — famed for gem-cutting, iron and steel furnaces and Tamil-Brahmi potsherds.",
		SourceURL: "https://www.tnarch.gov.in/", Lat: 11.1063, Lng: 77.4977,
	},
	{
		Slug: "karuvur-karur", Name: "Karuvur (Karur) — Chera Capital", NameTa: "கருவூர் — சேரர் தலைநகர்",
		Category: "archaeology", Era: EraSangam, Dynasty: "Sangam-age Chera", BuiltLabel: "c. 300 BCE – 300 CE",
		Protection: "State", District: "Karur", Location: "Karur, on the Amaravathi",
		Summary:   "The inland capital of the Sangam-age Cheras, yielding Roman amphorae, punch-marked coins and inscribed rings from the Amaravathi riverbeds — a key node of the old Rome–Tamilakam trade.",
		SourceURL: "https://www.tnarch.gov.in/", Lat: 10.9601, Lng: 78.0766,
	},

	// ── Pallava (c. 600 – 900 CE) ────────────────────────────────────────────
	{
		Slug: "shore-temple-mamallapuram", Name: "Shore Temple, Mamallapuram", NameTa: "கடற்கரைக் கோயில், மாமல்லபுரம்",
		Category: "temple", Era: EraPallava, Dynasty: "Pallava (Narasimhavarman II)", BuiltLabel: "c. 700 – 728 CE",
		Protection: "UNESCO", District: "Chengalpattu", Location: "Mamallapuram",
		Summary:   "The granite finial of the UNESCO Group of Monuments at Mamallapuram — a structural temple facing the Bay of Bengal that marks the leap from Pallava rock-cutting to freestanding stone architecture.",
		SummaryTa: "பல்லவர் கற்குடைவில் இருந்து கட்டடக் கலைக்கு எடுத்த பாய்ச்சலின் சிகரம் — வங்கக் கடலை நோக்கி நிற்கும் யுனெஸ்கோ பாரம்பரியக் கடற்கரைக் கோயில்.",
		SourceURL: "https://whc.unesco.org/en/list/249/", Lat: 12.6161, Lng: 80.1994, Flagship: true,
	},
	{
		Slug: "pancha-rathas-mamallapuram", Name: "Pancha Rathas, Mamallapuram", NameTa: "பஞ்ச ரதங்கள், மாமல்லபுரம்",
		Category: "temple", Era: EraPallava, Dynasty: "Pallava (Narasimhavarman I)", BuiltLabel: "c. 630 – 668 CE",
		Protection: "UNESCO", District: "Chengalpattu", Location: "Mamallapuram",
		Summary:   "Five free-standing shrines, each carved whole from a single granite outcrop — an experimental catalogue of South Indian temple forms, frozen mid-thought in the 7th century.",
		SourceURL: "https://whc.unesco.org/en/list/249/", Lat: 12.6087, Lng: 80.1893,
	},
	{
		Slug: "arjunas-penance-mamallapuram", Name: "Arjuna's Penance (Descent of the Ganges)", NameTa: "அர்ச்சுனன் தபசு, மாமல்லபுரம்",
		Category: "monument", Era: EraPallava, Dynasty: "Pallava", BuiltLabel: "c. 7th century CE",
		Protection: "UNESCO", District: "Chengalpattu", Location: "Mamallapuram",
		Summary:   "One of the largest bas-reliefs in the world — a 29 m granite canvas teeming with gods, sages, elephants and a famously ascetic cat, carved on two boulders split by a natural cleft.",
		SourceURL: "https://whc.unesco.org/en/list/249/", Lat: 12.6167, Lng: 80.1920,
	},
	{
		Slug: "kailasanathar-temple-kanchipuram", Name: "Kailasanathar Temple, Kanchipuram", NameTa: "கைலாசநாதர் கோயில், காஞ்சிபுரம்",
		Category: "temple", Era: EraPallava, Dynasty: "Pallava (Rajasimha)", BuiltLabel: "c. 700 CE",
		Protection: "ASI", District: "Kanchipuram", Location: "Kanchipuram",
		Summary:   "Kanchipuram's oldest surviving structure — a sandstone Shiva temple of Rajasimha Pallava ringed by 58 small devotional cells, its walls still carrying traces of original fresco.",
		SourceURL: "https://www.tamilnadutourism.tn.gov.in/destinations/kailasanathar-temple", Lat: 12.8397, Lng: 79.6907, Flagship: true,
	},
	{
		Slug: "vaikunta-perumal-temple-kanchipuram", Name: "Vaikunta Perumal Temple, Kanchipuram", NameTa: "வைகுண்ட பெருமாள் கோயில், காஞ்சிபுரம்",
		Category: "temple", Era: EraPallava, Dynasty: "Pallava (Nandivarman II)", BuiltLabel: "c. 770 CE",
		Protection: "ASI", District: "Kanchipuram", Location: "Kanchipuram",
		Summary:   "A three-tiered Vishnu temple whose cloister walls carry a rare sculpted chronicle of the entire Pallava dynasty — history written in stone panels rather than manuscripts.",
		SourceURL: "https://asi.nic.in/", Lat: 12.8340, Lng: 79.7130,
	},
	{
		Slug: "ekambareswarar-temple-kanchipuram", Name: "Ekambareswarar Temple, Kanchipuram", NameTa: "ஏகாம்பரேசுவரர் கோயில், காஞ்சிபுரம்",
		Category: "temple", Era: EraPallava, Dynasty: "Pallava origins; Chola & Vijayanagara additions", BuiltLabel: "c. 7th century CE onwards",
		Protection: "HR&CE", District: "Kanchipuram", Location: "Kanchipuram",
		Summary:   "The 'earth' shrine of the five elemental Shiva temples, grown over a millennium to a 23-acre complex beneath a 59 m Vijayanagara gopuram — with a mango tree venerated for centuries at its heart.",
		SourceURL: "https://www.tamilnadutourism.tn.gov.in/destinations/sri-ekambareswarar-temple", Lat: 12.8476, Lng: 79.6997,
	},
	{
		Slug: "mandagapattu-cave-temple", Name: "Mandagapattu Rock-Cut Temple", NameTa: "மண்டகப்பட்டு குடைவரைக் கோயில்",
		Category: "temple", Era: EraPallava, Dynasty: "Pallava (Mahendravarman I)", BuiltLabel: "c. 610 CE",
		Protection: "ASI", District: "Villupuram", Location: "Mandagapattu",
		Summary:   "Where Tamil stone architecture begins: Mahendravarman I's first cave temple, whose inscription proudly declares it was made 'without brick, timber, metal or mortar'.",
		SourceURL: "https://asi.nic.in/", Lat: 12.0568, Lng: 79.4443,
	},
	{
		Slug: "rockfort-tiruchirappalli", Name: "Rockfort Temple Complex, Tiruchirappalli", NameTa: "மலைக்கோட்டை, திருச்சிராப்பள்ளி",
		Category: "fort", Era: EraPallava, Dynasty: "Pallava rock-cut; Nayak fortifications", BuiltLabel: "c. 7th century CE onwards",
		Protection: "HR&CE", District: "Tiruchirappalli", Location: "Tiruchirappalli",
		Summary:   "A 3.8-billion-year-old granite outcrop — older than the Himalaya — crowned by the Ucchi Pillayar shrine, with Mahendravarman's cave temples cut into its flank and Nayak-era ramparts around its base.",
		SourceURL: "https://www.tamilnadutourism.tn.gov.in/destinations/tiruchirappalli-rockfort-temple", Lat: 10.8281, Lng: 78.7047, Flagship: true,
	},

	// ── Imperial Chola (c. 848 – 1279 CE) ────────────────────────────────────
	{
		Slug: "brihadisvara-temple-thanjavur", Name: "Brihadisvara Temple, Thanjavur", NameTa: "தஞ்சைப் பெருவுடையார் கோயில்",
		Category: "temple", Era: EraChola, Dynasty: "Chola (Rajaraja I)", BuiltLabel: "1010 CE",
		Protection: "UNESCO", District: "Thanjavur", Location: "Thanjavur",
		Summary:   "Built under Rajaraja I and consecrated in 1009–1010, this living temple is part of UNESCO’s Great Living Chola Temples. Its monumental vimana, murals and sculpted dance poses document Chola architecture and art.",
		SummaryTa: "முதலாம் ராஜராஜ சோழன் காலத்தில் கட்டப்பட்டு 1009–1010-இல் குடமுழுக்கு நடைபெற்ற கோயில். யுனெஸ்கோவின் அழியாத சோழர் பெருங்கோயில்களில் ஒன்றான இத்தலத்தில் சோழர் காலக் கட்டடக்கலை, ஓவியங்கள், நடனச் சிற்பங்கள் காணப்படுகின்றன.",
		SourceURL: "https://whc.unesco.org/en/list/250/", Lat: 10.7828, Lng: 79.1318, Flagship: true,
	},
	{
		Slug: "gangaikonda-cholapuram", Name: "Gangaikonda Cholapuram", NameTa: "கங்கைகொண்ட சோழபுரம்",
		Category: "temple", Era: EraChola, Dynasty: "Chola (Rajendra I)", BuiltLabel: "c. 1035 CE",
		Protection: "UNESCO", District: "Ariyalur", Location: "Gangaikonda Cholapuram",
		Summary:   "Rajendra Chola's victory capital, built after his armies reached the Ganga — its Brihadisvara temple answers Thanjavur's with softer, more sculptural grace. A UNESCO Great Living Chola Temple.",
		SummaryTa: "கங்கை வரை சென்ற வெற்றியின் நினைவாக ராஜேந்திர சோழன் எழுப்பிய தலைநகர் — யுனெஸ்கோ பாரம்பரியச் சின்னமான இதன் பெருவுடையார் கோயில் தஞ்சைக்குச் சிற்ப நளினத்தால் பதில் சொல்கிறது.",
		SourceURL: "https://whc.unesco.org/en/list/250/", Lat: 11.2061, Lng: 79.4491, Flagship: true,
	},
	{
		Slug: "airavatesvara-temple-darasuram", Name: "Airavatesvara Temple, Darasuram", NameTa: "ஐராவதேசுவரர் கோயில், தாராசுரம்",
		Category: "temple", Era: EraChola, Dynasty: "Chola (Rajaraja II)", BuiltLabel: "c. 1166 CE",
		Protection: "UNESCO", District: "Thanjavur", Location: "Darasuram, Kumbakonam",
		Summary:   "The most intricate of the three Great Living Chola Temples — its front mandapa is a stone chariot drawn by horses, and its steps famously ring with musical notes when struck.",
		SourceURL: "https://whc.unesco.org/en/list/250/", Lat: 10.9482, Lng: 79.3564,
	},
	{
		Slug: "nataraja-temple-chidambaram", Name: "Thillai Nataraja Temple, Chidambaram", NameTa: "தில்லை நடராஜர் கோயில், சிதம்பரம்",
		Category: "temple", Era: EraChola, Dynasty: "Chola patronage", BuiltLabel: "c. 10th – 13th century CE",
		Protection: "HR&CE", District: "Cuddalore", Location: "Chidambaram",
		Summary:   "The shrine of Shiva as the cosmic dancer and the 'space' element of the five elemental temples — its gopurams carry the complete sculpted grammar of the 108 Bharatanatyam karanas.",
		SummaryTa: "ஆனந்தத் தாண்டவமாடும் நடராஜரின் தில்லைத் தலம் — இதன் கோபுரங்களில் பரதநாட்டியத்தின் 108 கரணங்களும் சிற்பமாக விரிகின்றன.",
		SourceURL: "https://hrce.tn.gov.in/", Lat: 11.3995, Lng: 79.6936, Flagship: true,
	},
	{
		Slug: "sri-ranganathaswamy-temple-srirangam", Name: "Ranganathaswamy Temple, Srirangam", NameTa: "அரங்கநாதர் கோயில், ஸ்ரீரங்கம்",
		Category: "temple", Era: EraChola, Dynasty: "Chola; Pandya, Hoysala & Vijayanagara additions", BuiltLabel: "c. 9th century CE onwards",
		Protection: "HR&CE", District: "Tiruchirappalli", Location: "Srirangam island, Tiruchirappalli",
		Summary:   "The largest functioning temple complex in the world — 63 hectares, seven concentric walled enclosures and 21 gopurams on an island in the Kaveri, its white Rajagopuram rising 72 m.",
		SummaryTa: "உலகின் மிகப்பெரிய வழிபாட்டில் உள்ள கோயில் வளாகம் — காவிரித் தீவில் ஏழு மதில் சுற்றுகள், 21 கோபுரங்கள், 72 மீ உயர ராஜகோபுரம்.",
		SourceURL: "https://hrce.tn.gov.in/", Lat: 10.8624, Lng: 78.6866, Flagship: true,
	},
	{
		Slug: "jambukeswarar-temple-thiruvanaikaval", Name: "Jambukeswarar Temple, Thiruvanaikaval", NameTa: "ஜம்புகேசுவரர் கோயில், திருவானைக்காவல்",
		Category: "temple", Era: EraChola, Dynasty: "Early Chola", BuiltLabel: "c. 2nd century CE origins; medieval structure",
		Protection: "HR&CE", District: "Tiruchirappalli", Location: "Thiruvanaikaval, Srirangam island",
		Summary:   "The 'water' shrine of the five elemental Shiva temples — its sanctum enshrines a lingam beneath which an underground spring keeps the floor perpetually wet.",
		SourceURL: "https://hrce.tn.gov.in/", Lat: 10.8531, Lng: 78.7053,
	},
	{
		Slug: "uthiramerur-kudavolai-inscriptions", Name: "Uthiramerur — Kudavolai Inscriptions", NameTa: "உத்திரமேரூர் — குடவோலைக் கல்வெட்டு",
		Category: "monument", Era: EraChola, Dynasty: "Chola (Parantaka I)", BuiltLabel: "c. 920 CE",
		Protection: "ASI", District: "Kanchipuram", Location: "Uthiramerur",
		Summary:   "On the walls of the Vaikunda Perumal temple here, a 10th-century constitution in stone: rules for ballot-pot (kudavolai) village elections — eligibility, disqualification, recall. Local democracy, codified a millennium ago.",
		SummaryTa: "வைகுந்தப் பெருமாள் கோயில் சுவரில் பொறிக்கப்பட்ட ஆயிரம் ஆண்டு அரசியல் சாசனம் — குடவோலை முறையில் ஊர் சபைத் தேர்தலுக்கான தகுதி, விலக்கு, திரும்பப்பெறுதல் விதிகள். உள்ளாட்சி ஜனநாயகத்தின் கல்வெட்டு வடிவம்.",
		SourceURL: "https://asi.nic.in/", Lat: 12.6151, Lng: 79.7594, Flagship: true,
	},
	{
		Slug: "adi-kumbeswarar-temple-kumbakonam", Name: "Adi Kumbeswarar Temple, Kumbakonam", NameTa: "ஆதி கும்பேசுவரர் கோயில், கும்பகோணம்",
		Category: "temple", Era: EraChola, Dynasty: "Chola; Nayak mandapas", BuiltLabel: "c. 9th century CE onwards",
		Protection: "HR&CE", District: "Thanjavur", Location: "Kumbakonam",
		Summary:   "The presiding temple of Kumbakonam, the delta's temple town — linked to the Mahamaham festival whose tank draws lakhs of pilgrims once every twelve years.",
		SourceURL: "https://hrce.tn.gov.in/", Lat: 10.9602, Lng: 79.3776,
	},
	{
		Slug: "moovar-koil-kodumbalur", Name: "Moovar Koil, Kodumbalur", NameTa: "மூவர் கோயில், கொடும்பாளூர்",
		Category: "temple", Era: EraChola, Dynasty: "Irukkuvel (early Chola idiom)", BuiltLabel: "c. 10th century CE",
		Protection: "ASI", District: "Pudukkottai", Location: "Kodumbalur",
		Summary:   "Two surviving shrines of an original trio — small, perfectly proportioned masterworks of the early Chola style that architectural historians treat as a textbook in stone.",
		SourceURL: "https://asi.nic.in/", Lat: 10.4826, Lng: 78.5920,
	},
	{
		Slug: "vijayalaya-choleeswaram-narthamalai", Name: "Vijayalaya Choleeswaram, Narthamalai", NameTa: "விஜயாலய சோழீசுவரம், நார்த்தாமலை",
		Category: "temple", Era: EraChola, Dynasty: "Muttaraiyar / early Chola", BuiltLabel: "c. 9th century CE",
		Protection: "ASI", District: "Pudukkottai", Location: "Narthamalai",
		Summary:   "A circular-sanctum stone temple on a rocky hill, among the earliest monuments of the Chola resurgence — with rock-cut cave shrines beside it and quarry marks still legible in the outcrop.",
		SourceURL: "https://asi.nic.in/", Lat: 10.5090, Lng: 78.7580,
	},
	{
		Slug: "annamalaiyar-temple-tiruvannamalai", Name: "Annamalaiyar Temple, Tiruvannamalai", NameTa: "அண்ணாமலையார் கோயில், திருவண்ணாமலை",
		Category: "temple", Era: EraChola, Dynasty: "Chola; Vijayanagara gopurams", BuiltLabel: "c. 9th century CE onwards",
		Protection: "HR&CE", District: "Tiruvannamalai", Location: "Tiruvannamalai",
		Summary:   "The 'fire' shrine of the elemental temples at the foot of Arunachala hill — each Karthigai Deepam, a giant cauldron of flame on the summit is visible for dozens of kilometres, as it has been for centuries.",
		SummaryTa: "அருணாசல மலையடியில் அமைந்த நெருப்புத் தலம் — கார்த்திகை தீபத்தன்று மலை உச்சியில் ஏற்றப்படும் மகா தீபம் பல மைல்களுக்குத் தெரியும்.",
		SourceURL: "https://hrce.tn.gov.in/", Lat: 12.2317, Lng: 79.0676, Flagship: true,
	},
	{
		Slug: "thyagaraja-temple-tiruvarur", Name: "Thyagaraja Temple, Tiruvarur", NameTa: "தியாகராஜர் கோயில், திருவாரூர்",
		Category: "temple", Era: EraChola, Dynasty: "Chola", BuiltLabel: "c. 9th – 13th century CE",
		Protection: "HR&CE", District: "Thiruvarur", Location: "Tiruvarur",
		Summary:   "A 20-acre delta temple whose Azhi Ther — the largest functioning temple chariot in Tamil Nadu at over 300 tonnes — is hauled by thousands each spring. Birthplace-shrine of the Carnatic trinity's town.",
		SourceURL: "https://hrce.tn.gov.in/", Lat: 10.7735, Lng: 79.6368,
	},
	{
		Slug: "sangameswarar-temple-bhavani", Name: "Sangameswarar Temple, Bhavani", NameTa: "சங்கமேசுவரர் கோயில், பவானி",
		Category: "temple", Era: EraChola, Dynasty: "Chola origins", BuiltLabel: "c. 10th century CE onwards",
		Protection: "HR&CE", District: "Erode", Location: "Bhavani, Kaveri–Bhavani confluence",
		Summary:   "The 'Triveni of the South' — a temple standing at the meeting of the Kaveri and Bhavani rivers, a pilgrimage confluence for over a thousand years.",
		SourceURL: "https://hrce.tn.gov.in/", Lat: 11.4459, Lng: 77.6829,
	},
	{
		Slug: "avinashi-lingeswarar-temple", Name: "Avinashi Lingeswarar Temple", NameTa: "அவிநாசி லிங்கேசுவரர் கோயில்",
		Category: "temple", Era: EraChola, Dynasty: "Chola", BuiltLabel: "c. 12th century CE",
		Protection: "HR&CE", District: "Tiruppur", Location: "Avinashi",
		Summary:   "The 'Kasi of the Kongu country' — the westernmost of the region's major Chola-era temples, sung by the Saiva saints and rebuilt in granite through the medieval centuries.",
		SourceURL: "https://hrce.tn.gov.in/", Lat: 11.1920, Lng: 77.2680,
	},
	{
		Slug: "ardhanareeswarar-temple-tiruchengode", Name: "Ardhanareeswarar Temple, Tiruchengode", NameTa: "அர்த்தநாரீசுவரர் கோயில், திருச்செங்கோடு",
		Category: "temple", Era: EraChola, Dynasty: "Chola origins; Vijayanagara additions", BuiltLabel: "medieval",
		Protection: "HR&CE", District: "Namakkal", Location: "Tiruchengode hill",
		Summary:   "A hilltop shrine to Shiva in the rare half-male, half-female Ardhanareeswara form, reached by a winding rock-cut path up the red hill that gives the town its name.",
		SourceURL: "https://hrce.tn.gov.in/", Lat: 11.3800, Lng: 77.8940,
	},
	{
		Slug: "adhiyamankottai-chenraya-perumal", Name: "Chenraya Perumal Temple, Adhiyamankottai", NameTa: "சென்ராய பெருமாள் கோயில், அதியமான்கோட்டை",
		Category: "temple", Era: EraChola, Dynasty: "Chola; Hoysala & Vijayanagara layers", BuiltLabel: "c. 13th century CE",
		Protection: "ASI", District: "Dharmapuri", Location: "Adhiyamankottai",
		Summary:   "An ASI-protected temple within the old fort of the Adhiyaman chieftains — the dynasty of the Sangam patron who gifted the poet Avvaiyar the amla of long life.",
		SourceURL: "https://asi.nic.in/", Lat: 12.1100, Lng: 78.1330,
	},

	// ── Pandya (rock-cut to later Pandya, c. 700 – 1345 CE) ─────────────────
	{
		Slug: "meenakshi-amman-temple-madurai", Name: "Meenakshi Amman Temple, Madurai", NameTa: "மதுரை மீனாட்சி அம்மன் கோயில்",
		Category: "temple", Era: EraPandya, Dynasty: "Pandya origins; Nayak rebuilding", BuiltLabel: "ancient core; largely 16th – 17th century CE",
		Protection: "HR&CE", District: "Madurai", Location: "Madurai",
		Summary:   "The heart of Madurai and of Tamil temple culture — 14 gopurams crowd the sky above a complex the Sangam city grew around, its Hall of Thousand Pillars a museum of sculpture in its own right.",
		SummaryTa: "மதுரையின் — தமிழ்க் கோயில் பண்பாட்டின் — இதயம். வானளாவும் 14 கோபுரங்கள், ஆயிரங்கால் மண்டபம், சங்க நகரம் சூழ வளர்ந்த வளாகம்.",
		SourceURL: "https://www.tamilnadutourism.tn.gov.in/destinations/meenakshi-amman-temple", Lat: 9.9195, Lng: 78.1193, Flagship: true,
	},
	{
		Slug: "ramanathaswamy-temple-rameswaram", Name: "Ramanathaswamy Temple, Rameswaram", NameTa: "இராமநாதசுவாமி கோயில், இராமேசுவரம்",
		Category: "temple", Era: EraPandya, Dynasty: "Pandya; Sethupathi expansions", BuiltLabel: "c. 12th – 17th century CE",
		Protection: "HR&CE", District: "Ramanathapuram", Location: "Rameswaram island",
		Summary:   "The island shrine where pilgrims bathe at 22 wells before darshan — its third corridor, at nearly 1.2 km of continuous colonnade, is the longest temple corridor in the world.",
		SummaryTa: "22 தீர்த்தக் கிணறுகளில் நீராடி வழிபடும் தீவுத் தலம் — சுமார் 1.2 கி.மீ. நீளும் இதன் மூன்றாம் பிராகாரம் உலகின் மிக நீளமான கோயில் நடைபாதை.",
		SourceURL: "https://www.tamilnadutourism.tn.gov.in/destinations/rameswaram-temple", Lat: 9.2881, Lng: 79.3174, Flagship: true,
	},
	{
		Slug: "nellaiappar-temple-tirunelveli", Name: "Nellaiappar Temple, Tirunelveli", NameTa: "நெல்லையப்பர் கோயில், திருநெல்வேலி",
		Category: "temple", Era: EraPandya, Dynasty: "Pandya; Nayak additions", BuiltLabel: "c. 7th century CE onwards",
		Protection: "HR&CE", District: "Tirunelveli", Location: "Tirunelveli",
		Summary:   "The twin shrine of Nellaiappar and Kanthimathi joined by a chain mandapa — famed for its musical pillars, single granite columns that sound distinct notes when tapped.",
		SourceURL: "https://hrce.tn.gov.in/", Lat: 8.7139, Lng: 77.7567,
	},
	{
		Slug: "vettuvan-koil-kazhugumalai", Name: "Vettuvan Koil, Kazhugumalai", NameTa: "வெட்டுவான் கோயில், கழுகுமலை",
		Category: "temple", Era: EraPandya, Dynasty: "Pandya (Parantaka Nedunjadaiyan)", BuiltLabel: "c. 8th century CE",
		Protection: "ASI", District: "Tuticorin", Location: "Kazhugumalai",
		Summary:   "An unfinished monolith temple carved top-down out of a single granite hill — the 'Ellora of the South', abandoned mid-stroke so the sculptors' process is frozen in the rock. Jain beds and reliefs share the hill.",
		SourceURL: "https://www.tamilnadutourism.tn.gov.in/destinations/kalugumalai", Lat: 9.1502, Lng: 77.7050, Flagship: true,
	},
	{
		Slug: "srivilliputhur-andal-temple", Name: "Andal Temple, Srivilliputhur", NameTa: "ஸ்ரீவில்லிபுத்தூர் ஆண்டாள் கோயில்",
		Category: "temple", Era: EraPandya, Dynasty: "Pandya origins; later expansions", BuiltLabel: "medieval",
		Protection: "HR&CE", District: "Virudhunagar", Location: "Srivilliputhur",
		Summary:   "Birthplace-shrine of the poet-saint Andal — its soaring gopuram is the emblem on the seal of the Government of Tamil Nadu.",
		SummaryTa: "ஆண்டாள் அவதரித்த திருத்தலம் — இதன் உயர்ந்த கோபுரமே தமிழ்நாடு அரசின் சின்னத்தில் இடம்பெற்றுள்ளது.",
		SourceURL: "https://www.tamilnadutourism.tn.gov.in/destinations/srivilliputhur-andal-temple", Lat: 9.5121, Lng: 77.6339, Flagship: true,
	},
	{
		Slug: "thiruparankundram-murugan-temple", Name: "Thiruparankundram Murugan Temple", NameTa: "திருப்பரங்குன்றம் முருகன் கோயில்",
		Category: "temple", Era: EraPandya, Dynasty: "Pandya (rock-cut core)", BuiltLabel: "c. 8th century CE",
		Protection: "HR&CE", District: "Madurai", Location: "Thiruparankundram",
		Summary:   "First of the six abodes of Murugan — its sanctum is carved directly into the living rock of the hill, with the principal deities cut in relief from the cave wall.",
		SourceURL: "https://hrce.tn.gov.in/", Lat: 9.8815, Lng: 78.0731,
	},
	{
		Slug: "alagar-koyil", Name: "Kallalagar Temple, Alagar Koyil", NameTa: "கள்ளழகர் கோயில், அழகர்கோயில்",
		Category: "temple", Era: EraPandya, Dynasty: "Pandya; Nayak additions", BuiltLabel: "ancient core; medieval structure",
		Protection: "HR&CE", District: "Madurai", Location: "Alagar hills",
		Summary:   "The forest-hill temple of Vishnu as Kallalagar, whose descent to the Vaigai during Chithirai festival draws one of Tamil Nadu's largest gatherings.",
		SourceURL: "https://www.tamilnadutourism.tn.gov.in/destinations/alagar-kovil-madurai", Lat: 10.0730, Lng: 78.2160,
	},
	{
		Slug: "sittanavasal-cave", Name: "Sittanavasal Cave (Arivar Koil)", NameTa: "சித்தன்னவாசல் குடைவரை",
		Category: "monument", Era: EraPandya, Dynasty: "Pandya (Jain)", BuiltLabel: "c. 7th – 9th century CE",
		Protection: "ASI", District: "Pudukkottai", Location: "Sittanavasal",
		Summary:   "A Jain cave monastery holding some of India's finest post-Ajanta murals — a lotus pond teeming with fish, elephants and dancers painted in mineral pigments on the ceiling.",
		SourceURL: "https://asi.nic.in/", Lat: 10.4592, Lng: 78.7280,
	},
	{
		Slug: "chitharal-jain-monuments", Name: "Chitharal Jain Rock-Cut Monuments", NameTa: "சிதறால் சமணப் படுகைகள்",
		Category: "monument", Era: EraPandya, Dynasty: "Ay / Pandya (Jain)", BuiltLabel: "c. 9th century CE",
		Protection: "ASI", District: "Kanniyakumari", Location: "Chitharal hill",
		Summary:   "Reliefs of tirthankaras carved beneath an overhanging boulder atop Thiruchanattu Malai — the southernmost great Jain monument of Tamil Nadu, later adapted as a Bhagavati shrine.",
		SourceURL: "https://www.tamilnadutourism.tn.gov.in/destinations/chitharal-jain-rock-cut-temple", Lat: 8.3350, Lng: 77.2570,
	},
	{
		Slug: "kasi-viswanathar-temple-tenkasi", Name: "Kasi Viswanathar Temple, Tenkasi", NameTa: "காசி விசுவநாதர் கோயில், தென்காசி",
		Category: "temple", Era: EraPandya, Dynasty: "Later Pandya (Parakrama Pandya)", BuiltLabel: "c. 1446 CE",
		Protection: "HR&CE", District: "Tenkasi", Location: "Tenkasi",
		Summary:   "'Kasi of the South' — founded by the later Pandyas in the shadow of the Western Ghats, its 180-ft gopuram among the tallest in the region, rebuilt after lightning in the 20th century.",
		SourceURL: "https://hrce.tn.gov.in/", Lat: 8.9599, Lng: 77.3128,
	},
	{
		Slug: "kumari-amman-temple-kanyakumari", Name: "Bhagavathy Kumari Amman Temple, Kanyakumari", NameTa: "குமரி அம்மன் கோயில், கன்னியாகுமரி",
		Category: "temple", Era: EraPandya, Dynasty: "ancient; Pandya patronage", BuiltLabel: "ancient — noted in Sangam & Greek sources",
		Protection: "HR&CE", District: "Kanniyakumari", Location: "Kanyakumari, land's end",
		Summary:   "The shrine of the virgin goddess at India's southern tip, standing where three seas meet — recorded as a pilgrimage site as far back as the Periplus of the 1st century CE.",
		SourceURL: "https://hrce.tn.gov.in/", Lat: 8.0778, Lng: 77.5573,
	},

	// ── Vijayanagara, Nayak & Maratha (c. 1336 – 1800 CE) ────────────────────
	{
		Slug: "thirumalai-nayakkar-mahal", Name: "Thirumalai Nayakkar Mahal, Madurai", NameTa: "திருமலை நாயக்கர் மகால், மதுரை",
		Category: "palace", Era: EraNayak, Dynasty: "Madurai Nayak (Thirumalai Nayak)", BuiltLabel: "1636 CE",
		Protection: "State", District: "Madurai", Location: "Madurai",
		Summary:   "The surviving core of Thirumalai Nayak's palace — a courtyard of colossal 25 m columns in the Indo-Saracenic idiom of its Italian architect, still only a quarter of the original complex.",
		SummaryTa: "திருமலை நாயக்கர் 1636-இல் எழுப்பிய அரண்மனையின் எஞ்சிய பகுதி — 25 மீ உயரத் தூண்கள் சூழ்ந்த பிரம்மாண்ட முற்றம்; அசலின் கால் பகுதியே இது.",
		SourceURL: "https://www.tamilnadutourism.tn.gov.in/destinations/thirumalai-nayakar-mahal", Lat: 9.9128, Lng: 78.1246, Flagship: true,
	},
	{
		Slug: "gingee-fort", Name: "Gingee Fort", NameTa: "செஞ்சிக் கோட்டை",
		Category: "fort", Era: EraNayak, Dynasty: "Konar origins; Vijayanagara, Maratha, Mughal, French, British", BuiltLabel: "c. 13th – 17th century CE",
		Protection: "UNESCO", District: "Villupuram", Location: "Gingee",
		Summary:   "A fortified complex across three hills, protected by the Archaeological Survey of India. Gingee is the Tamil Nadu component of the Maratha Military Landscapes of India, inscribed on UNESCO’s World Heritage List in 2025.",
		SummaryTa: "மூன்று மலைகளில் அமைந்த, இந்தியத் தொல்லியல் துறையால் பாதுகாக்கப்படும் கோட்டை. 2025-இல் யுனெஸ்கோ உலகப் பாரம்பரியப் பட்டியலில் சேர்க்கப்பட்ட இந்தியாவின் மராத்திய இராணுவ நிலப்பரப்புகளின் தமிழகத் தளம்.",
		SourceURL: "https://whc.unesco.org/en/list/1739/", Lat: 12.2530, Lng: 79.4180, Flagship: true,
	},
	{
		Slug: "vellore-fort", Name: "Vellore Fort & Jalakandeswarar Temple", NameTa: "வேலூர் கோட்டை",
		Category: "fort", Era: EraNayak, Dynasty: "Vijayanagara (Chinna Bommi Nayak)", BuiltLabel: "c. 1566 CE",
		Protection: "ASI", District: "Vellore", Location: "Vellore",
		Summary:   "A moated granite fort of the Vijayanagara era that later held Tipu Sultan's family and the last king of Kandy — and in 1806 saw the Vellore Mutiny, half a century before 1857. The Jalakandeswarar temple inside is a Vijayanagara sculptural showpiece.",
		SourceURL: "https://www.tamilnadutourism.tn.gov.in/destinations/vellore-fort", Lat: 12.9184, Lng: 79.1325,
	},
	{
		Slug: "thanjavur-maratha-palace", Name: "Thanjavur Maratha Palace & Saraswathi Mahal", NameTa: "தஞ்சாவூர் மராட்டிய அரண்மனை & சரசுவதி மகால்",
		Category: "palace", Era: EraNayak, Dynasty: "Thanjavur Nayak & Maratha", BuiltLabel: "c. 1535 CE onwards",
		Protection: "State", District: "Thanjavur", Location: "Thanjavur",
		Summary:   "The Nayak-Maratha court of Thanjavur, housing the bronze-filled Royal Museum and the Saraswathi Mahal Library — one of Asia's oldest, with tens of thousands of palm-leaf manuscripts.",
		SourceURL: "https://www.tamilnadutourism.tn.gov.in/", Lat: 10.7870, Lng: 79.1378,
	},
	{
		Slug: "ramalinga-vilasam-ramanathapuram", Name: "Ramalinga Vilasam, Ramanathapuram", NameTa: "இராமலிங்க விலாசம், இராமநாதபுரம்",
		Category: "palace", Era: EraNayak, Dynasty: "Sethupathi", BuiltLabel: "c. 17th century CE",
		Protection: "State", District: "Ramanathapuram", Location: "Ramanathapuram",
		Summary:   "The palace of the Sethupathis — 'guardians of the causeway' to Rameswaram — its walls covered in vivid 17th-century murals of court life, diplomacy and myth.",
		SourceURL: "https://www.tamilnadutourism.tn.gov.in/", Lat: 9.3639, Lng: 78.8395,
	},
	{
		Slug: "dindigul-rock-fort", Name: "Dindigul Rock Fort", NameTa: "திண்டுக்கல் மலைக்கோட்டை",
		Category: "fort", Era: EraNayak, Dynasty: "Madurai Nayak; Mysore & British after", BuiltLabel: "c. 1605 CE",
		Protection: "ASI", District: "Dindigul", Location: "Dindigul",
		Summary:   "A fortress on a bare 90 m granite dome commanding the Kongu–Madurai corridor — garrisoned in turn by the Nayaks, Hyder Ali and Tipu Sultan, then the British.",
		SourceURL: "https://asi.nic.in/", Lat: 10.3673, Lng: 77.9603,
	},
	{
		Slug: "namakkal-fort", Name: "Namakkal Fort & Rock-Cut Temples", NameTa: "நாமக்கல் கோட்டை",
		Category: "fort", Era: EraNayak, Dynasty: "Madurai Nayak fort; earlier Adiyaman rock-cut shrines", BuiltLabel: "fort c. 17th century CE",
		Protection: "ASI", District: "Namakkal", Location: "Namakkal",
		Summary:   "A small fort on a single massive rock rising from the town, with two much older rock-cut cave temples at its base and a famed monolithic Anjaneyar facing the hill.",
		SourceURL: "https://asi.nic.in/", Lat: 11.2189, Lng: 78.1677,
	},
	{
		Slug: "sankagiri-fort", Name: "Sankagiri Fort", NameTa: "சங்ககிரி கோட்டை",
		Category: "fort", Era: EraNayak, Dynasty: "Vijayanagara; Mysore & British after", BuiltLabel: "c. 15th century CE",
		Protection: "ASI", District: "Salem", Location: "Sankagiri",
		Summary:   "A layered hill fort of the Vijayanagara era on the Salem–Erode road, later a British tax garrison — the hill carries ruins of granaries, magazines and a cemetery from each occupation.",
		SourceURL: "https://www.tamilnadutourism.tn.gov.in/destinations/sankagiri-fort", Lat: 11.4770, Lng: 77.8710,
	},
	{
		Slug: "thirumayam-fort", Name: "Thirumayam Fort", NameTa: "திருமயம் கோட்டை",
		Category: "fort", Era: EraNayak, Dynasty: "Sethupathi (Vijaya Raghunatha)", BuiltLabel: "1687 CE",
		Protection: "ASI", District: "Pudukkottai", Location: "Thirumayam",
		Summary:   "A ring fort of concentric ramparts in Chettinad country, associated with the freedom fighter Oomaithurai of the Marudhu brothers' rising — with famous rock-cut shrines at its foot.",
		SourceURL: "https://asi.nic.in/", Lat: 10.2461, Lng: 78.7509,
	},
	{
		Slug: "krishnagiri-fort", Name: "Krishnagiri Fort", NameTa: "கிருஷ்ணகிரி கோட்டை",
		Category: "fort", Era: EraNayak, Dynasty: "Vijayanagara; Bijapur, Mysore, British after", BuiltLabel: "c. 16th century CE",
		Protection: "ASI", District: "Krishnagiri", Location: "Krishnagiri",
		Summary:   "The 'black hill' fortress that names its district — a strategic granite stronghold on the Bengaluru road contested by every power that crossed the Eastern Ghats passes.",
		SourceURL: "https://asi.nic.in/", Lat: 12.5310, Lng: 78.2140,
	},
	{
		Slug: "ranjankudi-fort", Name: "Ranjankudi Fort", NameTa: "ரஞ்சான்குடி கோட்டை",
		Category: "fort", Era: EraNayak, Dynasty: "Nawab-era (Pathan garrison)", BuiltLabel: "c. 17th century CE",
		Protection: "ASI", District: "Perambalur", Location: "Ranjankudi, on the Trichy road",
		Summary:   "A compact three-tier fort above the old Madras–Trichy highway, scene of a 1751 engagement in the Carnatic Wars between French and British-backed forces.",
		SourceURL: "https://asi.nic.in/", Lat: 11.3167, Lng: 78.8830,
	},
	{
		Slug: "arcot-delhi-gate", Name: "Delhi Gate, Arcot", NameTa: "டெல்லி வாசல், ஆற்காடு",
		Category: "fort", Era: EraNayak, Dynasty: "Nawab of Arcot", BuiltLabel: "c. 18th century CE",
		Protection: "ASI", District: "Ranipet", Location: "Arcot",
		Summary:   "The surviving gateway of Arcot's fort, capital of the Carnatic Nawabs — held by a young Robert Clive through the 1751 siege that turned the Carnatic Wars.",
		SourceURL: "https://asi.nic.in/", Lat: 12.9160, Lng: 79.3250,
	},
	{
		Slug: "padmanabhapuram-palace", Name: "Padmanabhapuram Palace", NameTa: "பத்மநாபபுரம் அரண்மனை",
		Category: "palace", Era: EraNayak, Dynasty: "Travancore", BuiltLabel: "c. 1601 CE",
		Protection: "State", District: "Kanniyakumari", Location: "Padmanabhapuram, near Thuckalay",
		Summary:   "The finest surviving wooden palace complex in South India — rosewood ceilings, mica windows and a gleaming black floor of burnished lime and egg white, seat of old Travancore inside Tamil Nadu.",
		SourceURL: "https://www.tamilnadutourism.tn.gov.in/destinations/padmanabhapuram-palace", Lat: 8.2445, Lng: 77.3260,
	},
	{
		Slug: "palani-murugan-temple", Name: "Dhandayuthapani Temple, Palani", NameTa: "பழனி தண்டாயுதபாணி கோயில்",
		Category: "temple", Era: EraNayak, Dynasty: "ancient shrine; medieval & Nayak structure", BuiltLabel: "ancient hilltop shrine",
		Protection: "HR&CE", District: "Dindigul", Location: "Palani hill",
		Summary:   "Third of Murugan's six abodes and among the most visited temples in Tamil Nadu — its icon traditionally credited to the siddha Bogar, cast of a nine-mineral amalgam.",
		SourceURL: "https://www.tamilnadutourism.tn.gov.in/destinations/arulmigu-dhandayuthapani-swamy-temple-palani", Lat: 10.4397, Lng: 77.5205,
	},
	{
		Slug: "perur-patteeswarar-temple", Name: "Patteeswarar Temple, Perur", NameTa: "பட்டீசுவரர் கோயில், பேரூர்",
		Category: "temple", Era: EraNayak, Dynasty: "Chola core; Madurai Nayak halls", BuiltLabel: "core c. 10th century; halls 17th century CE",
		Protection: "HR&CE", District: "Coimbatore", Location: "Perur, on the Noyyal",
		Summary:   "Kongu Nadu's grandest temple — its Kanaka Sabha holds Nayak-era pillars of rearing yalis and dancers so deeply undercut they ring like metal.",
		SourceURL: "https://hrce.tn.gov.in/", Lat: 10.9740, Lng: 76.9130,
	},

	// ── Colonial (c. 1600 – 1947 CE) ─────────────────────────────────────────
	{
		Slug: "fort-st-george-chennai", Name: "Fort St. George, Chennai", NameTa: "புனித ஜார்ஜ் கோட்டை, சென்னை",
		Category: "fort", Era: EraColonial, Dynasty: "English East India Company", BuiltLabel: "1644 CE",
		Protection: "ASI", District: "Chennai", Location: "Chennai",
		Summary:   "The first English fortress in India, around which Madras — and with it modern Chennai — grew. Today it houses the Tamil Nadu Legislative Assembly, the Fort Museum, and St. Mary's, the oldest Anglican church east of Suez (1680).",
		SummaryTa: "இந்தியாவின் முதல் ஆங்கிலக் கோட்டை (1644) — இதைச் சுற்றியே சென்னை வளர்ந்தது. இன்று தமிழ்நாடு சட்டமன்றமும் கோட்டை அருங்காட்சியகமும் இங்குள்ளன.",
		SourceURL: "https://www.tamilnadutourism.tn.gov.in/destinations/fort-st-george", Lat: 13.0798, Lng: 80.2870, Flagship: true,
	},
	{
		Slug: "government-museum-egmore", Name: "Government Museum, Egmore", NameTa: "அரசு அருங்காட்சியகம், எழும்பூர்",
		Category: "museum", Era: EraColonial, Dynasty: "British Madras Presidency", BuiltLabel: "1851 CE",
		Protection: "State", District: "Chennai", Location: "Egmore, Chennai",
		Summary:   "India's second-oldest museum — its bronze gallery holds the world's finest collection of Chola bronzes, including celebrated Natarajas, alongside the Amaravati marbles.",
		SourceURL: "https://www.tamilnadutourism.tn.gov.in/destinations/government-museum-chennai", Lat: 13.0691, Lng: 80.2570,
	},
	{
		Slug: "madras-high-court", Name: "Madras High Court", NameTa: "சென்னை உயர் நீதிமன்றம்",
		Category: "monument", Era: EraColonial, Dynasty: "British (Indo-Saracenic)", BuiltLabel: "1892 CE",
		Protection: "State", District: "Chennai", Location: "Parry's Corner, Chennai",
		Summary:   "One of the largest court complexes in the world and a masterpiece of Indo-Saracenic architecture — painted domes, stained glass, and a lighthouse that once worked from its tallest minaret.",
		SourceURL: "https://www.mhc.tn.gov.in/", Lat: 13.0860, Lng: 80.2870,
	},
	{
		Slug: "chennai-central-station", Name: "Chennai Central Station", NameTa: "சென்னை சென்ட்ரல் நிலையம்",
		Category: "railway", Era: EraColonial, Dynasty: "British (Madras Railway)", BuiltLabel: "1873 CE",
		Protection: "State", District: "Chennai", Location: "Park Town, Chennai",
		Summary:   "The red-brick Romanesque gateway of the South for 150 years — George Harding's clock-towered terminus is still the busiest station in southern India.",
		SourceURL: "https://southernrailway.indianrailways.gov.in/", Lat: 13.0827, Lng: 80.2757,
	},
	{
		Slug: "santhome-basilica", Name: "San Thome Basilica", NameTa: "சாந்தோம் பேராலயம்",
		Category: "church", Era: EraColonial, Dynasty: "Portuguese origins; neo-Gothic rebuild", BuiltLabel: "1523; rebuilt 1896 CE",
		Protection: "State", District: "Chennai", Location: "Santhome, Chennai",
		Summary:   "A neo-Gothic basilica raised over what tradition holds is the tomb of the apostle Thomas — one of only a handful of churches in the world built over an apostle's grave.",
		SourceURL: "https://www.tamilnadutourism.tn.gov.in/destinations/santhome-cathedral-and-basilica", Lat: 13.0336, Lng: 80.2778,
	},
	{
		Slug: "nilgiri-mountain-railway", Name: "Nilgiri Mountain Railway", NameTa: "நீலகிரி மலை இரயில்",
		Category: "railway", Era: EraColonial, Dynasty: "British (Madras Railway)", BuiltLabel: "1908 CE",
		Protection: "UNESCO", District: "The Nilgiris", Location: "Mettupalayam – Udhagamandalam",
		Summary:   "A UNESCO World Heritage rack railway climbing from 326 m to 2,203 m through 16 tunnels and 250 bridges — Asia's steepest track, still run partly by steam.",
		SummaryTa: "326 மீட்டரிலிருந்து 2,203 மீ உயரத்திற்கு 16 சுரங்கங்கள், 250 பாலங்கள் வழியே ஏறும் யுனெஸ்கோ பாரம்பரிய பல்சக்கர இரயில் — ஆசியாவின் மிகச் செங்குத்தான பாதை.",
		SourceURL: "https://whc.unesco.org/en/list/944/", Lat: 11.4064, Lng: 76.7060, Flagship: true,
	},
	{
		Slug: "fort-dansborg-tharangambadi", Name: "Fort Dansborg, Tharangambadi", NameTa: "டேனிஷ் கோட்டை, தரங்கம்பாடி",
		Category: "fort", Era: EraColonial, Dynasty: "Danish East India Company", BuiltLabel: "1620 CE",
		Protection: "State", District: "Mayiladuthurai", Location: "Tharangambadi (Tranquebar)",
		Summary:   "Denmark's toehold in India — a sea-front citadel in 'the town of the singing waves', where in 1712 Ziegenbalg's press printed the first Tamil books, making Tamil the first Indian language in print.",
		SourceURL: "https://www.tamilnadutourism.tn.gov.in/", Lat: 11.0292, Lng: 79.8555,
	},
	{
		Slug: "fort-st-david-cuddalore", Name: "Fort St. David, Cuddalore", NameTa: "புனித டேவிட் கோட்டை, கடலூர்",
		Category: "fort", Era: EraColonial, Dynasty: "British East India Company", BuiltLabel: "c. 1690 CE",
		Protection: "State", District: "Cuddalore", Location: "Cuddalore, on the Gadilam",
		Summary:   "The Company's southern headquarters after the fall of Madras, where Robert Clive was commissioned — its river-mouth ruins mark a century of Anglo-French contest on this coast.",
		SourceURL: "https://www.tamilnadutourism.tn.gov.in/", Lat: 11.7480, Lng: 79.7730,
	},
	{
		Slug: "velankanni-basilica", Name: "Basilica of Our Lady of Good Health, Velankanni", NameTa: "வேளாங்கண்ணி ஆரோக்கிய மாதா பேராலயம்",
		Category: "church", Era: EraColonial, Dynasty: "Portuguese origins", BuiltLabel: "c. 17th century CE onwards",
		Protection: "State", District: "Nagapattinam", Location: "Velankanni",
		Summary:   "The 'Lourdes of the East' — a white Gothic basilica on the Coromandel shore whose annual festival draws millions of pilgrims of every faith.",
		SourceURL: "https://www.tamilnadutourism.tn.gov.in/destinations/velankanni", Lat: 10.6819, Lng: 79.8500,
	},
	{
		Slug: "nagore-dargah", Name: "Nagore Dargah", NameTa: "நாகூர் தர்கா",
		Category: "mosque", Era: EraColonial, Dynasty: "built by devotees incl. Maratha & Dutch patrons", BuiltLabel: "c. 16th century CE onwards",
		Protection: "State", District: "Nagapattinam", Location: "Nagore",
		Summary:   "The shrine of the Sufi saint Shahul Hamid, its five minarets raised by Hindu and Muslim patrons alike — for five centuries a shared sacred site of the Coromandel coast.",
		SourceURL: "https://www.tamilnadutourism.tn.gov.in/destinations/nagore", Lat: 10.8183, Lng: 79.8410,
	},
	{
		Slug: "our-lady-of-snows-thoothukudi", Name: "Shrine Basilica of Our Lady of Snows, Thoothukudi", NameTa: "பனிமய மாதா பேராலயம், தூத்துக்குடி",
		Category: "church", Era: EraColonial, Dynasty: "Portuguese-era parish", BuiltLabel: "1582 CE",
		Protection: "State", District: "Tuticorin", Location: "Thoothukudi",
		Summary:   "A 16th-century basilica of the pearl-fishery coast, its golden-car festival entwined for four centuries with the port town's Paravar seafaring community.",
		SourceURL: "https://www.tamilnadutourism.tn.gov.in/destinations/our-lady-of-snows-shrine-basilica", Lat: 8.8050, Lng: 78.1550,
	},
	{
		Slug: "kazimar-big-mosque-madurai", Name: "Kazimar Big Mosque, Madurai", NameTa: "காசிமார் பெரிய பள்ளிவாசல், மதுரை",
		Category: "mosque", Era: EraColonial, Dynasty: "founded 13th century; present structure later", BuiltLabel: "c. 1284 CE (founded)",
		Protection: "State", District: "Madurai", Location: "Madurai",
		Summary:   "Madurai's oldest mosque, founded by a descendant of the Prophet who came south in the 13th century — its congregation has worshipped on the same ground for over 700 years.",
		SourceURL: "https://www.tamilnadutourism.tn.gov.in/", Lat: 9.9142, Lng: 78.1160,
	},
	{
		Slug: "mettur-dam", Name: "Mettur Dam (Stanley Reservoir)", NameTa: "மேட்டூர் அணை",
		Category: "dam", Era: EraColonial, Dynasty: "Madras Presidency", BuiltLabel: "1934 CE",
		Protection: "State", District: "Salem", Location: "Mettur, on the Kaveri",
		Summary:   "One of the largest dams of its era in the world at completion — the mile-long masonry wall that regulates the Kaveri for the delta Kallanai has watered for two millennia.",
		SourceURL: "https://www.wrd.tn.gov.in/", Lat: 11.7906, Lng: 77.8008,
	},
	{
		Slug: "pamban-bridge", Name: "Pamban Bridge", NameTa: "பாம்பன் பாலம்",
		Category: "bridge", Era: EraColonial, Dynasty: "British (South Indian Railway)", BuiltLabel: "1914 CE; new vertical-lift bridge 2025",
		Protection: "State", District: "Ramanathapuram", Location: "Pamban strait, Rameswaram",
		Summary:   "India's first sea bridge — the 1914 Scherzer rolling-lift span carried trains over the Palk Strait for a century, succeeded by the country's first vertical-lift sea bridge, inaugurated on 6 April 2025.",
		SourceURL: "https://www.pib.gov.in/PressReleasePage.aspx?PRID=2119551", Lat: 9.2795, Lng: 79.2050,
	},
	{
		Slug: "kanadukathan-chettinad", Name: "Chettinad Heritage Town, Kanadukathan", NameTa: "செட்டிநாடு பாரம்பரிய ஊர், கானாடுகாத்தான்",
		Category: "town", Era: EraColonial, Dynasty: "Nattukottai Chettiar merchant houses", BuiltLabel: "c. 1850 – 1930 CE",
		Protection: "State", District: "Sivaganga", Location: "Kanadukathan, Chettinad",
		Summary:   "Palatial mansions of the Chettiar banking diaspora — Burma teak, Italian marble, Athangudi tiles and courtyards built for thousand-guest weddings, across a planned grid of villages.",
		SourceURL: "https://www.tamilnadutourism.tn.gov.in/", Lat: 10.1710, Lng: 78.7770,
	},
	{
		Slug: "pulicat-dutch-heritage", Name: "Pulicat — Dutch Fort Geldria & Cemetery", NameTa: "பழவேற்காடு — டச்சு நினைவுச்சின்னங்கள்",
		Category: "monument", Era: EraColonial, Dynasty: "Dutch East India Company", BuiltLabel: "1613 CE",
		Protection: "ASI", District: "Thiruvallur", Location: "Pulicat, on Pulicat Lake",
		Summary:   "Capital of Dutch Coromandel for two centuries — the fort survives as traces, but the gabled tomb-houses of the Dutch cemetery still stand by India's second-largest brackish lagoon.",
		SourceURL: "https://asi.nic.in/", Lat: 13.4160, Lng: 80.3180,
	},
	{
		Slug: "vedanthangal-bird-sanctuary", Name: "Vedanthangal Bird Sanctuary", NameTa: "வேடந்தாங்கல் பறவைகள் சரணாலயம்",
		Category: "natural", Era: EraColonial, Dynasty: "protected by villagers since c. 1798", BuiltLabel: "protected since 1798 CE",
		Protection: "State", District: "Chengalpattu", Location: "Vedanthangal",
		Summary:   "India's oldest bird sanctuary — village elders won formal protection for their heronry from the Company in 1798, a two-century-old citizens' conservation compact that still holds each nesting season.",
		SourceURL: "https://www.tamilnadutourism.tn.gov.in/destinations/vedanthangal-bird-sanctuary", Lat: 12.5460, Lng: 79.8570,
	},

	// ── Modern (1947 – ) ─────────────────────────────────────────────────────
	{
		Slug: "vivekananda-rock-memorial", Name: "Vivekananda Rock Memorial & Thiruvalluvar Statue", NameTa: "விவேகானந்தர் பாறை நினைவிடம் & திருவள்ளுவர் சிலை",
		Category: "memorial", Era: EraModern, Dynasty: "", BuiltLabel: "1970; statue 2000 CE",
		Protection: "State", District: "Kanniyakumari", Location: "Kanyakumari, offshore rocks",
		Summary:   "Twin offshore monuments at land's end — the memorial on the rock where Vivekananda meditated in 1892, and beside it a 133-ft stone Thiruvalluvar, one foot for each chapter of the Thirukkural.",
		SummaryTa: "நிலத்தின் முனையில் இரு கடல்நடு நினைவிடங்கள் — விவேகானந்தர் தியானித்த பாறையும், திருக்குறளின் 133 அதிகாரங்களுக்கு 133 அடி உயர திருவள்ளுவர் சிலையும்.",
		SourceURL: "https://www.tamilnadutourism.tn.gov.in/destinations/vivekananda-rock-memorial", Lat: 8.0780, Lng: 77.5552, Flagship: true,
	},
	{
		Slug: "valluvar-kottam-chennai", Name: "Valluvar Kottam, Chennai", NameTa: "வள்ளுவர் கோட்டம், சென்னை",
		Category: "memorial", Era: EraModern, Dynasty: "", BuiltLabel: "1976 CE",
		Protection: "State", District: "Chennai", Location: "Nungambakkam, Chennai",
		Summary:   "A 39 m stone temple-chariot raised to the poet of the Thirukkural — all 1,330 couplets are inscribed in its corridor, a modern monument in the classical idiom.",
		SourceURL: "https://www.tamilnadutourism.tn.gov.in/", Lat: 13.0530, Lng: 80.2420,
	},
	{
		Slug: "gandhi-memorial-museum-madurai", Name: "Gandhi Memorial Museum, Madurai", NameTa: "காந்தி நினைவு அருங்காட்சியகம், மதுரை",
		Category: "museum", Era: EraModern, Dynasty: "", BuiltLabel: "1959 CE",
		Protection: "State", District: "Madurai", Location: "Tamukkam Palace, Madurai",
		Summary:   "One of five national Gandhi museums, in the 17th-century Tamukkam palace — it preserves the blood-stained garment from the assassination, and marks the city where Gandhi first wore the loincloth in 1921.",
		SourceURL: "https://www.tamilnadutourism.tn.gov.in/destinations/gandhi-memorial-museum", Lat: 9.9312, Lng: 78.1348,
	},
	{
		Slug: "sripuram-golden-temple", Name: "Sripuram Golden Temple, Vellore", NameTa: "ஸ்ரீபுரம் தங்கக் கோயில், வேலூர்",
		Category: "temple", Era: EraModern, Dynasty: "", BuiltLabel: "2007 CE",
		Protection: "", District: "Vellore", Location: "Thirumalaikodi, Vellore",
		Summary:   "A star-shaped spiritual park whose Mahalakshmi shrine is clad in one and a half tonnes of gold leaf — contemporary Tamil temple craft on a monumental scale.",
		SourceURL: "https://www.sripuram.org/", Lat: 12.8830, Lng: 79.1080,
	},
	{
		Slug: "vainu-bappu-observatory", Name: "Vainu Bappu Observatory, Kavalur", NameTa: "வைணு பாப்பு வான்காணகம், காவலூர்",
		Category: "observatory", Era: EraModern, Dynasty: "", BuiltLabel: "1968 CE",
		Protection: "", District: "Tirupathur", Location: "Kavalur, Javadi hills",
		Summary:   "The Indian Institute of Astrophysics' field station in the Javadi hills — its 2.3 m Vainu Bappu Telescope was Asia's largest for decades, and the observatory co-discovered the rings of Uranus in 1977.",
		SourceURL: "https://www.iiap.res.in/", Lat: 12.5766, Lng: 78.8266,
	},
	{
		Slug: "vaigai-dam", Name: "Vaigai Dam", NameTa: "வைகை அணை",
		Category: "dam", Era: EraModern, Dynasty: "", BuiltLabel: "1959 CE",
		Protection: "State", District: "Theni", Location: "Andipatti, on the Vaigai",
		Summary:   "The post-independence dam that waters the Cumbum valley and Madurai's plains — its illuminated gardens made it a landmark of the young state's public works.",
		SourceURL: "https://www.wrd.tn.gov.in/", Lat: 10.0553, Lng: 77.5609,
	},
	{
		Slug: "marina-beach-chennai", Name: "Marina Beach, Chennai", NameTa: "மெரினா கடற்கரை, சென்னை",
		Category: "beach", Era: EraNatural, Dynasty: "", BuiltLabel: "promenade laid 1884 CE",
		Protection: "", District: "Chennai", Location: "Chennai",
		Summary:   "One of the world's longest urban beaches — 13 km of shore that is Chennai's evening commons, lined with memorials to the leaders of modern Tamil Nadu.",
		SourceURL: "https://www.tamilnadutourism.tn.gov.in/destinations/marina-beach", Lat: 13.0500, Lng: 80.2824,
	},

	// ── Natural heritage ─────────────────────────────────────────────────────
	{
		Slug: "mukurthi-national-park", Name: "Mukurthi National Park (Western Ghats)", NameTa: "முகுர்த்தி தேசியப் பூங்கா",
		Category: "natural", Era: EraNatural, Dynasty: "", BuiltLabel: "",
		Protection: "UNESCO", District: "The Nilgiris", Location: "Upper Nilgiris plateau",
		Summary:   "Montane shola-grassland wilderness of the Nilgiris — part of the UNESCO Western Ghats World Heritage cluster and refuge of the endangered Nilgiri tahr, Tamil Nadu's state animal.",
		SourceURL: "https://whc.unesco.org/en/list/1342/", Lat: 11.3800, Lng: 76.4400,
	},
	{
		Slug: "doddabetta-peak", Name: "Doddabetta Peak, Nilgiris", NameTa: "தொட்டபெட்டா சிகரம், நீலகிரி",
		Category: "natural", Era: EraNatural, Dynasty: "", BuiltLabel: "",
		Protection: "", District: "The Nilgiris", Location: "near Udhagamandalam",
		Summary:   "The highest point in Tamil Nadu at 2,637 m, where the Eastern and Western Ghats meet — its name simply means 'big mountain' in the Nilgiris' old Badaga tongue.",
		SourceURL: "https://www.tamilnadutourism.tn.gov.in/destinations/doddabetta-ooty", Lat: 11.4008, Lng: 76.7354,
	},
	{
		Slug: "kalakkad-mundanthurai-tiger-reserve", Name: "Kalakkad–Mundanthurai Tiger Reserve (Agasthyamalai)", NameTa: "களக்காடு–முண்டந்துறை புலிகள் காப்பகம்",
		Category: "natural", Era: EraNatural, Dynasty: "", BuiltLabel: "",
		Protection: "UNESCO", District: "Tirunelveli", Location: "Agasthyamalai hills",
		Summary:   "Rainforest of the Agasthyamalai range — part of the UNESCO Western Ghats cluster and a UNESCO biosphere reserve, headwater of the Tamiraparani and home of the Kani people.",
		SourceURL: "https://whc.unesco.org/en/list/1342/", Lat: 8.5960, Lng: 77.3720,
	},
	{
		Slug: "anamalai-tiger-reserve", Name: "Anamalai Tiger Reserve, Valparai", NameTa: "ஆனைமலை புலிகள் காப்பகம்",
		Category: "natural", Era: EraNatural, Dynasty: "", BuiltLabel: "",
		Protection: "State", District: "Coimbatore", Location: "Anamalai hills, Pollachi–Valparai",
		Summary:   "The 'elephant hills' of the southern Western Ghats — rainforest and tea country sheltering tigers, lion-tailed macaques and great hornbills above the Aliyar valley.",
		SourceURL: "https://www.tamilnadutourism.tn.gov.in/destinations/anamalai-tiger-reserve", Lat: 10.4670, Lng: 76.8380,
	},
	{
		Slug: "pichavaram-mangroves", Name: "Pichavaram Mangrove Forest", NameTa: "பிச்சாவரம் அலையாத்திக் காடு",
		Category: "natural", Era: EraNatural, Dynasty: "", BuiltLabel: "",
		Protection: "Ramsar", District: "Cuddalore", Location: "Pichavaram, near Chidambaram",
		Summary:   "One of India's largest mangrove forests — 1,100 hectares of canals threading through the estuary between the Vellar and Coleroon, navigated by rowing boat.",
		SourceURL: "https://www.forests.tn.gov.in/", Lat: 11.4270, Lng: 79.7920,
	},
	{
		Slug: "point-calimere-sanctuary", Name: "Point Calimere Wildlife & Bird Sanctuary", NameTa: "கோடியக்கரை சரணாலயம்",
		Category: "natural", Era: EraNatural, Dynasty: "", BuiltLabel: "",
		Protection: "Ramsar", District: "Nagapattinam", Location: "Kodiakkarai",
		Summary:   "The cape where the Coromandel turns — a Ramsar wetland of blackbuck, flamingo flocks and swamp, at the tip the Ramayana names as Rama's vantage over the strait.",
		SourceURL: "https://www.tamilnadutourism.tn.gov.in/destinations/point-calimere-sanctuary", Lat: 10.2896, Lng: 79.8570,
	},
	{
		Slug: "gulf-of-mannar-marine-park", Name: "Gulf of Mannar Marine National Park", NameTa: "மன்னார் வளைகுடா கடல்சார் தேசியப் பூங்கா",
		Category: "natural", Era: EraNatural, Dynasty: "", BuiltLabel: "",
		Protection: "State", District: "Ramanathapuram", Location: "21 islands, Rameswaram–Thoothukudi",
		Summary:   "India's first marine biosphere reserve — coral islands, seagrass meadows and dugongs in the strait whose pearl banks fed Tamil trade with Rome two thousand years ago.",
		SourceURL: "https://www.tamilnadutourism.tn.gov.in/destinations/gulf-of-mannar-marine-national-park", Lat: 9.1500, Lng: 79.2500,
	},
	{
		Slug: "courtallam-falls", Name: "Courtallam Falls", NameTa: "குற்றாலம் அருவி",
		Category: "natural", Era: EraNatural, Dynasty: "", BuiltLabel: "",
		Protection: "", District: "Tenkasi", Location: "Courtallam",
		Summary:   "The 'Spa of the South' — nine cascades of the Chittar river pouring off the Ghats, celebrated for their herb-infused waters in Tamil literature from the Sangam poets to the film song.",
		SourceURL: "https://www.tamilnadutourism.tn.gov.in/destinations/coutrallam-waterfalls", Lat: 8.9333, Lng: 77.2833,
	},
	{
		Slug: "hogenakkal-falls", Name: "Hogenakkal Falls", NameTa: "ஒகேனக்கல் அருவி",
		Category: "natural", Era: EraNatural, Dynasty: "", BuiltLabel: "",
		Protection: "", District: "Dharmapuri", Location: "Hogenakkal, on the Kaveri",
		Summary:   "Where the Kaveri crashes into Tamil Nadu through a gorge of ancient carbonatite rock — among the oldest exposed rock on Earth — crossed by spinning coracles.",
		SourceURL: "https://www.tamilnadutourism.tn.gov.in/destinations/hogenakkal-waterfalls", Lat: 12.1146, Lng: 77.7734,
	},
	{
		Slug: "kolli-hills", Name: "Kolli Hills", NameTa: "கொல்லி மலை",
		Category: "natural", Era: EraNatural, Dynasty: "", BuiltLabel: "",
		Protection: "", District: "Namakkal", Location: "Kolli massif",
		Summary:   "The 'mountains of death' of Sangam poetry — 70 hairpin bends up to a plateau of pepper and jackfruit farms, the Agaya Gangai falls, and the hill goddess of the old verses.",
		SourceURL: "https://www.tamilnadutourism.tn.gov.in/destinations/kolli-hills", Lat: 11.2486, Lng: 78.3390,
	},
	{
		Slug: "kalvarayan-hills", Name: "Kalvarayan Hills", NameTa: "கல்வராயன் மலை",
		Category: "natural", Era: EraNatural, Dynasty: "", BuiltLabel: "",
		Protection: "", District: "Kallakurichi", Location: "Eastern Ghats",
		Summary:   "An Eastern Ghats range of tribal villages, waterfalls and dry-evergreen forest that remained outside direct revenue administration until 1976 — among the last such tracts in India.",
		SourceURL: "https://www.tamilnadutourism.tn.gov.in/destinations/kalvarayan-hills", Lat: 11.6667, Lng: 78.6667,
	},
	{
		Slug: "ooty-botanical-gardens", Name: "Government Botanical Garden, Udhagamandalam", NameTa: "அரசு தாவரவியல் பூங்கா, உதகமண்டலம்",
		Category: "natural", Era: EraColonial, Dynasty: "British (Marquis of Tweeddale)", BuiltLabel: "1848 CE",
		Protection: "State", District: "The Nilgiris", Location: "Udhagamandalam",
		Summary:   "Terraced gardens of 1848 climbing the Doddabetta slopes — home to a 20-million-year-old fossil tree and the annual flower show that has run since Victorian summers.",
		SourceURL: "https://www.tamilnadutourism.tn.gov.in/", Lat: 11.4144, Lng: 76.7108,
	},
}

// GIProducts maps districts to their Geographical Indication–registered
// products — the "made only here" layer. Curation rule: only products with a
// granted GI registration (Geographical Indications Registry, Chennai) are
// listed; districts with no confirmed GI product are simply absent, and the UI
// renders the section only when entries exist.
var GIProducts = []GIProduct{
	{District: "Thanjavur", Products: []string{"Thanjavur Painting", "Thanjavur Veena", "Thanjavur Art Plate", "Thanjavur Dancing Doll", "Thirubuvanam Silk Saree", "Karuppur Kalamkari Painting"}},
	{District: "Kanchipuram", Products: []string{"Kancheepuram Silk Saree"}},
	{District: "Madurai", Products: []string{"Madurai Malli (Jasmine)", "Madurai Sungudi Saree"}},
	{District: "Dindigul", Products: []string{"Dindigul Lock", "Palani Panchamirtham", "Kodaikanal Malai Poondu (hill garlic)", "Virupakshi Hill Banana", "Sirumalai Hill Banana"}},
	{District: "Salem", Products: []string{"Salem Fabric", "Salem Silk (Venpattu)", "Salem Sago"}},
	{District: "Erode", Products: []string{"Erode Manjal (Turmeric)", "Bhavani Jamakkalam"}},
	{District: "Coimbatore", Products: []string{"Coimbatore Wet Grinder", "Kovai Kora Cotton Saree"}},
	{District: "The Nilgiris", Products: []string{"Nilgiri (Orthodox) Tea", "Toda Embroidery", "Ooty Varkey"}},
	{District: "Sivaganga", Products: []string{"Chettinad Kottan (palm-leaf basket)", "Kandangi Saree", "Manamadurai Pottery"}},
	{District: "Tuticorin", Products: []string{"Thoothukudi Macaroon", "Kovilpatti Kadalai Mittai", "Authoor Vetrilai (betel leaf)"}},
	{District: "Tirunelveli", Products: []string{"Chedibutta Saree"}},
	{District: "Kanniyakumari", Products: []string{"Kanyakumari Clove", "Temple Jewellery of Nagercoil", "Kanniyakumari Matti Banana", "Marthandam Honey", "Eathamozhy Tall Coconut"}},
	{District: "Tiruvannamalai", Products: []string{"Arani Silk Saree", "Jaderi Namakatti"}},
	{District: "Chengalpattu", Products: []string{"Mamallapuram Stone Sculpture"}},
	{District: "Kallakurichi", Products: []string{"Kallakurichi Wood Carving"}},
	{District: "Theni", Products: []string{"Cumbum Panneer Thratchai (grapes)"}},
	{District: "Tiruchirappalli", Products: []string{"Manapparai Murukku"}},
	{District: "Ramanathapuram", Products: []string{"Ramanathapuram Mundu Chilli"}},
	{District: "Virudhunagar", Products: []string{"Srivilliputhur Palkova"}},
	{District: "Vellore", Products: []string{"Vellore Spiny Brinjal"}},
}
