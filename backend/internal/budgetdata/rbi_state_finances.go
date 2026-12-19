package budgetdata

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"sync"
)

// rbi_state_finances.json is Tamil Nadu next to every other state: the
// Reserve Bank of India's "State Finances: A Study of Budgets of <edition>".
// It is produced by scripts/rbi-state-finances/build_snapshot.py from the
// Study's own HTML statements, and the script refuses to write it unless
// every reconciliation holds (state rows add up to RBI's All States and UTs
// totals, the two GSDP estimates agree, Tamil Nadu matches the budget pages).
//
//go:embed rbi_state_finances.json
var rbiStateFinancesJSON []byte

// StateFinancesYear is one column of the Study: the accounts year, the revised
// estimate and the budget estimate.
type StateFinancesYear struct {
	Key string `json:"key"`
	// Stage is accounts, revised or budget.
	Stage string `json:"stage"`
	// Label is RBI's own heading, e.g. "2023-24 (Accounts)".
	Label string `json:"label"`
}

// StateFinancesSource is one RBI Statement an indicator is read from.
type StateFinancesSource struct {
	Statement string `json:"statement"`
	Title     string `json:"title"`
	URL       string `json:"url"`
}

// StateFinancesIndicator is one measure compared across states.
type StateFinancesIndicator struct {
	Key   string `json:"key"`
	Label string `json:"label"`
	// Unit is pct_gsdp, pct_revenue_receipts or pct_revenue_expenditure.
	Unit string `json:"unit"`
	// Derived: computed here from RBI's rupee figures and implied GSDP, not
	// printed by RBI as a ratio.
	Derived bool                  `json:"derived"`
	Sources []StateFinancesSource `json:"sources"`
}

// StateFinancesRaw is what RBI prints in rupees (Rs crore), one value per year.
type StateFinancesRaw struct {
	RevenueReceipts        [3]float64 `json:"revenueReceipts"`
	RevenueExpenditure     [3]float64 `json:"revenueExpenditure"`
	RevenueDeficit         [3]float64 `json:"revenueDeficit"`
	GrossFiscalDeficit     [3]float64 `json:"grossFiscalDeficit"`
	InterestPayments       [3]float64 `json:"interestPayments"`
	OutstandingLiabilities [3]float64 `json:"outstandingLiabilities"`
	// ImpliedGsdp is Statement 19 / Statement 20, cross-checked against
	// Statement 2 / Statement 33.
	ImpliedGsdp [3]float64 `json:"impliedGsdp"`
}

// StateFinancesValues is the five indicators, one value per year, in per cent.
type StateFinancesValues struct {
	GfdGsdp     [3]float64 `json:"gfdGsdp"`
	RdGsdp      [3]float64 `json:"rdGsdp"`
	LiabGsdp    [3]float64 `json:"liabGsdp"`
	InterestRr  [3]float64 `json:"interestRr"`
	CommittedRe [3]float64 `json:"committedRe"`
}

// StateFinancesApprox marks a computed ratio whose rounding band crosses a
// one-decimal boundary, so it should be shown with "≈".
type StateFinancesApprox struct {
	GfdGsdp [3]bool `json:"gfdGsdp"`
	RdGsdp  [3]bool `json:"rdGsdp"`
}

// StateFinancesRow is one state or UT.
type StateFinancesRow struct {
	Code string `json:"code"`
	Name string `json:"name"`
	// Kind is state or ut.
	Kind   string              `json:"kind"`
	Raw    StateFinancesRaw    `json:"raw"`
	Values StateFinancesValues `json:"values"`
	Approx StateFinancesApprox `json:"approx"`
}

// StateFinancesAll is RBI's "All States and UTs" line. RBI footnotes its
// ratios as per cent of GDP, not GSDP.
type StateFinancesAll struct {
	Name        string              `json:"name"`
	Denominator string              `json:"denominator"`
	Raw         StateFinancesRaw    `json:"raw"`
	Values      StateFinancesValues `json:"values"`
	Approx      StateFinancesApprox `json:"approx"`
}

// StateFinancesDocument is one RBI page the snapshot was read from.
type StateFinancesDocument struct {
	Statement string `json:"statement"`
	ID        string `json:"id"`
	Title     string `json:"title"`
	URL       string `json:"url"`
	SHA256    string `json:"sha256"`
	Bytes     int    `json:"bytes"`
}

// StateFinancesCheck is one reconciliation the build script ran.
type StateFinancesCheck struct {
	Name      string  `json:"name"`
	Printed   float64 `json:"printed"`
	Computed  float64 `json:"computed"`
	Tolerance float64 `json:"tolerance"`
}

// StateFinances is GET /budget/state-comparison.
type StateFinances struct {
	Edition    string                   `json:"edition"`
	Title      string                   `json:"title"`
	Publisher  string                   `json:"publisher"`
	Released   string                   `json:"released"`
	IndexURL   string                   `json:"indexUrl"`
	Years      []StateFinancesYear      `json:"years"`
	Indicators []StateFinancesIndicator `json:"indicators"`
	States     []StateFinancesRow       `json:"states"`
	AllStates  StateFinancesAll         `json:"allStates"`
	Documents  []StateFinancesDocument  `json:"documents"`
	Checks     []StateFinancesCheck     `json:"checks"`
	// GsdpMaxGapPercent is the largest gap between the two implied-GSDP
	// estimates over the 28 states and 3 years.
	GsdpMaxGapPercent float64 `json:"gsdpMaxGapPercent"`
}

var (
	stateFinancesOnce sync.Once
	stateFinances     StateFinances
	stateFinancesErr  error
)

// StateFinancesData returns the embedded RBI snapshot.
func StateFinancesData() (StateFinances, error) {
	stateFinancesOnce.Do(func() {
		if err := json.Unmarshal(rbiStateFinancesJSON, &stateFinances); err != nil {
			stateFinancesErr = fmt.Errorf("decode RBI state finances: %w", err)
			return
		}
		if len(stateFinances.States) != 31 || len(stateFinances.Years) != 3 || len(stateFinances.Indicators) != 5 {
			stateFinancesErr = fmt.Errorf("RBI state finances: %d rows, %d years, %d indicators",
				len(stateFinances.States), len(stateFinances.Years), len(stateFinances.Indicators))
		}
	})
	return stateFinances, stateFinancesErr
}
