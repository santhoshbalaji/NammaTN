import { HttpClient, HttpParams } from '@angular/common/http';
import { Injectable, inject } from '@angular/core';
import { Observable } from 'rxjs';
import { environment } from '../../../environments/environment';
import { Scheme } from './scheme.models';

export interface SchemeInput {
  name: string;
  departmentSlug: string;
  sector: string;
  allocation: number;
  status: 'on-going' | 'new';
  category: string;
  description: string;
  geographyScope?: string;
  districtSlugs?: string[];
  amountType?: 'annual_allocation' | 'estimated_cost' | 'total_cost';
  amountNote?: string;
  sourceUrl: string;
}

@Injectable({ providedIn: 'root' })
export class SchemeService {
  private readonly http = inject(HttpClient);
  private readonly base = `${environment.apiUrl}/schemes`;
  private readonly adminBase = `${environment.apiUrl}/admin/schemes`;

  /** All schemes for a fiscal year, optionally filtered by department. */
  list(year?: string, department?: string): Observable<Scheme[]> {
    let params = new HttpParams();
    if (year) params = params.set('year', year);
    if (department) params = params.set('department', department);
    return this.http.get<Scheme[]>(this.base, { params });
  }

  /** One scheme by slug. */
  get(slug: string, year?: string): Observable<Scheme> {
    let params = new HttpParams();
    if (year) params = params.set('year', year);
    return this.http.get<Scheme>(`${this.base}/${slug}`, { params });
  }

  /** Distinct fiscal years that have scheme data, newest first. */
  years(): Observable<string[]> {
    return this.http.get<string[]>(`${environment.apiUrl}/budget/years`);
  }

  // ---- Finance-authorized writes -------------------------------------------

  /** Create a new scheme for the given fiscal year. */
  create(input: SchemeInput, year?: string): Observable<Scheme> {
    let params = new HttpParams();
    if (year) params = params.set('year', year);
    return this.http.post<Scheme>(this.adminBase, input, { params });
  }

  /** Update an existing scheme by slug + fiscal year. */
  update(slug: string, input: SchemeInput, year?: string): Observable<Scheme> {
    let params = new HttpParams();
    if (year) params = params.set('year', year);
    return this.http.put<Scheme>(`${this.adminBase}/${slug}`, input, { params });
  }

  /** Delete a scheme by slug + fiscal year. */
  remove(slug: string, year?: string): Observable<{ deleted: boolean }> {
    let params = new HttpParams();
    if (year) params = params.set('year', year);
    return this.http.delete<{ deleted: boolean }>(`${this.adminBase}/${slug}`, { params });
  }
}
