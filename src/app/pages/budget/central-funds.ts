import type { CentralEstimates, CentralScheme, DirectTransfer, EstimateScheme, EstimateSeries } from '../../core/api/generated/models';

export type CentralGroup = CentralScheme['group'];

/** English i18n key for a scheme group. */
export function groupLabelKey(g: CentralGroup): string {
  switch (g) {
    case 'financeCommission': return 'Finance Commission grant';
    case 'otherTransfers': return 'Other transfer';
    default: return 'Centrally sponsored';
  }
}

/** Share of a whole, as "12.3%" ("—" when there is no whole). */
export function sharePct(part: number, whole: number): string {
  if (!whole) return '—';
  const p = (part / whole) * 100;
  return `${p < 0.1 && p > 0 ? '<0.1' : p.toFixed(1)}%`;
}

/** The largest releases, for a bar list (₹ crore, rounded). */
export function topReleases(schemes: readonly CentralScheme[], n: number): { label: string; count: number }[] {
  return [...schemes]
    .sort((a, b) => b.release - a.release)
    .slice(0, n)
    .map((s) => ({ label: s.shortName || s.name, count: Math.round(s.release) }));
}

/** Change from the year before, as a signed ₹ crore figure, or null when either year is missing. */
export function releaseChange(s: Pick<CentralScheme, 'release' | 'releasePrev'>): number | null {
  if (!s.release || !s.releasePrev) return null;
  return Math.round((s.release - s.releasePrev) * 100) / 100;
}

/** The largest expected grants in the budget year, for a bar list (₹ crore, rounded). */
export function topEstimates(schemes: readonly EstimateScheme[], n: number): { label: string; count: number }[] {
  return schemes
    .filter((s) => (s.values.budget ?? 0) > 0)
    .sort((a, b) => (b.values.budget ?? 0) - (a.values.budget ?? 0))
    .slice(0, n)
    .map((s) => ({ label: shortSchemeLabel(s.name), count: Math.round(s.values.budget ?? 0) }));
}

/** The largest direct releases in the year, for a bar list (₹ crore, rounded). */
export function topDirect(schemes: readonly DirectTransfer[], n: number): { label: string; count: number }[] {
  return schemes
    .filter((s) => (s.amount ?? 0) > 0)
    .sort((a, b) => (b.amount ?? 0) - (a.amount ?? 0))
    .slice(0, n)
    .map((s) => ({ label: shortSchemeLabel(s.scheme), count: Math.round(s.amount ?? 0) }));
}

/** One row of the budget-vs-accounts comparison table. */
export interface EstimateLine {
  key: string;
  /** English i18n key. */
  label: string;
  /** Indented "of which" line. */
  part: boolean;
  values: EstimateSeries;
}

/** Tax share, grants and the three grant groups, in printed order. */
export function estimateLines(e: CentralEstimates): EstimateLine[] {
  return [
    { key: 'taxShare', label: 'Share of Union taxes', part: false, values: e.taxShare },
    { key: 'grants', label: 'Grants from the Union', part: false, values: e.grants },
    { key: 'css', label: 'Centrally sponsored schemes', part: true, values: e.css },
    { key: 'financeCommission', label: 'Finance Commission grants', part: true, values: e.financeCommission },
    { key: 'otherTransfers', label: 'Other transfers', part: true, values: e.otherTransfers },
  ];
}

/** The named (2026-27) figure fields of a series; byColumn is the keyed map. */
export type EstimateField = Exclude<keyof EstimateSeries, 'byColumn'>;

/** Tax share + grants for one column (₹ crore), or null when either is missing. */
export function totalExpected(e: CentralEstimates, col: EstimateField): number | null {
  const t = e.taxShare[col];
  const g = e.grants[col];
  return t == null || g == null ? null : Math.round((t + g) * 100) / 100;
}

/** English i18n key for a direct-transfer section. */
export function sectionLabelKey(s: DirectTransfer['section']): string {
  return s === 'css' ? 'Centrally sponsored' : 'Central sector';
}

/** English i18n key for how an Appendix VI scheme was placed in a department. */
export function matchLabelKey(by: DirectTransfer['mappedBy']): string {
  return by === 'agency' ? 'Matched by agency' : 'Matched by scheme name';
}

/**
 * A chart label for a long printed scheme name: the acronym the source prints
 * in brackets at the end ("… Yojana (PMGKAY)" → "PMGKAY"), else the name.
 */
export function shortSchemeLabel(name: string): string {
  const m = /\(([^()]+)\)\s*$/.exec(name);
  if (name.length <= 28 || !m) return name;
  const tag = m[1].trim();
  const letters = tag.replace(/[^A-Za-z]/g, '');
  return tag.length <= 16 && letters.length >= 2 && letters === letters.toUpperCase() ? tag : name;
}
