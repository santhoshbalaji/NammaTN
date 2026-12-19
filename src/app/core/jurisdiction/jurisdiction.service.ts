import { HttpClient, HttpParams } from '@angular/common/http';
import { Injectable, inject } from '@angular/core';
import { Observable } from 'rxjs';
import { environment } from '../../../environments/environment';
import {
  District,
  JurisdictionSummary,
  RevenueDivision,
  Taluk,
  Village
} from './jurisdiction.models';

@Injectable({ providedIn: 'root' })
export class JurisdictionService {
  private readonly http = inject(HttpClient);
  private readonly base = `${environment.apiUrl}/jurisdiction`;

  summary(): Observable<JurisdictionSummary> {
    return this.http.get<JurisdictionSummary>(`${this.base}/summary`);
  }

  districts(): Observable<District[]> {
    return this.http.get<District[]>(`${this.base}/districts`);
  }

  revenueDivisions(districtId: number): Observable<RevenueDivision[]> {
    return this.http.get<RevenueDivision[]>(`${this.base}/districts/${districtId}/revenue-divisions`);
  }

  taluks(districtId: number, divisionId?: number): Observable<Taluk[]> {
    let params = new HttpParams();
    if (divisionId) {
      params = params.set('divisionId', divisionId);
    }
    return this.http.get<Taluk[]>(`${this.base}/districts/${districtId}/taluks`, { params });
  }

  villages(talukId: number, limit = 100, offset = 0): Observable<Village[]> {
    const params = new HttpParams().set('limit', limit).set('offset', offset);
    return this.http.get<Village[]>(`${this.base}/taluks/${talukId}/villages`, { params });
  }

  /** Fuzzy search of urban local bodies + their wards ("madurai 52" → Ward 52 —
   *  Madurai Corporation). Backs the ward-scoped official assignment picker. */
  localBodies(q: string, limit = 20): Observable<LocalBodyHit[]> {
    const params = new HttpParams().set('q', q).set('limit', limit);
    return this.http.get<LocalBodyHit[]>(`${this.base}/local-bodies`, { params });
  }
}

export interface LocalBodyHit {
  id: number;
  name: string;
  nameLocal?: string;
  /** 'corporation' | 'municipality' | 'town_panchayat' | 'ward' */
  kind: string;
  parentName?: string;
  districtName?: string;
  /** Ready display string, e.g. "Ward 52 — Madurai Corporation (Madurai)". */
  label: string;
}
