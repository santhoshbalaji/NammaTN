import { HttpClient } from '@angular/common/http';
import { Injectable, inject } from '@angular/core';
import { Observable } from 'rxjs';
import { environment } from '../../../environments/environment';
import type { BudgetRollover } from '../../core/api/generated/models';

@Injectable({ providedIn: 'root' })
export class BudgetRolloverService {
  private readonly http = inject(HttpClient);
  private readonly base = `${environment.apiUrl}/admin/budget-rollover`;

  status(): Observable<BudgetRollover> {
    return this.http.get<BudgetRollover>(this.base);
  }

  runNow(): Observable<unknown> {
    return this.http.post(`${this.base}/run`, {});
  }
}
