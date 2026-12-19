import { HttpClient, HttpParams } from '@angular/common/http';
import { Injectable, inject } from '@angular/core';
import { Observable } from 'rxjs';
import { environment } from '../../../environments/environment';
import { CadrePost } from '../departments/department.models';

/**
 * X3 eligibility / service-rules registry (docs/nrd-hrm-departmental-portals.md
 * §3.2 item 2) — public, read-only reads of GET /cadre-posts. Powers the
 * per-department "key-post eligibility" cards (department-detail.component.ts,
 * the public /workforce page) and the HRM portal's Eligibility tab.
 */
@Injectable({ providedIn: 'root' })
export class CadrePostService {
  private readonly http = inject(HttpClient);
  private readonly base = `${environment.apiUrl}/cadre-posts`;

  /** All cadre posts, optionally filtered by owning department and/or cadre type. */
  list(department?: string, cadreType?: string): Observable<CadrePost[]> {
    let params = new HttpParams();
    if (department) params = params.set('department', department);
    if (cadreType) params = params.set('cadreType', cadreType);
    return this.http.get<CadrePost[]>(this.base, { params });
  }

  /** One post's eligibility card by id. */
  get(id: number): Observable<CadrePost> {
    return this.http.get<CadrePost>(`${this.base}/${id}`);
  }
}
