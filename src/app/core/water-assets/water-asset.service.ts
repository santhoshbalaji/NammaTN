import { HttpClient, HttpParams } from '@angular/common/http';
import { Injectable, inject } from '@angular/core';
import { Observable } from 'rxjs';
import { environment } from '../../../environments/environment';
import {
  DepartmentScorecard,
  RoadAssetDetail,
  RoadAssetPoint,
  RoadAssetType,
  StorageReading,
  WaterAssetDetail,
  WaterAssetPoint,
  WaterAssetType,
} from './water-asset.models';

@Injectable({ providedIn: 'root' })
export class WaterAssetService {
  private readonly http = inject(HttpClient);
  private readonly base = environment.apiUrl;

  /** Waterbody map markers — reservoirs statewide; tanks require a district. */
  waterPoints(opts?: { type?: WaterAssetType; districtId?: number }): Observable<WaterAssetPoint[]> {
    let params = new HttpParams();
    if (opts?.type) params = params.set('type', opts.type);
    if (opts?.districtId) params = params.set('districtId', opts.districtId);
    return this.http.get<WaterAssetPoint[]>(`${this.base}/water-assets/points`, { params });
  }

  /** One waterbody with its issue track record. */
  waterAsset(id: number): Observable<WaterAssetDetail> {
    return this.http.get<WaterAssetDetail>(`${this.base}/water-assets/${id}`);
  }

  /** Historical storage-level readings for one waterbody, newest first. */
  storageHistory(id: number): Observable<StorageReading[]> {
    return this.http.get<StorageReading[]>(`${this.base}/water-assets/${id}/storage-history`);
  }

  /** Highways division offices / minor ports as map-marker rows. */
  roadPoints(type: RoadAssetType): Observable<RoadAssetPoint[]> {
    const params = new HttpParams().set('type', type);
    return this.http.get<RoadAssetPoint[]>(`${this.base}/road-assets/points`, { params });
  }

  /** One road asset with contact details + issue track record. */
  roadAsset(id: number): Observable<RoadAssetDetail> {
    return this.http.get<RoadAssetDetail>(`${this.base}/road-assets/${id}`);
  }

  /** Public per-district accountability rows for one department. */
  scorecard(department: string): Observable<DepartmentScorecard> {
    const params = new HttpParams().set('department', department);
    return this.http.get<DepartmentScorecard>(`${this.base}/issues/scorecard`, { params });
  }

  /** Simplified river lines for one district (display context on the map). */
  rivers(districtId: number): Observable<GeoJSON.FeatureCollection> {
    const params = new HttpParams().set('districtId', districtId);
    return this.http.get<GeoJSON.FeatureCollection>(`${this.base}/geo/rivers`, { params });
  }
}
