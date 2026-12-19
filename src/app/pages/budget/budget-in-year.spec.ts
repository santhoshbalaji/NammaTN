import { describe, expect, it } from 'vitest';
import type { MonthlyActualsResponse } from '../../core/budget/budget-transparency.models';
import { previousFiscalYear } from '../../core/budget/budget-state.store';
import { cumulativePoints, paceRows, sameMonthLastYear, shiftYears } from './budget-in-year';

const resp = (fy: string, months: [string, number | null, number][]): MonthlyActualsResponse => ({
  fiscalYear: fy, latestMonth: months[months.length - 1][0], budgetBasis: '', publisher: '', listingUrl: '', checkedAt: null,
  months: months.map(([month, actual, be]) => ({
    month, sourceUrl: `https://example.test/${month}.pdf`,
    indicators: [
      { key: 'total_expenditure', label: 'Total Expenditure', budgetEstimate: be, actual, pctOfBudget: actual == null ? null : (actual / be) * 100, prevYearPct: 40 },
      { key: 'fiscal_balance', label: 'Fiscal', budgetEstimate: -120000, actual: actual == null ? null : -actual / 5, pctOfBudget: null, prevYearPct: null },
    ],
  })),
});

describe('budget in-year helpers', () => {
  it('derives the previous fiscal year', () => {
    expect(previousFiscalYear('2026-27')).toBe('2025-26');
    expect(previousFiscalYear('2000-01')).toBe('1999-00');
    expect(previousFiscalYear('latest')).toBe('');
  });

  it('keeps cumulative figures as published and skips months still being compiled', () => {
    const r = resp('2026-27', [['2026-04', 30000, 464941], ['2026-05', null, 464941], ['2026-06', 90000, 464941]]);
    expect(cumulativePoints(r, 'total_expenditure')).toEqual([{ month: '2026-04', count: 30000 }, { month: '2026-06', count: 90000 }]);
    expect(cumulativePoints(r, 'fiscal_balance')[0].count).toBe(6000);
  });

  it('lines last year up with this year by month', () => {
    expect(shiftYears([{ month: '2025-04', count: 1 }, { month: '2026-03', count: 2 }], 1))
      .toEqual([{ month: '2026-04', count: 1 }, { month: '2027-03', count: 2 }]);
    expect(sameMonthLastYear('2026-10')).toBe('2025-10');
  });

  it('compares to date with the same month of last year only', () => {
    const now = resp('2026-27', [['2026-09', 180000, 464941], ['2026-10', 213733, 464941]]);
    const before = resp('2025-26', [['2025-10', 194303, 430000], ['2026-03', 420000, 430000]]);
    const [row] = paceRows(now, before, [{ key: 'total_expenditure', label: 'Spent' }]);
    expect(row.actual).toBe(213733);
    expect(row.lastYear).toBe(194303);
    expect(row.change).toBeCloseTo(10.0, 1);
  });

  it('leaves the comparison empty when last year has no matching month', () => {
    const now = resp('2026-27', [['2026-10', 213733, 464941]]);
    const before = resp('2025-26', [['2026-03', 420000, 430000]]);
    const [row] = paceRows(now, before, [{ key: 'total_expenditure', label: 'Spent' }]);
    expect(row.lastYear).toBeNull();
    expect(row.change).toBeNull();
    expect(paceRows(null, before, [{ key: 'total_expenditure', label: 'Spent' }])).toEqual([]);
  });
});
