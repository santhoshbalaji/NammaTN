package heritagedata

// VisitInfo contains only schedules or fees supported by a reviewed official
// site. Empty values mean unverified, not closed or free. Display the source
// review date and remind visitors to confirm availability before travelling.
type VisitInfo struct {
	Hours, HoursTa string
	// Note is what changes the hours: festival days, a midday break, the last entry.
	Note, NoteTa   string
	Entry, EntryTa string
	Access         string
	// SourceURL and CheckedOn say where and when the hours were read.
	SourceURL, CheckedOn string
}

func VisitFor(slug string) VisitInfo {
	v, ok := reviewedVisitInfo[slug]
	if !ok {
		return VisitInfo{}
	}
	if v.CheckedOn == "" {
		v.CheckedOn = visitCheckedOn
	}
	if v.SourceURL == "" {
		v.SourceURL = reviewedSiteSources[slug]
	}
	return v
}

const (
	visitCheckedOn = "2026-12-22"
	hrceTemple     = "https://hrce.tn.gov.in/hrcehome/index_temple.php?tid="
	tourismPage    = "https://www.tamilnadutourism.tn.gov.in/destinations/"
)

// Hours published by the responsible institution, the HR&CE Department or the
// official Tourism site, in our own words. No promise of day-of-visit
// availability.
var reviewedVisitInfo = map[string]VisitInfo{
	"keeladi-excavation-site": {
		Hours:   "Monday, Wednesday–Friday 10:00–18:00; Saturday–Sunday 10:00–19:00. Closed Tuesdays and national holidays.",
		HoursTa: "திங்கள், புதன்–வெள்ளி 10:00–18:00; சனி, ஞாயிறு 10:00–19:00. செவ்வாய் மற்றும் தேசிய விடுமுறை நாட்களில் விடுமுறை.",
		Entry:   "Indian adults ₹15; children aged 5–12 ₹10; students ₹5. Foreign adults ₹50; children aged 5–12 ₹25.",
		EntryTa: "இந்தியர்: பெரியவர் ₹15; 5–12 வயதுக் குழந்தைகள் ₹10; மாணவர் ₹5. வெளிநாட்டவர்: பெரியவர் ₹50; 5–12 வயது ₹25.", CheckedOn: "2026-10-13",
	},
	"padmanabhapuram-palace": {
		Hours:   "09:00–12:30 and 14:00–16:30. Closed Mondays.",
		HoursTa: "09:00–12:30, 14:00–16:30. திங்கட்கிழமை விடுமுறை.", CheckedOn: "2026-10-13",
	},
	"fort-st-george-chennai": {
		Hours:   "Fort Museum 09:00–17:00. Closed Fridays.",
		HoursTa: "கோட்டை அருங்காட்சியகம் 09:00–17:00. வெள்ளிக்கிழமை விடுமுறை.",
		Entry:   "Ticketed museum", EntryTa: "அருங்காட்சியகத்திற்கு நுழைவுச்சீட்டு உண்டு", CheckedOn: "2026-10-13",
	},
	"vainu-bappu-observatory": {
		Hours:   "Public visits every Saturday, 14:00–21:00. Evening stargazing depends on clear skies.",
		HoursTa: "பொதுமக்களுக்குச் சனிக்கிழமைகளில் 14:00–21:00. மாலையில் விண்மீன் பார்ப்பது தெளிவான வானத்தைப் பொறுத்தது.",
		Entry:   "₹50 per person; children under 12 free. Tickets 14:00–16:30; evening-only tickets 18:30–19:15.",
		EntryTa: "ஒருவருக்கு ₹50; 12 வயதுக்குட்பட்டோருக்கு இலவசம். நுழைவுச்சீட்டு 14:00–16:30; மாலை மட்டும் 18:30–19:15.", CheckedOn: "2026-10-13",
	},
	"kapaleeshwarar-temple-mylapore": {
		Hours: "05:30–12:30 and 16:00–21:30", HoursTa: "05:30–12:30, 16:00–21:30",
		Note: "Open for 24 hours on Mahashivaratri.", NoteTa: "மகா சிவராத்திரியன்று 24 மணி நேரமும் திறந்திருக்கும்.", SourceURL: hrceTemple + "1",
	},
	"parthasarathy-temple-triplicane": {
		Hours: "06:00–12:00 and 16:00–21:00. Saturdays 05:30–13:00 and 16:00–22:00.", HoursTa: "06:00–12:00, 16:00–21:00. சனிக்கிழமை 05:30–13:00, 16:00–22:00.", SourceURL: hrceTemple + "5",
	},
	"sangameswarar-temple-bhavani": {
		Hours: "05:30–13:00 and 16:00–20:00", HoursTa: "05:30–13:00, 16:00–20:00",
		Note: "On new moon days it stays open from 05:30 to 20:00 without a break.", NoteTa: "அமாவாசை நாட்களில் 05:30 முதல் 20:00 வரை இடைவேளையின்றித் திறந்திருக்கும்.", SourceURL: hrceTemple + "10224",
	},
	"bannari-amman-temple": {
		Hours: "05:00–21:00, no midday break", HoursTa: "05:00–21:00, நண்பகல் இடைவேளை இல்லை", SourceURL: hrceTemple + "10245",
	},
	"mangadu-kamakshi-amman-temple": {
		Hours: "Sunday, Tuesday and Friday 05:00–21:00. Other days 06:00–13:30 and 15:00–20:45.", HoursTa: "ஞாயிறு, செவ்வாய், வெள்ளி 05:00–21:00. மற்ற நாட்களில் 06:00–13:30, 15:00–20:45.", SourceURL: hrceTemple + "1649",
	},
	"melmalayanur-angalamman-temple": {
		Hours: "06:00–21:00", HoursTa: "06:00–21:00", SourceURL: hrceTemple + "20342",
	},
	"annamalaiyar-temple-tiruvannamalai": {
		Hours: "05:30–20:00", HoursTa: "05:30–20:00",
		Note:   "On weekends, full moon days, holidays and busy days you must join the queue by 19:30.",
		NoteTa: "வார இறுதி, பௌர்ணமி, விடுமுறை மற்றும் கூட்டமான நாட்களில் 19:30-க்குள் வரிசையில் சேர வேண்டும்.", SourceURL: hrceTemple + "20343",
	},
	"sri-ranganathaswamy-temple-srirangam": {
		Hours: "06:00–21:00, with breaks", HoursTa: "06:00–21:00, இடைவேளைகளுடன்",
		Note:   "The main shrine is closed 07:15–09:00, 12:30–14:15 and 17:30–19:00. Hours change during festivals.",
		NoteTa: "மூலவர் சன்னதி 07:15–09:00, 12:30–14:15, 17:30–19:00 நேரங்களில் மூடப்படும். விழாக்காலங்களில் நேரம் மாறும்.", SourceURL: hrceTemple + "25700",
	},
	"samayapuram-mariamman-temple": {
		Hours: "05:30–21:00", HoursTa: "05:30–21:00", SourceURL: hrceTemple + "25704",
	},
	"jambukeswarar-temple-thiruvanaikaval": {
		Hours: "Monday–Thursday 06:00–13:00 and 15:00–21:00. Friday–Sunday 06:00–21:00.", HoursTa: "திங்கள்–வியாழன் 06:00–13:00, 15:00–21:00. வெள்ளி–ஞாயிறு 06:00–21:00.", SourceURL: hrceTemple + "25706",
	},
	"meenakshi-amman-temple-madurai": {
		Hours: "05:00–12:30 and 16:00–22:00", HoursTa: "05:00–12:30, 16:00–22:00", SourceURL: hrceTemple + "31962",
	},
	"thiruparankundram-murugan-temple": {
		Hours: "05:30–13:00 and 16:00–21:00", HoursTa: "05:30–13:00, 16:00–21:00", SourceURL: hrceTemple + "31985",
	},
	"palani-murugan-temple": {
		Hours: "05:45–20:00", HoursTa: "05:45–20:00",
		Note:   "Opens at 04:00 and closes after 21:00 in the ten-day Thaipusam, Panguni Uthiram and Kandha Shashti festivals, on monthly Karthigai, Pongal, the Tamil and English New Year, Deepavali and all through Margazhi.",
		NoteTa: "தைப்பூசம், பங்குனி உத்திரம், கந்த சஷ்டி ஆகிய பத்து நாள் விழாக்கள், மாதக் கார்த்திகை, பொங்கல், தமிழ் மற்றும் ஆங்கிலப் புத்தாண்டு, தீபாவளி, மார்கழி மாதம் முழுவதும் 04:00-க்குத் திறந்து 21:00-க்குப் பிறகே மூடப்படும்.", SourceURL: hrceTemple + "32203",
	},
	"ramanathaswamy-temple-rameswaram": {
		Hours: "Worship 05:00–13:00 and 15:15–20:00", HoursTa: "தரிசனம் 05:00–13:00, 15:15–20:00",
		Note:   "The 22 well baths run 05:30–12:30 and 15:00–19:00.",
		NoteTa: "22 தீர்த்த நீராடல் 05:30–12:30, 15:00–19:00.", SourceURL: hrceTemple + "35671",
	},
	"tiruchendur-murugan-temple": {
		Hours: "04:00–21:00, no midday break", HoursTa: "04:00–21:00, நண்பகல் இடைவேளை இல்லை",
		Note:   "Join the free queue by 19:30. Margazhi hours are 03:00–20:00. The temple opens at 01:00 on Thaipusam, Vaikasi Visakam and the first and sixth days of Kandha Shashti.",
		NoteTa: "இலவச வரிசையில் 19:30-க்குள் சேர வேண்டும். மார்கழியில் 03:00–20:00. தைப்பூசம், வைகாசி விசாகம், கந்த சஷ்டியின் முதல் மற்றும் ஆறாம் நாட்களில் 01:00-க்குத் திறக்கப்படும்.", SourceURL: hrceTemple + "38271",
	},
	"masani-amman-temple-anaimalai": {
		Hours: "06:00–20:00", HoursTa: "06:00–20:00", SourceURL: hrceTemple + "9759",
	},
	"perur-patteeswarar-temple": {
		Hours: "06:00–13:00 and 16:00–21:00", HoursTa: "06:00–13:00, 16:00–21:00", SourceURL: hrceTemple + "9760",
	},
	"marudhamalai-murugan-temple": {
		Hours: "06:00–13:00 and 14:00–20:00", HoursTa: "06:00–13:00, 14:00–20:00",
		Note:   "No one may go up the hill after 19:00 because of wild animals. On special days there is no midday break.",
		NoteTa: "வனவிலங்கு நடமாட்டம் காரணமாக 19:00-க்குப் பிறகு மலையேற அனுமதி இல்லை. சிறப்பு நாட்களில் நண்பகல் இடைவேளை இல்லை.", SourceURL: hrceTemple + "9762",
	},
	"thousand-lights-mosque": {
		Hours: "05:30–21:00", HoursTa: "05:30–21:00", SourceURL: tourismPage + "thousand-lights-mosque",
	},
	"kodaikanal-lake": {
		Hours: "06:00–17:00", HoursTa: "06:00–17:00",
		Entry: "No entry fee for the lake", EntryTa: "ஏரிக்கு நுழைவுக் கட்டணம் இல்லை", SourceURL: tourismPage + "kodaikanal-lake",
	},
}
