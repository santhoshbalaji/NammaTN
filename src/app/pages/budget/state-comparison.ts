import type { StateFinances, StateFinancesRow, StateFinancesValues } from '../../core/api/generated/models';

/** The five indicators, in the order they are offered. */
export type IndicatorKey = keyof StateFinancesValues;
export const INDICATOR_KEYS: readonly IndicatorKey[] = ['gfdGsdp', 'rdGsdp', 'liabGsdp', 'interestRr', 'committedRe'];

/** English i18n keys for each indicator: chip label, table header, chart title. */
export const INDICATOR_TEXT: Record<IndicatorKey, { chip: string; header: string; title: string }> = {
  gfdGsdp: {
    chip: 'Fiscal deficit', header: 'Fiscal deficit, % of GSDP',
    title: 'Gross fiscal deficit, per cent of GSDP',
  },
  rdGsdp: {
    chip: 'Revenue deficit', header: 'Revenue deficit, % of GSDP',
    title: 'Revenue deficit (+) or surplus (−), per cent of GSDP',
  },
  liabGsdp: {
    chip: 'Outstanding liabilities', header: 'Liabilities, % of GSDP',
    title: 'Outstanding liabilities, per cent of GSDP',
  },
  interestRr: {
    chip: 'Interest payments', header: 'Interest, % of revenue receipts',
    title: 'Interest payments, per cent of revenue receipts'
  },
  committedRe: {
    chip: 'Committed expenditure', header: 'Committed, % of revenue expenditure',
    title: 'Committed expenditure, per cent of revenue expenditure'
  },
};

/**
 * A chart label on two lines, broken between words where the lines come out
 * most even, once it is longer than `max` characters. The canvas cannot wrap
 * by itself, and the Tamil "all states and UTs" runs off a phone-width chart.
 * Nothing is cut off.
 */
export function wrapLabel(text: string, max = 28): string {
  if (text.length <= max) return text;
  const words = text.split(' ');
  let best = text;
  let width = text.length;
  for (let i = 1; i < words.length; i++) {
    const lines = [words.slice(0, i).join(' '), words.slice(i).join(' ')];
    const longest = Math.max(...lines.map((l) => l.length));
    if (longest < width) {
      width = longest;
      best = lines.join('\n');
    }
  }
  return best;
}

/** English i18n key for a stage code. */
export const STAGE_LABEL: Record<string, string> = {
  accounts: 'Accounts',
  revised: 'Revised estimate',
  budget: 'Budget estimate',
};

/** One state or UT's value for an indicator in a year. */
export function valueOf(row: Pick<StateFinancesRow, 'values'>, key: IndicatorKey, year: number): number {
  return row.values[key][year];
}

/** True where a computed ratio could round either way at one decimal. */
export function isApprox(row: Pick<StateFinancesRow, 'approx'>, key: IndicatorKey, year: number): boolean {
  if (key === 'gfdGsdp') return row.approx.gfdGsdp[year] === true;
  if (key === 'rdGsdp') return row.approx.rdGsdp[year] === true;
  return false;
}

/** "31.0%", with "≈ " in front for a ratio that could round either way. A surplus keeps its minus sign. */
export function formatPct(v: number, approx = false): string {
  // Round half away from zero on the printed digits (3.65 -> 3.7, not binary 3.6).
  const r = (Math.sign(v) * Math.round(Math.abs(v) * 10 + 1e-7)) / 10;
  const s = (Object.is(r, -0) ? 0 : r).toFixed(1).replace('-', '−');
  return `${approx ? '≈ ' : ''}${s}%`;
}

export interface Summary {
  /** Tamil Nadu's value. */
  tn: number;
  tnApprox: boolean;
  /** RBI's All States and UTs line (per cent of GDP for the GSDP ratios). */
  all: number;
  min: number;
  max: number;
}

/** Tamil Nadu, the all-states line and the range over the 28 states. */
export function summarise(f: StateFinances, key: IndicatorKey, year: number): Summary {
  const states = f.states.filter((s) => s.kind === 'state');
  const tn = states.find((s) => s.code === 'TN');
  const vals = states.map((s) => valueOf(s, key, year));
  return {
    tn: tn ? valueOf(tn, key, year) : NaN,
    tnApprox: tn ? isApprox(tn, key, year) : false,
    all: valueOf(f.allStates, key, year),
    min: Math.min(...vals),
    max: Math.max(...vals),
  };
}

export interface Dot {
  code: string;
  name: string;
  value: number;
  approx: boolean;
  /** Vertical position 0–1: fans neighbours apart so dots do not hide each other. */
  y: number;
}

/**
 * The 28 states as dots for one indicator. Dots within 0.9 of each other on
 * the axis are placed on different rows (a deterministic fan, not a ranking).
 */
export function dots(f: StateFinances, key: IndicatorKey, year: number): Dot[] {
  const states = f.states
    .filter((s) => s.kind === 'state')
    .map((s) => ({ code: s.code, name: s.name, value: valueOf(s, key, year), approx: isApprox(s, key, year) }))
    .sort((a, b) => a.value - b.value);
  const rows = [0.2, 0.5, 0.8, 0.35, 0.65];
  const lastOnRow: number[] = rows.map(() => -Infinity);
  const span = Math.max(...states.map((s) => s.value)) - Math.min(...states.map((s) => s.value));
  const gap = Math.max(0.9, span * 0.045);
  return states.map((s) => {
    let r = lastOnRow.findIndex((x) => s.value - x >= gap);
    if (r < 0) r = lastOnRow.indexOf(Math.min(...lastOnRow));
    lastOnRow[r] = s.value;
    return { ...s, y: rows[r] };
  });
}

/** Table row for one state or UT in the chosen year. */
export interface TableRow {
  code: string;
  name: string;
  kind: string;
  values: Record<IndicatorKey, number>;
  approx: Record<IndicatorKey, boolean>;
}

export function tableRows(f: StateFinances, year: number): TableRow[] {
  return f.states.map((s) => ({
    code: s.code,
    name: s.name,
    kind: s.kind,
    values: Object.fromEntries(INDICATOR_KEYS.map((k) => [k, valueOf(s, k, year)])) as Record<IndicatorKey, number>,
    approx: Object.fromEntries(INDICATOR_KEYS.map((k) => [k, isApprox(s, k, year)])) as Record<IndicatorKey, boolean>,
  }));
}

/** Axis bounds with a little room either side; deficit axes always include zero. */
export function axisBounds(values: readonly number[], includeZero: boolean): { min: number; max: number } {
  let lo = Math.min(...values);
  let hi = Math.max(...values);
  if (includeZero) {
    lo = Math.min(lo, 0);
    hi = Math.max(hi, 0);
  }
  const pad = Math.max(0.5, (hi - lo) * 0.06);
  return { min: Math.floor(lo - pad), max: Math.ceil(hi + pad) };
}
