import { HttpClient } from '@angular/common/http';
import { Injectable, inject } from '@angular/core';
import { Observable } from 'rxjs';
import { environment } from '../../../environments/environment';
import {
  ConstitutionalHead,
  DirectorySyncResult,
  DistrictCollector,
  DivisionOfficer
} from './directory.models';

@Injectable({ providedIn: 'root' })
export class DirectoryService {
  private readonly http = inject(HttpClient);
  private readonly base = `${environment.apiUrl}/directory`;

  heads(): Observable<ConstitutionalHead[]> {
    return this.http.get<ConstitutionalHead[]>(`${this.base}/heads`);
  }

  collectors(): Observable<DistrictCollector[]> {
    return this.http.get<DistrictCollector[]>(`${this.base}/collectors`);
  }

  divisionOfficers(): Observable<DivisionOfficer[]> {
    return this.http.get<DivisionOfficer[]>(`${this.base}/division-officers`);
  }

  /** Refreshes District Collectors and best-effort Sub-Collectors/RDOs from district NIC sites. */
  syncRevenueOfficials(): Observable<DirectorySyncResult> {
    return this.http.post<DirectorySyncResult>(`${this.base}/revenue-officials/sync`, {});
  }

  /**
   * Triggers the global server-side sync: refreshes secretaries, district collectors,
   * constitutional heads and heads of department from tn.gov.in in one call.
   */
  syncAll(): Observable<DirectorySyncResult> {
    return this.http.post<DirectorySyncResult>(`${this.base}/sync`, {});
  }
}
