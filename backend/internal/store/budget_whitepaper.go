package store

import "context"

const (
	rbe2026OwnTaxRevenue           = 226740.0
	rbe2026OwnNonTaxRevenue        = 27835.0
	rbe2026CentralTaxShare         = 62531.0
	rbe2026CitizenGrants           = 32921.0
	rbe2026GrossBorrowings         = 173445.0
	rbe2026PrincipalRepayment      = 51971.0
	rbe2026NetPublicDebtIncrease   = 120964.0
	rbe2026FiscalDeficit           = 121819.0
	whitePaperMajorPSUDebt         = 318176.0
	whitePaperPowerPSUDebt         = 247130.0
	whitePaperTransportPSUDebt     = 43865.0
	whitePaperCivilSuppliesPSUDebt = 27181.0
)

// EnsureWhitePaperBaseline seeds the consolidated state fiscal position from
// the official Tamil Nadu Budget documents (2025-26 Budget Estimate and 2026-27
// Revised Budget Estimate), with dated White Paper context stored separately.
// Runs idempotently on every boot — ON CONFLICT DO UPDATE overwrites
// all columns so the dashboard always reflects the authoritative published figures.
func (s *BudgetStore) EnsureWhitePaperBaseline(ctx context.Context) error {
	type budgetRow struct {
		fy string
		// Revenue receipts
		ownTax  float64
		nonTax  float64
		central float64
		grants  float64
		// Expenditure
		revExp float64
		capExp float64
		loans  float64
		// Borrowings & debt
		netBorrow       float64 // legacy financing field retained for compatibility
		grossBorrow     float64
		fiscalDeficit   float64
		netDebtIncrease float64
		debt            float64
		gsdp            float64
		// Committed-expenditure breakdown
		salaries  float64
		pensions  float64
		interest  float64
		subsidies float64
		opMaint   float64
		debtRepay float64
		// Own-tax sub-breakdown
		taxComm   float64
		taxExcise float64
		taxStamps float64
		taxVehic  float64
		taxOther  float64
		// Broader liability
		broaderDebt               float64
		whitePaperDirectLiability float64
		majorPSUDebt              float64
		powerPSUDebt              float64
		transportPSUDebt          float64
		civilSuppliesPSUDebt      float64
		note                      string
		sourceURL                 string
		secondarySourceURL        string
	}

	rows := []budgetRow{
		{
			fy: "2025-26",
			// Revenue receipts
			ownTax: 220895, nonTax: 28819, central: 58022, grants: 23834,
			// Expenditure
			revExp: 373205, capExp: 56000, loans: 9400,
			// Borrowings & debt
			netBorrow: 107035, fiscalDeficit: 107035, debt: 930270, gsdp: 3567818,
			// Committed-expenditure breakdown
			salaries: 91726, pensions: 46214, interest: 69114, subsidies: 140000,
			opMaint: 18000, debtRepay: 43826,
			// Own-tax sub-breakdown (GST/VAT, excise, stamps, vehicles, other)
			taxComm: 163904, taxExcise: 28716, taxStamps: 13254, taxVehic: 12149, taxOther: 2872,
			// Broader liability
			broaderDebt: 1200000,
			note:        "Tamil Nadu Budget 2025-26 (Budget Estimate). Outstanding debt 26.07% of GSDP. Gross borrowings and net public-debt increase are not reported in this source and remain unavailable, not zero.",
			sourceURL:   "https://financedept.tn.gov.in/en/budget-highlights/",
		},
		{
			fy: "2026-27",
			// Revenue receipts
			ownTax: rbe2026OwnTaxRevenue, nonTax: rbe2026OwnNonTaxRevenue, central: rbe2026CentralTaxShare, grants: rbe2026CitizenGrants,
			// Expenditure
			revExp: 405802, capExp: 56985, loans: 9075,
			// Borrowings & debt
			netBorrow: rbe2026FiscalDeficit, grossBorrow: rbe2026GrossBorrowings, fiscalDeficit: rbe2026FiscalDeficit, netDebtIncrease: rbe2026NetPublicDebtIncrease,
			debt: 1098768, gsdp: 4067312,
			// Committed-expenditure breakdown
			salaries: 91032, pensions: 41846, interest: 78682, subsidies: 174494,
			opMaint: 19748, debtRepay: rbe2026PrincipalRepayment,
			// Own-tax sub-breakdown. The Citizen's Guide publishes rounded
			// shares (68.9%, 15.5%, 6.2%, 6.6%, 2.8%); these amounts allocate
			// the exact own-tax total using those shares.
			taxComm: 156224, taxExcise: 35145, taxStamps: 14058, taxVehic: 14965, taxOther: 6348,
			// Broader liability (incl. PSU debt & guarantees per June 2026 White Paper)
			broaderDebt:               1318000,
			whitePaperDirectLiability: 1000000,
			majorPSUDebt:              whitePaperMajorPSUDebt, powerPSUDebt: whitePaperPowerPSUDebt, transportPSUDebt: whitePaperTransportPSUDebt, civilSuppliesPSUDebt: whitePaperCivilSuppliesPSUDebt,
			note:               "Citizen Budget figures are used for the component view so the displayed revenue receipts and expenditure lines reconcile. The final RBE speech differs by ₹1 crore for grants and interest and by ₹50 crore for operations and maintenance. Gross borrowings, principal repayment, net public-debt increase and fiscal deficit are displayed as separate published measures. White Paper exposure is dated 31 March 2026 and is not directly additive to the 2026-27 closing liability.",
			sourceURL:          "https://financedept.tn.gov.in/en/my-documents/2020/07/CITIZEN-BUDGET-2026-27-ENGLISH.pdf",
			secondarySourceURL: "https://financedept.tn.gov.in/en/my-documents/2020/07/RBE-English_Speech_2026-27_Final-1.pdf",
		},
	}

	for _, r := range rows {
		if _, err := s.pool.Exec(ctx, `
			INSERT INTO budget_state (
				fiscal_year,
				own_tax_revenue, own_non_tax_revenue, central_tax_share, grants_in_aid,
				revenue_expenditure, capital_expenditure, loans_disbursed,
				net_borrowings, outstanding_debt, gsdp,
				salaries, pensions, interest_payments, subsidies, operations_maintenance, debt_repayment,
				tax_commercial, tax_excise, tax_stamps, tax_vehicles, tax_other,
				broader_debt_exposure,
				gross_borrowings, fiscal_deficit_amount, net_public_debt_increase, secondary_source_url,
				white_paper_direct_liability, major_psu_debt, power_psu_debt, transport_psu_debt, civil_supplies_psu_debt,
				note, source_url, updated_by_name, updated_at
			) VALUES (
				$1,
				$2,$3,$4,$5,
				$6,$7,$8,
				$9,$10,$11,
				$12,$13,$14,$15,$16,$17,
				$18,$19,$20,$21,$22,
				$23,
				$24,$25,$26,$27,
				$28,$29,$30,$31,$32,
				$33,$34,'Budget Seed',now()
			)
			ON CONFLICT (fiscal_year) DO UPDATE SET
				own_tax_revenue       = EXCLUDED.own_tax_revenue,
				own_non_tax_revenue   = EXCLUDED.own_non_tax_revenue,
				central_tax_share     = EXCLUDED.central_tax_share,
				grants_in_aid         = EXCLUDED.grants_in_aid,
				revenue_expenditure   = EXCLUDED.revenue_expenditure,
				capital_expenditure   = EXCLUDED.capital_expenditure,
				loans_disbursed       = EXCLUDED.loans_disbursed,
				net_borrowings        = EXCLUDED.net_borrowings,
				outstanding_debt      = EXCLUDED.outstanding_debt,
				gsdp                  = EXCLUDED.gsdp,
				salaries              = EXCLUDED.salaries,
				pensions              = EXCLUDED.pensions,
				interest_payments     = EXCLUDED.interest_payments,
				subsidies             = EXCLUDED.subsidies,
				operations_maintenance= EXCLUDED.operations_maintenance,
				debt_repayment        = EXCLUDED.debt_repayment,
				tax_commercial        = EXCLUDED.tax_commercial,
				tax_excise            = EXCLUDED.tax_excise,
				tax_stamps            = EXCLUDED.tax_stamps,
				tax_vehicles          = EXCLUDED.tax_vehicles,
				tax_other             = EXCLUDED.tax_other,
				broader_debt_exposure = EXCLUDED.broader_debt_exposure,
				gross_borrowings       = EXCLUDED.gross_borrowings,
				fiscal_deficit_amount  = EXCLUDED.fiscal_deficit_amount,
				net_public_debt_increase = EXCLUDED.net_public_debt_increase,
				secondary_source_url   = EXCLUDED.secondary_source_url,
				white_paper_direct_liability = EXCLUDED.white_paper_direct_liability,
				major_psu_debt         = EXCLUDED.major_psu_debt,
				power_psu_debt         = EXCLUDED.power_psu_debt,
				transport_psu_debt     = EXCLUDED.transport_psu_debt,
				civil_supplies_psu_debt = EXCLUDED.civil_supplies_psu_debt,
				note                  = EXCLUDED.note,
				source_url            = EXCLUDED.source_url,
				updated_at            = now()`,
			r.fy,
			r.ownTax, r.nonTax, r.central, r.grants,
			r.revExp, r.capExp, r.loans,
			r.netBorrow, r.debt, r.gsdp,
			r.salaries, r.pensions, r.interest, r.subsidies, r.opMaint, r.debtRepay,
			r.taxComm, r.taxExcise, r.taxStamps, r.taxVehic, r.taxOther,
			r.broaderDebt,
			r.grossBorrow, r.fiscalDeficit, r.netDebtIncrease, r.secondarySourceURL,
			r.whitePaperDirectLiability, r.majorPSUDebt, r.powerPSUDebt, r.transportPSUDebt, r.civilSuppliesPSUDebt,
			r.note, r.sourceURL,
		); err != nil {
			return err
		}
	}

	// Earlier versions copied White Paper PSU context into the live department
	// debt ledger and misclassified ₹7,776 crore of water-board accumulated losses
	// as debt. Remove only those exact seed-managed values; user-entered balances
	// and source-linked quarterly records remain untouched.
	_, err := s.pool.Exec(ctx, `
		UPDATE budget_departments SET opening_debt = 0
		WHERE fiscal_year = '2026-27'
		  AND ((department_slug = 'energy' AND opening_debt = 247130)
		    OR (department_slug = 'transport' AND opening_debt IN (61642, 43865))
		    OR (department_slug = 'municipal-admin' AND opening_debt = 7776))`)
	return err
}
