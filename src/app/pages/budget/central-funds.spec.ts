import { describe, expect, it } from 'vitest';
import type { CentralEstimates, CentralScheme, DirectTransfer, EstimateScheme, EstimateSeries } from '../../core/api/generated/models';
import {
  estimateLines, groupLabelKey, matchLabelKey, releaseChange, sectionLabelKey, sharePct, shortSchemeLabel, topDirect, topEstimates, topReleases, totalExpected,
} from './central-funds';

const scheme = (name: string, release: number, releasePrev = 0): CentralScheme => ({
  group: 'css', name, shortName: name, departmentSlug: '', release, releasePrev, notInPfms: false, pageUrl: '',
});

describe('central funds', () => {
  it('labels each group', () => {
    expect(groupLabelKey('css')).toBe('Centrally sponsored');
    expect(groupLabelKey('financeCommission')).toBe('Finance Commission grant');
    expect(groupLabelKey('otherTransfers')).toBe('Other transfer');
  });

  it('formats a share', () => {
    expect(sharePct(1601.46, 16031.74)).toBe('10.0%');
    expect(sharePct(0.01, 16031.74)).toBe('<0.1%');
    expect(sharePct(1, 0)).toBe('—');
  });

  it('ranks the largest releases', () => {
    expect(topReleases([scheme('a', 1.4), scheme('b', 900.6), scheme('c', 50)], 2)).toEqual([
      { label: 'b', count: 901 }, { label: 'c', count: 50 },
    ]);
  });

  it('gives the change only when both years have a release', () => {
    expect(releaseChange(scheme('a', 1601.46, 2424.89))).toBe(-823.43);
    expect(releaseChange(scheme('a', 70.13, 0))).toBeNull();
  });
});

const series = (accounts: number | null, budget: number | null): EstimateSeries => ({ accounts, revised: null, interim: null, budget });

describe('Union transfers in the budget and outside it', () => {
  const est = (s: Partial<CentralEstimates>): CentralEstimates => ({
    title: '', edition: 'RBE', accountsYear: '2024-25', revisedYear: '2025-26', budgetYear: '2026-27', url: '', grantsUrl: '',
    taxShare: series(52491.88, 62530.65), grants: series(16509.38, 32921.57), css: series(1, 2), financeCommission: series(3, 4),
    otherTransfers: series(5, 6), schemes: [], ...s,
  });

  it('adds tax share and grants for a column, or gives null when one is missing', () => {
    expect(totalExpected(est({}), 'budget')).toBe(95452.22);
    expect(totalExpected(est({}), 'accounts')).toBe(69001.26);
    expect(totalExpected(est({ grants: series(null, 1) }), 'accounts')).toBeNull();
  });

  it('lists the five lines, with the three grant groups as parts', () => {
    const lines = estimateLines(est({}));
    expect(lines.map((l) => l.key)).toEqual(['taxShare', 'grants', 'css', 'financeCommission', 'otherTransfers']);
    expect(lines.filter((l) => l.part).length).toBe(3);
  });

  it('ranks expected grants by the budget column and skips empty ones', () => {
    const g = (name: string, budget: number | null): EstimateScheme => ({
      group: 'css', code: name, name, schemeCode: '', values: series(null, budget), pageUrl: '',
      demandNo: 42, departmentSlugs: ['rural-development'], mappedBy: 'demandNumber',
    });
    expect(topEstimates([g('a', 10.4), g('b', null), g('c', 7586), g('d', 0)], 5)).toEqual([
      { label: 'c', count: 7586 }, { label: 'a', count: 10 },
    ]);
  });

  it('ranks direct payments and labels their section', () => {
    const d = (scheme: string, amount: number | null): DirectTransfer => ({
      section: 'css', sl: 1, scheme, agency: '', amount, amountPrev: null, pageUrl: '',
      departmentSlugs: [], mappedBy: '',
    });
    expect(topDirect([d('x', null), d('y', 6033.9), d('z', 5555.61)], 1)).toEqual([{ label: 'y', count: 6034 }]);
    expect(sectionLabelKey('css')).toBe('Centrally sponsored');
    expect(sectionLabelKey('centralSector')).toBe('Central sector');
  });

  it('says how a direct payment was placed in a department', () => {
    expect(matchLabelKey('agency')).toBe('Matched by agency');
    expect(matchLabelKey('schemeName')).toBe('Matched by scheme name');
  });
});

describe('short scheme labels', () => {
  it('uses the printed acronym for a long name, else the name', () => {
    expect(shortSchemeLabel('Viksit Bharat - Guarantee for Rozgar and Ajeevika Mission (Gramin) (VB-G RAM-G)')).toBe('VB-G RAM-G');
    expect(shortSchemeLabel('Pradhan Mantri Garib Kalyan Anna Yojana (PMGKAY)')).toBe('PMGKAY');
    expect(shortSchemeLabel('Mission Flexible Pool (RCH)')).toBe('Mission Flexible Pool (RCH)');
    expect(shortSchemeLabel('Integrated Child Development Services (General Component)')).toBe('Integrated Child Development Services (General Component)');
    expect(shortSchemeLabel('Mahatma Gandhi National Rural Employment Guarantee Scheme')).toBe('Mahatma Gandhi National Rural Employment Guarantee Scheme');
  });
});
