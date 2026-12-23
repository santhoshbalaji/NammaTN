package jobdata

import (
	"regexp"
	"sort"
	"strings"
)

// Groups of work, in the order they are offered.
const (
	GroupState     = "state"     // TNPSC, TRB
	GroupUnion     = "union"     // UPSC
	GroupHealth    = "health"    // hospitals and the District Health Societies
	GroupWelfare   = "welfare"   // child protection, social welfare
	GroupPanchayat = "panchayat" // rural development
	GroupForest    = "forest"
	GroupLaw       = "law"
	GroupOther     = "other"
)

// Group names a group of work.
type Group struct {
	Key  string `json:"key"`
	Name Text   `json:"name"`
}

// Groups lists them in order.
var Groups = []Group{
	{GroupState, Text{"State exams", "மாநிலத் தேர்வுகள்"}},
	{GroupHealth, Text{"Health", "சுகாதாரம்"}},
	{GroupWelfare, Text{"Children and social welfare", "குழந்தைகள், சமூக நலன்"}},
	{GroupPanchayat, Text{"Panchayats and rural", "ஊராட்சி, ஊரக வளர்ச்சி"}},
	{GroupForest, Text{"Forest", "வனத் துறை"}},
	{GroupLaw, Text{"Law", "சட்டம்"}},
	{GroupOther, Text{"Other district jobs", "பிற மாவட்ட வேலைகள்"}},
	{GroupUnion, Text{"Union Government exams", "ஒன்றிய அரசுத் தேர்வுகள்"}},
}

var groupRules = []struct {
	key string
	re  *regexp.Regexp
}{
	{GroupPanchayat, regexp.MustCompile(`(?i)panchayat|rural development|\bDRDA\b`)},
	{GroupForest, regexp.MustCompile(`(?i)\bforest|nature conservation|naturalist|biodiversity`)},
	{GroupLaw, regexp.MustCompile(`(?i)advocate|public prosecutor|legal services|\bcourts?\b.*(typist|assistant|steno)`)},
	{GroupWelfare, regexp.MustCompile(`(?i)child|juvenile|social welfare|one stop|empowerment of women|women empowerment|\bDCPU\b|\bDCPO\b|support person|protection officer`)},
	{GroupHealth, regexp.MustCompile(`(?i)health|medical|hospital|\bNHM\b|\bDHS\b|\bPHC\b|nurse|ayush|siddha|lab(oratory)? technician|trauma|\bTB\b|\bICTC\b|blood bank|pharmac`)},
}

// groupOf sorts a district notice; the title decides before the description.
func groupOf(title, detail string) string {
	for _, text := range []string{title, detail} {
		for _, r := range groupRules {
			if r.re.MatchString(text) {
				return r.key
			}
		}
	}
	return GroupOther
}

// post is a post that is recognised in a notice, to show it in both languages.
type post struct {
	re   *regexp.Regexp
	name Text
}

// p matches words loosely: any run of spaces, dots, dashes or slashes between them.
func p(pattern, en, ta string) post {
	return post{regexp.MustCompile(`(?i)\b(?:` + strings.ReplaceAll(pattern, " ", `[\s.,/&–-]*`) + `)(?:e?s)?\b`), Text{en, ta}}
}

// posts: the longer, more exact names first; a part of the text is used once.
var posts = []post{
	p(`village panchayat secretary|panchayat secretary`, "Village Panchayat Secretary", "ஊராட்சிச் செயலாளர்"),
	p(`eminent senior advocate`, "Eminent Senior Advocate (SC/ST special court)", "மூத்த வழக்கறிஞர் (SC/ST சிறப்பு நீதிமன்றம்)"),
	p(`(?:nature conservation practitioner|intern|naturalist)`, "Intern / Naturalist (nature conservation)", "இயற்கைப் பாதுகாப்புப் பயிற்சியாளர்"),
	p(`assistant cum data entry operator`, "Assistant cum Data Entry Operator", "உதவியாளர் மற்றும் தரவு உள்ளீட்டாளர்"),
	p(`data entry operator`, "Data Entry Operator", "தரவு உள்ளீட்டாளர்"),
	p(`block account assistant`, "Block Account Assistant", "வட்டாரக் கணக்கு உதவியாளர்"),
	p(`account assistant`, "Account Assistant", "கணக்கு உதவியாளர்"),
	p(`accountant`, "Accountant", "கணக்காளர்"),
	p(`case worker`, "Case Worker", "வழக்குப் பணியாளர்"),
	p(`support person`, "Support Person (for children)", "ஆதரவாளர் (குழந்தைகளுக்கு)"),
	p(`out reach worker`, "Outreach Worker", "களப் பணியாளர்"),
	p(`social worker member`, "Social Worker Member, Juvenile Justice Board", "சமூகப் பணியாளர் உறுப்பினர், இளைஞர் நீதிக் குழுமம்"),
	p(`social worker`, "Social Worker", "சமூகப் பணியாளர்"),
	p(`counsell?or`, "Counsellor", "ஆற்றுப்படுத்துநர்"),
	p(`post of protection officer`, "Protection Officer", "பாதுகாப்பு அலுவலர்"),
	p(`district mission co ordinator`, "District Mission Coordinator", "மாவட்டத் திட்ட ஒருங்கிணைப்பாளர்"),
	p(`programme co ordinator|program co ordinator`, "Programme Coordinator", "திட்ட ஒருங்கிணைப்பாளர்"),
	p(`multi tasking staff`, "Multi Tasking Staff", "பல்நோக்குப் பணியாளர்"),
	p(`immunization computer assistant`, "Immunization Computer Assistant", "தடுப்பூசிக் கணினி உதவியாளர்"),
	p(`senior treatment supervisor`, "Senior Treatment Supervisor", "முதுநிலை சிகிச்சை மேற்பார்வையாளர்"),
	p(`occupational therapist`, "Occupational Therapist", "தொழில்முறை சிகிச்சையாளர்"),
	p(`physiotherapist`, "Physiotherapist", "இயன்முறை சிகிச்சையாளர்"),
	p(`nursing therapist`, "Nursing Therapist", "செவிலியர் சிகிச்சையாளர்"),
	p(`siddha medical officer|siddha doctor`, "Siddha Doctor", "சித்த மருத்துவர்"),
	p(`ayush medical officer`, "AYUSH Medical Officer", "ஆயுஷ் மருத்துவ அலுவலர்"),
	p(`yoga naturopathy (?:doctor|consultant)`, "Yoga and Naturopathy Doctor", "யோகா, இயற்கை மருத்துவர்"),
	p(`ayush consultant`, "AYUSH Consultant", "ஆயுஷ் ஆலோசகர்"),
	p(`medical officer`, "Medical Officer", "மருத்துவ அலுவலர்"),
	p(`staff nurse`, "Staff Nurse", "செவிலியர்"),
	p(`health inspector`, "Health Inspector", "சுகாதார ஆய்வாளர்"),
	p(`hostel health worker`, "Hostel Health Worker", "விடுதி சுகாதாரப் பணியாளர்"),
	p(`mid level health provider`, "Mid-level Health Provider", "இடைநிலை சுகாதாரப் பணியாளர்"),
	p(`multi ?purpose (?:hospital |health )?worker|MPW`, "Multipurpose Worker", "பல்நோக்குப் பணியாளர்"),
	p(`hospital worker`, "Hospital Worker", "மருத்துவமனைப் பணியாளர்"),
	p(`trauma registr?y assistant|taruma registary assistant`, "Trauma Registry Assistant", "விபத்துப் பதிவு உதவியாளர்"),
	p(`echo technician`, "Echo Technician", "எக்கோ தொழில்நுட்பர்"),
	p(`lab(?:oratory)? technician`, "Lab Technician", "ஆய்வக நுட்பநர்"),
	p(`lab cum store assistant`, "Lab cum Store Assistant", "ஆய்வக, கிடங்கு உதவியாளர்"),
	p(`radiographer`, "Radiographer", "கதிரியக்கப் பதிவாளர்"),
	p(`pharmacist`, "Pharmacist", "மருந்தாளுநர்"),
	p(`dispenser`, "Dispenser", "மருந்து வழங்குநர்"),
	p(`therapeutic assistant`, "Therapeutic Assistant", "சிகிச்சை உதவியாளர்"),
	p(`ambulance driver`, "Ambulance Driver", "அவசர ஊர்தி ஓட்டுநர்"),
	p(`jeep driver`, "Jeep Driver", "ஜீப் ஓட்டுநர்"),
	p(`driver`, "Driver", "ஓட்டுநர்"),
	p(`IT staff`, "IT Staff", "தகவல் தொழில்நுட்பப் பணியாளர்"),
	p(`security(?: guard)?`, "Security Guard", "பாதுகாவலர்"),
	p(`contract instructor|craft instructor|ITI instructor`, "ITI Instructor", "ITI பயிற்றுநர்"),
	p(`record clerk`, "Record Clerk", "பதிவறை எழுத்தர்"),
	p(`office assistant`, "Office Assistant", "அலுவலக உதவியாளர்"),
	p(`village assistant`, "Village Assistant", "கிராம உதவியாளர்"),
	p(`night watchm[ae]n`, "Night Watchman", "இரவுக் காவலர்"),
	p(`sanitary worker`, "Sanitary Worker", "தூய்மைப் பணியாளர்"),
	p(`sweeper`, "Sweeper", "துப்புரவாளர்"),
	p(`cook assistant|assistant cook`, "Cook Assistant", "சமையல் உதவியாளர்"),
	p(`noon meal organi[sz]er`, "Noon Meal Organiser", "சத்துணவு அமைப்பாளர்"),
	p(`anganwadi (?:worker|helper)`, "Anganwadi Worker / Helper", "அங்கன்வாடிப் பணியாளர் / உதவியாளர்"),
	p(`steno typist|stenographer`, "Steno-typist", "சுருக்கெழுத்துத் தட்டச்சர்"),
	p(`community organi[sz]er`, "Community Organiser", "சமுதாய அமைப்பாளர்"),
}

// postsIn finds the posts a notice names, in the order it names them.
func postsIn(text string) []Text {
	type hit struct {
		at   int
		name Text
	}
	var hits []hit
	seen := map[string]bool{}
	rest := []byte(text)
	for _, x := range posts {
		for _, m := range x.re.FindAllIndex(rest, -1) {
			if !seen[x.name.En] {
				seen[x.name.En] = true
				hits = append(hits, hit{m[0], x.name})
			}
			for i := m[0]; i < m[1]; i++ {
				rest[i] = '#' // used: "Staff Nurse" inside a longer name is not another post
			}
		}
	}
	sort.SliceStable(hits, func(i, j int) bool { return hits[i].at < hits[j].at })
	out := make([]Text, len(hits))
	for i, h := range hits {
		out[i] = h.name
	}
	return out
}

// exams are the boards' exams and their Tamil names; the board's own wording
// where it publishes one.
var exams = []struct {
	re *regexp.Regexp
	ta string
}{
	{regexp.MustCompile(`(?i)group[\s-]*I services`), "ஒருங்கிணைந்த குடிமைப் பணிகள் தேர்வு – I (தொகுதி I பணிகள்)"},
	{regexp.MustCompile(`(?i)group[\s-]*IA service`), "ஒருங்கிணைந்த குடிமைப் பணிகள் தேர்வு – IA (தொகுதி IA பணிகள்)"},
	{regexp.MustCompile(`(?i)group[\s-]*II and IIA`), "ஒருங்கிணைந்த குடிமைப் பணிகள் தேர்வு – II (தொகுதி II, IIA பணிகள்)"},
	{regexp.MustCompile(`(?i)group[\s-]*IV services`), "ஒருங்கிணைந்த குடிமைப் பணிகள் தேர்வு – IV (தொகுதி IV பணிகள்)"},
	{regexp.MustCompile(`(?i)group[\s-]*VA services`), "ஒருங்கிணைந்த குடிமைப் பணிகள் தேர்வு – தொகுதி VA பணிகள்"},
	{regexp.MustCompile(`(?i)technical services.*non\s*[-–]?\s*interview`), "ஒருங்கிணைந்த தொழில்நுட்பப் பணிகள் தேர்வு (நேர்முகத் தேர்வு அல்லாத பணிகள்)"},
	{regexp.MustCompile(`(?i)technical services.*interview`), "ஒருங்கிணைந்த தொழில்நுட்பப் பணிகள் தேர்வு (நேர்முகத் தேர்வுப் பணிகள்)"},
	{regexp.MustCompile(`(?i)technical services.*(diploma|ITI)`), "ஒருங்கிணைந்த தொழில்நுட்பப் பணிகள் தேர்வு (பட்டயம் / ITI நிலை)"},
	{regexp.MustCompile(`(?i)assistant public prosecutor`), "அரசு உதவி வழக்கு நடத்துநர், நிலை-II"},
	{regexp.MustCompile(`(?i)eligibility test for working teachers`), "பணியில் உள்ள ஆசிரியர்களுக்கான தமிழ்நாடு ஆசிரியர் தகுதித் தேர்வு (TET)"},
	{regexp.MustCompile(`(?i)teacher eligibility test`), "தமிழ்நாடு ஆசிரியர் தகுதித் தேர்வு (TET)"},
	{regexp.MustCompile(`(?i)defence services`), "ஒருங்கிணைந்த பாதுகாப்புப் பணிகள் தேர்வு"},
	{regexp.MustCompile(`(?i)national defence academy`), "தேசியப் பாதுகாப்பு அகாடமி, கடற்படை அகாடமி தேர்வு"},
	{regexp.MustCompile(`(?i)engineering services`), "பொறியியல் பணிகள் தேர்வு"},
	{regexp.MustCompile(`(?i)geo-?\s?scientist`), "ஒருங்கிணைந்த புவி அறிவியலாளர் தேர்வு"},
	{regexp.MustCompile(`(?i)indian forest service`), "இந்திய வனப் பணித் தேர்வு"},
	{regexp.MustCompile(`(?i)^civil services`), "குடிமைப் பணிகள் தேர்வு (IAS, IPS)"},
	{regexp.MustCompile(`(?i)medical services`), "ஒருங்கிணைந்த மருத்துவப் பணிகள் தேர்வு"},
	{regexp.MustCompile(`(?i)central armed police`), "மத்திய ஆயுதக் காவல் படைகள் (உதவி கமாண்டன்ட்) தேர்வு"},
}

var stage = []struct {
	re *regexp.Regexp
	ta string
}{
	{regexp.MustCompile(`(?i)\(preliminary\)`), "முதல்நிலை"},
	{regexp.MustCompile(`(?i)\(main\)`), "முதன்மை"},
}

// examTa is the Tamil name of an exam; "" when it is not known.
func examTa(name string) string {
	for _, e := range exams {
		if e.re.MatchString(name) {
			ta := e.ta
			for _, s := range stage {
				if s.re.MatchString(name) {
					ta += ", " + s.ta
				}
			}
			return ta
		}
	}
	return ""
}
