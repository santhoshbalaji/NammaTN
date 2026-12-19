import { HttpClient, HttpParams } from '@angular/common/http';
import { Injectable, inject } from '@angular/core';
import { Observable } from 'rxjs';
import { environment } from '../../../environments/environment';
import { StorageReading, WaterAssetDetail } from '../water-assets/water-asset.models';
import { MineralAssetDetail, MineralAssetKind, MineralAssetStatus, MineralType } from '../mineral-assets/mineral-asset.models';
import { HrmConsolidatedWorkforceRow } from '../api/generated/models';

/** Lean map marker for a PWD/WRD water asset (reservoir / tank / dam). */
export interface WaterAssetPoint {
  id: number;
  name: string;
  nameLocal?: string;
  type: string;
  latitude: number;
  longitude: number;
  openIssues: number;
  /** Current/total storage where officials have logged levels (0–100). */
  storagePercent?: number;
}

/** Create payload for POST /portal/water-assets (admin / public-works officials). */
export interface WaterAssetCreate {
  name: string;
  nameLocal?: string;
  assetType: 'reservoir' | 'tank';
  basinName?: string;
  custodian?: string;
  capacityMcft?: number;
  latitude: number;
  longitude: number;
}

/** Partial update payload for PUT /portal/water-assets/{id}. */
export type WaterAssetUpdate = Partial<Omit<WaterAssetCreate, 'latitude' | 'longitude'>>;

/** Lean map marker for a Natural Resources mineral asset (quarry / lease / DMF work). */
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
  /** Validity window closed but still 'active' — the "expired lease" signal (G12). */
  leaseExpired?: boolean;
}

/** Create payload for POST /portal/mineral-assets (admin / natural-resources officials). */
export interface MineralAssetCreate {
  name: string;
  nameLocal?: string;
  kind: MineralAssetKind;
  mineral?: MineralType;
  status?: MineralAssetStatus;
  lesseeMasked?: string;
  validFrom?: string;
  validTo?: string;
  latitude: number;
  longitude: number;
}

/** Partial update payload for PUT /portal/mineral-assets/{id}. Validity dates
 *  accept null to CLEAR the date (a present key with a null value), distinct
 *  from omitting the key (leave unchanged). */
export type MineralAssetUpdate =
  Partial<Omit<MineralAssetCreate, 'latitude' | 'longitude' | 'status' | 'validFrom' | 'validTo'>> & {
    validFrom?: string | null;
    validTo?: string | null;
  };

/** Lean map marker for a Highways road asset (division HQ / minor port). */
export interface RoadAssetPoint {
  id: number;
  name: string;
  nameLocal?: string;
  type: string;
  circleName?: string;
  latitude: number;
  longitude: number;
  openIssues: number;
}

/** Per-district accountability rollup for one department's public issues. */
export interface ScorecardDistrictRow {
  districtId: number;
  districtName: string;
  total: number;
  open: number;
  resolved: number;
  resolutionRate: number;
  medianResolutionDays?: number;
}

/** Open/total split per citizen-declared road class (highways only). */
export interface ScorecardRoadClassCount {
  class: string;
  total: number;
  open: number;
}

export interface DepartmentScorecard {
  departmentSlug: string;
  districts: ScorecardDistrictRow[];
  byRoadClass?: ScorecardRoadClassCount[];
}

/**
 * Department-portal asset layers (Phase 3 staff-portal extensions): the PWD
 * water-asset registry (reservoirs statewide, tanks per district), the
 * Highways road-asset registry (divisions + minor ports), simplified river
 * lines per district, and the public per-department district scorecard.
 *
 * Lives under core/portal (not core/water-assets) — the citizen-side pages
 * own their own services; this one is scoped to the staff portals.
 */
@Injectable({ providedIn: 'root' })
export class PortalAssetsService {
  private readonly http = inject(HttpClient);
  private readonly api = environment.apiUrl;

  /** Water-asset markers. Reservoirs may be statewide; tanks require districtId. */
  waterAssetPoints(f: { type: 'reservoir' | 'tank'; districtId?: number }): Observable<WaterAssetPoint[]> {
    let params = new HttpParams().set('type', f.type);
    if (f.districtId) params = params.set('districtId', f.districtId);
    return this.http.get<WaterAssetPoint[]>(`${this.api}/water-assets/points`, { params });
  }

  /** One waterbody with capacity/storage details — used to prefill the edit form. */
  waterAssetDetail(id: number): Observable<WaterAssetDetail> {
    return this.http.get<WaterAssetDetail>(`${this.api}/water-assets/${id}`);
  }

  /** Register a new water asset (403 unless admin / public-works official). */
  createWaterAsset(body: WaterAssetCreate): Observable<WaterAssetDetail> {
    return this.http.post<WaterAssetDetail>(`${this.api}/portal/water-assets`, body);
  }

  /** Curate an existing asset — any subset of the editable fields. */
  updateWaterAsset(id: number, body: WaterAssetUpdate): Observable<WaterAssetDetail> {
    return this.http.put<WaterAssetDetail>(`${this.api}/portal/water-assets/${id}`, body);
  }

  /** Log the current storage level (and optionally correct total capacity). */
  updateWaterStorage(id: number, body: { currentStorageMcft: number; totalStorageMcft?: number }): Observable<WaterAssetDetail> {
    return this.http.put<WaterAssetDetail>(`${this.api}/portal/water-assets/${id}/storage`, body);
  }

  /** Historical storage readings for one asset, newest first (public). */
  storageHistory(id: number): Observable<StorageReading[]> {
    return this.http.get<StorageReading[]>(`${this.api}/water-assets/${id}/storage-history`);
  }

  /** Road-asset markers (45 divisions / 6 minor ports) — small, always statewide. */
  roadAssetPoints(type: 'division' | 'minor_port'): Observable<RoadAssetPoint[]> {
    const params = new HttpParams().set('type', type);
    return this.http.get<RoadAssetPoint[]>(`${this.api}/road-assets/points`, { params });
  }

  /** Mineral-asset markers (quarries / leases / DMF works) — curated, always statewide. */
  mineralAssetPoints(f?: { kind?: MineralAssetKind; status?: MineralAssetStatus; districtId?: number }): Observable<MineralAssetPoint[]> {
    let params = new HttpParams();
    if (f?.kind) params = params.set('kind', f.kind);
    if (f?.status) params = params.set('status', f.status);
    if (f?.districtId) params = params.set('districtId', f.districtId);
    return this.http.get<MineralAssetPoint[]>(`${this.api}/mineral-assets/points`, { params });
  }

  /** One mineral asset with its issue track record — used to prefill the edit form. */
  mineralAssetDetail(id: number): Observable<MineralAssetDetail> {
    return this.http.get<MineralAssetDetail>(`${this.api}/mineral-assets/${id}`);
  }

  /** Register a new mineral asset (403 unless admin / natural-resources official). */
  createMineralAsset(body: MineralAssetCreate): Observable<MineralAssetDetail> {
    return this.http.post<MineralAssetDetail>(`${this.api}/portal/mineral-assets`, body);
  }

  /** Curate an existing mineral asset — any subset of the editable fields. */
  updateMineralAsset(id: number, body: MineralAssetUpdate): Observable<MineralAssetDetail> {
    return this.http.put<MineralAssetDetail>(`${this.api}/portal/mineral-assets/${id}`, body);
  }

  /** Transition an asset's lifecycle status (active / expired / suspended). The
   *  reason is logged to the asset's public status history (the G6 enforcement
   *  trace) — pass a short justification (e.g. "lease expired"). */
  setMineralAssetStatus(id: number, status: MineralAssetStatus, reason?: string): Observable<MineralAssetDetail> {
    return this.http.put<MineralAssetDetail>(`${this.api}/portal/mineral-assets/${id}/status`, { status, reason });
  }

  /** Simplified river lines intersecting a district, as a GeoJSON FeatureCollection. */
  rivers(districtId: number): Observable<GeoJSON.FeatureCollection> {
    const params = new HttpParams().set('districtId', districtId);
    return this.http.get<GeoJSON.FeatureCollection>(`${this.api}/geo/rivers`, { params });
  }

  /** Public per-district scorecard for one department (+ road-class split). */
  scorecard(department: string): Observable<DepartmentScorecard> {
    const params = new HttpParams().set('department', department);
    return this.http.get<DepartmentScorecard>(`${this.api}/issues/scorecard`, { params });
  }

  /**
   * H1 HRM cross-department consolidation (docs/nrd-hrm-departmental-
   * portals.md §3.2 item 3, §6.2): the cadre-strength matrix across every
   * department — one row per department with derived AIS counts and any
   * curated state/subordinate cadre totals. 403 unless the caller holds an
   * active hr-management assignment (or admin).
   */
  hrmConsolidatedWorkforce(): Observable<HrmConsolidatedWorkforceRow[]> {
    return this.http.get<HrmConsolidatedWorkforceRow[]>(`${this.api}/portal/hrm/cadre-strength`);
  }
}
