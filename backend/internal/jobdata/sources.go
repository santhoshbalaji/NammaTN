// Package jobdata lists the government jobs open to people of Tamil Nadu, read
// from the recruiting offices' own pages: the recruitment notices of the 38
// district administrations, the TNPSC and the Teachers Recruitment Board. Only
// facts are kept (post, office, dates, the link of the notice); the notice
// itself stays with the office that wrote it. An office that refuses our
// reader, like the UPSC, is a link in Sites.
package jobdata

import (
	"nammatn/backend/internal/warddata"
)

// Text is a name in English and Tamil.
type Text struct {
	En string `json:"en"`
	Ta string `json:"ta"`
}

// Source is one page that is read.
type Source struct {
	Key      string
	Name     Text
	URL      string
	District string // slug of the district; "" for the boards
	parse    func(src *Source, page string) ([]Notice, error)
	// hosts a notice's link may lead to; anything else falls back to URL.
	hosts []string
}

// nicSites are the district administrations' own sites, by the district's name.
var nicSites = []struct{ district, site string }{
	{"Ariyalur", "ariyalur"}, {"Chengalpattu", "chengalpattu"}, {"Chennai", "chennai"}, {"Coimbatore", "coimbatore"},
	{"Cuddalore", "cuddalore"}, {"Dharmapuri", "dharmapuri"}, {"Dindigul", "dindigul"}, {"Erode", "erode"},
	{"Kallakurichi", "kallakurichi"}, {"Kanchipuram", "kancheepuram"}, {"Kanniyakumari", "kanniyakumari"}, {"Karur", "karur"},
	{"Krishnagiri", "krishnagiri"}, {"Madurai", "madurai"}, {"Mayiladuthurai", "mayiladuthurai"}, {"Nagapattinam", "nagapattinam"},
	{"Namakkal", "namakkal"}, {"Perambalur", "perambalur"}, {"Pudukkottai", "pudukkottai"}, {"Ramanathapuram", "ramanathapuram"},
	{"Ranipet", "ranipet"}, {"Salem", "salem"}, {"Sivaganga", "sivaganga"}, {"Tenkasi", "tenkasi"}, {"Thanjavur", "thanjavur"},
	{"The Nilgiris", "nilgiris"}, {"Theni", "theni"}, {"Thiruvallur", "tiruvallur"}, {"Thiruvarur", "tiruvarur"},
	{"Tiruchirappalli", "tiruchirappalli"}, {"Tirunelveli", "tirunelveli"}, {"Tirupathur", "tirupathur"}, {"Tiruppur", "tiruppur"},
	{"Tiruvannamalai", "tiruvannamalai"}, {"Tuticorin", "thoothukudi"}, {"Vellore", "vellore"}, {"Villupuram", "viluppuram"},
	{"Virudhunagar", "virudhunagar"},
}

const (
	keyTNPSC   = "tnpsc"
	keyPlanner = "tnpsc-planner"
	keyTRB     = "trb"
)

// Sources is every page that is read, the boards first.
var Sources = func() []*Source {
	tnpsc := Text{"Tamil Nadu Public Service Commission (TNPSC)", "தமிழ்நாடு அரசுப் பணியாளர் தேர்வாணையம் (TNPSC)"}
	out := []*Source{
		{Key: keyTNPSC, Name: tnpsc, URL: "https://apply.tnpscexams.in/notification?app_id=UElZMDAwMDAwMQ==", parse: parseTNPSC,
			hosts: []string{"tnpsc.gov.in", "tnpscexams.in", "d1cmkr5tdoeyjk.cloudfront.net"}},
		{Key: keyPlanner, Name: Text{"TNPSC yearly planner", "TNPSC ஆண்டுத் திட்டம்"}, URL: "https://www.tnpsc.gov.in/DynamicPortals/AnnualPlanner/AnnualPlanner.aspx", parse: parsePlanner},
		{Key: keyTRB, Name: Text{"Teachers Recruitment Board (TRB)", "ஆசிரியர் தேர்வு வாரியம் (TRB)"}, URL: "https://www.trb.tn.gov.in/notification.php?language=LG-1&status=Active", parse: parseTRB,
			hosts: []string{"trb.tn.gov.in"}},
	}
	for _, s := range nicSites {
		page := "recruitment"
		if s.site == "tiruvannamalai" {
			page = "recruitment-en"
		}
		out = append(out, &Source{
			Key: "district-" + s.site, District: warddata.DistrictSlug(s.district),
			Name: Text{s.district + " district administration", warddata.DistrictTa[s.district] + " மாவட்ட நிர்வாகம்"},
			URL:  "https://" + s.site + ".nic.in/notice_category/" + page + "/", parse: parseDistrict,
			hosts: []string{s.site + ".nic.in", "cdn.s3waas.gov.in", "tn.gov.in"},
		})
	}
	return out
}()

var byKey = func() map[string]*Source {
	m := map[string]*Source{}
	for _, s := range Sources {
		m[s.Key] = s
	}
	return m
}()

// SourceByKey returns a source; nil when there is none.
func SourceByKey(key string) *Source { return byKey[key] }

// Site is an official job site that is linked but not read.
type Site struct {
	Name  Text   `json:"name"`
	About Text   `json:"about"`
	URL   string `json:"url"`
}

// Sites are the other official places to look.
var Sites = []Site{
	{Text{"Police, fire and prison jobs (TNUSRB)", "காவல், தீயணைப்பு, சிறைத் துறை வேலைகள் (TNUSRB)"}, Text{"Constables, sub-inspectors, firemen and warders", "காவலர், உதவி ஆய்வாளர், தீயணைப்பாளர், சிறைக் காவலர்"}, "https://www.tnusrb.tn.gov.in"},
	{Text{"Government hospital jobs (MRB)", "அரசு மருத்துவமனை வேலைகள் (MRB)"}, Text{"Doctors, nurses, pharmacists and technicians", "மருத்துவர், செவிலியர், மருந்தாளுநர், தொழில்நுட்பர்"}, "https://www.mrb.tn.gov.in"},
	{Text{"Union Public Service Commission (UPSC)", "ஒன்றியப் பணியாளர் தேர்வாணையம் (UPSC)"}, Text{"Civil services, defence and other Union Government exams", "குடிமைப் பணிகள், பாதுகாப்புப் பணிகள், பிற ஒன்றிய அரசுத் தேர்வுகள்"}, "https://www.upsc.gov.in/active-examinations/"},
	{Text{"Staff Selection Commission (SSC)", "பணியாளர் தேர்வு ஆணையம் (SSC)"}, Text{"Union Government office and constable jobs", "ஒன்றிய அரசு அலுவலக, காவலர் பணிகள்"}, "https://ssc.gov.in"},
	{Text{"Railway jobs (RRB)", "ரயில்வே வேலைகள் (RRB)"}, Text{"Apply for railway recruitment", "ரயில்வே பணிகளுக்கு விண்ணப்பிக்க"}, "https://www.rrbapply.gov.in"},
	{Text{"Bank jobs (IBPS)", "வங்கி வேலைகள் (IBPS)"}, Text{"Clerks and officers in public banks", "பொதுத்துறை வங்கிகளில் எழுத்தர், அதிகாரி"}, "https://www.ibps.in"},
	{Text{"Employment exchange, Tamil Nadu", "தமிழ்நாடு வேலைவாய்ப்பு அலுவலகம்"}, Text{"Register or renew your employment registration", "வேலைவாய்ப்புப் பதிவு, புதுப்பித்தல்"}, "https://tnvelaivaaippu.gov.in"},
	{Text{"Private jobs, Tamil Nadu Government portal", "தனியார் வேலைகள், தமிழ்நாடு அரசு இணையதளம்"}, Text{"Private employers and job fairs", "தனியார் நிறுவனங்கள், வேலைவாய்ப்பு முகாம்கள்"}, "https://www.tnprivatejobs.tn.gov.in"},
	{Text{"National Career Service (NCS)", "தேசிய வேலைவாய்ப்புச் சேவை (NCS)"}, Text{"Jobs and career help from the Union Government", "ஒன்றிய அரசின் வேலை, தொழில் வழிகாட்டுதல்"}, "https://www.ncs.gov.in"},
}
