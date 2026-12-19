// Package cagappropriation reads the Comptroller and Auditor General's (CAG)
// Appropriation Accounts for Tamil Nadu: the audited, grant-by-grant record of
// how much the Legislature authorised (original + supplementary grants) and
// how much was actually spent, with the saving or excess and the amount
// surrendered before the year closed.
//
// The input is the text of the official PDF as printed by
// `pdftotext -layout` (pages separated by form feeds). Two parts are read:
//
//   - the "Summary of Appropriation Accounts" (grant × voted/charged, with
//     provision and actual for revenue, capital and loan), and
//   - each grant's opening table (original, supplementary, total, actual,
//     saving/excess and amount surrendered, per section).
//
// Parse cross-checks every grant's opening table against the summary row and
// the sum of the summary rows against CAG's printed Grand Total; any mismatch
// is an error, so a layout change can never produce a silently wrong
// snapshot. All amounts are ₹ thousand, as printed.
//
// Older editions (2009-10 to 2021-22) differ in small ways the parser
// absorbs: grant numbers printed "1 State", "1 . State" or "12 - Co-op",
// "Grand Total:", debt appropriations numbered 53/54 or 56/57, all-voted
// grants headed "(All Voted)" with no Voted line, surrender lines wrapped or
// printed without their label, headings that lose their brackets, and — in
// 2018-19 to 2020-21 — a broken font whose glyphs come out 29 code points
// low (see decodeShifted). Where the printed page itself is defective (a
// missing heading, an overprinted figure) the snapshot command applies
// image-checked page corrections (ApplyCorrections) before parsing. The
// scanned editions (2012-13 to 2015-16, 2022-23 and 2023-24) are read by
// OCR first (scripts/cag-appropriation-ocr).
package cagappropriation

import (
	"errors"
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// Sections and kinds, in CAG's order.
const (
	SectionRevenue = "revenue"
	SectionCapital = "capital"
	SectionLoan    = "loan"

	KindVoted   = "voted"
	KindCharged = "charged"

	KeyDebtCharges   = "debt-charges"
	KeyDebtRepayment = "public-debt-repayment"
)

var sections = []string{SectionRevenue, SectionCapital, SectionLoan}

// Line is one grant × section × voted/charged entry (₹ thousand).
type Line struct {
	Section       string `json:"section"`
	Kind          string `json:"kind"`
	Original      int64  `json:"original"`
	Supplementary int64  `json:"supplementary"`
	Provision     int64  `json:"provision"`
	Actual        int64  `json:"actual"`
	// Saving is Provision − Actual: positive = unspent, negative = excess.
	Saving int64 `json:"saving"`
	// Surrendered is the amount given back before the year closed (nil when
	// CAG prints no surrender line).
	Surrendered *int64 `json:"surrendered"`
}

// Grant is one grant (numbered 1–55) or one all-charged appropriation (debt
// charges, public debt repayment — unnumbered in the accounts).
type Grant struct {
	Key    string `json:"key"`
	Number int    `json:"number,omitempty"`
	Name   string `json:"name"`
	// Page is the PDF page (1-based) where the grant's own account opens.
	Page  int    `json:"page"`
	Lines []Line `json:"lines"`
}

// Totals is CAG's printed Grand Total row (₹ thousand).
type Totals struct {
	Provision map[string]int64 `json:"provision"`
	Actual    map[string]int64 `json:"actual"`
}

// Accounts is one year's parsed Appropriation Accounts.
type Accounts struct {
	Grants     []Grant `json:"grants"`
	GrandTotal Totals  `json:"grandTotal"`
	// SummaryPage is the PDF page where the summary starts.
	SummaryPage int `json:"summaryPage"`
	// NetBasisGrants are the grants CAG says it prints net of recoveries
	// ("under certain suspense heads (Grant Nos. 21, 39 and 40) net budget
	// provision was made"), read from the edition's own introduction.
	NetBasisGrants []string `json:"netBasisGrants"`
}

// summaryRow is one Voted or Charged row of the summary: provision and actual
// for revenue, capital and loan.
type summaryRow struct {
	key       string
	kind      string
	provision [3]int64
	actual    [3]int64
}

var (
	amountTok    = `(?:(?:\(-\))?[\d,]+|\.\.)` // "(-)5,88": a net recovery prints negative
	sixAmounts   = `\s+(` + amountTok + `)\s+(` + amountTok + `)\s+(` + amountTok + `)\s+(` + amountTok + `)\s+(` + amountTok + `)\s+(` + amountTok + `)\s*$`
	summaryRowRe = regexp.MustCompile(`^(.*?)\b(Voted|Charged)` + sixAmounts)
	grantNumRe   = regexp.MustCompile(`^\s*(\d{1,2})(?:\s*[.,-][.,-]?\s*|\s+)[A-Za-z(]`)
	grandTotalRe = regexp.MustCompile(`^\s*Grand Total:?` + sixAmounts)
	headingRe    = regexp.MustCompile(`^\s*Grant No\.\s*(\d{1,2})\s+-\s+(.+?)\s*$`)
	// A broken-font page drops the brackets: "Debt Charges All Charged".
	debtHeadingRe    = regexp.MustCompile(`^\s*(Debt Charges|Public Debt - Repayment)\s+\(?All Charged\)?\s*$`)
	sectionRe        = regexp.MustCompile(`^\s*(REVENUE|CAPITAL|LOANS)(?:\s*$|\s{2,}|[A-Z][a-z])`)
	kindRe           = regexp.MustCompile(`^\s*(Voted|Charged)(?:\s*\)?\s*$)`)
	originalRe       = regexp.MustCompile(`^\s*Original\s+(` + amountTok + `)((?:\s+\S+)*)\s*$`)
	suppRe           = regexp.MustCompile(`^\s*Supplementary\s+(` + amountTok + `)((?:\s+\S+)*)\s*$`)
	surrenderRe      = regexp.MustCompile(`^\s*Amount surrendered during the year.*?\s(Nil|[\d,]+)\s*$`)
	surrenderMarchRe = regexp.MustCompile(`^\s*\(\s*March\s*\d{4}\s*\)\s+(Nil|[\d,]+)\s*$`)
	surrenderHeadRe  = regexp.MustCompile(`^\s*Amount surrendered during the year`)
	surrenderWrapRe  = regexp.MustCompile(`^\s*\(?\s*\d{4}\s*\)?\s+(Nil|[\d,]+)\s*$`)
	notesRe          = regexp.MustCompile(`^\s*(Notes?\b|Notes and Comments)`)
	contdRe          = regexp.MustCompile(`(?i)-\s*(contd|concld)\.?\s*$`)
)

// amount parses a printed amount ("1,02,87", "..", "(-)17,24,09", "Nil").
func amount(s string) (int64, error) {
	s = strings.TrimSpace(s)
	neg := false
	switch {
	case s == ".." || s == "Nil" || s == "":
		return 0, nil
	case strings.HasPrefix(s, "(-)"):
		neg, s = true, s[3:]
	case strings.HasPrefix(s, "(+)"):
		s = s[3:]
	case strings.HasPrefix(s, "+"):
		s = s[1:]
	}
	v, err := strconv.ParseInt(strings.ReplaceAll(s, ",", ""), 10, 64)
	if err != nil {
		return 0, fmt.Errorf("amount %q: %w", s, err)
	}
	if neg {
		v = -v
	}
	return v, nil
}

func six(m []string) (prov, act [3]int64, err error) {
	for i := 0; i < 6; i++ {
		v, e := amount(m[i])
		if e != nil {
			return prov, act, e
		}
		if i < 3 {
			prov[i] = v
		} else {
			act[i-3] = v
		}
	}
	return prov, act, nil
}

// unshift undoes a broken-font text layer some editions print for headings,
// where every glyph is 29 code points below the letter ("&KDUJHG" for
// "Charged", "5(9(18(" for "REVENUE"). Only keyword matching uses it —
// amounts are never read from shifted text.
func unshift(s string) string {
	b := []rune(s)
	for i, r := range b {
		if r >= '!' && r <= ']' && r+29 <= 'z' {
			b[i] = r + 29
		}
	}
	return string(b)
}

// shifted reports whether a line came out of the broken font: its spaces,
// digits and punctuation land on control characters (space → 0x03).
func shifted(l string) bool {
	for _, r := range l {
		if r < 0x20 && r != '\t' && r != '\f' {
			return true
		}
	}
	return false
}

// decodeShifted restores the broken-font runs of a line. A line can mix
// fonts ("Charged" and ".." printed normally beside shifted amounts), so
// only runs between real (0x20) spaces that contain a control character are
// decoded — a shifted amount is made entirely of control characters, and a
// normal run never contains one. The parser's cross-checks against the
// summary and the Grand Total reject anything this gets wrong.
func decodeShifted(l string) string {
	b := []rune(l)
	for start := 0; start < len(b); {
		if b[start] == ' ' {
			start++
			continue
		}
		end, ctrl := start, false
		for end < len(b) && b[end] != ' ' {
			if b[end] < 0x20 && b[end] != '\t' && b[end] != '\f' {
				ctrl = true
			}
			end++
		}
		if ctrl && numericMix(b[start:end]) {
			// An amount printed half in each font ("5,0" + shifted "3"):
			// only the control characters are shifted.
			// A stray glyph that decodes to anything but part of a
			// number becomes a space.
			for i := start; i < end; i++ {
				if b[i] < 0x20 {
					shift(b[i : i+1])
					if r := b[i]; !(r >= '0' && r <= '9') && !strings.ContainsRune(",.()+-", r) {
						b[i] = ' '
					}
				}
			}
		} else if ctrl || shiftedWord(b[start:end]) {
			// Shifted text never holds a lower-case letter, so a letter
			// sequence with one ("Repayment" right before a shifted
			// space) is normal text and is kept.
			for i := start; i < end; {
				j := i
				for j < end && isLetter(b[j]) {
					j++
				}
				if j > i {
					if !hasLower(b[i:j]) {
						shift(b[i:j])
					}
					i = j
					continue
				}
				shift(b[i : i+1])
				i++
			}
		}
		start = end
	}
	return string(b)
}

// numericMix reports a run whose printable characters are all digits,
// commas, full stops or the (-)/(+) sign (the rest being control characters).
func numericMix(w []rune) bool {
	for _, r := range w {
		if r >= 0x20 && !(r >= '0' && r <= '9') && !strings.ContainsRune(",.()+-", r) {
			return false
		}
	}
	return true
}

func isLetter(r rune) bool { return (r >= 'A' && r <= 'Z') || (r >= 'a' && r <= 'z') }

func hasLower(w []rune) bool {
	for _, r := range w {
		if r >= 'a' && r <= 'z' {
			return true
		}
	}
	return false
}

func shift(w []rune) {
	for i, r := range w {
		if r != '\f' && r >= 0x01 && r <= ']' {
			w[i] = r + 29
		}
	}
}

// shiftedWord reports a broken-font capitalised word with no control
// character in it ("2ULJLQDO" = "Original"): a shifted capital ('$'–'=')
// followed only by shifted lower-case letters ('D'–']'). Normal tokens on
// the same line ("2018-19", "REVENUE", "Voted") never have that shape.
func shiftedWord(w []rune) bool {
	if len(w) < 2 || w[0] < '$' || w[0] > '=' {
		return false
	}
	for _, r := range w[1:] {
		if r < 'D' || r > ']' {
			return false
		}
	}
	return true
}

// keyword matches re against the line as printed or, failing that, unshifted.
func keyword(re *regexp.Regexp, l string) []string {
	if m := re.FindStringSubmatch(l); m != nil {
		return m
	}
	return re.FindStringSubmatch(unshift(l))
}

var (
	netBasisRe = regexp.MustCompile(`(?i)suspense heads\s*\(?\s*Grant\s+Nos\.?\s*([\d,\sand]+?)\s*\)?\s*net budget provision`)
	digitsRe   = regexp.MustCompile(`\d+`)
)

// netBasisGrants reads the introduction's list of grants printed net of
// recoveries (empty when an edition has no such sentence).
func netBasisGrants(lines []string) []string {
	m := netBasisRe.FindStringSubmatch(strings.Join(strings.Fields(strings.Join(lines, " ")), " "))
	if m == nil {
		return []string{}
	}
	return digitsRe.FindAllString(m[1], -1)
}

// pageOf returns the 1-based page of line index i given form-feed positions.
func pageIndex(lines []string) []int {
	pages := make([]int, len(lines))
	p := 1
	for i, l := range lines {
		p += strings.Count(l, "\f")
		pages[i] = p
	}
	return pages
}

// Parse reads one year's accounts from the pdftotext -layout text.
func Parse(text string) (*Accounts, error) {
	lines := strings.Split(text, "\n")
	for i, l := range lines {
		if shifted(l) {
			lines[i] = decodeShifted(l)
		}
	}
	pages := pageIndex(lines)

	rows, total, summaryStart, summaryEnd, err := parseSummary(lines)
	if err != nil {
		return nil, err
	}
	acc := &Accounts{SummaryPage: pages[summaryStart], GrandTotal: total, NetBasisGrants: netBasisGrants(lines)}

	// The summary must add up to CAG's Grand Total.
	var sumP, sumA [3]int64
	for _, r := range rows {
		for i := 0; i < 3; i++ {
			sumP[i] += r.provision[i]
			sumA[i] += r.actual[i]
		}
	}
	for i, s := range sections {
		if sumP[i] != total.Provision[s] || sumA[i] != total.Actual[s] {
			return nil, fmt.Errorf("summary rows do not add up to the Grand Total for %s: provision %d vs %d, actual %d vs %d",
				s, sumP[i], total.Provision[s], sumA[i], total.Actual[s])
		}
	}

	openings, err := parseOpenings(lines[summaryEnd:], pages[summaryEnd:])
	if err != nil {
		return nil, err
	}

	// Group the summary rows by grant, in the summary's order.
	order := []string{}
	byKey := map[string][]summaryRow{}
	for _, r := range rows {
		if _, ok := byKey[r.key]; !ok {
			order = append(order, r.key)
		}
		byKey[r.key] = append(byKey[r.key], r)
	}
	for _, key := range order {
		op, ok := openings[key]
		if !ok {
			return nil, fmt.Errorf("grant %s: opening table not found", key)
		}
		g := Grant{Key: key, Name: op.name, Page: op.page}
		if n, err := strconv.Atoi(key); err == nil {
			g.Number = n
		}
		for _, r := range byKey[key] {
			for i, s := range sections {
				if r.provision[i] == 0 && r.actual[i] == 0 {
					if l, has := op.line(s + "/" + r.kind); has {
						// A block printed with zero provision still has to match.
						if l.Provision != 0 || l.Actual != 0 {
							return nil, fmt.Errorf("grant %s %s %s: summary is blank but the grant account prints %d / %d", key, s, r.kind, l.Provision, l.Actual)
						}
					}
					continue
				}
				l, has := op.line(s + "/" + r.kind)
				if !has {
					return nil, fmt.Errorf("grant %s %s %s: in the summary (%d / %d) but not in the grant account", key, s, r.kind, r.provision[i], r.actual[i])
				}
				if l.Provision != r.provision[i] || l.Actual != r.actual[i] {
					return nil, fmt.Errorf("grant %s %s %s: grant account %d / %d does not match summary %d / %d",
						key, s, r.kind, l.Provision, l.Actual, r.provision[i], r.actual[i])
				}
				if l.Original+l.Supplementary != l.Provision {
					return nil, fmt.Errorf("grant %s %s %s: original %d + supplementary %d ≠ total %d", key, s, r.kind, l.Original, l.Supplementary, l.Provision)
				}
				l.Saving = l.Provision - l.Actual
				if l.printedSaving != nil && -*l.printedSaving != l.Saving {
					return nil, fmt.Errorf("grant %s %s %s: printed saving/excess %d ≠ total − actual %d", key, s, r.kind, *l.printedSaving, l.Saving)
				}
				g.Lines = append(g.Lines, l.Line)
			}
		}
		sort.SliceStable(g.Lines, func(i, j int) bool {
			return lineOrder(g.Lines[i]) < lineOrder(g.Lines[j])
		})
		acc.Grants = append(acc.Grants, g)
	}
	if len(acc.Grants) == 0 {
		return nil, errors.New("no grants found")
	}
	return acc, nil
}

func lineOrder(l Line) int {
	o := 0
	switch l.Section {
	case SectionCapital:
		o = 2
	case SectionLoan:
		o = 4
	}
	if l.Kind == KindCharged {
		o++
	}
	return o
}

func parseSummary(lines []string) (rows []summaryRow, total Totals, start, end int, err error) {
	start = -1
	for i, l := range lines {
		if strings.Contains(l, "SUMMARY OF") {
			start = i
			break
		}
	}
	if start < 0 {
		return nil, total, 0, 0, errors.New("summary of appropriation accounts not found")
	}
	key := ""
	for i := start; i < len(lines); i++ {
		l := strings.ReplaceAll(lines[i], "\f", "")
		if m := grandTotalRe.FindStringSubmatch(l); m != nil {
			p, a, e := six(m[1:7])
			if e != nil {
				return nil, total, 0, 0, e
			}
			total = Totals{Provision: map[string]int64{}, Actual: map[string]int64{}}
			for j, s := range sections {
				total.Provision[s] = p[j]
				total.Actual[s] = a[j]
			}
			return rows, total, start, i + 1, nil
		}
		trimmed := strings.TrimSpace(l)
		if strings.HasPrefix(trimmed, "Total Voted") || strings.HasPrefix(trimmed, "Total Charged") {
			continue
		}
		if m := grantNumRe.FindStringSubmatch(l); m != nil {
			key = m[1]
		}
		// Older editions number them "56. Debt Charges", "57. Public Debt".
		name := strings.TrimLeft(trimmed, "0123456789.- ")
		switch {
		case strings.HasPrefix(name, "Debt Charges"):
			key = KeyDebtCharges
		case strings.HasPrefix(name, "Public Debt"):
			key = KeyDebtRepayment
		}
		m := summaryRowRe.FindStringSubmatch(l)
		if m == nil {
			continue
		}
		if key == "" {
			return nil, total, 0, 0, fmt.Errorf("summary line %d: amounts before any grant", i+1)
		}
		p, a, e := six(m[3:9])
		if e != nil {
			return nil, total, 0, 0, fmt.Errorf("summary line %d: %w", i+1, e)
		}
		rows = append(rows, summaryRow{key: key, kind: strings.ToLower(m[2]), provision: p, actual: a})
	}
	return nil, total, 0, 0, errors.New("summary Grand Total row not found")
}

type openLine struct {
	Line
	printedSaving *int64
}

type opening struct {
	name  string
	page  int
	lines map[string][]*openLine
}

// line sums the blocks of one section × kind.
func (o opening) line(key string) (openLine, bool) {
	blocks := o.lines[key]
	if len(blocks) == 0 {
		return openLine{}, false
	}
	sum := openLine{Line: Line{Section: blocks[0].Section, Kind: blocks[0].Kind}}
	for _, b := range blocks {
		sum.Original += b.Original
		sum.Supplementary += b.Supplementary
		sum.Provision += b.Provision
		sum.Actual += b.Actual
		if b.Surrendered != nil {
			v := *b.Surrendered
			if sum.Surrendered != nil {
				v += *sum.Surrendered
			}
			sum.Surrendered = &v
		}
		if b.printedSaving != nil {
			v := *b.printedSaving
			if sum.printedSaving != nil {
				v += *sum.printedSaving
			}
			sum.printedSaving = &v
		}
	}
	return sum, true
}

var (
	allVotedRe  = regexp.MustCompile(`(?i)\s*-?\s*\(?all voted\)?\s*$`)
	shiftParenR = regexp.MustCompile(`(\s)E([A-Z])`)
	gluedParenR = regexp.MustCompile(`([A-Za-z])\(`)
	openParenSp = regexp.MustCompile(`\(\s+`)
	spacesRe    = regexp.MustCompile(`\s{2,}`)
)

// cleanName tidies a grant heading as printed across editions: a trailing
// "-" or "(All voted)" is dropped; a broken-font page that lost the brackets
// ("Police  Home, Prohibition and Excise Department") gets them back, and a
// shifted "(" ("ETamil" for "(Tamil") is restored when its ")" is printed.
func cleanName(name string) string {
	name = strings.TrimSpace(allVotedRe.ReplaceAllString(strings.TrimSpace(name), ""))
	name = strings.TrimSpace(strings.TrimSuffix(name, " -"))
	if strings.Count(name, ")") > strings.Count(name, "(") {
		name = shiftParenR.ReplaceAllString(name, "$1($2")
	}
	if !strings.Contains(name, "(") {
		if parts := spacesRe.Split(name, 2); len(parts) == 2 {
			name = parts[0] + " (" + parts[1] + ")"
		} else if w := strings.Fields(name); len(w) > 2 {
			// "Tamil Development Tamil Development and Information
			// Department": the department repeats the grant's words.
			for k := 1; 2*k < len(w); k++ {
				if strings.Join(w[:k], " ") == strings.Join(w[k:2*k], " ") {
					name = strings.Join(w[:k], " ") + " (" + strings.Join(w[k:], " ") + ")"
					break
				}
			}
		}
	}
	// "Forests(Environment …" and "Buildings ( Public …" as some editions
	// print them.
	name = openParenSp.ReplaceAllString(gluedParenR.ReplaceAllString(name, "$1 ("), "(")
	return spacesRe.ReplaceAllString(name, " ")
}

// parseOpenings reads each grant's first (opening) table: from its heading
// to its notes.
func parseOpenings(lines []string, pages []int) (map[string]opening, error) {
	out := map[string]opening{}
	var cur *opening
	curKey := ""
	section, kind := "", ""
	var last *openLine
	inTable := false
	// defaultKind is the kind a section starts with when the account prints
	// no Voted/Charged line: older editions head an all-voted grant "(All
	// Voted)" and print only Original/Supplementary under each section.
	defaultKind := ""

	flush := func() {
		if cur != nil {
			out[curKey] = *cur
		}
		cur, curKey, section, kind, last, inTable, defaultKind = nil, "", "", "", nil, false, ""
	}

	for i := 0; i < len(lines); i++ {
		l := strings.ReplaceAll(lines[i], "\f", "")
		key, name := "", ""
		if m := headingRe.FindStringSubmatch(l); m != nil {
			key, name = m[1], m[2]
			// Older editions head them "Grant No.56 - Debt Charges".
			switch {
			case strings.HasPrefix(name, "Debt Charges"):
				key = KeyDebtCharges
			case strings.HasPrefix(name, "Public Debt"):
				key = KeyDebtRepayment
			}
		} else if m := debtHeadingRe.FindStringSubmatch(l); m != nil {
			key = KeyDebtCharges
			if strings.HasPrefix(m[1], "Public") {
				key = KeyDebtRepayment
			}
			name = m[1]
		}
		if key != "" {
			if o, seen := out[key]; (seen && len(o.lines) > 0) || key == curKey {
				// A continuation page of a grant already read. (A heading
				// with no table under it — a name in a list of grants —
				// does not count, so the real account still replaces it.)
				continue
			}
			if contdRe.MatchString(name) {
				continue
			}
			flush()
			// Headings wrap onto at most two more lines (the table header
			// or a blank line ends them).
			for n := 0; n < 2 && i+1 < len(lines); n++ {
				next := strings.TrimSpace(strings.ReplaceAll(lines[i+1], "\f", ""))
				if next == "" || strings.Contains(next, "Total grant") || strings.Contains(next, "Major heads") || strings.Contains(next, "Excess") ||
					keyword(sectionRe, next) != nil {
					break
				}
				name += " " + next
				i++
			}
			if allVotedRe.MatchString(contdRe.ReplaceAllString(name, "")) {
				defaultKind = KindVoted
			}
			name = cleanName(contdRe.ReplaceAllString(name, ""))
			// The debt appropriations go by their plain names whatever the
			// heading adds ("(All Charged)", or the same in a broken font).
			switch key {
			case KeyDebtCharges:
				name = "Debt Charges"
			case KeyDebtRepayment:
				name = "Public Debt - Repayment"
			}
			cur = &opening{name: name, page: pages[i], lines: map[string][]*openLine{}}
			curKey = key
			inTable = true
			continue
		}
		if cur == nil || !inTable {
			continue
		}
		if keyword(notesRe, l) != nil {
			inTable = false
			continue
		}
		if m := keyword(sectionRe, l); m != nil {
			switch m[1] {
			case "REVENUE":
				section = SectionRevenue
			case "CAPITAL":
				section = SectionCapital
			case "LOANS":
				section = SectionLoan
			}
			kind = defaultKind
			continue
		}
		if m := keyword(kindRe, l); m != nil {
			kind = strings.ToLower(m[1])
			continue
		}
		if m := originalRe.FindStringSubmatch(l); m != nil && section != "" && kind != "" {
			v, err := amount(m[1])
			if err != nil {
				return nil, fmt.Errorf("grant %s page %d: %w", curKey, pages[i], err)
			}
			// A section can hold several blocks (e.g. Finance's loans to
			// staff plus the appropriation to the Contingency Fund); they
			// are summed after parsing.
			ol := &openLine{Line: Line{Section: section, Kind: kind, Original: v}}
			cur.lines[section+"/"+kind] = append(cur.lines[section+"/"+kind], ol)
			last = ol
			// "Original X  total actual saving" when there is no supplementary.
			if rest := strings.Fields(m[2]); len(rest) > 0 {
				if err := fillTotals(ol, rest); err != nil {
					return nil, fmt.Errorf("grant %s page %d: %w", curKey, pages[i], err)
				}
			}
			continue
		}
		if m := suppRe.FindStringSubmatch(l); m != nil && section != "" && kind != "" {
			v, err := amount(m[1])
			if err != nil {
				return nil, fmt.Errorf("grant %s page %d: %w", curKey, pages[i], err)
			}
			if last == nil || last.printedSaving != nil || last.Section != section || last.Kind != kind {
				// A supplementary-only block (no original provision).
				last = &openLine{Line: Line{Section: section, Kind: kind}}
				cur.lines[section+"/"+kind] = append(cur.lines[section+"/"+kind], last)
			}
			last.Supplementary = v
			if err := fillTotals(last, strings.Fields(m[2])); err != nil {
				return nil, fmt.Errorf("grant %s page %d: %w", curKey, pages[i], err)
			}
			continue
		}
		if m := surrenderRe.FindStringSubmatch(l); m == nil && last != nil && surrenderHeadRe.MatchString(l) && i+1 < len(lines) {
			// "Amount surrendered during the year (March" with "2020)
			// 3,12,20" wrapped onto the next line.
			if m2 := surrenderWrapRe.FindStringSubmatch(strings.ReplaceAll(lines[i+1], "\f", "")); m2 != nil {
				v, err := amount(m2[1])
				if err != nil {
					return nil, fmt.Errorf("grant %s page %d: %w", curKey, pages[i], err)
				}
				last.Surrendered = &v
				i++
				continue
			}
		}
		if m := surrenderMarchRe.FindStringSubmatch(l); m != nil && last != nil && last.Surrendered == nil {
			// The label is missing from the text layer: "(March 2022 ) 16,00".
			v, err := amount(m[1])
			if err != nil {
				return nil, fmt.Errorf("grant %s page %d: %w", curKey, pages[i], err)
			}
			last.Surrendered = &v
			continue
		}
		if m := surrenderRe.FindStringSubmatch(l); m != nil && last != nil {
			v, err := amount(m[1])
			if err != nil {
				return nil, fmt.Errorf("grant %s page %d: %w", curKey, pages[i], err)
			}
			last.Surrendered = &v
			continue
		}
	}
	flush()
	return out, nil
}

// fillTotals reads "total actual [saving]" after Original/Supplementary.
func fillTotals(ol *openLine, f []string) error {
	// A broken-font page drops the brackets of "(-)", leaving "- 53,33,21".
	for i := 0; i+1 < len(f); i++ {
		if f[i] == "-" || f[i] == "+" {
			f = append(f[:i:i], append([]string{"(" + f[i] + ")" + f[i+1]}, f[i+2:]...)...)
		}
	}
	if len(f) < 2 || len(f) > 3 {
		return fmt.Errorf("expected total, actual and saving, got %q", strings.Join(f, " "))
	}
	t, err := amount(f[0])
	if err != nil {
		return err
	}
	a, err := amount(f[1])
	if err != nil {
		return err
	}
	ol.Provision, ol.Actual = t, a
	if len(f) == 3 {
		s, err := amount(f[2])
		if err != nil {
			return err
		}
		ol.printedSaving = &s
	} else {
		zero := int64(0)
		ol.printedSaving = &zero
	}
	return nil
}
