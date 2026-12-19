import { HttpClient } from '@angular/common/http';
import { Injectable, inject } from '@angular/core';
import { Observable } from 'rxjs';
import { environment } from '../../../environments/environment';

/** Summary returned by POST /tngis/sync. Keys present only for steps that succeeded. */
export interface TngisSyncResult {
  districtBoundaries?: number;
  talukBoundaries?: number;
  talukOffices?: number;
  rdoOffices?: number;
  assemblyConstituencies?: number;
  geomCounts?: { districts: number; taluks: number; villages: number; assemblyConstituencies: number };
}

/** Summary returned by POST /tngis/sync/villages. */
export interface VillageSyncResult {
  districts: number;
  fetched: number;
  matched: number;
}

/** A GeoJSON FeatureCollection of village boundaries. */
export interface VillageFeatureCollection {
  type: 'FeatureCollection';
  features: {
    type: 'Feature';
    geometry: { type: string; coordinates: unknown };
    properties: { id: number; name: string; lgdCode?: string };
  }[];
}

@Injectable({ providedIn: 'root' })
export class TngisService {
  private readonly http = inject(HttpClient);
  private readonly base = environment.apiUrl;

  /** Ingest district + taluk boundaries and office coordinates from the TNGIS WFS. */
  sync(): Observable<TngisSyncResult> {
    return this.http.post<TngisSyncResult>(`${this.base}/tngis/sync`, {});
  }

  /** Ingest revenue-village boundaries for all 38 districts (heavy — ~10 min). */
  syncAllVillages(): Observable<VillageSyncResult> {
    return this.http.post<VillageSyncResult>(`${this.base}/tngis/sync/villages`, {});
  }

  /** Ingest revenue-village boundaries for one district (heavy). */
  syncDistrictVillages(districtId: number): Observable<{ fetched: number; matched: number }> {
    return this.http.post<{ fetched: number; matched: number }>(
      `${this.base}/tngis/sync/villages/${districtId}`,
      {}
    );
  }

  /** Village boundary polygons for a taluk (empty until that district's villages are synced). */
  villageBoundaries(talukId: number): Observable<VillageFeatureCollection> {
    return this.http.get<VillageFeatureCollection>(
      `${this.base}/jurisdiction/taluks/${talukId}/village-boundaries`
    );
  }
}
