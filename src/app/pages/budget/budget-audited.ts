import type { AuditedAccounts, AuditedGrant, AuditedLine, AuditedYear } from '../../core/api/generated/models';
import type { BarListRow } from '../../shared/charts/bar-list.component';

export type { AuditedAccounts, AuditedGrant, AuditedLine, AuditedYear };

/** Headline numbers for a set of grants (₹ crore). */
export interface AuditedSummary {
  provision: number;
  actual: number;
  /** Provision − actual; negative = spent more than authorised (excess). */
  saving: number;
  surrendered: number;
  /** Share of the provision spent (null when nothing was provided). */
  spentPct: number | null;
  savingPct: number | null;
}

export function auditedSummary(acc: Pick<AuditedAccounts, 'grants'>): AuditedSummary {
  let provision = 0, actual = 0, surrendered = 0;
  for (const g of acc.grants) {
    provision += g.provision;
    actual += g.actual;
    surrendered += g.surrendered;
  }
  const saving = provision - actual;
  return {
    provision, actual, saving, surrendered,
    spentPct: provision > 0 ? (actual * 100) / provision : null,
    savingPct: provision > 0 ? (saving * 100) / provision : null,
  };
}

/** "Grant 22" / "Debt charges" / "Public debt repayment" (English key for i18n). */
export function grantLabelKey(g: Pick<AuditedGrant, 'key' | 'number'>): { key: string; n?: number } {
  if (g.number) return { key: 'Grant {n}', n: g.number };
  if (g.key === 'debt-charges') return { key: 'Debt charges' };
  if (g.key === 'public-debt-repayment') return { key: 'Public debt repayment' };
  return { key: g.key };
}

const SECTION: Record<string, string> = { revenue: 'Revenue', capital: 'Capital', loan: 'Loans' };

/** "Revenue · voted" — English keys for the section and kind. */
export function lineLabelKeys(l: Pick<AuditedLine, 'section' | 'kind'>): { section: string; kind: string } {
  return { section: SECTION[l.section] ?? l.section, kind: l.kind === 'charged' ? 'Charged' : 'Voted' };
}

/** One row of the line-by-line table: a grant × section × voted/charged. */
export interface AuditedLineRow extends AuditedLine {
  rowKey: string;
  grant: AuditedGrant;
  /** Share of the provision left unspent (null when nothing was provided). */
  savingPct: number | null;
}

export function lineRows(acc: Pick<AuditedAccounts, 'grants'>): AuditedLineRow[] {
  return acc.grants.flatMap((g) => g.lines.map((l) => ({
    ...l,
    rowKey: `${g.key}/${l.section}/${l.kind}`,
    grant: g,
    savingPct: l.provision > 0 ? (l.saving * 100) / l.provision : null,
  })));
}

/** Supplementary grants as a share of the original — how much was added mid-year. */
export function supplementaryShare(acc: Pick<AuditedAccounts, 'grants'>): number | null {
  let original = 0, supplementary = 0;
  for (const g of acc.grants) {
    for (const l of g.lines) {
      original += l.original;
      supplementary += l.supplementary;
    }
  }
  return original > 0 ? (supplementary * 100) / original : null;
}

/** The largest unspent amounts (₹ crore, rounded), excess grants left out. */
export function topUnspent(acc: Pick<AuditedAccounts, 'grants'>, label: (g: AuditedGrant) => string, n = 10): BarListRow[] {
  return acc.grants
    .filter((g) => g.saving > 0)
    .sort((a, b) => b.saving - a.saving)
    .slice(0, n)
    .map((g) => ({ label: label(g), count: Math.round(g.saving) }));
}

/** "18.4%" with one decimal; "—" when missing. */
export function pct1(v: number | null | undefined): string {
  return v == null ? '—' : `${v.toFixed(1)}%`;
}

/** Newest first, for the table; the bar list keeps the years in order (oldest first). */
export function trendRows(acc: Pick<AuditedAccounts, 'trend'> | null): AuditedYear[] {
  return [...(acc?.trend ?? [])].reverse();
}

/** "Unspent, % of what was given" per year, oldest first (years with nothing given are skipped). */
export function trendBars(acc: Pick<AuditedAccounts, 'trend'> | null): BarListRow[] {
  return (acc?.trend ?? [])
    .filter((y) => y.savingPct != null)
    .map((y) => ({ label: y.year, count: Math.round((y.savingPct as number) * 10) / 10 }));
}
