package budgetdata

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"math"
	"regexp"
	"sort"
	"strings"
	"sync"
)

// central_estimates_<year>.json (one per budget year, see editions.go) is what
// that budget expects from the Union, e.g. central_estimates_2026_27.json: the Finance Department's Publication No. 60 (Detailed Budget
// Estimates of Revenue, RBE 2026-27) — the share of each Union tax and every
// grant under major head 1601, for the 2024-25 accounts, the 2025-26 revised
// estimate and the 2026-27 interim and revised budget estimates (₹ thousand,
// as printed).
//
// central_direct_transfers_2024_25.json is the Union money that did not pass
// through the State budget: CAG's Finance Accounts 2024-25, Vol II,
// Appendix VI — releases straight to agencies in the State, per scheme
// (₹ lakh). CAG heads it "(funds routed outside State Budget) (Unaudited
// Figures)".
//
// Both are produced by scripts/central-funds/build_transfers.py, which
// re-checks every printed total.
//
//go:embed central_direct_transfers_2024_25.json
var centralDirectJSON []byte

// estimateRow is one printed line of Publication No. 60 (₹ thousand);
// values are [accounts, revised, interim, budget], nil where printed "..".
type estimateRow struct {
	Code        string      `json:"code"`
	Parent      string      `json:"parent"`
	Level       string      `json:"level"`
	Name        string      `json:"name"`
	Values      [4]*float64 `json:"values"`
	PDFPage     int         `json:"pdfPage"`
	SourceURL   string      `json:"sourceUrl"`
	SourceTitle string      `json:"sourceTitle"`
	// DemandNo, DepartmentSlugs and MappedBy place a grant sub-head (and the
	// rows under it) in the department(s) that own the demand number printed in
	// its bracketed code, or, for the hand-checked exceptions (MappedBy
	// schemeName), the department that runs the scheme. Empty on rows above the
	// sub-head.
	DemandNo        int      `json:"demandNo"`
	DepartmentSlugs []string `json:"departmentSlugs"`
	MappedBy        string   `json:"mappedBy"`
	Basis           string   `json:"basis"`
}

// EstimatesMapping is the build script's own account of how sub-heads were
// placed in departments; the rows it could not place are listed in Unmapped.
type EstimatesMapping struct {
	Key              string        `json:"key"`
	SubHeads         int           `json:"subHeads"`
	MappedRows       int           `json:"mappedRows"`
	UnmappedRows     int           `json:"unmappedRows"`
	MappedThousand   [4]float64    `json:"mappedThousand"`
	UnmappedThousand [4]float64    `json:"unmappedThousand"`
	TotalThousand    [4]float64    `json:"totalThousand"`
	Unmapped         []UnmappedRow `json:"unmapped"`
}

// UnmappedRow is a row the mapping could not place with confidence.
type UnmappedRow struct {
	Code    string `json:"code"`
	Section string `json:"section"`
	Sl      int    `json:"sl"`
	Name    string `json:"name"`
	Scheme  string `json:"scheme"`
	Agency  string `json:"agency"`
	Reason  string `json:"reason"`
}

// EstimatesFile is the embedded Publication No. 60 extract.
type EstimatesFile struct {
	Title       string `json:"title"`
	Publication int    `json:"publication"`
	Edition     string `json:"edition"`
	URL         string `json:"url"`
	IndexURL    string `json:"indexUrl"`
	Years       struct {
		Accounts string `json:"accounts"`
		Revised  string `json:"revised"`
		Budget   string `json:"budget"`
	} `json:"years"`
	// Columns describe the four values of every row, in order. A file without
	// them is the RBE 2026-27 edition (Accounts, RE, IBE, RBE).
	Columns             []FigureColumn   `json:"columns,omitempty"`
	AbstractPage        int              `json:"abstractPage"`
	TaxShareTotal       [4]float64       `json:"taxShareTotal"`
	GrantsTotal         [4]float64       `json:"grantsTotal"`
	GrantsDetailedTotal [4]float64       `json:"grantsDetailedTotal"`
	TaxShare            []estimateRow    `json:"taxShare"`
	Grants              []estimateRow    `json:"grants"`
	SupplementalURLs    []string         `json:"supplementalUrls"`
	Notes               []string         `json:"notes"`
	Mapping             EstimatesMapping `json:"mapping"`
}

// DirectRow is one Appendix VI scheme as printed (₹ lakh; nil where CAG prints "..").
type DirectRow struct {
	Section        string   `json:"section"`
	Sl             int      `json:"sl"`
	Scheme         string   `json:"scheme"`
	Agency         string   `json:"agency"`
	AmountLakh     *float64 `json:"amountLakh"`
	AmountPrevLakh *float64 `json:"amountPrevLakh"`
	PDFPage        int      `json:"pdfPage"`
	// DepartmentSlugs, MappedBy and Basis are the hand-checked placement in a
	// department (scripts/central-funds/direct_map.json); empty when unplaced.
	DepartmentSlugs []string `json:"departmentSlugs"`
	MappedBy        string   `json:"mappedBy"`
	Basis           string   `json:"basis"`
}

// DirectMapping is the build script's account of the Appendix VI placement.
type DirectMapping struct {
	Key          string        `json:"key"`
	MappedRows   int           `json:"mappedRows"`
	UnmappedRows int           `json:"unmappedRows"`
	MappedLakh   [2]float64    `json:"mappedLakh"`
	UnmappedLakh [2]float64    `json:"unmappedLakh"`
	TotalLakh    [2]float64    `json:"totalLakh"`
	Unmapped     []UnmappedRow `json:"unmapped"`
}

// DirectFile is the embedded Appendix VI extract.
type DirectFile struct {
	Title             string        `json:"title"`
	URL               string        `json:"url"`
	Year              string        `json:"year"`
	PrevYear          string        `json:"prevYear"`
	FirstPage         int           `json:"firstPage"`
	Heading           string        `json:"heading"`
	ClosingNote       string        `json:"closingNote"`
	ClosingPage       int           `json:"closingPage"`
	ExactTotalNote    string        `json:"exactTotalNote"`
	CentralSectorLakh [2]float64    `json:"centralSectorLakh"`
	CSSLakh           [2]float64    `json:"cssLakh"`
	TotalLakh         [2]float64    `json:"totalLakh"`
	Rows              []DirectRow   `json:"rows"`
	Mapping           DirectMapping `json:"mapping"`
}

// EstimateSeries is one line across the four columns of the budget (₹ crore).
// ByColumn, keyed by FigureColumn.Key, is the year-agnostic form. The named
// fields are kept for existing readers, filled by stage: Accounts (accounts),
// Revised (the revised estimate), Interim (the interim budget estimate, nil in
// a normal year) and Budget (the edition's own budget column, its last). In
// the 2026-27 edition they are Accounts 2024-25, RE 2025-26, IBE 2026-27 and
// RBE 2026-27. Nil where the book prints "..".
type EstimateSeries struct {
	Accounts *float64            `json:"accounts"`
	Revised  *float64            `json:"revised"`
	Interim  *float64            `json:"interim"`
	Budget   *float64            `json:"budget"`
	ByColumn map[string]*float64 `json:"byColumn,omitempty"`
}

// EstimateScheme is one grant sub-head under major head 1601 (₹ crore).
type EstimateScheme struct {
	// Group is css, financeCommission or otherTransfers (sub-major 06/07/08).
	Group string `json:"group"`
	Code  string `json:"code"`
	Name  string `json:"name"`
	// SchemeCode is the bracketed code the book prints after the name, if any.
	SchemeCode string         `json:"schemeCode"`
	Values     EstimateSeries `json:"values"`
	PageURL    string         `json:"pageUrl"`
	// DemandNo is the demand number printed in SchemeCode; DepartmentSlugs the
	// department(s) the sub-head is placed in (empty when unplaced); MappedBy how:
	// demandNumber, or schemeName for a hand-checked exception.
	DemandNo        int      `json:"demandNo"`
	DepartmentSlugs []string `json:"departmentSlugs"`
	MappedBy        string   `json:"mappedBy"`
}

// CentralEstimates is what the current budget expects from the Union.
type CentralEstimates struct {
	// Columns describe the series' ByColumn keys, in print order.
	Columns      []FigureColumn `json:"columns,omitempty"`
	Title        string         `json:"title"`
	Edition      string         `json:"edition"`
	AccountsYear string         `json:"accountsYear"`
	RevisedYear  string         `json:"revisedYear"`
	BudgetYear   string         `json:"budgetYear"`
	// URL opens the abstract; GrantsURL the start of the 1601 detail.
	URL               string           `json:"url"`
	GrantsURL         string           `json:"grantsUrl"`
	TaxShare          EstimateSeries   `json:"taxShare"`
	Grants            EstimateSeries   `json:"grants"`
	CSS               EstimateSeries   `json:"css"`
	FinanceCommission EstimateSeries   `json:"financeCommission"`
	OtherTransfers    EstimateSeries   `json:"otherTransfers"`
	Schemes           []EstimateScheme `json:"schemes"`
}

// DirectTransfer is one scheme the Union paid straight to an agency (₹ crore).
type DirectTransfer struct {
	// Section is centralSector or css, as CAG groups them.
	Section    string   `json:"section"`
	Sl         int      `json:"sl"`
	Scheme     string   `json:"scheme"`
	Agency     string   `json:"agency"`
	Amount     *float64 `json:"amount"`
	AmountPrev *float64 `json:"amountPrev"`
	PageURL    string   `json:"pageUrl"`
	// DepartmentSlugs and MappedBy: the department the scheme is placed in and
	// how (agency or scheme name); empty when the source does not say.
	DepartmentSlugs []string `json:"departmentSlugs"`
	MappedBy        string   `json:"mappedBy"`
}

// DirectTransfers is Union money that did not pass through the State budget.
type DirectTransfers struct {
	Year     string `json:"year"`
	PrevYear string `json:"prevYear"`
	URL      string `json:"url"`
	// Heading is CAG's own description, verbatim; ClosingNote its source note.
	Heading            string           `json:"heading"`
	ClosingNote        string           `json:"closingNote"`
	ClosingURL         string           `json:"closingUrl"`
	Total              CentralAmount    `json:"total"`
	CentralSector      CentralAmount    `json:"centralSector"`
	CentrallySponsored CentralAmount    `json:"centrallySponsored"`
	Schemes            []DirectTransfer `json:"schemes"`
}

var (
	directOnce sync.Once
	directFile DirectFile
	directErr  error
)

func directData() (DirectFile, error) {
	directOnce.Do(func() {
		if err := json.Unmarshal(centralDirectJSON, &directFile); err != nil {
			directErr = fmt.Errorf("decode direct transfers: %w", err)
			return
		}
		if len(directFile.Rows) == 0 {
			directErr = fmt.Errorf("central transfers: empty extract")
		}
	})
	return directFile, directErr
}

// TransfersData returns the newest Publication No. 60 edition and the CAG
// Appendix VI file.
func TransfersData() (EstimatesFile, DirectFile, error) {
	fy, err := latest(CentralEstimateYears())
	if err != nil {
		return EstimatesFile{}, DirectFile{}, err
	}
	est, _, err := estimatesFor(fy)
	if err != nil {
		return EstimatesFile{}, DirectFile{}, err
	}
	dir, err := directData()
	return est, dir, err
}

// estimatesEdition returns the edition for fy, or the newest when fy is "".
func estimatesEdition(fy string) (EstimatesFile, bool, error) {
	if fy == "" {
		f, _, err := TransfersData()
		return f, err == nil, err
	}
	return estimatesFor(fy)
}

// thousandToCrore: 1 crore = 10,000 thousand; rounded to the paisa-of-a-crore.
func thousandToCrore(v float64) float64 { return math.Round(v/100) / 100 }

// normalize derives the RBE 2026-27 edition's columns for a file without them.
func (f *EstimatesFile) normalize() error {
	if len(f.Columns) == 0 {
		f.Columns = []FigureColumn{
			NewColumn(StageAccounts, f.Years.Accounts), NewColumn(StageRE, f.Years.Revised),
			NewColumn(StageIBE, f.Years.Budget), NewColumn(StageRBE, f.Years.Budget),
		}
	}
	if len(f.Columns) != 4 {
		return fmt.Errorf("central estimates: %d columns, want 4", len(f.Columns))
	}
	return nil
}

func croreSeries(cols []FigureColumn, v [4]*float64) EstimateSeries {
	conv := func(p *float64) *float64 {
		if p == nil {
			return nil
		}
		c := thousandToCrore(*p)
		return &c
	}
	out := EstimateSeries{ByColumn: make(map[string]*float64, len(cols))}
	for i, c := range cols {
		out.ByColumn[c.Key] = conv(v[i])
	}
	at := func(i int) *float64 {
		if i < 0 {
			return nil
		}
		return conv(v[i])
	}
	out.Accounts = at(columnIndex(cols, StageAccounts))
	out.Revised = at(columnIndex(cols, StageRE))
	out.Interim = at(columnIndex(cols, StageIBE))
	out.Budget = at(len(cols) - 1)
	return out
}

func totalSeries(cols []FigureColumn, v [4]float64) EstimateSeries {
	return croreSeries(cols, [4]*float64{&v[0], &v[1], &v[2], &v[3]})
}

func lakhPtrToCrore(p *float64) *float64 {
	if p == nil {
		return nil
	}
	c := lakhToCrore(*p)
	return &c
}

var schemeCodeRe = regexp.MustCompile(`\s*\[(\d+)\]\s*$`)

// splitSchemeCode separates "Mid Day meals [04503]" into name and code.
func splitSchemeCode(name string) (string, string) {
	if m := schemeCodeRe.FindStringSubmatchIndex(name); m != nil {
		return strings.TrimSpace(name[:m[0]]), name[m[2]:m[3]]
	}
	return strings.TrimSpace(name), ""
}

func estimateGroup(code string) string {
	switch {
	case strings.HasPrefix(code, "1601.07"):
		return "financeCommission"
	case strings.HasPrefix(code, "1601.08"):
		return "otherTransfers"
	}
	return "css"
}

// CentralEstimatesState builds the newest edition's estimates block.
func CentralEstimatesState() (CentralEstimates, error) {
	out, _, err := CentralEstimatesStateFor("")
	return out, err
}

// CentralEstimatesStateFor builds one budget year's estimates block ("" for
// the newest edition): sub-heads by the edition's own budget column, largest
// first. ok is false when no edition is on file for the year.
func CentralEstimatesStateFor(fy string) (CentralEstimates, bool, error) {
	f, ok, err := estimatesEdition(fy)
	if err != nil || !ok {
		return CentralEstimates{}, false, err
	}
	return centralEstimatesState(f), true, nil
}

func centralEstimatesState(f EstimatesFile) CentralEstimates {
	cols := f.Columns
	out := CentralEstimates{
		Columns: cloneColumns(cols),
		Title:   f.Title, Edition: f.Edition,
		AccountsYear: f.Years.Accounts, RevisedYear: f.Years.Revised, BudgetYear: f.Years.Budget,
		URL:      pageURL(f.URL, f.AbstractPage),
		TaxShare: totalSeries(cols, f.TaxShareTotal),
		Grants:   totalSeries(cols, f.GrantsTotal),
		Schemes:  []EstimateScheme{},
	}
	first := 0
	for _, g := range f.Grants {
		switch g.Code {
		case "1601.06":
			out.CSS = croreSeries(cols, g.Values)
		case "1601.07":
			out.FinanceCommission = croreSeries(cols, g.Values)
		case "1601.08":
			out.OtherTransfers = croreSeries(cols, g.Values)
		}
		if first == 0 || (g.PDFPage > 0 && g.PDFPage < first) {
			first = g.PDFPage
		}
		if g.Level != "sub_head" {
			continue
		}
		name, code := splitSchemeCode(g.Name)
		out.Schemes = append(out.Schemes, EstimateScheme{
			Group: estimateGroup(g.Code), Code: g.Code, Name: name, SchemeCode: code,
			Values: croreSeries(cols, g.Values), PageURL: pageURL(f.URL, g.PDFPage),
			DemandNo: g.DemandNo, DepartmentSlugs: nonNil(g.DepartmentSlugs), MappedBy: g.MappedBy,
		})
	}
	out.GrantsURL = pageURL(f.URL, first)
	val := func(p *float64) float64 {
		if p == nil {
			return math.Inf(-1)
		}
		return *p
	}
	sort.SliceStable(out.Schemes, func(i, j int) bool {
		a, b := out.Schemes[i].Values, out.Schemes[j].Values
		if val(a.Budget) != val(b.Budget) {
			return val(a.Budget) > val(b.Budget)
		}
		return val(a.Accounts) > val(b.Accounts)
	})
	return out
}

// DirectTransfersState builds the direct-transfer block, in CAG's order
// (largest 2024-25 release first, Central Sector then Centrally Sponsored).
func DirectTransfersState() (DirectTransfers, error) {
	f, err := directData()
	if err != nil {
		return DirectTransfers{}, err
	}
	amt := func(v [2]float64) CentralAmount {
		return CentralAmount{Year: lakhToCrore(v[0]), Prev: lakhToCrore(v[1])}
	}
	out := DirectTransfers{
		Year: f.Year, PrevYear: f.PrevYear, URL: pageURL(f.URL, f.FirstPage),
		Heading: f.Heading, ClosingNote: f.ClosingNote, ClosingURL: pageURL(f.URL, f.ClosingPage),
		Total: amt(f.TotalLakh), CentralSector: amt(f.CentralSectorLakh), CentrallySponsored: amt(f.CSSLakh),
		Schemes: make([]DirectTransfer, 0, len(f.Rows)),
	}
	for _, r := range f.Rows {
		out.Schemes = append(out.Schemes, DirectTransfer{
			Section: r.Section, Sl: r.Sl, Scheme: r.Scheme, Agency: r.Agency,
			Amount: lakhPtrToCrore(r.AmountLakh), AmountPrev: lakhPtrToCrore(r.AmountPrevLakh),
			PageURL:         pageURL(f.URL, r.PDFPage),
			DepartmentSlugs: nonNil(r.DepartmentSlugs), MappedBy: r.MappedBy,
		})
	}
	return out, nil
}

func nonNil(s []string) []string {
	if s == nil {
		return []string{}
	}
	return s
}

func hasSlug(slugs []string, slug string) bool {
	for _, s := range slugs {
		if s == slug {
			return true
		}
	}
	return false
}

// DepartmentEstimates is the Union grants the 2026-27 budget expects for a
// department's schemes (Publication No. 60, estimates, ₹ crore).
type DepartmentEstimates struct {
	// Columns describe the series' ByColumn keys, in print order.
	Columns      []FigureColumn `json:"columns,omitempty"`
	Edition      string         `json:"edition"`
	AccountsYear string         `json:"accountsYear"`
	RevisedYear  string         `json:"revisedYear"`
	BudgetYear   string         `json:"budgetYear"`
	// URL opens the abstract; GrantsURL the start of the 1601 detail.
	URL       string `json:"url"`
	GrantsURL string `json:"grantsUrl"`
	// Total adds the department's schemes column by column; the 2025-26
	// revised and 2026-27 budget columns are the ones shown.
	Total   EstimateSeries   `json:"total"`
	Schemes []EstimateScheme `json:"schemes"`
}

// DepartmentDirect is the Union money paid straight to agencies in a
// department's field (CAG Appendix VI; unaudited, outside the State budget).
type DepartmentDirect struct {
	Year        string `json:"year"`
	PrevYear    string `json:"prevYear"`
	URL         string `json:"url"`
	Heading     string `json:"heading"`
	ClosingNote string `json:"closingNote"`
	ClosingURL  string `json:"closingUrl"`
	// Total adds the placed schemes (₹ crore, rounded from lakh).
	Total   CentralAmount    `json:"total"`
	Schemes []DirectTransfer `json:"schemes"`
}

// DepartmentTransfers returns a department's share of the two transfer
// extracts: the grant sub-heads placed in it (by demand number, or by hand), and the
// Appendix VI schemes placed in it. The two measures are never added together.
func DepartmentTransfers(slug string) (DepartmentEstimates, DepartmentDirect, error) {
	return DepartmentTransfersFor("", slug)
}

// DepartmentTransfersFor is DepartmentTransfers with the estimates from one
// budget year's edition ("" for the newest; an error when none is on file).
func DepartmentTransfersFor(fy, slug string) (DepartmentEstimates, DepartmentDirect, error) {
	ef, ok, err := estimatesEdition(fy)
	if err != nil {
		return DepartmentEstimates{}, DepartmentDirect{}, err
	}
	if !ok {
		return DepartmentEstimates{}, DepartmentDirect{}, fmt.Errorf("central estimates: no edition for %s", fy)
	}
	df, err := directData()
	if err != nil {
		return DepartmentEstimates{}, DepartmentDirect{}, err
	}
	est := centralEstimatesState(ef)
	dir, err := DirectTransfersState()
	if err != nil {
		return DepartmentEstimates{}, DepartmentDirect{}, err
	}
	de := DepartmentEstimates{
		Columns: cloneColumns(est.Columns),
		Edition: est.Edition, AccountsYear: est.AccountsYear, RevisedYear: est.RevisedYear, BudgetYear: est.BudgetYear,
		URL: est.URL, GrantsURL: est.GrantsURL, Schemes: []EstimateScheme{},
	}
	dd := DepartmentDirect{
		Year: dir.Year, PrevYear: dir.PrevYear, URL: dir.URL, Heading: dir.Heading, ClosingNote: dir.ClosingNote,
		ClosingURL: dir.ClosingURL, Schemes: []DirectTransfer{},
	}
	if slug == "" {
		return de, dd, nil
	}
	for _, s := range est.Schemes {
		if hasSlug(s.DepartmentSlugs, slug) {
			de.Schemes = append(de.Schemes, s)
		}
	}
	var sum [4]float64
	for _, g := range ef.Grants {
		if g.Level != "sub_head" || !hasSlug(g.DepartmentSlugs, slug) {
			continue
		}
		for i, v := range g.Values {
			if v != nil {
				sum[i] += *v
			}
		}
	}
	de.Total = totalSeries(ef.Columns, sum)
	for _, s := range dir.Schemes {
		if hasSlug(s.DepartmentSlugs, slug) {
			dd.Schemes = append(dd.Schemes, s)
		}
	}
	var cur, prev float64
	for _, r := range df.Rows {
		if hasSlug(r.DepartmentSlugs, slug) {
			if r.AmountLakh != nil {
				cur += *r.AmountLakh
			}
			if r.AmountPrevLakh != nil {
				prev += *r.AmountPrevLakh
			}
		}
	}
	dd.Total = CentralAmount{Year: lakhToCrore(cur), Prev: lakhToCrore(prev)}
	return de, dd, nil
}

// EstimateRow is one Publication No. 60 line for the CSV: a tax-share line
// or a 1601 grant row, values as printed (₹ thousand).
type EstimateRow struct {
	Kind, Level, Code, Parent, Name string
	Values                          [4]*float64
	PageURL                         string
	// DepartmentSlugs, DemandNo, MappedBy, Basis: where the row is placed and
	// why (grant sub-heads and the rows under them only).
	DepartmentSlugs []string
	DemandNo        int
	MappedBy        string
	Basis           string
}

// CentralEstimateRows returns the newest edition's rows for the CSV download.
func CentralEstimateRows() ([]EstimateRow, EstimatesFile, error) {
	rows, f, _, err := CentralEstimateRowsFor("")
	return rows, f, err
}

// CentralEstimateRowsFor returns one budget year's rows ("" for the newest
// edition); ok is false when no edition is on file for the year.
func CentralEstimateRowsFor(fy string) ([]EstimateRow, EstimatesFile, bool, error) {
	f, ok, err := estimatesEdition(fy)
	if err != nil || !ok {
		return nil, f, false, err
	}
	out := make([]EstimateRow, 0, len(f.TaxShare)+len(f.Grants))
	for _, t := range f.TaxShare {
		src := f.URL
		if t.SourceURL != "" {
			src = t.SourceURL
		}
		out = append(out, EstimateRow{Kind: "tax-share", Level: "tax_head", Code: t.Code, Name: t.Name, Values: t.Values,
			PageURL: pageURL(src, t.PDFPage)})
	}
	for _, g := range f.Grants {
		out = append(out, EstimateRow{Kind: "grant", Level: g.Level, Code: g.Code, Parent: g.Parent, Name: g.Name,
			Values: g.Values, PageURL: pageURL(f.URL, g.PDFPage),
			DepartmentSlugs: g.DepartmentSlugs, DemandNo: g.DemandNo, MappedBy: g.MappedBy, Basis: g.Basis})
	}
	return out, f, true, nil
}

// DirectTransferRows returns the Appendix VI file for the CSV download.
func DirectTransferRows() (DirectFile, error) {
	return directData()
}
