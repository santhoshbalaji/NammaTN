package store

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"strings"

	"github.com/jackc/pgx/v5"

	"nammatn/backend/internal/budgetdata"
)

// Demand-book integration: the 55 RBE 2026-27 demand books (+ Debt Charges and
// Public Debt Repayment) are the official per-demand source. They replace the
// speech-stated totals and the old 2025-26 estimates as the basis of every
// department allocation, and add the head-of-department and major-head drill
// down. All amounts are ₹ crore.

// demandBookURLPrefix identifies a budget_departments row managed by the
// demand-book roll-up (an admin override with any other source is left alone).
const demandBookURLPrefix = "https://financedept.tn.gov.in/en/my-documents/2020/07/"

// stateWideChargeDemands are demands that are statewide committed charges
// administered by the Finance Department rather than a department's own
// programme: Pension (50), Debt Charges / interest (56) and Public Debt
// Repayment (57). They are shown per demand but not rolled into any department.
var stateWideChargeDemands = map[int]bool{50: true, 56: true, 57: true}

// IsStatewideChargeDemand reports whether a demand number is a statewide
// committed charge (pension, debt charges, public debt repayment).
func IsStatewideChargeDemand(n int) bool { return stateWideChargeDemands[n] }

// demandDepartment maps a demand number to the department that administers it,
// from the reviewed RBE demand registry.
func demandDepartment() map[int]string {
	out := map[int]string{56: "finance", 57: "finance"}
	for _, d := range budgetDemandSeeds {
		out[d.DemandNo] = d.DepartmentSlug
	}
	return out
}

type deptRollup struct {
	revenue, capital, loans float64
	demands                 []int
	url                     string
}

// demandBookRollup sums the net demand-book figures per department for one
// fiscal year: "2026-27" uses the RBE column, "2025-26" the Revised Estimate.
func demandBookRollup(book budgetdata.Book, fy string) map[string]*deptRollup {
	col := func(n budgetdata.NetTotals) float64 { return n.RBE2026_27 }
	if fy == "2025-26" {
		col = func(n budgetdata.NetTotals) float64 { return n.RE2025_26 }
	}
	depts := demandDepartment()
	out := map[string]*deptRollup{}
	for _, d := range book.Demands {
		slug := depts[d.DemandNo]
		if slug == "" || stateWideChargeDemands[d.DemandNo] {
			continue
		}
		s := d.NetSplit(col)
		r := out[slug]
		if r == nil {
			r = &deptRollup{url: d.SourceURL}
			out[slug] = r
		}
		r.revenue += s.Revenue
		r.capital += s.Capital
		r.loans += s.Loan
		r.demands = append(r.demands, d.DemandNo)
	}
	return out
}

func demandList(nos []int) string {
	sort.Ints(nos)
	parts := make([]string, len(nos))
	for i, n := range nos {
		parts[i] = fmt.Sprintf("%d", n)
	}
	if len(parts) == 1 {
		return "Demand " + parts[0]
	}
	return "Demands " + strings.Join(parts, ", ")
}

// applyDemandBookAllocations rewrites the managed 2025-26 and 2026-27
// department rows from the demand books. Rows edited by an admin to another
// source are not touched.
func (s *BudgetStore) applyDemandBookAllocations(ctx context.Context) (int, error) {
	// The roll-up is the RBE 2026-27 books' (RBE and RE columns). A later
	// year's books are not rolled into allocations here (plan PR 8).
	book, ok, err := budgetdata.DemandBooksFor(transparencyFY)
	if err != nil {
		return 0, err
	}
	if !ok {
		return 0, fmt.Errorf("demand books: no %s edition", transparencyFY)
	}
	// Remove placeholder actuals that never had a source: the old 2025-26 seed
	// carried invented "provisional" spend figures, and one test quarter row
	// (Finance, Q1 2026-27, income 200 / expenditure 300 / repaid 10 — the fixture of
	// TestBudgetPublicTotalsRequireQuarterEvidence) reached production.
	if _, err := s.pool.Exec(ctx, `
		UPDATE budget_departments SET spent_to_date = 0, note = ''
		WHERE note = 'Provisional — awaiting department confirmation' AND COALESCE(actuals_source_url, '') = ''`); err != nil {
		return 0, err
	}
	if _, err := s.pool.Exec(ctx, `
		DELETE FROM budget_quarters
		WHERE fiscal_year = '2026-27' AND department_slug = 'finance' AND quarter = 1
		  AND income = 200 AND expenditure = 300 AND debt_repaid = 10 AND BTRIM(source_url) = '' AND BTRIM(note) = ''`); err != nil {
		return 0, err
	}
	// The fixture's expenditure was also persisted on the department row.
	if _, err := s.pool.Exec(ctx, `
		UPDATE budget_departments bd SET spent_to_date = 0
		WHERE bd.fiscal_year = '2026-27' AND bd.department_slug = 'finance' AND bd.spent_to_date = 300
		  AND COALESCE(bd.actuals_source_url, '') = '' AND bd.revised_estimate IS NULL AND bd.as_of_date IS NULL
		  AND NOT EXISTS (SELECT 1 FROM budget_quarters bq WHERE bq.fiscal_year = bd.fiscal_year AND bq.department_slug = bd.department_slug)`); err != nil {
		return 0, err
	}
	n := 0
	for _, fy := range []string{"2025-26", "2026-27"} {
		label := "RBE 2026-27"
		if fy == "2025-26" {
			label = "Revised Estimate 2025-26"
		}
		covered := []string{}
		for slug, r := range demandBookRollup(book, fy) {
			covered = append(covered, slug)
			var demandNo any
			if len(r.demands) == 1 {
				demandNo = r.demands[0]
			}
			note := fmt.Sprintf("%s net expenditure from the official RBE 2026-27 demand book(s): %s.", label, demandList(r.demands))
			ct, err := s.pool.Exec(ctx, `
				INSERT INTO budget_departments (fiscal_year, department_slug, demand_no, allocated_revenue, allocated_capital, allocated_loans,
					source_url, note, updated_by_name, updated_at)
				VALUES ($1, $2, $3, $4, $5, $6, $7, $8, 'Demand books', now())
				ON CONFLICT (fiscal_year, department_slug) DO UPDATE SET
					demand_no = EXCLUDED.demand_no,
					allocated_revenue = EXCLUDED.allocated_revenue,
					allocated_capital = EXCLUDED.allocated_capital,
					allocated_loans = EXCLUDED.allocated_loans,
					source_url = EXCLUDED.source_url,
					note = EXCLUDED.note,
					updated_by_name = EXCLUDED.updated_by_name,
					updated_at = now()
				WHERE budget_departments.source_url IN ('', $9, $10) OR budget_departments.source_url LIKE $11 || '%'`,
				fy, slug, demandNo, round2(r.revenue), round2(r.capital), round2(r.loans), r.url, note,
				rbeSpeechURL, budgetAllocationSource, demandBookURLPrefix)
			if err != nil {
				return n, err
			}
			n += int(ct.RowsAffected())
		}
		// Department rows no demand book covers stay listed for navigation but
		// carry no allocation rather than a prior estimate.
		ct, err := s.pool.Exec(ctx, `
			UPDATE budget_departments SET allocated_revenue = 0, allocated_capital = 0, allocated_loans = 0, demand_no = NULL,
				note = 'No demand for grants of its own in the RBE 2026-27 demand books; expenditure sits under the administering department''s demand.',
				updated_at = now()
			WHERE fiscal_year = $1 AND NOT (department_slug = ANY($2))
			  AND (source_url IN ('', $3, $4) OR source_url LIKE $5 || '%')
			  AND (allocated_revenue <> 0 OR allocated_capital <> 0 OR allocated_loans <> 0 OR demand_no IS NOT NULL)`,
			fy, covered, rbeSpeechURL, budgetAllocationSource, demandBookURLPrefix)
		if err != nil {
			return n, err
		}
		n += int(ct.RowsAffected())
	}

	return n, nil
}

func round2(v float64) float64 {
	if v < 0 {
		return -round2(-v)
	}
	return float64(int64(v*100+0.5)) / 100
}

// ---- Demand-book detail (transparency store) -------------------------------

// BudgetDemandUnit is one head of department inside a demand (gross RBE).
type BudgetDemandUnit struct {
	Code         string  `json:"code"`
	Name         string  `json:"name"`
	VotedRevenue float64 `json:"votedRevenue"`
	VotedCapital float64 `json:"votedCapital"`
	VotedLoan    float64 `json:"votedLoan"`
	ChargedTotal float64 `json:"chargedTotal"`
	Total        float64 `json:"total"`
	SourcePages  string  `json:"sourcePages"`
}

// BudgetDemandHead is one major head of a demand's net expenditure table.
// Values is keyed by the demand's column keys (BudgetDemand.Columns); the
// four named figures are the RBE 2026-27 book's columns, kept for existing
// readers (deprecated).
type BudgetDemandHead struct {
	MajorHead  string             `json:"majorHead"`
	Name       string             `json:"name"`
	Accounts   float64            `json:"accounts2024_25"`
	Revised    float64            `json:"re2025_26"`
	Interim    float64            `json:"ibe2026_27"`
	RevisedBud float64            `json:"rbe2026_27"`
	Values     map[string]float64 `json:"values,omitempty"`
}

// BudgetDemandDetail is the full drill-down of one demand.
type BudgetDemandDetail struct {
	BudgetDemand
	Units []BudgetDemandUnit `json:"units"`
	Heads []BudgetDemandHead `json:"majorHeads"`
}

func (s *BudgetTransparencyStore) ensureDemandBookSchema(ctx context.Context) error {
	_, err := s.pool.Exec(ctx, `
		ALTER TABLE budget_demands ADD COLUMN IF NOT EXISTS book_revenue NUMERIC;
		ALTER TABLE budget_demands ADD COLUMN IF NOT EXISTS book_capital NUMERIC;
		ALTER TABLE budget_demands ADD COLUMN IF NOT EXISTS book_loan NUMERIC;
		ALTER TABLE budget_demands ADD COLUMN IF NOT EXISTS book_total NUMERIC;
		ALTER TABLE budget_demands ADD COLUMN IF NOT EXISTS book_voted NUMERIC;
		ALTER TABLE budget_demands ADD COLUMN IF NOT EXISTS book_charged NUMERIC;
		ALTER TABLE budget_demands ADD COLUMN IF NOT EXISTS net_accounts_2024_25 NUMERIC;
		ALTER TABLE budget_demands ADD COLUMN IF NOT EXISTS net_re_2025_26 NUMERIC;
		ALTER TABLE budget_demands ADD COLUMN IF NOT EXISTS net_ibe_2026_27 NUMERIC;
		ALTER TABLE budget_demands ADD COLUMN IF NOT EXISTS net_rbe_2026_27 NUMERIC;
		ALTER TABLE budget_demands ADD COLUMN IF NOT EXISTS statewide_charge BOOLEAN NOT NULL DEFAULT false;

		CREATE TABLE IF NOT EXISTS budget_demand_units (
			fiscal_year TEXT NOT NULL,
			version TEXT NOT NULL,
			demand_no INTEGER NOT NULL,
			unit_code TEXT NOT NULL,
			name TEXT NOT NULL,
			voted_revenue NUMERIC NOT NULL DEFAULT 0,
			voted_capital NUMERIC NOT NULL DEFAULT 0,
			voted_loan NUMERIC NOT NULL DEFAULT 0,
			charged_total NUMERIC NOT NULL DEFAULT 0,
			total NUMERIC NOT NULL DEFAULT 0,
			source_pages TEXT NOT NULL DEFAULT '',
			sort_order INTEGER NOT NULL DEFAULT 0,
			PRIMARY KEY (fiscal_year, version, demand_no, unit_code)
		);
		CREATE TABLE IF NOT EXISTS budget_demand_heads (
			fiscal_year TEXT NOT NULL,
			version TEXT NOT NULL,
			demand_no INTEGER NOT NULL,
			major_head TEXT NOT NULL,
			name TEXT NOT NULL,
			accounts_2024_25 NUMERIC NOT NULL DEFAULT 0,
			re_2025_26 NUMERIC NOT NULL DEFAULT 0,
			ibe_2026_27 NUMERIC NOT NULL DEFAULT 0,
			rbe_2026_27 NUMERIC NOT NULL DEFAULT 0,
			sort_order INTEGER NOT NULL DEFAULT 0,
			PRIMARY KEY (fiscal_year, version, demand_no, major_head)
		);

		-- Year-agnostic figures (docs/budget-rollover-plan.md §2): each book's
		-- columns described once, values keyed by column key. Additive: the
		-- named 2026-27 columns above stay and keep being written.
		ALTER TABLE budget_demands ADD COLUMN IF NOT EXISTS net_figures JSONB;
		ALTER TABLE budget_demand_heads ADD COLUMN IF NOT EXISTS figures JSONB;
		CREATE TABLE IF NOT EXISTS budget_demand_columns (
			fiscal_year TEXT NOT NULL,
			version TEXT NOT NULL,
			key TEXT NOT NULL,
			position INTEGER NOT NULL,
			column_year TEXT NOT NULL DEFAULT '',
			stage TEXT NOT NULL,
			label TEXT NOT NULL,
			PRIMARY KEY (fiscal_year, version, key)
		);
		INSERT INTO budget_demand_columns (fiscal_year, version, key, position, column_year, stage, label) VALUES
			('2026-27', 'RBE', 'accounts_2024_25', 0, '2024-25', 'accounts', 'Accounts 2024-25'),
			('2026-27', 'RBE', 're_2025_26', 1, '2025-26', 're', 'RE 2025-26'),
			('2026-27', 'RBE', 'ibe_2026_27', 2, '2026-27', 'ibe', 'IBE 2026-27'),
			('2026-27', 'RBE', 'rbe_2026_27', 3, '2026-27', 'rbe', 'RBE 2026-27')
		ON CONFLICT DO NOTHING;
		UPDATE budget_demands SET net_figures = jsonb_build_object(
				'accounts_2024_25', net_accounts_2024_25, 're_2025_26', net_re_2025_26,
				'ibe_2026_27', net_ibe_2026_27, 'rbe_2026_27', net_rbe_2026_27)
			WHERE fiscal_year = '2026-27' AND version = 'RBE' AND net_figures IS NULL AND net_rbe_2026_27 IS NOT NULL;
		UPDATE budget_demand_heads SET figures = jsonb_build_object(
				'accounts_2024_25', accounts_2024_25, 're_2025_26', re_2025_26,
				'ibe_2026_27', ibe_2026_27, 'rbe_2026_27', rbe_2026_27)
			WHERE fiscal_year = '2026-27' AND version = 'RBE' AND figures IS NULL;`)
	return err
}

// figuresJSON encodes keyed figures for a JSONB column.
func figuresJSON(v map[string]float64) (string, error) {
	if v == nil {
		v = map[string]float64{}
	}
	b, err := json.Marshal(v)
	return string(b), err
}

// decodeFigures reads a JSONB figures column (nil when NULL).
func decodeFigures(raw *string) (map[string]float64, error) {
	if raw == nil {
		return nil, nil
	}
	out := map[string]float64{}
	if err := json.Unmarshal([]byte(*raw), &out); err != nil {
		return nil, fmt.Errorf("decode figures: %w", err)
	}
	return out, nil
}

// writeDemandColumns replaces the column metadata of one book.
func writeDemandColumns(ctx context.Context, tx pgx.Tx, fy, version string, cols []budgetdata.FigureColumn) error {
	if _, err := tx.Exec(ctx, `DELETE FROM budget_demand_columns WHERE fiscal_year = $1 AND version = $2`, fy, version); err != nil {
		return err
	}
	for i, c := range cols {
		if _, err := tx.Exec(ctx, `
			INSERT INTO budget_demand_columns (fiscal_year, version, key, position, column_year, stage, label)
			VALUES ($1, $2, $3, $4, $5, $6, $7)`, fy, version, c.Key, i, c.FiscalYear, c.Stage, c.Label); err != nil {
			return err
		}
	}
	return nil
}

// demandColumns returns each version's column metadata for a year.
func (s *BudgetTransparencyStore) demandColumns(ctx context.Context, fy string) (map[string][]budgetdata.FigureColumn, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT version, key, column_year, stage, label FROM budget_demand_columns
		WHERE fiscal_year = $1 ORDER BY version, position`, fy)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string][]budgetdata.FigureColumn{}
	for rows.Next() {
		var version string
		var c budgetdata.FigureColumn
		if err := rows.Scan(&version, &c.Key, &c.FiscalYear, &c.Stage, &c.Label); err != nil {
			return nil, err
		}
		out[version] = append(out[version], c)
	}
	return out, rows.Err()
}

// seedDemandBooks writes the demand-book totals, units and major heads. It runs
// after the demand registry seed so every demand row exists; Debt Charges (56)
// and Public Debt Repayment (57) are added as statewide charge rows.
func (s *BudgetTransparencyStore) seedDemandBooks(ctx context.Context) error {
	years, err := budgetdata.DemandBookYears()
	if err != nil {
		return err
	}
	for _, fy := range years {
		book, _, err := budgetdata.DemandBooksFor(fy)
		if err != nil {
			return err
		}
		if fy == transparencyFY {
			err = s.seedRBEDemandBook(ctx, book)
		} else {
			err = s.seedDemandBookEdition(ctx, book)
		}
		if err != nil {
			return fmt.Errorf("demand books %s: %w", fy, err)
		}
	}
	return nil
}

// DemandBookVersion is the version ("RBE", "BE", …) of a year's demand books,
// "RBE" when none is on file.
func DemandBookVersion(fy string) string {
	if b, ok, err := budgetdata.DemandBooksFor(fy); err == nil && ok && b.Version != "" {
		return b.Version
	}
	return "RBE"
}

// seedRBEDemandBook writes the RBE 2026-27 books onto the demand registry rows
// seeded from budgetDemandSeeds.
func (s *BudgetTransparencyStore) seedRBEDemandBook(ctx context.Context, book budgetdata.Book) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	if err := writeDemandColumns(ctx, tx, transparencyFY, "RBE", book.Columns); err != nil {
		return err
	}
	extra := map[int]string{56: "Debt servicing", 57: "Debt servicing"}
	for _, d := range book.Demands {
		g := d.Gross()
		var voted, charged float64
		if d.Voted != nil {
			voted = d.Voted.Total
		}
		if d.Charged != nil {
			charged = d.Charged.Total
		}
		if group, ok := extra[d.DemandNo]; ok {
			if _, err := tx.Exec(ctx, `
				INSERT INTO budget_demands (fiscal_year, version, demand_no, demand_title, parent_group, department_slug,
					allocation_scope, scope_note, key_content, data_completeness_status, source_publication_no, updated_at)
				VALUES ($1, 'RBE', $2, $3, $4, 'finance', 'statewide', 'Statewide committed charge administered by the Finance Department.',
					'', 'demand_book', $5, now())
				ON CONFLICT (fiscal_year, version, demand_no) DO UPDATE SET demand_title = EXCLUDED.demand_title,
					parent_group = EXCLUDED.parent_group, allocation_scope = EXCLUDED.allocation_scope, scope_note = EXCLUDED.scope_note,
					source_publication_no = EXCLUDED.source_publication_no, updated_at = now()`,
				transparencyFY, d.DemandNo, titleCase(d.Title), group, fmt.Sprintf("%d", d.DemandNo)); err != nil {
				return err
			}
		}
		netFigures, err := figuresJSON(d.Net.Values)
		if err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `
			UPDATE budget_demands SET book_revenue = $3, book_capital = $4, book_loan = $5, book_total = $6,
				book_voted = $7, book_charged = $8, net_accounts_2024_25 = $9, net_re_2025_26 = $10,
				net_ibe_2026_27 = $11, net_rbe_2026_27 = $12, statewide_charge = $13,
				source_page = $14, net_figures = $15::jsonb, data_completeness_status = 'demand_book', updated_at = now()
			WHERE fiscal_year = $1 AND version = 'RBE' AND demand_no = $2`,
			transparencyFY, d.DemandNo, g.Revenue, g.Capital, g.Loan, g.Total, voted, charged,
			d.Net.Accounts2024_25, d.Net.RE2025_26, d.Net.IBE2026_27, d.Net.RBE2026_27,
			stateWideChargeDemands[d.DemandNo], fmt.Sprintf("%d", d.GrossPage), netFigures); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `DELETE FROM budget_demand_units WHERE fiscal_year = $1 AND version = 'RBE' AND demand_no = $2`, transparencyFY, d.DemandNo); err != nil {
			return err
		}
		for i, u := range d.Units {
			var vr, vc, vl, ch float64
			if u.Voted != nil {
				vr, vc, vl = u.Voted.Revenue, u.Voted.Capital, u.Voted.Loan
			}
			if u.Charged != nil {
				ch = u.Charged.Total
			}
			if _, err := tx.Exec(ctx, `
				INSERT INTO budget_demand_units (fiscal_year, version, demand_no, unit_code, name, voted_revenue, voted_capital,
					voted_loan, charged_total, total, source_pages, sort_order)
				VALUES ($1, 'RBE', $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)`,
				transparencyFY, d.DemandNo, u.Code, u.Name, vr, vc, vl, ch, u.Total(), u.Pages, i); err != nil {
				return err
			}
		}
		if _, err := tx.Exec(ctx, `DELETE FROM budget_demand_heads WHERE fiscal_year = $1 AND version = 'RBE' AND demand_no = $2`, transparencyFY, d.DemandNo); err != nil {
			return err
		}
		for i, h := range d.MajorHeads {
			figures, err := figuresJSON(h.Values)
			if err != nil {
				return err
			}
			// A major head printed twice in one book is summed, column by
			// column, in NUMERIC like the named columns.
			if _, err := tx.Exec(ctx, `
				INSERT INTO budget_demand_heads (fiscal_year, version, demand_no, major_head, name, accounts_2024_25,
					re_2025_26, ibe_2026_27, rbe_2026_27, sort_order, figures)
				VALUES ($1, 'RBE', $2, $3, $4, $5, $6, $7, $8, $9, $10::jsonb)
				ON CONFLICT (fiscal_year, version, demand_no, major_head) DO UPDATE SET
					accounts_2024_25 = budget_demand_heads.accounts_2024_25 + EXCLUDED.accounts_2024_25,
					re_2025_26 = budget_demand_heads.re_2025_26 + EXCLUDED.re_2025_26,
					ibe_2026_27 = budget_demand_heads.ibe_2026_27 + EXCLUDED.ibe_2026_27,
					rbe_2026_27 = budget_demand_heads.rbe_2026_27 + EXCLUDED.rbe_2026_27,
					figures = `+sumFiguresSQL,
				transparencyFY, d.DemandNo, h.Code, titleCase(h.Name), h.Accounts2024_25, h.RE2025_26, h.IBE2026_27, h.RBE2026_27, i, figures); err != nil {
				return err
			}
		}
	}
	return tx.Commit(ctx)
}

// namedFigure returns the column's value for a legacy named column, or nil
// when the book has no such column.
func namedFigure(n budgetdata.NetTotals, key string) *float64 {
	if v, ok := n.Values[key]; ok {
		return &v
	}
	return nil
}

// seedDemandBookEdition writes a later year's books (any column layout). Each
// demand row is created for the year with the title the book prints; its
// department, group and scope are carried forward from the newest earlier
// row with the same demand number (renumbering is checked at ingestion,
// docs/budget-rollover-plan.md §4). The named 2026-27 columns are left NULL
// (0 for major heads) unless the book has that column. Rows stay out of
// public reads until the year is published (ListDemands).
func (s *BudgetTransparencyStore) seedDemandBookEdition(ctx context.Context, book budgetdata.Book) error {
	fy, version := book.FiscalYear, book.Version
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	if err := writeDemandColumns(ctx, tx, fy, version, book.Columns); err != nil {
		return err
	}
	depts := demandDepartment()
	for _, d := range book.Demands {
		g := d.Gross()
		var voted, charged float64
		if d.Voted != nil {
			voted = d.Voted.Total
		}
		if d.Charged != nil {
			charged = d.Charged.Total
		}
		scope := "unallocated"
		if stateWideChargeDemands[d.DemandNo] {
			scope = "statewide"
		}
		netFigures, err := figuresJSON(d.Net.Values)
		if err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO budget_demands (fiscal_year, version, demand_no, demand_title, parent_group, department_slug,
				allocation_scope, scope_note, data_completeness_status, source_publication_no, updated_at)
			SELECT $1, $2, $3, $4, COALESCE(p.parent_group, ''), COALESCE(p.department_slug, $5),
				COALESCE(p.allocation_scope, $6), COALESCE(p.scope_note, ''), 'demand_book', $7, now()
			FROM (SELECT 1) one
			LEFT JOIN LATERAL (SELECT parent_group, department_slug, allocation_scope, scope_note FROM budget_demands
				WHERE demand_no = $3 AND fiscal_year < $1 ORDER BY fiscal_year DESC LIMIT 1) p ON true
			ON CONFLICT (fiscal_year, version, demand_no) DO UPDATE SET demand_title = EXCLUDED.demand_title,
				source_publication_no = EXCLUDED.source_publication_no, updated_at = now()`,
			fy, version, d.DemandNo, titleCase(d.Title), depts[d.DemandNo], scope, fmt.Sprintf("%d", d.DemandNo)); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `
			UPDATE budget_demands SET book_revenue = $4, book_capital = $5, book_loan = $6, book_total = $7,
				book_voted = $8, book_charged = $9, net_accounts_2024_25 = $10, net_re_2025_26 = $11,
				net_ibe_2026_27 = $12, net_rbe_2026_27 = $13, statewide_charge = $14,
				source_page = $15, net_figures = $16::jsonb, data_completeness_status = 'demand_book', updated_at = now()
			WHERE fiscal_year = $1 AND version = $2 AND demand_no = $3`,
			fy, version, d.DemandNo, g.Revenue, g.Capital, g.Loan, g.Total, voted, charged,
			namedFigure(d.Net, "accounts_2024_25"), namedFigure(d.Net, "re_2025_26"),
			namedFigure(d.Net, "ibe_2026_27"), namedFigure(d.Net, "rbe_2026_27"),
			stateWideChargeDemands[d.DemandNo], fmt.Sprintf("%d", d.GrossPage), netFigures); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `DELETE FROM budget_demand_units WHERE fiscal_year = $1 AND version = $2 AND demand_no = $3`, fy, version, d.DemandNo); err != nil {
			return err
		}
		for i, u := range d.Units {
			var vr, vc, vl, ch float64
			if u.Voted != nil {
				vr, vc, vl = u.Voted.Revenue, u.Voted.Capital, u.Voted.Loan
			}
			if u.Charged != nil {
				ch = u.Charged.Total
			}
			if _, err := tx.Exec(ctx, `
				INSERT INTO budget_demand_units (fiscal_year, version, demand_no, unit_code, name, voted_revenue, voted_capital,
					voted_loan, charged_total, total, source_pages, sort_order)
				VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)`,
				fy, version, d.DemandNo, u.Code, u.Name, vr, vc, vl, ch, u.Total(), u.Pages, i); err != nil {
				return err
			}
		}
		if _, err := tx.Exec(ctx, `DELETE FROM budget_demand_heads WHERE fiscal_year = $1 AND version = $2 AND demand_no = $3`, fy, version, d.DemandNo); err != nil {
			return err
		}
		for i, h := range d.MajorHeads {
			figures, err := figuresJSON(h.Values)
			if err != nil {
				return err
			}
			if _, err := tx.Exec(ctx, `
				INSERT INTO budget_demand_heads (fiscal_year, version, demand_no, major_head, name, accounts_2024_25,
					re_2025_26, ibe_2026_27, rbe_2026_27, sort_order, figures)
				VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11::jsonb)
				ON CONFLICT (fiscal_year, version, demand_no, major_head) DO UPDATE SET
					accounts_2024_25 = budget_demand_heads.accounts_2024_25 + EXCLUDED.accounts_2024_25,
					re_2025_26 = budget_demand_heads.re_2025_26 + EXCLUDED.re_2025_26,
					ibe_2026_27 = budget_demand_heads.ibe_2026_27 + EXCLUDED.ibe_2026_27,
					rbe_2026_27 = budget_demand_heads.rbe_2026_27 + EXCLUDED.rbe_2026_27,
					figures = `+sumFiguresSQL,
				fy, version, d.DemandNo, h.Code, titleCase(h.Name), h.Accounts2024_25, h.RE2025_26, h.IBE2026_27, h.RBE2026_27, i, figures); err != nil {
				return err
			}
		}
	}
	return tx.Commit(ctx)
}

// sumFiguresSQL adds EXCLUDED.figures into budget_demand_heads.figures key by key.
const sumFiguresSQL = `(SELECT COALESCE(jsonb_object_agg(k,
		COALESCE((budget_demand_heads.figures->>k)::numeric, 0) + COALESCE((EXCLUDED.figures->>k)::numeric, 0)), '{}'::jsonb)
	FROM jsonb_object_keys(COALESCE(budget_demand_heads.figures, '{}'::jsonb) || EXCLUDED.figures) AS k)`

// titleCase turns the books' upper-case titles into readable title case while
// keeping short connector words lower-case.
func titleCase(s string) string {
	small := map[string]bool{"and": true, "of": true, "on": true, "for": true, "the": true, "to": true, "in": true, "or": true, "by": true, "etc": true}
	words := strings.Fields(strings.ToLower(s))
	for i, w := range words {
		if i > 0 && small[strings.Trim(w, "(),.")] {
			continue
		}
		words[i] = capitalizeWord(w)
	}
	return strings.Join(words, " ")
}

func capitalizeWord(w string) string {
	for i, r := range w {
		if r >= 'a' && r <= 'z' {
			return w[:i] + strings.ToUpper(string(r)) + w[i+1:]
		}
		if r >= 'A' && r <= 'Z' {
			return w
		}
	}
	return w
}

// DemandDetail returns one demand with its heads of department and major heads.
func (s *BudgetTransparencyStore) DemandDetail(ctx context.Context, fy string, demandNo int) (*BudgetDemandDetail, error) {
	fy, err := s.resolveYear(ctx, fy)
	if err != nil {
		return nil, err
	}
	version := DemandBookVersion(fy)
	demands, err := s.ListDemands(ctx, fy, version, "")
	if err != nil {
		return nil, err
	}
	var out *BudgetDemandDetail
	for _, d := range demands {
		if d.DemandNo == demandNo {
			out = &BudgetDemandDetail{BudgetDemand: d}
			break
		}
	}
	if out == nil {
		return nil, ErrNotFound
	}
	rows, err := s.pool.Query(ctx, `
		SELECT unit_code, name, voted_revenue::float8, voted_capital::float8, voted_loan::float8, charged_total::float8, total::float8, source_pages
		FROM budget_demand_units WHERE fiscal_year = $1 AND version = $3 AND demand_no = $2 ORDER BY sort_order`, fy, demandNo, version)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out.Units = []BudgetDemandUnit{}
	for rows.Next() {
		var u BudgetDemandUnit
		if err := rows.Scan(&u.Code, &u.Name, &u.VotedRevenue, &u.VotedCapital, &u.VotedLoan, &u.ChargedTotal, &u.Total, &u.SourcePages); err != nil {
			return nil, err
		}
		out.Units = append(out.Units, u)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	hrows, err := s.pool.Query(ctx, `
		SELECT major_head, name, accounts_2024_25::float8, re_2025_26::float8, ibe_2026_27::float8, rbe_2026_27::float8, figures::text
		FROM budget_demand_heads WHERE fiscal_year = $1 AND version = $3 AND demand_no = $2 ORDER BY sort_order`, fy, demandNo, version)
	if err != nil {
		return nil, err
	}
	defer hrows.Close()
	out.Heads = []BudgetDemandHead{}
	for hrows.Next() {
		var h BudgetDemandHead
		var figures *string
		if err := hrows.Scan(&h.MajorHead, &h.Name, &h.Accounts, &h.Revised, &h.Interim, &h.RevisedBud, &figures); err != nil {
			return nil, err
		}
		if h.Values, err = decodeFigures(figures); err != nil {
			return nil, err
		}
		out.Heads = append(out.Heads, h)
	}
	return out, hrows.Err()
}

// DepartmentDemandDetails returns every demand a department administers in
// the year's book version (RBE for 2026-27)
// (statewide charges included, flagged by StatewideCharge), each with its
// heads of department and major heads, in demand order. Three queries however
// many demands the department has.
func (s *BudgetTransparencyStore) DepartmentDemandDetails(ctx context.Context, fy, department string) ([]BudgetDemandDetail, error) {
	fy, err := s.resolveYear(ctx, fy)
	if err != nil {
		return nil, err
	}
	version := DemandBookVersion(fy)
	demands, err := s.ListDemands(ctx, fy, version, department)
	if err != nil {
		return nil, err
	}
	out := make([]BudgetDemandDetail, len(demands))
	byNo := make(map[int]*BudgetDemandDetail, len(demands))
	nos := make([]int, len(demands))
	for i, d := range demands {
		out[i] = BudgetDemandDetail{BudgetDemand: d, Units: []BudgetDemandUnit{}, Heads: []BudgetDemandHead{}}
		byNo[d.DemandNo] = &out[i]
		nos[i] = d.DemandNo
	}
	if len(nos) == 0 {
		return out, nil
	}
	rows, err := s.pool.Query(ctx, `
		SELECT demand_no, unit_code, name, voted_revenue::float8, voted_capital::float8, voted_loan::float8, charged_total::float8, total::float8, source_pages
		FROM budget_demand_units WHERE fiscal_year = $1 AND version = $3 AND demand_no = ANY($2) ORDER BY demand_no, sort_order`, fy, nos, version)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var no int
		var u BudgetDemandUnit
		if err := rows.Scan(&no, &u.Code, &u.Name, &u.VotedRevenue, &u.VotedCapital, &u.VotedLoan, &u.ChargedTotal, &u.Total, &u.SourcePages); err != nil {
			rows.Close()
			return nil, err
		}
		if d := byNo[no]; d != nil {
			d.Units = append(d.Units, u)
		}
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}
	hrows, err := s.pool.Query(ctx, `
		SELECT demand_no, major_head, name, accounts_2024_25::float8, re_2025_26::float8, ibe_2026_27::float8, rbe_2026_27::float8, figures::text
		FROM budget_demand_heads WHERE fiscal_year = $1 AND version = $3 AND demand_no = ANY($2) ORDER BY demand_no, sort_order`, fy, nos, version)
	if err != nil {
		return nil, err
	}
	defer hrows.Close()
	for hrows.Next() {
		var no int
		var h BudgetDemandHead
		var figures *string
		if err := hrows.Scan(&no, &h.MajorHead, &h.Name, &h.Accounts, &h.Revised, &h.Interim, &h.RevisedBud, &figures); err != nil {
			return nil, err
		}
		if h.Values, err = decodeFigures(figures); err != nil {
			return nil, err
		}
		if d := byNo[no]; d != nil {
			d.Heads = append(d.Heads, h)
		}
	}
	return out, hrows.Err()
}
