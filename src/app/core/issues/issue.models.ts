export interface IssueCategory {
  id: number;
  slug: string;
  name: string;
  nameLocal?: string;
  description?: string;
  departmentSlug?: string;
  icon?: string;
  defaultSeverity: IssueSeverity;
  displayOrder: number;
  /** Confidential categories suppress community voting and default reports to private. */
  confidential?: boolean;
  active?: boolean;
  adminModified?: boolean;
  /** Category-specific parameters to collect when this category is selected. */
  fields?: CategoryField[];
}

/** Request body for admin create / update of a category. */
export interface AdminCategoryRequest {
  name: string;
  nameLocal: string;
  description: string;
  departmentSlug: string;
  icon: string;
  defaultSeverity: IssueSeverity;
  displayOrder: number;
  confidential: boolean;
  active: boolean;
  fields: CategoryField[];
}

export type CategoryFieldType = 'text' | 'textarea' | 'number' | 'select' | 'tel' | 'date' | 'checkbox';

/** One category-specific report parameter (see backend store.CategoryField). */
export interface CategoryField {
  key: string;
  label: string;
  labelLocal?: string;
  type: CategoryFieldType;
  options?: string[];
  required?: boolean;
  placeholder?: string;
  help?: string;
  prefix?: string;
}

export type IssueSeverity = 'low' | 'medium' | 'high' | 'critical';

// Community peer-verification model. Each issue has two gates (report + fix),
// each confirmed or disputed by citizens other than the reporter.
export type GateStatus = 'pending' | 'verified' | 'disputed';
export type FixStatus = 'none' | 'pending' | 'verified' | 'disputed';
export type VoteGate = 'report' | 'fix';
export type VoteValue = 'confirm' | 'dispute';

/** The single derived badge state, computed server-side from both gates. */
export type DisplayStatus =
  | 'unverified'
  | 'verified'
  | 'disputed'
  | 'fix_pending'
  | 'resolved'
  | 'fix_disputed';

/** Confirmations (or disputes) needed to flip a gate. Mirrors the backend. */
export const VERIFY_THRESHOLD = 3;

export interface Issue {
  id: number;
  title: string;
  description?: string;
  categoryId?: number;
  categorySlug?: string;
  categoryName?: string;
  categoryIcon?: string;
  departmentSlug?: string;
  departmentName?: string;
  districtId?: number;
  districtName?: string;
  talukId?: number;
  talukName?: string;
  villageId?: number;
  villageName?: string;
  acId?: number;
  acName?: string;
  /**
   * The containing urban-local-body ward — the finest urban jurisdiction unit,
   * resolved point-in-polygon from the TNGIS ward layers. wardBodyName/Kind are
   * the parent ULB ("Ward 52 · Madurai Corporation"). Rural issues carry
   * villageId/villageName instead.
   */
  wardId?: number;
  /** e.g. "Ward 52" */
  wardName?: string;
  wardNameLocal?: string;
  /** Corporation zone label, e.g. "Central Zone-III". */
  wardZone?: string;
  wardBodyName?: string;
  wardBodyNameLocal?: string;
  /** 'corporation' | 'municipality' | 'town_panchayat' */
  wardBodyKind?: string;
  locationText?: string;
  latitude?: number;
  longitude?: number;
  /** Coordinates to plot at: real GPS if present, else the AC centroid. */
  mapLatitude?: number;
  mapLongitude?: number;
  /** True when there is no GPS geotag and mapLatitude/mapLongitude is the AC centroid. */
  approximate?: boolean;
  photoUrl?: string;
  severity: IssueSeverity;
  reportStatus: GateStatus;
  reportConfirms: number;
  reportDisputes: number;
  fixStatus: FixStatus;
  fixConfirms: number;
  fixDisputes: number;
  fixedAt?: string;
  fixedNote?: string;
  fixedPhotoUrl?: string;
  displayStatus: DisplayStatus;
  createdAt: string;
  updatedAt: string;
  bribeAmountDemanded?: number;
  bribeAmountPaid?: number;
  bribePaymentMethod?: string;
  /** False when the reporter has hidden this issue from public view. */
  isPublic?: boolean;
  /** NammaTN moderators kept this issue out of public view; the reporter cannot re-publish it. */
  visibilityLocked?: boolean;
  /** The MLA for the issue's assembly constituency. */
  mlaName?: string;
  mlaParty?: string;
  mlaPhotoUrl?: string;
  /** Category-specific parameters keyed by CategoryField.key. */
  attributes?: Record<string, string | number | boolean>;
  /** The government facility this issue is about (set when reported from a hospital page). */
  hospitalId?: number;
  hospitalName?: string;
  /** The police station this issue is routed to (nearest, for a crime/safety report)
   *  or is about (reported from a station page). Carried alongside the department. */
  policeStationId?: number;
  policeStationName?: string;
  policeStationType?: string;
  /** The PWD/WRD water asset (reservoir/tank/dam) this issue is about. */
  waterAssetId?: number;
  waterAssetName?: string;
  /** Specialised wing / directorate this issue is routed to (DVAC, Cyber Crime Wing…). */
  wingSlug?: string;
  wingName?: string;
  wingAbbr?: string;
  wingHelpline?: string;
  /** Official police track — separate from community verification. */
  policeStatus?: '' | 'acknowledged' | 'in_progress' | 'action_taken' | 'resolved';
  policeStatusAt?: string;
  policeAcknowledgedAt?: string;
  policeResolvedAt?: string;
  policeFirRef?: string;
  policeActedBy?: string;
  /** Government-side Right-to-Service track (see ServiceStatus in core/service/service.models.ts). */
  serviceStatus?: string;
  slaDueAt?: string;
  acknowledgedAt?: string;
  escalatedAt?: string;
  serviceResolvedAt?: string;
}

export interface RoutedTo {
  departmentSlug?: string;
  departmentName?: string;
  officeName?: string;
  officeAddress?: string;
  /** Always empty now: contact details are never stored (see officeContactUrl). */
  officePhone?: string;
  /** Always empty now: contact details are never stored (see officeContactUrl). */
  officeEmail?: string;
  /** The office's official contact page — linked instead of stored phone/email. */
  officeContactUrl?: string;
  /**
   * The executing local authority (City Corporation / Municipality / Town
   * Panchayat) responsible for the location, when the category is one a local
   * body carries out and the point resolved to one. The department above is the
   * policy parent; this is who actually does the work.
   */
  localBodyName?: string;
  /** 'corporation' | 'municipality' | 'town_panchayat' */
  localBodyKind?: string;
  /**
   * The statewide board / undertaking that delivers the service — TANGEDCO for
   * power, TNPCB for pollution, TWAD/CMWSSB for water. The department above is
   * its policy parent; this is the operator that acts.
   */
  deliveryAgencyName?: string;
  deliveryAgencyAbbr?: string;
  deliveryAgencyHelpline?: string;
  /**
   * The most specific responsible OFFICIAL on record for the issue's
   * jurisdiction: a ward-scoped assignment beats a local-body one beats the
   * department's district officials. Empty when nobody is provisioned at any
   * of those scopes.
   */
  responsibleName?: string;
  responsibleLabel?: string;
  /** 'ward' | 'local_body' | 'district' */
  responsibleScope?: string;
}

export interface IssueUpdate {
  id: number;
  issueId: number;
  displayName: string;
  body: string;
  photoUrl?: string;
  updateType: 'note' | 'fix_evidence' | 'official_reply' | 'police_action';
  createdAt: string;
  /** Official / representative reply — badged in the thread. */
  isOfficial?: boolean;
  officialLabel?: string;
  officialDept?: string;
  /** official | mla | mp | police | platform (NammaTN itself) — which badge to render. */
  officialKind?: 'official' | 'mla' | 'mp' | 'police' | 'platform';
}

export interface IssueDetail extends Issue {
  routedTo?: RoutedTo;
  isReporter: boolean;
  // Reporter identity lives only on the detail payload, and the backend only
  // populates it when the viewer is the reporter — never on list rows.
  reporterName?: string;
  myReportVote?: VoteValue | '';
  myFixVote?: VoteValue | '';
  relatedCommitments?: any[];
  updates?: IssueUpdate[];
  /** Engagement state for the signed-in viewer + public follower count. */
  isFollowing?: boolean;
  followerCount?: number;
  /** False for a hidden or thin report: the page marks itself noindex. */
  indexable?: boolean;
  /** The earlier report this one repeats (only its reporter and admins still see it). */
  duplicateOfId?: number;
  /** The report does not say enough for anyone to act on it. */
  needsDetails?: boolean;
  /** NammaTN keeps this report's photo out of public view. */
  photoHidden?: boolean;
  /** The MP for the issue's district (detail-only). */
  mpName?: string;
  mpParty?: string;
}

export interface CategoryCount {
  slug: string;
  name: string;
  nameLocal?: string;
  icon?: string;
  count: number;
}

export interface CorruptionSummary {
  total: number;
  totalDemanded: number;
  totalPaid: number;
  topDistrict?: string;
}

/** Official-track SLA snapshot — only present on the department/police/health
 *  portal summary (GET /official/summary), not the public issue summary. */
export interface IssueSlaSummary {
  unacknowledged: number;
  onTime: number;
  dueSoon: number;
  breached: number;
  resolved: number;
  rejected: number;
  medianResolutionDays: number;
  avgAckHours: number;
  avgRating: number;
}

export interface IssueSummary {
  total: number;
  unverified: number;
  verified: number;
  fixPending: number;
  resolved: number;
  disputed: number;
  byCategory: CategoryCount[];
  corruption: CorruptionSummary;
  /** Official SLA-track stats, when the caller is scoped to a department/portal. */
  sla?: IssueSlaSummary;
}

/** One district's public-report tally for a category (GET /issues/district-counts).
 *  Aggregate + public-only — never exposes an individual complainant. */
export interface DistrictIssueCount {
  districtId: number;
  districtName: string;
  open: number;
  total: number;
}

export type LeaderboardScope = 'ac' | 'district';
export type LeaderboardSort = 'total' | 'open' | 'best' | 'worst';

export interface LeaderboardRow {
  scope: LeaderboardScope;
  acId?: number;
  acNumber?: number;
  acName?: string;
  districtId?: number;
  districtName?: string;
  repName?: string;
  repParty?: string;
  repPhotoUrl?: string;
  total: number;
  open: number;
  resolved: number;
  resolutionRate: number;
}

export interface IssuePoint {
  id: number;
  title: string;
  categorySlug?: string;
  categoryName?: string;
  categoryIcon?: string;
  status: DisplayStatus;
  severity: IssueSeverity;
  districtName?: string;
  photoUrl?: string;
  latitude: number;
  longitude: number;
  /** Assembly constituency this marker belongs to (set for AC-fallback markers). */
  acId?: number;
  acName?: string;
  /** True when there is no GPS geotag and the marker sits at the AC centroid. */
  approximate?: boolean;
}

export interface CreateIssueRequest {
  title: string;
  description?: string;
  category: string; // category slug
  districtId?: number;
  talukId?: number;
  villageId?: number;
  acId?: number;
  locationText?: string;
  latitude?: number;
  longitude?: number;
  photoUrl?: string;
  severity?: IssueSeverity;
  bribeAmountDemanded?: number;
  bribeAmountPaid?: number;
  bribePaymentMethod?: string;
  isPublic?: boolean;
  /** Optional manual routing override (department slug). */
  departmentSlug?: string;
  /** Optional facility this issue is about (set when reporting from a hospital page). */
  hospitalId?: number;
  /** Optional police station this issue is about (set when reporting from a station page). */
  policeStationId?: number;
  /** Optional waterbody this issue is about (set when reporting from a waterbody page). */
  waterAssetId?: number;
  /** Optional quarry/lease this issue is about (set when reporting from a mineral-asset page). */
  mineralAssetId?: number;
  /** Category-specific parameters keyed by CategoryField.key. */
  attributes?: Record<string, string | number | boolean>;
}

export interface MarkFixedRequest {
  note?: string;
  photoUrl?: string;
}

export type IssueSort = 'recent' | 'severity' | 'oldest' | 'deadline';

/** Official-track SLA bucket for the shared queue's SLA filter — mirrors the
 *  backend's IssueListFilter.slaState (department/police/health portals only). */
export type SlaState = 'breached' | 'due_soon' | 'unacknowledged';

export interface IssueListFilter {
  status?: string;
  category?: string;
  department?: string;
  /** Representative queue: only community-verified reports awaiting a fix. */
  verified?: boolean;
  /** Representative queue: only issues without a badged MLA/MP reply yet. */
  unanswered?: boolean;
  /** Representative queue: only issues in this ULB ward (issues.ward_id). */
  wardId?: number;
  /** Free-text keyword match on title/description. */
  q?: string;
  severity?: IssueSeverity;
  districtId?: number;
  villageId?: number;
  acId?: number;
  hospitalId?: number;
  policeStationId?: number;
  /** Issues at a specific water asset (reservoir/tank/dam). */
  waterAssetId?: number;
  mine?: boolean;
  /** 'urgency' is representative-queue only (verified first, confirms × age). */
  sort?: IssueSort | 'urgency';
  /** Official-track SLA bucket (department/police/health portals only). */
  slaState?: SlaState;
  limit?: number;
  offset?: number;
}

export const SORT_META: Record<IssueSort, string> = {
  recent: 'Most recent',
  severity: 'Highest severity',
  oldest: 'Oldest first',
  deadline: 'Deadline'
};

/** Display label + color for each derived badge state (lists, badges, the map).
   Colors are design tokens (src/styles/design-tokens.css) — these values are
   only ever consumed in CSS contexts ([style.color]/[style.background] and
   inline style attributes in map popover HTML), where var() resolves. Aligned to the
   status palette: verified→teal, disputed→critical-red, fix_disputed→disputed-
   orange, fix_pending→plum (no cold violet). */
export const DISPLAY_STATUS_META: Record<DisplayStatus, { label: string; color: string }> = {
  unverified: { label: 'Unverified', color: 'var(--status-pending-fg)' },
  verified: { label: 'Verified', color: 'var(--status-verified-fg)' },
  disputed: { label: 'Disputed', color: 'var(--status-critical-fg)' },
  fix_pending: { label: 'Fix reported', color: 'var(--earth-plum)' },
  resolved: { label: 'Resolved', color: 'var(--status-resolved-fg)' },
  fix_disputed: { label: 'Fix disputed', color: 'var(--status-disputed-fg)' }
};

export const SEVERITY_META: Record<IssueSeverity, { label: string; color: string }> = {
  low: { label: 'Low', color: 'var(--status-resolved-fg)' },
  medium: { label: 'Medium', color: 'var(--status-pending-fg)' },
  high: { label: 'High', color: 'var(--status-disputed-fg)' },
  critical: { label: 'Critical', color: 'var(--status-critical-fg)' }
};

export function displayStatusMeta(status: string): { label: string; color: string } {
  return DISPLAY_STATUS_META[status as DisplayStatus] ?? { label: status, color: 'var(--text-muted)' };
}

export function severityMeta(severity: string): { label: string; color: string } {
  return SEVERITY_META[severity as IssueSeverity] ?? { label: severity, color: 'var(--text-muted)' };
}
