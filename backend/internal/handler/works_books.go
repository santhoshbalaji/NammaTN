package handler

import (
	"fmt"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"sync"

	"nammatn/backend/internal/budgetdata"
	"nammatn/backend/internal/httputil"
)

// WorkAmountsCr are a work's money columns in ₹ crore (null = blank in the
// book). Values is keyed by the page's column keys; the named fields are the
// 2026-27 books' columns, kept for existing readers (deprecated).
type WorkAmountsCr struct {
	Estimate    *float64            `json:"estimate"`
	SpentTo2025 *float64            `json:"spentTo2025"`
	RE2025      *float64            `json:"re2025"`
	IBE2026     *float64            `json:"ibe2026"`
	RBE2026     *float64            `json:"rbe2026"`
	Values      map[string]*float64 `json:"values,omitempty"`
}

// BudgetWorkLine is one line of a works book (₹ crore).
type BudgetWorkLine struct {
	ID             string   `json:"id"`
	Publication    string   `json:"publication"`
	DepartmentSlug string   `json:"departmentSlug"`
	Demand         int      `json:"demand"`
	Head           string   `json:"head"`
	HeadTitle      string   `json:"headTitle"`
	Serial         int      `json:"serial"`
	Code           string   `json:"code"`
	Title          string   `json:"title"`
	TitleFromHead  bool     `json:"titleFromHead"`
	Group          string   `json:"group"`
	Division       string   `json:"division"`
	Districts      []string `json:"districts"`
	DistrictBasis  string   `json:"districtBasis"`
	Sanction       string   `json:"sanction"`
	// Sanctioned is the "AS / TS / RAS" amount printed with the work.
	Sanctioned *float64 `json:"sanctioned"`
	Kind       string   `json:"kind"`
	Page       int      `json:"page"`
	PageURL    string   `json:"pageUrl"`
	WorkAmountsCr
	// Electrical is the electrical component printed under a PWD building
	// (already included in the work's amounts).
	Electrical         *WorkAmountsCr `json:"electrical,omitempty"`
	ElectricalDivision string         `json:"electricalDivision,omitempty"`
}

// WorksBookSummary totals one works book (₹ crore).
type WorksBookSummary struct {
	Publication     string  `json:"publication"`
	DepartmentSlug  string  `json:"departmentSlug"`
	Title           string  `json:"title"`
	SourceURL       string  `json:"sourceUrl"`
	Works           int     `json:"works"`
	Heads           int     `json:"heads"`
	HeadsReconciled int     `json:"headsReconciled"`
	Estimate        float64 `json:"estimate"`
	SpentTo2025     float64 `json:"spentTo2025"`
	RE2025          float64 `json:"re2025"`
	IBE2026         float64 `json:"ibe2026"`
	RBE2026         float64 `json:"rbe2026"`
	// Values totals every column, keyed by column key.
	Values map[string]float64 `json:"values,omitempty"`
}

// WorksHeadDifference is an account head whose printed TOTAL row does not
// equal its own lines (₹ crore, lines minus printed).
type WorksHeadDifference struct {
	Publication string             `json:"publication"`
	Head        string             `json:"head"`
	Title       string             `json:"title"`
	Page        int                `json:"page"`
	PageURL     string             `json:"pageUrl"`
	Difference  map[string]float64 `json:"difference"`
	// Values is the same difference keyed by column key.
	Values map[string]float64 `json:"values,omitempty"`
}

// WorksDistrictCount is how many listed works name or sit in a district.
type WorksDistrictCount struct {
	Slug    string  `json:"slug"`
	Works   int     `json:"works"`
	RBE2026 float64 `json:"rbe2026"`
	// Values totals every column of the listed works, keyed by column key.
	Values map[string]float64 `json:"values,omitempty"`
}

// WorksBooksPage is GET /budget/works-books.
type WorksBooksPage struct {
	FiscalYear  string                `json:"fiscalYear"`
	Books       []WorksBookSummary    `json:"books"`
	Differences []WorksHeadDifference `json:"differences"`
	Districts   []WorksDistrictCount  `json:"districts"`
	Total       int                   `json:"total"`
	Offset      int                   `json:"offset"`
	Limit       int                   `json:"limit"`
	Items       []BudgetWorkLine      `json:"items"`
	// Columns describe the money columns (values keys), in print order.
	Columns []budgetdata.FigureColumn `json:"columns,omitempty"`
}

// DepartmentWorks is a department's works book on its budget page.
type DepartmentWorks struct {
	Book        WorksBookSummary      `json:"book"`
	Districts   int                   `json:"districts"`
	Top         []BudgetWorkLine      `json:"top"`
	Differences []WorksHeadDifference `json:"differences"`
	// Columns describe the money columns (values keys), in print order.
	Columns []budgetdata.FigureColumn `json:"columns,omitempty"`
}

type worksIndex struct {
	fiscalYear  string
	columns     []budgetdata.FigureColumn
	lines       []BudgetWorkLine
	search      []string
	books       []WorksBookSummary
	differences []WorksHeadDifference
}

// worksIdx caches one index per loaded edition.
var (
	worksIdxMu sync.Mutex
	worksIdx   = map[*budgetdata.WorksBooks]*worksIndex{}
)

func crorePtr(v *int64) *float64 {
	if v == nil {
		return nil
	}
	c := crore(*v)
	return &c
}

func amountsCr(a budgetdata.WorkAmounts) WorkAmountsCr {
	out := WorkAmountsCr{Estimate: crorePtr(a.Estimate), SpentTo2025: crorePtr(a.SpentTo2025), RE2025: crorePtr(a.RE2025),
		IBE2026: crorePtr(a.IBE2026), RBE2026: crorePtr(a.RBE2026), Values: make(map[string]*float64, len(a.Values))}
	for k, v := range a.Values {
		out.Values[k] = crorePtr(v)
	}
	return out
}

func pageURL(src string, page int) string { return fmt.Sprintf("%s#page=%d", src, page) }

func val0(p *float64) float64 {
	if p == nil {
		return 0
	}
	return *p
}

// loadWorksIndex returns the index of one year's works books (nil when the
// year has none).
func loadWorksIndex(fy string) (*worksIndex, error) {
	wb, ok, err := budgetdata.WorksFor(fy)
	if err != nil || !ok {
		return nil, err
	}
	worksIdxMu.Lock()
	defer worksIdxMu.Unlock()
	if idx := worksIdx[wb]; idx != nil {
		return idx, nil
	}
	idx := buildWorksIndex(wb)
	worksIdx[wb] = idx
	return idx, nil
}

func buildWorksIndex(wb *budgetdata.WorksBooks) *worksIndex {
	idx := &worksIndex{fiscalYear: wb.FiscalYear, columns: wb.Columns}
	titles := map[string]string{}
	for _, h := range wb.Heads {
		titles[h.Key] = h.Title
	}
	byPub := map[string]*WorksBookSummary{}
	for _, p := range wb.Publications {
		s := &WorksBookSummary{Publication: p.Publication, DepartmentSlug: p.Department, Title: p.Title, SourceURL: p.URL,
			Values: map[string]float64{}}
		for _, c := range wb.Columns {
			s.Values[c.Key] = 0
		}
		byPub[p.Publication] = s
	}
	for _, h := range wb.Heads {
		s := byPub[h.Publication]
		if s == nil {
			continue
		}
		s.Heads++
		if h.Reconciles {
			s.HeadsReconciled++
			continue
		}
		d := WorksHeadDifference{Publication: h.Publication, Head: h.Head, Title: h.Title, Page: h.LastPage,
			PageURL: pageURL(s.SourceURL, h.LastPage), Difference: map[string]float64{}, Values: map[string]float64{}}
		for k, v := range h.Difference {
			d.Difference[k] = crore(v)
		}
		for k, v := range h.DifferenceValues {
			d.Values[k] = crore(v)
		}
		idx.differences = append(idx.differences, d)
	}
	for _, l := range wb.Works {
		s := byPub[l.Publication]
		if s == nil {
			continue
		}
		line := BudgetWorkLine{
			ID: l.ID, Publication: l.Publication, DepartmentSlug: l.DepartmentSlug, Demand: l.Demand, Head: l.Head,
			HeadTitle: titles[l.HeadKey], Serial: l.Serial, Code: l.Code, Title: l.Title, TitleFromHead: l.TitleFromHead,
			Group: l.Group, Division: l.Division, Districts: l.Districts, DistrictBasis: l.DistrictBasis,
			Sanction: l.Sanction, Sanctioned: crorePtr(l.ASAmount), Kind: l.Kind, Page: l.Page,
			PageURL: pageURL(s.SourceURL, l.Page), WorkAmountsCr: amountsCr(l.WorkAmounts),
			ElectricalDivision: l.ElectricalDivision,
		}
		if line.Districts == nil {
			line.Districts = []string{}
		}
		if l.Electrical != nil {
			e := amountsCr(*l.Electrical)
			line.Electrical = &e
		}
		idx.lines = append(idx.lines, line)
		idx.search = append(idx.search, strings.ToLower(strings.Join([]string{
			l.Title, l.Group, l.Division, l.Sanction, l.Code, l.Head, titles[l.HeadKey], strings.Join(l.Districts, " "),
		}, " ")))
		s.Works++
		s.Estimate += val0(line.Estimate)
		s.SpentTo2025 += val0(line.SpentTo2025)
		s.RE2025 += val0(line.RE2025)
		s.IBE2026 += val0(line.IBE2026)
		s.RBE2026 += val0(line.RBE2026)
		for k, v := range line.Values {
			s.Values[k] += val0(v)
		}
	}
	for _, p := range wb.Publications {
		idx.books = append(idx.books, *byPub[p.Publication])
	}
	return idx
}

// worksQuery is the list filter; every field is optional.
type worksQuery struct {
	publication, district, department, q, sort string
	offset, limit                              int
}

func (idx *worksIndex) filter(f worksQuery, withDistrict bool) []int {
	words := strings.Fields(strings.ToLower(f.q))
	out := []int{}
	for i, l := range idx.lines {
		if f.publication != "" && l.Publication != f.publication {
			continue
		}
		if f.department != "" && l.DepartmentSlug != f.department {
			continue
		}
		if withDistrict && f.district != "" {
			found := false
			for _, d := range l.Districts {
				found = found || d == f.district
			}
			if !found {
				continue
			}
		}
		ok := true
		for _, w := range words {
			if !strings.Contains(idx.search[i], w) {
				ok = false
				break
			}
		}
		if ok {
			out = append(out, i)
		}
	}
	return out
}

// sortColumn maps a sort parameter to a column key: estimate, spent (spend
// to date), re (the revised estimate) and rbe, the default, which is the
// book's own budget column (its last; RBE 2026-27, or BE in a normal year).
func (idx *worksIndex) sortColumn(by string) string {
	stage := map[string]string{"estimate": budgetdata.StageEstimate, "spent": budgetdata.StageSpentToDate, "re": budgetdata.StageRE}[by]
	for _, c := range idx.columns {
		if stage != "" && c.Stage == stage {
			return c.Key
		}
	}
	if len(idx.columns) == 0 {
		return ""
	}
	return idx.columns[len(idx.columns)-1].Key
}

func (idx *worksIndex) sorted(ids []int, by string) {
	col := idx.sortColumn(by)
	key := func(l BudgetWorkLine) float64 { return val0(l.Values[col]) }
	if by == "book" {
		return // book order: publication, then page
	}
	sort.SliceStable(ids, func(a, b int) bool { return key(idx.lines[ids[a]]) > key(idx.lines[ids[b]]) })
}

func (idx *worksIndex) districtCounts(ids []int) []WorksDistrictCount {
	m := map[string]*WorksDistrictCount{}
	for _, i := range ids {
		l := idx.lines[i]
		for _, d := range l.Districts {
			c := m[d]
			if c == nil {
				c = &WorksDistrictCount{Slug: d, Values: map[string]float64{}}
				m[d] = c
			}
			c.Works++
			c.RBE2026 += val0(l.RBE2026)
			// From the 2026-27 file the named field is the headline column;
			// in a later year it is left 0 and values carries the figures.
			for k, v := range l.Values {
				c.Values[k] += val0(v)
			}
		}
	}
	out := make([]WorksDistrictCount, 0, len(m))
	for _, c := range m {
		out = append(out, *c)
	}
	sort.Slice(out, func(a, b int) bool { return out[a].Slug < out[b].Slug })
	return out
}

func (idx *worksIndex) differencesFor(pub string) []WorksHeadDifference {
	out := []WorksHeadDifference{}
	for _, d := range idx.differences {
		if pub == "" || d.Publication == pub {
			out = append(out, d)
		}
	}
	return out
}

// worksBooksPage builds the paged list of one year's works books (nil when
// the year has none).
func worksBooksPage(fy string, f worksQuery) (*WorksBooksPage, error) {
	idx, err := loadWorksIndex(fy)
	if err != nil || idx == nil {
		return nil, err
	}
	if f.limit <= 0 || f.limit > 100 {
		f.limit = 25
	}
	if f.offset < 0 {
		f.offset = 0
	}
	ids := idx.filter(f, true)
	idx.sorted(ids, f.sort)
	page := &WorksBooksPage{
		FiscalYear: idx.fiscalYear, Books: idx.books, Differences: idx.differencesFor(f.publication),
		Districts: idx.districtCounts(idx.filter(f, false)), Total: len(ids), Offset: f.offset, Limit: f.limit,
		Items: []BudgetWorkLine{}, Columns: idx.columns,
	}
	for i := f.offset; i < len(ids) && i < f.offset+f.limit; i++ {
		page.Items = append(page.Items, idx.lines[ids[i]])
	}
	return page, nil
}

// departmentWorks returns the department's works book summary (nil when the
// department publishes none or the year has no book on file).
func departmentWorks(fy, slug string) (*DepartmentWorks, error) {
	idx, err := loadWorksIndex(fy)
	if err != nil || idx == nil {
		return nil, err
	}
	for _, b := range idx.books {
		if b.DepartmentSlug != slug {
			continue
		}
		ids := idx.filter(worksQuery{publication: b.Publication}, true)
		idx.sorted(ids, "rbe")
		out := &DepartmentWorks{Book: b, Top: []BudgetWorkLine{}, Differences: idx.differencesFor(b.Publication),
			Districts: len(idx.districtCounts(ids)), Columns: idx.columns}
		for i := 0; i < len(ids) && i < 8; i++ {
			out.Top = append(out.Top, idx.lines[ids[i]])
		}
		return out, nil
	}
	return nil, nil
}

// WorksBooks handles GET /budget/works-books?year=&publication=&district=&q=&sort=&offset=&limit=.
// year defaults to the current budget year's books (else the latest earlier
// edition); a year with no published works books is 404.
func (h *BudgetTransparencyHandler) WorksBooks(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	f := worksQuery{
		publication: strings.TrimSpace(q.Get("publication")), district: strings.TrimSpace(q.Get("district")),
		department: strings.TrimSpace(q.Get("department")), q: strings.TrimSpace(q.Get("q")), sort: q.Get("sort"),
	}
	f.offset, _ = strconv.Atoi(q.Get("offset"))
	f.limit, _ = strconv.Atoi(q.Get("limit"))
	if r := []rune(f.q); len(r) > 200 {
		f.q = string(r[:200])
	}
	years, err := budgetdata.WorksYears()
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not load works books")
		return
	}
	fy, ok, err := editionForRequest(r, h.budget, years)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not load works books")
		return
	}
	if !ok {
		httputil.WriteError(w, http.StatusNotFound, "no works books for this year")
		return
	}
	page, err := worksBooksPage(fy, f)
	if err != nil || page == nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not load works books")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, page)
}
