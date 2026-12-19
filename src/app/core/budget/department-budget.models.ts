import type {
  AuditedAccounts,
  CagAuditReport,
  DepartmentBudgetAllocation,
  DepartmentBudgetPage as ApiDepartmentBudgetPage,
  DepartmentWorks,
} from '../api/generated/models';
import type { Scheme } from '../schemes/scheme.models';
import type { BudgetAnnouncement, BudgetDemandDetail } from './budget-transparency.models';

export type { AuditedAccounts, CagAuditReport, DepartmentBudgetAllocation };

/**
 * GET /departments/{slug}/budget — one department's money (₹ crore). The
 * generated contract types the new document registry; demands,
 * announcements and schemes reuse the shapes of the /budget and /schemes
 * endpoints, typed here. `allocation` is null when the department has no
 * allocation row for the year (no demand of its own).
 */
export type DepartmentBudgetPage = Omit<ApiDepartmentBudgetPage, 'allocation' | 'audited' | 'works' | 'demands' | 'announcements' | 'schemes'> & {
  allocation: DepartmentBudgetAllocation | null;
  /** CAG's audited given-vs-spent for its grants (latest edition); null when it has no grant. */
  audited: AuditedAccounts | null;
  /** The department's works book (PWD, Highways, Water Resources); null otherwise. */
  works: DepartmentWorks | null;
  demands: BudgetDemandDetail[];
  announcements: BudgetAnnouncement[];
  schemes: Scheme[];
};
