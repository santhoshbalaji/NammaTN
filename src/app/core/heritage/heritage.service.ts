import { Injectable, inject } from '@angular/core';
import { HttpClient, HttpParams } from '@angular/common/http';
import { Observable } from 'rxjs';
import { environment } from '../../../environments/environment';
import { Issue } from '../issues/issue.models';
import {
  HeritageDistrictIdentity,
  HeritageFilter,
  HeritagePoint,
  HeritageSite,
  HeritageSummary,
} from './heritage.models';

@Injectable({ providedIn: 'root' })
export class HeritageService {
  private readonly http = inject(HttpClient);
  private readonly base = `${environment.apiUrl}/heritage`;

  private params(f: HeritageFilter = {}): HttpParams {
    let p = new HttpParams();
    if (f.era) p = p.set('era', f.era);
    if (f.category) p = p.set('category', f.category);
    if (f.protection) p = p.set('protection', f.protection);
    if (f.district) p = p.set('district', String(f.district));
    if (f.q) p = p.set('q', f.q);
    if (f.flagship) p = p.set('flagship', 'true');
    return p;
  }

  /** Lean markers for the GIS layer (bounded catalog — one cheap payload). */
  points(f: HeritageFilter = {}): Observable<HeritagePoint[]> {
    return this.http.get<HeritagePoint[]>(`${this.base}/sites/points`, { params: this.params(f) });
  }

  /** Full site records for the explorer's list rail. */
  list(f: HeritageFilter = {}): Observable<HeritageSite[]> {
    return this.http.get<HeritageSite[]>(`${this.base}/sites`, { params: this.params(f) });
  }

  /** One site by slug. */
  get(slug: string): Observable<HeritageSite> {
    return this.http.get<HeritageSite>(`${this.base}/sites/${encodeURIComponent(slug)}`);
  }

  /** Open civic issues within 1 km of the site (the civic tie-in block). */
  nearbyIssues(slug: string): Observable<Issue[]> {
    return this.http.get<Issue[]>(`${this.base}/sites/${encodeURIComponent(slug)}/nearby-issues`);
  }

  /** Headline counts for the welcome tile and explorer header. */
  summary(): Observable<HeritageSummary> {
    return this.http.get<HeritageSummary>(`${this.base}/summary`);
  }

  /** One district's identity strip: site count + GI-registered products. */
  districtIdentity(districtId: number): Observable<HeritageDistrictIdentity> {
    return this.http.get<HeritageDistrictIdentity>(`${this.base}/districts/${districtId}`);
  }
}
