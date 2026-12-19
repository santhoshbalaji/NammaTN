import { HttpClient, HttpParams } from '@angular/common/http';
import { Injectable, inject } from '@angular/core';
import { Observable } from 'rxjs';
import { environment } from '../../../environments/environment';
import { Hospital, HospitalDetail, HospitalDistrictOfficer, HospitalManager, HospitalPoint, HospitalStats, HospitalUpdateInput, HospitalWriteInput } from './hospital.models';

@Injectable({ providedIn: 'root' })
export class HospitalService {
  private readonly http = inject(HttpClient);
  private readonly base = `${environment.apiUrl}/hospitals`;

  /** All hospitals, optionally filtered by district, type, and/or search query. */
  list(opts?: { districtId?: number; type?: string; q?: string }): Observable<Hospital[]> {
    let params = new HttpParams();
    if (opts?.districtId) params = params.set('district', opts.districtId);
    if (opts?.type) params = params.set('type', opts.type);
    if (opts?.q) params = params.set('q', opts.q);
    return this.http.get<Hospital[]>(this.base, { params });
  }

  /** Single hospital with full facilities and staff. */
  get(id: number): Observable<HospitalDetail> {
    return this.http.get<HospitalDetail>(`${this.base}/${id}`);
  }

  /** Aggregate statistics for the hospitals directory. */
  stats(): Observable<HospitalStats> {
    return this.http.get<HospitalStats>(`${this.base}/stats`);
  }

  /** Every hospital that has coordinates, for map markers (mirrors `OfficeService.points`). */
  points(): Observable<HospitalPoint[]> {
    return this.http.get<HospitalPoint[]>(`${this.base}/points`);
  }

  /** Update a hospital's operational fields (hospital_manager or admin). */
  update(id: number, input: HospitalUpdateInput): Observable<HospitalDetail> {
    return this.http.put<HospitalDetail>(`${this.base}/${id}`, input);
  }

  /** Hospitals the signed-in user stewards. */
  myHospitals(): Observable<{ hospitals: Hospital[] }> {
    return this.http.get<{ hospitals: Hospital[] }>(`${environment.apiUrl}/hospital-admin/me`);
  }

  /** List managers assigned to a hospital (admin only). */
  listManagers(id: number): Observable<HospitalManager[]> {
    return this.http.get<HospitalManager[]>(`${environment.apiUrl}/admin/hospitals/${id}/managers`);
  }

  /** Assign (or create-and-assign) a hospital manager. Admin / ministry / district officer. */
  assignManager(id: number, body: { email: string; displayLabel?: string; displayName?: string; password?: string }): Observable<HospitalManager> {
    return this.http.post<HospitalManager>(`${environment.apiUrl}/admin/hospitals/${id}/managers`, body);
  }

  /** Revoke a manager assignment. */
  revokeManager(assignmentId: number): Observable<unknown> {
    return this.http.delete(`${environment.apiUrl}/admin/hospital-managers/${assignmentId}`);
  }

  // ---- District health officers (health_dept / admin manage these) ----

  listDistrictOfficers(districtId: number): Observable<HospitalDistrictOfficer[]> {
    return this.http.get<HospitalDistrictOfficer[]>(`${environment.apiUrl}/admin/health-districts/${districtId}/officers`);
  }
  assignDistrictOfficer(districtId: number, body: { email: string; displayLabel?: string; displayName?: string; password?: string }): Observable<HospitalDistrictOfficer> {
    return this.http.post<HospitalDistrictOfficer>(`${environment.apiUrl}/admin/health-districts/${districtId}/officers`, body);
  }
  revokeDistrictOfficer(assignmentId: number): Observable<unknown> {
    return this.http.delete(`${environment.apiUrl}/admin/health-district-officers/${assignmentId}`);
  }

  // ---- Health-department master-list CRUD (role health_dept / admin) ----

  /** Create a hospital record. */
  createHospital(input: HospitalWriteInput): Observable<HospitalDetail> {
    return this.http.post<HospitalDetail>(`${environment.apiUrl}/health/hospitals`, input);
  }

  /** Full update of a hospital record (identity + operational fields). */
  updateHospitalFull(id: number, input: HospitalWriteInput): Observable<HospitalDetail> {
    return this.http.put<HospitalDetail>(`${environment.apiUrl}/health/hospitals/${id}`, input);
  }

  /** Delete a hospital from the master list. */
  deleteHospital(id: number): Observable<unknown> {
    return this.http.delete(`${environment.apiUrl}/health/hospitals/${id}`);
  }

}
