import { describe, expect, it } from 'vitest';
import type { WorksBookSummary } from '../../core/api/generated/models';
import { bookLabel } from './budget-works.component';
import { booksTotal, differenceParts, districtBasisLabel, districtName, isTokenProvision, workPlace, worksAmount } from './budget-works';

describe('works-book amounts', () => {
  it('prints each amount at the scale the book uses', () => {
    expect(worksAmount(null)).toBe('—');
    expect(worksAmount(undefined)).toBe('—');
    expect(worksAmount(0)).toBe('₹0');
    expect(worksAmount(0.0001)).toBe('₹1,000');          // 1 (₹ thousand) — a token provision
    expect(worksAmount(0.01)).toBe('₹1.00 lakh');         // 1,00
    expect(worksAmount(0.2735)).toBe('₹27.35 lakh');      // 27,35
    expect(worksAmount(10)).toBe('₹10.00 cr');            // 10,00,00
    expect(worksAmount(1868.5233)).toBe('₹1,869 cr');
  });

  it('recognises the ₹1,000 token provision only', () => {
    expect(isTokenProvision(0.0001)).toBe(true);
    expect(isTokenProvision(0.0002)).toBe(false);
    expect(isTokenProvision(null)).toBe(false);
  });
});

describe('works-book labels', () => {
  it('names districts from slugs', () => {
    expect(districtName('the-nilgiris')).toBe('The Nilgiris');
    expect(districtName('vellore')).toBe('Vellore');
  });

  it('explains where a district comes from', () => {
    expect(districtBasisLabel('named')).toBe('District named in the work');
    expect(districtBasisLabel('division')).toBe('District of the executing division');
    expect(districtBasisLabel('')).toBe('');
  });

  it('labels the three books', () => {
    expect(bookLabel('public-works')).toBe('Public Works (buildings)');
    expect(bookLabel('highways')).toBe('Highways');
    expect(bookLabel('water-resources')).toBe('Water Resources');
  });

  it('joins division and districts into one place line', () => {
    expect(workPlace({ division: 'Ooty (H) C&M Division', districts: ['the-nilgiris'] })).toBe('Ooty (H) C&M Division · The Nilgiris');
    expect(workPlace({ division: '', districts: [] })).toBe('');
  });
});

describe('works-book totals and differences', () => {
  const book = (pub: string, works: number, rbe: number, heads: number, ok: number): WorksBookSummary => ({
    publication: pub, departmentSlug: 'x', title: '', sourceUrl: '', works, heads, headsReconciled: ok,
    estimate: 0, spentTo2025: 0, re2025: 0, ibe2026: 0, rbe2026: rbe,
  });

  it('adds up the books', () => {
    expect(booksTotal([book('58', 609, 1226.5, 24, 24), book('67', 1010, 4078.6, 148, 141)]))
      .toEqual({ works: 1619, rbe2026: 1226.5 + 4078.6, heads: 172, reconciled: 165 });
  });

  it('describes each differing column with its direction', () => {
    const parts = differenceParts({
      publication: '67', head: '4700 02 800 AA', title: '', page: 52, pageUrl: '',
      difference: { spentTo2025: 10.266, estimate: -0.5, re2025: 0 },
    });
    expect(parts).toEqual([
      { column: 'Spent to 31 Mar 2025', amount: '₹10.27 cr', more: true },
      { column: 'Estimate', amount: '₹50.00 lakh', more: false },
    ]);
  });
});
