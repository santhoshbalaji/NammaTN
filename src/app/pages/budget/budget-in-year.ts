import type { MonthlyActuals, MonthlyActualsResponse, MonthlyIndicator } from '../../core/budget/budget-transparency.models';
import type { MonthTrendPoint } from '../../shared/charts/month-trend.component';

/**
 * Helpers for CAG's Monthly Key Indicators (Accounts at a Glance). Each
 * monthly report is cumulative from April, so a month's figure is "to the end
 * of that month" and is never added to another month's.
 */

export function latestMonth(d: MonthlyActualsResponse | null | undefined): MonthlyActuals | null {
  const months = d?.months ?? [];
  return months.length ? months[months.length - 1] : null;
}

export function indicator(m: MonthlyActuals | null | undefined, key: string): MonthlyIndicator | undefined {
  return m?.indicators.find((i) => i.key === key);
}

/** Cumulative actuals of one line, month by month ("Being compiled" months skipped). */
export function cumulativePoints(d: MonthlyActualsResponse | null | undefined, key: string): MonthTrendPoint[] {
  return (d?.months ?? []).flatMap((m) => {
    const v = indicator(m, key)?.actual;
    return v == null ? [] : [{ month: m.month, count: Math.abs(v) }];
  });
}

/** Moves points forward by whole years so last year's April lines up with this year's April. */
export function shiftYears(points: MonthTrendPoint[], years: number): MonthTrendPoint[] {
  return points.map((p) => {
    const m = /^(\d{4})-(\d{2})$/.exec(p.month);
    return m ? { month: `${Number(m[1]) + years}-${m[2]}`, count: p.count } : p;
  });
}

/** The same calendar month one year earlier ("2026-10" → "2025-10"). */
export function sameMonthLastYear(month: string): string {
  const m = /^(\d{4})-(\d{2})$/.exec(month);
  return m ? `${Number(m[1]) - 1}-${m[2]}` : '';
}

export interface PaceRow {
  key: string;
  label: string;
  /** Actual to the end of the latest month (₹ crore). */
  actual: number | null;
  /** Actual to the end of the same month last year (₹ crore), when CAG published it. */
  lastYear: number | null;
  /** Change against last year, in % (null when either side is missing). */
  change: number | null;
  /** CAG's own "% of budget" for this year and for the same period last year. */
  pctOfBudget: number | null;
  prevYearPct: number | null;
}

/** This year to date against the same months of last year, from CAG's own figures. */
export function paceRows(
  current: MonthlyActualsResponse | null | undefined,
  previous: MonthlyActualsResponse | null | undefined,
  lines: readonly { key: string; label: string }[],
): PaceRow[] {
  const m = latestMonth(current);
  if (!m) return [];
  const prevMonth = previous?.months.find((p) => p.month === sameMonthLastYear(m.month)) ?? null;
  return lines.flatMap(({ key, label }) => {
    const i = indicator(m, key);
    if (!i) return [];
    const actual = i.actual == null ? null : Math.abs(i.actual);
    const p = indicator(prevMonth, key)?.actual;
    const lastYear = p == null ? null : Math.abs(p);
    const change = actual != null && lastYear ? ((actual - lastYear) / lastYear) * 100 : null;
    return [{ key, label, actual, lastYear, change, pctOfBudget: i.pctOfBudget, prevYearPct: i.prevYearPct }];
  });
}
