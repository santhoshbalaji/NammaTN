package budgetwatch

import (
	"encoding/json"
	"errors"
	"html"
	"net/url"
	"path"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"nammatn/backend/internal/budgetyear"
)

// Datasets the watcher reports on (docs/budget-rollover-plan.md §1).
const (
	DatasetDemandBooks      = "demand_books"
	DatasetSpeech           = "speech"
	DatasetCitizenBudget    = "citizen_budget"
	DatasetMTFP             = "mtfp"
	DatasetWorksBooks       = "works_books"
	DatasetPub60            = "pub60"
	DatasetPolicyNotes      = "policy_notes"
	DatasetCAGAppropriation = "cag_appropriation"
	DatasetCAGFinance       = "cag_finance"
	DatasetRBI              = "rbi_state_finances"
)

const (
	// demandCount is the number of demands in the Tamil Nadu budget (56 and 57
	// are the two debt appropriations), and demandThreshold how many must be
	// confirmed before the books are one task.
	demandCount     = 57
	demandThreshold = 50
	worksBookCount  = 3 // Publications 58, 59 and 67
)

type pageKind int

const (
	pagePublications pageKind = iota
	pageSpeech
	pageMTFP
	pageCAGAppropriation
	pageCAGFinance
	pageRBI
)

// Candidate is one document link that carries the watched year.
type Candidate struct {
	Dataset    string
	FiscalYear string
	URL        string
	Title      string
	Item       string // demand number, publication number or Policy Note code
	SourceKey  string
	// ListingOnly marks a document that cannot be downloaded by an automated
	// client: its appearance in the official listing is the only check.
	ListingOnly bool
}

// errLayout is returned when a page answers but has none of the links it
// always has: it changed, or it is an error page served with HTTP 200.
var errLayout = errors.New("no document links found on the page (the layout may have changed)")

var (
	rowRe     = regexp.MustCompile(`(?is)<tr\b[^>]*>(.*?)</tr>`)
	cellRe    = regexp.MustCompile(`(?i)<t[dh]\b[^>]*>`)
	anchorRe  = regexp.MustCompile(`(?is)<a\b([^>]*)>(.*?)</a>`)
	hrefRe    = regexp.MustCompile(`(?is)(?:^|\s)href\s*=\s*(?:"([^"]*)"|'([^']*)')`)
	titleRe   = regexp.MustCompile(`(?is)(?:^|\s)title\s*=\s*"([^"]*)"`)
	tagRe     = regexp.MustCompile(`<[^>]+>`)
	spaceRe   = regexp.MustCompile(`\s+`)
	h5Re      = regexp.MustCompile(`(?i)<h5\b[^>]*>`)
	h5EndRe   = regexp.MustCompile(`(?i)</h5>`)
	yearCell  = regexp.MustCompile(`^(19|20)\d\d\b`)
	numbered  = regexp.MustCompile(`^0*(\d{1,2})\s*\.\s*\p{L}`)
	fileNo    = regexp.MustCompile(`(?i)(?:demand[-_ ]?book|demand[-_ ]?no|publication[-_ ]?(?:no)?|pub[-_ ]?no)[-_ .]*0*(\d{1,2})(?:\D|$)`)
	anyYearRe = regexp.MustCompile(`(?:^|\D)(20\d\d)\s*[-_]\s*(?:20)?(\d\d)(?:\D|$)`)
	featured  = regexp.MustCompile(`(?s)var\s+downloadCountAjax\s*=\s*(\{.*?\})\s*;`)
	rbiTitle  = regexp.MustCompile(`(?i)state finances\s*:\s*a study of budgets of\s+(\d{4}\s*-\s*\d{2})`)
)

// yearPattern matches a fiscal year in its usual spellings: 2027-28,
// 2027-2028, 2027_28, 2027 – 2028. short also allows 27-28 (CAG headings).
func yearPattern(fy string, short bool) (*regexp.Regexp, error) {
	start, err := budgetyear.Parse(fy)
	if err != nil {
		return nil, err
	}
	first, next := strconv.Itoa(start), strconv.Itoa(start+1)
	expr := `(?:^|[^0-9])` + first + `\s*[-_]\s*(?:` + next[:2] + `)?` + next[2:] + `(?:[^0-9]|$)`
	if short {
		expr += `|(?:^|[^0-9a-z])` + first[2:] + `\s*[-_]\s*` + next[2:] + `(?:[^0-9a-z]|$)`
	}
	return regexp.Compile(expr)
}

// clean strips tags, decodes entities and turns dashes and odd spaces into
// their ASCII forms, so one year pattern covers them all.
func clean(s string) string {
	s = html.UnescapeString(html.UnescapeString(tagRe.ReplaceAllString(s, " ")))
	s = strings.NewReplacer("–", "-", "—", "-", "‑", "-", " ", " ").Replace(s)
	return strings.TrimSpace(spaceRe.ReplaceAllString(s, " "))
}

type link struct {
	url, text, title, file string
}

// pdfLinks returns the PDF links in a fragment, resolved against the page URL.
func pdfLinks(fragment string, base *url.URL) []link {
	var out []link
	for _, m := range anchorRe.FindAllStringSubmatch(fragment, -1) {
		h := hrefRe.FindStringSubmatch(m[1])
		if h == nil {
			continue
		}
		ref, err := url.Parse(strings.TrimSpace(html.UnescapeString(h[1] + h[2])))
		if err != nil {
			continue
		}
		u := base.ResolveReference(ref)
		u.Fragment = ""
		if (u.Scheme != "https" && u.Scheme != "http") || !strings.HasSuffix(strings.ToLower(u.Path), ".pdf") {
			continue
		}
		l := link{url: u.String(), text: clean(m[2]), file: path.Base(u.Path)}
		if t := titleRe.FindStringSubmatch(m[1]); t != nil {
			if v := clean(t[1]); !strings.EqualFold(v, "pdf") {
				l.title = v
			}
		}
		out = append(out, l)
	}
	return out
}

// otherYearOnly reports a file name that names fiscal years but not the wanted
// one (an older file linked from a new year's row).
func otherYearOnly(file string, want *regexp.Regexp) bool {
	lower := strings.ToLower(file)
	if want.MatchString(lower) {
		return false
	}
	for _, m := range anyYearRe.FindAllStringSubmatch(lower, -1) {
		first, _ := strconv.Atoi(m[1])
		second, _ := strconv.Atoi(m[2])
		if second == (first+1)%100 {
			return true
		}
	}
	return false
}

// featuredLinks returns the documents the Finance Department site features on
// every page. They are not anchors: the buttons are filled from a script
// variable, and the citizen budget is listed nowhere else.
func featuredLinks(page string, base *url.URL) []link {
	m := featured.FindStringSubmatch(page)
	if m == nil {
		return nil
	}
	var list struct {
		PDFs map[string]string `json:"pdfs"`
	}
	if json.Unmarshal([]byte(m[1]), &list) != nil {
		return nil
	}
	keys := make([]string, 0, len(list.PDFs))
	for k := range list.PDFs {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var out []link
	for _, k := range keys {
		ref, err := url.Parse(list.PDFs[k])
		if err != nil {
			continue
		}
		u := base.ResolveReference(ref)
		u.Fragment = ""
		if strings.HasSuffix(strings.ToLower(u.Path), ".pdf") {
			out = append(out, link{url: u.String(), file: path.Base(u.Path)})
		}
	}
	return out
}

// parseFinance reads one Finance Department listing. The publications page is
// a set of tables whose first cell is the year; neither the link text nor the
// file name carries it ("DemandBook_41-3.pdf"). So the year may come from the
// link text, the file name, or the link's own table row. It returns the PDF
// links that carry fy and how many PDF links the page has at all.
func parseFinance(page string, base *url.URL, kind pageKind, fy, sourceKey string) ([]Candidate, int, error) {
	year, err := yearPattern(fy, false)
	if err != nil {
		return nil, 0, err
	}
	var out []Candidate
	total := 0
	add := func(l link, inRow bool, rowYear bool, cells []string) {
		total++
		own := year.MatchString(strings.ToLower(l.text + " | " + l.title + " | " + l.file))
		if !own && !rowYear {
			return
		}
		if otherYearOnly(l.file, year) {
			return
		}
		number, name := 0, ""
		if inRow && kind == pagePublications {
			for _, s := range append([]string{l.text, l.title}, cells...) {
				if m := numbered.FindStringSubmatch(s); m != nil {
					number, _ = strconv.Atoi(m[1])
					name = s
					break
				}
			}
		}
		if number == 0 {
			if m := fileNo.FindStringSubmatch(l.file); m != nil {
				number, _ = strconv.Atoi(m[1])
			}
		}
		dataset, item := classifyFinance(kind, inRow, number, strings.ToLower(l.text+" "+l.title+" "+l.file))
		if dataset == "" {
			return
		}
		title := name
		for _, s := range []string{l.text, l.title, l.file} {
			if title == "" {
				title = s
			}
		}
		out = append(out, Candidate{Dataset: dataset, FiscalYear: fy, URL: l.url, Title: title, Item: item, SourceKey: sourceKey})
	}
	for _, row := range rowRe.FindAllStringSubmatch(page, -1) {
		var cells []string
		for _, c := range cellRe.Split(row[1], -1) {
			if v := clean(c); v != "" {
				cells = append(cells, v)
			}
		}
		rowYear := len(cells) > 0 && yearCell.MatchString(cells[0]) && year.MatchString(cells[0])
		for _, l := range pdfLinks(row[1], base) {
			add(l, true, rowYear, cells)
		}
	}
	// Links outside tables (menus): only their own text or file name counts.
	for _, l := range pdfLinks(rowRe.ReplaceAllString(page, " "), base) {
		add(l, false, false, nil)
	}
	if total == 0 {
		return nil, 0, errLayout
	}
	for _, l := range featuredLinks(page, base) {
		add(l, false, false, nil)
	}
	return out, total, nil
}

// classifyFinance names the dataset of a Finance Department document, or ""
// for a publication the budget pages do not ingest.
func classifyFinance(kind pageKind, inRow bool, number int, text string) (dataset, item string) {
	switch {
	case number >= 1 && number <= demandCount:
		return DatasetDemandBooks, strconv.Itoa(number)
	case number == 58 || number == 59 || number == 67:
		return DatasetWorksBooks, strconv.Itoa(number)
	case number == 60:
		return DatasetPub60, "60"
	case number != 0:
		return "", ""
	case (kind == pageMTFP && inRow) || strings.Contains(text, "mtfp") || strings.Contains(text, "medium term fiscal"):
		return DatasetMTFP, ""
	case strings.Contains(text, "citizen") && strings.Contains(text, "budget"):
		return DatasetCitizenBudget, ""
	}
	for _, skip := range []string{"pre-budget", "pre_budget", "appendi", "highlight", "union budget"} {
		if strings.Contains(text, skip) {
			return "", ""
		}
	}
	if (kind == pageSpeech && inRow) || strings.Contains(text, "speech") {
		return DatasetSpeech, ""
	}
	return "", ""
}

// parseCAG reads CAG's Tamil Nadu state-accounts listing for one report type:
// an <h5> heading naming the year, then the PDF links.
func parseCAG(page string, base *url.URL, kind pageKind, fy, sourceKey string) ([]Candidate, int, error) {
	year, err := yearPattern(fy, true)
	if err != nil {
		return nil, 0, err
	}
	dataset := DatasetCAGAppropriation
	if kind == pageCAGFinance {
		dataset = DatasetCAGFinance
	}
	var out []Candidate
	total := 0
	seen := map[string]bool{}
	for i, block := range h5Re.Split(page, -1) {
		if i == 0 {
			continue
		}
		heading := ""
		if end := h5EndRe.FindStringIndex(block); end != nil {
			heading = clean(block[:end[0]])
		}
		for _, l := range pdfLinks(block, base) {
			// The page footer links other PDFs; reports live under this folder.
			if !strings.Contains(l.url, "/state_accounts_report/") || seen[l.url] {
				continue
			}
			seen[l.url] = true
			total++
			if !year.MatchString(strings.ToLower(heading)) && !year.MatchString(strings.ToLower(l.file)) {
				continue
			}
			title := heading
			if title == "" {
				title = l.file
			}
			out = append(out, Candidate{Dataset: dataset, FiscalYear: fy, URL: l.url, Title: title, SourceKey: sourceKey})
		}
	}
	if total == 0 {
		return nil, 0, errLayout
	}
	return out, total, nil
}

// parseRBI reads the index of RBI's "State Finances: A Study of Budgets",
// which shows the latest edition. Its PDF host answers automated clients with
// a bot challenge (and the ingestion script reads the HTML statements), so the
// listing itself is the evidence.
func parseRBI(page string, base *url.URL, fy, sourceKey string) ([]Candidate, int, error) {
	var out []Candidate
	total := 0
	for _, row := range rowRe.FindAllStringSubmatch(page, -1) {
		m := rbiTitle.FindStringSubmatch(clean(row[1]))
		if m == nil {
			continue
		}
		total++
		if strings.ReplaceAll(m[1], " ", "") != fy || len(out) > 0 {
			continue
		}
		u := base.String()
		if links := pdfLinks(row[1], base); len(links) > 0 {
			u = links[0].url
		}
		out = append(out, Candidate{Dataset: DatasetRBI, FiscalYear: fy, URL: u, Title: clean(m[0]), SourceKey: sourceKey, ListingOnly: true})
	}
	if total == 0 {
		return nil, 0, errLayout
	}
	return out, total, nil
}
