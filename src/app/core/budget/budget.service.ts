import { HttpClient, HttpParams } from '@angular/common/http';
import { Injectable, inject } from '@angular/core';
import { Observable } from 'rxjs';
import { environment } from '../../../environments/environment';
import type { FiscalYearStatus } from '../api/generated/models';
import {
  BudgetOverview,
  DepartmentBudget,
  DepartmentActualsInput,
  StateBudget,
  StateBudgetInput,
  AllocationInput,
  DepartmentRowSaveInput,
  DepartmentAccountability,
  CommitmentBudget,
  BudgetAnalysis,
  TrendPoint,
} from './budget.models';

export interface TrendInput {
  stage: string;
  gsdp: number;
  outstandingDebt: number;
  fiscalDeficit: number;
  revenueDeficit: number;
}

export interface CloneFYResult {
  newYear: string;
  stateCreated: boolean;
  departmentsCopied: number;
  schemesCopied: number;
}

export interface ActivityEntry {
  entity: string;
  label: string;
  fiscalYear: string;
  updatedByName: string;
  updatedAt: string;
}

@Injectable({ providedIn: 'root' })
export class BudgetService {
  private readonly http = inject(HttpClient);
  private readonly base = `${environment.apiUrl}/budget`;

  /** Consolidated public budget for a year (latest when omitted). */
  /** The consolidated budget. `staff` = full figures for the Finance Portal (Finance/admin only; others get the public view). */
  overview(year?: string, staff = false): Observable<BudgetOverview> {
    let params = new HttpParams();
    if (year) params = params.set('year', year);
    if (staff) params = params.set('view', 'staff');
    return this.http.get<BudgetOverview>(this.base, { params });
  }

  /** One department's budget line. */
  department(slug: string, year?: string): Observable<DepartmentBudget> {
    let params = new HttpParams();
    if (year) params = params.set('year', year);
    return this.http.get<DepartmentBudget>(`${this.base}/departments/${slug}`, { params });
  }

  /** Record a department's live actuals (department official or admin). */
  updateActuals(slug: string, input: DepartmentActualsInput, year?: string): Observable<DepartmentBudget> {
    let params = new HttpParams();
    if (year) params = params.set('year', year);
    return this.http.put<DepartmentBudget>(`${this.base}/departments/${slug}/actuals`, input, { params });
  }

  /** Set the consolidated state figures for a year (admin/Finance). */
  updateState(input: StateBudgetInput): Observable<StateBudget> {
    return this.http.put<StateBudget>(`${environment.apiUrl}/admin/budget/state`, input);
  }

  /** Set a department's allocation / demand for grants (admin). */
  updateAllocation(slug: string, input: AllocationInput, year?: string): Observable<DepartmentBudget> {
    let params = new HttpParams();
    if (year) params = params.set('year', year);
    return this.http.put<DepartmentBudget>(`${environment.apiUrl}/admin/budget/departments/${slug}/allocation`, input, { params });
  }

  /** Fiscal years that have budget data, newest first. `drafts` adds unpublished years (Finance/admin only). */
  years(drafts = false): Observable<string[]> {
    return this.http.get<string[]>(`${this.base}/years`, drafts ? { params: { drafts: '1' } } : {});
  }

  /** Finance/admin: every year with its publication status. */
  adminYears(): Observable<FiscalYearStatus[]> {
    return this.http.get<FiscalYearStatus[]>(`${environment.apiUrl}/admin/budget/fiscal-years`);
  }

  /** Finance/admin: publish a draft year with the link to its official budget document. */
  publishFiscalYear(year: string, sourceUrl: string): Observable<FiscalYearStatus> {
    return this.http.post<FiscalYearStatus>(`${environment.apiUrl}/admin/budget/fiscal-years/${encodeURIComponent(year)}/publish`, { sourceUrl });
  }

  /** Allocated-vs-committed accountability for a department (per year + items). */
  accountability(slug: string): Observable<DepartmentAccountability> {
    return this.http.get<DepartmentAccountability>(`${this.base}/departments/${slug}/accountability`);
  }

  /**
   * Finance/admin: save one department row — any of allocation, actuals and
   * opening debt — in one transaction: all of it is saved, or none of it.
   */
  financeSaveDepartmentRow(slug: string, input: DepartmentRowSaveInput, year?: string): Observable<DepartmentBudget> {
    let params = new HttpParams();
    if (year) params = params.set('year', year);
    return this.http.patch<DepartmentBudget>(`${environment.apiUrl}/admin/budget/departments/${slug}`, input, { params });
  }

  /** Finance/admin: upsert a quarter's figures for any department (no dept-scope check). */
  financeUpsertQuarter(
    slug: string,
    quarter: number,
    input: { income: number; expenditure: number; debtRaised: number; debtRepaid: number; note?: string; sourceUrl?: string },
    year?: string,
  ): Observable<DepartmentBudget> {
    let params = new HttpParams();
    if (year) params = params.set('year', year);
    return this.http.put<DepartmentBudget>(
      `${environment.apiUrl}/admin/budget/departments/${slug}/quarters/${quarter}`,
      input,
      { params },
    );
  }

  /** Set an announcement item's per-financial-year budget (hard-capped to allocation). */
  setCommitmentBudget(slug: string, commitmentId: number, budgets: CommitmentBudget[]): Observable<CommitmentBudget[]> {
    return this.http.put<CommitmentBudget[]>(`${environment.apiUrl}/dept/${slug}/commitments/${commitmentId}/budget`, { budgets });
  }

  // ---- P5: Trend CRUD (finance/admin) -------------------------------------

  /** Upsert a fiscal-trend year (Finance/Admin). */
  upsertTrend(year: string, input: TrendInput): Observable<TrendPoint> {
    return this.http.put<TrendPoint>(`${environment.apiUrl}/admin/budget/trend/${encodeURIComponent(year)}`, input);
  }

  /** Delete a fiscal-trend year (Finance/Admin). */
  deleteTrend(year: string): Observable<{ deleted: string }> {
    return this.http.delete<{ deleted: string }>(`${environment.apiUrl}/admin/budget/trend/${encodeURIComponent(year)}`);
  }

  // ---- P5: Clone-forward FY (finance/admin) --------------------------------

  /** Copy sourceYear data forward into newYear. Returns 409 if newYear exists. */
  cloneFiscalYear(sourceYear: string, newYear: string): Observable<CloneFYResult> {
    return this.http.post<CloneFYResult>(`${environment.apiUrl}/admin/budget/fiscal-years`, { sourceYear, newYear });
  }

  // ---- P5: Activity feed (finance/admin) -----------------------------------

  /** Recent-changes feed across all budget tables. */
  activityFeed(limit = 20): Observable<ActivityEntry[]> {
    const params = new HttpParams().set('limit', String(limit));
    return this.http.get<ActivityEntry[]>(`${environment.apiUrl}/admin/budget/activity`, { params });
  }

  /** Record a quarter's income / expenditure / debt-raised / debt-repaid (official or admin). */
  updateQuarter(
    slug: string,
    quarter: number,
    input: { income: number; expenditure: number; debtRaised: number; debtRepaid: number; note?: string; sourceUrl?: string },
    year?: string,
  ): Observable<DepartmentBudget> {
    let params = new HttpParams();
    if (year) params = params.set('year', year);
    return this.http.put<DepartmentBudget>(`${this.base}/departments/${slug}/quarters/${quarter}`, input, { params });
  }

  /** Set a department's opening (carried-in) outstanding debt for the year. */
  setOpeningDebt(slug: string, openingDebt: number, year?: string): Observable<DepartmentBudget> {
    let params = new HttpParams();
    if (year) params = params.set('year', year);
    return this.http.put<DepartmentBudget>(`${this.base}/departments/${slug}/opening-debt`, { openingDebt }, { params });
  }

  /** Consolidated analytics + auto-generated insights for a year. */
  analysis(year?: string): Observable<BudgetAnalysis> {
    let params = new HttpParams();
    if (year) params = params.set('year', year);
    return this.http.get<BudgetAnalysis>(`${this.base}/analysis`, { params });
  }
}
