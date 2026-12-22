package heritagedata

import "math"

// Stop is a railway station or an airport near a place.
type Stop struct {
	Code   string
	Name   string
	NameTa string
	Lat    float64
	Lng    float64
}

// NearStop is the stop to use for one place. Km is the straight-line distance,
// and 0 where a mountain lies between and the figure would mislead.
type NearStop struct {
	Stop
	Km float64
}

// mainStations are stations where long-distance trains stop, plus a few Chennai
// city stations. Small halts are left out on purpose: the nearest halt is often
// one with two trains a day. Positions © OpenStreetMap contributors and Wikidata.
var mainStations = []Stop{
	{"AJJ", "Arakkonam Junction", "அரக்கோணம் சந்திப்பு", 13.0812, 79.6641},
	{"ALU", "Ariyalur", "அரியலூர்", 11.1489, 79.0686},
	{"CGL", "Chengalpattu Junction", "செங்கல்பட்டு சந்திப்பு", 12.6935, 79.9805},
	{"MAS", "Chennai Central", "சென்னை சென்ட்ரல்", 13.0824, 80.276},
	{"MS", "Chennai Egmore", "சென்னை எழும்பூர்", 13.0777, 80.2613},
	{"CDM", "Chidambaram", "சிதம்பரம்", 11.3921, 79.703},
	{"CBE", "Coimbatore Junction", "கோயம்புத்தூர் சந்திப்பு", 10.9976, 76.9663},
	{"CUPJ", "Cuddalore Port Junction", "கடலூர் துறைமுகம் சந்திப்பு", 11.716, 79.7671},
	{"DPJ", "Dharmapuri", "தருமபுரி", 12.1259, 78.1542},
	{"DG", "Dindigul Junction", "திண்டுக்கல் சந்திப்பு", 10.3528, 77.9834},
	{"ED", "Erode Junction", "ஈரோடு சந்திப்பு", 11.3286, 77.7258},
	{"HSRA", "Hosur", "ஓசூர்", 12.7183, 77.8229},
	{"JTJ", "Jolarpettai Junction", "ஜோலார்பேட்டை சந்திப்பு", 12.564, 78.5784},
	{"CJ", "Kanchipuram", "காஞ்சிபுரம்", 12.8483, 79.7051},
	{"CAPE", "Kanniyakumari", "கன்னியாகுமரி", 8.088, 77.5467},
	{"KKDI", "Karaikkudi Junction", "காரைக்குடி சந்திப்பு", 10.0697, 78.794},
	{"KRR", "Karur Junction", "கரூர் சந்திப்பு", 10.9658, 78.085},
	{"KPD", "Katpadi Junction", "காட்பாடி சந்திப்பு", 12.9722, 79.137},
	{"KQN", "Kodaikanal Road", "கொடைக்கானல் சாலை", 10.1787, 77.9103},
	{"MKK", "Kodambakkam", "கோடம்பாக்கம்", 13.0517, 80.2307},
	{"CVP", "Kovilpatti", "கோவில்பட்டி", 9.1826, 77.8731},
	{"KMU", "Kumbakonam", "கும்பகோணம்", 10.9542, 79.3901},
	{"KZT", "Kuzhithurai", "குழித்துறை", 8.3013, 77.2187},
	{"MDU", "Madurai Junction", "மதுரை சந்திப்பு", 9.9199, 78.1103},
	{"MNM", "Manamadurai Junction", "மானாமதுரை சந்திப்பு", 9.683, 78.4538},
	{"MV", "Mayiladuthurai Junction", "மயிலாடுதுறை சந்திப்பு", 11.0955, 79.6288},
	{"MLMR", "Melmaruvathur", "மேல்மருவத்தூர்", 12.4287, 79.8329},
	{"MTP", "Mettupalayam", "மேட்டுப்பாளையம்", 11.2991, 76.9355},
	{"NGT", "Nagapattinam Junction", "நாகப்பட்டினம் சந்திப்பு", 10.7598, 79.8456},
	{"NCJ", "Nagercoil Junction", "நாகர்கோவில் சந்திப்பு", 8.1745, 77.4439},
	{"NCR", "Nagore", "நாகூர்", 10.819, 79.846},
	{"NMKL", "Namakkal", "நாமக்கல்", 11.226, 78.1791},
	{"PLNI", "Palani", "பழனி", 10.4586, 77.5203},
	{"POY", "Pollachi Junction", "பொள்ளாச்சி சந்திப்பு", 10.6532, 77.0009},
	{"PDKT", "Pudukkottai", "புதுக்கோட்டை", 10.3722, 78.802},
	{"RJPM", "Rajapalayam", "இராஜபாளையம்", 9.4522, 77.5608},
	{"RMD", "Ramanathapuram", "இராமநாதபுரம்", 9.3589, 78.8375},
	{"RMM", "Rameswaram", "இராமேசுவரம்", 9.282, 79.309},
	{"SA", "Salem Junction", "சேலம் சந்திப்பு", 11.6708, 78.1135},
	{"SY", "Sirkazhi", "சீர்காழி", 11.243, 79.7284},
	{"SVGA", "Sivaganga", "சிவகங்கை", 9.8552, 78.5006},
	{"SRGM", "Srirangam", "ஸ்ரீரங்கம்", 10.8577, 78.696},
	{"SVPR", "Srivilliputhur", "ஸ்ரீவில்லிபுத்தூர்", 9.4978, 77.6451},
	{"TBM", "Tambaram", "தாம்பரம்", 12.9258, 80.1179},
	{"TSI", "Tenkasi Junction", "தென்காசி சந்திப்பு", 8.9645, 77.3062},
	{"TJ", "Thanjavur Junction", "தஞ்சாவூர் சந்திப்பு", 10.7782, 79.1397},
	{"TENI", "Theni", "தேனி", 10.0143, 77.473},
	{"MTMY", "Thirumayilai (MRTS)", "திருமயிலை (பறக்கும் இரயில்)", 13.0354, 80.2675},
	{"MTCN", "Thiruvallikeni (MRTS)", "திருவல்லிக்கேணி (பறக்கும் இரயில்)", 13.0559, 80.2806},
	{"TN", "Thoothukudi", "தூத்துக்குடி", 8.806, 78.1553},
	{"TMV", "Tindivanam", "திண்டிவனம்", 12.2292, 79.6515},
	{"TCN", "Tiruchendur", "திருச்செந்தூர்", 8.5025, 78.1173},
	{"TPJ", "Tiruchirappalli Junction", "திருச்சிராப்பள்ளி சந்திப்பு", 10.7943, 78.6853},
	{"TEN", "Tirunelveli Junction", "திருநெல்வேலி சந்திப்பு", 8.7312, 77.7083},
	{"TPT", "Tirupattur", "திருப்பத்தூர்", 12.4984, 78.5618},
	{"TUP", "Tiruppur", "திருப்பூர்", 11.1082, 77.3399},
	{"TRT", "Tiruttani", "திருத்தணி", 13.1793, 79.6122},
	{"TRL", "Tiruvallur", "திருவள்ளூர்", 13.1162, 79.9122},
	{"TNM", "Tiruvannamalai", "திருவண்ணாமலை", 12.2385, 79.0779},
	{"TVR", "Tiruvarur Junction", "திருவாரூர் சந்திப்பு", 10.765, 79.6337},
	{"UAM", "Udhagamandalam (Ooty)", "உதகமண்டலம் (ஊட்டி)", 11.4052, 76.6964},
	{"VDL", "Vaitheeswaran Koil", "வைத்தீசுவரன் கோயில்", 11.1958, 79.7039},
	{"VLNK", "Velankanni", "வேளாங்கண்ணி", 10.6869, 79.8462},
	{"VM", "Villupuram Junction", "விழுப்புரம் சந்திப்பு", 11.9417, 79.4991},
	{"VPT", "Virudhunagar Junction", "விருதுநகர் சந்திப்பு", 9.5945, 77.9574},
	{"VRI", "Vriddhachalam Junction", "விருத்தாசலம் சந்திப்பு", 11.5333, 79.3165},
	{"WJR", "Walajah Road Junction", "வாலாஜா சாலை சந்திப்பு", 12.9709, 79.3602},
}

// airports with scheduled passenger flights in or next to Tamil Nadu.
var airports = []Stop{
	{"MAA", "Chennai Airport", "சென்னை விமான நிலையம்", 12.9932, 80.1676},
	{"CJB", "Coimbatore Airport", "கோயம்புத்தூர் விமான நிலையம்", 11.0324, 77.0449},
	{"IXM", "Madurai Airport", "மதுரை விமான நிலையம்", 9.8359, 78.0903},
	{"TRZ", "Tiruchirappalli Airport", "திருச்சிராப்பள்ளி விமான நிலையம்", 10.7645, 78.7158},
	{"TCR", "Thoothukudi Airport", "தூத்துக்குடி விமான நிலையம்", 8.7253, 78.0249},
	{"SXV", "Salem Airport", "சேலம் விமான நிலையம்", 11.7824, 78.0641},
	{"TRV", "Thiruvananthapuram Airport", "திருவனந்தபுரம் விமான நிலையம்", 8.4821, 76.9200},
	{"BLR", "Bengaluru Airport", "பெங்களூரு விமான நிலையம்", 13.1986, 77.7066},
}

// hillStation names the usual railhead where the straight line crosses hills.
var hillStation = map[string]string{
	"kodaikanal-lake":                     "KQN",
	"yercaud-lake":                        "SA",
	"yelagiri-hills":                      "JTJ",
	"mudumalai-tiger-reserve":             "UAM",
	"mukurthi-national-park":              "UAM",
	"anamalai-tiger-reserve":              "POY",
	"bannari-amman-temple":                "MTP",
	"kolli-hills":                         "NMKL",
	"kalvarayan-hills":                    "SA",
	"hogenakkal-falls":                    "DPJ",
	"suruli-falls":                        "TENI",
	"vainu-bappu-observatory":             "JTJ",
	"kalakkad-mundanthurai-tiger-reserve": "TEN",
}

// StationFor returns the main railway station to use for a place.
func StationFor(slug string, lat, lng float64) NearStop {
	if code, ok := hillStation[slug]; ok {
		for _, s := range mainStations {
			if s.Code == code {
				return NearStop{Stop: s}
			}
		}
	}
	return nearest(mainStations, lat, lng)
}

// AirportFor returns the nearest airport with scheduled flights.
func AirportFor(lat, lng float64) NearStop { return nearest(airports, lat, lng) }

func nearest(stops []Stop, lat, lng float64) NearStop {
	best := NearStop{Km: math.Inf(1)}
	for _, s := range stops {
		if km := DistanceKm(lat, lng, s.Lat, s.Lng); km < best.Km {
			best = NearStop{s, km}
		}
	}
	return best
}

// DistanceKm is the great-circle distance between two points.
func DistanceKm(lat1, lng1, lat2, lng2 float64) float64 {
	const r, rad = 6371.0, math.Pi / 180
	dLat, dLng := (lat2-lat1)*rad, (lng2-lng1)*rad
	a := math.Pow(math.Sin(dLat/2), 2) + math.Cos(lat1*rad)*math.Cos(lat2*rad)*math.Pow(math.Sin(dLng/2), 2)
	return 2 * r * math.Asin(math.Sqrt(a))
}
