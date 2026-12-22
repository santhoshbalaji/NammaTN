package heritagedata

import "slices"

// Text is one line in English and Tamil.
type Text struct {
	En string `json:"en"`
	Ta string `json:"ta"`
}

// TripStop is one stop of a trip: a place of the catalog (Slug), or a named
// place we have no page for.
type TripStop struct {
	Slug string
	Name Text // only when Slug is empty
	Note Text
}

// Trip is a pilgrim circuit or a day out, in visiting order.
type Trip struct {
	Slug    string
	Kind    string // pilgrim | day
	Days    int
	For     []string // interests, see Interests
	Title   Text
	Summary Text
	Stops   []TripStop
	Tips    []Text
}

// CalendarDay is a dated festival or holiday on the visit page.
type CalendarDay struct {
	From string `json:"from"` // YYYY-MM-DD
	To   string `json:"to"`
	Name Text   `json:"name"`
	Note Text   `json:"note"`
	Trip string `json:"trip,omitempty"`  // slug of a related trip
	Site string `json:"place,omitempty"` // slug of a related place
}

// FullMoon is one Pournami window in Indian time, when people walk around the
// Tiruvannamalai hill.
type FullMoon struct {
	Start string `json:"start"`
	End   string `json:"end"`
}

// GirivalamTrip is the trip whose page lists the full moon windows.
const GirivalamTrip = "girivalam-tiruvannamalai"

// SiteBySlug returns one place of the catalog.
func SiteBySlug(slug string) (Site, bool) {
	i := slices.IndexFunc(Sites, func(s Site) bool { return s.Slug == slug })
	if i < 0 {
		return Site{}, false
	}
	return Sites[i], true
}

// TripBySlug returns one trip.
func TripBySlug(slug string) (Trip, bool) {
	i := slices.IndexFunc(Trips, func(t Trip) bool { return t.Slug == slug })
	if i < 0 {
		return Trip{}, false
	}
	return Trips[i], true
}

func at(slug, en, ta string) TripStop { return TripStop{Slug: slug, Note: Text{en, ta}} }

// FullMoons are calculated from the positions of the sun and moon (elongation
// 168° to 180°) and agree with published almanacs to within a few minutes.
var FullMoons = []FullMoon{
	{"2026-12-23T10:47", "2026-12-24T06:58"},
	{"2027-01-21T21:30", "2027-01-22T17:47"},
	{"2027-02-20T07:59", "2027-02-21T04:53"},
	{"2027-03-21T18:21", "2027-03-22T16:13"},
	{"2027-04-20T04:51", "2027-04-21T03:57"},
	{"2027-05-19T16:03", "2027-05-20T16:29"},
	{"2027-06-18T04:35", "2027-06-19T06:14"},
	{"2027-07-17T18:49", "2027-07-18T21:15"},
	{"2027-08-16T10:29", "2027-08-17T12:59"},
	{"2027-09-15T02:49", "2027-09-16T04:33"},
	{"2027-10-14T18:49", "2027-10-15T19:17"},
	{"2027-11-13T09:55", "2027-11-14T08:56"},
	{"2027-12-12T23:56", "2027-12-13T21:39"},
}

// Calendar holds the government holidays people travel on, and star days we
// calculated ourselves (their note says so).
var Calendar = []CalendarDay{
	{"2027-01-15", "2027-01-17", Text{"Pongal holidays", "பொங்கல் விடுமுறை"}, Text{"Friday to Sunday: Pongal, Thiruvalluvar Day and Uzhavar Thirunal. Beaches, Mamallapuram and hill stations are very crowded.", "வெள்ளி முதல் ஞாயிறு வரை: பொங்கல், திருவள்ளுவர் நாள், உழவர் திருநாள். கடற்கரைகள், மாமல்லபுரம், மலைவாழிடங்களில் கூட்டம் மிக அதிகம்."}, "mamallapuram-day-trip", ""},
	{"2027-01-22", "2027-01-22", Text{"Thaipusam", "தைப்பூசம்"}, Text{"Government holiday on a Friday. Palani and Tiruchendur open hours earlier than usual.", "வெள்ளிக்கிழமை, அரசு விடுமுறை. பழனி, திருச்செந்தூர் கோயில்கள் வழக்கத்தைவிடப் பல மணி நேரம் முன்பே திறக்கும்."}, "six-murugan-temples", "palani-murugan-temple"},
	{"2027-03-06", "2027-03-06", Text{"Mahashivaratri", "மகா சிவராத்திரி"}, Text{"Many Shiva temples stay open all night. Kapaleeshwarar in Mylapore is open for 24 hours.", "பல சிவன் கோயில்கள் இரவு முழுவதும் திறந்திருக்கும். மயிலாப்பூர் கபாலீசுவரர் கோயில் 24 மணி நேரமும் திறந்திருக்கும்."}, "pancha-bhoota-temples", "kapaleeshwarar-temple-mylapore"},
	{"2027-03-10", "2027-03-10", Text{"Ramzan", "ரம்ஜான்"}, Text{"Government holiday. The day can shift by one when the moon is sighted.", "அரசு விடுமுறை. பிறை தெரிவதைப் பொறுத்து ஒரு நாள் மாறலாம்."}, "coromandel-shrines", "nagore-dargah"},
	{"2027-03-22", "2027-03-22", Text{"Panguni Uthiram", "பங்குனி உத்திரம்"}, Text{"Date calculated by NammaTN from the star Uthiram. Check with the temple.", "உத்திர நட்சத்திரத்தைக் கொண்டு நம்ம TN கணக்கிட்ட நாள். கோயிலில் உறுதி செய்யவும்."}, "six-murugan-temples", "palani-murugan-temple"},
	{"2027-03-26", "2027-03-26", Text{"Good Friday", "புனித வெள்ளி"}, Text{"Government holiday. Easter Sunday is 28 March. Velankanni is busy all week.", "அரசு விடுமுறை. ஈஸ்டர் ஞாயிறு மார்ச் 28. வேளாங்கண்ணியில் வாரம் முழுவதும் கூட்டம் இருக்கும்."}, "coromandel-shrines", "velankanni-basilica"},
	{"2027-04-14", "2027-04-14", Text{"Tamil New Year", "தமிழ்ப் புத்தாண்டு"}, Text{"Government holiday. Temples open early.", "அரசு விடுமுறை. கோயில்கள் அதிகாலையிலேயே திறக்கும்."}, "", ""},
	{"2027-04-19", "2027-04-19", Text{"Mahavir Jayanti", "மகாவீர் ஜெயந்தி"}, Text{"Government holiday. Special prayers at Jain temples.", "அரசு விடுமுறை. சமணக் கோயில்களில் சிறப்பு வழிபாடு."}, "jain-heritage", "mel-sithamur-jain-math"},
}

// Trips in display order.
var Trips = []Trip{
	{
		Slug: "six-murugan-temples", Kind: "pilgrim", Days: 4, For: pilgrim,
		Title:   Text{"The six Murugan temples (Arupadai Veedu)", "முருகனின் அறுபடை வீடுகள்"},
		Summary: Text{"All six abodes of Murugan in their traditional order, with opening hours, the station to use and the distance between them.", "முருகனின் ஆறு படைவீடுகளும் மரபு வரிசைப்படி — திறந்திருக்கும் நேரம், இறங்க வேண்டிய இரயில் நிலையம், இடைப்பட்ட தூரம்."},
		Stops: []TripStop{
			at("thiruparankundram-murugan-temple", "First abode. Cut into the rock of the hill, 8 km from Madurai city.", "முதல் படைவீடு. மலையைக் குடைந்த கோயில்; மதுரை நகரிலிருந்து 8 கி.மீ."),
			at("tiruchendur-murugan-temple", "Second abode, on the sea shore. Keep time for the sea and the Nazhi Kinaru bath.", "இரண்டாம் படைவீடு, கடற்கரையில். கடல் நீராடலுக்கும் நாழிக்கிணற்றுக்கும் நேரம் ஒதுக்குங்கள்."),
			at("palani-murugan-temple", "Third abode. Climb the steps, or take the winch train or rope car.", "மூன்றாம் படைவீடு. படிகளில் ஏறலாம்; இழுவை இரயில், கம்பிவட ஊர்தியும் உண்டு."),
			at("swamimalai-murugan-temple", "Fourth abode, near Kumbakonam. 60 steps.", "நான்காம் படைவீடு, கும்பகோணம் அருகே. 60 படிகள்."),
			at("tiruttani-murugan-temple", "Fifth abode. 365 steps, or go up by road.", "ஐந்தாம் படைவீடு. 365 படிகள்; சாலை வழியும் உண்டு."),
			at("pazhamudircholai-murugan-temple", "Sixth abode, in the Alagar hills. See the Kallalagar temple below it on the same trip.", "ஆறாம் படைவீடு, அழகர்மலையில். கீழே உள்ள கள்ளழகர் கோயிலையும் சேர்த்துப் பாருங்கள்."),
		},
		Tips: []Text{
			{"The six are spread across the state, so allow three to four days by road.", "ஆறும் மாநிலம் முழுவதும் பரவியுள்ளன; சாலை வழியே மூன்று முதல் நான்கு நாட்கள் தேவை."},
			{"For the shortest drive, do Tiruchendur, Thiruparankundram, Pazhamudircholai, Palani, Swamimalai and Tiruttani, from south to north.", "குறைந்த பயணத்திற்கு: திருச்செந்தூர், திருப்பரங்குன்றம், பழமுதிர்சோலை, பழனி, சுவாமிமலை, திருத்தணி எனத் தெற்கிலிருந்து வடக்கே செல்லுங்கள்."},
			{"On Thaipusam (22 January 2027) expect very long queues at Palani.", "தைப்பூசத்தன்று (22 ஜனவரி 2027) பழனியில் மிக நீண்ட வரிசை இருக்கும்."},
		},
	},
	{
		Slug: "navagraha-temples", Kind: "pilgrim", Days: 2, For: pilgrim,
		Title:   Text{"The nine Navagraha temples near Kumbakonam", "கும்பகோணம் அருகே ஒன்பது நவக்கிரகத் தலங்கள்"},
		Summary: Text{"The nine planet temples of the Kaveri delta in a sensible driving order, starting and ending near Kumbakonam.", "காவிரி டெல்டாவின் ஒன்பது நவக்கிரகத் தலங்களும், கும்பகோணம் பகுதியில் தொடங்கிச் செல்ல ஏற்ற வரிசையில்."},
		Stops: []TripStop{
			at("thingalur-kailasanathar-temple", "Moon (Monday).", "சந்திரன் (திங்கள்)."),
			at("alangudi-apatsahayesvarar-temple", "Jupiter (Thursday).", "குரு (வியாழன்)."),
			at("thirunageswaram-naganathar-temple", "Rahu. The milk offering is during Rahu Kalam.", "ராகு. பாலபிஷேகம் ராகு காலத்தில் நடைபெறும்."),
			at("suriyanar-koil", "Sun (Sunday).", "சூரியன் (ஞாயிறு)."),
			at("kanjanur-agniswarar-temple", "Venus (Friday).", "சுக்கிரன் (வெள்ளி)."),
			at("vaitheeswaran-koil", "Mars (Tuesday).", "செவ்வாய் (செவ்வாய்க்கிழமை)."),
			at("thiruvenkadu-swetharanyeswarar-temple", "Mercury (Wednesday).", "புதன் (புதன்கிழமை)."),
			at("keezhaperumpallam-naganathar-temple", "Ketu.", "கேது."),
			{Name: Text{"Dharbaranyeswarar Temple, Thirunallar", "திருநள்ளாறு தர்ப்பாரண்யேசுவரர் கோயில்"}, Note: Text{"Saturn (Saturday). In Karaikal, which is part of Puducherry.", "சனி (சனிக்கிழமை). புதுச்சேரியின் காரைக்கால் பகுதியில் உள்ளது."}},
		},
		Tips: []Text{
			{"Seeing all nine in one day needs a start before 06:00. Most of these temples close at midday, so two days is easier.", "ஒரே நாளில் ஒன்பதையும் காண 06:00-க்கு முன்பே தொடங்க வேண்டும். பெரும்பாலான கோயில்கள் நண்பகலில் மூடப்படும்; இரண்டு நாட்கள் எளிது."},
			{"Kumbakonam has the most buses, taxis and rooms.", "பேருந்து, வாடகை வண்டி, தங்கும் வசதி கும்பகோணத்தில் அதிகம்."},
		},
	},
	{
		Slug: GirivalamTrip, Kind: "pilgrim", Days: 1, For: []string{"pilgrim", "trek"},
		Title:   Text{"Girivalam 2027: full moon dates and times, Tiruvannamalai", "கிரிவலம் 2027: திருவண்ணாமலை பௌர்ணமி நாட்களும் நேரமும்"},
		Summary: Text{"Full moon start and end times for every month of 2027, for the 14 km walk around the Arunachala hill.", "அருணாசல மலையைச் சுற்றும் 14 கி.மீ. கிரிவலத்திற்கு, 2027-இன் ஒவ்வொரு மாதப் பௌர்ணமியின் தொடக்க, முடிவு நேரங்கள்."},
		Stops: []TripStop{
			at("annamalaiyar-temple-tiruvannamalai", "Start at the main tower and keep the hill on your right.", "ராஜகோபுரத்தில் தொடங்கி, மலை உங்கள் வலப்பக்கம் இருக்குமாறு செல்லுங்கள்."),
		},
		Tips: []Text{
			{"The walk is about 14 km on a tar road and takes four to five hours. Most people go barefoot, so the evening and night are easier.", "பாதை சுமார் 14 கி.மீ. தார்ச்சாலை; நான்கு முதல் ஐந்து மணி நேரம் ஆகும். பலரும் வெறுங்காலுடன் நடப்பதால் மாலையும் இரவும் எளிது."},
			{"The eight lingam shrines around the hill mark the eight directions.", "மலையைச் சுற்றியுள்ள அஷ்ட லிங்கங்கள் எட்டுத் திசைகளைக் குறிக்கின்றன."},
			{"Carry little, drink water often, and agree on a meeting point: phone signals are weak in the crowd.", "குறைவாகவே எடுத்துச் செல்லுங்கள், அடிக்கடி நீர் அருந்துங்கள், சந்திக்கும் இடத்தை முன்பே முடிவு செய்யுங்கள்: கூட்டத்தில் கைபேசிச் சமிக்ஞை குறையும்."},
		},
	},
	{
		Slug: "pancha-bhoota-temples", Kind: "pilgrim", Days: 3, For: pilgrim,
		Title:   Text{"The five element Shiva temples (Pancha Bhoota)", "பஞ்சபூதத் தலங்கள்"},
		Summary: Text{"Earth, water, fire and space in Tamil Nadu, and air just across the border in Andhra Pradesh.", "நிலம், நீர், நெருப்பு, ஆகாயம் தமிழ்நாட்டில்; காற்று ஆந்திர எல்லையைத் தாண்டி."},
		Stops: []TripStop{
			{Name: Text{"Srikalahasti Temple, Andhra Pradesh", "ஸ்ரீகாளஹஸ்தி கோயில், ஆந்திரப் பிரதேசம்"}, Note: Text{"Air.", "காற்று."}},
			at("ekambareswarar-temple-kanchipuram", "Earth.", "நிலம்."),
			at("annamalaiyar-temple-tiruvannamalai", "Fire.", "நெருப்பு."),
			at("nataraja-temple-chidambaram", "Space.", "ஆகாயம்."),
			at("jambukeswarar-temple-thiruvanaikaval", "Water.", "நீர்."),
		},
		Tips: []Text{{"Going north to south like this takes two to three days by road.", "இப்படி வடக்கிலிருந்து தெற்கே சாலை வழியே இரண்டு முதல் மூன்று நாட்கள் ஆகும்."}},
	},
	{
		Slug: "chennai-one-day", Kind: "day", Days: 1, For: []string{"city", "pilgrim", "sea", "heritage"},
		Title:   Text{"One day in Chennai: temples, church, mosques and the beach", "சென்னையில் ஒரு நாள்: கோயில்கள், தேவாலயம், பள்ளிவாசல்கள், கடற்கரை"},
		Summary: Text{"Places of worship of three faiths, the museum and Marina Beach, all within about 6 km.", "மூன்று சமய வழிபாட்டிடங்கள், அருங்காட்சியகம், மெரினா கடற்கரை — அனைத்தும் சுமார் 6 கி.மீ. பரப்புக்குள்."},
		Stops: []TripStop{
			at("kapaleeshwarar-temple-mylapore", "Go early; it closes at 12:30.", "காலையிலேயே செல்லுங்கள்; 12:30-க்கு மூடப்படும்."),
			at("santhome-basilica", "A 15 minute walk from the temple.", "கோயிலில் இருந்து 15 நிமிட நடை."),
			at("parthasarathy-temple-triplicane", "Reach before 12:00.", "12:00-க்குள் செல்லுங்கள்."),
			at("wallajah-mosque-triplicane", "Visit outside prayer times and dress modestly.", "தொழுகை நேரம் தவிர்த்துச் செல்லுங்கள்; உடலை மூடிய ஆடை அணியுங்கள்."),
			at("government-museum-egmore", "Do not miss the bronze gallery.", "வெண்கலச் சிலைக்கூடத்தைத் தவறவிடாதீர்கள்."),
			at("marina-beach-chennai", "For the evening. Do not swim: the currents are dangerous.", "மாலைக்கு. நீந்த வேண்டாம்: நீரோட்டம் ஆபத்தானது."),
		},
	},
	{
		Slug: "kanchipuram-day-trip", Kind: "day", Days: 1, For: []string{"pilgrim", "heritage"},
		Title:   Text{"Kanchipuram in one day", "ஒரே நாளில் காஞ்சிபுரம்"},
		Summary: Text{"Five great temples in one town, 75 km from Chennai.", "சென்னையிலிருந்து 75 கி.மீ. தொலைவில், ஒரே ஊரில் ஐந்து பெருங்கோயில்கள்."},
		Stops: []TripStop{
			at("kailasanathar-temple-kanchipuram", "The oldest, and quiet in the morning.", "மிகப் பழையது; காலையில் அமைதியாக இருக்கும்."),
			at("ekambareswarar-temple-kanchipuram", "", ""),
			at("kamakshi-amman-temple-kanchipuram", "", ""),
			at("vaikunta-perumal-temple-kanchipuram", "Look for the carved history of the Pallava kings.", "பல்லவ மன்னர்களின் வரலாற்றுச் சிற்பங்களைப் பாருங்கள்."),
			at("varadharaja-perumal-temple-kanchipuram", "About 3 km from the others.", "மற்றவற்றிலிருந்து சுமார் 3 கி.மீ."),
		},
		Tips: []Text{{"Most temples here close from about 12:30 to 16:00. Use that time for a silk weaver's shop.", "இங்குள்ள பெரும்பாலான கோயில்கள் சுமார் 12:30 முதல் 16:00 வரை மூடப்படும். அந்த நேரத்தில் பட்டு நெசவுக் கடைகளைப் பார்க்கலாம்."}},
	},
	{
		Slug: "mamallapuram-day-trip", Kind: "day", Days: 1, For: []string{"heritage", "sea"},
		Title:   Text{"Mamallapuram in one day", "ஒரே நாளில் மாமல்லபுரம்"},
		Summary: Text{"The Pallava port town: carved chariots, the great relief and the temple on the shore.", "பல்லவர் துறைமுக நகர்: கல் ரதங்கள், அர்ச்சுனன் தபசு, கடற்கரைக் கோயில்."},
		Stops: []TripStop{
			at("pancha-rathas-mamallapuram", "", ""),
			at("arjunas-penance-mamallapuram", "The hill behind it has caves and the lighthouse.", "பின்னால் உள்ள குன்றில் குடைவரைகளும் கலங்கரை விளக்கமும் உள்ளன."),
			at("shore-temple-mamallapuram", "Best in the early morning or late afternoon.", "அதிகாலை அல்லது மாலை சிறந்தது."),
			at("vedanthangal-bird-sanctuary", "Add this from November to February, when the birds nest.", "பறவைகள் கூடு கட்டும் நவம்பர் முதல் பிப்ரவரி வரை இதையும் சேர்க்கலாம்."),
		},
	},
	{
		Slug: "chola-temples", Kind: "day", Days: 2, For: []string{"heritage", "pilgrim"},
		Title:   Text{"The great Chola temples", "சோழர் பெருங்கோயில்கள்"},
		Summary: Text{"The three UNESCO World Heritage temples of the Cholas, with Thanjavur palace and Kumbakonam on the way.", "சோழர்களின் மூன்று யுனெஸ்கோ உலகப் பாரம்பரியக் கோயில்கள்; வழியில் தஞ்சை அரண்மனையும் கும்பகோணமும்."},
		Stops: []TripStop{
			at("brihadisvara-temple-thanjavur", "", ""),
			at("thanjavur-maratha-palace", "Bronzes and palm-leaf manuscripts.", "செப்புத் திருமேனிகளும் ஓலைச்சுவடிகளும்."),
			at("airavatesvara-temple-darasuram", "", ""),
			at("adi-kumbeswarar-temple-kumbakonam", "", ""),
			at("gangaikonda-cholapuram", "", ""),
		},
		Tips: []Text{{"One long day by car. With two days, stay in Kumbakonam.", "வாகனத்தில் ஒரு நீண்ட நாள். இரண்டு நாட்கள் இருந்தால் கும்பகோணத்தில் தங்குங்கள்."}},
	},
	{
		Slug: "madurai-two-days", Kind: "day", Days: 2, For: []string{"city", "pilgrim", "heritage"},
		Title:   Text{"Madurai in two days", "இரண்டு நாட்களில் மதுரை"},
		Summary: Text{"The old city on foot, then the hills around it: two Murugan temples and the Jain caves.", "முதலில் பழைய நகரம்; பின் சுற்றியுள்ள மலைகள்: இரண்டு முருகன் கோயில்களும் சமணக் குகைகளும்."},
		Stops: []TripStop{
			at("meenakshi-amman-temple-madurai", "Closed 12:30 to 16:00.", "12:30 முதல் 16:00 வரை மூடப்படும்."),
			at("thirumalai-nayakkar-mahal", "", ""),
			at("kazimar-big-mosque-madurai", "", ""),
			at("gandhi-memorial-museum-madurai", "", ""),
			at("thiruparankundram-murugan-temple", "Day two starts here.", "இரண்டாம் நாள் இங்கிருந்து."),
			at("samanar-hills-madurai", "Climb before the rock gets hot.", "பாறை சூடாகும் முன் ஏறுங்கள்."),
			at("keeladi-excavation-site", "Closed on Tuesdays.", "செவ்வாய்க்கிழமை விடுமுறை."),
			at("alagar-koyil", "", ""),
			at("pazhamudircholai-murugan-temple", "", ""),
		},
	},
	{
		Slug: "rameswaram-two-days", Kind: "day", Days: 2, For: pilgrimSea,
		Title:   Text{"Rameswaram and Dhanushkodi", "இராமேசுவரமும் தனுஷ்கோடியும்"},
		Summary: Text{"The island temple with its 22 wells, the sea bridge and the town the 1964 cyclone destroyed.", "22 தீர்த்தக் கிணறுகள் கொண்ட தீவுக் கோயில், கடல் பாலம், 1964 புயலில் அழிந்த ஊர்."},
		Stops: []TripStop{
			at("pamban-bridge", "Stop on the road bridge side and watch for trains.", "சாலைப் பாலத்தின் ஓரம் நின்று இரயில்களைப் பார்க்கலாம்."),
			at("ramanathaswamy-temple-rameswaram", "Bathe in the wells first, then worship. Bring dry clothes.", "முதலில் தீர்த்தங்களில் நீராடி, பின் தரிசனம். மாற்றுடை கொண்டு வாருங்கள்."),
			{Name: Text{"Dr A.P.J. Abdul Kalam National Memorial, Pei Karumbu", "டாக்டர் ஆ.ப.ஜெ. அப்துல் கலாம் தேசிய நினைவகம், பேய்க்கரும்பு"}, Note: Text{"The burial place of the former President, on the main road into the town.", "முன்னாள் குடியரசுத் தலைவரின் அடக்கத்தலம்; ஊருக்குச் செல்லும் முதன்மைச் சாலையில்."}},
			at("dhanushkodi", "Go in daylight and return before evening. There is little shade or water.", "பகலில் சென்று மாலைக்குள் திரும்புங்கள். நிழலும் குடிநீரும் குறைவு."),
		},
	},
	{
		Slug: "kanyakumari-two-days", Kind: "day", Days: 2, For: []string{"sea", "heritage", "pilgrim"},
		Title:   Text{"Kanyakumari and around", "கன்னியாகுமரியும் சுற்றுப்புறமும்"},
		Summary: Text{"The southern tip, the memorials in the sea, a wooden palace and Jain rock carvings.", "இந்தியாவின் தென்முனை, கடல்நடு நினைவிடங்கள், மர அரண்மனை, சமணப் பாறைச் சிற்பங்கள்."},
		Stops: []TripStop{
			at("kumari-amman-temple-kanyakumari", "", ""),
			at("vivekananda-rock-memorial", "Ferries stop in rough weather. Queue early.", "கடல் சீற்றத்தில் படகுகள் நிறுத்தப்படும். காலையிலேயே வரிசையில் சேருங்கள்."),
			at("suchindram-thanumalayan-temple", "", ""),
			at("padmanabhapuram-palace", "Closed on Mondays.", "திங்கட்கிழமை விடுமுறை."),
			at("chitharal-jain-monuments", "A steady walk uphill.", "மெதுவான மலையேற்ற நடை."),
		},
	},
	{
		Slug: "coromandel-shrines", Kind: "day", Days: 2, For: pilgrimSea,
		Title:   Text{"Velankanni, Nagore and the delta coast", "வேளாங்கண்ணி, நாகூர், டெல்டா கடற்கரை"},
		Summary: Text{"A basilica, a dargah and a great temple within 45 km, then the old ports to the north.", "45 கி.மீ. தூரத்திற்குள் ஒரு பேராலயம், ஒரு தர்கா, ஒரு பெருங்கோயில்; பின் வடக்கே பழைய துறைமுகங்கள்."},
		Stops: []TripStop{
			at("velankanni-basilica", "The main feast is from 29 August to 8 September.", "ஆண்டுப் பெருவிழா ஆகஸ்ட் 29 முதல் செப்டம்பர் 8 வரை."),
			at("nagore-dargah", "", ""),
			at("thyagaraja-temple-tiruvarur", "", ""),
			at("fort-dansborg-tharangambadi", "", ""),
			at("poompuhar", "", ""),
		},
	},
	{
		Slug: "jain-heritage", Kind: "day", Days: 4, For: []string{"heritage", "pilgrim", "trek"},
		Title:   Text{"Jain Tamil Nadu", "சமணத் தமிழகம்"},
		Summary: Text{"Living temples and old rock shrines of the Tamil Jains, from Gingee to Kanyakumari.", "செஞ்சி முதல் குமரி வரை, தமிழ்ச் சமணரின் இன்றைய கோயில்களும் பழைய பாறைக் குடைவரைகளும்."},
		Stops: []TripStop{
			at("mel-sithamur-jain-math", "", ""),
			at("tirumalai-jain-temples", "", ""),
			at("sittanavasal-cave", "Paintings on the ceiling. Do not use flash.", "கூரையில் ஓவியங்கள். ஒளிப்பளிச்சீடு பயன்படுத்த வேண்டாம்."),
			at("samanar-hills-madurai", "", ""),
			at("vettuvan-koil-kazhugumalai", "The Jain carvings are on the same hill.", "சமணச் சிற்பங்கள் அதே மலையில் உள்ளன."),
			at("chitharal-jain-monuments", "", ""),
		},
	},
}
