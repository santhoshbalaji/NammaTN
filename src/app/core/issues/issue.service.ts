import { HttpClient, HttpParams } from '@angular/common/http';
import { Injectable, inject } from '@angular/core';
import { Observable } from 'rxjs';
import { environment } from '../../../environments/environment';
import {
  AdminCategoryRequest,
  CreateIssueRequest,
  DistrictIssueCount,
  Issue,
  IssueCategory,
  IssueDetail,
  IssueListFilter,
  IssuePoint,
  IssueSummary,
  IssueUpdate,
  LeaderboardRow,
  LeaderboardScope,
  LeaderboardSort,
  MarkFixedRequest,
  VoteGate,
  VoteValue
} from './issue.models';

@Injectable({ providedIn: 'root' })
export class IssueService {
  private readonly http = inject(HttpClient);
  private readonly base = `${environment.apiUrl}/issues`;
  private readonly adminBase = `${environment.apiUrl}/admin/issues`;

  /** Issue taxonomy with category -> responsible department mapping. */
  categories(): Observable<IssueCategory[]> {
    return this.http.get<IssueCategory[]>(`${this.base}/categories`);
  }

  /** Issue counts by status + category. Scope to one district and/or one assembly
   *  constituency (the constituency portal passes acId). */
  summary(districtId?: number, acId?: number): Observable<IssueSummary> {
    let params = new HttpParams();
    if (districtId) params = params.set('districtId', districtId);
    if (acId) params = params.set('acId', acId.toString());
    return this.http.get<IssueSummary>(`${this.base}/summary`, { params });
  }

  /** Per-district public-report tally for a category (e.g. 'mining-quarrying') —
   *  the aggregate behind district-level transparency views. */
  districtCounts(category: string): Observable<DistrictIssueCount[]> {
    return this.http.get<DistrictIssueCount[]>(`${this.base}/district-counts`, {
      params: new HttpParams().set('category', category),
    });
  }

  /** All public, locatable issues for the map (optionally filtered, never paginated). */
  points(filter: IssueListFilter = {}): Observable<IssuePoint[]> {
    let params = new HttpParams();
    if (filter.status) params = params.set('status', filter.status);
    if (filter.category) params = params.set('category', filter.category);
    if (filter.department) params = params.set('department', filter.department);
    if (filter.q) params = params.set('q', filter.q);
    if (filter.severity) params = params.set('severity', filter.severity);
    if (filter.districtId) params = params.set('districtId', filter.districtId);
    if (filter.acId) params = params.set('acId', filter.acId.toString());
    if (filter.villageId) params = params.set('villageId', filter.villageId.toString());
    return this.http.get<IssuePoint[]>(`${this.base}/points`, { params });
  }

  /** Accountability leaderboard — issues ranked per constituency or district. */
  leaderboard(scope: LeaderboardScope = 'ac', sort: LeaderboardSort = 'total', minReports = 1): Observable<LeaderboardRow[]> {
    const params = new HttpParams().set('scope', scope).set('sort', sort).set('minReports', minReports);
    return this.http.get<LeaderboardRow[]>(`${this.base}/leaderboard`, { params });
  }

  list(filter: IssueListFilter = {}): Observable<Issue[]> {
    let params = new HttpParams();
    if (filter.status) params = params.set('status', filter.status);
    if (filter.category) params = params.set('category', filter.category);
    if (filter.department) params = params.set('department', filter.department);
    if (filter.q) params = params.set('q', filter.q);
    if (filter.severity) params = params.set('severity', filter.severity);
    if (filter.districtId) params = params.set('districtId', filter.districtId);
    if (filter.villageId) params = params.set('villageId', filter.villageId.toString());
    if (filter.acId) params = params.set('acId', filter.acId.toString());
    if (filter.hospitalId) params = params.set('hospitalId', filter.hospitalId.toString());
    if (filter.policeStationId) params = params.set('policeStationId', filter.policeStationId.toString());
    if (filter.waterAssetId) params = params.set('waterAssetId', filter.waterAssetId.toString());
    if (filter.mine) params = params.set('mine', 'true');
    if (filter.sort) params = params.set('sort', filter.sort);
    if (filter.limit) params = params.set('limit', filter.limit);
    if (filter.offset) params = params.set('offset', filter.offset);
    return this.http.get<Issue[]>(this.base, { params });
  }

  /** Open issues near a candidate report — duplicate detection at report time. */
  similar(params: { category?: string; districtId?: number; lat?: number; lng?: number; radius?: number }): Observable<Issue[]> {
    let p = new HttpParams();
    if (params.category) p = p.set('category', params.category);
    if (params.districtId) p = p.set('districtId', params.districtId);
    if (params.lat != null) p = p.set('lat', params.lat);
    if (params.lng != null) p = p.set('lng', params.lng);
    if (params.radius) p = p.set('radius', params.radius);
    return this.http.get<Issue[]>(`${this.base}/similar`, { params: p });
  }

  /** Issues the signed-in citizen follows/watches. */
  following(): Observable<Issue[]> {
    return this.http.get<Issue[]>(`${this.base}/following`);
  }

  /** Follow/watch an issue — returns the refreshed detail. */
  follow(id: number): Observable<IssueDetail> {
    return this.http.post<IssueDetail>(`${this.base}/${id}/follow`, {});
  }

  /** Stop watching an issue. */
  unfollow(id: number): Observable<IssueDetail> {
    return this.http.delete<IssueDetail>(`${this.base}/${id}/follow`);
  }


  get(id: number): Observable<IssueDetail> {
    return this.http.get<IssueDetail>(`${this.base}/${id}`);
  }

  /** Report a new issue (requires an authenticated citizen). */
  create(payload: CreateIssueRequest): Observable<IssueDetail> {
    return this.http.post<IssueDetail>(this.base, payload);
  }

  /** Report a new issue anonymously (no auth required; rate-limited 5/hour by IP). */
  createAnonymous(payload: CreateIssueRequest): Observable<IssueDetail> {
    return this.http.post<IssueDetail>(`${this.base}/anonymous`, payload);
  }

  /** Confirm or dispute a gate (report = "is it real?", fix = "is the fix genuine?"). */
  vote(id: number, gate: VoteGate, value: VoteValue): Observable<IssueDetail> {
    return this.http.post<IssueDetail>(`${this.base}/${id}/vote`, { gate, value });
  }

  /** Withdraw the current user's vote on a gate. */
  retractVote(id: number, gate: VoteGate): Observable<IssueDetail> {
    const params = new HttpParams().set('gate', gate);
    return this.http.delete<IssueDetail>(`${this.base}/${id}/vote`, { params });
  }

  /** Reporter declares their own issue fixed, opening the fix gate for verification. */
  markFixed(id: number, payload: MarkFixedRequest = {}): Observable<IssueDetail> {
    return this.http.post<IssueDetail>(`${this.base}/${id}/mark-fixed`, payload);
  }

  /** Reporter hides their issue from public view, or re-publishes it. */
  setVisibility(id: number, isPublic: boolean): Observable<IssueDetail> {
    return this.http.post<IssueDetail>(`${this.base}/${id}/visibility`, { isPublic });
  }

  /** Admin: hide an issue and lock it (reporter cannot re-publish), or publish and unlock. */
  adminSetVisibility(id: number, isPublic: boolean): Observable<IssueDetail> {
    return this.http.put<IssueDetail>(`${this.adminBase}/${id}/visibility`, { isPublic });
  }

  /** Admin: take the report's photo out of public view (the report stays), or put it back. */
  adminSetPhotoHidden(id: number, hidden: boolean): Observable<IssueDetail> {
    return this.http.put<IssueDetail>(`${this.adminBase}/${id}/photo-hidden`, { hidden });
  }

  /** Admin: reply on the issue thread as NammaTN itself. */
  platformReply(id: number, body: string): Observable<IssueUpdate> {
    return this.http.post<IssueUpdate>(`${this.adminBase}/${id}/platform-reply`, { body });
  }

  /** Re-route an issue to a different department (reporter or admin). */
  reassign(id: number, departmentSlug: string): Observable<IssueDetail> {
    return this.http.post<IssueDetail>(`${this.base}/${id}/reassign`, { departmentSlug });
  }

  /** Permanently delete an issue. Admin only — enforced server-side. */
  delete(id: number): Observable<void> {
    return this.http.delete<void>(`${this.base}/${id}`);
  }

  // ── Admin category management ──────────────────────────────────────────────

  /** All categories including inactive ones. Admin only. */
  adminListCategories(): Observable<IssueCategory[]> {
    return this.http.get<IssueCategory[]>(`${environment.apiUrl}/admin/categories`);
  }

  /** Create a new category. Admin only. */
  adminCreateCategory(body: AdminCategoryRequest): Observable<IssueCategory> {
    return this.http.post<IssueCategory>(`${environment.apiUrl}/admin/categories`, body);
  }

  /** Update an existing category. Admin only. */
  adminUpdateCategory(id: number, body: AdminCategoryRequest): Observable<IssueCategory> {
    return this.http.put<IssueCategory>(`${environment.apiUrl}/admin/categories/${id}`, body);
  }

  /** Fetch the update thread for a given issue. */
  getUpdates(issueId: number): Observable<IssueUpdate[]> {
    return this.http.get<IssueUpdate[]>(`${this.base}/${issueId}/updates`);
  }

  /** Post a new update to an issue's thread. */
  addUpdate(issueId: number, body: string, photoUrl?: string, updateType = 'note'): Observable<IssueUpdate> {
    return this.http.post<IssueUpdate>(`${this.base}/${issueId}/updates`, { body, photoUrl, updateType });
  }
}
