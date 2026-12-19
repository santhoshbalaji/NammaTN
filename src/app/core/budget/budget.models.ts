// State budget models — mirror the Go payloads in backend/internal/store/budget.go.
// All money values are in ₹ crore.

export interface StateBudget {
  fiscalYear: string;
  ownTaxRevenue: number;
  ownNonTaxRevenue: number;
  centralTaxShare: number;
  grantsInAid: number;
  revenueExpenditure: number;
  capitalExpenditure: number;
  loansDisbursed: number;
  /** Legacy API field storing the published fiscal-deficit amount. */
  netBorrowings: number;
  grossBorrowings: number;
  grossBorrowingsAvailable: boolean;
  fiscalDeficitAmount: number;
  netPublicDebtIncrease: number;
  netPublicDebtIncreaseAvailable: boolean;
  outstandingDebt: number;
  gsdp: number;
  note: string;
  sourceUrl: string;
  secondarySourceUrl: string;
  updatedByName: string;
  updatedAt: string;
  // Committed-expenditure breakdown (2025-26 budget update)
  salaries: number;
  pensions: number;
  interestPayments: number;
  subsidies: number;
  operationsMaintenance: number;
  debtRepayment: number;
  // Own-tax revenue sub-breakdown
  taxCommercial: number;
  taxExcise: number;
  taxStamps: number;
  taxVehicles: number;
  taxOther: number;
  // Broader liability incl. PSU debt & guarantees (June 2026 White Paper)
  broaderDebtExposure: number;
  whitePaperDirectLiability: number;
  majorPsuDebt: number;
  powerPsuDebt: number;
  transportPsuDebt: number;
  civilSuppliesPsuDebt: number;
}

export interface DepartmentBudget {
  id: number;
  fiscalYear: string;
  departmentSlug: string;
  departmentName: string;
  sector: string;
  demandNo: number | null;
  allocatedRevenue: number;
  allocatedCapital: number;
  /** Loans & advances provision (separate from capital outlay). */
  allocatedLoans: number;
  allocated: number;
  revisedEstimate: number | null;
  spentToDate: number;
  totalIncome: number;
  sourceLinkedSpentToDate: number;
  sourceLinkedIncome: number;
  sourceLinkedBorrowed: number;
  sourceLinkedRepaid: number;
  actualsEvidenceStatus: 'source_linked' | 'mixed' | 'evidence_missing' | 'not_reported';
  allocationStatus: 'published' | 'not_published';
  openingDebt: number;
  totalBorrowed: number;
  totalRepaid: number;
  netBorrowing: number;
  closingDebt: number;
  utilisation: number;
  asOfDate: string | null;
  note: string;
  sourceUrl: string;
  actualsNote: string;
  actualsSourceUrl: string;
  actualsUpdatedByName: string;
  actualsUpdatedAt: string | null;
  updatedByName: string;
  updatedAt: string;
  quarters?: QuarterEntry[];
}

export interface QuarterEntry {
  quarter: number; // 1..4
  income: number;
  expenditure: number;
  debtRaised: number;
  debtRepaid: number;
  outstandingDebt: number;
  note?: string;
  sourceUrl?: string;
  evidenceStatus?: 'source_linked' | 'evidence_missing' | 'not_reported';
  updatedByName?: string;
  updatedAt?: string | null;
}

export interface QuarterTrend {
  quarter: number;
  income: number;
  expenditure: number;
  debtRaised: number;
  debtRepaid: number;
  outstandingDebt: number;
}

/** One year's position in the 8-year fiscal trajectory (2019-20 → 2026-27). */
export interface TrendPoint {
  fiscalYear: string;
  /** "Actuals", "Actuals (COVID)", "Revised", or "Budget" */
  stage: string;
  gsdp: number;
  outstandingDebt: number;
  fiscalDeficit: number;
  /** Revenue deficit stored as a positive magnitude (it is a deficit). */
  revenueDeficit: number;
  /** Derived: fiscalDeficit / gsdp * 100 */
  fiscalDeficitPct: number;
  /** Derived: outstandingDebt / gsdp * 100 */
  debtPct: number;
  /** Derived: revenueDeficit / gsdp * 100 */
  revenueDeficitPct: number;
  /** Audit: who last edited this row (empty for seeded rows). */
  updatedByName?: string;
  /** Audit: when this row was last edited. */
  updatedAt?: string;
}

export interface DeptStat {
  slug: string;
  name: string;
  value: number;
  note?: string;
}

export interface Insight {
  kind: 'good' | 'watch' | 'alert' | 'info';
  text: string;
}

export interface BudgetAnalysis {
  fiscalYear: string;
  departmentCount: number;
  evidenceLinkedDepartmentCount: number;
  totalAllocated: number;
  totalIncome: number;
  totalExpenditure: number;
  utilisation: number;
  revenueBalance: number;
  openingDebt: number;
  totalBorrowed: number;
  totalRepaid: number;
  netBorrowing: number;
  closingDebt: number;
  debtChangePct: number;
  quarterly: QuarterTrend[];
  topSpenders: DeptStat[];
  highestUtilisation: DeptStat[];
  biggestDebtIncrease: DeptStat[];
  biggestDebtReduction: DeptStat[];
  insights: Insight[];
  /** 8-year fiscal trajectory (2019-20 → 2026-27). Same for every queried year. */
  fiscalTrend: TrendPoint[];
}

export interface BudgetOverview {
  fiscalYear: string;
  state: StateBudget | null;
  revenueReceipts: number; // "Revenue"
  totalOutlay: number; // "Total Budget allocated"
  stateLoan: number; // gross public debt raised
  consolidatedSpent: number; // source-linked department expenditure
  utilisation: number;
  revenueDeficit: number;
  fiscalDeficit: number;
  sectorAllocations: SectorAllocation[];
  departments: DepartmentBudget[];
  lastUpdatedByName: string;
  lastUpdatedAt: string | null;
}

export interface SectorAllocation {
  sector: string;
  allocation: number;
  sourceUrl: string;
}

export interface DeptYearBudget {
  fiscalYear: string;
  allocated: number;
  committed: number;
  remaining: number;
}

export interface CommitmentBudget {
  fiscalYear: string;
  amount: number;
}

export interface AccountabilityItem {
  commitmentId: number;
  title: string;
  kind: string;
  status: string;
  budgets: CommitmentBudget[];
  total: number;
}

export interface DepartmentAccountability {
  departmentSlug: string;
  years: DeptYearBudget[];
  items: AccountabilityItem[];
}

export interface DepartmentActualsInput {
  revisedEstimate?: number | null;
  spentToDate: number;
  asOfDate?: string;
  note?: string;
  sourceUrl?: string;
}

export interface StateBudgetInput {
  fiscalYear: string;
  ownTaxRevenue: number;
  ownNonTaxRevenue: number;
  centralTaxShare: number;
  grantsInAid: number;
  revenueExpenditure: number;
  capitalExpenditure: number;
  loansDisbursed: number;
  netBorrowings: number;
  outstandingDebt: number;
  gsdp: number;
  note?: string;
  sourceUrl?: string;
  // Committed-expenditure breakdown
  salaries: number;
  pensions: number;
  interestPayments: number;
  subsidies: number;
  operationsMaintenance: number;
  debtRepayment: number;
  // Own-tax revenue sub-breakdown
  taxCommercial: number;
  taxExcise: number;
  taxStamps: number;
  taxVehicles: number;
  taxOther: number;
  // Broader liability incl. PSU debt & guarantees
  broaderDebtExposure: number;
}

export interface AllocationInput {
  demandNo?: number | null;
  allocatedRevenue: number;
  allocatedCapital: number;
}

/** One Finance Portal row save: any of the three parts; an omitted part is unchanged. */
export interface DepartmentRowSaveInput {
  allocation?: AllocationInput;
  actuals?: DepartmentActualsInput;
  openingDebt?: number;
}
