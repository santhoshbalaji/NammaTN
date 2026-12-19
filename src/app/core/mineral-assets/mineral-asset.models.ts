/** Public mineral-asset registry (Natural Resources quarries / leases / DMF
 *  works) — a curated-only store (no TNGIS geology/mining layer exists).
 *  Mirrors backend/internal/store/mineral_assets.go shapes. */

import { AssetDepartmentRelation } from '../api/generated/models';
export type { AssetDepartmentRelation };

export type MineralAssetKind = 'quarry' | 'lease' | 'dmf_work';
export type MineralType = 'river_sand' | 'rough_stone' | 'gravel' | 'limestone' | 'granite' | 'other';
export type MineralAssetStatus = 'active' | 'expired' | 'suspended';

/** One recorded status transition on a mineral asset — the enforcement trace
 *  (G6). The acting official is never included; the public record answers
 *  "when, why and did it return", not "who". */
export interface MineralAssetStatusChange {
  oldStatus: MineralAssetStatus;
  newStatus: MineralAssetStatus;
  reason?: string;
  changedAt: string;
}

/** Lightweight map marker for a mineral asset (GET /mineral-assets/points). */
export interface MineralAssetPoint {
  id: number;
  name: string;
  nameLocal?: string;
  kind: MineralAssetKind;
  mineral?: MineralType;
  status: MineralAssetStatus;
  latitude: number;
  longitude: number;
  openIssues: number;
  /** Validity window closed but the row is still 'active' — the "expired lease,
   *  still operating" signal (G12). Computed server-side. */
  leaseExpired?: boolean;
}

/** One mineral asset with its issue track record (GET /mineral-assets/{id}). */
export interface MineralAssetDetail {
  id: number;
  name: string;
  nameLocal?: string;
  kind: MineralAssetKind;
  mineral?: MineralType;
  status: MineralAssetStatus;
  lesseeMasked?: string;
  validFrom?: string;
  validTo?: string;
  districtId?: number;
  districtName?: string;
  talukId?: number;
  talukName?: string;
  latitude?: number;
  longitude?: number;
  openIssues: number;
  resolvedIssues: number;
  /** How fresh the underlying source is (DSR vintage / official entry date).
   *  Drives the visible staleness stamp (G12). ISO date, may be absent. */
  asOf?: string;
  /** Validity window closed but still 'active' — the red EXPIRED signal (G12). */
  leaseExpired?: boolean;
  /** Canonical owning department (X1 interlink layer) — 'natural-resources' today. */
  ownerDepartmentSlug: string;
  ownerDepartmentName: string;
  /** Other departments typed-linked to this asset. Excludes the owner itself. */
  relatedDepartments: AssetDepartmentRelation[];
  /** Lifecycle status transitions, newest first — the enforcement trace (G6). */
  statusHistory?: MineralAssetStatusChange[];
}
