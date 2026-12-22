// Package damdata names the dams of the Water Resources Department's daily
// storage report and reads that report. The levels themselves are never kept
// here: they change every day and live in the database.
package damdata

import "slices"

// Text is one line in English and Tamil.
type Text struct {
	En string `json:"en"`
	Ta string `json:"ta"`
}

// Kinds of water body, by what people call it.
const (
	Dam       = "dam"
	Lake      = "lake"
	Reservoir = "reservoir"
)

// KindName is the word that follows the name: "Mettur Dam".
var KindName = map[string]Text{
	Dam:       {"Dam", "அணை"},
	Lake:      {"Lake", "ஏரி"},
	Reservoir: {"Reservoir", "நீர்த்தேக்கம்"},
}

// Entry is one dam of the report.
type Entry struct {
	Slug string
	Name Text
	Kind string
	// District is the slug of the Tamil Nadu district the dam is shown under.
	District string
	River    string // key of Rivers
	Kerala   bool   // stands in Kerala, run by Tamil Nadu
	// report is the district and name as the report prints them, without spaces.
	reportDistrict, reportName string
}

// Rivers are the report's basins.
var Rivers = map[string]Text{
	"chennai":      {"Chennai rivers", "சென்னை ஆறுகள்"},
	"palar":        {"Palar", "பாலாறு"},
	"varahanadhi":  {"Varahanadhi", "வராகநதி"},
	"pennaiyar":    {"Pennaiyar", "தென்பெண்ணை"},
	"vellar":       {"Vellar", "வெள்ளாறு"},
	"cauvery":      {"Cauvery", "காவிரி"},
	"parambikulam": {"Parambikulam–Aliyar", "பரம்பிக்குளம்–ஆழியாறு"},
	"vaigai":       {"Vaigai", "வைகை"},
	"vaippar":      {"Vaippar", "வைப்பாறு"},
	"tamirabarani": {"Tamirabarani", "தாமிரபரணி"},
	"nambiyar":     {"Nambiyar", "நம்பியாறு"},
	"kodaiyar":     {"Kodaiyar", "கோதையாறு"},
}

// RiverOrder is the order of the report, north to south.
var RiverOrder = []string{"chennai", "palar", "varahanadhi", "pennaiyar", "vellar", "cauvery", "parambikulam", "vaigai", "vaippar", "tamirabarani", "nambiyar", "kodaiyar"}

// Dams in the report's order.
var Dams = []Entry{
	{"poondi-reservoir", Text{"Poondi", "பூண்டி"}, Reservoir, "thiruvallur", "chennai", false, "Tiruvallur", "Poondi"},
	{"red-hills-lake", Text{"Red Hills (Puzhal)", "செங்குன்றம் (புழல்)"}, Lake, "thiruvallur", "chennai", false, "Tiruvallur", "Redhills"},
	{"cholavaram-lake", Text{"Cholavaram", "சோழவரம்"}, Lake, "thiruvallur", "chennai", false, "Tiruvallur", "Cholavaram"},
	{"chembarambakkam-lake", Text{"Chembarambakkam", "செம்பரம்பாக்கம்"}, Lake, "kanchipuram", "chennai", false, "Kancheepuram", "Chembarampakkam"},
	{"thervoy-kandigai-reservoir", Text{"Thervoy Kandigai", "தேர்வாய் கண்டிகை"}, Reservoir, "thiruvallur", "chennai", false, "Tiruvallur", "ThervoyKandigai"},
	{"kuppanatham-dam", Text{"Kuppanatham", "குப்பநத்தம்"}, Dam, "tiruvannamalai", "palar", false, "Tiruvannamalai", "Kuppanatham"},
	{"mirugandanadhi-dam", Text{"Mirugandanadhi", "மிருகண்டாநதி"}, Dam, "tiruvannamalai", "palar", false, "Tiruvannamalai", "Mirugandanadhi"},
	{"shenbagathope-dam", Text{"Shenbagathope", "செண்பகத்தோப்பு"}, Dam, "tiruvannamalai", "palar", false, "Tiruvannamalai", "Shenbagathope"},
	{"mordhana-dam", Text{"Mordhana", "மோர்தானா"}, Dam, "vellore", "palar", false, "Vellore", "Mordhana"},
	{"rajathope-kanar-dam", Text{"Rajathope Kanar", "ராஜாதோப்பு கானாறு"}, Dam, "vellore", "palar", false, "Vellore", "Rajathopekanar"},
	{"vidur-dam", Text{"Vidur", "வீடூர்"}, Dam, "villupuram", "varahanadhi", false, "Villupuram", "Vidur"},
	{"thumbalahalli-dam", Text{"Thumbalahalli", "தும்பலஹள்ளி"}, Dam, "dharmapuri", "pennaiyar", false, "Dharmapuri", "Thumbalahalli"},
	{"vaniyar-dam", Text{"Vaniyar", "வாணியாறு"}, Dam, "dharmapuri", "pennaiyar", false, "Dharmapuri", "Vaaniar"},
	{"varattar-vallimadurai-dam", Text{"Varattar Vallimadurai", "வரட்டாறு வள்ளிமதுரை"}, Dam, "dharmapuri", "pennaiyar", false, "Dharmapuri", "VarattarVallima"},
	{"kelavarapalli-dam", Text{"Kelavarapalli", "கெலவரப்பள்ளி"}, Dam, "krishnagiri", "pennaiyar", false, "Krishnagiri", "Kelavarapalli"},
	{"krishnagiri-dam", Text{"Krishnagiri", "கிருஷ்ணகிரி"}, Dam, "krishnagiri", "pennaiyar", false, "Krishnagiri", "Krishnagiri"},
	{"pambar-dam", Text{"Pambar", "பாம்பாறு"}, Dam, "krishnagiri", "pennaiyar", false, "Krishnagiri", "Pambar"},
	{"soolagiri-chinnar-dam", Text{"Soolagiri Chinnar", "சூளகிரி சின்னாறு"}, Dam, "krishnagiri", "pennaiyar", false, "Krishnagiri", "Sulagirichinnar"},
	{"andiappanur-odai-dam", Text{"Andiappanur Odai", "ஆண்டியப்பனூர் ஓடை"}, Dam, "tirupathur", "pennaiyar", false, "Tirupathur", "AndiappanurOdai"},
	{"sathanur-dam", Text{"Sathanur", "சாத்தனூர்"}, Dam, "tiruvannamalai", "pennaiyar", false, "Tiruvannamalai", "Sathanur"},
	{"kariyakoil-dam", Text{"Kariyakoil", "கரியகோயில்"}, Dam, "salem", "vellar", false, "Salem", "Kariakovil"},
	{"anaimaduvu-dam", Text{"Anaimaduvu", "ஆனைமடுவு"}, Dam, "salem", "vellar", false, "Salem", "Anaimadavu"},
	{"gomuki-dam", Text{"Gomuki", "கோமுகி"}, Dam, "kallakurichi", "vellar", false, "Kallakurichi", "Gomuki"},
	{"manimukthanadhi-dam", Text{"Manimukthanadhi", "மணிமுக்தாநதி"}, Dam, "kallakurichi", "vellar", false, "Kallakurichi", "Manimukthanadhi"},
	{"wellington-reservoir", Text{"Wellington (Willingdon)", "வெலிங்டன்"}, Reservoir, "cuddalore", "vellar", false, "Cuddalore", "Willingdon"},
	{"chinnar-dam", Text{"Chinnar", "சின்னாறு"}, Dam, "dharmapuri", "cauvery", false, "Dharmapuri", "Chinnar"},
	{"kesarigulihalla-dam", Text{"Kesarigulihalla", "கேசர்குளிஹள்ளா"}, Dam, "dharmapuri", "cauvery", false, "Dharmapuri", "Kesarigulli"},
	{"nagavathi-dam", Text{"Nagavathi", "நாகாவதி"}, Dam, "dharmapuri", "cauvery", false, "Dharmapuri", "Nagavathi"},
	{"thoppaiyar-dam", Text{"Thoppaiyar", "தொப்பையாறு"}, Dam, "dharmapuri", "cauvery", false, "Dharmapuri", "Thoppaiyar"},
	{"mettur-dam", Text{"Mettur", "மேட்டூர்"}, Dam, "salem", "cauvery", false, "Salem", "Mettur"},
	{"bhavanisagar-dam", Text{"Bhavanisagar", "பவானிசாகர்"}, Dam, "erode", "cauvery", false, "Erode", "Bhavani"},
	{"varattupallam-dam", Text{"Varattupallam", "வரட்டுப்பள்ளம்"}, Dam, "erode", "cauvery", false, "Erode", "Varattupallam"},
	{"perumpallam-dam", Text{"Perumpallam", "பெரும்பள்ளம்"}, Dam, "erode", "cauvery", false, "Erode", "Perumpallam"},
	{"gunderipallam-dam", Text{"Gunderipallam", "குண்டேரிப்பள்ளம்"}, Dam, "erode", "cauvery", false, "Erode", "Gunderipallam"},
	{"orathupalayam-dam", Text{"Orathupalayam (Noyyal)", "ஒரத்துப்பாளையம் (நொய்யல்)"}, Dam, "erode", "cauvery", false, "Erode", "NoyyalOrathupalayam"},
	{"uppar-dam", Text{"Uppar", "உப்பாறு"}, Dam, "erode", "cauvery", false, "Erode", "Uppar"},
	{"amaravathi-dam", Text{"Amaravathi", "அமராவதி"}, Dam, "tiruppur", "cauvery", false, "Tiruppur", "Amaravathi"},
	{"nallathangal-odai-dam", Text{"Nallathangal Odai", "நல்லதங்காள் ஓடை"}, Dam, "tiruppur", "cauvery", false, "Tiruppur", "NallathangalOdai"},
	{"vattamalaikarai-odai-dam", Text{"Vattamalaikarai Odai", "வட்டமலைக்கரை ஓடை"}, Dam, "tiruppur", "cauvery", false, "Tiruppur", "Vattamalaikarai"},
	{"athupalayam-dam", Text{"Athupalayam (Noyyal)", "ஆத்துப்பாளையம் (நொய்யல்)"}, Dam, "karur", "cauvery", false, "Karur", "NoyyalAthupalayam"},
	{"ponnaniyar-dam", Text{"Ponnaniyar", "பொன்னணியாறு"}, Dam, "karur", "cauvery", false, "Karur", "Ponnaiyar"},
	{"palar-porandalar-dam", Text{"Palar Porandalar", "பாலாறு பொருந்தலாறு"}, Dam, "dindigul", "cauvery", false, "Dindigul", "PalarPerunthalar"},
	{"parappalar-dam", Text{"Parappalar", "பரப்பலாறு"}, Dam, "dindigul", "cauvery", false, "Dindigul", "Parappalar"},
	{"varadhamanadhi-dam", Text{"Varadhamanadhi", "வரதமாநதி"}, Dam, "dindigul", "cauvery", false, "Dindigul", "Varadhamanadhi"},
	{"nanganjiyar-dam", Text{"Nanganjiyar", "நங்காஞ்சியாறு"}, Dam, "dindigul", "cauvery", false, "Dindigul", "Nanganjiar"},
	{"kodaganar-dam", Text{"Kodaganar", "குடகனாறு"}, Dam, "dindigul", "cauvery", false, "Dindigul", "Kodaganar"},
	{"kuthiraiyar-dam", Text{"Kuthiraiyar", "குதிரையாறு"}, Dam, "dindigul", "cauvery", false, "Dindigul", "Kuthiraiyar"},
	{"uppar-dam-tiruchirappalli", Text{"Uppar (Tiruchirappalli)", "உப்பாறு (திருச்சி)"}, Dam, "tiruchirappalli", "cauvery", false, "Thiruchirappalli", "UpparTrichy"},
	{"siddhamalli-reservoir", Text{"Siddhamalli", "சித்தமல்லி"}, Reservoir, "ariyalur", "cauvery", false, "Ariyalur", "Siddhamalli"},
	{"veeranam-lake", Text{"Veeranam", "வீராணம்"}, Lake, "cuddalore", "cauvery", false, "Cuddalore", "Veeranam"},
	{"lower-nirar-dam", Text{"Lower Nirar", "கீழ் நீராறு"}, Dam, "coimbatore", "parambikulam", false, "Coimbatore", "LowerNirar"},
	{"upper-nirar-dam", Text{"Upper Nirar", "மேல் நீராறு"}, Dam, "coimbatore", "parambikulam", false, "Coimbatore", "UpperNirar"},
	{"sholayar-dam", Text{"Sholayar", "சோலையாறு"}, Dam, "coimbatore", "parambikulam", false, "Coimbatore", "Sholayar"},
	{"parambikulam-dam", Text{"Parambikulam", "பரம்பிக்குளம்"}, Dam, "coimbatore", "parambikulam", true, "Palaghat", "Parambikulam"},
	{"thunakadavu-peruvaripallam-dam", Text{"Thunakadavu and Peruvaripallam", "தூணக்கடவு, பெருவாரிப்பள்ளம்"}, Dam, "coimbatore", "parambikulam", true, "Palaghat", "ThunakadavuPeruvaripalla"},
	{"aliyar-dam", Text{"Aliyar", "ஆழியாறு"}, Dam, "coimbatore", "parambikulam", false, "Coimbatore", "Aliyar"},
	{"thirumurthi-dam", Text{"Thirumurthi", "திருமூர்த்தி"}, Dam, "tiruppur", "parambikulam", false, "Tiruppur", "Thirumurthi"},
	{"mullaperiyar-dam", Text{"Mullaperiyar", "முல்லைப் பெரியாறு"}, Dam, "theni", "vaigai", true, "Idukki", "Periyardam"},
	{"vaigai-dam", Text{"Vaigai", "வைகை"}, Dam, "theni", "vaigai", false, "Theni", "Vaigai"},
	{"shanmuganadhi-dam", Text{"Shanmuganadhi", "சண்முகாநதி"}, Dam, "theni", "vaigai", false, "Theni", "Shanmuganadhi"},
	{"manjalar-dam", Text{"Manjalar", "மஞ்சளாறு"}, Dam, "theni", "vaigai", false, "Theni", "Manjalar"},
	{"sothuparai-dam", Text{"Sothuparai", "சோத்துப்பாறை"}, Dam, "theni", "vaigai", false, "Theni", "Sothuparai"},
	{"marudhanadhi-dam", Text{"Marudhanadhi", "மருதாநதி"}, Dam, "dindigul", "vaigai", false, "Dindigul", "Marudhanadhi"},
	{"sirumalaiyar-dam", Text{"Sirumalaiyar", "சிறுமலையாறு"}, Dam, "dindigul", "vaigai", false, "Dindigul", "Sirumalaiyar"},
	{"sathaiyar-dam", Text{"Sathaiyar", "சாத்தையாறு"}, Dam, "madurai", "vaigai", false, "Madurai", "Sathaiyyar"},
	{"pilavukkal-periyar-dam", Text{"Pilavukkal Periyar", "பிளவக்கல் பெரியாறு"}, Dam, "virudhunagar", "vaippar", false, "Virudhunagar", "PilavukkalPeriyar"},
	{"pilavukkal-kovilar-dam", Text{"Pilavukkal Kovilar", "பிளவக்கல் கோவிலாறு"}, Dam, "virudhunagar", "vaippar", false, "Virudhunagar", "PilavukkalKovilar"},
	{"sasthakovil-dam", Text{"Sasthakovil", "சாஸ்தாகோவில்"}, Dam, "virudhunagar", "vaippar", false, "Virudhunagar", "Sasthakovil"},
	{"vembakottai-dam", Text{"Vembakottai", "வெம்பக்கோட்டை"}, Dam, "virudhunagar", "vaippar", false, "Virudhunagar", "Vembakottai"},
	{"anaikuttam-dam", Text{"Anaikuttam", "ஆனைக்குட்டம்"}, Dam, "virudhunagar", "vaippar", false, "Virudhunagar", "Anaikuttam"},
	{"kullursandai-dam", Text{"Kullursandai", "குல்லூர்சந்தை"}, Dam, "virudhunagar", "vaippar", false, "Virudhunagar", "Kullursandai"},
	{"golwarpatti-dam", Text{"Golwarpatti", "கோல்வார்பட்டி"}, Dam, "virudhunagar", "vaippar", false, "Virudhunagar", "Golwarpatti"},
	{"irukkankudi-dam", Text{"Irukkankudi", "இருக்கன்குடி"}, Dam, "virudhunagar", "vaippar", false, "Virudhunagar", "Irrukkangudi"},
	{"adavinainar-dam", Text{"Adavinainar", "அடவிநயினார்"}, Dam, "tenkasi", "tamirabarani", false, "Tenkasi", "Adavinainarkovil"},
	{"gundar-dam", Text{"Gundar", "குண்டாறு"}, Dam, "tenkasi", "tamirabarani", false, "Tenkasi", "Gundar"},
	{"karuppanadhi-dam", Text{"Karuppanadhi", "கருப்பாநதி"}, Dam, "tenkasi", "tamirabarani", false, "Tenkasi", "Karuppanadhi"},
	{"gadananadhi-dam", Text{"Gadananadhi", "கடனாநதி"}, Dam, "tenkasi", "tamirabarani", false, "Tenkasi", "Gatana"},
	{"ramanadhi-dam", Text{"Ramanadhi", "ராமநதி"}, Dam, "tenkasi", "tamirabarani", false, "Tenkasi", "Ramanadhi"},
	{"manimuthar-dam", Text{"Manimuthar", "மணிமுத்தாறு"}, Dam, "tirunelveli", "tamirabarani", false, "Tirunelveli", "Manimuthar"},
	{"vadakku-pachaiyar-dam", Text{"Vadakku Pachaiyar", "வடக்கு பச்சையாறு"}, Dam, "tirunelveli", "tamirabarani", false, "Tirunelveli", "VadakkuPachaiyaru"},
	{"vandal-odai-dam", Text{"Vandal Odai", "வண்டல் ஓடை"}, Dam, "tirunelveli", "tamirabarani", false, "Tirunelveli", "VandalOdai"},
	{"nambiyar-dam", Text{"Nambiyar", "நம்பியாறு"}, Dam, "tirunelveli", "nambiyar", false, "Tirunelveli", "Nambiar"},
	{"kodumudiyar-dam", Text{"Kodumudiyar", "கொடுமுடியாறு"}, Dam, "tirunelveli", "nambiyar", false, "Tirunelveli", "Kodumudiyar"},
	{"pechiparai-dam", Text{"Pechiparai", "பேச்சிப்பாறை"}, Dam, "kanniyakumari", "kodaiyar", false, "Kanniyakumari", "Pechipparai"},
	{"perunchani-dam", Text{"Perunchani", "பெருஞ்சாணி"}, Dam, "kanniyakumari", "kodaiyar", false, "Kanniyakumari", "Perunchani"},
	{"chittar-1-dam", Text{"Chittar I", "சிற்றாறு 1"}, Dam, "kanniyakumari", "kodaiyar", false, "Kanniyakumari", "ChittarI"},
	{"chittar-2-dam", Text{"Chittar II", "சிற்றாறு 2"}, Dam, "kanniyakumari", "kodaiyar", false, "Kanniyakumari", "ChittarII"},
	{"mambazhathuraiyar-dam", Text{"Mambazhathuraiyar", "மாம்பழத்துறையாறு"}, Dam, "kanniyakumari", "kodaiyar", false, "Kanniyakumari", "Mabazhathuraiyar"},
	{"poigaiyar-dam", Text{"Poigaiyar", "பொய்கையாறு"}, Dam, "kanniyakumari", "kodaiyar", false, "Kanniyakumari", "Poigaiyar"},
}

var bySlug = func() map[string]*Entry {
	m := make(map[string]*Entry, len(Dams))
	for i := range Dams {
		m[Dams[i].Slug] = &Dams[i]
	}
	return m
}()

// BySlug returns one dam, or nil.
func BySlug(slug string) *Entry { return bySlug[slug] }

// OfDistrict returns the dams shown under a district, in the report's order.
func OfDistrict(district string) []*Entry {
	var out []*Entry
	for i := range Dams {
		if Dams[i].District == district {
			out = append(out, &Dams[i])
		}
	}
	return out
}

// FullName is "Mettur Dam" in English or Tamil.
func (e *Entry) FullName() Text {
	k := KindName[e.Kind]
	return Text{En: e.Name.En + " " + k.En, Ta: e.Name.Ta + " " + k.Ta}
}

// match finds the dam a row of the report is about. A long name can be cut at
// the foot of a page, so an unfinished name counts when only one dam fits.
func match(district, name string) *Entry {
	i := slices.IndexFunc(Dams, func(e Entry) bool { return e.reportDistrict == district && e.reportName == name })
	if i >= 0 {
		return &Dams[i]
	}
	var found *Entry
	for i := range Dams {
		e := &Dams[i]
		if len(name) >= 6 && e.reportDistrict == district && len(e.reportName) > len(name) && e.reportName[:len(name)] == name {
			if found != nil {
				return nil
			}
			found = e
		}
	}
	return found
}
