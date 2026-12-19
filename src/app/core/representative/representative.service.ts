import { HttpClient, HttpParams } from '@angular/common/http';
import { Injectable, inject, signal } from '@angular/core';
import { Observable, tap } from 'rxjs';
import { environment } from '../../../environments/environment';
import { Issue, IssueListFilter, IssueSummary, IssueUpdate } from '../issues/issue.models';
import { OfficialInsights } from '../official/official-insights.models';
import { HotspotCell, WardGeoFeature } from '../../shared/portal-geo/portal-geo.models';
import {
  AssignRepRequest,
  PCOption,
  RepAssignment,
  RepDepartmentRow,
  RepEngagement,
  RepSeat,
  RepWardRow,
} from './representative.models';

/** OfficialInsights scoped to the representative's seat, plus the seat identity
 *  and a routed-department snapshot (GET /rep/insights). */
export interface RepInsights extends OfficialInsights {
  seat: RepSeat;
  byDepartment: RepDepartmentRow[];
}

/**
 * Elected-representative (MLA/MP) workspace: a constituency-scoped queue + badged
 * replies, plus the admin assignment management. Comment-only — no status changes.
 */
@Injectable({ providedIn: 'root' })
export class RepresentativeService {
  private readonly http = inject(HttpClient);
  private readonly api = environment.apiUrl;

  readonly assignments = signal<RepAssignment[]>([]);

  myAssignments(): Observable<{ assignments: RepAssignment[] }> {
    return this.http
      .get<{ assignments: RepAssignment[] }>(`${this.api}/rep/me`)
      .pipe(tap((r) => this.assignments.set(r.assignments ?? [])));
  }

  queue(filter: IssueListFilter = {}): Observable<Issue[]> {
    let params = new HttpParams();
    if (filter.status) params = params.set('status', filter.status);
    if (filter.category) params = params.set('category', filter.category);
    if (filter.sort) params = params.set('sort', filter.sort);
    if (filter.verified) params = params.set('verified', '1');
    if (filter.unanswered) params = params.set('unanswered', '1');
    if (filter.wardId) params = params.set('wardId', filter.wardId);
    if (filter.limit) params = params.set('limit', filter.limit);
    if (filter.offset) params = params.set('offset', filter.offset);
    return this.http.get<Issue[]>(`${this.api}/rep/queue`, { params });
  }

  summary(): Observable<IssueSummary> {
    return this.http.get<IssueSummary>(`${this.api}/rep/summary`);
  }

  // ── MLA Command Centre (seat-scoped analytics) ─────────────────────────────
  insights(): Observable<RepInsights> {
    return this.http.get<RepInsights>(`${this.api}/rep/insights`);
  }

  insightsHotspots(cellKm = 1): Observable<{ cells: HotspotCell[]; seat: RepSeat }> {
    const params = new HttpParams().set('cellKm', cellKm);
    return this.http.get<{ cells: HotspotCell[]; seat: RepSeat }>(`${this.api}/rep/insights/hotspots`, { params });
  }

  insightsWards(): Observable<{ wards: RepWardRow[]; seat: RepSeat }> {
    return this.http.get<{ wards: RepWardRow[]; seat: RepSeat }>(`${this.api}/rep/insights/wards`);
  }

  /** ULB ward polygons + per-ward counts for the seat's choropleth map layer. */
  insightsWardsGeo(): Observable<{ wards: WardGeoFeature[]; seat: RepSeat }> {
    return this.http.get<{ wards: WardGeoFeature[]; seat: RepSeat }>(`${this.api}/rep/insights/wards/geo`);
  }

  engagement(): Observable<RepEngagement> {
    return this.http.get<RepEngagement>(`${this.api}/rep/engagement/summary`);
  }

  reply(issueId: number, body: string, photoUrl?: string): Observable<IssueUpdate> {
    return this.http.post<IssueUpdate>(`${this.api}/issues/${issueId}/representative-reply`, { body, photoUrl });
  }

  // ── Admin assignment management ────────────────────────────────────────────
  listAll(): Observable<RepAssignment[]> {
    return this.http.get<RepAssignment[]>(`${this.api}/admin/representatives`);
  }

  assign(req: AssignRepRequest): Observable<RepAssignment> {
    return this.http.post<RepAssignment>(`${this.api}/admin/representatives`, req);
  }

  revoke(assignmentId: number): Observable<{ revoked: boolean; id: number }> {
    return this.http.delete<{ revoked: boolean; id: number }>(`${this.api}/admin/representatives/${assignmentId}`);
  }

  /** All parliamentary constituencies (for the MP picker). */
  allPCs(): Observable<PCOption[]> {
    return this.http.get<PCOption[]>(`${this.api}/parliamentary-constituencies`);
  }
}
