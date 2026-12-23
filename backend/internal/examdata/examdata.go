// Package examdata holds the rules of the big Tamil Nadu recruitment exams:
// who may write them, their stages and how to apply. The rules are those of
// the last official notice that could be read, named on every page. The
// questions share the shape, and three of the keys, of the benefits finder.
package examdata

import (
	"regexp"

	bd "nammatn/backend/internal/benefitdata"
)

// Checked is the day the rules were last compared with the notices.
const Checked = "2026-12-23"

// Age is the age rule. A limit is the age one must not have reached, by
// community; 0 is no limit below 60.
type Age struct {
	Min    int `json:"min,omitempty"`
	Others int `json:"others,omitempty"`
	BC     int `json:"bc,omitempty"` // BC, BCM, MBC and DNC
	SC     int `json:"sc,omitempty"` // SC, SC(A) and ST
	// NoLimitAbove10: BC, MBC, SC and ST who passed more than class 10 have no limit.
	NoLimitAbove10 bool `json:"noLimitAbove10,omitempty"`
	// Above the limit some posts are still open, up to these ages: for others,
	// and for BC, MBC, SC and ST.
	SomeOthers int     `json:"someOthers,omitempty"`
	SomeOwn    int     `json:"someOwn,omitempty"`
	Text       bd.Text `json:"text"`
}

// Exam is one recruitment exam.
type Exam struct {
	Slug   string    `json:"slug"`
	Kind   string    `json:"kind"`
	Name   bd.Text   `json:"name"`
	Posts  bd.Text   `json:"posts"`
	Age    Age       `json:"age"`
	Needs  []bd.Need `json:"needs"`
	Also   []bd.Text `json:"also,omitempty"`
	Stages []bd.Text `json:"stages"`
	// Unclear says why the rules may not hold any more.
	Unclear   *bd.Text `json:"unclear,omitempty"`
	Apply     bd.Link  `json:"apply"`
	Notice    bd.Link  `json:"notice"`
	NoticeDay string   `json:"noticeDay,omitempty"` // "" for a standing page

	match *regexp.Regexp // its notices on the jobs page
}

// Matches tells whether a notice on the jobs page is this exam's.
func (e *Exam) Matches(title string) bool { return e.match != nil && e.match.MatchString(title) }

// Kinds are the groups of exams, in the order shown.
func Kinds() []bd.Kind {
	return []bd.Kind{
		{Key: "state", Name: t("Government offices", "அரசு அலுவலகங்கள்")},
		{Key: "police", Name: t("Police, fire and prisons", "காவல், தீயணைப்பு, சிறைத் துறை")},
		{Key: "teaching", Name: t("Teaching", "ஆசிரியர்")},
		{Key: "health", Name: t("Hospitals", "மருத்துவமனைகள்")},
	}
}

// Questions are asked in this order. Age, gender and community are the
// benefits finder's own, so an answer given there counts here.
func Questions() []bd.Question {
	shared := map[string]bd.Question{}
	for _, q := range bd.Questions() {
		shared[q.Key] = q
	}
	return []bd.Question{
		shared["age"],
		{Key: "passed", Type: "one", Label: t("What is the highest you have passed?", "நீங்கள் தேர்ச்சி பெற்ற உயர்ந்த படிப்பு எது?"), Options: []bd.Option{
			o("below10", "Below class 10", "10-ஆம் வகுப்புக்குக் கீழ்"),
			o("10", "Class 10 (SSLC)", "10-ஆம் வகுப்பு (SSLC)"),
			o("12", "Class 12 (HSC)", "12-ஆம் வகுப்பு (HSC)"),
			o("iti", "ITI", "ITI"),
			o("diploma", "Diploma", "டிப்ளோமா"),
			o("degree", "A degree", "இளநிலைப் பட்டம்"),
			o("pg", "A postgraduate degree", "முதுநிலைப் பட்டம்"),
		}},
		{Key: "training", Type: "many", Label: t("Do you have any of these?", "இவற்றில் எது உங்களிடம் உள்ளது?"), Help: ptr(t("Choose all that apply.", "பொருந்துபவை அனைத்தையும் தேர்ந்தெடுக்கவும்.")), Options: []bd.Option{
			o("deled", "Diploma in Elementary Education (D.El.Ed., D.T.Ed.)", "தொடக்கக் கல்வி டிப்ளோமா (D.El.Ed., D.T.Ed.)"),
			o("bed", "B.Ed.", "B.Ed."),
			o("tet1", "Passed TNTET Paper I", "TNTET தாள் I தேர்ச்சி"),
			o("tet2", "Passed TNTET Paper II", "TNTET தாள் II தேர்ச்சி"),
			o("nurse", "Nursing diploma or degree", "செவிலியர் டிப்ளோமா அல்லது பட்டம்"),
			o("anm", "Health worker (female) or ANM course", "சுகாதாரப் பணியாளர் (பெண்) அல்லது ANM பயிற்சி"),
			o("pharmacy", "Pharmacy diploma or degree", "மருந்தியல் டிப்ளோமா அல்லது பட்டம்"),
			o("none", "None of these", "எதுவும் இல்லை"),
		}},
		shared["gender"],
		shared["community"],
	}
}

// BySlug returns the exam of an address, or nil.
func BySlug(slug string) *Exam {
	for i := range exams {
		if exams[i].Slug == slug {
			return &exams[i]
		}
	}
	return nil
}

// Exams are all exams, in the order shown.
func Exams() []Exam { return exams }

func t(en, ta string) bd.Text                         { return bd.Text{En: en, Ta: ta} }
func ptr(x bd.Text) *bd.Text                          { return &x }
func o(value, en, ta string) bd.Option                { return bd.Option{Value: value, Label: t(en, ta)} }
func link(en, ta, url string) bd.Link                 { return bd.Link{Label: t(en, ta), URL: url} }
func need(q string, x bd.Text, any ...string) bd.Need { return bd.Need{Q: q, Any: any, Text: x} }
