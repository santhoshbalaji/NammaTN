import { CadrePost, CadreStrengthRow, DepartmentAsset, DepartmentWorkforce } from '../api/generated/models';
export type { CadrePost, CadreStrengthRow, DepartmentAsset, DepartmentWorkforce };

/**
 * A single person/position in a department's organisation tree.
 * `reports` holds the people who report to this member, forming the hierarchy.
 */
export interface OrgMember {
  id: number;
  /** Incumbent office-holder. Optional — a post may have no published incumbent yet. */
  name?: string;
  designation: string;
  /** Coarse rank used for the level badge, e.g. 'Minister', 'Secretary', 'HOD', 'Field'. */
  level: string;
  email?: string;
  phone?: string;
  office?: string;
  reports?: OrgMember[];
}

/**
 * Closed set of org-tree level badges the backend accepts for a post
 * (backend/internal/handler/department_org.go's validOrgLevels, itself
 * mirroring the level strings backend/internal/deptdata/data.go's seed
 * actually uses). 'Minister' is the department's political head — normally a
 * single seeded root — the rest are civil-service ranks used down the tree.
 */
export const ORG_LEVELS = ['Minister', 'Secretary', 'HOD', 'Field', 'Officer', 'Senior'] as const;
export type OrgLevel = (typeof ORG_LEVELS)[number];

export interface Department {
  id: string;
  name: string;
  /** Official Tamil name; absent when none is on record. */
  nameLocal?: string;
  shortName?: string;
  /** Grouping bucket shown in the sidebar, e.g. 'Administration & Revenue'. */
  category: string;
  description?: string;
  headquarters?: string;
  website?: string;
  /** Citation for the org/leadership data. */
  sourceUrl?: string;
  /** Current Head of Department (from the tn.gov.in HOD directory), when known. */
  head?: { name: string; designation?: string; phone?: string };
  /**
   * Top-level members of the organisation (usually a single root such as the
   * Minister or Secretary). Empty/undefined means the structure is not yet available.
   */
  org?: OrgMember[];
}
