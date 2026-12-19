package budgetdata

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"sync"
)

// cag_audit_findings.json holds the compliance audit paragraphs of the CAG
// reports on Tamil Nadu that carry CAG's boxed summary: the paragraph number
// and title, the department heading it is printed under, its PDF page and the
// summary as printed. Produced by scripts/cag-findings/extract_findings.py,
// which checks that every summary is on the page it cites.
//
// The same file holds three more kinds of verbatim text, added by
// scripts/cag-findings/extract_more.py with the same page check: CAG's
// recommendations, the conclusions that close a performance audit's chapters
// and the Overview findings of revenue reports (see the Kind constants).
//
//go:embed cag_audit_findings.json
var auditFindingsJSON []byte

// The kinds of text a finding row carries. Rows without a kind are audit
// paragraphs.
const (
	// KindParagraph is a compliance audit paragraph with CAG's boxed summary.
	KindParagraph = "paragraph"
	// KindRecommendation is one of CAG's recommendations: a chapter-end list
	// item, a boxed "Recommendation N" or a State Finances recommendation.
	// The reports do not say whether the Government accepted it.
	KindRecommendation = "recommendation"
	// KindConclusion is the conclusion that closes a performance audit's chapter.
	KindConclusion = "conclusion"
	// KindOverview is a bullet of a revenue report's Overview, which ends with
	// the number of the paragraph it summarises.
	KindOverview = "overview"
)

// AuditFindingLine is one audit paragraph, recommendation, conclusion or
// overview finding as read from the report.
type AuditFindingLine struct {
	Kind            string    `json:"kind,omitempty"`
	Para            string    `json:"para"`
	Title           string    `json:"title"`
	Section         string    `json:"section,omitempty"`
	Chapter         string    `json:"chapter,omitempty"`
	Department      string    `json:"department"`
	DepartmentSlugs []string  `json:"departmentSlugs"`
	PDFPage         int       `json:"pdfPage"`
	PDFPageEnd      int       `json:"pdfPageEnd,omitempty"`
	Summary         string    `json:"summary"`
	AmountsCr       []float64 `json:"amountsCr"`
	// RefParas are the paragraph numbers an overview finding (or a State
	// Finances recommendation) names; RefPDFPage is the page of the first.
	RefParas   []string `json:"refParas,omitempty"`
	RefPDFPage int      `json:"refPdfPage,omitempty"`
}

// KindOrDefault is the row's kind, "paragraph" when the file names none.
func (l AuditFindingLine) KindOrDefault() string {
	if l.Kind == "" {
		return KindParagraph
	}
	return l.Kind
}

// AuditFindingsReport is the findings read from one report.
type AuditFindingsReport struct {
	ReportID string `json:"reportId"`
	// Scanned reports have no usable text layer: their summaries were read
	// by OCR (two agreeing passes) and checked against the page image.
	Scanned  bool               `json:"scanned,omitempty"`
	Findings []AuditFindingLine `json:"findings"`
}

// AuditFindingsFile is the embedded file.
type AuditFindingsFile struct {
	Note    string                `json:"note"`
	Reports []AuditFindingsReport `json:"reports"`
}

// AuditFinding is one finding with the report it comes from, as served.
type AuditFinding struct {
	ReportID     string `json:"reportId"`
	ReportNumber string `json:"reportNumber"`
	ReportTitle  string `json:"reportTitle"`
	TabledDate   string `json:"tabledDate"`
	// ReportType is the registry's description of the report ("Performance",
	// "State Finances", "Compliance, revenue", ...).
	ReportType string `json:"reportType"`
	// Kind is "paragraph", "recommendation", "conclusion" or "overview".
	Kind string `json:"kind"`
	// Para is the paragraph or section number in the report, e.g. 3.2.1;
	// empty for a boxed "Recommendation N".
	Para  string `json:"para"`
	Title string `json:"title"`
	// Section is the printed heading of a recommendation, conclusion or
	// overview finding ("2.7 Recommendations", "Recommendation 5",
	// "III Stamp Duty and Registration Fee"); empty for a paragraph.
	Section string `json:"section"`
	// Chapter is the printed chapter (or, in a report that holds several
	// audits, the audit) the text belongs to.
	Chapter string `json:"chapter"`
	// Department is the department heading the paragraph is printed under,
	// as printed (a paragraph can cover two departments).
	Department string `json:"department"`
	PDFPage    int    `json:"pdfPage"`
	// PageURL opens the report PDF at the finding.
	PageURL string `json:"pageUrl"`
	// RefParas are the paragraph numbers an overview finding refers to, and
	// RefPageURL opens the PDF at the first of them.
	RefParas   []string  `json:"refParas"`
	RefPageURL string    `json:"refPageUrl"`
	Summary    string    `json:"summary"`
	AmountsCr  []float64 `json:"amountsCr"`
	// Scanned: the report is a scan; the summary was read by OCR and
	// checked against the page image.
	Scanned bool `json:"scanned"`
}

var (
	findingsOnce sync.Once
	findings     AuditFindingsFile
	findingsErr  error
)

// AuditFindings returns the embedded findings file.
func AuditFindings() (AuditFindingsFile, error) {
	findingsOnce.Do(func() {
		if err := json.Unmarshal(auditFindingsJSON, &findings); err != nil {
			findingsErr = fmt.Errorf("decode audit findings: %w", err)
			return
		}
		if len(findings.Reports) == 0 {
			findingsErr = fmt.Errorf("audit findings: empty file")
		}
	})
	return findings, findingsErr
}

// AuditFindingsFor returns the findings that name a department, newest
// report first and in report order within a report.
func AuditFindingsFor(slug string) ([]AuditFinding, error) {
	file, err := AuditFindings()
	if err != nil {
		return nil, err
	}
	reg, err := DepartmentDocuments()
	if err != nil {
		return nil, err
	}
	meta := make(map[string]AuditReport, len(reg.AuditReports))
	for _, r := range reg.AuditReports {
		meta[r.ID] = r
	}
	out := []AuditFinding{}
	for _, rep := range file.Reports {
		m, ok := meta[rep.ReportID]
		if !ok {
			return nil, fmt.Errorf("audit findings: report %s is not in the registry", rep.ReportID)
		}
		for _, f := range rep.Findings {
			if !contains(f.DepartmentSlugs, slug) {
				continue
			}
			refURL := ""
			if f.RefPDFPage > 0 {
				refURL = m.PDFURL + "#page=" + strconv.Itoa(f.RefPDFPage)
			}
			out = append(out, AuditFinding{
				ReportID:     rep.ReportID,
				ReportNumber: m.ReportNumber,
				ReportTitle:  m.Title,
				ReportType:   m.Type,
				TabledDate:   m.TabledDate,
				Kind:         f.KindOrDefault(),
				Para:         f.Para,
				Title:        f.Title,
				Section:      f.Section,
				Chapter:      f.Chapter,
				Department:   f.Department,
				PDFPage:      f.PDFPage,
				PageURL:      m.PDFURL + "#page=" + strconv.Itoa(f.PDFPage),
				RefParas:     append([]string{}, f.RefParas...),
				RefPageURL:   refURL,
				Summary:      f.Summary,
				AmountsCr:    append([]float64{}, f.AmountsCr...),
				Scanned:      rep.Scanned,
			})
		}
	}
	idx := make([]int, len(out))
	for i := range idx {
		idx[i] = i
	}
	sort.SliceStable(idx, func(a, b int) bool {
		x, y := out[idx[a]], out[idx[b]]
		if x.TabledDate != y.TabledDate {
			return x.TabledDate > y.TabledDate
		}
		if x.ReportID != y.ReportID {
			return x.ReportID > y.ReportID
		}
		if x.Kind == KindParagraph && y.Kind == KindParagraph {
			return paraLess(x.Para, y.Para)
		}
		return x.PDFPage < y.PDFPage // ties keep the file's printed order (stable sort)
	})
	sorted := make([]AuditFinding, len(out))
	for i, k := range idx {
		sorted[i] = out[k]
	}
	return sorted, nil
}

func contains(xs []string, x string) bool {
	for _, v := range xs {
		if v == x {
			return true
		}
	}
	return false
}

// paraLess orders paragraph numbers numerically ("3.2.10" after "3.2.9").
func paraLess(a, b string) bool {
	as, bs := strings.Split(a, "."), strings.Split(b, ".")
	for i := 0; i < len(as) && i < len(bs); i++ {
		x, _ := strconv.Atoi(as[i])
		y, _ := strconv.Atoi(bs[i])
		if x != y {
			return x < y
		}
	}
	return len(as) < len(bs)
}
