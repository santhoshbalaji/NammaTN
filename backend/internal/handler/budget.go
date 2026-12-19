package handler

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"

	"nammatn/backend/internal/auth"
	"nammatn/backend/internal/budgetyear"
	"nammatn/backend/internal/httputil"
	"nammatn/backend/internal/store"
)

// BudgetHandler serves the consolidated state budget dashboard (public) and the
// department-scoped + admin write paths. Department officials maintain their own
// department's live actuals; admins/Finance set the state aggregates and the
// per-department allocations.
type BudgetHandler struct {
	budget    *store.BudgetStore
	officials *store.OfficialStore
	bc        *budgetBroadcaster
}

func NewBudgetHandler(budget *store.BudgetStore, officials *store.OfficialStore) *BudgetHandler {
	return &BudgetHandler{budget: budget, officials: officials, bc: newBudgetBroadcaster()}
}

// year resolves the requested fiscal year (?year=), falling back to the latest.
func (h *BudgetHandler) year(r *http.Request) (string, error) {
	if y := strings.TrimSpace(r.URL.Query().Get("year")); y != "" {
		return y, nil
	}
	return currentBudgetYear(r.Context(), h.budget)
}

// currentBudgetYear is the year the budget pages show when a request names
// none: the newest published year that has started (budgetyear.Current), so
// a budget presented in February becomes the default on 1 April.
func currentBudgetYear(ctx context.Context, budget *store.BudgetStore) (string, error) {
	published, err := budget.ListYears(ctx, false)
	if err != nil {
		return "", err
	}
	return budgetyear.Current(time.Now(), published), nil
}

// CurrentYear tells the budget pages which year to show by default and which
// published years have not started yet. (GET /budget/current-year)
func (h *BudgetHandler) CurrentYear(w http.ResponseWriter, r *http.Request) {
	published, err := h.budget.ListYears(r.Context(), false)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not load years")
		return
	}
	now := time.Now()
	current := budgetyear.Current(now, published)
	previous, _ := budgetyear.Previous(current)
	upcoming := budgetyear.Upcoming(now, published)
	if upcoming == nil {
		upcoming = []string{}
	}
	if published == nil {
		published = []string{}
	}
	httputil.WriteJSON(w, http.StatusOK, BudgetCurrentYear{
		Current: current, Previous: previous, Running: budgetyear.Running(now),
		Upcoming: upcoming, Years: published,
	})
}

// BudgetCurrentYear is the reply of GET /budget/current-year.
type BudgetCurrentYear struct {
	// Current is the year shown when a page names none.
	Current string `json:"current"`
	// Previous is the year before Current.
	Previous string `json:"previous"`
	// Running is the financial year in progress in India today.
	Running string `json:"running"`
	// Upcoming are published years that have not started (a budget presented
	// before its 1 April), oldest first.
	Upcoming []string `json:"upcoming"`
	// Years are all published years, newest first.
	Years []string `json:"years"`
}

// seesDrafts reports whether the caller is Finance or admin staff, who work
// on a cloned year before it is published.
func seesDrafts(r *http.Request) bool {
	claims, ok := auth.ClaimsFromContext(r.Context())
	return ok && (hasRole(claims.Roles, "finance") || hasRole(claims.Roles, "admin"))
}

// readYear resolves the year for a public read. A draft year is answered
// with 404 unless the caller is Finance or admin staff.
func (h *BudgetHandler) readYear(w http.ResponseWriter, r *http.Request) (string, bool) {
	fy, err := h.year(r)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not resolve fiscal year")
		return "", false
	}
	if !seesDrafts(r) {
		draft, err := h.budget.IsDraftYear(r.Context(), fy)
		if err != nil {
			httputil.WriteError(w, http.StatusInternalServerError, "could not resolve fiscal year")
			return "", false
		}
		if draft {
			httputil.WriteError(w, http.StatusNotFound, "the budget for "+fy+" is not published yet")
			return "", false
		}
	}
	return fy, true
}

// Overview returns the public consolidated budget. (GET /budget)
func (h *BudgetHandler) Overview(w http.ResponseWriter, r *http.Request) {
	fy, ok := h.readYear(w, r)
	if !ok {
		return
	}
	ov, err := h.budget.Overview(r.Context(), fy)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not load budget")
		return
	}
	// The Finance Portal edits from the full figures (opening debt, actuals
	// without a source); everyone else, staff on /budget included, gets the
	// public projection.
	if r.URL.Query().Get("view") == "staff" && seesDrafts(r) {
		w.Header().Set("Cache-Control", "private, no-store")
		httputil.WriteJSON(w, http.StatusOK, ov)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, store.PublicBudgetOverview(ov))
}

// Years lists the fiscal years that have budget data, newest first; draft
// years only with ?drafts=1 from Finance or admin staff (the Finance
// Portal), so staff browsing /budget see what the public sees. (GET /budget/years)
func (h *BudgetHandler) Years(w http.ResponseWriter, r *http.Request) {
	ys, err := h.budget.ListYears(r.Context(), r.URL.Query().Get("drafts") == "1" && seesDrafts(r))
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not load years")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, ys)
}

// Department returns one department's budget line. (GET /budget/departments/{slug})
func (h *BudgetHandler) Department(w http.ResponseWriter, r *http.Request) {
	fy, ok := h.readYear(w, r)
	if !ok {
		return
	}
	slug := chi.URLParam(r, "slug")
	d, err := h.budget.GetDepartment(r.Context(), fy, slug)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not load department budget")
		return
	}
	if d == nil {
		httputil.WriteError(w, http.StatusNotFound, "no budget for this department this year")
		return
	}
	public := store.PublicDepartmentBudget(*d)
	httputil.WriteJSON(w, http.StatusOK, public)
}

// ---- Department actuals (department officials, scoped) ---------------------

// updateActualsRequest: asOfDate, note and sourceUrl may be omitted. An
// omitted one is kept while the amounts are unchanged and cleared when they
// change (see store.DepartmentActualsInput).
type updateActualsRequest struct {
	RevisedEstimate *float64 `json:"revisedEstimate"`
	SpentToDate     float64  `json:"spentToDate"`
	AsOfDate        *string  `json:"asOfDate"`
	Note            *string  `json:"note"`
	SourceURL       *string  `json:"sourceUrl"`
}

var asOfPattern = regexp.MustCompile(`^\d{4}-(0[1-9]|1[0-2])(-(0[1-9]|[12]\d|3[01]))?$`)

func trimmed(p *string) *string {
	if p == nil {
		return nil
	}
	v := strings.TrimSpace(*p)
	return &v
}

// input validates the request: non-negative amounts, an http(s) source
// link and a YYYY-MM(-DD) as-of date when given.
func (req updateActualsRequest) input() (store.DepartmentActualsInput, string) {
	if req.SpentToDate < 0 || (req.RevisedEstimate != nil && *req.RevisedEstimate < 0) {
		return store.DepartmentActualsInput{}, "amounts must be non-negative"
	}
	in := store.DepartmentActualsInput{
		RevisedEstimate: req.RevisedEstimate, SpentToDate: req.SpentToDate,
		AsOfDate: trimmed(req.AsOfDate), Note: trimmed(req.Note), SourceURL: trimmed(req.SourceURL),
	}
	if in.SourceURL != nil && *in.SourceURL != "" {
		u, err := url.Parse(*in.SourceURL)
		if err != nil || (u.Scheme != "https" && u.Scheme != "http") || u.Host == "" {
			return in, "the source must be an http(s) link"
		}
	}
	if in.AsOfDate != nil && *in.AsOfDate != "" {
		if !asOfPattern.MatchString(*in.AsOfDate) {
			return in, "the as-of date must be YYYY-MM or YYYY-MM-DD"
		}
		// The pattern allows a day that the month doesn't have (2026-02-31);
		// the database would reject it with a 500, so say so here.
		if len(*in.AsOfDate) == len("2006-01-02") {
			if _, err := time.Parse("2006-01-02", *in.AsOfDate); err != nil {
				return in, "the as-of date is not a real date"
			}
		}
	}
	return in, ""
}

// UpdateActuals records a department's live expenditure. Allowed for an admin or
// an official assigned to this department. (PUT /budget/departments/{slug}/actuals)
func (h *BudgetHandler) UpdateActuals(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.ClaimsFromContext(r.Context())
	if !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "sign in required")
		return
	}
	slug := chi.URLParam(r, "slug")
	if !hasRole(claims.Roles, "admin") {
		can, err := h.officials.CanManageDepartment(r.Context(), claims.UserID, slug)
		if err != nil {
			httputil.WriteError(w, http.StatusInternalServerError, "could not verify access")
			return
		}
		if !can {
			httputil.WriteError(w, http.StatusForbidden, "you are not assigned to this department")
			return
		}
	}

	var req updateActualsRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	in, msg := req.input()
	if msg != "" {
		httputil.WriteError(w, http.StatusBadRequest, msg)
		return
	}

	fy, err := h.year(r)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not resolve fiscal year")
		return
	}
	d, err := h.budget.UpdateActuals(r.Context(), fy, slug, in, claims.UserID)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not update department budget")
		return
	}
	h.bc.publish()
	httputil.WriteJSON(w, http.StatusOK, d)
}

type updateQuarterRequest struct {
	Income      float64 `json:"income"`
	Expenditure float64 `json:"expenditure"`
	DebtRaised  float64 `json:"debtRaised"`
	DebtRepaid  float64 `json:"debtRepaid"`
	Note        string  `json:"note"`
	SourceURL   string  `json:"sourceUrl"`
}

// UpdateQuarter records one quarter's income/expenditure/debt for a department.
// Allowed for an admin or an official assigned to the department.
// (PUT /budget/departments/{slug}/quarters/{quarter})
func (h *BudgetHandler) UpdateQuarter(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.ClaimsFromContext(r.Context())
	if !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "sign in required")
		return
	}
	slug := chi.URLParam(r, "slug")
	if !hasRole(claims.Roles, "admin") {
		can, err := h.officials.CanManageDepartment(r.Context(), claims.UserID, slug)
		if err != nil {
			httputil.WriteError(w, http.StatusInternalServerError, "could not verify access")
			return
		}
		if !can {
			httputil.WriteError(w, http.StatusForbidden, "you are not assigned to this department")
			return
		}
	}
	quarter, err := strconv.Atoi(chi.URLParam(r, "quarter"))
	if err != nil || quarter < 1 || quarter > 4 {
		httputil.WriteError(w, http.StatusBadRequest, "quarter must be 1, 2, 3 or 4")
		return
	}
	var req updateQuarterRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if req.Income < 0 || req.Expenditure < 0 || req.DebtRaised < 0 || req.DebtRepaid < 0 {
		httputil.WriteError(w, http.StatusBadRequest, "amounts must be non-negative")
		return
	}
	if (req.Income > 0 || req.Expenditure > 0 || req.DebtRaised > 0 || req.DebtRepaid > 0) && strings.TrimSpace(req.SourceURL) == "" {
		httputil.WriteError(w, http.StatusBadRequest, "sourceUrl is required for non-zero quarterly figures")
		return
	}
	fy, err := h.year(r)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not resolve fiscal year")
		return
	}
	d, err := h.budget.UpsertQuarter(r.Context(), fy, slug, quarter, store.QuarterInput{
		Income:      req.Income,
		Expenditure: req.Expenditure,
		DebtRaised:  req.DebtRaised,
		DebtRepaid:  req.DebtRepaid,
		Note:        strings.TrimSpace(req.Note),
		SourceURL:   strings.TrimSpace(req.SourceURL),
	}, claims.UserID)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not update quarter")
		return
	}
	h.bc.publish()
	httputil.WriteJSON(w, http.StatusOK, d)
}

// Analysis returns the consolidated analytics + auto-generated insights for a
// financial year. (GET /budget/analysis)
func (h *BudgetHandler) Analysis(w http.ResponseWriter, r *http.Request) {
	fy, ok := h.readYear(w, r)
	if !ok {
		return
	}
	a, err := h.budget.Analyze(r.Context(), fy)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not analyse budget")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, a)
}

type openingDebtRequest struct {
	OpeningDebt float64 `json:"openingDebt"`
}

// SetOpeningDebt sets a department's outstanding debt carried into the financial
// year. Allowed for an admin or an official assigned to the department.
// (PUT /budget/departments/{slug}/opening-debt)
func (h *BudgetHandler) SetOpeningDebt(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.ClaimsFromContext(r.Context())
	if !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "sign in required")
		return
	}
	slug := chi.URLParam(r, "slug")
	if !hasRole(claims.Roles, "admin") {
		can, err := h.officials.CanManageDepartment(r.Context(), claims.UserID, slug)
		if err != nil {
			httputil.WriteError(w, http.StatusInternalServerError, "could not verify access")
			return
		}
		if !can {
			httputil.WriteError(w, http.StatusForbidden, "you are not assigned to this department")
			return
		}
	}
	var req openingDebtRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if req.OpeningDebt < 0 {
		httputil.WriteError(w, http.StatusBadRequest, "opening debt must be non-negative")
		return
	}
	fy, err := h.year(r)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not resolve fiscal year")
		return
	}
	d, err := h.budget.SetOpeningDebt(r.Context(), fy, slug, req.OpeningDebt, claims.UserID)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not set opening debt")
		return
	}
	h.bc.publish()
	httputil.WriteJSON(w, http.StatusOK, d)
}

// ---- Finance / Admin: department actuals + opening-debt (any department) ---

// AdminUpdateActuals sets a department's live actuals for any department.
// Called only from the finance+admin route group (no per-department scope check
// needed — the route-level middleware enforces finance/admin role).
// (PUT /admin/budget/departments/{slug}/actuals)
func (h *BudgetHandler) AdminUpdateActuals(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.ClaimsFromContext(r.Context())
	if !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "sign in required")
		return
	}
	slug := chi.URLParam(r, "slug")

	var req updateActualsRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	in, msg := req.input()
	if msg != "" {
		httputil.WriteError(w, http.StatusBadRequest, msg)
		return
	}

	fy, err := h.year(r)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not resolve fiscal year")
		return
	}
	d, err := h.budget.UpdateActuals(r.Context(), fy, slug, in, claims.UserID)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not update department actuals")
		return
	}
	h.bc.publish()
	httputil.WriteJSON(w, http.StatusOK, d)
}

// AdminUpsertQuarter records one quarter's income/expenditure/debt for any department.
// Called only from the finance+admin route group (no per-department scope check).
// (PUT /admin/budget/departments/{slug}/quarters/{quarter})
func (h *BudgetHandler) AdminUpsertQuarter(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.ClaimsFromContext(r.Context())
	if !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "sign in required")
		return
	}
	slug := chi.URLParam(r, "slug")
	quarter, err := strconv.Atoi(chi.URLParam(r, "quarter"))
	if err != nil || quarter < 1 || quarter > 4 {
		httputil.WriteError(w, http.StatusBadRequest, "quarter must be 1, 2, 3 or 4")
		return
	}
	var req updateQuarterRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if req.Income < 0 || req.Expenditure < 0 || req.DebtRaised < 0 || req.DebtRepaid < 0 {
		httputil.WriteError(w, http.StatusBadRequest, "amounts must be non-negative")
		return
	}
	if (req.Income > 0 || req.Expenditure > 0 || req.DebtRaised > 0 || req.DebtRepaid > 0) && strings.TrimSpace(req.SourceURL) == "" {
		httputil.WriteError(w, http.StatusBadRequest, "sourceUrl is required for non-zero quarterly figures")
		return
	}
	fy, err := h.year(r)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not resolve fiscal year")
		return
	}
	d, err := h.budget.UpsertQuarter(r.Context(), fy, slug, quarter, store.QuarterInput{
		Income:      req.Income,
		Expenditure: req.Expenditure,
		DebtRaised:  req.DebtRaised,
		DebtRepaid:  req.DebtRepaid,
		Note:        strings.TrimSpace(req.Note),
		SourceURL:   strings.TrimSpace(req.SourceURL),
	}, claims.UserID)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not update quarter")
		return
	}
	h.bc.publish()
	httputil.WriteJSON(w, http.StatusOK, d)
}

// AdminSetOpeningDebt sets a department's opening debt for any department.
// Called only from the finance+admin route group.
// (PUT /admin/budget/departments/{slug}/opening-debt)
func (h *BudgetHandler) AdminSetOpeningDebt(w http.ResponseWriter, r *http.Request) {
	slug := chi.URLParam(r, "slug")
	var req openingDebtRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if req.OpeningDebt < 0 {
		httputil.WriteError(w, http.StatusBadRequest, "opening debt must be non-negative")
		return
	}
	fy, err := h.year(r)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not resolve fiscal year")
		return
	}
	claims, _ := auth.ClaimsFromContext(r.Context())
	editorID := ""
	if claims != nil {
		editorID = claims.UserID
	}
	d, err := h.budget.SetOpeningDebt(r.Context(), fy, slug, req.OpeningDebt, editorID)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not set opening debt")
		return
	}
	h.bc.publish()
	httputil.WriteJSON(w, http.StatusOK, d)
}

// saveDepartmentRowRequest is one Finance Portal row save: any subset of the
// three parts, each in the shape its own endpoint takes. Omitted = unchanged.
type saveDepartmentRowRequest struct {
	Allocation  *upsertAllocationRequest `json:"allocation"`
	Actuals     *updateActualsRequest    `json:"actuals"`
	OpeningDebt *float64                 `json:"openingDebt"`
}

// input validates every part with its endpoint's rules.
func (req saveDepartmentRowRequest) input() (store.DepartmentRowInput, string) {
	var in store.DepartmentRowInput
	if req.Allocation != nil {
		if req.Allocation.AllocatedRevenue < 0 || req.Allocation.AllocatedCapital < 0 {
			return in, "allocations must be non-negative"
		}
		in.Allocation = &store.DepartmentAllocationInput{
			DemandNo:         req.Allocation.DemandNo,
			AllocatedRevenue: req.Allocation.AllocatedRevenue,
			AllocatedCapital: req.Allocation.AllocatedCapital,
		}
	}
	if req.Actuals != nil {
		a, msg := req.Actuals.input()
		if msg != "" {
			return in, msg
		}
		in.Actuals = &a
	}
	if req.OpeningDebt != nil {
		if *req.OpeningDebt < 0 {
			return in, "opening debt must be non-negative"
		}
		in.OpeningDebt = req.OpeningDebt
	}
	if in.Empty() {
		return in, "nothing to save: send allocation, actuals or openingDebt"
	}
	return in, ""
}

// AdminSaveDepartmentRow applies a Finance Portal row save — allocation,
// actuals and opening debt, whichever are sent — in one transaction, so the
// row is saved whole or not at all. Finance+admin route group.
// (PATCH /admin/budget/departments/{slug})
func (h *BudgetHandler) AdminSaveDepartmentRow(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.ClaimsFromContext(r.Context())
	if !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "sign in required")
		return
	}
	slug := chi.URLParam(r, "slug")
	var req saveDepartmentRowRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	in, msg := req.input()
	if msg != "" {
		httputil.WriteError(w, http.StatusBadRequest, msg)
		return
	}
	fy, err := h.year(r)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not resolve fiscal year")
		return
	}
	d, err := h.budget.SaveDepartmentRow(r.Context(), fy, slug, in, claims.UserID)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not save department budget; nothing was changed")
		return
	}
	h.bc.publish()
	httputil.WriteJSON(w, http.StatusOK, d)
}

// ---- Admin: state aggregates + department allocations ----------------------

type upsertStateRequest struct {
	FiscalYear         string  `json:"fiscalYear"`
	OwnTaxRevenue      float64 `json:"ownTaxRevenue"`
	OwnNonTaxRevenue   float64 `json:"ownNonTaxRevenue"`
	CentralTaxShare    float64 `json:"centralTaxShare"`
	GrantsInAid        float64 `json:"grantsInAid"`
	RevenueExpenditure float64 `json:"revenueExpenditure"`
	CapitalExpenditure float64 `json:"capitalExpenditure"`
	LoansDisbursed     float64 `json:"loansDisbursed"`
	NetBorrowings      float64 `json:"netBorrowings"`
	OutstandingDebt    float64 `json:"outstandingDebt"`
	GSDP               float64 `json:"gsdp"`
	Note               string  `json:"note"`
	SourceURL          string  `json:"sourceUrl"`
	// Committed-expenditure breakdown.
	Salaries              float64 `json:"salaries"`
	Pensions              float64 `json:"pensions"`
	InterestPayments      float64 `json:"interestPayments"`
	Subsidies             float64 `json:"subsidies"`
	OperationsMaintenance float64 `json:"operationsMaintenance"`
	DebtRepayment         float64 `json:"debtRepayment"`
	// Own-tax revenue sub-breakdown.
	TaxCommercial float64 `json:"taxCommercial"`
	TaxExcise     float64 `json:"taxExcise"`
	TaxStamps     float64 `json:"taxStamps"`
	TaxVehicles   float64 `json:"taxVehicles"`
	TaxOther      float64 `json:"taxOther"`
	// Broader liability including PSU debt & guarantees.
	BroaderDebtExposure float64 `json:"broaderDebtExposure"`
}

// UpsertState sets the consolidated state figures for a year. (PUT /admin/budget/state)
// Requires the 'admin' or 'finance' role (enforced at the route level in main.go).
func (h *BudgetHandler) UpsertState(w http.ResponseWriter, r *http.Request) {
	claims, _ := auth.ClaimsFromContext(r.Context())
	var req upsertStateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if strings.TrimSpace(req.FiscalYear) == "" {
		httputil.WriteError(w, http.StatusBadRequest, "fiscalYear is required")
		return
	}
	editor := ""
	if claims != nil {
		editor = claims.UserID
	}
	b, err := h.budget.UpsertState(r.Context(), store.StateBudget{
		FiscalYear:            strings.TrimSpace(req.FiscalYear),
		OwnTaxRevenue:         req.OwnTaxRevenue,
		OwnNonTaxRevenue:      req.OwnNonTaxRevenue,
		CentralTaxShare:       req.CentralTaxShare,
		GrantsInAid:           req.GrantsInAid,
		RevenueExpenditure:    req.RevenueExpenditure,
		CapitalExpenditure:    req.CapitalExpenditure,
		LoansDisbursed:        req.LoansDisbursed,
		NetBorrowings:         req.NetBorrowings,
		OutstandingDebt:       req.OutstandingDebt,
		GSDP:                  req.GSDP,
		Note:                  strings.TrimSpace(req.Note),
		SourceURL:             strings.TrimSpace(req.SourceURL),
		Salaries:              req.Salaries,
		Pensions:              req.Pensions,
		InterestPayments:      req.InterestPayments,
		Subsidies:             req.Subsidies,
		OperationsMaintenance: req.OperationsMaintenance,
		DebtRepayment:         req.DebtRepayment,
		TaxCommercial:         req.TaxCommercial,
		TaxExcise:             req.TaxExcise,
		TaxStamps:             req.TaxStamps,
		TaxVehicles:           req.TaxVehicles,
		TaxOther:              req.TaxOther,
		BroaderDebtExposure:   req.BroaderDebtExposure,
	}, editor)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not save state budget")
		return
	}
	h.bc.publish()
	httputil.WriteJSON(w, http.StatusOK, b)
}

type upsertAllocationRequest struct {
	DemandNo         *int    `json:"demandNo"`
	AllocatedRevenue float64 `json:"allocatedRevenue"`
	AllocatedCapital float64 `json:"allocatedCapital"`
}

// ---- Trend CRUD (Finance/Admin) -------------------------------------------

type upsertTrendRequest struct {
	Stage           string  `json:"stage"`
	GSDP            float64 `json:"gsdp"`
	OutstandingDebt float64 `json:"outstandingDebt"`
	FiscalDeficit   float64 `json:"fiscalDeficit"`
	RevenueDeficit  float64 `json:"revenueDeficit"`
}

// UpsertTrend inserts or updates a trend year. (PUT /admin/budget/trend/{year})
func (h *BudgetHandler) UpsertTrend(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.ClaimsFromContext(r.Context())
	if !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "sign in required")
		return
	}
	fy := chi.URLParam(r, "year")
	if strings.TrimSpace(fy) == "" {
		httputil.WriteError(w, http.StatusBadRequest, "year is required")
		return
	}
	var req upsertTrendRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if req.GSDP < 0 || req.OutstandingDebt < 0 || req.FiscalDeficit < 0 || req.RevenueDeficit < 0 {
		httputil.WriteError(w, http.StatusBadRequest, "amounts must be non-negative")
		return
	}
	saved, err := h.budget.UpsertTrend(r.Context(), store.TrendPoint{
		FiscalYear:      fy,
		Stage:           strings.TrimSpace(req.Stage),
		GSDP:            req.GSDP,
		OutstandingDebt: req.OutstandingDebt,
		FiscalDeficit:   req.FiscalDeficit,
		RevenueDeficit:  req.RevenueDeficit,
	}, claims.UserID)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not save trend year")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, saved)
}

// DeleteTrend removes a trend year. (DELETE /admin/budget/trend/{year})
func (h *BudgetHandler) DeleteTrend(w http.ResponseWriter, r *http.Request) {
	fy := chi.URLParam(r, "year")
	if strings.TrimSpace(fy) == "" {
		httputil.WriteError(w, http.StatusBadRequest, "year is required")
		return
	}
	found, err := h.budget.DeleteTrend(r.Context(), fy)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not delete trend year")
		return
	}
	if !found {
		httputil.WriteError(w, http.StatusNotFound, "trend year not found")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{"deleted": fy})
}

// ---- Clone-forward a financial year (Finance/Admin) -----------------------

type cloneFiscalYearRequest struct {
	SourceYear string `json:"sourceYear"`
	NewYear    string `json:"newYear"`
}

// CloneFiscalYear copies a year's budget data forward into a new year.
// (POST /admin/budget/fiscal-years)
func (h *BudgetHandler) CloneFiscalYear(w http.ResponseWriter, r *http.Request) {
	claims, _ := auth.ClaimsFromContext(r.Context())
	var req cloneFiscalYearRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	src := strings.TrimSpace(req.SourceYear)
	dst := strings.TrimSpace(req.NewYear)
	if src == "" || dst == "" {
		httputil.WriteError(w, http.StatusBadRequest, "sourceYear and newYear are required")
		return
	}
	if src == dst {
		httputil.WriteError(w, http.StatusBadRequest, "sourceYear and newYear must differ")
		return
	}

	editorID := ""
	if claims != nil {
		editorID = claims.UserID
	}
	result, err := h.budget.CloneFiscalYear(r.Context(), src, dst, editorID)
	if err != nil {
		if errors.Is(err, store.ErrFYExists) {
			httputil.WriteError(w, http.StatusConflict, "financial year "+dst+" already exists — delete it first or choose a different year label")
			return
		}
		httputil.WriteError(w, http.StatusInternalServerError, "could not clone fiscal year")
		return
	}
	h.bc.publish()
	httputil.WriteJSON(w, http.StatusCreated, result)
}

// AdminYears lists every year with its publication status.
// (GET /admin/budget/fiscal-years)
func (h *BudgetHandler) AdminYears(w http.ResponseWriter, r *http.Request) {
	ys, err := h.budget.ListYearStatuses(r.Context())
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not load years")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, ys)
}

type publishFiscalYearRequest struct {
	SourceURL string `json:"sourceUrl"`
}

// PublishFiscalYear makes a draft year public with the Finance Department
// document its figures come from. (POST /admin/budget/fiscal-years/{year}/publish)
func (h *BudgetHandler) PublishFiscalYear(w http.ResponseWriter, r *http.Request) {
	claims, _ := auth.ClaimsFromContext(r.Context())
	var req publishFiscalYearRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	src := strings.TrimSpace(req.SourceURL)
	u, err := url.Parse(src)
	if src == "" || err != nil || (u.Scheme != "https" && u.Scheme != "http") || u.Host == "" {
		httputil.WriteError(w, http.StatusBadRequest, "a link to the year's official budget document is required")
		return
	}
	editorID := ""
	if claims != nil {
		editorID = claims.UserID
	}
	fy := chi.URLParam(r, "year")
	y, err := h.budget.PublishFiscalYear(r.Context(), fy, src, editorID)
	if err != nil {
		if errors.Is(err, store.ErrNotDraft) {
			httputil.WriteError(w, http.StatusConflict, "financial year "+fy+" is not a draft")
			return
		}
		httputil.WriteError(w, http.StatusInternalServerError, "could not publish fiscal year")
		return
	}
	h.bc.publish()
	httputil.WriteJSON(w, http.StatusOK, y)
}

// ---- Recent-changes activity feed (Finance/Admin) -------------------------

// ActivityFeed returns the most-recently-updated rows across all budget tables.
// (GET /admin/budget/activity)
func (h *BudgetHandler) ActivityFeed(w http.ResponseWriter, r *http.Request) {
	limit := 20
	if lStr := r.URL.Query().Get("limit"); lStr != "" {
		if n, err := strconv.Atoi(lStr); err == nil && n > 0 && n <= 100 {
			limit = n
		}
	}
	entries, err := h.budget.ListActivity(r.Context(), limit)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not load activity feed")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, entries)
}

// ---- Allocation (existing) ------------------------------------------------

// UpsertAllocation sets a department's allocation. (PUT /admin/budget/departments/{slug}/allocation)
func (h *BudgetHandler) UpsertAllocation(w http.ResponseWriter, r *http.Request) {
	slug := chi.URLParam(r, "slug")
	var req upsertAllocationRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if req.AllocatedRevenue < 0 || req.AllocatedCapital < 0 {
		httputil.WriteError(w, http.StatusBadRequest, "allocations must be non-negative")
		return
	}
	fy, err := h.year(r)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not resolve fiscal year")
		return
	}
	d, err := h.budget.UpsertAllocation(r.Context(), fy, slug, store.DepartmentAllocationInput{
		DemandNo:         req.DemandNo,
		AllocatedRevenue: req.AllocatedRevenue,
		AllocatedCapital: req.AllocatedCapital,
	})
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not save allocation")
		return
	}
	h.bc.publish()
	httputil.WriteJSON(w, http.StatusOK, d)
}
