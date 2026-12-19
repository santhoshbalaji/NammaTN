import { HttpClient, HttpHeaders, HttpParams } from '@angular/common/http';
import { Injectable, inject } from '@angular/core';
import { Observable } from 'rxjs';
import { environment } from '../../../environments/environment';
import { Endpoints, apiPath } from '../api/generated/endpoints';
import {
  IndustriesOverview,
  IndustrialSite,
  IndustryCandidate,
  IndustryConstraint,
  IndustryStructure,
} from './industries.models';

@Injectable({ providedIn: 'root' })
export class IndustriesService {
  private readonly http = inject(HttpClient);
  private readonly base = environment.apiUrl;

  overview(): Observable<IndustriesOverview> {
    return this.http.get<IndustriesOverview>(`${this.base}${Endpoints.getIndustriesOverview.path}`);
  }

  /** IIP&C + MSME departments and their agencies (Policy Notes 2026-27). */
  structure(): Observable<IndustryStructure> {
    return this.http.get<IndustryStructure>(`${this.base}${Endpoints.getIndustriesStructure.path}`);
  }

  sites(districtLgd?: number): Observable<IndustrialSite[]> {
    let params = new HttpParams();
    if (districtLgd) params = params.set('districtLgd', districtLgd);
    return this.http.get<IndustrialSite[]>(`${this.base}${Endpoints.listIndustrialSites.path}`, { params });
  }

  constraints(): Observable<IndustryConstraint[]> {
    return this.http.get<IndustryConstraint[]>(`${this.base}${Endpoints.listIndustryConstraints.path}`);
  }

  candidates(status = 'pending'): Observable<IndustryCandidate[]> {
    return this.http.get<IndustryCandidate[]>(`${this.base}${Endpoints.listIndustryCandidates.path}`, {
      params: new HttpParams().set('status', status),
    });
  }

  importCandidateCsv(csv: string): Observable<{ received: number; written: number; reviewStatus: string }> {
    return this.http.post<{ received: number; written: number; reviewStatus: string }>(
      `${this.base}${Endpoints.createIndustryCandidates.path}`,
      csv,
      { headers: new HttpHeaders({ 'Content-Type': 'text/csv; charset=utf-8' }) },
    );
  }

  reviewCandidate(id: number, action: 'accept' | 'reject', note = ''): Observable<unknown> {
    return this.http.post(`${this.base}${apiPath('reviewIndustryCandidate', { id })}`, { action, note });
  }

  upsertEvent(input: Record<string, unknown>): Observable<{ id: number }> {
    return this.http.put<{ id: number }>(`${this.base}${Endpoints.upsertInvestmentEvent.path}`, input);
  }

  upsertSource(input: Record<string, unknown>): Observable<{ id: number; key: string }> {
    return this.http.put<{ id: number; key: string }>(`${this.base}${Endpoints.upsertIndustrySource.path}`, input);
  }

  addMilestone(mouId: number, input: Record<string, unknown>): Observable<unknown> {
    return this.http.post(`${this.base}${apiPath('addInvestmentMilestone', { id: mouId })}`, input);
  }

  addConstraint(input: Record<string, unknown>): Observable<unknown> {
    return this.http.post(`${this.base}${Endpoints.createIndustryConstraint.path}`, input);
  }

  syncUDYAM(): Observable<unknown> {
    return this.http.post(`${this.base}${Endpoints.syncIndustryUdyam.path}`, {});
  }

  syncSIPCOT(): Observable<unknown> {
    return this.http.post(`${this.base}${Endpoints.syncIndustrySipcot.path}`, {});
  }
}
