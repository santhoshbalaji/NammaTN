import {
  PublicAssemblyRow,
  PublicMinisterRow,
} from '../public-dashboards/public-dashboard.models';

/**
 * Resolve an issue's constituency against the canonical public Assembly
 * directory. Issue.acId and PublicAssemblyRow.id both come from
 * assembly_constituencies, so the join stays exact instead of guessing a slug
 * from a translated or punctuated display name.
 */
export function findIssueAssembly(
  assemblies: PublicAssemblyRow[],
  acId: number | undefined,
): PublicAssemblyRow | null {
  if (!Number.isFinite(acId)) return null;
  return assemblies.find((assembly) => assembly.id === acId) ?? null;
}

/**
 * A department can legitimately appear under more than one Minister. Return
 * every canonical portfolio match and let the UI disclose that relationship
 * rather than selecting one person arbitrarily.
 */
export function findIssuePortfolioMinisters(
  ministers: PublicMinisterRow[],
  departmentSlug: string | undefined,
): PublicMinisterRow[] {
  const slug = departmentSlug?.trim().toLowerCase();
  if (!slug) return [];

  return ministers.filter((minister) =>
    minister.departments.some((department) => department.slug.trim().toLowerCase() === slug),
  );
}
