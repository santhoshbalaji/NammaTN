import type {
  PoliceHierarchy, PoliceHierarchyDivision, PoliceHierarchyLevel, PoliceHierarchyPost, PoliceHierarchyStation, PoliceOrgFact, PoliceOrgHead, PoliceOrgOfficer, PoliceOrgSubDivision,
  PoliceOrgUnit, PoliceStructure as GeneratedPoliceStructure,
  PoliceStructureNode as GeneratedPoliceStructureNode, PoliceStructureSource,
} from '../api/generated/models';

export type PoliceUnitType = 'District' | 'City' | 'Special Unit';

export interface PoliceOfficer {
  id: number;
  name: string;
  designation: string;
  rankAbbr?: string; // DSP, SI, IGP … (derived from designation)
  rankOrder: number;
  isCommand: boolean;
  isIps: boolean;
  station?: string;
  policeStation?: string;
  phone?: string;
  email?: string;
  address?: string;
  officerId?: number;
}

export interface PoliceUnit {
  id: number;
  orgId: string;
  name: string;
  unitType: PoliceUnitType;
  category?: string; // wing taxonomy key (district | crime_branch | …)
  abbreviation?: string; // CB-CID, EOW, … ('' for plain district/city)
  displayName?: string; // friendly wing expansion
  zone?: string; // North | West | Central | South
  revenueDistrictId?: number;
  districtName?: string;
  /** Stations mapped to this office's structure node; 0 when unmapped or not the node's main office (no double counting). */
  stationCount: number;
  officerCount: number;
  commandCount: number;
  ipsCount: number;
  head?: PoliceOfficer;
  /** Its node in the official structure (/police/structure/:slug), when mapped. */
  orgUnitSlug?: string;
  /** Set on a hidden second portal organisation with the same name: the office it duplicates. */
  duplicateOf?: number;
  hiddenReason?: string;
  /** Every post its public contact page lists, filled or vacant, by rank and sub-division. */
  hierarchy?: PoliceHierarchy;
  officers: PoliceOfficer[];
  updatedAt: string;
}

/** Derived (officer-grouped) station view, used by the district detail page. */
export interface PoliceStation {
  name: string;
  talukId?: number;
  talukName?: string;
  officerCount: number;
  inChargeName?: string;
  inChargeDesignation?: string;
  inChargePhone?: string;
  inChargeIsIps?: boolean;
  address?: string;
}

export type PoliceStationType =
  | 'law_and_order'
  | 'all_women'
  | 'traffic'
  | 'cyber'
  | 'railway'
  | 'coastal'
  | 'armed'
  | 'outpost';

/** First-class, mappable police station — the citizen-facing, linkable unit. */
export interface PoliceStationRecord {
  id: number;
  name: string;
  nameLocal?: string;
  stationType: PoliceStationType | string;
  unitId?: number;
  unitName?: string;
  districtId?: number;
  districtName?: string;
  talukId?: number;
  talukName?: string;
  address?: string;
  phone?: string;
  email?: string;
  latitude?: number;
  longitude?: number;
  distanceKm?: number; // only set by the nearest-stations query
  openIssues: number;
  updatedAt: string;
}

/** Minimal, coordinate-bearing police station record for map markers (GET /police/stations/points). */
export interface PoliceStationPoint {
  id: number;
  name: string;
  type: string;
  latitude: number;
  longitude: number;
}

/** Station detail: officers reconciled to this station (often empty) + the parent
 *  unit's command officers as escalation contacts. */
export interface PoliceStationDetail extends PoliceStationRecord {
  officers: PoliceOfficer[];
  contacts: PoliceOfficer[];
  /** Its police district / commissionerate in the official structure, when mapped. */
  orgUnitSlug?: string;
  /** How that link was made: reviewed | official_list | official_list_spelling | contact_page | officer_roster | revenue_district. */
  orgMatchMethod?: string;
  /** The station's ID in the official police.tn.gov.in station list. */
  officialOrgId?: string;
  /** The sub-division its office's public contact page lists it under. */
  subDivision?: PoliceStationSubDivision;
}

export interface PoliceStationSubDivision {
  name: string;
  /** True for a special wing (cyber crime, district crime branch …), not a territorial sub-division. */
  special?: boolean;
  officers: PoliceHierarchyPost[];
  /** The station's own row on the page: its officer in charge, or vacant. */
  station: PoliceHierarchyStation;
  unitId: number;
  asOf: string;
}

export interface StationSyncResult {
  source: string; // 'osm-live' | 'embedded'
  fetched: number;
  upserted: number;
  resolved: number;
}

/** A specialised TN Police wing or separate directorate (curated routing target). */
export interface PoliceWing {
  slug: string;
  name: string;
  nameLocal?: string;
  abbr?: string;
  kind: 'police_wing' | 'directorate' | string;
  function: string;
  headRank?: string;
  helpline?: string;
  url?: string;
}

/** Labels for the station-type badges (English). */
export const POLICE_STATION_TYPE_LABELS: Record<string, string> = {
  law_and_order: 'Law & Order',
  all_women: 'All-Women Police',
  traffic: 'Traffic',
  cyber: 'Cyber Crime',
  railway: 'Railway',
  coastal: 'Coastal Security',
  armed: 'Armed Reserve',
  outpost: 'Outpost',
};

export interface PoliceSyncResult {
  units?: number;
  officers?: number;
  ipsOfficers?: number;
  unitsRemoved?: number;
  failedUnits?: number;
  aisOfficersAdded?: number;
  aisLinked?: number;
  warning?: string;
}

/** Scope of a police officer role assignment. */
export type PoliceOfficerScope = 'station' | 'unit' | 'wing' | 'state';

/** A user enrolled as a police officer, scoped to a station/unit/wing/state. */
export interface PoliceAssignment {
  id: number;
  userId: string;
  userName?: string;
  userEmail?: string;
  scope: PoliceOfficerScope | string;
  stationId?: number;
  stationName?: string;
  unitId?: number;
  unitName?: string;
  wingSlug?: string;
  rankLabel?: string;
  displayLabel?: string;
  active: boolean;
  createdBy?: string;
  createdAt: string;
  revokedAt?: string;
}

/** Request body for POST /admin/police-officers. */
export interface AssignPoliceOfficerRequest {
  userId: string;
  scope: PoliceOfficerScope;
  stationId?: number;
  unitId?: number;
  wingSlug?: string;
  rankLabel?: string;
  displayLabel?: string;
}

/**
 * Request body for POST /api/v1/police/officers (police-portal self-provisioning).
 * State-admin gated. Target by email (user must have signed in at least once).
 * Both 'wing' and 'directorate' UI types map to scope='wing' + wingSlug.
 */
export interface ProvisionPoliceOfficerRequest {
  email?: string;
  userId?: string;
  scope: 'station' | 'unit' | 'wing';
  stationId?: number;
  unitId?: number;
  wingSlug?: string;
  rankLabel?: string;
  displayLabel?: string;
}

/** The four stages of official police acknowledgment of a routed issue. */
export type PoliceStatus = 'acknowledged' | 'in_progress' | 'action_taken' | 'resolved';

/** Request body for POST /issues/{id}/police-action. */
export interface PoliceActionRequest {
  status: PoliceStatus;
  note?: string;
  firRef?: string;
}

// ── Police Insights ────────────────────────────────────────────────────────

/** A (slug, name, total, resolved, resolvedRate) breakdown row for wing/district tables. */
export interface PoliceBreakdownRow {
  slug: string;
  name: string;
  total: number;
  resolved: number;
  resolvedRate: number;
}

/** Status counts for the police-desk insights (all routed issues). */
export interface PoliceStatusCounts {
  new: number;
  acknowledged: number;
  inProgress: number;
  actionTaken: number;
  resolved: number;
}

/** Severity counts returned from the insights endpoint.
 *  The backend omits zero buckets, so each field may be absent (guard with `?? 0`). */
export interface PoliceSeverityCounts {
  low?: number;
  medium?: number;
  high?: number;
  critical?: number;
}

/** (slug, name, count) pair for category/severity breakdowns. */
export interface PoliceCategoryRow {
  slug: string;
  name: string;
  count: number;
}

/**
 * Full analytics payload for the police desk (GET /police/insights).
 * Scoped to the officer's assignments; women-safety filtered server-side.
 */
export interface PoliceInsights {
  total: number;
  byStatus: PoliceStatusCounts;
  open: number;
  resolvedRate: number;
  avgResponseMinutes: number | null;
  avgResolutionHours: number | null;
  byCategory: PoliceCategoryRow[];
  bySeverity: PoliceSeverityCounts;
  byWing: PoliceBreakdownRow[];
  byDistrict: PoliceBreakdownRow[];
}

// ── Police Responsiveness Scorecard ───────────────────────────────────────

/** Per-district responsiveness row (GET /insights/police-responsiveness). */
export interface PoliceResponsivenessDistrict {
  districtId?: number;
  districtName: string;
  total: number;
  resolved: number;
  resolvedRate: number;
  avgResponseMinutes: number | null;
}

/**
 * State-wide + per-district police responsiveness scorecard
 * (GET /insights/police-responsiveness, crime_insights or admin role).
 */
export interface PoliceResponsiveness {
  statewide: {
    total: number;
    resolved: number;
    resolvedRate: number;
    avgResponseMinutes: number | null;
  };
  districts: PoliceResponsivenessDistrict[];
}

// ── Official organisational structure (GET /police/structure[/{slug}]) ──
// The generated models type the inline arrays loosely; these narrow them.
export type {
  PoliceHierarchy, PoliceHierarchyDivision, PoliceHierarchyLevel, PoliceHierarchyPost, PoliceHierarchyStation,
  PoliceOrgFact, PoliceOrgHead, PoliceOrgOfficer, PoliceOrgSubDivision, PoliceOrgUnit, PoliceStructureSource,
};

export interface PoliceRankStrength { rank: string; abbr: string; sanctioned: number }
export interface PoliceStationCount { key: string; label: string; count: number; page: string }
export interface PoliceOrgGroup { key: string; label: string; page: string }
export interface PoliceOrgPost { title: string; rank?: string; sanctioned?: number; sourcePage: string }
export interface PoliceOrgOffice { id: number; name: string; unitType: string; officerCount: number }

export type PoliceStructure = Omit<GeneratedPoliceStructure, 'strength' | 'stations' | 'groups'> & {
  strength: PoliceRankStrength[];
  stations: PoliceStationCount[];
  groups: PoliceOrgGroup[];
};
export type PoliceStructureNode = Omit<GeneratedPoliceStructureNode, 'posts' | 'offices'> & {
  posts: PoliceOrgPost[];
  offices: PoliceOrgOffice[];
};
