package handler

import (
	"context"
	"errors"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"

	"nammatn/backend/internal/budgetdata"
	"nammatn/backend/internal/httputil"
	"nammatn/backend/internal/store"
)

// DepartmentBudgetHandler serves GET /departments/{slug}/budget — one
// department's money in detail: its allocation and share of the state's
// departmental budget, every demand it administers with heads of department
// and major heads, its budget announcements and schemes, and the official
// documents (Policy Note, demand books, CAG Appropriation Accounts and CAG
// audit reports) that cover it. Read-only projections of data already loaded
// from official sources plus the embedded document registry; the statewide
// picture stays on /budget.
type DepartmentBudgetHandler struct {
	departments  *store.DepartmentStore
	budget       *store.BudgetStore
	transparency *store.BudgetTransparencyStore
	schemes      *store.SchemeStore
	policyNotes  *store.PolicyNoteStore
}

func NewDepartmentBudgetHandler(departments *store.DepartmentStore, budget *store.BudgetStore,
	transparency *store.BudgetTransparencyStore, schemes *store.SchemeStore, policyNotes *store.PolicyNoteStore) *DepartmentBudgetHandler {
	return &DepartmentBudgetHandler{departments: departments, budget: budget, transparency: transparency, schemes: schemes, policyNotes: policyNotes}
}

// DepartmentBudgetDepartment is the department the page is about (public
// catalog fields only, for the shared department header).
type DepartmentBudgetDepartment struct {
	Slug         string `json:"slug"`
	Name         string `json:"name"`
	NameLocal    string `json:"nameLocal,omitempty"`
	Category     string `json:"category,omitempty"`
	Description  string `json:"description,omitempty"`
	Headquarters string `json:"headquarters,omitempty"`
	Website      string `json:"website,omitempty"`
}

// DepartmentBudgetAllocation is the department's published allocation (₹
// crore, net RBE from its demand books, statewide charges excluded).
type DepartmentBudgetAllocation struct {
	DemandNo         *int    `json:"demandNo,omitempty"`
	AllocatedRevenue float64 `json:"allocatedRevenue"`
	AllocatedCapital float64 `json:"allocatedCapital"`
	AllocatedLoans   float64 `json:"allocatedLoans"`
	Allocated        float64 `json:"allocated"`
	AllocationStatus string  `json:"allocationStatus"`
	Note             string  `json:"note,omitempty"`
	SourceURL        string  `json:"sourceUrl,omitempty"`
}

// DepartmentBudgetDocuments are the official documents that cover the
// department, from the embedded registry. Linked only — no figures are read
// out of them.
type DepartmentBudgetDocuments struct {
	PolicyNotes           []budgetdata.PolicyNote          `json:"policyNotes"`
	DemandBooks           []budgetdata.DemandBookLink      `json:"demandBooks"`
	CAGGrantNumbers       []int                            `json:"cagGrantNumbers"`
	AppropriationAccounts budgetdata.AppropriationAccounts `json:"appropriationAccounts"`
	AuditReports          []budgetdata.AuditReport         `json:"auditReports"`
}

// DepartmentBudgetPage is the /departments/{slug}/budget payload.
type DepartmentBudgetPage struct {
	Department DepartmentBudgetDepartment  `json:"department"`
	FiscalYear string                      `json:"fiscalYear"`
	Allocation *DepartmentBudgetAllocation `json:"allocation"`
	// StateDepartmentalTotal is the sum of every department's allocation for
	// the year (statewide charges — pension, interest, debt repayment — are not
	// in any department's allocation, as on /budget).
	StateDepartmentalTotal float64                    `json:"stateDepartmentalTotal"`
	Demands                []store.BudgetDemandDetail `json:"demands"`
	Announcements          []store.BudgetAnnouncement `json:"announcements"`
	Schemes                []store.Scheme             `json:"schemes"`
	Documents              DepartmentBudgetDocuments  `json:"documents"`
	DemandMappingNote      string                     `json:"demandMappingNote,omitempty"`
	// Audited is CAG's audited provision vs actual for the department's
	// grants in the latest Appropriation Accounts on file (null when it has
	// no grant of its own).
	Audited *AuditedAccounts `json:"audited"`
	// PolicyNoteTables are tables from the department's Policy Note that a
	// staff member checked against the PDF page and approved.
	PolicyNoteTables []store.PublishedPolicyNoteTable `json:"policyNoteTables"`
	// Works is the department's works book for the year (Public Works,
	// Highways and Water Resources publish one; null otherwise).
	Works *DepartmentWorks `json:"works"`
	// AuditFindings are the compliance audit paragraphs of CAG reports that
	// name the department, newest report first, with CAG's own summary.
	AuditFindings []budgetdata.AuditFinding `json:"auditFindings"`
	// CentralFunds are the Government of India schemes the department runs,
	// with what the Union released for each in the last audited year.
	CentralFunds budgetdata.DepartmentCentralFunds `json:"centralFunds"`
	// SchemeDistricts are the district-wise snapshots of the Union schemes the
	// department runs, read from their ministries' public MIS (Jal Jeevan
	// Mission, WDC-PMKSY 2.0); empty for other departments.
	SchemeDistricts []budgetdata.SchemeDistricts `json:"schemeDistricts"`
	AsOf            string                       `json:"asOf"`
}

// Department handles GET /departments/{slug}/budget?year=.
func (h *DepartmentBudgetHandler) Department(w http.ResponseWriter, r *http.Request) {
	page, err := h.Build(r.Context(), requestedOrCurrentYear(r, h.budget), chi.URLParam(r, "slug"))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			httputil.WriteError(w, http.StatusNotFound, "department not found")
			return
		}
		httputil.WriteError(w, http.StatusInternalServerError, "could not load department budget")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, page)
}

// Build composes the page. An unknown department returns pgx.ErrNoRows.
func (h *DepartmentBudgetHandler) Build(ctx context.Context, fy, slug string) (*DepartmentBudgetPage, error) {
	dept, err := h.departments.GetCatalog(ctx, slug)
	if err != nil {
		return nil, err
	}
	reg, err := budgetdata.DepartmentDocuments()
	if err != nil {
		return nil, err
	}
	page := &DepartmentBudgetPage{
		Department: DepartmentBudgetDepartment{
			Slug: dept.ID, Name: dept.Name, NameLocal: dept.NameLocal, Category: dept.Category, Description: dept.Description,
			Headquarters: dept.Headquarters, Website: dept.Website,
		},
		FiscalYear: fy,
		AsOf:       reg.AsOf,
	}

	// A draft year (cloned forward, not yet published by Finance) holds last
	// year's allocations; the page shows none for it.
	draft, err := h.budget.IsDraftYear(ctx, fy)
	if err != nil {
		return nil, err
	}
	if b, err := h.departmentAllocation(ctx, fy, slug, draft); err != nil {
		return nil, err
	} else if b != nil {
		page.Allocation = &DepartmentBudgetAllocation{
			DemandNo: b.DemandNo, AllocatedRevenue: b.AllocatedRevenue, AllocatedCapital: b.AllocatedCapital,
			AllocatedLoans: b.AllocatedLoans, Allocated: b.Allocated, AllocationStatus: b.AllocationStatus,
			Note: b.Note, SourceURL: b.SourceURL,
		}
	}
	if !draft {
		all, err := h.budget.ListDepartments(ctx, fy)
		if err != nil {
			return nil, err
		}
		for _, d := range all {
			page.StateDepartmentalTotal += d.Allocated
		}
	}

	// Demands of an unpublished year are hidden by the store (ListDemands).
	if page.Demands, err = h.transparency.DepartmentDemandDetails(ctx, fy, slug); err != nil {
		return nil, err
	}
	if page.Announcements, err = h.transparency.ListAnnouncements(ctx, fy, slug, ""); err != nil {
		return nil, err
	}
	if page.Schemes, err = h.schemes.List(ctx, fy, slug); err != nil {
		return nil, err
	}

	docs := DepartmentBudgetDocuments{
		PolicyNotes:           []budgetdata.PolicyNote{},
		DemandBooks:           []budgetdata.DemandBookLink{},
		CAGGrantNumbers:       []int{},
		AppropriationAccounts: reg.AppropriationAccounts,
		AuditReports:          reg.AuditReportsFor(slug),
	}
	if src, ok := reg.Department(slug); ok {
		docs.PolicyNotes = append(docs.PolicyNotes, src.PolicyNotes...)
		docs.DemandBooks = append(docs.DemandBooks, src.DemandBooks...)
		docs.CAGGrantNumbers = append(docs.CAGGrantNumbers, src.CAGGrantNumbers...)
		page.DemandMappingNote = src.DemandMappingNote
	}
	page.Documents = docs
	if page.PolicyNoteTables, err = h.policyNotes.Published(ctx, slug, fy); err != nil {
		return nil, err
	}
	if !draft {
		if page.Works, err = departmentWorks(fy, slug); err != nil {
			return nil, err
		}
	}
	if page.AuditFindings, err = budgetdata.AuditFindingsFor(slug); err != nil {
		return nil, err
	}
	estYears, err := budgetdata.CentralEstimateYears()
	if err != nil {
		return nil, err
	}
	// The year's Publication No. 60, else the nearest published edition
	// (labelled by its own edition and years).
	estYear, err := closestPublicEdition(ctx, h.budget, estYears, fy)
	if err != nil {
		return nil, err
	}
	if page.CentralFunds, err = budgetdata.CentralFundsForYear(estYear, slug); err != nil {
		return nil, err
	}
	if page.SchemeDistricts, err = budgetdata.SchemeDistrictsFor(slug); err != nil {
		return nil, err
	}
	if keys := reg.GrantKeysFor(slug); len(keys) > 0 {
		if page.Audited, err = auditedAccounts("", keys); err != nil {
			return nil, err
		}
	}
	return page, nil
}

// departmentAllocation is the department's budget row, or nil for a draft year.
func (h *DepartmentBudgetHandler) departmentAllocation(ctx context.Context, fy, slug string, draft bool) (*store.DepartmentBudget, error) {
	if draft {
		return nil, nil
	}
	return h.budget.GetDepartment(ctx, fy, slug)
}
