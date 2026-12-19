import { HttpClient } from '@angular/common/http';
import { Injectable, inject } from '@angular/core';
import { Observable } from 'rxjs';
import { environment } from '../../../environments/environment';
import {
  EnergyKpis,
  EnergyOverview,
  EnergyPortalContext,
  EnergySourceHealthReport,
  EnergySourceRefreshResult,
  EnergyStats,
  GenerationStation,
  KpiRequest,
  ManageGenerationRequest,
  ManageSubstationRequest,
  SubstationDetail,
  SubstationLoad,
  SubstationPoint,
} from './energy-portal.models';

/**
 * Client for the Energy Department surfaces. Public reads (overview, generation,
 * substations, KPI history) power the citizen /energy page and the portal home;
 * the portal-scoped calls (me, KPI upsert, substation write) require an energy
 * assignment and are gated in the backend. Portal Issues/Insights/Map reuse the
 * generic scoped `OfficialService` — energy officials scope through it directly.
 */
@Injectable({ providedIn: 'root' })
export class EnergyPortalService {
  private readonly http = inject(HttpClient);
  private readonly base = environment.apiUrl;

  // ── Portal context ─────────────────────────────────────────────────────────

  /** The signed-in user's Energy-portal tier (ministry / circle / substation). */
  me(): Observable<EnergyPortalContext> {
    return this.http.get<EnergyPortalContext>(`${this.base}/energy-portal/me`);
  }

  /** Freshness of every official source behind /energy (energy officials / admins). */
  sources(): Observable<EnergySourceHealthReport> {
    return this.http.get<EnergySourceHealthReport>(`${this.base}/energy-portal/sources`);
  }

  /** Refresh one automatic source now (ministry tier); returns its updated health. */
  refreshSource(key: string): Observable<EnergySourceRefreshResult> {
    return this.http.post<EnergySourceRefreshResult>(`${this.base}/energy-portal/sources/${encodeURIComponent(key)}/refresh`, {});
  }

  // ── Public reads ───────────────────────────────────────────────────────────

  /** Public headline aggregate: latest grid KPIs, generation mix, counts. */
  overview(): Observable<EnergyOverview> {
    return this.http.get<EnergyOverview>(`${this.base}/energy/overview`);
  }

  /** Official statistics: CEA capacity (TN + peers), MNRE renewables, Grid-India daily supply, TNPDCL performance, source freshness. */
  stats(): Observable<EnergyStats> {
    return this.http.get<EnergyStats>(`${this.base}/energy/stats`);
  }

  /** Active generation stations (the state's power-source mix). */
  generation(): Observable<GenerationStation[]> {
    return this.http.get<GenerationStation[]>(`${this.base}/energy/generation`);
  }

  /** Recent statewide grid KPI snapshots, newest first. */
  kpiHistory(): Observable<EnergyKpis[]> {
    return this.http.get<EnergyKpis[]>(`${this.base}/energy/kpis/history`);
  }

  /** Lean substation map markers. Optional district/voltage narrowing. */
  substationPoints(opts: { districtId?: number; minVoltage?: number } = {}): Observable<SubstationPoint[]> {
    const params: Record<string, string> = {};
    if (opts.districtId) params['districtId'] = String(opts.districtId);
    if (opts.minVoltage) params['minVoltage'] = String(opts.minVoltage);
    return this.http.get<SubstationPoint[]>(`${this.base}/energy/substations/points`, { params });
  }

  /** One substation with its issue track record. */
  substation(id: number): Observable<SubstationDetail> {
    return this.http.get<SubstationDetail>(`${this.base}/energy/substations/${id}`);
  }

  /** Substations running closest to their rated capacity (headroom-risk board). */
  mostLoadedSubstations(limit = 8): Observable<SubstationLoad[]> {
    return this.http.get<SubstationLoad[]>(`${this.base}/energy/substations/most-loaded`, {
      params: { limit: String(limit) },
    });
  }

  // ── Admin ────────────────────────────────────────────────────────────────

  /** Admin: ingest the TNGIS substation layer into the registry. */
  syncSubstations(): Observable<{ layer?: string; substations: number; upserted: number; deactivated: number; note?: string }> {
    return this.http.post<{ layer?: string; substations: number; upserted: number; deactivated: number; note?: string }>(
      `${this.base}/tngis/sync/substations`, {});
  }

  // ── Portal writes ──────────────────────────────────────────────────────────

  /** Record a statewide grid KPI snapshot (ministry tier). */
  upsertKpis(body: KpiRequest): Observable<EnergyKpis> {
    return this.http.put<EnergyKpis>(`${this.base}/energy-portal/kpis`, body);
  }

  /** Add an officially-entered substation (energy officials / admins). */
  createSubstation(body: ManageSubstationRequest): Observable<SubstationDetail> {
    return this.http.post<SubstationDetail>(`${this.base}/energy-portal/substations`, body);
  }

  /** Correct a substation's fields (energy officials / admins). */
  updateSubstation(id: number, body: ManageSubstationRequest): Observable<SubstationDetail> {
    return this.http.put<SubstationDetail>(`${this.base}/energy-portal/substations/${id}`, body);
  }

  /** Add a generation station (ministry tier). */
  createGeneration(body: ManageGenerationRequest): Observable<GenerationStation> {
    return this.http.post<GenerationStation>(`${this.base}/energy-portal/generation`, body);
  }

  /** Edit a generation station (ministry tier). */
  updateGeneration(id: number, body: ManageGenerationRequest): Observable<GenerationStation> {
    return this.http.put<GenerationStation>(`${this.base}/energy-portal/generation/${id}`, body);
  }

  /** Soft-remove a generation station (ministry tier). */
  deleteGeneration(id: number): Observable<void> {
    return this.http.delete<void>(`${this.base}/energy-portal/generation/${id}`);
  }
}
