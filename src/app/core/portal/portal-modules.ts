/**
 * Formal registry of the four standalone departmental portals — documents the
 * "common core + department-specific plug-in tabs" shape that the portal
 * shells already implement independently (see each `*-portal-shell.component.ts`).
 *
 * This registry is LOAD-BEARING for one thing: `resolvePortalForDepartment`
 * below is the single source of truth for "which portal does department X
 * land in" — a department with a specialized portal (Health/Police/Finance)
 * always resolves to that portal; every other department resolves to the
 * generic Department Portal with `?department=<slug>`. Beyond that, this file
 * still mirrors what each shell renders (tabs/labels) so the module structure
 * is centralized for anyone extending a portal or adding a new one — the
 * working shells keep their own per-role nav-visibility gating
 * (`visible: this.isAdmin()`, etc.) and are NOT refactored to consume the
 * tab lists here; that gating logic must not be disturbed.
 *
 * `core` = tabs every scoped user of that portal sees (subject to the shell's
 * own role gates). `extensions` = department-specific plug-in tabs layered on
 * top of the shared portal-shell chrome. `departmentSlugs` = the
 * `departments.slug` values (see backend/internal/deptdata) that route to
 * this portal instead of the generic Department Portal.
 */

export interface PortalModuleTab {
  label: string;
  path: string;
  icon?: string;
}

export interface PortalModuleDef {
  key: string;
  label: string;
  accent: 'default' | 'brand';
  core: PortalModuleTab[];
  extensions: PortalModuleTab[];
  /** `departments.slug` values that resolve to this specialized portal.
   *  Empty/absent for the generic 'department' entry — every slug not listed
   *  here falls through to the generic Department Portal. */
  departmentSlugs?: string[];
}

export const PORTAL_MODULES: readonly PortalModuleDef[] = [
  {
    key: 'department',
    label: 'Department Portal',
    accent: 'default',
    core: [
      { label: 'Home', path: '/department-portal/home' },
      { label: 'Issues', path: '/department-portal/issues' },
      { label: 'People', path: '/department-portal/people' },
      // Common editable subpages, role-gated in the shell to leads / HR
      // Management / admins (like People).
      { label: 'Organisation', path: '/department-portal/organisation' },
      { label: 'Financials', path: '/department-portal/financials-report' },
      { label: 'Workforce', path: '/department-portal/workforce-strength' },
    ],
    extensions: [
      { label: 'Insights', path: '/department-portal/insights' },
      { label: 'Map', path: '/department-portal/map' },
      // PWD-only plug-in tabs — the shell shows these only when the signed-in
      // official has a 'public-works' assignment. Highways officials get their
      // enhancements as overlays/insight slices inside the Map + Insights tabs.
      { label: 'Water assets', path: '/department-portal/water-assets' },
      { label: 'Monsoon readiness', path: '/department-portal/monsoon' },
      // Natural Resources-only plug-in tabs (N2) — shown only when the
      // signed-in official has a 'natural-resources' assignment.
      { label: 'Mineral assets', path: '/department-portal/mineral-assets' },
      { label: 'Enforcement', path: '/department-portal/enforcement' },
      // HR Management-only plug-in tab (H1) — shown only when the signed-in
      // official has an 'hr-management' assignment. Unlike every other
      // extension tab here, this one reads every OTHER department's data too
      // (the consolidated cross-department cadre-strength matrix).
      { label: 'Workforce roll-up', path: '/department-portal/workforce' },
      // HR Management-only plug-in tabs (H2) — AIS roster maintenance
      // (relocated from /government/officers) and the read-only cadre_posts
      // eligibility / service-rules registry.
      { label: 'Cadre (AIS)', path: '/department-portal/cadre' },
      { label: 'Eligibility', path: '/department-portal/eligibility' },
      // HR Management-only plug-in tab (H4, final HRM phase) — cross-
      // department financial roll-up (allocation/scheme totals) plus the
      // state-level establishment aggregate; per-department payroll is
      // explicitly shown as not available (§7).
      { label: 'Financial roll-up', path: '/department-portal/financials' },
    ],
  },
  {
    key: 'health',
    label: 'Health Portal',
    accent: 'default',
    // 'health' = Health and Family Welfare Department (backend/internal/deptdata/data.go).
    departmentSlugs: ['health'],
    core: [
      { label: 'Home', path: '/health-portal/home' },
      { label: 'Issues', path: '/health-portal/issues' },
      { label: 'People', path: '/health-portal/people' },
    ],
    extensions: [
      { label: 'Hospitals', path: '/health-portal/hospitals' },
      { label: 'Insights', path: '/health-portal/insights' },
      { label: 'Map', path: '/health-portal/map' },
    ],
  },
  {
    key: 'finance',
    label: 'Finance Portal',
    accent: 'default',
    // 'finance' = Finance Department (backend/internal/deptdata/data.go).
    departmentSlugs: ['finance'],
    core: [
      { label: 'Home', path: '/finance-portal' },
    ],
    extensions: [
      { label: 'State position', path: '/finance-portal/state-position' },
      { label: 'Departments', path: '/finance-portal/departments' },
      { label: 'Quarterly', path: '/finance-portal/quarterly' },
      { label: 'Schemes', path: '/finance-portal/schemes' },
      { label: 'Trends', path: '/finance-portal/trends' },
    ],
  },
  {
    key: 'energy',
    label: 'Energy Portal',
    accent: 'brand',
    // 'energy' = Energy Department (backend/internal/deptdata/data.go) — houses
    // TANGEDCO / TANTRANSCO / TNERC / TEDA.
    departmentSlugs: ['energy'],
    core: [
      { label: 'Home', path: '/energy-portal/home' },
      { label: 'Issues', path: '/energy-portal/issues' },
      { label: 'People', path: '/energy-portal/people' },
    ],
    extensions: [
      { label: 'Substations', path: '/energy-portal/substations' },
      { label: 'Generation', path: '/energy-portal/generation' },
      { label: 'Insights', path: '/energy-portal/insights' },
      { label: 'Map', path: '/energy-portal/map' },
    ],
  },
  {
    key: 'police',
    label: 'Police Portal',
    accent: 'brand',
    // 'home' = Home, Prohibition and Excise Department, which houses Police
    // (backend/internal/deptdata/data.go) — there is no separate 'police' slug.
    departmentSlugs: ['home'],
    core: [
      { label: 'Home', path: '/police-portal/home' },
      { label: 'Routed Issues', path: '/police-portal/issues' },
      { label: 'People', path: '/police-portal/people' },
    ],
    extensions: [
      { label: 'Crime Insights', path: '/police-portal/crime-insights' },
      { label: 'Insights', path: '/police-portal/insights' },
      { label: 'Map', path: '/police-portal/map' },
    ],
  },
] as const;

/** Look up a portal module definition by its registry key. */
export function findPortalModule(key: string): PortalModuleDef | undefined {
  return PORTAL_MODULES.find((m) => m.key === key);
}

/** The route each specialized portal lands on (mirrors app.routes.ts). */
const SPECIALIZED_PORTAL_ROUTE: Record<string, string> = {
  health: '/health-portal',
  finance: '/finance-portal',
  police: '/police-portal',
  energy: '/energy-portal',
};

/**
 * Look up the specialized `PortalModuleDef` (health/finance/police) whose
 * `departmentSlugs` contains `slug`, or `null` if the department has no
 * specialized portal and belongs on the generic Department Portal instead.
 * `departments.slug` values are lowercase, so the lookup is normalized to be
 * case-safe regardless of what a caller passes in.
 */
export function specializedPortalFor(slug: string): PortalModuleDef | null {
  const normalized = slug.trim().toLowerCase();
  return (
    PORTAL_MODULES.find((m) => m.departmentSlugs?.includes(normalized)) ?? null
  );
}

export interface ResolvedPortal {
  route: string;
  queryParams?: Record<string, string>;
  specialized: boolean;
}

/**
 * Single source of truth for "which portal does this department land in":
 * a department with a specialized portal (Health/Police/Finance) always
 * resolves to that portal's own route; every other department resolves to
 * the generic Department Portal, scoped via `?department=<slug>`.
 */
export function resolvePortalForDepartment(slug: string): ResolvedPortal {
  const normalized = slug.trim().toLowerCase();
  const specialized = specializedPortalFor(normalized);
  if (specialized) {
    return { route: SPECIALIZED_PORTAL_ROUTE[specialized.key], specialized: true };
  }
  return {
    route: '/department-portal',
    queryParams: { department: normalized },
    specialized: false,
  };
}
