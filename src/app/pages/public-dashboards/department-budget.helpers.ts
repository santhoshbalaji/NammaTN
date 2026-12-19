import type { BudgetAnnouncement, BudgetDemandDetail } from '../../core/budget/budget-transparency.models';
import type { DepartmentBudgetPage } from '../../core/budget/department-budget.models';

/**
 * Pure helpers for `/departments/:slug/budget` (unit-tested in
 * department-budget.helpers.spec.ts). All amounts are ₹ crore. A department's
 * "own" demands exclude statewide charges (pension, interest, debt
 * repayment), which Finance administers but which are no department's
 * programme — the same rule as the /budget roll-up.
 */

/** Sum of the present values; null when none is present. */
export function sumPresent(values: readonly (number | null | undefined)[]): number | null {
  let seen = false;
  let total = 0;
  for (const v of values) {
    if (v == null || !Number.isFinite(v)) continue;
    seen = true;
    total += v;
  }
  return seen ? total : null;
}

export function ownDemands(demands: readonly BudgetDemandDetail[]): BudgetDemandDetail[] {
  return demands.filter((d) => !d.statewideCharge);
}

export interface DepartmentBudgetKpis {
  /** Net RBE 2026-27 of the department's own demands. */
  rbe: number | null;
  /** Net Revised Estimate 2025-26 of the same demands. */
  re: number | null;
  change: number | null;
  /** Change vs RE 2025-26, percent. */
  changePct: number | null;
  /** Share of the state's departmental budget (all departments' allocations), percent. */
  share: number | null;
  /** Capital share of the gross RBE book amount, percent. */
  capitalShare: number | null;
}

export function departmentKpis(page: Pick<DepartmentBudgetPage, 'demands' | 'allocation' | 'stateDepartmentalTotal'>): DepartmentBudgetKpis {
  const own = ownDemands(page.demands);
  const rbe = sumPresent(own.map((d) => d.netRbe2026_27));
  const re = sumPresent(own.map((d) => d.netRe2025_26));
  const change = rbe != null && re != null ? rbe - re : null;
  const changePct = change != null && re != null && re !== 0 ? (change * 100) / Math.abs(re) : null;
  // The share uses the allocation /budget sums (it equals `rbe` for a department
  // whose demands are all its own); fall back to `rbe` if no allocation row.
  const allocated = page.allocation && page.allocation.allocated > 0 ? page.allocation.allocated : rbe;
  const share = allocated != null && allocated > 0 && page.stateDepartmentalTotal > 0 ? (allocated * 100) / page.stateDepartmentalTotal : null;
  const gross = sumPresent(own.map((d) => d.bookTotal));
  const capital = sumPresent(own.map((d) => d.bookCapital));
  const capitalShare = gross != null && gross > 0 && capital != null ? (capital * 100) / gross : null;
  return { rbe, re, change, changePct, share, capitalShare };
}

/** One row of the "Budget across four stages" table (net, ₹ crore). */
export interface StageRow {
  key: string;
  demandNo: number | null;
  title: string;
  statewide: boolean;
  /** The department total (own demands only). */
  total: boolean;
  accounts: number | null;
  re: number | null;
  ibe: number | null;
  rbe: number | null;
  sourceUrl: string;
}

/** Every demand (statewide charges flagged), then the total of the department's own demands. */
export function stageRows(demands: readonly BudgetDemandDetail[]): StageRow[] {
  const rows: StageRow[] = demands.map((d) => ({
    key: `d${d.demandNo}`,
    demandNo: d.demandNo,
    title: d.demandTitle,
    statewide: !!d.statewideCharge,
    total: false,
    accounts: d.netAccounts2024_25 ?? null,
    re: d.netRe2025_26 ?? null,
    ibe: d.netIbe2026_27 ?? null,
    rbe: d.netRbe2026_27 ?? null,
    sourceUrl: d.sourceUrl,
  }));
  const own = ownDemands(demands);
  if (own.length) {
    rows.push({
      key: 'total', demandNo: null, title: '', statewide: false, total: true,
      accounts: sumPresent(own.map((d) => d.netAccounts2024_25)),
      re: sumPresent(own.map((d) => d.netRe2025_26)),
      ibe: sumPresent(own.map((d) => d.netIbe2026_27)),
      rbe: sumPresent(own.map((d) => d.netRbe2026_27)),
      sourceUrl: '',
    });
  }
  return rows;
}

/** One office (head of department) of an own demand, gross RBE. */
export interface UnitRow {
  key: string;
  demandNo: number;
  code: string;
  name: string;
  revenue: number;
  capital: number;
  total: number;
  pages: string;
  bookUrl: string;
}

/** Offices across the department's own demands, largest first. */
export function unitRows(demands: readonly BudgetDemandDetail[]): UnitRow[] {
  return ownDemands(demands)
    .flatMap((d) => d.units.map((u) => ({
      key: `${d.demandNo}:${u.code}`,
      demandNo: d.demandNo,
      code: u.code,
      name: u.name,
      revenue: u.votedRevenue,
      capital: u.votedCapital,
      total: u.total,
      pages: u.sourcePages,
      bookUrl: d.sourceUrl,
    })))
    .sort((a, b) => b.total - a.total);
}

/** One major head of an own demand's net-expenditure table. */
export interface HeadRow {
  key: string;
  demandNo: number;
  majorHead: string;
  name: string;
  accounts: number;
  re: number;
  ibe: number;
  rbe: number;
  bookUrl: string;
}

/** Major heads across the department's own demands, in book order. */
export function headRows(demands: readonly BudgetDemandDetail[]): HeadRow[] {
  return ownDemands(demands).flatMap((d) => d.majorHeads.map((h) => ({
    key: `${d.demandNo}:${h.majorHead}`,
    demandNo: d.demandNo,
    majorHead: h.majorHead,
    name: h.name,
    accounts: h.accounts2024_25,
    re: h.re2025_26,
    ibe: h.ibe2026_27,
    rbe: h.rbe2026_27,
    bookUrl: d.sourceUrl,
  })));
}

/** A book page range as printed in the dataset: "20-27" → "20–27". */
export function pageRange(pages: string): string {
  return (pages ?? '').trim().replace(/\s*-\s*/g, '–');
}

/** Signed percentage, one decimal: "+8.4%" / "-2.0%". */
export function signedPct(v: number): string {
  const r = Math.round(v * 10) / 10;
  return `${r > 0 ? '+' : ''}${r.toFixed(1)}%`;
}

/** The amount a budget announcement states: this year's provision first, else the speech's figure. */
export function announcementAmount(a: Pick<BudgetAnnouncement, 'currentYearProvision' | 'rbeAmount' | 'totalProjectCost'>): { value: number | null; thisYear: boolean } {
  if (a.currentYearProvision != null) return { value: a.currentYearProvision, thisYear: true };
  return { value: a.rbeAmount ?? a.totalProjectCost ?? null, thisYear: false };
}

/** English label (an i18n key) for the budget register's funding status. */
export function fundingStatusLabel(status: string): string {
  switch (status) {
    case 'confirmed': return 'Funding confirmed';
    case 'sanctioned': return 'Sanctioned';
    case 'ordered': return 'Order issued';
    case 'published_estimate': return 'Published estimate';
    case 'programme_estimate': return 'Programme estimate';
    case 'programme_envelope': return 'Programme envelope';
    case 'phased_programme': return 'Phased programme';
    case 'mixed_funding': return 'Mixed funding';
    case 'funding_sought': return 'Central funding sought';
    case 'proposal_submitted': return 'Proposal submitted';
    case 'reconciliation_required': return 'Being reconciled';
    case 'target_not_state_rbe': return 'Target, not in the state budget';
    case 'not_stated':
    case '':
      return 'Amount not stated';
    default: return 'Other';
  }
}
