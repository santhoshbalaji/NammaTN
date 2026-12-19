import { describe, expect, it } from 'vitest';
import { auditedSummary, grantLabelKey, lineLabelKeys, lineRows, pct1, supplementaryShare, topUnspent, trendBars, trendRows, type AuditedGrant, type AuditedYear } from './budget-audited';

function grant(key: string, number: number | undefined, lines: Partial<AuditedGrant['lines'][number]>[]): AuditedGrant {
  const ls = lines.map((l) => ({
    section: 'revenue', kind: 'voted', original: 0, supplementary: 0, provision: 0, actual: 0, saving: 0, surrendered: null, ...l,
  }));
  const provision = ls.reduce((s, l) => s + l.provision, 0);
  const actual = ls.reduce((s, l) => s + l.actual, 0);
  return {
    key, number, name: `Grant ${key}`, pageUrl: `https://cag.gov.in/x.pdf#page=${key}`, departmentSlugs: ['x'], netOfRecoveries: false, statewideCharge: key === 'debt-charges',
    provision, actual, saving: provision - actual, savingPct: provision ? ((provision - actual) * 100) / provision : null,
    surrendered: ls.reduce((s, l) => s + (l.surrendered ?? 0), 0), lines: ls,
  };
}

// Grant 1, 2024-25 (₹ crore): voted revenue 83.8442 + 0.0009 = 83.8451, actual 66.6042.
const g1 = grant('1', 1, [
  { original: 83.8442, supplementary: 0.0009, provision: 83.8451, actual: 66.6042, saving: 17.2409, surrendered: 17.2181 },
  { kind: 'charged', original: 0.5718, supplementary: 0.318, provision: 0.8898, actual: 0.7592, saving: 0.1306 },
]);
const over = grant('9', 9, [{ original: 10, provision: 10, actual: 12, saving: -2 }]);
const debt = grant('debt-charges', undefined, [{ kind: 'charged', original: 100, provision: 100, actual: 90, saving: 10, surrendered: 9 }]);

describe('budget audited helpers', () => {
  it('sums a set of grants', () => {
    const s = auditedSummary({ grants: [g1, debt] });
    expect(s.provision).toBeCloseTo(184.7349, 4);
    expect(s.actual).toBeCloseTo(157.3634, 4);
    expect(s.saving).toBeCloseTo(27.3715, 4);
    expect(s.surrendered).toBeCloseTo(26.2181, 4);
    expect(s.spentPct).toBeCloseTo(85.18, 2);
    expect(auditedSummary({ grants: [] }).spentPct).toBeNull();
  });

  it('labels grants and lines', () => {
    expect(grantLabelKey(g1)).toEqual({ key: 'Grant {n}', n: 1 });
    expect(grantLabelKey(debt)).toEqual({ key: 'Debt charges' });
    expect(grantLabelKey({ key: 'public-debt-repayment' })).toEqual({ key: 'Public debt repayment' });
    expect(lineLabelKeys({ section: 'loan', kind: 'charged' })).toEqual({ section: 'Loans', kind: 'Charged' });
  });

  it('flattens lines with a stable key and unspent share', () => {
    const rows = lineRows({ grants: [g1, over] });
    expect(rows.map((r) => r.rowKey)).toEqual(['1/revenue/voted', '1/revenue/charged', '9/revenue/voted']);
    expect(rows[0].savingPct).toBeCloseTo(20.56, 2); // CAG prints 20.56 %
    expect(rows[2].savingPct).toBe(-20);
  });

  it('measures supplementary grants against the original', () => {
    expect(supplementaryShare({ grants: [g1] })).toBeCloseTo(((0.0009 + 0.318) * 100) / (83.8442 + 0.5718), 6);
    expect(supplementaryShare({ grants: [] })).toBeNull();
  });

  it('ranks the largest unspent amounts and leaves out excess', () => {
    const rows = topUnspent({ grants: [g1, over, debt] }, (g) => g.key);
    expect(rows).toEqual([{ label: 'debt-charges', count: 10 }, { label: '1', count: 17 }].sort((a, b) => b.count - a.count));
  });

  it('formats a percentage', () => {
    expect(pct1(20.564)).toBe('20.6%');
    expect(pct1(null)).toBe('—');
  });

  it('orders the trend newest first for the table and oldest first for the bars', () => {
    const y = (year: string, provision: number, actual: number): AuditedYear => ({
      year, sourceUrl: `https://cag.gov.in/${year}.pdf`, readByOcr: false, transcribed: false, provision, actual, saving: provision - actual,
      savingPct: provision ? ((provision - actual) * 100) / provision : null, surrendered: 0,
    });
    const acc = { trend: [y('2017-18', 100, 88), y('2018-19', 0, 0), y('2024-25', 200, 181)] };
    expect(trendRows(acc).map((r) => r.year)).toEqual(['2024-25', '2018-19', '2017-18']);
    expect(trendBars(acc)).toEqual([{ label: '2017-18', count: 12 }, { label: '2024-25', count: 9.5 }]);
    expect(trendRows(null)).toEqual([]);
  });
});
