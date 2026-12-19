import { HttpClient } from '@angular/common/http';
import { Injectable, inject } from '@angular/core';
import { Observable } from 'rxjs';
import { environment } from '../../../environments/environment';
import { CrimeInsights, ConfidentialStats } from './crime-insights.models';

@Injectable({ providedIn: 'root' })
export class CrimeInsightsService {
  private readonly http = inject(HttpClient);
  private readonly base = `${environment.apiUrl}/admin/insights`;

  /**
   * Fetch aggregate crime & safety analytics for the four confidential categories.
   * @param districtId  Revenue district to scope results to (0 = state-wide).
   */
  crime(districtId = 0): Observable<CrimeInsights> {
    const params = districtId > 0 ? `?district=${districtId}` : '';
    return this.http.get<CrimeInsights>(`${this.base}/crime${params}`);
  }

  /** Compact confidential summary for the home dashboard (admin-only). */
  confidentialSummary(): Observable<ConfidentialStats> {
    return this.http.get<ConfidentialStats>(`${this.base}/confidential-summary`);
  }
}
