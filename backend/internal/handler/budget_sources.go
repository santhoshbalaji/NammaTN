package handler

// Budget sources & downloads (D9): one index of every official document behind
// the Budget & Spending figures, statewide or for one department, and a CSV
// download of each dataset NammaTN shows. Every CSV row carries the link (and
// page, where the source is a PDF) it was read from.

import (
	"bytes"
	"context"
	"encoding/csv"
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"

	"nammatn/backend/internal/budgetdata"
	"nammatn/backend/internal/budgetyear"
	"nammatn/backend/internal/httputil"
	"nammatn/backend/internal/store"
)

// SourceDocument is one official document. Kind, Use and Publisher are codes
// the client labels (and translates).
type SourceDocument struct {
	Key       string `json:"key"`
	Title     string `json:"title"`
	Kind      string `json:"kind"`      // budget | demand-book | works-book | budget-publication | appropriation-accounts | finance-accounts | monthly-accounts | audit-report | policy-note
	Publisher string `json:"publisher"` // finance-dept | cag | department
	Year      string `json:"year"`
	URL       string `json:"url"`
	// Use says what NammaTN shows from it; "reference" means it is linked only.
	Use             string   `json:"use"`
	Figures         bool     `json:"figures"`
	DepartmentSlugs []string `json:"departmentSlugs"`
}

// DownloadDataset is one CSV NammaTN offers.
type DownloadDataset struct {
	Key       string `json:"key"`
	Edition   string `json:"edition"`
	Unit      string `json:"unit"`
	Publisher string `json:"publisher"`
	SourceURL string `json:"sourceUrl"`
	Rows      int    `json:"rows"`
	// Path is the API path of the CSV, relative to the API base.
	Path string `json:"path"`
}

// BudgetSourceIndex is GET /budget/source-index.
type BudgetSourceIndex struct {
	Department string            `json:"department,omitempty"`
	FiscalYear string            `json:"fiscalYear"`
	Documents  []SourceDocument  `json:"documents"`
	Datasets   []DownloadDataset `json:"datasets"`
}

// csvTable is one dataset ready to write.
type csvTable struct {
	edition, unit, publisher, source string
	header                           []string
	rows                             [][]string
}

type datasetBuilder func(ctx context.Context, h *DepartmentBudgetHandler, fy, slug string) (*csvTable, error)

// datasetOrder is the order datasets are listed in.
var datasetOrder = []string{
	"department-allocations", "demand-books", "audited-grants", "central-funds",
	"central-estimates", "central-direct-transfers", "state-comparison", "jjm-districts", "jjm-years", "wdc-pmksy-districts", "wdc-pmksy-years",
	"works", "audit-findings", "policy-note-tables", "monthly-actuals", "sources",
}

// statewideOnly datasets have no department rows.
var statewideOnly = map[string]bool{"monthly-actuals": true, "state-comparison": true}

func (h *DepartmentBudgetHandler) builders() map[string]datasetBuilder {
	return map[string]datasetBuilder{
		"department-allocations":   csvAllocations,
		"demand-books":             csvDemandBooks,
		"audited-grants":           csvAuditedGrants,
		"central-funds":            csvCentralFunds,
		"central-estimates":        csvCentralEstimates,
		"central-direct-transfers": csvCentralDirect,
		"state-comparison":         csvStateComparison,
		"jjm-districts":            csvJJMDistricts,
		"jjm-years":                csvJJMYears,
		"wdc-pmksy-districts":      csvWDCDistricts,
		"wdc-pmksy-years":          csvWDCYears,
		"works":                    csvWorks,
		"audit-findings":           csvAuditFindings,
		"policy-note-tables":       csvPolicyNoteTables,
		"monthly-actuals":          csvMonthlyActuals,
		"sources":                  csvSources,
	}
}

var fiscalYearRe = regexp.MustCompile(`^\d{4}-\d{2}$`)

// publicYear resolves ?year= to a published year (a draft year is not public).
func (h *DepartmentBudgetHandler) publicYear(ctx context.Context, r *http.Request) (string, error) {
	fy := strings.TrimSpace(r.URL.Query().Get("year"))
	if fy == "" {
		return currentBudgetYear(ctx, h.budget)
	}
	if !fiscalYearRe.MatchString(fy) {
		return "", errNoSuchYear
	}
	years, err := h.budget.ListYears(ctx, false)
	if err != nil {
		return "", err
	}
	for _, y := range years {
		if y == fy {
			return fy, nil
		}
	}
	return "", errNoSuchYear
}

var errNoSuchYear = errors.New("no such published year")

// departmentParam validates ?department= against the catalogue.
func (h *DepartmentBudgetHandler) departmentParam(ctx context.Context, r *http.Request) (string, error) {
	slug := strings.TrimSpace(r.URL.Query().Get("department"))
	if slug == "" {
		return "", nil
	}
	if _, err := h.departments.GetCatalog(ctx, slug); err != nil {
		return "", err
	}
	return slug, nil
}

// SourceIndex handles GET /budget/source-index?department=&year=.
func (h *DepartmentBudgetHandler) SourceIndex(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	fy, err := h.publicYear(ctx, r)
	if err != nil {
		writeYearError(w, err)
		return
	}
	slug, err := h.departmentParam(ctx, r)
	if err != nil {
		writeDepartmentError(w, err)
		return
	}
	docs, err := h.sourceDocuments(ctx, fy)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not load budget sources")
		return
	}
	out := BudgetSourceIndex{Department: slug, FiscalYear: fy, Documents: []SourceDocument{}, Datasets: []DownloadDataset{}}
	for _, d := range docs {
		if slug == "" || containsString(d.DepartmentSlugs, slug) {
			out.Documents = append(out.Documents, d)
		}
	}
	b := h.builders()
	for _, key := range datasetOrder {
		if slug != "" && statewideOnly[key] {
			continue
		}
		t, err := b[key](ctx, h, fy, slug)
		if err != nil {
			httputil.WriteError(w, http.StatusInternalServerError, "could not load budget downloads")
			return
		}
		if slug != "" && len(t.rows) == 0 {
			continue
		}
		out.Datasets = append(out.Datasets, DownloadDataset{
			Key: key, Edition: t.edition, Unit: t.unit, Publisher: t.publisher, SourceURL: t.source,
			Rows: len(t.rows), Path: downloadPath(key, slug, fy),
		})
	}
	w.Header().Set("Cache-Control", "public, max-age=600")
	httputil.WriteJSON(w, http.StatusOK, out)
}

func downloadPath(key, slug, fy string) string {
	p := "/budget/downloads/" + key + ".csv?year=" + fy
	if slug != "" {
		p += "&department=" + slug
	}
	return p
}

// Download handles GET /budget/downloads/{file} where file is "<dataset>.csv".
func (h *DepartmentBudgetHandler) Download(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	key, ok := strings.CutSuffix(chi.URLParam(r, "file"), ".csv")
	build, known := h.builders()[key]
	if !ok || !known {
		httputil.WriteError(w, http.StatusNotFound, "no such download")
		return
	}
	fy, err := h.publicYear(ctx, r)
	if err != nil {
		writeYearError(w, err)
		return
	}
	slug, err := h.departmentParam(ctx, r)
	if err != nil {
		writeDepartmentError(w, err)
		return
	}
	if slug != "" && statewideOnly[key] {
		httputil.WriteError(w, http.StatusNotFound, "this dataset is statewide only")
		return
	}
	t, err := build(ctx, h, fy, slug)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not build the download")
		return
	}
	body, err := writeCSV(t)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not build the download")
		return
	}
	name := "nammatn-budget-" + key
	if slug != "" {
		name += "-" + slug
	}
	name += "-" + fy + ".csv"
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="`+name+`"`)
	w.Header().Set("Cache-Control", "public, max-age=600")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	_, _ = w.Write(body)
}

func writeYearError(w http.ResponseWriter, err error) {
	if errors.Is(err, errNoSuchYear) {
		httputil.WriteError(w, http.StatusNotFound, "no published budget for that year")
		return
	}
	httputil.WriteError(w, http.StatusInternalServerError, "could not load budget years")
}

func writeDepartmentError(w http.ResponseWriter, err error) {
	if errors.Is(err, pgx.ErrNoRows) {
		httputil.WriteError(w, http.StatusNotFound, "department not found")
		return
	}
	httputil.WriteError(w, http.StatusInternalServerError, "could not load department")
}

// writeCSV writes a UTF-8 CSV with a byte-order mark (so spreadsheet apps read
// ₹ and Tamil text correctly). Text cells that a spreadsheet would run as a
// formula are prefixed with an apostrophe.
func writeCSV(t *csvTable) ([]byte, error) {
	var buf bytes.Buffer
	buf.WriteString("\ufeff")
	cw := csv.NewWriter(&buf)
	if err := cw.Write(t.header); err != nil {
		return nil, err
	}
	for _, row := range t.rows {
		safe := make([]string, len(row))
		for i, c := range row {
			safe[i] = csvSafe(c)
		}
		if err := cw.Write(safe); err != nil {
			return nil, err
		}
	}
	cw.Flush()
	return buf.Bytes(), cw.Error()
}

var csvNumberRe = regexp.MustCompile(`^-?\d+(\.\d+)?$`)

func csvSafe(c string) string {
	if c == "" || csvNumberRe.MatchString(c) {
		return c
	}
	switch c[0] {
	case '=', '+', '-', '@', '\t', '\r':
		return "'" + c
	}
	return c
}

// ---- cell helpers ------------------------------------------------------------

func num(v float64) string { return strconv.FormatFloat(v, 'f', -1, 64) }

func numPtr(v *float64) string {
	if v == nil {
		return ""
	}
	return num(*v)
}

func intCell(v int) string {
	if v == 0 {
		return ""
	}
	return strconv.Itoa(v)
}

func thousandPtr(v *int64) string {
	if v == nil {
		return ""
	}
	return strconv.FormatInt(*v, 10)
}

func boolCell(b bool) string {
	if b {
		return "yes"
	}
	return "no"
}

func csvPageURL(url string, page int) string {
	if url == "" || page <= 0 {
		return url
	}
	if i := strings.Index(url, "#"); i >= 0 {
		url = url[:i]
	}
	return url + "#page=" + strconv.Itoa(page)
}

func containsString(xs []string, x string) bool {
	for _, v := range xs {
		if v == x {
			return true
		}
	}
	return false
}

func containsInt(xs []int, x int) bool {
	for _, v := range xs {
		if v == x {
			return true
		}
	}
	return false
}

// ---- datasets ----------------------------------------------------------------

// csvAllocations: the public projection of each department's allocation and
// source-linked actuals for the year (unsourced figures are not published).
func csvAllocations(ctx context.Context, h *DepartmentBudgetHandler, fy, slug string) (*csvTable, error) {
	depts, err := h.budget.ListDepartments(ctx, fy)
	if err != nil {
		return nil, err
	}
	t := &csvTable{edition: fy, unit: "INR crore", publisher: "finance-dept",
		header: []string{"fiscal_year", "department_slug", "department", "demand_no", "allocation_status",
			"allocated_revenue_cr", "allocated_capital_cr", "allocated_loans_cr", "allocated_total_cr", "allocation_source_url",
			"revised_estimate_cr", "revised_estimate_as_of", "revised_estimate_source_url", "source_linked_spent_cr"}}
	for _, d := range depts {
		if slug != "" && d.DepartmentSlug != slug {
			continue
		}
		p := store.PublicDepartmentBudget(d)
		demand := ""
		if p.DemandNo != nil {
			demand = strconv.Itoa(*p.DemandNo)
		}
		asOf := ""
		if p.AsOfDate != nil {
			asOf = *p.AsOfDate
		}
		// Spending is published only where it is source-linked; blank = not reported.
		spent := ""
		if p.SpentToDate > 0 {
			spent = num(p.SpentToDate)
		}
		t.rows = append(t.rows, []string{fy, p.DepartmentSlug, p.DepartmentName, demand, p.AllocationStatus,
			num(p.AllocatedRevenue), num(p.AllocatedCapital), num(p.AllocatedLoans), num(p.Allocated), p.SourceURL,
			numPtr(p.RevisedEstimate), asOf, p.ActualsSourceURL, spent})
	}
	if draft, err := h.budget.IsDraftYear(ctx, fy); err != nil {
		return nil, err
	} else if draft {
		t.rows = nil
	}
	return t, nil
}

// csvColumnHeaders names a book's figure columns for a CSV: "<key><suffix>"
// (accounts_2024_25_cr …). The names match the RBE 2026-27 CSVs exactly.
func csvColumnHeaders(cols []budgetdata.FigureColumn, suffix string) []string {
	out := make([]string, len(cols))
	for i, c := range cols {
		out[i] = c.Key + suffix
	}
	return out
}

// newestDemandBook is the newest edition, for the header of an empty CSV.
func newestDemandBook() (budgetdata.Book, error) { return budgetdata.DemandBooks() }

// csvDemandBooks: net expenditure by major head, as printed in the year's
// demand books (no rows for a year with no books on file).
func csvDemandBooks(_ context.Context, _ *DepartmentBudgetHandler, fy, slug string) (*csvTable, error) {
	book, ok, err := budgetdata.DemandBooksFor(fy)
	if err != nil {
		return nil, err
	}
	if !ok {
		newest, err := newestDemandBook()
		if err != nil {
			return nil, err
		}
		header := append([]string{"demand_no", "demand", "major_head", "major_head_name"}, csvColumnHeaders(newest.Columns, "_cr")...)
		return &csvTable{unit: "INR crore", publisher: "finance-dept", source: "https://financedept.tn.gov.in/en/budget-publications/",
			header: append(header, "source_url")}, nil
	}
	var demands []int
	if slug != "" {
		reg, err := budgetdata.DepartmentDocuments()
		if err != nil {
			return nil, err
		}
		set, _ := reg.Department(slug)
		demands = set.DemandNumbers
	}
	header := append([]string{"demand_no", "demand", "major_head", "major_head_name"}, csvColumnHeaders(book.Columns, "_cr")...)
	t := &csvTable{edition: book.Version + " " + book.FiscalYear, unit: "INR crore", publisher: "finance-dept",
		source: "https://financedept.tn.gov.in/en/budget-publications/",
		header: append(header, "source_url")}
	row := func(lead []string, n budgetdata.NetTotals, url string) []string {
		for _, c := range book.Columns {
			lead = append(lead, num(n.Value(c.Key)))
		}
		return append(lead, url)
	}
	for _, d := range book.Demands {
		if slug != "" && !containsInt(demands, d.DemandNo) {
			continue
		}
		for _, m := range d.MajorHeads {
			t.rows = append(t.rows, row([]string{strconv.Itoa(d.DemandNo), d.Title, m.Code, m.Name}, m.NetTotals, d.SourceURL))
		}
		t.rows = append(t.rows, row([]string{strconv.Itoa(d.DemandNo), d.Title, "TOTAL", "Net expenditure of the demand"}, d.Net, d.SourceURL))
	}
	return t, nil
}

// csvAuditedGrants: CAG Appropriation Accounts, given vs spent per grant.
func csvAuditedGrants(_ context.Context, _ *DepartmentBudgetHandler, _, slug string) (*csvTable, error) {
	var keys []string
	if slug != "" {
		reg, err := budgetdata.DepartmentDocuments()
		if err != nil {
			return nil, err
		}
		keys = reg.GrantKeysFor(slug)
		if len(keys) == 0 {
			return &csvTable{publisher: "cag", unit: "INR crore", header: auditedHeader}, nil
		}
	}
	years, err := budgetdata.AppropriationYears()
	if err != nil {
		return nil, err
	}
	// Every edition on file, newest first; the source is the latest edition
	// (each row links its own year's page).
	t := &csvTable{publisher: "cag", unit: "INR crore", header: auditedHeader}
	newest := ""
	for _, y := range years {
		acc, err := auditedAccounts(y, keys)
		if err != nil {
			return nil, err
		}
		if acc == nil {
			continue
		}
		if t.source == "" {
			t.source, newest = acc.SourceURL, acc.Year
		}
		t.edition = acc.Year
		if acc.Year != newest {
			t.edition = acc.Year + " to " + newest
		}
		for _, g := range acc.Grants {
			pct := ""
			if g.SavingPct != nil {
				pct = num(*g.SavingPct)
			}
			t.rows = append(t.rows, []string{acc.Year, g.Key, intCell(g.Number), g.Name, strings.Join(g.DepartmentSlugs, ";"),
				num(g.Provision), num(g.Actual), num(g.Saving), pct, num(g.Surrendered),
				boolCell(g.StatewideCharge), boolCell(g.NetOfRecoveries), g.PageURL})
		}
	}
	return t, nil
}

var auditedHeader = []string{"year", "grant_key", "grant_no", "grant", "department_slugs",
	"provision_cr", "actual_cr", "saving_cr", "saving_pct", "surrendered_cr",
	"statewide_charge", "net_of_recoveries", "source_page_url"}

// csvCentralFunds: Union releases per scheme (CAG Finance Accounts Vol II, Appendix V(A)).
func csvCentralFunds(_ context.Context, _ *DepartmentBudgetHandler, _, slug string) (*csvTable, error) {
	cf, err := budgetdata.CentralFundsState()
	if err != nil {
		return nil, err
	}
	t := &csvTable{edition: cf.Year, unit: "INR crore", publisher: "cag", source: cf.ReleasesURL,
		header: []string{"year", "group", "scheme", "short_name", "department_slug",
			"release_cr", "release_prev_year_cr", "not_in_pfms", "source_page_url"}}
	for _, s := range cf.Schemes {
		if slug != "" && s.DepartmentSlug != slug {
			continue
		}
		t.rows = append(t.rows, []string{cf.Year, s.Group, s.Name, s.ShortName, s.DepartmentSlug,
			num(s.Release), num(s.ReleasePrev), boolCell(s.NotInPFMS), s.PageURL})
	}
	return t, nil
}

// estimateColumnHeader names a Publication No. 60 column for the CSV
// (accounts_2024_25_thousand, revised_2025_26_thousand,
// interim_budget_2026_27_thousand, revised_budget_2026_27_thousand,
// budget_2027_28_thousand).
func estimateColumnHeader(c budgetdata.FigureColumn) string {
	prefix := map[string]string{
		budgetdata.StageAccounts: "accounts_", budgetdata.StageRE: "revised_", budgetdata.StageBE: "budget_",
		budgetdata.StageIBE: "interim_budget_", budgetdata.StageRBE: "revised_budget_",
	}[c.Stage]
	if prefix == "" {
		prefix = c.Stage + "_"
	}
	return prefix + csvYear(c.FiscalYear) + "_thousand"
}

// csvCentralEstimates: what the year's budget expects from the Union — every
// tax-share line and 1601 grant row of Publication No. 60, as printed
// (₹ thousand; no rows for a year with no edition on file).
func csvCentralEstimates(_ context.Context, _ *DepartmentBudgetHandler, fy, slug string) (*csvTable, error) {
	rows, f, ok, err := budgetdata.CentralEstimateRowsFor(fy)
	if err != nil {
		return nil, err
	}
	if !ok {
		if _, f, err = budgetdata.CentralEstimateRows(); err != nil {
			return nil, err
		}
	}
	header := []string{"kind", "level", "code", "parent_code", "name"}
	for _, c := range f.Columns {
		header = append(header, estimateColumnHeader(c))
	}
	header = append(header, "source_page_url", "demand_no", "department_slugs", "mapped_by", "mapping_basis")
	t := &csvTable{edition: f.Edition, unit: "INR thousand", publisher: "finance-dept", source: f.URL, header: header}
	if !ok {
		t.edition, t.source = "", "https://financedept.tn.gov.in/en/budget-publications/"
		return t, nil
	}
	for _, r := range rows {
		// A department keeps the grant sub-heads placed in it and the rows under them.
		if slug != "" && !containsString(r.DepartmentSlugs, slug) {
			continue
		}
		row := []string{r.Kind, r.Level, r.Code, r.Parent, r.Name}
		for i := range f.Columns {
			row = append(row, numPtr(r.Values[i]))
		}
		t.rows = append(t.rows, append(row, r.PageURL,
			intCell(r.DemandNo), strings.Join(r.DepartmentSlugs, ";"), r.MappedBy, r.Basis))
	}
	return t, nil
}

// csvCentralDirect: Union releases straight to agencies, outside the State
// budget (CAG Finance Accounts Vol II, Appendix VI; unaudited, per CAG).
func csvCentralDirect(_ context.Context, _ *DepartmentBudgetHandler, _, slug string) (*csvTable, error) {
	f, err := budgetdata.DirectTransferRows()
	if err != nil {
		return nil, err
	}
	t := &csvTable{edition: f.Year, unit: "INR lakh", publisher: "cag", source: csvPageURL(f.URL, f.FirstPage),
		header: []string{"section", "sl", "scheme", "agency",
			"release_" + csvYear(f.Year) + "_lakh", "release_" + csvYear(f.PrevYear) + "_lakh", "cag_note", "source_page_url",
			"department_slugs", "mapped_by", "mapping_basis"}}
	for _, r := range f.Rows {
		if slug != "" && !containsString(r.DepartmentSlugs, slug) {
			continue
		}
		t.rows = append(t.rows, []string{r.Section, intCell(r.Sl), r.Scheme, r.Agency,
			numPtr(r.AmountLakh), numPtr(r.AmountPrevLakh), f.Heading, csvPageURL(f.URL, r.PDFPage),
			strings.Join(r.DepartmentSlugs, ";"), r.MappedBy, r.Basis})
	}
	return t, nil
}

// csvStateComparison: every state, UT and the all-states line from RBI's
// "State Finances: A Study of Budgets", one row per year. The two deficit
// ratios are computed from RBI's rupee figures and implied GSDP; the rest are
// as RBI prints them.
func csvStateComparison(_ context.Context, _ *DepartmentBudgetHandler, _, _ string) (*csvTable, error) {
	f, err := budgetdata.StateFinancesData()
	if err != nil {
		return nil, err
	}
	t := &csvTable{edition: f.Edition, unit: "INR crore", publisher: "rbi", source: f.IndexURL,
		header: []string{"state_code", "state", "kind", "year", "stage",
			"revenue_receipts_cr", "revenue_expenditure_cr", "revenue_deficit_cr", "gross_fiscal_deficit_cr",
			"interest_payments_cr", "outstanding_liabilities_cr", "implied_gsdp_cr", "ratio_denominator",
			"gfd_pct_of_gsdp_computed", "rd_pct_of_gsdp_computed", "computed_ratio_is_approximate",
			"liabilities_pct_of_gsdp_printed", "interest_pct_of_revenue_receipts_printed",
			"committed_pct_of_revenue_expenditure_printed", "source_url"}}
	add := func(code, name, kind, denom string, raw budgetdata.StateFinancesRaw, v budgetdata.StateFinancesValues, a budgetdata.StateFinancesApprox) {
		for j, y := range f.Years {
			t.rows = append(t.rows, []string{code, name, kind, y.Key, y.Stage,
				num(raw.RevenueReceipts[j]), num(raw.RevenueExpenditure[j]), num(raw.RevenueDeficit[j]), num(raw.GrossFiscalDeficit[j]),
				num(raw.InterestPayments[j]), num(raw.OutstandingLiabilities[j]), num(raw.ImpliedGsdp[j]), denom,
				num(v.GfdGsdp[j]), num(v.RdGsdp[j]), boolCell(a.GfdGsdp[j] || a.RdGsdp[j]),
				num(v.LiabGsdp[j]), num(v.InterestRr[j]), num(v.CommittedRe[j]), f.IndexURL})
		}
	}
	for _, s := range f.States {
		add(s.Code, s.Name, s.Kind, "GSDP", s.Raw, s.Values, s.Approx)
	}
	add("ALL", f.AllStates.Name, "all", f.AllStates.Denominator, f.AllStates.Raw, f.AllStates.Values, f.AllStates.Approx)
	return t, nil
}

// csvYear turns "2024-25" into "2024_25" for a column name.
func csvYear(y string) string { return strings.ReplaceAll(y, "-", "_") }

// worksColumnHeader names a works-book column for the CSV (estimate_thousand,
// spent_to_mar_2025_thousand, re_2025_26_thousand …).
func worksColumnHeader(c budgetdata.FigureColumn) string {
	if c.Stage == budgetdata.StageSpentToDate {
		if start, err := budgetyear.Parse(c.FiscalYear); err == nil {
			return fmt.Sprintf("spent_to_mar_%d_thousand", start+1)
		}
	}
	return c.Key + "_thousand"
}

// csvWorks: every work in the year's PWD, Highways and WRD works books, as
// printed (no rows for a year with no works books on file).
func csvWorks(_ context.Context, _ *DepartmentBudgetHandler, fy, slug string) (*csvTable, error) {
	wb, ok, err := budgetdata.WorksFor(fy)
	if err != nil {
		return nil, err
	}
	empty := !ok
	if empty {
		if wb, err = budgetdata.Works(); err != nil {
			return nil, err
		}
	}
	urls := map[string]string{}
	for _, p := range wb.Publications {
		urls[p.Publication] = p.URL
	}
	header := []string{"id", "publication", "department_slug", "demand_no", "head", "sub_head", "serial", "code", "title",
		"group", "division", "districts", "district_basis", "sanction", "admin_sanction_thousand", "kind"}
	for _, c := range wb.Columns {
		header = append(header, worksColumnHeader(c))
	}
	t := &csvTable{edition: strings.ToUpper(wb.HeadlineColumn().Stage) + " " + wb.FiscalYear, unit: "INR thousand", publisher: "finance-dept",
		source: "https://financedept.tn.gov.in/en/budget-publications/",
		header: append(header, "source_page_url")}
	if empty {
		t.edition = ""
		return t, nil
	}
	for _, w := range wb.Works {
		if slug != "" && w.DepartmentSlug != slug {
			continue
		}
		row := []string{w.ID, w.Publication, w.DepartmentSlug, intCell(w.Demand), w.Head, w.SubHead,
			intCell(w.Serial), w.Code, w.Title, w.Group, w.Division, strings.Join(w.Districts, ";"), w.DistrictBasis,
			w.Sanction, thousandPtr(w.ASAmount), w.Kind}
		for _, c := range wb.Columns {
			row = append(row, thousandPtr(w.Values[c.Key]))
		}
		t.rows = append(t.rows, append(row, csvPageURL(urls[w.Publication], w.Page)))
	}
	return t, nil
}

// csvAuditFindings: CAG audit findings, verbatim: the compliance audit
// paragraphs with CAG's summary, and CAG's recommendations, conclusions and
// revenue-report overview findings (the kind column says which).
func csvAuditFindings(_ context.Context, _ *DepartmentBudgetHandler, _, slug string) (*csvTable, error) {
	file, err := budgetdata.AuditFindings()
	if err != nil {
		return nil, err
	}
	reg, err := budgetdata.DepartmentDocuments()
	if err != nil {
		return nil, err
	}
	meta := map[string]budgetdata.AuditReport{}
	for _, r := range reg.AuditReports {
		meta[r.ID] = r
	}
	t := &csvTable{edition: "2020-2026", unit: "INR crore", publisher: "cag",
		header: []string{"report_id", "report_number", "report_title", "tabled_date", "kind", "para", "section", "chapter",
			"title", "department", "department_slugs", "amounts_cr", "cag_summary", "ref_paras", "read_from",
			"ref_page_url", "source_page_url"}}
	for _, rep := range file.Reports {
		m := meta[rep.ReportID]
		for _, f := range rep.Findings {
			if slug != "" && !containsString(f.DepartmentSlugs, slug) {
				continue
			}
			amounts := make([]string, len(f.AmountsCr))
			for i, a := range f.AmountsCr {
				amounts[i] = num(a)
			}
			readFrom := "text layer"
			if rep.Scanned {
				readFrom = "OCR of the scanned report, checked against the page image"
			}
			refURL := ""
			if f.RefPDFPage > 0 {
				refURL = csvPageURL(m.PDFURL, f.RefPDFPage)
			}
			t.rows = append(t.rows, []string{rep.ReportID, m.ReportNumber, m.Title, m.TabledDate, f.KindOrDefault(), f.Para,
				f.Section, f.Chapter, f.Title, f.Department, strings.Join(f.DepartmentSlugs, ";"), strings.Join(amounts, ";"),
				f.Summary, strings.Join(f.RefParas, ";"), readFrom, refURL, csvPageURL(m.PDFURL, f.PDFPage)})
		}
	}
	return t, nil
}

// csvPolicyNoteTables: staff-approved Policy Note tables, one cell per row.
func csvPolicyNoteTables(ctx context.Context, h *DepartmentBudgetHandler, fy, slug string) (*csvTable, error) {
	t := &csvTable{edition: fy, unit: "as printed", publisher: "department",
		header: []string{"table_id", "department_slug", "note_year", "table", "unit", "period", "scope",
			"row", "column", "value", "source_page_url"}}
	if h.policyNotes == nil {
		return t, nil
	}
	tables, err := h.policyNotes.ApprovedForYear(ctx, slug, fy)
	if err != nil {
		return nil, err
	}
	for _, tb := range tables {
		for ri, row := range tb.Rows {
			for ci, cell := range row {
				col := ""
				if ci < len(tb.Columns) {
					col = tb.Columns[ci]
				}
				t.rows = append(t.rows, []string{strconv.FormatInt(tb.ID, 10), tb.DepartmentSlug, tb.NoteYear, tb.Title,
					tb.Unit, tb.Period, tb.Scope, strconv.Itoa(ri + 1), col, cell, csvPageURL(tb.NoteURL, tb.PDFPage)})
			}
		}
	}
	return t, nil
}

// csvMonthlyActuals: CAG Monthly Key Indicators for the year (statewide only).
func csvMonthlyActuals(ctx context.Context, h *DepartmentBudgetHandler, fy, _ string) (*csvTable, error) {
	t := &csvTable{edition: fy, unit: "INR crore", publisher: "cag",
		header: []string{"fiscal_year", "month", "indicator", "label", "budget_estimate_cr", "actual_cr",
			"pct_of_budget", "prev_year_pct", "source_url"}}
	m, err := h.transparency.MonthlyActuals(ctx, fy)
	if err != nil {
		return nil, err
	}
	if m == nil {
		return t, nil
	}
	t.source = m.ListingURL
	for _, mo := range m.Months {
		for _, ind := range mo.Indicators {
			t.rows = append(t.rows, []string{fy, mo.Month, ind.Key, ind.Label, num(ind.BudgetEstimate),
				numPtr(ind.Actual), numPtr(ind.PctOfBudget), numPtr(ind.PrevYearPct), mo.SourceURL})
		}
	}
	return t, nil
}

// csvSources: the document index itself.
func csvSources(ctx context.Context, h *DepartmentBudgetHandler, fy, slug string) (*csvTable, error) {
	docs, err := h.sourceDocuments(ctx, fy)
	if err != nil {
		return nil, err
	}
	t := &csvTable{edition: fy, unit: "", publisher: "nammatn",
		header: []string{"kind", "publisher", "year", "title", "figures_shown_on_nammatn", "used_for", "department_slugs", "url"}}
	for _, d := range docs {
		if slug != "" && !containsString(d.DepartmentSlugs, slug) {
			continue
		}
		t.rows = append(t.rows, []string{d.Kind, d.Publisher, d.Year, d.Title, boolCell(d.Figures), d.Use,
			strings.Join(d.DepartmentSlugs, ";"), d.URL})
	}
	return t, nil
}

// ---- document index ------------------------------------------------------------

// sourceDocuments lists every official document behind the budget pages.
func (h *DepartmentBudgetHandler) sourceDocuments(ctx context.Context, fy string) ([]SourceDocument, error) {
	reg, err := budgetdata.DepartmentDocuments()
	if err != nil {
		return nil, err
	}
	docs := []SourceDocument{}

	// The year's budget document (Citizen Budget / budget highlights).
	statuses, err := h.budget.ListYearStatuses(ctx)
	if err != nil {
		return nil, err
	}
	for _, s := range statuses {
		if s.Status != "published" || s.SourceURL == "" {
			continue
		}
		docs = append(docs, SourceDocument{Key: "budget-" + s.FiscalYear, Title: "Tamil Nadu Budget " + s.FiscalYear,
			Kind: "budget", Publisher: "finance-dept", Year: s.FiscalYear, URL: s.SourceURL, Use: "state-position", Figures: true,
			DepartmentSlugs: []string{}})
	}

	// Finance Department budget publications (demand books, works books, memoranda …).
	demandOwners := map[int][]string{}
	for _, d := range reg.Departments {
		for _, n := range d.DemandNumbers {
			demandOwners[n] = append(demandOwners[n], d.Slug)
		}
	}
	worksYears, err := budgetdata.WorksYears()
	if err != nil {
		return nil, err
	}
	worksYear, err := closestPublicEdition(ctx, h.budget, worksYears, fy)
	if err != nil {
		return nil, err
	}
	works, _, err := budgetdata.WorksFor(worksYear)
	if err != nil {
		return nil, err
	}
	if works == nil {
		if works, err = budgetdata.Works(); err != nil {
			return nil, err
		}
	}
	worksOwner := map[string]string{}
	for _, p := range works.Publications {
		worksOwner[p.Publication] = p.Department
	}
	// Publications the Union-transfer estimates are read from (Pub 60, and
	// Pub 62 for the two tax heads Pub 60 has no line for).
	estYears, err := budgetdata.CentralEstimateYears()
	if err != nil {
		return nil, err
	}
	estYear, err := closestPublicEdition(ctx, h.budget, estYears, fy)
	if err != nil {
		return nil, err
	}
	estRows, _, _, err := budgetdata.CentralEstimateRowsFor(estYear)
	if err != nil {
		return nil, err
	}
	estimateDocs := map[string]bool{}
	for _, r := range estRows {
		u, _, _ := strings.Cut(r.PageURL, "#")
		estimateDocs[u] = true
	}
	pubs, err := h.transparency.ListSources(ctx, "", "")
	if err != nil {
		return nil, err
	}
	for _, p := range pubs {
		d := SourceDocument{Key: fmt.Sprintf("pub-%s-%s-%s", p.FiscalYear, p.Version, p.PublicationNo), Title: p.Title,
			Kind: "budget-publication", Publisher: "finance-dept", Year: strings.TrimSpace(p.Version + " " + p.FiscalYear),
			URL: p.SourceURL, Use: "reference", DepartmentSlugs: []string{}}
		switch p.Category {
		case "Demand book":
			d.Kind, d.Use, d.Figures = "demand-book", "allocations", true
			if n, err := strconv.Atoi(p.PublicationNo); err == nil {
				d.Title = fmt.Sprintf("Demand No. %d: %s", n, p.Title)
				d.DepartmentSlugs = append(d.DepartmentSlugs, demandOwners[n]...)
			}
		case "Works book":
			d.Kind, d.Use, d.Figures = "works-book", "works", true
			if s, ok := worksOwner[p.PublicationNo]; ok {
				d.DepartmentSlugs = append(d.DepartmentSlugs, s)
			}
		}
		if d.Kind == "budget-publication" && estimateDocs[p.SourceURL] {
			d.Use, d.Figures = "central-funds", true
		}
		if d.Kind == "budget-publication" && p.PublicationNo != "" && !strings.HasPrefix(p.PublicationNo, "Ref") && !strings.HasPrefix(p.PublicationNo, "IBE") {
			d.Title = "Publication No. " + p.PublicationNo + ": " + p.Title
		}
		docs = append(docs, d)
	}

	// CAG Appropriation Accounts.
	snapYears, err := budgetdata.AppropriationYears()
	if err != nil {
		return nil, err
	}
	grantOwners := []string{}
	for _, d := range reg.Departments {
		if len(d.CAGGrantNumbers) > 0 {
			grantOwners = append(grantOwners, d.Slug)
		}
	}
	for _, e := range reg.AppropriationAccounts.Editions {
		figures := containsString(snapYears, e.Year)
		use := "reference"
		if figures {
			use = "audited"
		}
		docs = append(docs, SourceDocument{Key: "appropriation-" + e.Year, Title: "Appropriation Accounts " + e.Year,
			Kind: "appropriation-accounts", Publisher: "cag", Year: e.Year, URL: e.URL, Use: use, Figures: figures,
			DepartmentSlugs: append([]string{}, grantOwners...)})
	}

	// CAG Finance Accounts (central funds).
	cf, err := budgetdata.CentralFundsState()
	if err != nil {
		return nil, err
	}
	cfOwners := []string{}
	for _, s := range cf.Schemes {
		if s.DepartmentSlug != "" && !containsString(cfOwners, s.DepartmentSlug) {
			cfOwners = append(cfOwners, s.DepartmentSlug)
		}
	}
	sort.Strings(cfOwners)
	stripPage := func(u string) string {
		if i := strings.Index(u, "#"); i >= 0 {
			return u[:i]
		}
		return u
	}
	docs = append(docs,
		SourceDocument{Key: "finance-accounts-1-" + cf.Year, Title: "Finance Accounts " + cf.Year + ", Volume I",
			Kind: "finance-accounts", Publisher: "cag", Year: cf.Year, URL: stripPage(cf.ReceiptsURL), Use: "central-funds", Figures: true,
			DepartmentSlugs: []string{}},
		SourceDocument{Key: "finance-accounts-2-" + cf.Year, Title: "Finance Accounts " + cf.Year + ", Volume II",
			Kind: "finance-accounts", Publisher: "cag", Year: cf.Year, URL: stripPage(cf.ReleasesURL), Use: "central-funds", Figures: true,
			DepartmentSlugs: cfOwners})

	// RBI's study of state budgets (every state next to Tamil Nadu).
	sf, err := budgetdata.StateFinancesData()
	if err != nil {
		return nil, err
	}
	docs = append(docs, SourceDocument{Key: "rbi-state-finances-" + sf.Edition, Title: sf.Title,
		Kind: "state-finances", Publisher: "rbi", Year: sf.Edition, URL: sf.IndexURL, Use: "state-comparison", Figures: true,
		DepartmentSlugs: []string{}})

	// CAG Monthly Key Indicators.
	if m, err := h.transparency.MonthlyActuals(ctx, fy); err != nil {
		return nil, err
	} else if m != nil && m.ListingURL != "" {
		docs = append(docs, SourceDocument{Key: "monthly-" + fy, Title: "Monthly Key Indicators " + fy,
			Kind: "monthly-accounts", Publisher: "cag", Year: fy, URL: m.ListingURL, Use: "monthly", Figures: true,
			DepartmentSlugs: []string{}})
	}

	// CAG audit reports.
	findings, err := budgetdata.AuditFindings()
	if err != nil {
		return nil, err
	}
	withFindings := map[string]bool{}
	for _, r := range findings.Reports {
		if len(r.Findings) > 0 {
			withFindings[r.ReportID] = true
		}
	}
	for _, a := range reg.AuditReports {
		url := a.PDFURL
		if url == "" {
			url = a.URL
		}
		use := "reference"
		if withFindings[a.ID] {
			use = "audit-findings"
		}
		title := a.Title
		if a.ReportNumber != "" {
			title = a.ReportNumber + ": " + a.Title
		}
		docs = append(docs, SourceDocument{Key: "cag-report-" + a.ID, Title: title, Kind: "audit-report", Publisher: "cag",
			Year: strconv.Itoa(a.ReportYear), URL: url, Use: use, Figures: withFindings[a.ID],
			DepartmentSlugs: append([]string{}, a.DepartmentSlugs...)})
	}

	// Policy Notes, titled with the department's name.
	names := map[string]string{}
	if cat, err := h.departments.ListCatalog(ctx); err != nil {
		return nil, err
	} else {
		for _, c := range cat {
			names[c.ID] = c.Name
		}
	}
	approvedNotes := map[string]bool{}
	if h.policyNotes != nil {
		tables, err := h.policyNotes.List(ctx, "approved", "")
		if err != nil {
			return nil, err
		}
		for _, t := range tables {
			approvedNotes[t.NoteURL] = true
		}
	}
	// A note can cover two departments (one document, merged) and a
	// department can have several notes (told apart by their file code).
	notesPer := map[string]int{}
	for _, d := range reg.Departments {
		for _, p := range d.PolicyNotes {
			notesPer[d.Slug+"|"+p.Year]++
		}
	}
	noteAt := map[string]int{}
	for _, d := range reg.Departments {
		for _, p := range d.PolicyNotes {
			if i, ok := noteAt[p.URL]; ok {
				docs[i].DepartmentSlugs = append(docs[i].DepartmentSlugs, d.Slug)
				if n := names[d.Slug]; n != "" && !strings.Contains(docs[i].Title, n) {
					docs[i].Title += " / " + n
				}
				continue
			}
			use := "reference"
			if approvedNotes[p.URL] {
				use = "policy-note-tables"
			}
			title := strings.TrimSuffix("Policy Note "+p.Year+": "+names[d.Slug], ": ")
			if notesPer[d.Slug+"|"+p.Year] > 1 {
				title += " (" + budgetdata.PolicyNoteCode(p.URL) + ")"
			}
			noteAt[p.URL] = len(docs)
			docs = append(docs, SourceDocument{Key: "policy-note-" + budgetdata.PolicyNoteCode(p.URL) + "-" + p.Year, Title: title,
				Kind: "policy-note", Publisher: "department", Year: p.Year, URL: p.URL, Use: use, Figures: approvedNotes[p.URL],
				DepartmentSlugs: []string{d.Slug}})
		}
	}
	return docs, nil
}
