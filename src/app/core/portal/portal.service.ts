import { HttpClient, HttpParams } from '@angular/common/http';
import { Injectable, inject } from '@angular/core';
import { Observable } from 'rxjs';
import { environment } from '../../../environments/environment';
import { IssuePoint } from '../issues/issue.models';
import { OfficialInsights } from '../official/official-insights.models';
import { GeoUnit, HotspotCell } from '../../shared/portal-geo/portal-geo.models';
import { AuthService } from '../auth/auth.service';
import { ActingDepartmentService } from './acting-department.service';

/**
 * Generic cross-portal analytics — the same `OfficialInsights`/GIS shapes as
 * `OfficialService`, but served off the shared `/portal/*` endpoints so any
 * authorized portal (Health, Police, …) can mount the reusable
 * `<app-portal-insights>` / `<app-portal-geo>` views as extension tabs
 * without depending on the department-official scope machinery.
 */
@Injectable({ providedIn: 'root' })
export class PortalService {
  private readonly http = inject(HttpClient);
  private readonly api = environment.apiUrl;
  private readonly auth = inject(AuthService);
  private readonly acting = inject(ActingDepartmentService);

  /** Appends `department=<slug>` when an admin (no real assignment) is acting
   *  as a department via `/department-portal?department=<slug>` — mirrors
   *  `OfficialService.withActingDepartment`; a real official is unaffected. */
  private withActingDepartment(params: HttpParams): HttpParams {
    const slug = this.acting.slug();
    if (slug && this.auth.hasRole('admin')) {
      return params.set('department', slug);
    }
    return params;
  }

  /** Scoped analytics — trend, aging, category×severity, district benchmark
   *  and citizen satisfaction — for the reusable `<app-portal-insights>` view. */
  insights(): Observable<OfficialInsights> {
    const params = this.withActingDepartment(new HttpParams());
    return this.http.get<OfficialInsights>(`${this.api}/portal/insights`, { params });
  }

  /** Geotagged points for the caller's scope, for the shared issues map. */
  points(f: { status?: string; category?: string; districtId?: number } = {}): Observable<IssuePoint[]> {
    let params = new HttpParams();
    if (f.status) params = params.set('status', f.status);
    if (f.category) params = params.set('category', f.category);
    if (f.districtId) params = params.set('districtId', f.districtId);
    params = this.withActingDepartment(params);
    return this.http.get<IssuePoint[]>(`${this.api}/portal/points`, { params });
  }

  /** Grid-aggregated issue-density hotspots (scoped), for the hotspot layer. */
  hotspots(cellKm = 1): Observable<{ cells: HotspotCell[] }> {
    let params = new HttpParams().set('cellKm', cellKm);
    params = this.withActingDepartment(params);
    return this.http.get<{ cells: HotspotCell[] }>(`${this.api}/portal/insights/hotspots`, { params });
  }

  /** Per-district rollup (scoped), for the district choropleth. */
  geoStats(level: 'district' = 'district'): Observable<{ units: GeoUnit[] }> {
    let params = new HttpParams().set('level', level);
    params = this.withActingDepartment(params);
    return this.http.get<{ units: GeoUnit[] }>(`${this.api}/portal/insights/geo`, { params });
  }
}
