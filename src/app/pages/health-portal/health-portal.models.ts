import { Hospital } from '../../core/hospitals/hospital.models';

// ── Issues models ─────────────────────────────────────────────────────────────

/** A citizen-reported issue in the health department scope, as returned by
 *  GET /health-portal/issues. Mirrors the backend store.Issue JSON shape. */
export interface PortalIssue {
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
  locationText?: string;
  photoUrl?: string;
  severity: string;
  reportStatus: string;
  fixStatus: string;
  displayStatus: string;
  createdAt: string;
  updatedAt: string;
  isPublic: boolean;
  hospitalId?: number;
  hospitalName?: string;
  /** True when an official has already replied — computed server-side so the
   *  list badge/filter is reliable without loading each issue's timeline. */
  hasOfficialReply?: boolean;
  acId?: number;
  acName?: string;
  /** Coordinates to plot this issue at: GPS geotag, or the AC centroid fallback. */
  mapLatitude?: number;
  mapLongitude?: number;
  /** True when there is no GPS geotag and mapLatitude/mapLongitude is the AC centroid. */
  approximate?: boolean;
}

/** A single update on an issue thread (citizen note, official reply, etc.). */
export interface PortalIssueUpdate {
  id: number;
  issueId: number;
  displayName: string;
  body: string;
  photoUrl?: string;
  updateType: string;
  createdAt: string;
  isOfficial: boolean;
  officialLabel?: string;
  officialDept?: string;
  officialKind?: string;
}

export interface PortalDistrictRef {
  id: number;
  name: string;
  lgd: number;
}

export interface PortalContext {
  /** "ministry" = admin/health_dept (statewide), "district" = health_district, "hospital" = hospital_manager */
  tier: 'ministry' | 'district' | 'hospital';
  /** Human-readable scope label e.g. "Erode district" or "Tamil Nadu — all districts" */
  scopeLabel: string;
  /** Assigned districts (populated for district tier; empty for ministry/hospital) */
  districts: PortalDistrictRef[];
  /** Total hospital count in scope */
  hospitalCount: number;
  /** Assigned hospitals (populated for hospital tier; empty for ministry/district) */
  hospitals: Hospital[];
}

// ── Insights models ───────────────────────────────────────────────────────────

export interface LabelCount {
  label: string;
  count: number;
}

export interface DistrictCoverage {
  name: string;
  hospitals: number;
  bedsTotal: number;
  bedsAvailable: number;
}

export interface IssueInsights {
  open: number;
  total: number;
  byCategory: LabelCount[];
}

export interface RecentHospital {
  name: string;
  districtName: string;
  updatedAt: string;    // ISO timestamp from Go
  updatedByName: string;
}

// ── New richer insight types ─────────────────────────────────────────────────

/** Hospitals with missing/stale data — powers the "Needs attention" card. */
export interface DataQuality {
  noBeds: number;
  noDoctors: number;
  stale: number;
  total: number;
}

/** Ministry-only: one row in the ranked district league table. */
export interface DistrictLeagueRow {
  name: string;
  hospitals: number;
  occupancyPct: number;
  openIssues: number;
}

/** District-only: lightweight hospital row for the monitoring table. */
export interface HospitalLite {
  id: number;
  name: string;
  hospitalType: string;
  occupancyPct: number;
  doctorsPresent: number;
  doctorsTotal: number;
  openIssues: number;
  isDistrictHead: boolean;
}

export interface HospitalBedWard {
  ward: string;
  total: number;
  available: number;
}

/** Hospital-only: single-facility cockpit snapshot. */
export interface FacilitySnapshot {
  id: number;
  name: string;
  bedsTotal: number;
  bedsAvailable: number;
  occupancyPct: number;
  /** False when this facility has not reported bed availability — show "—". */
  occupancyKnown: boolean;
  bedsReported: boolean;
  wards: HospitalBedWard[];
  doctorsPresent: number;
  doctorsTotal: number;
  openIssues: number;
  opdHours: string;
  is24h: boolean;
  isEmergency: boolean;
  updatedAt: string;
  updatedByName: string;
  /** When bed availability was last reported (ISO); null/undefined = never. */
  bedsUpdatedAt?: string | null;
}

export interface HealthInsights {
  tier: 'ministry' | 'district' | 'hospital';
  scopeLabel: string;

  hospitals: number;
  byType: LabelCount[];

  bedsTotal: number;
  bedsAvailable: number;
  occupancyPct: number;
  /** False when NO hospital in scope has reported bed availability — the UI
   *  shows "not reported" instead of a misleading 0/100%. */
  occupancyKnown: boolean;
  /** How many hospitals in scope contribute a bed-availability figure. */
  bedsReportedHospitals: number;

  doctorsPresent: number;
  doctorsTotal: number;

  staleCount: number;
  staleDays: number;

  districtCoverage: DistrictCoverage[];

  issues: IssueInsights;

  recentlyUpdated: RecentHospital[];

  // ── enriched fields ────────────────────────────────────────────────────────
  issuesByStatus: LabelCount[];
  dataQuality: DataQuality;
  districtLeague: DistrictLeagueRow[];
  taluks: LabelCount[];
  hospitalsDetail: HospitalLite[];
  facility?: FacilitySnapshot;
}
