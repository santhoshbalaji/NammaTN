import type { AsyncState } from '../../ui/async.component';

/** The store fields the hub-fed tabs switch on. */
export interface BudgetLoadState {
  loading(): boolean;
  error(): string;
  overview(): unknown;
}

/**
 * `ui-async` state for a tab fed by BudgetStateStore: skeleton while loading,
 * the error box (with Retry) only when there is nothing to show, else ready.
 */
export function budgetAsyncState(store: BudgetLoadState): AsyncState {
  if (store.loading()) return 'loading';
  if (store.overview()) return 'ready';
  return store.error() ? 'error' : 'empty';
}

/** A figure as a share of GSDP, e.g. "28.3% of GSDP" — '' when either side is missing. */
export function gsdpShare(value: number | null | undefined, gsdp: number | null | undefined, suffix: string): string {
  if (!value || !gsdp || gsdp <= 0) return '';
  return `${((Math.abs(value) * 100) / gsdp).toFixed(1)}% ${suffix}`;
}

/** ₹-crore amount, lakh-crore above ₹1 L cr; `missing` (translated) for null. */
export function formatCrore(v: number | null | undefined, missing = '—'): string {
  if (v == null) return missing;
  if (Math.abs(v) >= 100000) return `₹${(v / 100000).toFixed(2)} L cr`;
  return `₹${Math.round(v).toLocaleString('en-IN')} cr`;
}

/** Signed ₹-crore change, e.g. "+₹1,250 cr" / "-₹2.10 L cr". */
export function signedCrore(v: number): string {
  return `${v >= 0 ? '+' : ''}${formatCrore(v)}`;
}
