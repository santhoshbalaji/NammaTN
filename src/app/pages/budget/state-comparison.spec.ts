import { describe, expect, it } from 'vitest';
import type { StateFinances, StateFinancesRow } from '../../core/api/generated/models';
import { DASHBOARD_TA } from '../../ui/dashboard/dashboard.i18n';
import { INDICATOR_KEYS, INDICATOR_TEXT, STAGE_LABEL, axisBounds, dots, formatPct, summarise, tableRows, wrapLabel } from './state-comparison';

const row = (code: string, name: string, kind: string, v: number, approx = false): StateFinancesRow => ({
  code, name, kind,
  raw: {
    revenueReceipts: [1, 1, 1], revenueExpenditure: [1, 1, 1], revenueDeficit: [1, 1, 1], grossFiscalDeficit: [1, 1, 1],
    interestPayments: [1, 1, 1], outstandingLiabilities: [1, 1, 1], impliedGsdp: [1, 1, 1],
  },
  values: { gfdGsdp: [v, v + 1, v + 2], rdGsdp: [-v, 0, 0], liabGsdp: [v * 10, 0, 0], interestRr: [v, 0, 0], committedRe: [v, 0, 0] },
  approx: { gfdGsdp: [approx, false, false], rdGsdp: [false, false, false] },
});

const fixture = (): StateFinances => ({
  edition: '2025-26', title: 't', publisher: 'RBI', released: '2026-01-23', indexUrl: 'u',
  years: [{ key: '2023-24', stage: 'accounts', label: '' }, { key: '2024-25', stage: 'revised', label: '' }, { key: '2025-26', stage: 'budget', label: '' }],
  indicators: [],
  states: [row('AP', 'Andhra Pradesh', 'state', 4.4), row('TN', 'Tamil Nadu', 'state', 3.3, true), row('KL', 'Kerala', 'state', 3.1), row('DL', 'NCT Delhi', 'ut', 9)],
  allStates: { ...row('ALL', 'All', 'all', 2.9), denominator: 'GDP', name: 'All' },
  documents: [], checks: [], gsdpMaxGapPercent: 0.5,
});

// In the main (eager) dictionary, so not repeated in the dashboard one.
const MAIN_DICTIONARY = new Set(['Tamil Nadu', 'Revised estimate', 'Budget estimate', 'Fiscal deficit', 'Revenue deficit', 'Interest payments', 'Committed expenditure']);

describe('state comparison', () => {
  it('formats a ratio, marking one that could round either way', () => {
    expect(formatPct(31)).toBe('31.0%');
    expect(formatPct(3.65, true)).toBe('≈ 3.7%');
    expect(formatPct(-1.46)).toBe('−1.5%');
  });

  it('summarises Tamil Nadu, the all-states line and the range over states only (not UTs)', () => {
    const s = summarise(fixture(), 'gfdGsdp', 0);
    expect(s).toEqual({ tn: 3.3, tnApprox: true, all: 2.9, min: 3.1, max: 4.4 });
  });

  it('places every state as a dot, once, without ranking them', () => {
    const d = dots(fixture(), 'gfdGsdp', 0);
    expect(d.map((x) => x.code).sort()).toEqual(['AP', 'KL', 'TN']);
    expect(d.every((x) => x.y > 0 && x.y < 1)).toBe(true);
    // KL and TN are 0.2 apart: they must not share a row.
    const kl = d.find((x) => x.code === 'KL')!;
    const tn = d.find((x) => x.code === 'TN')!;
    expect(kl.y).not.toBe(tn.y);
  });

  it('lists the 28 states and the UTs in the table', () => {
    const r = tableRows(fixture(), 1);
    expect(r).toHaveLength(4);
    expect(r.find((x) => x.code === 'TN')!.values.gfdGsdp).toBe(4.3);
  });

  it('keeps zero on the axis for deficits', () => {
    expect(axisBounds([2, 5], true).min).toBe(-1);
    expect(axisBounds([18, 55], false).min).toBeGreaterThan(10);
  });

  it('has Tamil text for every string the panel shows', () => {
    const keys = [
      ...INDICATOR_KEYS.flatMap((k) => Object.values(INDICATOR_TEXT[k])),
      ...Object.values(STAGE_LABEL),
      'Tamil Nadu next to other states', 'Computed from RBI’s figures', 'As printed by RBI', 'UT',
    ];
    for (const k of keys) {
      if (MAIN_DICTIONARY.has(k)) continue; // in the main dictionary
      expect(DASHBOARD_TA[k], k).toMatch(/[஀-௿]/);
    }
    for (const n of ['Andhra Pradesh', 'Uttarakhand', 'West Bengal', 'NCT Delhi', 'Puducherry', 'Jammu and Kashmir']) {
      expect(DASHBOARD_TA[n], n).toMatch(/[஀-௿]/);
    }
  });
});

describe('chart label wrapping', () => {
  it('breaks the long Tamil all-states label into two even lines without dropping a word', () => {
    const label = `${DASHBOARD_TA['All states and UTs']} 28.1%`;
    expect(wrapLabel(label)).toBe('அனைத்து மாநிலங்களும்\nஒன்றியப் பகுதிகளும் 28.1%');
    expect(wrapLabel(label).replace('\n', ' ')).toBe(label);
  });

  it('leaves a short label, or one long word, on one line', () => {
    expect(wrapLabel('All states and UTs 31.6%')).toBe('All states and UTs 31.6%');
    expect(wrapLabel('x'.repeat(40))).toBe('x'.repeat(40));
  });
});
