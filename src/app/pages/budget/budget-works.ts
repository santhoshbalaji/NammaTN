import type { BudgetWorkLine, WorksBookSummary, WorksHeadDifference } from '../../core/api/generated/models';

/**
 * A works-book amount (₹ crore in the API) at the scale it was printed: whole
 * rupees under ₹1 lakh (the books' ₹1,000 token provisions), lakh under
 * ₹1 crore, crore above. Null (a blank cell) is '—'.
 */
export function worksAmount(cr: number | null | undefined): string {
  if (cr == null) return '—';
  const rupees = Math.round(cr * 1e7);
  if (rupees === 0) return '₹0';
  if (Math.abs(rupees) < 1e5) return `₹${rupees.toLocaleString('en-IN')}`;
  if (Math.abs(cr) < 1) return `₹${(cr * 100).toFixed(2)} lakh`;
  if (Math.abs(cr) < 100) return `₹${cr.toFixed(2)} cr`;
  return `₹${Math.round(cr).toLocaleString('en-IN')} cr`;
}

/** ₹1,000 — the books' token provision that keeps a work open without funding it. */
export function isTokenProvision(cr: number | null | undefined): boolean {
  return cr != null && Math.round(cr * 1e7) === 1000;
}

/** "the-nilgiris" → "The Nilgiris". */
export function districtName(slug: string): string {
  return slug.split('-').map((w) => (w ? w[0].toUpperCase() + w.slice(1) : w)).join(' ');
}

/** English label key for where a work's district comes from (translate with i18n.t). */
export function districtBasisLabel(basis: string): string {
  return basis === 'named' ? 'District named in the work' : basis === 'division' ? 'District of the executing division' : '';
}

/** English label key for each difference column (translate with i18n.t). */
export const WORKS_COLUMN_LABELS: Record<string, string> = {
  estimate: 'Estimate',
  spentTo2025: 'Spent to 31 Mar 2025',
  re2025: 'Revised estimate 2025-26',
  ibe2026: 'Interim budget 2026-27',
  rbe2026: 'Revised budget 2026-27',
};

/** One line per differing column, e.g. "Spent to 31 Mar 2025: lines ₹10.27 cr more than the printed total". */
export function differenceParts(d: WorksHeadDifference): { column: string; amount: string; more: boolean }[] {
  return Object.entries(d.difference)
    .filter(([, v]) => v !== 0)
    .map(([k, v]) => ({ column: WORKS_COLUMN_LABELS[k] ?? k, amount: worksAmount(Math.abs(v)), more: v > 0 }));
}

/** Totals across books (₹ crore). */
export function booksTotal(books: WorksBookSummary[]): { works: number; rbe2026: number; heads: number; reconciled: number } {
  return books.reduce((t, b) => ({
    works: t.works + b.works, rbe2026: t.rbe2026 + b.rbe2026, heads: t.heads + b.heads, reconciled: t.reconciled + b.headsReconciled,
  }), { works: 0, rbe2026: 0, heads: 0, reconciled: 0 });
}

/** The work's place line: division, then district (with its basis). */
export function workPlace(w: Pick<BudgetWorkLine, 'division' | 'districts'>): string {
  const d = w.districts.map(districtName).join(', ');
  return [w.division, d].filter(Boolean).join(' · ');
}

export const WORKS_SORTS = ['rbe', 'estimate', 'spent', 'book'] as const;
export type WorksSort = (typeof WORKS_SORTS)[number];

/** English label key per sort. */
export const WORKS_SORT_LABELS: Record<WorksSort, string> = {
  rbe: 'Largest revised budget 2026-27',
  estimate: 'Largest estimate',
  spent: 'Most spent to 31 Mar 2025',
  book: 'Order in the book',
};
