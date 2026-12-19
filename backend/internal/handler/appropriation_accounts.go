package handler

import (
	"fmt"
	"net/http"
	"slices"

	"nammatn/backend/internal/budgetdata"
	"nammatn/backend/internal/cagappropriation"
	"nammatn/backend/internal/httputil"
	"nammatn/backend/internal/store"
)

// grantDemand maps a grant key to its budget demand number (grants 1–55 are
// demands 1–55; the two debt appropriations are demands 56 and 57).
func grantDemand(g cagappropriation.Grant) int {
	switch g.Key {
	case cagappropriation.KeyDebtCharges:
		return 56
	case cagappropriation.KeyDebtRepayment:
		return 57
	}
	return g.Number
}

// AuditedLine is one grant × section × voted/charged line (₹ crore).
type AuditedLine struct {
	Section       string   `json:"section"`
	Kind          string   `json:"kind"`
	Original      float64  `json:"original"`
	Supplementary float64  `json:"supplementary"`
	Provision     float64  `json:"provision"`
	Actual        float64  `json:"actual"`
	Saving        float64  `json:"saving"`
	Surrendered   *float64 `json:"surrendered"`
}

// AuditedGrant is one grant's audited outcome (₹ crore).
type AuditedGrant struct {
	Key             string   `json:"key"`
	Number          int      `json:"number,omitempty"`
	Name            string   `json:"name"`
	PageURL         string   `json:"pageUrl"`
	DepartmentSlugs []string `json:"departmentSlugs"`
	NetOfRecoveries bool     `json:"netOfRecoveries"`
	// StatewideCharge marks pension, debt charges and debt repayment —
	// statewide committed charges the Finance Department administers for the
	// whole government, kept out of its own department figures as on /budget.
	StatewideCharge bool          `json:"statewideCharge"`
	Provision       float64       `json:"provision"`
	Actual          float64       `json:"actual"`
	Saving          float64       `json:"saving"`
	SavingPct       *float64      `json:"savingPct"`
	Surrendered     float64       `json:"surrendered"`
	Lines           []AuditedLine `json:"lines"`
}

// AuditedAccounts is one edition of CAG's Appropriation Accounts, for the
// whole state or one department's grants (₹ crore).
type AuditedAccounts struct {
	Year       string   `json:"year"`
	Years      []string `json:"years"`
	SourceURL  string   `json:"sourceUrl"`
	ListingURL string   `json:"listingUrl"`
	// ReadByOCR: CAG published this edition only as scanned pages, so its
	// figures were read by OCR (checked the same way as the others).
	ReadByOCR bool `json:"readByOcr"`
	// Transcribed: a scanned edition too poor for OCR, typed from the page
	// images (checked the same way).
	Transcribed bool           `json:"transcribed"`
	Provision   float64        `json:"provision"`
	Actual      float64        `json:"actual"`
	Saving      float64        `json:"saving"`
	Grants      []AuditedGrant `json:"grants"`
	// Trend is the same grants in every edition on file, oldest first, so a
	// reader can see the pattern across years (statewide: every grant; a
	// department: its own grants without statewide charges, as its headline
	// figures). Years whose accounts are not on file are absent.
	Trend []AuditedYear `json:"trend"`
}

// AuditedYear is one edition's totals for a set of grants (₹ crore).
type AuditedYear struct {
	Year        string   `json:"year"`
	SourceURL   string   `json:"sourceUrl"`
	ReadByOCR   bool     `json:"readByOcr"`
	Transcribed bool     `json:"transcribed"`
	Provision   float64  `json:"provision"`
	Actual      float64  `json:"actual"`
	Saving      float64  `json:"saving"`
	SavingPct   *float64 `json:"savingPct"`
	Surrendered float64  `json:"surrendered"`
}

func crore(thousand int64) float64 { return float64(thousand) / 10000 }

// auditedAccounts projects an edition; keys limits it to those grants (nil =
// every grant). It returns nil when the year is not on file or no grant
// matches.
func auditedAccounts(year string, keys []string) (*AuditedAccounts, error) {
	years, err := budgetdata.AppropriationYears()
	if err != nil {
		return nil, err
	}
	if year == "" && len(years) > 0 {
		year = years[0]
	}
	snap, ok, err := budgetdata.Appropriation(year)
	if err != nil || !ok {
		return nil, err
	}
	reg, err := budgetdata.DepartmentDocuments()
	if err != nil {
		return nil, err
	}
	owners := reg.DepartmentsForGrant()

	var grants []cagappropriation.Grant
	if keys == nil {
		grants = snap.Grants
	} else {
		for _, k := range keys {
			if g, ok := snap.Grant(k); ok {
				grants = append(grants, g)
			}
		}
	}
	if len(grants) == 0 {
		return nil, nil
	}
	out := &AuditedAccounts{
		Year: snap.Year, Years: years, SourceURL: snap.SourceURL, ListingURL: snap.ListingURL,
		ReadByOCR: snap.ReadByOCR, Transcribed: snap.Transcribed, Grants: make([]AuditedGrant, 0, len(grants)),
	}
	for _, g := range grants {
		ag := AuditedGrant{
			Key: g.Key, Number: g.Number, Name: g.Name,
			PageURL:         fmt.Sprintf("%s#page=%d", snap.SourceURL, g.Page),
			DepartmentSlugs: owners[g.Key],
			NetOfRecoveries: slices.Contains(snap.NetBasisGrants, g.Key),
			StatewideCharge: store.IsStatewideChargeDemand(grantDemand(g)),
			Lines:           make([]AuditedLine, 0, len(g.Lines)),
		}
		if ag.DepartmentSlugs == nil {
			ag.DepartmentSlugs = []string{}
		}
		var prov, act, surr int64
		for _, l := range g.Lines {
			al := AuditedLine{
				Section: l.Section, Kind: l.Kind, Original: crore(l.Original), Supplementary: crore(l.Supplementary),
				Provision: crore(l.Provision), Actual: crore(l.Actual), Saving: crore(l.Saving),
			}
			if l.Surrendered != nil {
				v := crore(*l.Surrendered)
				al.Surrendered = &v
				surr += *l.Surrendered
			}
			prov += l.Provision
			act += l.Actual
			ag.Lines = append(ag.Lines, al)
		}
		ag.Provision, ag.Actual, ag.Saving, ag.Surrendered = crore(prov), crore(act), crore(prov-act), crore(surr)
		if prov > 0 {
			pct := float64(prov-act) * 100 / float64(prov)
			ag.SavingPct = &pct
		}
		out.Provision += ag.Provision
		out.Actual += ag.Actual
		out.Saving += ag.Saving
		out.Grants = append(out.Grants, ag)
	}
	if out.Trend, err = auditedTrend(years, keys); err != nil {
		return nil, err
	}
	return out, nil
}

// auditedTrend totals the grants (nil = all) in every edition, oldest first.
// A department's statewide charges are left out, as in its headline totals.
func auditedTrend(years []string, keys []string) ([]AuditedYear, error) {
	out := []AuditedYear{}
	for i := len(years) - 1; i >= 0; i-- {
		snap, ok, err := budgetdata.Appropriation(years[i])
		if err != nil {
			return nil, err
		}
		if !ok {
			continue
		}
		grants := snap.Grants
		if keys != nil {
			grants = nil
			for _, k := range keys {
				if g, ok := snap.Grant(k); ok && !store.IsStatewideChargeDemand(grantDemand(g)) {
					grants = append(grants, g)
				}
			}
		}
		if len(grants) == 0 {
			continue
		}
		var prov, act, surr int64
		for _, g := range grants {
			for _, l := range g.Lines {
				prov += l.Provision
				act += l.Actual
				if l.Surrendered != nil {
					surr += *l.Surrendered
				}
			}
		}
		y := AuditedYear{Year: snap.Year, SourceURL: snap.SourceURL, ReadByOCR: snap.ReadByOCR, Transcribed: snap.Transcribed, Provision: crore(prov), Actual: crore(act),
			Saving: crore(prov - act), Surrendered: crore(surr)}
		if prov > 0 {
			pct := float64(prov-act) * 100 / float64(prov)
			y.SavingPct = &pct
		}
		out = append(out, y)
	}
	return out, nil
}

// AppropriationAccounts handles GET /budget/appropriation-accounts?year=&department= —
// CAG's audited grant-by-grant provision vs actual for the whole state, or
// one department's grants (latest edition when year is omitted; 404 for a
// year or department not on file).
func AppropriationAccounts(w http.ResponseWriter, r *http.Request) {
	var keys []string
	if slug := r.URL.Query().Get("department"); slug != "" {
		reg, err := budgetdata.DepartmentDocuments()
		if err != nil {
			httputil.WriteError(w, http.StatusInternalServerError, "could not load appropriation accounts")
			return
		}
		if keys = reg.GrantKeysFor(slug); len(keys) == 0 {
			httputil.WriteError(w, http.StatusNotFound, "no appropriation accounts for that department")
			return
		}
	}
	acc, err := auditedAccounts(r.URL.Query().Get("year"), keys)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not load appropriation accounts")
		return
	}
	if acc == nil {
		httputil.WriteError(w, http.StatusNotFound, "no appropriation accounts for that year")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, acc)
}

// StateComparison serves GET /budget/state-comparison — Tamil Nadu's deficits
// and debt next to every other state, from the Reserve Bank of India's study
// of state budgets (embedded snapshot).
func StateComparison(w http.ResponseWriter, r *http.Request) {
	sf, err := budgetdata.StateFinancesData()
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not load the state comparison")
		return
	}
	w.Header().Set("Cache-Control", "public, max-age=3600")
	httputil.WriteJSON(w, http.StatusOK, sf)
}

// CentralFunds serves GET /budget/central-funds without a budget store: every
// estimates edition is treated as published (tests).
func CentralFunds(w http.ResponseWriter, r *http.Request) {
	CentralFundsHandler(nil)(w, r)
}

// CentralFundsHandler serves GET /budget/central-funds?year= — what the Union
// government gave the State in the last audited year (CAG Finance Accounts),
// with what the year's budget expects from it (Publication No. 60). year
// picks the estimates edition: the current budget year's by default (else the
// latest earlier one); a year with no published edition is 404.
func CentralFundsHandler(budget *store.BudgetStore) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		years, err := budgetdata.CentralEstimateYears()
		if err != nil {
			httputil.WriteError(w, http.StatusInternalServerError, "could not load central funds")
			return
		}
		fy, ok, err := editionForRequest(r, budget, years)
		if err != nil {
			httputil.WriteError(w, http.StatusInternalServerError, "could not load central funds")
			return
		}
		if !ok {
			httputil.WriteError(w, http.StatusNotFound, "no budget estimates for this year")
			return
		}
		cf, err := budgetdata.CentralFundsStateFor(fy)
		if err != nil {
			httputil.WriteError(w, http.StatusInternalServerError, "could not load central funds")
			return
		}
		httputil.WriteJSON(w, http.StatusOK, cf)
	}
}

// CentralFunds serves GET /budget/central-funds with the published years of
// the handler's budget store.
func (h *BudgetTransparencyHandler) CentralFunds(w http.ResponseWriter, r *http.Request) {
	CentralFundsHandler(h.budget)(w, r)
}
