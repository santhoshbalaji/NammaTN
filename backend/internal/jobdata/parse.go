package jobdata

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"html"
	"net/url"
	"regexp"
	"strings"
	"time"
)

// Notice is one recruitment, or one planned exam, as its office lists it.
type Notice struct {
	ID       string // stays the same while the office does not rename it
	Source   string
	Group    string
	Title    string // the office's own words
	TitleTa  string // exams only
	Posts    []Text // posts recognised in the notice
	Number   string // notification number, boards only
	Posted   string // YYYY-MM-DD; "" when not given
	LastDate string // last day to apply; "" when not given
	LastTime string // "18:00"
	Exam     string // YYYY-MM-DD of the (first) exam
	URL      string // the official notice
	URLTa    string // the same in Tamil
	FormURL  string // application form to print
	Contract bool   // the notice says the work is temporary or on contract
	Planned  bool   // not announced yet: Posted is the planned day
}

var (
	reRow      = regexp.MustCompile(`(?is)<tr[^>]*>(.*?)</tr>`)
	reCell     = regexp.MustCompile(`(?is)<td[^>]*>(.*?)</td>`)
	reLink     = regexp.MustCompile(`(?is)<a\s[^>]*?href\s*=\s*"([^"]*)"[^>]*>(.*?)</a>`)
	reNoise    = regexp.MustCompile(`(?is)<(script|style|svg)\b.*?</(?:script|style|svg)>`)
	reBreak    = regexp.MustCompile(`(?i)</p>|<br\s*/?>|</li>|</div>`)
	reTag      = regexp.MustCompile(`(?s)<[^>]*>`)
	reSpace    = regexp.MustCompile(`[\s\x{00A0}\x{200B}\x{FEFF}]+`)
	reDate     = regexp.MustCompile(`\b(\d{1,2})[./-](\d{1,2})[./-](20\d\d)\b`)
	reLast     = regexp.MustCompile(`(?i)last date[^0-9]{0,40}(\d{1,2}[./-]\d{1,2}[./-]20\d\d)(?:[^0-9]{0,20}(\d{1,2})[.:](\d{2})\s*([ap])\.?m)?`)
	reClock    = regexp.MustCompile(`(?i)(\d{1,2}):(\d{2})\s*([ap])m`)
	reIsForm   = regexp.MustCompile(`(?i)\bform\b|application|விண்ணப்ப`)
	reContract = regexp.MustCompile(`(?i)contract|temporary|honorarium|consolidated (?:salary|pay)`)
	reTailed   = regexp.MustCompile(`(?i)[\s–-]+(reg\.?|\d{1,2}[.-]\d{1,2}[.-]20\d\d)$`)

	// A page of the same list can also hold what comes after a recruitment.
	reNotJob = regexp.MustCompile(`(?i)selected candidates|candidates? (?:who (?:are|were|have been) )?selected|(?:select(?:ed|ion)?|provisional|merit|rank|waiting|short\s?list(?:ed)?|eligible|ineligible) (?:candidates? )?list|list of (?:eligible|ineligible|shortlisted|selected|provisional)|\bresults?\b|appointment order|pending documents|hall ticket|admit card|certificate verification|answer key|interview (?:schedule|call|date)|call letter|cancell?(?:ed|ation)|\bcorrigendum\b|\btenders?\b|quotation|objections?\b`)
	// Departmental exams are for people already in the service.
	reInService = regexp.MustCompile(`(?i)\bLDCE\b|limited departmental`)
)

// Open says whether one can still apply at now (India, "2006-01-02T15:04").
// Without a last date a notice counts as open for a month.
func (n *Notice) Open(now string) bool {
	today := now[:10]
	switch {
	case n.Planned:
		return false
	case n.LastDate == "":
		t, err := time.Parse(time.DateOnly, n.Posted)
		return err == nil && t.AddDate(0, 0, 30).Format(time.DateOnly) >= today
	case n.LastDate == today && n.LastTime != "":
		return n.LastTime > now[11:]
	}
	return n.LastDate >= today
}

// Ahead says whether an exam is still to come for a job one cannot apply for
// now: planned, or applied for earlier.
func (n *Notice) Ahead(now string) bool {
	if n.Planned {
		return n.Posted >= now[:10]
	}
	return n.Exam >= now[:10] && !n.Open(now)
}

// maxSpan: some offices enter the day a notice leaves the site as its "end
// date". Nobody recruits for longer than this, so such a date is not shown.
const maxSpan = 100 * 24 * time.Hour

var errShape = errors.New("the page does not look as expected")

func clean(s string) string {
	s = reTag.ReplaceAllString(reNoise.ReplaceAllString(s, " "), " ")
	return strings.TrimSpace(reSpace.ReplaceAllString(html.UnescapeString(s), " "))
}

func tableRows(page string) [][]string {
	var out [][]string
	for _, r := range reRow.FindAllStringSubmatch(page, -1) {
		var cells []string
		for _, c := range reCell.FindAllStringSubmatch(r[1], -1) {
			cells = append(cells, c[1])
		}
		if len(cells) > 0 {
			out = append(out, cells)
		}
	}
	return out
}

// day reads the first dd/mm/yyyy (or dd.mm.yyyy, dd-mm-yyyy) of a text.
func day(s string) string {
	if m := reDate.FindStringSubmatch(s); m != nil {
		if t, err := time.Parse("2/1/2006", m[1]+"/"+m[2]+"/"+m[3]); err == nil {
			return t.Format(time.DateOnly)
		}
	}
	return ""
}

func clock(h, m, half string) string {
	t, err := time.Parse("3:4 PM", h+":"+m+" "+strings.ToUpper(half)+"M")
	if err != nil {
		return ""
	}
	return t.Format("15:04")
}

// link makes an address absolute and refuses one that leaves the office's sites.
func (s *Source) link(raw string) string {
	base, err := url.Parse(s.URL)
	if err != nil {
		return ""
	}
	u, err := base.Parse(strings.TrimSpace(html.UnescapeString(raw)))
	if err != nil || (u.Scheme != "https" && u.Scheme != "http") {
		return ""
	}
	u.Scheme, u.RawQuery = "https", strings.ReplaceAll(u.RawQuery, " ", "%20")
	host := strings.ToLower(u.Hostname())
	for _, h := range s.hosts {
		if host == h || strings.HasSuffix(host, "."+h) {
			return u.String()
		}
	}
	return ""
}

func (s *Source) finish(n Notice, idParts ...string) Notice {
	sum := sha256.Sum256([]byte(strings.Join(append([]string{s.Key}, idParts...), "\x00")))
	n.ID, n.Source = hex.EncodeToString(sum[:6]), s.Key
	if n.URL == "" {
		n.URL = s.URL
	}
	return n
}

// Parse reads a source's page.
func (s *Source) Parse(page string) ([]Notice, error) { return s.parse(s, page) }

func parseDistrict(s *Source, page string) ([]Notice, error) {
	rows := tableRows(page)
	if len(rows) == 0 {
		if strings.Contains(page, "no notice matched this category") {
			return nil, nil
		}
		return nil, errShape
	}
	var out []Notice
	for _, c := range rows {
		if len(c) < 5 {
			continue
		}
		title, detail := clean(c[0]), clean(reBreak.ReplaceAllString(c[1], " "))
		posted, last := day(c[2]), day(c[3])
		if title == "" || (posted == "" && last == "") {
			continue
		}
		if reNotJob.MatchString(title) || reNotJob.MatchString(detail) && !strings.Contains(strings.ToLower(title), "applications") {
			continue
		}
		n := Notice{Title: strings.TrimSpace(reTailed.ReplaceAllString(title, "")), Posted: posted, LastDate: last}
		n.Posts = postsIn(title + " . " + detail)
		n.Group = groupOf(title, detail)
		if m := reLast.FindStringSubmatch(title + " " + detail); m != nil && day(m[1]) != "" {
			n.LastDate = day(m[1])
			if m[2] != "" {
				n.LastTime = clock(m[2], m[3], m[4])
			}
		}
		if a, e1 := time.Parse(time.DateOnly, n.Posted); e1 == nil {
			if b, e2 := time.Parse(time.DateOnly, n.LastDate); e2 == nil && (b.Sub(a) > maxSpan || b.Before(a)) {
				n.LastDate, n.LastTime = "", ""
			}
		}
		n.Contract = reContract.MatchString(title + " " + detail)
		for _, l := range reLink.FindAllStringSubmatch(c[4], -1) {
			u, label := s.link(l[1]), clean(l[2])
			switch {
			case u == "":
			case n.FormURL == "" && reIsForm.MatchString(label):
				n.FormURL = u
			case n.URL == "":
				n.URL = u
			}
		}
		if n.URL == "" { // only one file: it is the notice, whatever it is called
			n.URL, n.FormURL = n.FormURL, ""
		}
		out = append(out, s.finish(n, title, posted))
	}
	return out, nil
}

// parseTNPSC reads the commission's list of notifications: number, day, exam,
// first and last day to apply, last day to pay, notice (Tamil, English), exam day.
func parseTNPSC(s *Source, page string) ([]Notice, error) {
	var out []Notice
	for _, c := range tableRows(page) {
		if len(c) < 8 {
			continue
		}
		name, no := clean(c[2]), clean(c[0])
		if name == "" || day(c[1]) == "" || day(c[4]) == "" {
			continue
		}
		n := Notice{Title: name, TitleTa: examTa(name), Number: no, Group: GroupState, Posted: day(c[1]), LastDate: day(c[4]), Exam: day(clean(c[7]))}
		for _, l := range reLink.FindAllStringSubmatch(c[6], -1) {
			if strings.EqualFold(clean(l[2]), "tamil") {
				n.URLTa = s.link(l[1])
			} else if n.URL == "" {
				n.URL = s.link(l[1])
			}
		}
		out = append(out, s.finish(n, no))
	}
	if len(out) == 0 {
		return nil, errShape
	}
	return out, nil
}

// parsePlanner reads the exams the commission plans for the year.
func parsePlanner(s *Source, page string) ([]Notice, error) {
	var out []Notice
	for _, c := range tableRows(page) {
		if len(c) != 5 || day(c[2]) == "" {
			continue
		}
		name := clean(c[1])
		out = append(out, s.finish(Notice{Title: name, TitleTa: examTa(name), Group: GroupState, Posted: day(c[2]), Exam: day(c[3]), Planned: true}, name, day(c[2])[:4]))
	}
	if len(out) == 0 {
		return nil, errShape
	}
	return out, nil
}

// parseTRB reads the board's active notifications: number, posts, first and
// last day to apply, exam day.
func parseTRB(s *Source, page string) ([]Notice, error) {
	var out []Notice
	for _, c := range tableRows(page) {
		if len(c) < 7 {
			continue
		}
		name, no := strings.ReplaceAll(clean(c[2]), " ndash ", " – "), clean(c[1])
		if name == "" || day(c[4]) == "" {
			continue
		}
		n := Notice{Title: name, TitleTa: examTa(name), Number: no, Group: GroupState, Posted: day(c[3]), LastDate: day(c[4]), Exam: day(clean(c[5]))}
		if l := reLink.FindStringSubmatch(c[6]); l != nil {
			n.URL = s.link(l[1])
		}
		out = append(out, s.finish(n, no))
	}
	if len(out) == 0 {
		return nil, errShape
	}
	return out, nil
}

// parseUPSC reads the active examinations: name, notice, exam day, last date.
func parseUPSC(s *Source, page string) ([]Notice, error) {
	const form = "2 Jan 2006"
	var out []Notice
	rows := 0
	for _, c := range tableRows(page) {
		if len(c) != 4 {
			continue
		}
		rows++
		name := clean(c[0])
		if name == "" || reInService.MatchString(name) {
			continue
		}
		n := Notice{Title: name, TitleTa: examTa(name), Group: GroupUnion}
		if no := clean(c[1]); no != "—" && no != "-" {
			n.Number = no
		}
		if t, err := time.Parse(form, clean(c[2])); err == nil {
			n.Exam = t.Format(time.DateOnly)
		}
		last, at, _ := strings.Cut(clean(c[3]), ",")
		if t, err := time.Parse(form, last); err == nil {
			n.LastDate = t.Format(time.DateOnly)
			if m := reClock.FindStringSubmatch(at); m != nil {
				n.LastTime = clock(m[1], m[2], m[3])
			}
		}
		if n.LastDate == "" && n.Exam == "" {
			continue
		}
		if l := reLink.FindStringSubmatch(c[0]); l != nil {
			n.URL = s.link(l[1])
		}
		out = append(out, s.finish(n, name))
	}
	if rows == 0 {
		return nil, errShape
	}
	return out, nil
}
