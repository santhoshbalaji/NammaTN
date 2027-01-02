// Package examdata holds the rules of the big Tamil Nadu recruitment exams:
// who may write them, their stages and how to apply. The rules are those of
// the last official notice that could be read, named on every page. The
// questions are shared with the jobs (package qualdata) and the benefits finder.
package examdata

import (
	"regexp"
	"slices"

	bd "nammatn/backend/internal/benefitdata"
	"nammatn/backend/internal/qualdata"
)

// Checked is the day the rules were last compared with the notices.
const Checked = "2027-01-01"

// Age is the age rule. A limit is the age one must not have reached, by
// community; 0 is no limit below 60.
type Age struct {
	Min    int `json:"min,omitempty"`
	Others int `json:"others,omitempty"`
	BC     int `json:"bc,omitempty"` // BC, BCM, MBC and DNC
	SC     int `json:"sc,omitempty"` // SC, SC(A) and ST
	// NoLimitAbove10: BC, MBC, SC and ST who passed more than class 10 have no limit.
	NoLimitAbove10 bool `json:"noLimitAbove10,omitempty"`
	Women          int  `json:"women,omitempty"` // a higher limit for women of any community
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
	return slices.Concat([]bd.Question{shared["age"]}, qualdata.Studies(), []bd.Question{shared["gender"], shared["community"]})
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
