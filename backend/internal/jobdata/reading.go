package jobdata

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"nammatn/backend/internal/benefitdata"
	"nammatn/backend/internal/examdata"
	"nammatn/backend/internal/qualdata"
)

// A notice says who can apply, but only on its pages: many are scans, or are
// set in old Tamil fonts that no program can read. So each open notice is read
// once by a reviewer, who writes down what it says as a Reading. Every rule
// names codes of package qualdata, so the browser can compare it with the
// answers of the person looking.

// What a reading found.
const (
	ReadPosts      = "posts"      // the posts and who can apply
	ReadNotJob     = "not-job"    // no recruitment: a result, a tender
	ReadUnreadable = "unreadable" // the document cannot be read, or does not say
)

// Reading is what a notice says.
type Reading struct {
	Kind     string `json:"kind"`
	Document string `json:"document"` // the file or page that was read
	// The last day printed in the notice; it wins over the office's web page,
	// which often shows the day the notice leaves the site.
	LastDate string   `json:"lastDate,omitempty"`
	LastTime string   `json:"lastTime,omitempty"`
	Apply    []string `json:"apply,omitempty"` // of ApplyWays
	Posts    []Post   `json:"posts,omitempty"`
	Note     *Text    `json:"note,omitempty"` // for everyone who applies
}

// ApplyWays are the ways to hand in an application.
var ApplyWays = []string{"online", "email", "post", "in-person", "interview"}

// Post is one post of a notice.
type Post struct {
	Name      Text    `json:"name"`
	Vacancies int     `json:"vacancies,omitempty"` // 0: not given
	Pay       *Pay    `json:"pay,omitempty"`
	Age       *Age    `json:"age,omitempty"` // nil: the notice gives no limit
	Gender    string  `json:"gender,omitempty"`
	Routes    []Route `json:"routes"`         // any one is enough
	Also      []Text  `json:"also,omitempty"` // what the finder does not ask about
}

// Pay in rupees; Max is 0 for a fixed amount.
type Pay struct {
	Min int    `json:"min"`
	Max int    `json:"max,omitempty"`
	Per string `json:"per"` // month, day, case
}

// Age is the age rule of a post: limits one must not have reached.
type Age struct {
	Min    int  `json:"min,omitempty"`
	Others int  `json:"others,omitempty"` // 0: no limit
	BC     *int `json:"bc,omitempty"`     // BC and MBC; nil: as Others, 0: no limit
	SC     *int `json:"sc,omitempty"`     // SC and ST; nil: as Others, 0: no limit
	// Relaxed: the notice allows more for some communities without a number.
	Relaxed bool `json:"relaxed,omitempty"`
	Women   int  `json:"women,omitempty"` // a higher limit for women of any community
	// Some: above the limit some others are still taken, up to this age: those
	// who retired from an office, those with a higher degree. Also says who.
	Some int `json:"some,omitempty"`
}

// Route is one way to qualify; all its parts are needed.
type Route struct {
	Level    string   `json:"level,omitempty"`    // least level passed; "below8": no school pass is asked
	Most     string   `json:"most,omitempty"`     // highest level allowed; "" when there is no such limit
	UG       []string `json:"ug,omitempty"`       // first degree in any of these
	PG       []string `json:"pg,omitempty"`       // postgraduate degree in any of these
	PhD      []string `json:"phd,omitempty"`      // doctorate in any of these
	Training []string `json:"training,omitempty"` // any of these courses
	// With: courses needed besides, all of them: typing in both languages, a
	// teacher eligibility test after the B.Ed.
	With []string `json:"with,omitempty"`
	// Speciality of a doctor: any of these, by a degree or diploma as the route says.
	Speciality []string `json:"speciality,omitempty"`
	// Similar: the notice also takes an equal or related subject or course.
	Similar bool `json:"similar,omitempty"`
	Years   int  `json:"years,omitempty"` // of experience
	// Open: the route also needs something that the finder does not ask, such
	// as a rare certificate or present service, so it can only say "check".
	Open bool `json:"check,omitempty"`
	Text Text `json:"text"` // the rule in words, years and marks too
}

// Key changes when an office changes what a notice says or links, so that it is read again.
func (n *Notice) Key() string {
	h := sha256.Sum256([]byte(strings.Join([]string{n.Title, n.URL, n.URLTa, n.LastDate, n.LastTime}, "\x00")))
	return hex.EncodeToString(h[:8])
}

var (
	reTamil = regexp.MustCompile(`\p{Tamil}`)
	// A reading never repeats a phone number or an address: the notice has them.
	reContact  = regexp.MustCompile(`\d{10}|\d{3,5}[- ]\d{6,8}|@|https?:`)
	reHHMM     = regexp.MustCompile(`^([01]\d|2[0-3]):[0-5]\d$`)
	reOnlyCode = regexp.MustCompile(`^[A-Za-z0-9 .,()/&+-]+$`)
)

// CheckText refuses words that are missing in one language, too long, or hold a
// phone number or an address.
func CheckText(what string, x Text, most int) error {
	en, ta := strings.TrimSpace(x.En), strings.TrimSpace(x.Ta)
	switch {
	case en == "" || ta == "":
		return fmt.Errorf("%s: needs English and Tamil", what)
	case en != x.En || ta != x.Ta || strings.Contains(en+ta, "  "):
		return fmt.Errorf("%s: stray spaces", what)
	case reTamil.MatchString(en):
		return fmt.Errorf("%s: Tamil in the English text", what)
	case !reTamil.MatchString(ta) && (ta != en || !reOnlyCode.MatchString(en) || len(en) > 20):
		return fmt.Errorf("%s: no Tamil in the Tamil text", what)
	case len([]rune(en)) > most || len([]rune(ta)) > most*2:
		return fmt.Errorf("%s: longer than %d letters", what, most)
	case reContact.MatchString(en) || reContact.MatchString(ta):
		return fmt.Errorf("%s: no phone number, email or web address", what)
	}
	return nil
}

func checkCodes(what string, codes []string, known func(string) bool) error {
	for i, c := range codes {
		if !known(c) {
			return fmt.Errorf("%s: %q is not in the list", what, c)
		}
		if slices.Contains(codes[:i], c) {
			return fmt.Errorf("%s: %q twice", what, c)
		}
	}
	return nil
}

func (a *Age) check() error {
	for _, n := range []*int{&a.Min, &a.Others, a.BC, a.SC, &a.Women, &a.Some} {
		if n != nil && *n != 0 && (*n < 14 || *n > 75) {
			return fmt.Errorf("age %d", *n)
		}
	}
	for _, n := range []*int{&a.Others, a.BC, a.SC} {
		if n != nil && *n != 0 && *n <= a.Min {
			return fmt.Errorf("age %d is not above %d", *n, a.Min)
		}
	}
	if a.Women != 0 && a.Women <= a.Others || a.Some != 0 && a.Some <= a.Others || a.Others == 0 && a.Women+a.Some != 0 {
		return fmt.Errorf("age: a limit for some that is not higher")
	}
	if a.Min == 0 && a.Others == 0 {
		return fmt.Errorf("age: no limit in it; leave it out")
	}
	return nil
}

func (r *Route) check() error {
	if r.Level != "" && !slices.Contains(qualdata.Levels, r.Level) {
		return fmt.Errorf("level %q is not in the list", r.Level)
	}
	if r.Most != "" && slices.Index(qualdata.Levels, r.Most) < max(1, slices.Index(qualdata.Levels, r.Level)) {
		return fmt.Errorf("most %q is not in the list, or below the level", r.Most)
	}
	if err := checkCodes("ug", r.UG, func(c string) bool { s := qualdata.SubjectByCode(c); return s != nil && s.UG }); err != nil {
		return err
	}
	if err := checkCodes("pg", r.PG, func(c string) bool { s := qualdata.SubjectByCode(c); return s != nil && s.PG }); err != nil {
		return err
	}
	if err := checkCodes("phd", r.PhD, func(c string) bool { s := qualdata.SubjectByCode(c); return s != nil && s.PG }); err != nil {
		return err
	}
	if err := checkCodes("training", r.Training, func(c string) bool { return qualdata.CourseByCode(c) != nil }); err != nil {
		return err
	}
	if err := checkCodes("with", append(slices.Clone(r.Training), r.With...), func(c string) bool { return qualdata.CourseByCode(c) != nil }); err != nil {
		return err
	}
	if err := checkCodes("speciality", r.Speciality, func(c string) bool { return qualdata.SpecialityByCode(c) != nil }); err != nil {
		return err
	}
	switch {
	case len(r.Speciality) > 0 && !slices.Contains(r.UG, "mbbs"):
		return fmt.Errorf("speciality: needs the degree mbbs")
	case len(r.UG) > 0 && !slices.Contains([]string{"degree", "pg", "phd"}, r.Level):
		return fmt.Errorf("ug: needs the level degree")
	case len(r.PG) > 0 && r.Level != "pg" && r.Level != "phd":
		return fmt.Errorf("pg: needs the level pg")
	case len(r.PhD) > 0 && r.Level != "phd":
		return fmt.Errorf("phd: needs the level phd")
	case r.Level == "" && len(r.Training) == 0 && len(r.With) == 0 && r.Years == 0:
		return fmt.Errorf("a route that asks for nothing")
	case r.Years < 0 || r.Years > 30:
		return fmt.Errorf("years %d", r.Years)
	}
	return CheckText("text", r.Text, 320)
}

// Check refuses a post that is incomplete or cannot be right.
func (p *Post) Check() error {
	if err := CheckText("name", p.Name, 120); err != nil {
		return err
	}
	if p.Vacancies < 0 || p.Vacancies > 20000 {
		return fmt.Errorf("vacancies %d", p.Vacancies)
	}
	if y := p.Pay; y != nil {
		if y.Min < 50 || y.Min > 500000 || y.Max != 0 && (y.Max <= y.Min || y.Max > 500000) || !slices.Contains([]string{"month", "day", "case"}, y.Per) {
			return fmt.Errorf("pay %+v", *y)
		}
	}
	if p.Age != nil {
		if err := p.Age.check(); err != nil {
			return err
		}
	}
	if !slices.Contains([]string{"", "woman", "man"}, p.Gender) {
		return fmt.Errorf("gender %q", p.Gender)
	}
	if len(p.Routes) == 0 && len(p.Also) == 0 {
		return fmt.Errorf("no rule and no word about it")
	}
	if len(p.Routes) > 12 || len(p.Also) > 8 {
		return fmt.Errorf("too many rules")
	}
	for i := range p.Routes {
		if err := p.Routes[i].check(); err != nil {
			return fmt.Errorf("route %d: %w", i+1, err)
		}
	}
	for _, x := range p.Also {
		if err := CheckText("also", x, 320); err != nil {
			return err
		}
	}
	return nil
}

// Check refuses a reading that is incomplete or cannot be right. n is the
// notice it is about.
func (r *Reading) Check(n *Notice) error {
	if !slices.Contains([]string{ReadPosts, ReadNotJob, ReadUnreadable}, r.Kind) {
		return fmt.Errorf("kind %q", r.Kind)
	}
	if (r.Kind == ReadPosts) != (len(r.Posts) > 0) || len(r.Posts) > 120 {
		return fmt.Errorf("%d posts in a reading of kind %s", len(r.Posts), r.Kind)
	}
	s := SourceByKey(n.Source)
	if s == nil || r.Document != s.URL && s.link(r.Document) != r.Document {
		return fmt.Errorf("document: not a page of the office that recruits")
	}
	if r.LastDate != "" {
		last, err := time.Parse(time.DateOnly, r.LastDate)
		if err != nil {
			return fmt.Errorf("lastDate %q", r.LastDate)
		}
		if posted, err := time.Parse(time.DateOnly, n.Posted); err == nil && (last.Before(posted) || last.Sub(posted) > maxSpan) {
			return fmt.Errorf("lastDate %s does not fit a notice of %s", r.LastDate, n.Posted)
		}
	}
	if r.LastTime != "" && (r.LastDate == "" || !reHHMM.MatchString(r.LastTime)) {
		return fmt.Errorf("lastTime %q", r.LastTime)
	}
	if err := checkCodes("apply", r.Apply, func(c string) bool { return slices.Contains(ApplyWays, c) }); err != nil {
		return err
	}
	if r.Note != nil {
		if err := CheckText("note", *r.Note, 320); err != nil {
			return err
		}
	}
	for i := range r.Posts {
		if err := r.Posts[i].Check(); err != nil {
			return fmt.Errorf("post %d (%s): %w", i+1, r.Posts[i].Name.En, err)
		}
	}
	return nil
}

// anyAge: "no limit" in a notice of the State is an age below 60.
const anyAge = 59

// Rule is the age rule in the shape, and the words, of the exams.
func (a *Age) Rule() *examdata.Age {
	if a == nil {
		return nil
	}
	or := func(n *int) int {
		if n == nil {
			return a.Others
		}
		return *n
	}
	out := &examdata.Age{Min: a.Min, Others: a.Others, BC: or(a.BC), SC: or(a.SC), Women: a.Women, SomeOthers: a.Some, SomeOwn: a.Some}
	if a.Relaxed {
		out.SomeOwn = anyAge
	}
	var en, ta []string
	// Notices mostly say "not above 42"; the limit is the first age that is too old.
	span := func(low, limit int) (string, string) {
		lo, hi := strconv.Itoa(low), strconv.Itoa(limit-1)
		switch {
		case limit == 0 && low == 0:
			return "no upper limit", "உச்ச வரம்பு இல்லை"
		case limit == 0:
			return lo + " or above", lo + " அல்லது அதற்கு மேல்"
		case low == 0:
			return "up to " + hi, hi + " வரை"
		}
		return lo + " to " + hi, lo + " முதல் " + hi + " வரை"
	}
	e, x := span(a.Min, a.Others)
	en, ta = append(en, "Age "+e), append(ta, "வயது "+x)
	add := func(whoEn, whoTa string, n int) {
		e, x := span(0, n)
		en, ta = append(en, whoEn+": "+e), append(ta, whoTa+": "+x)
	}
	switch {
	case out.BC == out.SC && out.BC != a.Others:
		add("BC, MBC, SC and ST", "BC, MBC, SC, ST", out.BC)
	case out.BC != out.SC:
		if out.BC != a.Others {
			add("BC and MBC", "BC, MBC", out.BC)
		}
		if out.SC != a.Others {
			add("SC and ST", "SC, ST", out.SC)
		}
	}
	if a.Women != 0 {
		add("Women", "பெண்கள்", a.Women)
	}
	if a.Some != 0 {
		add("In some cases", "சிலருக்கு", a.Some)
	}
	if a.Relaxed {
		en, ta = append(en, "Some communities get a higher limit: see the notice"), append(ta, "சில பிரிவினருக்கு வரம்பு கூடுதல்: அறிவிப்பைப் பார்க்கவும்")
	}
	out.Text = benefitdata.Text{En: strings.Join(en, ". "), Ta: strings.Join(ta, ". ")}
	return out
}

// Named are the posts in both languages, each once.
func (r *Reading) Named() []Text {
	var out []Text
	for _, p := range r.Posts {
		if !slices.Contains(out, p.Name) {
			out = append(out, p.Name)
		}
	}
	return out
}
