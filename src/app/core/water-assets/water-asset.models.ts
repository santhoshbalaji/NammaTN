/** Public water-asset registry (TNGIS reservoirs + district tanks) + WRD/highways
 *  road assets — the citizen-facing "Water Bodies & Dams" and "Roads & Highways"
 *  module payloads. Mirrors backend/internal/store water/road asset shapes. */

import { AssetDepartmentRelation } from '../api/generated/models';
export type { AssetDepartmentRelation };

export type WaterAssetType = 'reservoir' | 'tank';

/** Lightweight map marker for a waterbody (GET /water-assets/points). */
export interface WaterAssetPoint {
  id: number;
  name: string;
  nameLocal?: string;
  type: WaterAssetType;
  latitude: number;
  longitude: number;
  openIssues: number;
  /** Current/total storage where officials have logged levels (0–100). */
  storagePercent?: number;
}

/** One waterbody with its issue track record (GET /water-assets/{id}). */
export interface WaterAssetDetail {
  id: number;
  name: string;
  nameLocal?: string;
  type: WaterAssetType;
  basinName?: string;
  custodian?: string;
  capacityMcft?: number;
  areaHa?: number;
  districtId?: number;
  districtName?: string;
  talukId?: number;
  talukName?: string;
  latitude: number;
  longitude: number;
  /** Storage levels — current level + freshness are entered by PWD/WRD officials. */
  currentStorageMcft?: number;
  storagePercent?: number;
  storageUpdatedAt?: string;
  openIssues: number;
  resolvedIssues: number;
  encroachmentReports: number;
  avgRating?: number;
  /** Canonical owning department (X1 interlink layer) — 'water-resources' today. */
  ownerDepartmentSlug: string;
  ownerDepartmentName: string;
  /** Other departments typed-linked to this asset (e.g. Natural Resources as
   *  the sand-mining regulator on a river reach). Excludes the owner itself. */
  relatedDepartments: AssetDepartmentRelation[];
}

/** One historical storage-level entry (GET /water-assets/{id}/storage-history). */
export interface StorageReading {
  currentMcft: number;
  totalMcft?: number;
  recordedAt: string;
}

export type RoadAssetType = 'division' | 'minor_port';

/** Lightweight marker for a highways division office / minor port. */
export interface RoadAssetPoint {
  id: number;
  name: string;
  nameLocal?: string;
  type: RoadAssetType;
  circleName?: string;
  latitude: number;
  longitude: number;
  openIssues: number;
}

/** One road asset with contact details + issue track record. */
export interface RoadAssetDetail extends RoadAssetPoint {
  districtName?: string;
  talukName?: string;
  address?: string;
  phone?: string;
  resolvedIssues: number;
}

/** Per-district accountability row (GET /issues/scorecard?department=highways). */
export interface ScorecardDistrictRow {
  districtId: number;
  districtName: string;
  total: number;
  open: number;
  resolved: number;
  resolutionRate: number;
  medianResolutionDays?: number;
}

/** Open-issue counts bucketed by the roads-potholes roadClass attribute. */
export interface ScorecardRoadClassRow {
  class: string;
  total: number;
  open: number;
}

export interface DepartmentScorecard {
  departmentSlug: string;
  districts: ScorecardDistrictRow[];
  byRoadClass: ScorecardRoadClassRow[];
}
