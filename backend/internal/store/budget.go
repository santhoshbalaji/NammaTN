package store

import (
	"context"
	"errors"
	"math"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

// BudgetStore manages the Tamil Nadu state budget the way the government presents
// it: the consolidated state-level fiscal position (revenue receipts, borrowings,
// outlay — set by Finance/admin) and the per-department "Demands for Grants" —
// each department's allocation (Budget Estimate, admin-set) with its actual
// expenditure maintained live by that department's officials and rolled up into
// the public consolidated view.
//
// All money values are in ₹ crore.
type BudgetStore struct {
	pool *pgxpool.Pool
}

func NewBudgetStore(pool *pgxpool.Pool) *BudgetStore { return &BudgetStore{pool: pool} }

// ---- Schema ---------------------------------------------------------------

func (s *BudgetStore) EnsureSchema(ctx context.Context) error {
	_, err := s.pool.Exec(ctx, `
		-- State-level consolidated budget (one row per fiscal year). The Budget
		-- Estimate figures are set by the Finance department / admin.
		CREATE TABLE IF NOT EXISTS budget_state (
			fiscal_year          TEXT PRIMARY KEY,
			own_tax_revenue      DOUBLE PRECISION NOT NULL DEFAULT 0,
			own_non_tax_revenue  DOUBLE PRECISION NOT NULL DEFAULT 0,
			central_tax_share    DOUBLE PRECISION NOT NULL DEFAULT 0,
			grants_in_aid        DOUBLE PRECISION NOT NULL DEFAULT 0,
			revenue_expenditure  DOUBLE PRECISION NOT NULL DEFAULT 0,
			capital_expenditure  DOUBLE PRECISION NOT NULL DEFAULT 0,
			loans_disbursed      DOUBLE PRECISION NOT NULL DEFAULT 0,
			net_borrowings       DOUBLE PRECISION NOT NULL DEFAULT 0,
			outstanding_debt     DOUBLE PRECISION NOT NULL DEFAULT 0,
			gsdp                 DOUBLE PRECISION NOT NULL DEFAULT 0,
			note                 TEXT NOT NULL DEFAULT '',
			source_url           TEXT NOT NULL DEFAULT '',
			updated_by_name      TEXT NOT NULL DEFAULT '',
			updated_at           TIMESTAMPTZ NOT NULL DEFAULT now()
		);

		-- Per-department demand for grants. Allocation (BE) is admin-set; the
		-- actuals (revised estimate, spent-to-date, as-of date) are maintained
		-- live by the department's assigned officials. One row per (year, dept).
		CREATE TABLE IF NOT EXISTS budget_departments (
			id                 SERIAL PRIMARY KEY,
			fiscal_year        TEXT NOT NULL,
			department_slug    TEXT NOT NULL,
			demand_no          INTEGER,
			allocated_revenue  DOUBLE PRECISION NOT NULL DEFAULT 0,
			allocated_capital  DOUBLE PRECISION NOT NULL DEFAULT 0,
			revised_estimate   DOUBLE PRECISION,
			spent_to_date      DOUBLE PRECISION NOT NULL DEFAULT 0,
			as_of_date         DATE,
			note               TEXT NOT NULL DEFAULT '',
			source_url         TEXT NOT NULL DEFAULT '',
			updated_by_name    TEXT NOT NULL DEFAULT '',
			updated_at         TIMESTAMPTZ NOT NULL DEFAULT now()
		);
		CREATE UNIQUE INDEX IF NOT EXISTS idx_budget_dept_unique ON budget_departments (fiscal_year, department_slug);
		CREATE INDEX IF NOT EXISTS        idx_budget_dept_year   ON budget_departments (fiscal_year);

		-- Per-department quarterly ledger (Q1–Q4 of the financial year): income,
		-- expenditure and debt, maintained by the department's officials. Quarterly
		-- expenditure rolls up into budget_departments.spent_to_date.
		CREATE TABLE IF NOT EXISTS budget_quarters (
			id              SERIAL PRIMARY KEY,
			fiscal_year     TEXT NOT NULL,
			department_slug TEXT NOT NULL,
			quarter         INTEGER NOT NULL CHECK (quarter BETWEEN 1 AND 4),
			income          DOUBLE PRECISION NOT NULL DEFAULT 0,
			expenditure     DOUBLE PRECISION NOT NULL DEFAULT 0,
			debt            DOUBLE PRECISION NOT NULL DEFAULT 0,
			note            TEXT NOT NULL DEFAULT '',
			source_url      TEXT NOT NULL DEFAULT '',
			updated_by_name TEXT NOT NULL DEFAULT '',
			updated_at      TIMESTAMPTZ NOT NULL DEFAULT now()
		);
		CREATE UNIQUE INDEX IF NOT EXISTS idx_budget_quarter_unique ON budget_quarters (fiscal_year, department_slug, quarter);

		-- Debt ledger: debt is a running balance (a stock), not a flow. opening_debt is
		-- the outstanding balance carried into the year; each quarter records new
		-- borrowings (raised) and principal repaid. Outstanding after a quarter =
		-- opening + Σ(raised − repaid); the year's closing carries to next year.
		ALTER TABLE budget_departments ADD COLUMN IF NOT EXISTS opening_debt DOUBLE PRECISION NOT NULL DEFAULT 0;
		-- Loans & advances provision (6xxx/7xxx major heads), separate from capital outlay.
		ALTER TABLE budget_departments ADD COLUMN IF NOT EXISTS allocated_loans DOUBLE PRECISION NOT NULL DEFAULT 0;
		ALTER TABLE budget_quarters    ADD COLUMN IF NOT EXISTS debt_raised  DOUBLE PRECISION NOT NULL DEFAULT 0;
		ALTER TABLE budget_quarters    ADD COLUMN IF NOT EXISTS debt_repaid  DOUBLE PRECISION NOT NULL DEFAULT 0;
		-- Migrate any legacy single 'debt' figure to borrowings (one-time).
		UPDATE budget_quarters SET debt_raised = debt WHERE debt <> 0 AND debt_raised = 0 AND debt_repaid = 0;

		-- New committed-expenditure breakdown columns (added 2025-26 budget update).
		ALTER TABLE budget_state ADD COLUMN IF NOT EXISTS salaries              DOUBLE PRECISION NOT NULL DEFAULT 0;
		ALTER TABLE budget_state ADD COLUMN IF NOT EXISTS pensions              DOUBLE PRECISION NOT NULL DEFAULT 0;
		ALTER TABLE budget_state ADD COLUMN IF NOT EXISTS interest_payments     DOUBLE PRECISION NOT NULL DEFAULT 0;
		ALTER TABLE budget_state ADD COLUMN IF NOT EXISTS subsidies             DOUBLE PRECISION NOT NULL DEFAULT 0;
		ALTER TABLE budget_state ADD COLUMN IF NOT EXISTS operations_maintenance DOUBLE PRECISION NOT NULL DEFAULT 0;
		ALTER TABLE budget_state ADD COLUMN IF NOT EXISTS debt_repayment        DOUBLE PRECISION NOT NULL DEFAULT 0;

		-- Own-tax revenue sub-breakdown.
		ALTER TABLE budget_state ADD COLUMN IF NOT EXISTS tax_commercial        DOUBLE PRECISION NOT NULL DEFAULT 0;
		ALTER TABLE budget_state ADD COLUMN IF NOT EXISTS tax_excise            DOUBLE PRECISION NOT NULL DEFAULT 0;
		ALTER TABLE budget_state ADD COLUMN IF NOT EXISTS tax_stamps            DOUBLE PRECISION NOT NULL DEFAULT 0;
		ALTER TABLE budget_state ADD COLUMN IF NOT EXISTS tax_vehicles          DOUBLE PRECISION NOT NULL DEFAULT 0;
		ALTER TABLE budget_state ADD COLUMN IF NOT EXISTS tax_other             DOUBLE PRECISION NOT NULL DEFAULT 0;

		-- Broader liability including PSU debt & guarantees (June 2026 White Paper).
		ALTER TABLE budget_state ADD COLUMN IF NOT EXISTS broader_debt_exposure DOUBLE PRECISION NOT NULL DEFAULT 0;`)
	if err != nil {
		return err
	}
	_, err = s.pool.Exec(ctx, `
		-- Keep published financing concepts separate. Fiscal deficit, gross
		-- borrowing and the net increase in public debt are not interchangeable.
		ALTER TABLE budget_state ADD COLUMN IF NOT EXISTS gross_borrowings          DOUBLE PRECISION NOT NULL DEFAULT 0;
		ALTER TABLE budget_state ADD COLUMN IF NOT EXISTS fiscal_deficit_amount     DOUBLE PRECISION NOT NULL DEFAULT 0;
		ALTER TABLE budget_state ADD COLUMN IF NOT EXISTS net_public_debt_increase  DOUBLE PRECISION NOT NULL DEFAULT 0;
		ALTER TABLE budget_state ADD COLUMN IF NOT EXISTS secondary_source_url      TEXT NOT NULL DEFAULT '';

		-- White Paper context is dated 31 March 2026 and is deliberately stored
		-- separately from the 2026-27 year-end budget liability.
		ALTER TABLE budget_state ADD COLUMN IF NOT EXISTS white_paper_direct_liability DOUBLE PRECISION NOT NULL DEFAULT 0;
		ALTER TABLE budget_state ADD COLUMN IF NOT EXISTS major_psu_debt               DOUBLE PRECISION NOT NULL DEFAULT 0;
		ALTER TABLE budget_state ADD COLUMN IF NOT EXISTS power_psu_debt               DOUBLE PRECISION NOT NULL DEFAULT 0;
		ALTER TABLE budget_state ADD COLUMN IF NOT EXISTS transport_psu_debt           DOUBLE PRECISION NOT NULL DEFAULT 0;
		ALTER TABLE budget_state ADD COLUMN IF NOT EXISTS civil_supplies_psu_debt       DOUBLE PRECISION NOT NULL DEFAULT 0;

		-- Allocation provenance and actuals provenance are different records.
		ALTER TABLE budget_departments ADD COLUMN IF NOT EXISTS actuals_note            TEXT NOT NULL DEFAULT '';
		ALTER TABLE budget_departments ADD COLUMN IF NOT EXISTS actuals_source_url      TEXT NOT NULL DEFAULT '';
		ALTER TABLE budget_departments ADD COLUMN IF NOT EXISTS actuals_updated_by_name TEXT NOT NULL DEFAULT '';
		ALTER TABLE budget_departments ADD COLUMN IF NOT EXISTS actuals_updated_at      TIMESTAMPTZ;

		-- A year cloned forward is a draft: it holds last year's figures until
		-- Finance records the new year's source and publishes it. Existing years
		-- (seeded from published documents) stay published.
		ALTER TABLE budget_state ADD COLUMN IF NOT EXISTS publication_status TEXT NOT NULL DEFAULT 'published';
		ALTER TABLE budget_state ADD COLUMN IF NOT EXISTS published_by_name  TEXT NOT NULL DEFAULT '';
		ALTER TABLE budget_state ADD COLUMN IF NOT EXISTS published_at       TIMESTAMPTZ;
	`)
	return err
}

// ---- Types ----------------------------------------------------------------

// StateBudget is the consolidated state fiscal position for one year. Money is
// in ₹ crore. Receipts, outlay and deficits are derived (see BudgetOverview).
type StateBudget struct {
	FiscalYear                     string    `json:"fiscalYear"`
	OwnTaxRevenue                  float64   `json:"ownTaxRevenue"`
	OwnNonTaxRevenue               float64   `json:"ownNonTaxRevenue"`
	CentralTaxShare                float64   `json:"centralTaxShare"`
	GrantsInAid                    float64   `json:"grantsInAid"`
	RevenueExpenditure             float64   `json:"revenueExpenditure"`
	CapitalExpenditure             float64   `json:"capitalExpenditure"`
	LoansDisbursed                 float64   `json:"loansDisbursed"`
	NetBorrowings                  float64   `json:"netBorrowings"` // legacy field: published fiscal-deficit amount
	GrossBorrowings                float64   `json:"grossBorrowings"`
	GrossBorrowingsAvailable       bool      `json:"grossBorrowingsAvailable"`
	FiscalDeficitAmount            float64   `json:"fiscalDeficitAmount"`
	NetPublicDebtIncrease          float64   `json:"netPublicDebtIncrease"`
	NetPublicDebtIncreaseAvailable bool      `json:"netPublicDebtIncreaseAvailable"`
	OutstandingDebt                float64   `json:"outstandingDebt"`
	GSDP                           float64   `json:"gsdp"`
	Note                           string    `json:"note"`
	SourceURL                      string    `json:"sourceUrl"`
	SecondarySourceURL             string    `json:"secondarySourceUrl"`
	UpdatedByName                  string    `json:"updatedByName"`
	UpdatedAt                      time.Time `json:"updatedAt"`
	// Committed expenditure breakdown (added 2025-26 budget update).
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
	// Broader liability including PSU debt & guarantees (June 2026 White Paper).
	BroaderDebtExposure       float64 `json:"broaderDebtExposure"`
	WhitePaperDirectLiability float64 `json:"whitePaperDirectLiability"`
	MajorPSUDebt              float64 `json:"majorPsuDebt"`
	PowerPSUDebt              float64 `json:"powerPsuDebt"`
	TransportPSUDebt          float64 `json:"transportPsuDebt"`
	CivilSuppliesPSUDebt      float64 `json:"civilSuppliesPsuDebt"`
}

func (b StateBudget) revenueReceipts() float64 {
	return b.OwnTaxRevenue + b.OwnNonTaxRevenue + b.CentralTaxShare + b.GrantsInAid
}
func (b StateBudget) totalOutlay() float64 {
	return b.RevenueExpenditure + b.CapitalExpenditure + b.LoansDisbursed
}

// DepartmentBudget is one department's demand for grants plus its live actuals.
type DepartmentBudget struct {
	ID                      int        `json:"id"`
	FiscalYear              string     `json:"fiscalYear"`
	DepartmentSlug          string     `json:"departmentSlug"`
	DepartmentName          string     `json:"departmentName"`
	Sector                  string     `json:"sector"`
	DemandNo                *int       `json:"demandNo"`
	AllocatedRevenue        float64    `json:"allocatedRevenue"`
	AllocatedCapital        float64    `json:"allocatedCapital"`
	AllocatedLoans          float64    `json:"allocatedLoans"`
	Allocated               float64    `json:"allocated"` // derived: revenue + capital + loans
	RevisedEstimate         *float64   `json:"revisedEstimate"`
	SpentToDate             float64    `json:"spentToDate"` // total expenditure — auto-summed from quarters
	TotalIncome             float64    `json:"totalIncome"` // auto-summed from quarters
	SourceLinkedSpentToDate float64    `json:"sourceLinkedSpentToDate"`
	SourceLinkedIncome      float64    `json:"sourceLinkedIncome"`
	SourceLinkedBorrowed    float64    `json:"sourceLinkedBorrowed"`
	SourceLinkedRepaid      float64    `json:"sourceLinkedRepaid"`
	ActualsEvidenceStatus   string     `json:"actualsEvidenceStatus"` // source_linked | mixed | evidence_missing | not_reported
	AllocationStatus        string     `json:"allocationStatus"`      // published | not_published
	OpeningDebt             float64    `json:"openingDebt"`           // outstanding debt carried into the year
	TotalBorrowed           float64    `json:"totalBorrowed"`         // Σ debt raised this year
	TotalRepaid             float64    `json:"totalRepaid"`           // Σ principal repaid this year
	NetBorrowing            float64    `json:"netBorrowing"`          // derived: borrowed − repaid
	ClosingDebt             float64    `json:"closingDebt"`           // derived: opening + net borrowing
	Utilisation             float64    `json:"utilisation"`           // derived: spent / allocated * 100
	AsOfDate                *string    `json:"asOfDate"`
	Note                    string     `json:"note"`
	SourceURL               string     `json:"sourceUrl"`
	ActualsNote             string     `json:"actualsNote"`
	ActualsSourceURL        string     `json:"actualsSourceUrl"`
	ActualsUpdatedByName    string     `json:"actualsUpdatedByName"`
	ActualsUpdatedAt        *time.Time `json:"actualsUpdatedAt"`
	UpdatedByName           string     `json:"updatedByName"`
	UpdatedAt               time.Time  `json:"updatedAt"`
	// Quarters is the Q1–Q4 income/expenditure/debt ledger; populated on the
	// single-department read, omitted from the consolidated list.
	Quarters []QuarterEntry `json:"quarters,omitempty"`
}

// QuarterEntry is one financial-year quarter's income, expenditure and debt for a
// department. Money is in ₹ crore.
type QuarterEntry struct {
	Quarter         int        `json:"quarter"` // 1..4
	Income          float64    `json:"income"`
	Expenditure     float64    `json:"expenditure"`
	DebtRaised      float64    `json:"debtRaised"`      // borrowings this quarter
	DebtRepaid      float64    `json:"debtRepaid"`      // principal repaid this quarter
	OutstandingDebt float64    `json:"outstandingDebt"` // derived running balance after this quarter
	Note            string     `json:"note,omitempty"`
	SourceURL       string     `json:"sourceUrl,omitempty"`
	EvidenceStatus  string     `json:"evidenceStatus"`
	UpdatedByName   string     `json:"updatedByName,omitempty"`
	UpdatedAt       *time.Time `json:"updatedAt,omitempty"`
}

// BudgetOverview is the public consolidated payload: the four headline figures
// (total outlay, revenue receipts, state loan, live expenditure) plus the
// per-department roll-up. Insights beyond this (deficit/GSDP detail) are kept
// for the restricted CM dashboard.
type BudgetOverview struct {
	FiscalYear        string             `json:"fiscalYear"`
	State             *StateBudget       `json:"state"`
	RevenueReceipts   float64            `json:"revenueReceipts"`   // "Revenue"
	TotalOutlay       float64            `json:"totalOutlay"`       // "Total Budget allocated"
	StateLoan         float64            `json:"stateLoan"`         // gross public debt raised
	ConsolidatedSpent float64            `json:"consolidatedSpent"` // "Expenditure" — live
	Utilisation       float64            `json:"utilisation"`       // spent / outlay * 100
	RevenueDeficit    float64            `json:"revenueDeficit"`
	FiscalDeficit     float64            `json:"fiscalDeficit"`
	SectorAllocations []SectorAllocation `json:"sectorAllocations"`
	Departments       []DepartmentBudget `json:"departments"`
	LastUpdatedByName string             `json:"lastUpdatedByName"`
	LastUpdatedAt     *time.Time         `json:"lastUpdatedAt"`
}

// ---- State-level reads & writes (admin) -----------------------------------

func (s *BudgetStore) GetState(ctx context.Context, fy string) (*StateBudget, error) {
	var b StateBudget
	err := s.pool.QueryRow(ctx, `
		SELECT fiscal_year, own_tax_revenue, own_non_tax_revenue, central_tax_share, grants_in_aid,
		       revenue_expenditure, capital_expenditure, loans_disbursed, net_borrowings,
		       outstanding_debt, gsdp, note, source_url, updated_by_name, updated_at,
		       salaries, pensions, interest_payments, subsidies, operations_maintenance, debt_repayment,
		       tax_commercial, tax_excise, tax_stamps, tax_vehicles, tax_other,
		       broader_debt_exposure,
		       gross_borrowings, fiscal_deficit_amount, net_public_debt_increase, secondary_source_url,
		       white_paper_direct_liability, major_psu_debt, power_psu_debt, transport_psu_debt, civil_supplies_psu_debt
		FROM budget_state WHERE fiscal_year = $1`, fy).Scan(
		&b.FiscalYear, &b.OwnTaxRevenue, &b.OwnNonTaxRevenue, &b.CentralTaxShare, &b.GrantsInAid,
		&b.RevenueExpenditure, &b.CapitalExpenditure, &b.LoansDisbursed, &b.NetBorrowings,
		&b.OutstandingDebt, &b.GSDP, &b.Note, &b.SourceURL, &b.UpdatedByName, &b.UpdatedAt,
		&b.Salaries, &b.Pensions, &b.InterestPayments, &b.Subsidies, &b.OperationsMaintenance, &b.DebtRepayment,
		&b.TaxCommercial, &b.TaxExcise, &b.TaxStamps, &b.TaxVehicles, &b.TaxOther,
		&b.BroaderDebtExposure,
		&b.GrossBorrowings, &b.FiscalDeficitAmount, &b.NetPublicDebtIncrease, &b.SecondarySourceURL,
		&b.WhitePaperDirectLiability, &b.MajorPSUDebt, &b.PowerPSUDebt, &b.TransportPSUDebt, &b.CivilSuppliesPSUDebt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	b.GrossBorrowingsAvailable = b.GrossBorrowings != 0
	b.NetPublicDebtIncreaseAvailable = b.NetPublicDebtIncrease != 0
	return &b, nil
}

// UpsertState sets the consolidated state figures for a year (admin/Finance).
func (s *BudgetStore) UpsertState(ctx context.Context, b StateBudget, editorUserID string) (*StateBudget, error) {
	_, err := s.pool.Exec(ctx, `
		INSERT INTO budget_state (fiscal_year, own_tax_revenue, own_non_tax_revenue, central_tax_share,
			grants_in_aid, revenue_expenditure, capital_expenditure, loans_disbursed, net_borrowings,
			outstanding_debt, gsdp, note, source_url,
			salaries, pensions, interest_payments, subsidies, operations_maintenance, debt_repayment,
			tax_commercial, tax_excise, tax_stamps, tax_vehicles, tax_other, broader_debt_exposure,
			updated_by_name, updated_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,
			$15,$16,$17,$18,$19,$20,$21,$22,$23,$24,$25,$26,
			COALESCE((SELECT display_name FROM users WHERE id = $14::uuid), ''), now())
		ON CONFLICT (fiscal_year) DO UPDATE SET
			own_tax_revenue = EXCLUDED.own_tax_revenue,
			own_non_tax_revenue = EXCLUDED.own_non_tax_revenue,
			central_tax_share = EXCLUDED.central_tax_share,
			grants_in_aid = EXCLUDED.grants_in_aid,
			revenue_expenditure = EXCLUDED.revenue_expenditure,
			capital_expenditure = EXCLUDED.capital_expenditure,
			loans_disbursed = EXCLUDED.loans_disbursed,
			net_borrowings = EXCLUDED.net_borrowings,
			outstanding_debt = EXCLUDED.outstanding_debt,
			gsdp = EXCLUDED.gsdp,
			note = EXCLUDED.note,
			source_url = EXCLUDED.source_url,
			salaries = EXCLUDED.salaries,
			pensions = EXCLUDED.pensions,
			interest_payments = EXCLUDED.interest_payments,
			subsidies = EXCLUDED.subsidies,
			operations_maintenance = EXCLUDED.operations_maintenance,
			debt_repayment = EXCLUDED.debt_repayment,
			tax_commercial = EXCLUDED.tax_commercial,
			tax_excise = EXCLUDED.tax_excise,
			tax_stamps = EXCLUDED.tax_stamps,
			tax_vehicles = EXCLUDED.tax_vehicles,
			tax_other = EXCLUDED.tax_other,
			broader_debt_exposure = EXCLUDED.broader_debt_exposure,
			updated_by_name = COALESCE((SELECT display_name FROM users WHERE id = $14::uuid), budget_state.updated_by_name),
			updated_at = now()`,
		b.FiscalYear, b.OwnTaxRevenue, b.OwnNonTaxRevenue, b.CentralTaxShare, b.GrantsInAid,
		b.RevenueExpenditure, b.CapitalExpenditure, b.LoansDisbursed, b.NetBorrowings,
		b.OutstandingDebt, b.GSDP, b.Note, b.SourceURL, editorUserID,
		b.Salaries, b.Pensions, b.InterestPayments, b.Subsidies, b.OperationsMaintenance, b.DebtRepayment,
		b.TaxCommercial, b.TaxExcise, b.TaxStamps, b.TaxVehicles, b.TaxOther, b.BroaderDebtExposure)
	if err != nil {
		return nil, err
	}
	return s.GetState(ctx, b.FiscalYear)
}

// ---- Department reads & writes --------------------------------------------

const deptBudgetSelect = `
	SELECT bd.id, bd.fiscal_year, bd.department_slug, COALESCE(d.name, bd.department_slug),
	       bd.demand_no, bd.allocated_revenue, bd.allocated_capital, bd.allocated_loans, bd.revised_estimate,
	       CASE WHEN EXISTS (SELECT 1 FROM budget_quarters bq WHERE bq.fiscal_year = bd.fiscal_year AND bq.department_slug = bd.department_slug)
	            THEN COALESCE((SELECT SUM(bq.expenditure) FROM budget_quarters bq WHERE bq.fiscal_year = bd.fiscal_year AND bq.department_slug = bd.department_slug), 0)
	            ELSE bd.spent_to_date END,
	       COALESCE((SELECT SUM(bq.income)      FROM budget_quarters bq WHERE bq.fiscal_year = bd.fiscal_year AND bq.department_slug = bd.department_slug), 0),
	       COALESCE((SELECT SUM(bq.debt_raised) FROM budget_quarters bq WHERE bq.fiscal_year = bd.fiscal_year AND bq.department_slug = bd.department_slug), 0),
	       COALESCE((SELECT SUM(bq.debt_repaid) FROM budget_quarters bq WHERE bq.fiscal_year = bd.fiscal_year AND bq.department_slug = bd.department_slug), 0),
	       bd.opening_debt,
	       CASE WHEN EXISTS (SELECT 1 FROM budget_quarters bq WHERE bq.fiscal_year = bd.fiscal_year AND bq.department_slug = bd.department_slug)
	            THEN COALESCE((SELECT SUM(bq.expenditure) FROM budget_quarters bq WHERE bq.fiscal_year = bd.fiscal_year AND bq.department_slug = bd.department_slug AND NULLIF(BTRIM(bq.source_url),'') IS NOT NULL), 0)
	            ELSE CASE WHEN NULLIF(BTRIM(bd.actuals_source_url),'') IS NOT NULL THEN bd.spent_to_date ELSE 0 END END,
	       COALESCE((SELECT SUM(bq.income) FROM budget_quarters bq WHERE bq.fiscal_year = bd.fiscal_year AND bq.department_slug = bd.department_slug AND NULLIF(BTRIM(bq.source_url),'') IS NOT NULL), 0),
	       COALESCE((SELECT SUM(bq.debt_raised) FROM budget_quarters bq WHERE bq.fiscal_year = bd.fiscal_year AND bq.department_slug = bd.department_slug AND NULLIF(BTRIM(bq.source_url),'') IS NOT NULL), 0),
	       COALESCE((SELECT SUM(bq.debt_repaid) FROM budget_quarters bq WHERE bq.fiscal_year = bd.fiscal_year AND bq.department_slug = bd.department_slug AND NULLIF(BTRIM(bq.source_url),'') IS NOT NULL), 0),
	       COALESCE((SELECT COUNT(*) FROM budget_quarters bq WHERE bq.fiscal_year = bd.fiscal_year AND bq.department_slug = bd.department_slug AND NULLIF(BTRIM(bq.source_url),'') IS NOT NULL AND (bq.income <> 0 OR bq.expenditure <> 0 OR bq.debt_raised <> 0 OR bq.debt_repaid <> 0)), 0),
	       COALESCE((SELECT COUNT(*) FROM budget_quarters bq WHERE bq.fiscal_year = bd.fiscal_year AND bq.department_slug = bd.department_slug AND NULLIF(BTRIM(bq.source_url),'') IS NULL AND (bq.income <> 0 OR bq.expenditure <> 0 OR bq.debt_raised <> 0 OR bq.debt_repaid <> 0)), 0),
	       to_char(bd.as_of_date, 'YYYY-MM-DD'), bd.note, bd.source_url,
	       bd.updated_by_name, bd.updated_at,
	       bd.actuals_note, bd.actuals_source_url, bd.actuals_updated_by_name, bd.actuals_updated_at
	FROM budget_departments bd
	LEFT JOIN departments d ON d.slug = bd.department_slug`

func scanDeptBudget(row pgx.Row) (DepartmentBudget, error) {
	var b DepartmentBudget
	var asOf *string
	var sourcedRows, unsourcedRows int
	err := row.Scan(&b.ID, &b.FiscalYear, &b.DepartmentSlug, &b.DepartmentName,
		&b.DemandNo, &b.AllocatedRevenue, &b.AllocatedCapital, &b.AllocatedLoans, &b.RevisedEstimate,
		&b.SpentToDate, &b.TotalIncome, &b.TotalBorrowed, &b.TotalRepaid, &b.OpeningDebt,
		&b.SourceLinkedSpentToDate, &b.SourceLinkedIncome, &b.SourceLinkedBorrowed, &b.SourceLinkedRepaid,
		&sourcedRows, &unsourcedRows,
		&asOf, &b.Note, &b.SourceURL, &b.UpdatedByName, &b.UpdatedAt,
		&b.ActualsNote, &b.ActualsSourceURL, &b.ActualsUpdatedByName, &b.ActualsUpdatedAt)
	if err != nil {
		return b, err
	}
	b.AsOfDate = asOf
	b.Allocated = b.AllocatedRevenue + b.AllocatedCapital + b.AllocatedLoans
	if b.Allocated > 0 {
		b.AllocationStatus = "published"
	} else {
		b.AllocationStatus = "not_published"
	}
	directActuals := b.SpentToDate != 0 || b.RevisedEstimate != nil || b.AsOfDate != nil
	directSourced := directActuals && b.ActualsSourceURL != ""
	switch {
	case (sourcedRows > 0 || directSourced) && unsourcedRows > 0:
		b.ActualsEvidenceStatus = "mixed"
	case sourcedRows > 0 || directSourced:
		b.ActualsEvidenceStatus = "source_linked"
	case unsourcedRows > 0 || directActuals:
		b.ActualsEvidenceStatus = "evidence_missing"
	default:
		b.ActualsEvidenceStatus = "not_reported"
	}
	b.NetBorrowing = b.TotalBorrowed - b.TotalRepaid
	b.ClosingDebt = b.OpeningDebt + b.NetBorrowing
	if b.Allocated > 0 {
		b.Utilisation = b.SpentToDate * 100 / b.Allocated
	}
	b.Sector = departmentSector(b.DepartmentSlug)
	return b, nil
}

func (s *BudgetStore) ListDepartments(ctx context.Context, fy string) ([]DepartmentBudget, error) {
	rows, err := s.pool.Query(ctx, deptBudgetSelect+`
		WHERE bd.fiscal_year = $1
		ORDER BY (bd.allocated_revenue + bd.allocated_capital + bd.allocated_loans) DESC`, fy)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []DepartmentBudget{}
	for rows.Next() {
		b, err := scanDeptBudget(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, b)
	}
	return out, rows.Err()
}

func (s *BudgetStore) GetDepartment(ctx context.Context, fy, slug string) (*DepartmentBudget, error) {
	b, err := scanDeptBudget(s.pool.QueryRow(ctx, deptBudgetSelect+`
		WHERE bd.fiscal_year = $1 AND bd.department_slug = $2`, fy, slug))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	if qs, qerr := s.ListQuarters(ctx, fy, slug); qerr == nil {
		b.Quarters = qs
	}
	return &b, nil
}

// DepartmentAllocationInput is the admin-set portion of a demand for grants.
type DepartmentAllocationInput struct {
	DemandNo         *int
	AllocatedRevenue float64
	AllocatedCapital float64
}

// pgExec is the Exec half of *pgxpool.Pool and pgx.Tx, so one write can run
// on its own or inside a caller's transaction.
type pgExec interface {
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
}

// UpsertAllocation sets a department's allocation (admin). Creates the row if
// absent; leaves the department-reported actuals untouched on update.
func (s *BudgetStore) UpsertAllocation(ctx context.Context, fy, slug string, in DepartmentAllocationInput) (*DepartmentBudget, error) {
	if err := upsertAllocation(ctx, s.pool, fy, slug, in); err != nil {
		return nil, err
	}
	return s.GetDepartment(ctx, fy, slug)
}

func upsertAllocation(ctx context.Context, db pgExec, fy, slug string, in DepartmentAllocationInput) error {
	_, err := db.Exec(ctx, `
		INSERT INTO budget_departments (fiscal_year, department_slug, demand_no, allocated_revenue, allocated_capital)
		VALUES ($1,$2,$3,$4,$5)
		ON CONFLICT (fiscal_year, department_slug) DO UPDATE SET
			demand_no = EXCLUDED.demand_no,
			allocated_revenue = EXCLUDED.allocated_revenue,
			allocated_capital = EXCLUDED.allocated_capital`,
		fy, slug, in.DemandNo, in.AllocatedRevenue, in.AllocatedCapital)
	return err
}

// DepartmentActualsInput is the live portion a department's officials maintain.
type DepartmentActualsInput struct {
	RevisedEstimate *float64
	SpentToDate     float64
	// Provenance: nil = not sent. Sent fields are always written. A field
	// that is not sent keeps its stored value while the amounts are
	// unchanged, and is cleared when they change — so editing another
	// column never erases a citation, and a citation never stays on a
	// number it does not support.
	AsOfDate  *string // "YYYY-MM-DD", "YYYY-MM" or ""
	Note      *string
	SourceURL *string
}

// actualsProvenance is what a department row stores for its direct actuals.
type actualsProvenance struct {
	revised   *float64
	spent     float64
	asOf      string
	note      string
	sourceURL string
}

func sameAmount(a, b *float64) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	return math.Abs(*a-*b) < 1e-9
}

// resolveActuals decides the provenance to store; write is false when the
// request changes nothing.
func resolveActuals(old actualsProvenance, in DepartmentActualsInput) (asOf, note, src string, write bool) {
	unchanged := sameAmount(old.revised, in.RevisedEstimate) && math.Abs(old.spent-in.SpentToDate) < 1e-9
	pick := func(sent *string, stored string) string {
		switch {
		case sent != nil:
			return *sent
		case unchanged:
			return stored
		}
		return ""
	}
	asOf, note, src = pick(in.AsOfDate, old.asOf), pick(in.Note, old.note), pick(in.SourceURL, old.sourceURL)
	if len(asOf) == 7 {
		// A <input type="month"> yields "YYYY-MM"; anchor it to the first of
		// the month so it casts cleanly to a DATE.
		asOf += "-01"
	}
	write = !unchanged || asOf != old.asOf || note != old.note || src != old.sourceURL
	return asOf, note, src, write
}

// UpdateActuals records a department's live expenditure. Creates the demand row
// (with zero allocation) if Finance has not set one yet, so a department can
// start reporting immediately. Stamps the editor's display name. Authorization
// is the handler's job. Provenance follows DepartmentActualsInput.
func (s *BudgetStore) UpdateActuals(ctx context.Context, fy, slug string, in DepartmentActualsInput, editorUserID string) (*DepartmentBudget, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)
	if err := updateActuals(ctx, tx, fy, slug, in, editorUserID); err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return s.GetDepartment(ctx, fy, slug)
}

// updateActuals is UpdateActuals' write inside the caller's transaction: it
// locks the row, resolves the provenance and writes only when something changed.
func updateActuals(ctx context.Context, tx pgx.Tx, fy, slug string, in DepartmentActualsInput, editorUserID string) error {
	var old actualsProvenance
	err := tx.QueryRow(ctx, `
		SELECT revised_estimate, spent_to_date, COALESCE(to_char(as_of_date, 'YYYY-MM-DD'), ''), actuals_note, actuals_source_url
		FROM budget_departments WHERE fiscal_year = $1 AND department_slug = $2 FOR UPDATE`, fy, slug).
		Scan(&old.revised, &old.spent, &old.asOf, &old.note, &old.sourceURL)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return err
	}
	asOfStr, note, src, write := resolveActuals(old, in)
	if !write {
		return nil
	}
	var asOf any
	if asOfStr != "" {
		asOf = asOfStr
	}
	_, err = tx.Exec(ctx, `
		INSERT INTO budget_departments (fiscal_year, department_slug, revised_estimate, spent_to_date, as_of_date, actuals_note, actuals_source_url, actuals_updated_by_name, actuals_updated_at, updated_by_name, updated_at)
		VALUES ($1,$2,$3,$4,$5::date,$6,$7,
			COALESCE((SELECT display_name FROM users WHERE id = $8::uuid), ''), now(),
			COALESCE((SELECT display_name FROM users WHERE id = $8::uuid), ''), now())
		ON CONFLICT (fiscal_year, department_slug) DO UPDATE SET
			revised_estimate = EXCLUDED.revised_estimate,
			spent_to_date = EXCLUDED.spent_to_date,
			as_of_date = EXCLUDED.as_of_date,
			actuals_note = EXCLUDED.actuals_note,
			actuals_source_url = EXCLUDED.actuals_source_url,
			actuals_updated_by_name = EXCLUDED.actuals_updated_by_name,
			actuals_updated_at = now(),
			updated_by_name = COALESCE((SELECT display_name FROM users WHERE id = $8::uuid), budget_departments.updated_by_name),
			updated_at = now()`,
		fy, slug, in.RevisedEstimate, in.SpentToDate, asOf, note, src, editorUserID)
	return err
}

// DepartmentRowInput is one Finance Portal row save: any subset of the
// allocation, the direct actuals and the opening debt (nil = unchanged).
type DepartmentRowInput struct {
	Allocation  *DepartmentAllocationInput
	Actuals     *DepartmentActualsInput
	OpeningDebt *float64
}

// Empty reports whether the save changes nothing.
func (in DepartmentRowInput) Empty() bool {
	return in.Allocation == nil && in.Actuals == nil && in.OpeningDebt == nil
}

// SaveDepartmentRow applies the parts of in that are set — allocation, then
// actuals, then opening debt, each exactly as its own endpoint writes it —
// in one transaction, so a failure in any part leaves the row as it was.
func (s *BudgetStore) SaveDepartmentRow(ctx context.Context, fy, slug string, in DepartmentRowInput, editorUserID string) (*DepartmentBudget, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)
	if in.Allocation != nil {
		if err := upsertAllocation(ctx, tx, fy, slug, *in.Allocation); err != nil {
			return nil, err
		}
	}
	if in.Actuals != nil {
		if err := updateActuals(ctx, tx, fy, slug, *in.Actuals, editorUserID); err != nil {
			return nil, err
		}
	}
	if in.OpeningDebt != nil {
		if err := setOpeningDebt(ctx, tx, fy, slug, *in.OpeningDebt, editorUserID); err != nil {
			return nil, err
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return s.GetDepartment(ctx, fy, slug)
}

// ---- Consolidated overview (public) ---------------------------------------

func (s *BudgetStore) Overview(ctx context.Context, fy string) (*BudgetOverview, error) {
	state, err := s.GetState(ctx, fy)
	if err != nil {
		return nil, err
	}
	depts, err := s.ListDepartments(ctx, fy)
	if err != nil {
		return nil, err
	}
	ov := &BudgetOverview{
		FiscalYear:        fy,
		State:             state,
		SectorAllocations: officialSectorAllocations(fy),
		Departments:       depts,
	}

	for i := range depts {
		ov.ConsolidatedSpent += depts[i].SourceLinkedSpentToDate
		if depts[i].UpdatedByName != "" {
			if ov.LastUpdatedAt == nil || depts[i].UpdatedAt.After(*ov.LastUpdatedAt) {
				t := depts[i].UpdatedAt
				ov.LastUpdatedAt = &t
				ov.LastUpdatedByName = depts[i].UpdatedByName
			}
		}
	}
	if state != nil {
		ov.RevenueReceipts = state.revenueReceipts()
		ov.TotalOutlay = state.totalOutlay()
		ov.StateLoan = state.GrossBorrowings
		ov.RevenueDeficit = state.RevenueExpenditure - ov.RevenueReceipts
		// The published fiscal deficit is distinct from gross borrowing and the
		// net increase in public debt. A simple outlay-minus-revenue fallback omits
		// non-debt capital receipts.
		if state.FiscalDeficitAmount != 0 {
			ov.FiscalDeficit = state.FiscalDeficitAmount
		} else {
			ov.FiscalDeficit = ov.TotalOutlay - ov.RevenueReceipts
		}
		if ov.TotalOutlay > 0 {
			ov.Utilisation = ov.ConsolidatedSpent * 100 / ov.TotalOutlay
		}
	}
	return ov, nil
}

// PublicDepartmentBudget removes reviewer-only actuals that do not have a
// supporting source. The evidence status is retained so citizens can see that
// a ledger entry is awaiting verification, but its unsourced values are never
// serialized as public facts.
func PublicDepartmentBudget(d DepartmentBudget) DepartmentBudget {
	d.SpentToDate = d.SourceLinkedSpentToDate
	d.TotalIncome = d.SourceLinkedIncome
	d.TotalBorrowed = d.SourceLinkedBorrowed
	d.TotalRepaid = d.SourceLinkedRepaid
	d.NetBorrowing = d.SourceLinkedBorrowed - d.SourceLinkedRepaid
	d.OpeningDebt = 0
	d.ClosingDebt = 0
	if d.Allocated > 0 {
		d.Utilisation = d.SourceLinkedSpentToDate * 100 / d.Allocated
	} else {
		d.Utilisation = 0
	}

	// Direct revised-estimate metadata is publishable only when the direct
	// actuals record itself has a source. Quarter sources are independent.
	if strings.TrimSpace(d.ActualsSourceURL) == "" {
		d.RevisedEstimate = nil
		d.AsOfDate = nil
		d.ActualsNote = ""
		d.ActualsUpdatedByName = ""
		d.ActualsUpdatedAt = nil
	}

	// The public department endpoint returns only source-linked quarters. An
	// outstanding balance is not emitted because the current schema has no
	// independently source-linked opening-balance field.
	publicQuarters := make([]QuarterEntry, 0, len(d.Quarters))
	for _, q := range d.Quarters {
		if strings.TrimSpace(q.SourceURL) == "" {
			continue
		}
		q.OutstandingDebt = 0
		q.UpdatedByName = ""
		publicQuarters = append(publicQuarters, q)
	}
	d.Quarters = publicQuarters
	return d
}

// PublicBudgetOverview returns a copy of the consolidated payload with every
// department passed through the evidence-safe public projection.
func PublicBudgetOverview(overview *BudgetOverview) *BudgetOverview {
	if overview == nil {
		return nil
	}
	public := *overview
	public.Departments = make([]DepartmentBudget, len(overview.Departments))
	for i, d := range overview.Departments {
		public.Departments[i] = PublicDepartmentBudget(d)
	}
	return &public
}

// publishedYearsSQL lists every year with budget data except drafts. A year
// is a draft only when its budget_state row says so; years that have
// department rows but no state row are published (seeded) data.
const publishedYearsSQL = `
	SELECT fiscal_year FROM budget_state WHERE publication_status = 'published'
	UNION SELECT fiscal_year FROM budget_departments
		WHERE fiscal_year NOT IN (SELECT fiscal_year FROM budget_state WHERE publication_status = 'draft')`

// LatestFiscalYear returns the most recent published year, or "" when no
// budget exists yet.
func (s *BudgetStore) LatestFiscalYear(ctx context.Context) (string, error) {
	var fy *string
	err := s.pool.QueryRow(ctx, publishedYearsSQL+` ORDER BY 1 DESC LIMIT 1`).Scan(&fy)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return "", nil
		}
		return "", err
	}
	if fy == nil {
		return "", nil
	}
	return *fy, nil
}

// ListYears returns the fiscal years with budget data, newest first; drafts
// only when includeDrafts.
func (s *BudgetStore) ListYears(ctx context.Context, includeDrafts bool) ([]string, error) {
	q := publishedYearsSQL
	if includeDrafts {
		q = `SELECT fiscal_year FROM budget_state UNION SELECT fiscal_year FROM budget_departments`
	}
	rows, err := s.pool.Query(ctx, q+` ORDER BY 1 DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []string{}
	for rows.Next() {
		var y string
		if err := rows.Scan(&y); err != nil {
			return nil, err
		}
		out = append(out, y)
	}
	return out, rows.Err()
}

// IsDraftYear reports whether fy was cloned forward and not yet published.
func (s *BudgetStore) IsDraftYear(ctx context.Context, fy string) (bool, error) {
	var draft bool
	err := s.pool.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM budget_state WHERE fiscal_year = $1 AND publication_status = 'draft')`, fy).Scan(&draft)
	return draft, err
}

// FiscalYearStatus is one year as the Finance Portal sees it.
type FiscalYearStatus struct {
	FiscalYear      string     `json:"fiscalYear"`
	Status          string     `json:"status"` // published | draft
	SourceURL       string     `json:"sourceUrl"`
	Note            string     `json:"note"`
	PublishedByName string     `json:"publishedByName"`
	PublishedAt     *time.Time `json:"publishedAt"`
}

// ListYearStatuses returns every year with budget data and its status, newest first.
func (s *BudgetStore) ListYearStatuses(ctx context.Context) ([]FiscalYearStatus, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT y.fiscal_year, COALESCE(bs.publication_status, 'published'), COALESCE(bs.source_url, ''),
		       COALESCE(bs.note, ''), COALESCE(bs.published_by_name, ''), bs.published_at
		FROM (SELECT fiscal_year FROM budget_state UNION SELECT fiscal_year FROM budget_departments) y
		LEFT JOIN budget_state bs ON bs.fiscal_year = y.fiscal_year
		ORDER BY 1 DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []FiscalYearStatus{}
	for rows.Next() {
		var y FiscalYearStatus
		if err := rows.Scan(&y.FiscalYear, &y.Status, &y.SourceURL, &y.Note, &y.PublishedByName, &y.PublishedAt); err != nil {
			return nil, err
		}
		out = append(out, y)
	}
	return out, rows.Err()
}

// ErrNotDraft is returned when publishing a year that is not a draft.
var ErrNotDraft = errors.New("fiscal year is not a draft")

// PublishFiscalYear makes a draft year public, recording the Finance
// Department document its figures now come from.
func (s *BudgetStore) PublishFiscalYear(ctx context.Context, fy, sourceURL, editorUserID string) (FiscalYearStatus, error) {
	tag, err := s.pool.Exec(ctx, `
		UPDATE budget_state SET publication_status = 'published', source_url = $2,
			published_by_name = COALESCE((SELECT display_name FROM users WHERE id = $3::uuid), 'Finance Portal'),
			published_at = now(), updated_at = now()
		WHERE fiscal_year = $1 AND publication_status = 'draft'`, fy, sourceURL, editorUserID)
	if err != nil {
		return FiscalYearStatus{}, err
	}
	if tag.RowsAffected() == 0 {
		return FiscalYearStatus{}, ErrNotDraft
	}
	all, err := s.ListYearStatuses(ctx)
	if err != nil {
		return FiscalYearStatus{}, err
	}
	for _, y := range all {
		if y.FiscalYear == fy {
			return y, nil
		}
	}
	return FiscalYearStatus{}, pgx.ErrNoRows
}
