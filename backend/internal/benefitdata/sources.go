package benefitdata

import (
	"crypto/sha256"
	_ "embed"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"html"
	"net/url"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// Kept is an official page as it was when the rules were last compared with it.
type Kept struct {
	Read   string   `json:"read"`   // YYYY-MM-DD
	Prints []string `json:"prints"` // of its lines, or of the file
}

//go:embed sources.json
var keptPages []byte

var kept = func() map[string]Kept {
	var out map[string]Kept
	if err := json.Unmarshal(keptPages, &out); err != nil {
		panic("benefitdata: sources.json: " + err.Error())
	}
	return out
}()

// Checked is the day of the last comparison with the official pages.
var Checked = func() (day string) {
	for _, k := range kept {
		day = max(day, k.Read)
	}
	return day
}()

// checked is the day on which all pages behind a scheme had been compared.
func (s *Scheme) checked() string {
	day := Checked
	for _, l := range s.Sources {
		day = min(day, kept[l.URL].Read)
	}
	return day
}

// SourceURLs are the official pages the rules were read from, with the slugs
// of the schemes that rest on each.
func SourceURLs() map[string][]string {
	out := map[string][]string{}
	for _, s := range Schemes() {
		for _, l := range s.Sources {
			out[l.URL] = append(out[l.URL], s.Slug)
		}
	}
	return out
}

var (
	reHidden = regexp.MustCompile(`(?is)<(script|style|noscript)\b.*?</(script|style|noscript)>|<!--.*?-->`)
	reTag    = regexp.MustCompile(`(?s)<[^>]*>`)
	reLetter = regexp.MustCompile(`\pL`)
	// The day a page was last touched says nothing about its rules.
	reTouched = regexp.MustCompile(`(?i)^(last )?(updated|modified|reviewed)\b|^last (updated|modified)`)
	reYears   = regexp.MustCompile(`_(20\d\d)_(\d\d)\.pdf$`)
)

// PageLines are the different lines of text a page shows, in order. Lines
// without a letter (visitor counts, clocks) and "last updated" are left out.
func PageLines(page string) []string {
	var out []string
	seen := map[string]bool{}
	for _, l := range strings.Split(html.UnescapeString(reTag.ReplaceAllString(reHidden.ReplaceAllString(page, "\n"), "\n")), "\n") {
		l = strings.Join(strings.Fields(l), " ")
		if l != "" && !seen[l] && reLetter.MatchString(l) && !reTouched.MatchString(l) {
			seen[l] = true
			out = append(out, l)
		}
	}
	return out
}

// Print is a short fingerprint of a text or a file.
func Print(b []byte) string {
	h := sha256.Sum256(b)
	return hex.EncodeToString(h[:6])
}

// Prints are the sorted fingerprints of the lines.
func Prints(lines []string) []string {
	out := make([]string, len(lines))
	for i, l := range lines {
		out[i] = Print([]byte(l))
	}
	sort.Strings(out)
	return out
}

// Changed gives the lines that are new since the fingerprints were kept, and
// how many of the old ones are gone.
func Changed(kept, lines []string) (added []string, gone int) {
	old := map[string]bool{}
	for _, p := range kept {
		old[p] = true
	}
	for _, l := range lines {
		if p := Print([]byte(l)); old[p] {
			delete(old, p)
		} else {
			added = append(added, l)
		}
	}
	return added, len(old)
}

// NextNote is the address the next year's Policy Note would have, or "".
func NextNote(u string) string {
	m := reYears.FindStringSubmatch(u)
	if m == nil {
		return ""
	}
	y, _ := strconv.Atoi(m[1])
	return strings.TrimSuffix(u, m[0]) + fmt.Sprintf("_%d_%02d.pdf", y+1, (y+2)%100)
}

// SourceHost is the host of an address, for pacing the reads.
func SourceHost(u string) string {
	p, err := url.Parse(u)
	if err != nil {
		return ""
	}
	return p.Host
}
