package budgetdata

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"sort"
	"sync"
)

// department_sources.json is the verified per-department document registry:
// the 2026-27 Policy Notes (tn.gov.in), the RBE 2026-27 demand books (Finance
// Department), the CAG Appropriation Accounts editions and the CAG audit
// reports tabled since 2020, each mapped to the departments it covers. Every
// field comes straight from an official listing; nothing is paraphrased and no
// figure is extracted from the documents themselves. Every URL was checked to
// resolve on the asOf date. Update it by hand from the official listings.
//
//go:embed department_sources.json
var departmentSourcesJSON []byte

// DemandBookLink is one RBE demand book (the Finance Department's PDF).
type DemandBookLink struct {
	Number int    `json:"number"`
	Name   string `json:"name"`
	URL    string `json:"url"`
}

// PolicyNote is one department Policy Note PDF on tn.gov.in.
type PolicyNote struct {
	URL       string `json:"url"`
	Year      string `json:"year"`
	PageCount int    `json:"pageCount"`
}

// DepartmentSourceSet is one department's documents.
type DepartmentSourceSet struct {
	Slug              string           `json:"slug"`
	DemandNumbers     []int            `json:"demandNumbers"`
	DemandBooks       []DemandBookLink `json:"demandBooks"`
	DemandMappingNote string           `json:"demandMappingNote,omitempty"`
	CAGGrantNumbers   []int            `json:"cagGrantNumbers2024_25"`
	PolicyNotes       []PolicyNote     `json:"policyNotes"`
}

// AuditReport is one CAG audit report tabled in the Tamil Nadu Assembly.
type AuditReport struct {
	ID              string   `json:"id"`
	ReportNumber    string   `json:"reportNumber"`
	ReportYear      int      `json:"reportYear"`
	Type            string   `json:"type"`
	Title           string   `json:"title"`
	TabledDate      string   `json:"tabledDate"`
	URL             string   `json:"url,omitempty"`
	PDFURL          string   `json:"pdfUrl,omitempty"`
	DepartmentSlugs []string `json:"departmentSlugs"`
}

// AppropriationEdition is one year's CAG Appropriation Accounts PDF.
type AppropriationEdition struct {
	Year string `json:"year"`
	URL  string `json:"url"`
}

// AppropriationAccounts is the CAG listing of Tamil Nadu's Appropriation
// Accounts (grant-by-grant actual expenditure) and the editions linked here.
type AppropriationAccounts struct {
	IndexURL   string                 `json:"indexUrl"`
	ArchiveURL string                 `json:"archiveUrl"`
	Editions   []AppropriationEdition `json:"editions"`
}

// DepartmentSources is the whole registry.
type DepartmentSources struct {
	AsOf                  string                `json:"asOf"`
	Note                  string                `json:"note"`
	Departments           []DepartmentSourceSet `json:"departments"`
	AppropriationAccounts AppropriationAccounts `json:"appropriationAccounts"`
	AuditReports          []AuditReport         `json:"auditReports"`
}

var (
	sourcesOnce sync.Once
	sources     DepartmentSources
	sourcesErr  error
)

// DepartmentDocuments returns the parsed document registry.
func DepartmentDocuments() (DepartmentSources, error) {
	sourcesOnce.Do(func() {
		if err := json.Unmarshal(departmentSourcesJSON, &sources); err != nil {
			sourcesErr = fmt.Errorf("decode department sources: %w", err)
			return
		}
		if sources.AsOf == "" || len(sources.Departments) == 0 {
			sourcesErr = fmt.Errorf("department sources: empty registry")
		}
	})
	return sources, sourcesErr
}

// Department returns one department's documents (ok=false when it is not in
// the registry).
func (s DepartmentSources) Department(slug string) (DepartmentSourceSet, bool) {
	for _, d := range s.Departments {
		if d.Slug == slug {
			return d, true
		}
	}
	return DepartmentSourceSet{}, false
}

// AuditReportsFor returns the audit reports that cover a department, newest
// tabling first.
func (s DepartmentSources) AuditReportsFor(slug string) []AuditReport {
	out := []AuditReport{}
	for _, r := range s.AuditReports {
		for _, d := range r.DepartmentSlugs {
			if d == slug {
				out = append(out, r)
				break
			}
		}
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].TabledDate != out[j].TabledDate {
			return out[i].TabledDate > out[j].TabledDate
		}
		return out[i].ReportNumber > out[j].ReportNumber
	})
	return out
}

// Demand numbers 56 and 57 are the budget's keys for the two unnumbered
// all-charged appropriations in the CAG accounts.
var chargedAppropriationKeys = map[int]string{56: "debt-charges", 57: "public-debt-repayment"}

// GrantKeysFor returns the Appropriation Accounts grant keys that belong to a
// department: its 2024-25 grant numbers plus the debt appropriations when it
// administers demands 56/57.
func (s DepartmentSources) GrantKeysFor(slug string) []string {
	d, ok := s.Department(slug)
	if !ok {
		return nil
	}
	keys := []string{}
	for _, n := range d.CAGGrantNumbers {
		keys = append(keys, fmt.Sprint(n))
	}
	for _, n := range d.DemandNumbers {
		if k, ok := chargedAppropriationKeys[n]; ok {
			keys = append(keys, k)
		}
	}
	return keys
}

// DepartmentsForGrant maps every grant key to the departments it belongs to
// (a grant can belong to two: grant 4 moved between departments).
func (s DepartmentSources) DepartmentsForGrant() map[string][]string {
	out := map[string][]string{}
	for _, d := range s.Departments {
		for _, k := range s.GrantKeysFor(d.Slug) {
			out[k] = append(out[k], d.Slug)
		}
	}
	return out
}
