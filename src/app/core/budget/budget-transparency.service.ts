import type { AuditedAccounts, BudgetSourceIndex, CentralFunds, StateFinances, WorksBooksPage } from '../api/generated/models';
import { HttpClient, HttpParams } from '@angular/common/http';
import { Injectable, inject } from '@angular/core';
import { Observable } from 'rxjs';
import { environment } from '../../../environments/environment';
import {
  BudgetAnnouncement,
  BudgetDeliveryUpdate,
  BudgetDemand,
  BudgetDemandDetail,
  BudgetDistrictSummary,
  BudgetSource,
  BudgetTransparency,
  BudgetWork,
  MonthlyActualsResponse,
} from './budget-transparency.models';

@Injectable({ providedIn: 'root' })
export class BudgetTransparencyService {
  private readonly http = inject(HttpClient);
  private readonly base = `${environment.apiUrl}/budget`;

  transparency(year = '2026-27'): Observable<BudgetTransparency> {
    return this.http.get<BudgetTransparency>(`${this.base}/transparency`, { params: { year } });
  }

  sources(year = '2026-27', version?: string): Observable<BudgetSource[]> {
    let params = new HttpParams().set('year', year);
    if (version) params = params.set('version', version);
    return this.http.get<BudgetSource[]>(`${this.base}/sources`, { params });
  }

  demands(year = '2026-27', version = 'RBE', department?: string): Observable<BudgetDemand[]> {
    let params = new HttpParams().set('year', year).set('version', version);
    if (department) params = params.set('department', department);
    return this.http.get<BudgetDemand[]>(`${this.base}/demands`, { params });
  }

  demand(demandNo: number, year = '2026-27'): Observable<BudgetDemandDetail> {
    return this.http.get<BudgetDemandDetail>(`${this.base}/demands/${demandNo}`, { params: { year } });
  }

  /** CAG Monthly Key Indicators — official in-year receipts and spending (state level). */
  /**
   * CAG's audited Appropriation Accounts: every grant, or one department's
   * (latest edition when year is omitted), with the same grants' totals in
   * every edition on file.
   */
  appropriationAccounts(year?: string, department?: string): Observable<AuditedAccounts> {
    let params = new HttpParams();
    if (year) params = params.set('year', year);
    if (department) params = params.set('department', department);
    return this.http.get<AuditedAccounts>(`${this.base}/appropriation-accounts`, { params });
  }

  /** What the Union gave the State in the last audited year (CAG Finance Accounts). */
  centralFunds(): Observable<CentralFunds> {
    return this.http.get<CentralFunds>(`${this.base}/central-funds`);
  }

  /** Tamil Nadu's deficits and debt next to every other state (RBI, State Finances: A Study of Budgets). */
  stateComparison(): Observable<StateFinances> {
    return this.http.get<StateFinances>(`${this.base}/state-comparison`);
  }

  /** Every official document behind the budget pages and the CSV downloads, statewide or for one department. */
  sourceIndex(department?: string): Observable<BudgetSourceIndex> {
    const params = department ? new HttpParams().set('department', department) : undefined;
    return this.http.get<BudgetSourceIndex>(`${this.base}/source-index`, { params });
  }

  monthlyActuals(year = '2026-27'): Observable<MonthlyActualsResponse> {
    return this.http.get<MonthlyActualsResponse>(`${this.base}/monthly-actuals`, { params: { year } });
  }

  announcements(year = '2026-27', department?: string, status?: string, district?: string, scope?: string): Observable<BudgetAnnouncement[]> {
    let params = new HttpParams().set('year', year);
    if (department) params = params.set('department', department);
    if (status) params = params.set('status', status);
    if (district) params = params.set('district', district);
    if (scope) params = params.set('scope', scope);
    return this.http.get<BudgetAnnouncement[]>(`${this.base}/announcements`, { params });
  }

  works(year = '2026-27', publication?: string, district?: string): Observable<BudgetWork[]> {
    let params = new HttpParams().set('year', year);
    if (publication) params = params.set('publication', publication);
    if (district) params = params.set('district', district);
    return this.http.get<BudgetWork[]>(`${this.base}/works`, { params });
  }

  /** Lines of the 2026-27 works books (Publications 58, 59, 67), server-paged. */
  worksBooks(q: { publication?: string; district?: string; q?: string; sort?: string; offset?: number; limit?: number }): Observable<WorksBooksPage> {
    let params = new HttpParams();
    for (const [k, v] of Object.entries(q)) if (v !== undefined && v !== '' && v !== null) params = params.set(k, String(v));
    return this.http.get<WorksBooksPage>(`${this.base}/works-books`, { params });
  }

  delivery(year = '2026-27', department?: string): Observable<BudgetDeliveryUpdate[]> {
    let params = new HttpParams().set('year', year);
    if (department) params = params.set('department', department);
    return this.http.get<BudgetDeliveryUpdate[]>(`${this.base}/delivery`, { params });
  }

  districts(year = '2026-27'): Observable<BudgetDistrictSummary[]> {
    return this.http.get<BudgetDistrictSummary[]>(`${this.base}/districts`, { params: { year } });
  }

  district(slug: string, year = '2026-27'): Observable<BudgetDistrictSummary> {
    return this.http.get<BudgetDistrictSummary>(`${this.base}/districts/${encodeURIComponent(slug)}`, { params: { year } });
  }
}
