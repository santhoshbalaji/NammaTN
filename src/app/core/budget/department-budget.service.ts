import { HttpClient, HttpParams } from '@angular/common/http';
import { Injectable, inject } from '@angular/core';
import { Observable } from 'rxjs';
import { environment } from '../../../environments/environment';
import { apiPath } from '../api/generated/endpoints';
import type { DepartmentBudgetPage } from './department-budget.models';

/** The per-department budget drill-down (`/departments/:slug/budget`). */
@Injectable({ providedIn: 'root' })
export class DepartmentBudgetService {
  private readonly http = inject(HttpClient);

  department(slug: string, year = '2026-27'): Observable<DepartmentBudgetPage> {
    const params = new HttpParams().set('year', year);
    return this.http.get<DepartmentBudgetPage>(`${environment.apiUrl}${apiPath('getDepartmentsBySlugBudget', { slug })}`, { params });
  }
}
