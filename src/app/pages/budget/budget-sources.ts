import type { DownloadDataset, SourceDocument } from '../../core/api/generated/models';
import { environment } from '../../../environments/environment';
import { displayCase } from '../../ui/display-text';
import { matchesQuery } from '../../ui/list-query';

/** English i18n keys for each CSV download. */
export const DATASET_TEXT: Record<string, { title: string; description: string }> = {
  'department-allocations': {
    title: 'Department allocations',
    description: 'Each department’s allocation for the year with its demand number. Revised estimates and spending are included only where an official source is linked.',
  },
  'demand-books': {
    title: 'Demand books',
    description: 'Net spending by major head for every demand for grants: accounts 2024-25, revised 2025-26, and the interim and revised budget 2026-27.',
  },
  'audited-grants': {
    title: 'Given vs spent, audited',
    description: 'CAG’s Appropriation Accounts, every year on file: for each grant, the money provided, the money spent, the saving and the amount surrendered.',
  },
  'central-funds': {
    title: 'Money from the Union government',
    description: 'What the Union released for each Government of India scheme, from CAG’s audited Finance Accounts.',
  },
  'central-estimates': {
    title: 'Union transfers in the budget',
    description: 'What the budget expects from the Union: the share of each Union tax and every grant, for the accounts, the revised estimate and the budget, as printed in Publication No. 60.',
  },
  'central-direct-transfers': {
    title: 'Union payments outside the State budget',
    description: 'What the Union paid straight to agencies in Tamil Nadu, scheme by scheme, from CAG’s Finance Accounts. CAG marks these figures unaudited.',
  },
  'state-comparison': {
    title: 'Tamil Nadu next to other states',
    description: 'Every state, the three union territories with a legislature and the all-states line from the Reserve Bank of India’s study of state budgets: deficits, liabilities, interest and committed spending, for the accounts, the revised estimate and the budget estimate.',
  },
  'jjm-districts': {
    title: 'Jal Jeevan Mission by district',
    description: 'Rural homes with a tap in each district, and the spending booked to schemes there each year, as the Union Jal Shakti portal reports it. A dated snapshot; not audited.',
  },
  'jjm-years': {
    title: 'Jal Jeevan Mission by year',
    description: 'The mission’s State account for each year: Union and State releases, spending and balance, as the Union Jal Shakti portal reports it. A dated snapshot; not audited.',
  },
  'wdc-pmksy-districts': {
    title: 'Watershed projects by district',
    description: 'Watershed projects, spending, work done and people reached in each district with a WDC-PMKSY 2.0 project, as the scheme portal reports it. A dated snapshot; not audited.',
  },
  'wdc-pmksy-years': {
    title: 'Watershed projects by year',
    description: 'Union release orders, treasury receipts passed to the State nodal agency and spending for each year, as the scheme portal reports them. A dated snapshot; not audited.',
  },
  works: {
    title: 'Works in the budget',
    description: 'Every work in the Public Works, Highways and Water Resources works books, with its estimate, spending and budget as printed.',
  },
  'audit-findings': {
    title: 'What CAG audits found',
    description: 'Compliance-audit findings from CAG reports, with CAG’s own summary quoted as printed.',
  },
  'policy-note-tables': {
    title: 'Policy Note tables',
    description: 'Tables from department Policy Notes that NammaTN staff have checked against the printed page, one cell per row.',
  },
  'monthly-actuals': {
    title: 'Monthly accounts',
    description: 'CAG’s Monthly Key Indicators: receipts, spending and borrowing each month against the budget.',
  },
  sources: {
    title: 'Document index',
    description: 'Every official document listed here, with its link and what NammaTN uses it for.',
  },
};

/** Filter groups for the document list. */
export const DOCUMENT_GROUPS: readonly { value: string; label: string; kinds: readonly string[] }[] = [
  { value: 'budget', label: 'Budget documents', kinds: ['budget', 'demand-book', 'works-book', 'budget-publication'] },
  { value: 'accounts', label: 'CAG accounts', kinds: ['appropriation-accounts', 'finance-accounts', 'monthly-accounts'] },
  { value: 'audit', label: 'CAG audit reports', kinds: ['audit-report'] },
  { value: 'policy', label: 'Policy Notes', kinds: ['policy-note'] },
  { value: 'rbi', label: 'RBI state finances', kinds: ['state-finances'] },
];

/** English i18n key for what NammaTN shows from a document. */
export const USE_LABEL: Record<string, string> = {
  'state-position': 'State budget figures',
  allocations: 'Department allocations',
  works: 'Works in the budget',
  audited: 'Given vs spent, audited',
  'central-funds': 'Money from the Union government',
  'state-comparison': 'Tamil Nadu next to other states',
  monthly: 'Monthly accounts',
  'audit-findings': 'What CAG audits found',
  'policy-note-tables': 'Policy Note tables',
  reference: 'Linked for reference',
};

/** English i18n key for a publisher code. */
export const PUBLISHER_LABEL: Record<string, string> = {
  'finance-dept': 'Finance Department',
  cag: 'CAG',
  rbi: 'Reserve Bank of India',
  'union-mis': 'Union ministry portal',
  department: 'The department',
};

/** English i18n key for a CSV unit. */
export function unitLabel(unit: string): string {
  switch (unit) {
    case 'INR crore': return '₹ crore';
    case 'INR thousand': return '₹ thousand';
    case 'INR lakh': return '₹ lakh';
    case 'as printed': return 'Units as printed';
    default: return '';
  }
}

/** Documents in a group (or all) whose title, year or kind matches the query. */
export function filterDocuments(docs: readonly SourceDocument[], group: string, query: string): SourceDocument[] {
  const kinds = DOCUMENT_GROUPS.find((g) => g.value === group)?.kinds;
  return docs.filter((d) => (!kinds || kinds.includes(d.kind)) && matchesQuery(query, d.title, d.year));
}

/** Number of documents in each group. */
export function groupCounts(docs: readonly SourceDocument[]): Record<string, number> {
  const out: Record<string, number> = {};
  for (const g of DOCUMENT_GROUPS) out[g.value] = docs.filter((d) => g.kinds.includes(d.kind)).length;
  return out;
}

/** Full URL of a dataset's CSV. */
export function downloadHref(d: Pick<DownloadDataset, 'path'>): string {
  return environment.apiUrl + d.path;
}

/**
 * A document title for display: the ALL-CAPS part a demand book prints
 * ("Demand No. 1: STATE LEGISLATURE (…)") in title case, the rest as is.
 */
export function documentTitle(title: string): string {
  const m = /^(.*?:\s*)([^(]+?)(\s*\(.*)?$/.exec(title);
  if (!m) return displayCase(title);
  return m[1] + displayCase(m[2]) + (m[3] ?? '');
}
