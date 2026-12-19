export type CommitmentStatus = 'promised' | 'in_progress' | 'achieved' | 'stalled' | 'dropped';

export interface Commitment {
  id: number;
  departmentSlug: string;
  title: string;
  description?: string;
  kind?: string;
  status: CommitmentStatus;
  target?: string;
  sourceUrl?: string;
  createdAt: string;
  updatedAt: string;
  relatedCategorySlugs?: string[];
  districtId?: number | null;
  openIssueCount?: number;
}

export interface Achievement {
  id: number;
  departmentSlug: string;
  title: string;
  description?: string;
  achievedOn?: string;
  achievedDate?: string | null;
  commitmentId?: number;
  sourceUrl?: string;
  createdAt: string;
}

export interface ProgressSummary {
  totalCommitments: number;
  promised: number;
  inProgress: number;
  achieved: number;
  stalled: number;
  dropped: number;
  totalAchievements: number;
}

export interface DepartmentProgress {
  summary: ProgressSummary;
  commitments: Commitment[];
  achievements: Achievement[];
}

export interface SectorScorecard {
  category: string;
  departments: number;
  totalCommitments: number;
  achieved: number;
  inProgress: number;
  promised: number;
}

export interface CommitmentInput {
  departmentSlug?: string;
  title: string;
  description?: string;
  kind?: string;
  status?: CommitmentStatus;
  target?: string;
  sourceUrl?: string;
  relatedCategorySlugs?: string[];
  districtId?: number | null;
}

export interface AchievementInput {
  departmentSlug?: string;
  title: string;
  description?: string;
  achievedOn?: string;
  achievedDate?: string;
  commitmentId?: number | null;
  sourceUrl?: string;
}

/* Commitment lifecycle colors map to functional status tokens (hues preserved):
   amber=pending, blue=in-flight/reported, green=resolved, red=critical, warm grey=muted.
   Values are design tokens; consumers render them in a CSS context ([style] /
   [style.x] bindings) where var() resolves. */
export const COMMITMENT_STATUS_META: Record<CommitmentStatus, { label: string; color: string }> = {
  promised: { label: 'Promised', color: 'var(--status-pending-fg)' },
  in_progress: { label: 'In Progress', color: 'var(--status-reported-fg)' },
  achieved: { label: 'Achieved', color: 'var(--status-resolved-fg)' },
  stalled: { label: 'Stalled', color: 'var(--status-critical-fg)' },
  dropped: { label: 'Dropped', color: 'var(--text-muted)' }
};

export function commitmentStatusMeta(status: string): { label: string; color: string } {
  return COMMITMENT_STATUS_META[status as CommitmentStatus] ?? { label: status, color: 'var(--text-muted)' };
}

export const COMMITMENT_KINDS = ['manifesto', 'budget', 'scheme', 'other'];
export const COMMITMENT_STATUSES: CommitmentStatus[] = ['promised', 'in_progress', 'achieved', 'stalled', 'dropped'];
