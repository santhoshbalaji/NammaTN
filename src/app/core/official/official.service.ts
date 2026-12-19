import { HttpClient, HttpParams } from '@angular/common/http';
import { Injectable, inject, signal } from '@angular/core';
import { Observable, tap } from 'rxjs';
import { environment } from '../../../environments/environment';
import { Issue, IssueListFilter, IssueSummary, IssueUpdate, IssuePoint } from '../issues/issue.models';
import { OfficialAssignment, PromoteOfficialRequest } from './official.models';
import { OfficialInsights } from './official-insights.models';
import { GeoUnit, HotspotCell } from '../../shared/portal-geo/portal-geo.models';
import { AuthService } from '../auth/auth.service';
import { ActingDepartmentService } from '../portal/acting-department.service';

/**
 * Government-personnel workspace: an official's scoped queue, badged replies
 * and free department reassignment (both gated server-side by department
 * scope), plus admin assignment management. Status changes go through the
 * shared Right-to-Service track (ServiceStatusService), not this service.
 */
@Injectable({ providedIn: 'root' })
export class OfficialService {
  private readonly http = inject(HttpClient);
  private readonly api = environment.apiUrl;
  private readonly auth = inject(AuthService);
  private readonly acting = inject(ActingDepartmentService);

  /** The signed-in official's own assignment scope (cached). */
  readonly assignments = signal<OfficialAssignment[]>([]);

  /** Appends `department=<slug>` when an admin (no real assignment) is acting
   *  as a department via `/department-portal?department=<slug>` — the
   *  backend's `/official/*` admin-scoping fails closed without it. A real
   *  official is never affected: this only fires for the `admin` role. */
  private withActingDepartment(params: HttpParams): HttpParams {
    const slug = this.acting.slug();
    if (slug && this.auth.hasRole('admin')) {
      return params.set('department', slug);
    }
    return params;
  }

  myAssignments(): Observable<{ assignments: OfficialAssignment[] }> {
    const params = this.withActingDepartment(new HttpParams());
    return this.http
      .get<{ assignments: OfficialAssignment[] }>(`${this.api}/official/me`, { params })
      .pipe(tap((r) => this.assignments.set(r.assignments ?? [])));
  }

  queue(filter: IssueListFilter = {}): Observable<Issue[]> {
    const params = this.queueParams(filter);
    return this.http.get<Issue[]>(`${this.api}/official/queue`, { params });
  }

  summary(): Observable<IssueSummary> {
    const params = this.withActingDepartment(new HttpParams());
    return this.http.get<IssueSummary>(`${this.api}/official/summary`, { params });
  }

  /** Scoped analytics — trend, aging, category×severity, district benchmark
   *  and citizen satisfaction — for the reusable `<app-portal-insights>` view. */
  insights(): Observable<OfficialInsights> {
    const params = this.withActingDepartment(new HttpParams());
    return this.http.get<OfficialInsights>(`${this.api}/official/insights`, { params });
  }

  // ── GIS "Map" tab (`<app-portal-geo>`) ───────────────────────────────────────

  /** Geotagged points for the official's scope, for the shared issues map. */
  points(f: { status?: string; category?: string; districtId?: number } = {}): Observable<IssuePoint[]> {
    let params = new HttpParams();
    if (f.status) params = params.set('status', f.status);
    if (f.category) params = params.set('category', f.category);
    if (f.districtId) params = params.set('districtId', f.districtId);
    params = this.withActingDepartment(params);
    return this.http.get<IssuePoint[]>(`${this.api}/official/points`, { params });
  }

  /** Grid-aggregated issue-density hotspots (scoped), for the hotspot layer. */
  hotspots(cellKm = 1): Observable<{ cells: HotspotCell[] }> {
    let params = new HttpParams().set('cellKm', cellKm);
    params = this.withActingDepartment(params);
    return this.http.get<{ cells: HotspotCell[] }>(`${this.api}/official/insights/hotspots`, { params });
  }

  /** Per-district rollup (scoped), for the district choropleth. */
  geoStats(level: 'district' = 'district'): Observable<{ units: GeoUnit[] }> {
    let params = new HttpParams().set('level', level);
    params = this.withActingDepartment(params);
    return this.http.get<{ units: GeoUnit[] }>(`${this.api}/official/insights/geo`, { params });
  }

  /** Export the current queue filter as CSV and trigger a browser download.
   *  The bearer token is attached by the existing auth interceptor. */
  exportCsv(filter: IssueListFilter = {}): Observable<Blob> {
    const params = this.queueParams(filter).set('format', 'csv');
    return this.http.get(`${this.api}/official/queue`, { params, responseType: 'blob' });
  }

  private queueParams(filter: IssueListFilter): HttpParams {
    let params = new HttpParams();
    if (filter.status) params = params.set('status', filter.status);
    if (filter.category) params = params.set('category', filter.category);
    if (filter.districtId) params = params.set('districtId', filter.districtId);
    if (filter.sort) params = params.set('sort', filter.sort);
    if (filter.limit) params = params.set('limit', filter.limit);
    if (filter.offset) params = params.set('offset', filter.offset);
    return this.withActingDepartment(params);
  }

  /** Post a badged government reply to an issue in the official's scope. */
  reply(issueId: number, body: string, photoUrl?: string): Observable<IssueUpdate> {
    return this.http.post<IssueUpdate>(`${this.api}/issues/${issueId}/official-reply`, { body, photoUrl });
  }

  /** Apply a Right-to-Service status change to many issues in the official's
   *  scope at once (triage queue's bulk-action bar). Returns which ids updated
   *  and which were skipped (out of scope / already terminal) with a reason. */
  bulkStatus(ids: number[], status: string, note: string): Observable<{ updated: number[]; skipped: { id: number; reason: string }[] }> {
    return this.http.post<{ updated: number[]; skipped: { id: number; reason: string }[] }>(
      `${this.api}/official/issues/bulk-status`,
      { ids, status, note }
    );
  }

  /** Up to 5 nearby, same-category open issues in the official's scope — powers
   *  the portal issue-detail "possible duplicates" panel. */
  nearby(issueId: number): Observable<Issue[]> {
    return this.http.get<Issue[]>(`${this.api}/official/issues/${issueId}/nearby`);
  }

  // ── Admin assignment management ────────────────────────────────────────────
  listAll(): Observable<OfficialAssignment[]> {
    return this.http.get<OfficialAssignment[]>(`${this.api}/admin/officials`);
  }

  listForUser(userId: string): Observable<OfficialAssignment[]> {
    return this.http.get<OfficialAssignment[]>(`${this.api}/admin/officials/${userId}`);
  }

  promote(req: PromoteOfficialRequest): Observable<OfficialAssignment> {
    return this.http.post<OfficialAssignment>(`${this.api}/admin/officials`, req);
  }

  revoke(assignmentId: number): Observable<{ revoked: boolean; id: number }> {
    return this.http.delete<{ revoked: boolean; id: number }>(`${this.api}/admin/officials/${assignmentId}`);
  }

  // ── Delegated provisioning (a department state-lead manages their own district staff) ──
  /** Active assignments across the departments the caller leads at state level. */
  listDepartmentOfficers(): Observable<{ assignments: OfficialAssignment[] }> {
    return this.http.get<{ assignments: OfficialAssignment[] }>(`${this.api}/department/officers`);
  }

  /** Create a district-scoped 'staff' official for a department the caller leads. */
  provisionDistrictOfficer(req: {
    email?: string;
    userId?: string;
    departmentSlug: string;
    districtId: number;
    displayLabel?: string;
  }): Observable<OfficialAssignment> {
    return this.http.post<OfficialAssignment>(`${this.api}/department/officers`, req);
  }

  revokeDistrictOfficer(id: number): Observable<{ revoked: boolean; id: number }> {
    return this.http.delete<{ revoked: boolean; id: number }>(`${this.api}/department/officers/${id}`);
  }
}
