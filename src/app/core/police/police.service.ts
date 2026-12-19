import { HttpClient, HttpParams } from '@angular/common/http';
import { Injectable, inject } from '@angular/core';
import { Observable, map, shareReplay } from 'rxjs';
import { environment } from '../../../environments/environment';
import { Issue, IssueListFilter, IssueSummary } from '../issues/issue.models';
import {
  AssignPoliceOfficerRequest,
  PoliceActionRequest,
  PoliceAssignment,
  PoliceInsights,
  PoliceResponsiveness,
  PoliceStation,
  PoliceStationDetail,
  PoliceStationPoint,
  PoliceStationRecord,
  PoliceStructure,
  PoliceStructureNode,
  PoliceSyncResult,
  PoliceUnit,
  PoliceWing,
  ProvisionPoliceOfficerRequest,
  StationSyncResult,
} from './police.models';

@Injectable({ providedIn: 'root' })
export class PoliceService {
  private readonly http = inject(HttpClient);
  private readonly base = `${environment.apiUrl}/police`;

  /** All police units (district / city / special) with officers nested. */
  list(): Observable<PoliceUnit[]> {
    return this.http.get<PoliceUnit[]>(this.base);
  }

  /** One police office (unit) with officers, district and station count. */
  unit(id: number): Observable<PoliceUnit> {
    return this.http.get<PoliceUnit>(`${this.base}/units/${id}`);
  }

  private structure$: Observable<PoliceStructure> | null = null;
  private readonly nodes = new Map<string, Observable<PoliceStructureNode>>();

  /**
   * The official organisational structure (Police Policy Note, Home Department)
   * with live counts — fetched once per session and shared.
   */
  structure(): Observable<PoliceStructure> {
    this.structure$ ??= this.http.get<PoliceStructure>(`${this.base}/structure`).pipe(shareReplay({ bufferSize: 1, refCount: false }));
    return this.structure$;
  }

  /** One structure node with its chain of command, children, posts and offices (cached). */
  structureNode(slug: string): Observable<PoliceStructureNode> {
    let o = this.nodes.get(slug);
    if (!o) {
      o = this.http.get<PoliceStructureNode>(`${this.base}/structure/${encodeURIComponent(slug)}`).pipe(shareReplay({ bufferSize: 1, refCount: false }));
      this.nodes.set(slug, o);
    }
    return o;
  }

  /** Curated specialised wings + separate directorates (DVAC, Singappenn Padai…). */
  wings(): Observable<PoliceWing[]> {
    return this.http.get<PoliceWing[]>(`${this.base}/wings`);
  }

  /** Admin: full police sync (units+officers → stations → reconcile officers↔stations). */
  syncAll(): Observable<Record<string, unknown>> {
    return this.http.post<Record<string, unknown>>(`${this.base}/sync-all`, {});
  }

  /** Police units (district + city) for a revenue district, command officers nested. */
  byDistrict(districtId: number): Observable<PoliceUnit[]> {
    return this.http.get<PoliceUnit[]>(`${environment.apiUrl}/jurisdiction/districts/${districtId}/police`);
  }

  /** Police stations in a revenue district, with taluk + in-charge officer (derived). */
  stationsByDistrict(districtId: number): Observable<PoliceStation[]> {
    return this.http.get<PoliceStation[]>(`${environment.apiUrl}/jurisdiction/districts/${districtId}/police-stations`);
  }

  /** First-class police stations: list/search, optionally filtered by district or type. */
  stations(opts: { districtId?: number; orgUnit?: string; type?: string; q?: string; limit?: number } = {}): Observable<PoliceStationRecord[]> {
    let params = new HttpParams();
    if (opts.districtId) params = params.set('districtId', opts.districtId);
    if (opts.orgUnit) params = params.set('orgUnit', opts.orgUnit);
    if (opts.type) params = params.set('type', opts.type);
    if (opts.q) params = params.set('q', opts.q);
    if (opts.limit) params = params.set('limit', opts.limit);
    return this.http.get<PoliceStationRecord[]>(`${this.base}/stations`, { params });
  }

  /** Police stations nearest to a point (each result carries distanceKm). */
  nearestStations(lat: number, lng: number, opts: { type?: string; limit?: number } = {}): Observable<PoliceStationRecord[]> {
    let params = new HttpParams().set('lat', lat).set('lng', lng);
    if (opts.type) params = params.set('type', opts.type);
    if (opts.limit) params = params.set('limit', opts.limit);
    return this.http.get<PoliceStationRecord[]>(`${this.base}/stations`, { params });
  }

  /** One police station with parent-unit command officers as escalation contacts. */
  station(id: number): Observable<PoliceStationDetail> {
    return this.http.get<PoliceStationDetail>(`${this.base}/stations/${id}`);
  }

  /** Every police station that has coordinates, for map markers (mirrors `HospitalService.points`). */
  stationsPoints(): Observable<PoliceStationPoint[]> {
    return this.http.get<PoliceStationPoint[]>(`${this.base}/stations/points`);
  }

  /** Admin: refresh the station directory from OpenStreetMap + re-resolve jurisdiction. */
  syncStations(): Observable<StationSyncResult> {
    return this.http.post<StationSyncResult>(`${this.base}/stations/sync`, {});
  }

  /** Admin: pull the live directory from police.tn.gov.in. */
  sync(): Observable<PoliceSyncResult> {
    return this.http.post<PoliceSyncResult>(`${this.base}/sync`, {});
  }

  /** Admin: fold IPS police officers into the AIS roster. */
  reconcile(): Observable<{ scanned: number; officersAdded: number; linked: number }> {
    return this.http.post<{ scanned: number; officersAdded: number; linked: number }>(`${this.base}/reconcile`, {});
  }

  // ── Police officer role assignment (admin) ─────────────────────────────────

  /**
   * Admin: list all police-role assignments. The API wraps the list
   * (`{ assignments: [...] }`, like `/police/me` and `/police/officers`); it
   * was typed as a bare array, so the admin list never rendered.
   */
  listOfficerAssignments(): Observable<PoliceAssignment[]> {
    return this.http
      .get<{ assignments: PoliceAssignment[] | null }>(`${environment.apiUrl}/admin/police-officers`)
      .pipe(map((r) => r?.assignments ?? []));
  }

  /** Admin: enrol a user as a police officer scoped to station/unit/wing/state. */
  assignOfficer(req: AssignPoliceOfficerRequest): Observable<PoliceAssignment> {
    return this.http.post<PoliceAssignment>(`${environment.apiUrl}/admin/police-officers`, req);
  }

  /** Admin: revoke a police officer assignment. */
  revokeOfficer(id: number): Observable<{ id: number; revoked: boolean }> {
    return this.http.delete<{ id: number; revoked: boolean }>(`${environment.apiUrl}/admin/police-officers/${id}`);
  }

  /** Police role: return the signed-in officer's own assignments. */
  policeAssignments(): Observable<{ assignments: PoliceAssignment[] }> {
    return this.http.get<{ assignments: PoliceAssignment[] }>(`${this.base}/me`);
  }

  // ── Police portal provisioning (state-admin gated) ────────────────────────

  /** State-admin: enrol a user by email, scoped to station/unit/wing. */
  provisionOfficer(req: ProvisionPoliceOfficerRequest): Observable<PoliceAssignment> {
    return this.http.post<PoliceAssignment>(`${this.base}/officers`, req);
  }

  /** State-admin: list all active portal officer assignments. */
  listPortalOfficers(): Observable<{ assignments: PoliceAssignment[] }> {
    return this.http.get<{ assignments: PoliceAssignment[] }>(`${this.base}/officers`);
  }

  /** State-admin: revoke a portal officer assignment by id. */
  revokePortalOfficer(id: number): Observable<{ revoked: boolean }> {
    return this.http.delete<{ revoked: boolean }>(`${this.base}/officers/${id}`);
  }

  // ── Police desk (officer workspace) ──────────────────────────────────────

  /** Police role: issues routed to the officer's scope (station/unit/wing/state). */
  queue(filter: IssueListFilter = {}): Observable<Issue[]> {
    let params = new HttpParams();
    if (filter.status) params = params.set('status', filter.status);
    if (filter.category) params = params.set('category', filter.category);
    if (filter.severity) params = params.set('severity', filter.severity);
    if (filter.q) params = params.set('q', filter.q);
    if (filter.sort) params = params.set('sort', filter.sort);
    if (filter.limit) params = params.set('limit', filter.limit);
    if (filter.offset) params = params.set('offset', filter.offset);
    return this.http.get<Issue[]>(`${this.base}/queue`, { params });
  }

  /** Police role: count summary for the officer's scope. */
  summary(): Observable<IssueSummary> {
    return this.http.get<IssueSummary>(`${this.base}/summary`);
  }

  /** Police role: post an official status action on a routed issue.
   *  Returns the updated IssueDetail on success.
   *  The server returns 403 if the issue is outside the officer's assignment scope. */
  policeAction(issueId: number, req: PoliceActionRequest): Observable<import('../issues/issue.models').IssueDetail> {
    return this.http.post<import('../issues/issue.models').IssueDetail>(
      `${environment.apiUrl}/issues/${issueId}/police-action`,
      req
    );
  }

  // ── Insights ──────────────────────────────────────────────────────────────

  /** Police role: aggregate insights for the officer's scope.
   *  Women-safety filtered server-side; all counts scoped to the assignment. */
  insights(): Observable<PoliceInsights> {
    return this.http.get<PoliceInsights>(`${this.base}/insights`);
  }

  /** crime_insights / admin role: state-wide + per-district responsiveness scorecard. */
  policeResponsiveness(): Observable<PoliceResponsiveness> {
    return this.http.get<PoliceResponsiveness>(`${environment.apiUrl}/insights/police-responsiveness`);
  }
}
