package livecontacts

import (
	"html"
	"regexp"
	"strings"
)

// ---- shared text helpers (used by the admin sync handlers too) ----

var (
	htmlTagRe = regexp.MustCompile(`<[^>]+>`)
	wsRe      = regexp.MustCompile(`\s+`)
)

// CleanText strips tags, decodes entities and collapses whitespace.
func CleanText(s string) string {
	s = htmlTagRe.ReplaceAllString(s, " ")
	s = html.UnescapeString(s)
	s = strings.ReplaceAll(s, "\u00a0", " ") // &nbsp; — RE2's \s does not cover it
	s = wsRe.ReplaceAllString(s, " ")
	return strings.TrimSpace(s)
}

// CollapseSpace collapses runs of whitespace into single spaces.
func CollapseSpace(s string) string { return strings.TrimSpace(wsRe.ReplaceAllString(s, " ")) }

// FirstGroup returns the first capture group of re in s, or "".
func FirstGroup(re *regexp.Regexp, s string) string {
	if m := re.FindStringSubmatch(s); m != nil {
		return m[1]
	}
	return ""
}

// DecodeEmail turns the tn.gov.in "name[at]tn[dot]gov[dot]in" obfuscation
// into an address; returns "" when the value is not an address.
func DecodeEmail(s string) string {
	s = htmlTagRe.ReplaceAllString(s, "")
	s = html.UnescapeString(s)
	s = strings.ReplaceAll(s, "[at]", "@")
	s = strings.ReplaceAll(s, "[dot]", ".")
	s = strings.TrimSpace(s)
	if !strings.Contains(s, "@") {
		return ""
	}
	return s
}

// FirstPhone keeps just the first listed number (pages often list several).
func FirstPhone(s string) string {
	if i := strings.IndexAny(s, ",/"); i >= 0 {
		s = s[:i]
	}
	return strings.TrimSpace(s)
}

// FirstListedPhone is FirstPhone for cells that also separate numbers with
// plain spaces ("9958380462 04652-220417"), while keeping a spaced landline
// ("04151 - 221313") whole: a new number starts once the current one has ten
// digits.
func FirstListedPhone(s string) string {
	cur, digits := []string{}, 0
	for _, tok := range strings.Fields(FirstPhone(s)) {
		n := 0
		for _, r := range tok {
			if r >= '0' && r <= '9' {
				n++
			}
		}
		if digits >= 10 && n >= 3 {
			break
		}
		cur = append(cur, tok)
		digits += n
	}
	return strings.Trim(strings.Join(cur, " "), " -")
}

// CleanPhone keeps the first listed number and drops obvious placeholders
// (e.g. "9999999999"/"0000000000" used for unfilled contacts).
func CleanPhone(s string) string {
	s = FirstPhone(strings.TrimSpace(s))
	if isPlaceholderPhone(s) {
		return ""
	}
	return s
}

func isPlaceholderPhone(s string) bool {
	digits := strings.Map(func(r rune) rune {
		if r >= '0' && r <= '9' {
			return r
		}
		return -1
	}, s)
	if len(digits) < 6 {
		return false
	}
	for _, r := range digits {
		if r != rune(digits[0]) {
			return false
		}
	}
	return true
}

// CleanEmail returns s when it looks like an address, else "".
func CleanEmail(s string) string {
	s = strings.TrimSpace(s)
	if strings.EqualFold(s, "null") || !strings.Contains(s, "@") {
		return ""
	}
	return s
}

// CleanPoliceName trims whitespace and rejects placeholder values.
func CleanPoliceName(s string) string {
	s = strings.TrimSpace(s)
	low := strings.ToLower(s)
	if s == "" || low == "null" || low == "-" || low == "nil" {
		return ""
	}
	// A source sometimes repeats a whole name:
	// "Sethumanimathavan C Sethumanimathavan C".
	if f := strings.Fields(s); len(f) >= 2 && len(f)%2 == 0 {
		h := len(f) / 2
		if strings.EqualFold(strings.Join(f[:h], " "), strings.Join(f[h:], " ")) {
			return strings.Join(f[:h], " ")
		}
	}
	return s
}

// nilWordRe matches NIL as a word: "Akshay Anil Wakhare" and "Sunil" are people.
var nilWordRe = regexp.MustCompile(`(?i)\bnil\b`)

// IsVacantName reports a vacancy/placeholder incumbent for an unfilled post.
func IsVacantName(name string) bool {
	if ppVacantRe.MatchString(strings.TrimSpace(name)) || nilWordRe.MatchString(name) {
		return true // "Vaccant", "Vacatn", "NIL"
	}
	u := strings.ToUpper(name)
	for _, k := range []string{"VACANT", "NOT FILLED", "NOTFILLED", "NOMINATED", "NOT YET", "AWAITED", "NO INCUMBENT"} {
		if strings.Contains(u, k) {
			return true
		}
	}
	return false
}

// StripIPSSuffix removes a trailing "IPS" / "I.P.S" cadre tag from a name.
func StripIPSSuffix(name string) string {
	n := strings.TrimSpace(name)
	upper := strings.ToUpper(n)
	for _, tag := range []string{" IPS", " I.P.S", ", IPS", " IPS.", "(IPS)"} {
		if strings.HasSuffix(upper, tag) {
			n = strings.TrimSpace(n[:len(n)-len(tag)])
			n = strings.Trim(n, " ,")
			upper = strings.ToUpper(n)
		}
	}
	return n
}

var (
	honorificRe = regexp.MustCompile(`(?i)^\s*(?:dr|thiru|thirumathi|tmt|selvi|kumari|mr|mrs|ms|er|prof|sri|smt)\.?\s+`)
	cadreTailRe = regexp.MustCompile(`(?i)[\s,]+(?:I\.?\s?A\.?\s?S|I\.?\s?P\.?\s?S|I\.?\s?F\.?\s?S)\b.*$`)
	iasRe       = regexp.MustCompile(`(?i)\bIAS\b`)
	ipsRe       = regexp.MustCompile(`(?i)\bIPS\b`)
	ifsRe       = regexp.MustCompile(`(?i)\bIFS\b`)
)

// CleanOfficerName strips honorifics and the trailing cadre tag, then
// re-appends a normalised ", IAS" / ", IPS" / ", IFS" suffix when present.
// Returns "" for placeholder rows.
func CleanOfficerName(raw string) string {
	if raw == "" {
		return ""
	}
	dotless := strings.ToUpper(strings.ReplaceAll(raw, ".", ""))
	cadre := ""
	switch {
	case iasRe.MatchString(raw) || strings.Contains(dotless, "IAS"):
		cadre = "IAS"
	case ipsRe.MatchString(raw) || strings.Contains(dotless, "IPS"):
		cadre = "IPS"
	case ifsRe.MatchString(raw) || strings.Contains(dotless, "IFS"):
		cadre = "IFS"
	}
	name := honorificRe.ReplaceAllString(raw, "")
	name = cadreTailRe.ReplaceAllString(name, "")
	name = strings.Trim(name, " ,")
	if len(name) < 2 || name == "-" || !hasLetter(name) {
		return ""
	}
	switch strings.ToLower(name) {
	case "nil", "vacant", "not filled":
		return ""
	}
	if cadre != "" {
		return name + ", " + cadre
	}
	return name
}

func hasLetter(s string) bool {
	for _, r := range s {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') {
			return true
		}
	}
	return false
}

// ---- tn.gov.in Secretaries to Government ----

// The page renders one block per department:
//
//	<div class='mb-4 data1'><label class='data'><strong>DEPT</strong><br>
//	  <h4>NAME, IAS</h4></label><br>POSITION<br>Phone : PHONE<br>
//	  <a href='mailto:EMAIL'> EMAIL</a></label><br></div>
var (
	secBlockRe = regexp.MustCompile(`(?s)<div class='mb-4 data1'>(.*?)</div>`)
	secDeptRe  = regexp.MustCompile(`(?s)<strong>(.*?)</strong>`)
	secNameRe  = regexp.MustCompile(`(?s)<h4>(.*?)</h4>`)
	secPosRe   = regexp.MustCompile(`(?s)</h4>(.*?)<br[^>]*>\s*Phone`)
	secPhoneRe = regexp.MustCompile(`(?s)Phone\s*:\s*(.*?)<br`)
	secEmailRe = regexp.MustCompile(`(?s)mailto:([^'"]*)['"]`)
)

// Secretary is one department block of the Secretaries page.
type Secretary struct {
	Department, Name, Designation, Phone, Email string
}

// ParseSecretaries extracts every department block.
func ParseSecretaries(page string) []Secretary {
	var out []Secretary
	for _, block := range secBlockRe.FindAllStringSubmatch(page, -1) {
		b := block[1]
		dept := CleanText(FirstGroup(secDeptRe, b))
		name := CleanText(FirstGroup(secNameRe, b))
		if dept == "" || name == "" {
			continue
		}
		position := CleanText(FirstGroup(secPosRe, b))
		position = strings.TrimSpace(strings.TrimPrefix(position, "</label>"))
		out = append(out, Secretary{
			Department:  dept,
			Name:        name,
			Designation: position,
			Phone:       CleanText(FirstGroup(secPhoneRe, b)),
			Email:       DecodeEmail(FirstGroup(secEmailRe, b)),
		})
	}
	return out
}

// ---- tn.gov.in District Collectors ----

var (
	collectorRowRe = regexp.MustCompile(`(?s)district_name_value'>(.*?)</th>.*?collector_name'>(.*?)</td>\s*<td class='phone'>(.*?)</td>`)
	boldRe         = regexp.MustCompile(`(?s)<b>(.*?)</b>`)
	phoneNumRe     = regexp.MustCompile(`(?s)Phone\s*:\s*([0-9][0-9,\s-]*)`)
	mailtoLooseRe  = regexp.MustCompile(`mailto:['"]?([^'" >]+)`)
)

// Collector is one row of the District Collectors page.
type Collector struct {
	District, Name, Phone, Email string
}

// ParseCollectors extracts every district row.
func ParseCollectors(page string) []Collector {
	var out []Collector
	for _, m := range collectorRowRe.FindAllStringSubmatch(page, -1) {
		district := CleanText(m[1])
		name := CleanText(FirstGroup(boldRe, m[2]))
		if name == "" {
			name = CleanText(m[2])
		}
		if district == "" || name == "" {
			continue
		}
		out = append(out, Collector{
			District: district,
			Name:     name,
			Phone:    CleanText(FirstGroup(phoneNumRe, m[3])),
			Email:    DecodeEmail(FirstGroup(mailtoLooseRe, m[3])),
		})
	}
	return out
}

// ---- tn.gov.in Heads of Department directory ----

// HODDetailBase is the per-organisation detail page prefix.
const HODDetailBase = "https://www.tn.gov.in/detail_contact_hod.php?org_name="

var (
	hodLinkRe = regexp.MustCompile(`(?s)detail_contact_hod\.php\?org_name=([^&'"]+)&category_value=([^'"]+)'>(.*?)</a>`)
	hodRowRe  = regexp.MustCompile(`(?s)<tr class='trow1'><td class='tdata'>(.*?)</td><td class='tdata'>(.*?)</td><td class='tdata'>(.*?)</td>`)
)

// HODLink is one organisation entry of the HOD list page.
type HODLink struct {
	Organisation, URL string
}

// ParseHODLinks extracts the organisation → detail-page links.
func ParseHODLinks(page string) []HODLink {
	var out []HODLink
	for _, m := range hodLinkRe.FindAllStringSubmatch(page, -1) {
		org := CleanText(m[3])
		if org == "" {
			continue
		}
		out = append(out, HODLink{Organisation: org, URL: HODDetailBase + m[1] + "&category_value=" + m[2]})
	}
	return out
}

// HODRow is one officer row (Designation | Name | Phone) of a detail page.
type HODRow struct {
	Designation, Name, Phone string
}

// ParseHODDetail extracts officer rows, keeping the raw (uncleaned) name.
func ParseHODDetail(page string) []HODRow {
	var out []HODRow
	for _, m := range hodRowRe.FindAllStringSubmatch(page, -1) {
		out = append(out, HODRow{Designation: CleanText(m[1]), Name: CleanText(m[2]), Phone: CleanText(m[3])})
	}
	return out
}

// ---- matching ----

var (
	keyHonorificRe = regexp.MustCompile(`(?i)\b(dr|thiru|thirumathi|tmt|selvi|kumari|mr|mrs|ms|er|prof|sri|smt|shri)\b\.?`)
	keyCadreRe     = regexp.MustCompile(`(?i)\b(i\.?\s?a\.?\s?s|i\.?\s?p\.?\s?s|i\.?\s?f\.?\s?s)\b\.?`)
	nonAlnumRe     = regexp.MustCompile(`[^a-z0-9]+`)
)

// NormalizeKey lowercases and strips punctuation/whitespace.
func NormalizeKey(s string) string {
	return nonAlnumRe.ReplaceAllString(strings.ToLower(s), "")
}

// NameKey normalises a person's name for matching: honorifics and cadre tags
// are dropped, initials and word order are ignored (tokens sorted), so
// "Tmt N. Mirunalini, IAS" and "Mirunalini N" share a key.
func NameKey(name string) string {
	s := keyCadreRe.ReplaceAllString(name, " ")
	s = keyHonorificRe.ReplaceAllString(s, " ")
	s = nonAlnumRe.ReplaceAllString(strings.ToLower(s), " ")
	toks := strings.Fields(s)
	// insertion sort — names have a handful of tokens
	for i := 1; i < len(toks); i++ {
		for j := i; j > 0 && toks[j] < toks[j-1]; j-- {
			toks[j], toks[j-1] = toks[j-1], toks[j]
		}
	}
	return strings.Join(toks, "")
}

// ContactKey is the stable lookup key a client uses: normalised name +
// designation.
func ContactKey(name, designation string) string {
	return NameKey(name) + "|" + NormalizeKey(designation)
}
