import { describe, expect, it } from 'vitest';
import type { BudgetDemandDetail } from '../../core/budget/budget-transparency.models';
import {
  announcementAmount, departmentKpis, fundingStatusLabel, headRows, ownDemands, pageRange, signedPct, stageRows, sumPresent, unitRows,
} from './department-budget.helpers';

function demand(no: number, over: Partial<BudgetDemandDetail> = {}): BudgetDemandDetail {
  return {
    fiscalYear: '2026-27', version: 'RBE', demandNo: no, demandTitle: `DEMAND ${no}`, parentGroup: '', departmentSlug: 'x', departmentName: 'X',
    allocationScope: 'standalone', scopeNote: '', keyContent: '', nammatnModuleCoverage: '', dataCompletenessStatus: '', coverageStatus: '',
    recommendedContent: '', sourcePublication: String(no), sourceUrl: `https://financedept.tn.gov.in/DemandBook_${no}.pdf`,
    units: [], majorHeads: [], ...over,
  };
}

// Demand 16 (own) and Pension 50 (statewide) — the Finance shape.
const own = demand(16, {
  bookTotal: 1000, bookCapital: 250, netAccounts2024_25: 700, netRe2025_26: 800, netIbe2026_27: 850, netRbe2026_27: 900,
  units: [
    { code: '016 01', name: 'SECRETARIAT', votedRevenue: 100, votedCapital: 0, votedLoan: 0, chargedTotal: 0, total: 100, sourcePages: '3-9' },
    { code: '016 02', name: 'TREASURIES', votedRevenue: 600, votedCapital: 250, votedLoan: 50, chargedTotal: 0, total: 900, sourcePages: '10-40' },
  ],
  majorHeads: [{ majorHead: '2054', name: 'Treasury and Accounts', accounts2024_25: 1, re2025_26: 2, ibe2026_27: 3, rbe2026_27: 4 }],
});
const pension = demand(50, {
  statewideCharge: true, bookTotal: 47000, bookCapital: 0, netAccounts2024_25: 40000, netRe2025_26: 44000, netIbe2026_27: 61000, netRbe2026_27: 47000,
  units: [{ code: '050 01', name: 'PENSION', votedRevenue: 47000, votedCapital: 0, votedLoan: 0, chargedTotal: 0, total: 47000, sourcePages: '1' }],
  majorHeads: [{ majorHead: '2071', name: 'Pensions', accounts2024_25: 1, re2025_26: 1, ibe2026_27: 1, rbe2026_27: 1 }],
});

describe('department budget helpers', () => {
  it('sums only present values', () => {
    expect(sumPresent([])).toBeNull();
    expect(sumPresent([undefined, null])).toBeNull();
    expect(sumPresent([1, undefined, 2.5])).toBe(3.5);
    expect(sumPresent([0])).toBe(0);
  });

  it('keeps statewide charges out of the department figures', () => {
    expect(ownDemands([own, pension]).map((d) => d.demandNo)).toEqual([16]);
    const k = departmentKpis({ demands: [own, pension], allocation: null, stateDepartmentalTotal: 9000 });
    expect(k.rbe).toBe(900);
    expect(k.re).toBe(800);
    expect(k.change).toBe(100);
    expect(k.changePct).toBeCloseTo(12.5);
    expect(k.share).toBeCloseTo(10);
    expect(k.capitalShare).toBeCloseTo(25);
  });

  it('uses the published allocation for the share when there is one', () => {
    const k = departmentKpis({
      demands: [own],
      allocation: { allocated: 450, allocatedRevenue: 450, allocatedCapital: 0, allocatedLoans: 0, allocationStatus: 'published' },
      stateDepartmentalTotal: 9000,
    });
    expect(k.share).toBeCloseTo(5);
  });

  it('reports every KPI as missing for a department with no demand of its own', () => {
    expect(departmentKpis({ demands: [], allocation: null, stateDepartmentalTotal: 9000 })).toEqual({
      rbe: null, re: null, change: null, changePct: null, share: null, capitalShare: null,
    });
    expect(departmentKpis({ demands: [pension], allocation: null, stateDepartmentalTotal: 9000 }).rbe).toBeNull();
  });

  it('lists every demand in the four-stage table and totals only the own ones', () => {
    const rows = stageRows([own, pension]);
    expect(rows.map((r) => r.key)).toEqual(['d16', 'd50', 'total']);
    expect(rows[1].statewide).toBe(true);
    expect(rows[2]).toMatchObject({ total: true, accounts: 700, re: 800, ibe: 850, rbe: 900 });
    expect(stageRows([pension]).some((r) => r.total)).toBe(false);
    expect(stageRows([])).toEqual([]);
  });

  it('flattens offices largest first and major heads in book order, own demands only', () => {
    const units = unitRows([own, pension]);
    expect(units.map((u) => u.name)).toEqual(['TREASURIES', 'SECRETARIAT']);
    expect(units[0]).toMatchObject({ demandNo: 16, total: 900, pages: '10-40', bookUrl: own.sourceUrl });
    const heads = headRows([own, pension]);
    expect(heads.map((h) => h.majorHead)).toEqual(['2054']);
    expect(heads[0]).toMatchObject({ accounts: 1, re: 2, ibe: 3, rbe: 4 });
  });

  it('formats page ranges and signed percentages', () => {
    expect(pageRange('20-27')).toBe('20–27');
    expect(pageRange(' 5 ')).toBe('5');
    expect(signedPct(8.44)).toBe('+8.4%');
    expect(signedPct(-2)).toBe('-2.0%');
    expect(signedPct(0)).toBe('0.0%');
  });

  it('picks this year’s provision before the speech figure', () => {
    expect(announcementAmount({ currentYearProvision: 10, rbeAmount: 99 })).toEqual({ value: 10, thisYear: true });
    expect(announcementAmount({ rbeAmount: 99, totalProjectCost: 500 })).toEqual({ value: 99, thisYear: false });
    expect(announcementAmount({ totalProjectCost: 500 })).toEqual({ value: 500, thisYear: false });
    expect(announcementAmount({})).toEqual({ value: null, thisYear: false });
  });

  it('labels funding statuses in plain words', () => {
    expect(fundingStatusLabel('confirmed')).toBe('Funding confirmed');
    expect(fundingStatusLabel('not_stated')).toBe('Amount not stated');
    expect(fundingStatusLabel('target_not_state_rbe')).toBe('Target, not in the state budget');
    expect(fundingStatusLabel('something_new')).toBe('Other');
  });
});
