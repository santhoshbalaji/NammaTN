import type { JJMDistrict, JJMDistricts, JJMYear, WDCDistrict, WDCDistricts, WDCYear } from '../../core/api/generated/models';

/**
 * Where a Union scheme's district-by-district view lives (a department's Budget
 * tab), for the scheme rows of the statewide Union-money tables; null when
 * there is none.
 */
export function districtViewFor(schemeName: string): { slug: string; fragment: string } | null {
  if (/jal jeevan/i.test(schemeName)) return { slug: 'rural-development', fragment: 'jjm' };
  if (/watershed/i.test(schemeName)) return { slug: 'agriculture', fragment: 'wdc-pmksy' };
  return null;
}

/** Percentage of a whole to `nd` places (0 when there is no whole). */
export function pctOf(part: number, whole: number, nd = 2): number {
  if (!(whole > 0)) return 0;
  const f = 10 ** nd;
  return Math.round((part * 100 * f) / whole) / f;
}

/** "92.59%" */
export function pctText(part: number, whole: number, nd = 2): string {
  return `${pctOf(part, whole, nd).toFixed(nd)}%`;
}

/** Indian digit grouping: 1,15,94,000. */
export function indian(n: number): string {
  return Math.round(n).toLocaleString('en-IN');
}

/** A count in lakh with two places: 1408637 → "14.09". */
export function lakhs(n: number): string {
  return (n / 100000).toFixed(2);
}

/** ₹ lakh → ₹ crore. */
export const lakhToCr = (lakh: number): number => lakh / 100;
/** ₹ → ₹ crore. */
export const rsToCr = (rs: number): number => rs / 1e7;

// ---- Jal Jeevan Mission ---------------------------------------------------------

export type JjmMetric = 'coverage' | 'without' | 'spent';

/** Union + State spending booked to schemes in the district, ₹ lakh (`fy` = one year, 'all' = every year on file). */
export function jjmSpendLakh(d: Pick<JJMDistrict, 'spend'>, fy: string): number {
  return d.spend.filter((s) => fy === 'all' || s.fy === fy).reduce((t, s) => t + s.centralLakh + s.stateLakh, 0);
}

/** Scheme count in the selected year (the latest year when `all`). */
export function jjmSchemes(d: Pick<JJMDistrict, 'spend'>, fy: string): number {
  const rows = d.spend.filter((s) => fy === 'all' || s.fy === fy);
  return fy === 'all' ? (rows.length ? Math.max(...rows.map((s) => s.schemes)) : 0) : rows.reduce((t, s) => t + s.schemes, 0);
}

export interface JjmRow {
  lgdCode: number;
  name: string;
  households: number;
  withTap: number;
  pct: number;
  without: number;
  schemes: number;
  spendCr: number;
  certified: boolean;
}

export function jjmRows(j: Pick<JJMDistricts, 'districts'>, fy: string, nameOf: (d: JJMDistrict) => string): JjmRow[] {
  return j.districts.map((d) => ({
    lgdCode: d.lgdCode, name: nameOf(d), households: d.households, withTap: d.withTap,
    pct: pctOf(d.withTap, d.households), without: d.households - d.withTap,
    schemes: jjmSchemes(d, fy), spendCr: lakhToCr(jjmSpendLakh(d, fy)), certified: d.certified,
  }));
}

/** One value per district for the map (`lgdCode` as the choropleth keys it). */
export function jjmMapMetrics(j: Pick<JJMDistricts, 'districts'>, metric: JjmMetric): { lgdCode: string; value: number }[] {
  return j.districts.map((d) => {
    const value = metric === 'coverage' ? pctOf(d.withTap, d.households) : metric === 'without' ? d.households - d.withTap : Math.round(lakhToCr(jjmSpendLakh(d, 'all')));
    return { lgdCode: String(d.lgdCode), value };
  });
}

/** Bars per year: Union release and Union + State expenditure, ₹ crore. */
export function jjmYearBars(years: readonly JJMYear[]): { release: { label: string; count: number }[]; spent: { label: string; count: number }[] } {
  return {
    release: years.map((y) => ({ label: y.fy, count: Math.round(y.centralReleaseCr) })),
    spent: years.map((y) => ({ label: y.fy, count: Math.round(y.expTotalCr) })),
  };
}

// ---- WDC-PMKSY 2.0 ---------------------------------------------------------------

export interface WdcRow {
  lgdCode: number;
  name: string;
  projects: number;
  areaHa: number;
  costCr: number;
  spentCr: number;
  spentPct: number;
  personDays: number;
  farmers: number;
}

export function wdcRows(w: Pick<WDCDistricts, 'districts'>, nameOf: (d: WDCDistrict) => string): WdcRow[] {
  return w.districts.map((d) => ({
    lgdCode: d.lgdCode, name: nameOf(d), projects: d.projects, areaHa: d.areaHa, costCr: lakhToCr(d.costLakh),
    spentCr: rsToCr(d.expenditureRs), spentPct: pctOf(d.expenditureRs, d.costLakh * 100000, 1),
    personDays: d.personDays, farmers: d.farmers,
  }));
}

const oneDecimal = (v: number): number => Math.round(v * 10) / 10;

/** Bars per year: Union release orders listed on the portal, and expenditure (where the portal reports the year), ₹ crore. */
export function wdcYearBars(years: readonly WDCYear[]): { releases: { label: string; count: number }[]; spent: { label: string; count: number }[] } {
  return {
    releases: years.map((y) => ({ label: y.fy, count: oneDecimal(rsToCr(y.goiReleaseRs)) })),
    spent: years.filter((y) => y.expenditureLakh != null).map((y) => ({ label: y.fy, count: oneDecimal(lakhToCr(y.expenditureLakh as number)) })),
  };
}
