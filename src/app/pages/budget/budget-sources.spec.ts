import { describe, expect, it } from 'vitest';
import type { SourceDocument } from '../../core/api/generated/models';
import { DATASET_TEXT, DOCUMENT_GROUPS, USE_LABEL, documentTitle, downloadHref, filterDocuments, groupCounts, unitLabel } from './budget-sources';

const doc = (key: string, kind: SourceDocument['kind'], title: string, year = '2026-27'): SourceDocument => ({
  key, kind, title, year, url: `https://example.gov.in/${key}.pdf`, publisher: 'finance-dept', use: 'reference', figures: false, departmentSlugs: [],
});

const docs = [
  doc('d1', 'demand-book', 'Demand No. 39: BUILDINGS (Public Works Department)'),
  doc('w', 'works-book', 'Details of Works for Highways'),
  doc('a', 'appropriation-accounts', 'Appropriation Accounts 2024-25', '2024-25'),
  doc('r', 'audit-report', '6/2021: Report on Social Sector', '2021'),
  doc('p', 'policy-note', 'Policy Note 2026-27: Health and Family Welfare Department'),
];

describe('budget sources helpers', () => {
  it('filters by group and by every word of the query', () => {
    expect(filterDocuments(docs, '', '').length).toBe(5);
    expect(filterDocuments(docs, 'budget', '').map((d) => d.key)).toEqual(['d1', 'w']);
    expect(filterDocuments(docs, 'accounts', '').map((d) => d.key)).toEqual(['a']);
    expect(filterDocuments(docs, '', 'public works').map((d) => d.key)).toEqual(['d1']);
    expect(filterDocuments(docs, 'policy', '2026-27 health').map((d) => d.key)).toEqual(['p']);
    expect(filterDocuments(docs, 'audit', 'health')).toEqual([]);
  });

  it('counts every kind in exactly one group', () => {
    expect(groupCounts(docs)).toEqual({ budget: 2, accounts: 1, audit: 1, policy: 1, rbi: 0 });
    const kinds = DOCUMENT_GROUPS.flatMap((g) => g.kinds);
    expect(new Set(kinds).size).toBe(kinds.length);
    for (const k of ['budget', 'demand-book', 'works-book', 'budget-publication', 'appropriation-accounts', 'finance-accounts', 'monthly-accounts', 'audit-report', 'policy-note', 'state-finances']) {
      expect(kinds).toContain(k);
    }
  });

  it('labels every dataset, use and unit the API sends', () => {
    for (const k of ['department-allocations', 'demand-books', 'audited-grants', 'central-funds', 'jjm-districts', 'jjm-years', 'wdc-pmksy-districts', 'wdc-pmksy-years', 'works', 'audit-findings', 'policy-note-tables', 'monthly-actuals', 'sources']) {
      expect(DATASET_TEXT[k]?.title, k).toBeTruthy();
      expect(DATASET_TEXT[k]?.description, k).toBeTruthy();
    }
    for (const u of ['state-position', 'allocations', 'works', 'audited', 'central-funds', 'monthly', 'audit-findings', 'policy-note-tables', 'reference']) {
      expect(USE_LABEL[u], u).toBeTruthy();
    }
    expect(unitLabel('INR crore')).toBe('₹ crore');
    expect(unitLabel('INR thousand')).toBe('₹ thousand');
    expect(unitLabel('')).toBe('');
  });

  it('builds the CSV link under the API base', () => {
    expect(downloadHref({ path: '/budget/downloads/works.csv?year=2026-27&department=highways' }))
      .toBe('/api/v1/budget/downloads/works.csv?year=2026-27&department=highways');
  });

  it('title-cases the shouted part of a demand-book title only', () => {
    expect(documentTitle('Demand No. 1: STATE LEGISLATURE')).toBe('Demand No. 1: State Legislature');
    expect(documentTitle('Demand No. 6: ANIMAL HUSBANDRY (Animal Husbandry, Dairying)')).toBe('Demand No. 6: Animal Husbandry (Animal Husbandry, Dairying)');
    expect(documentTitle('Policy Note 2026-27: Health and Family Welfare Department')).toBe('Policy Note 2026-27: Health and Family Welfare Department');
    expect(documentTitle('Appropriation Accounts 2024-25')).toBe('Appropriation Accounts 2024-25');
  });
});
