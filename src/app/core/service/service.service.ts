import { HttpClient } from '@angular/common/http';
import { Injectable, inject } from '@angular/core';
import { Observable } from 'rxjs';
import { environment } from '../../../environments/environment';
import { ServiceState, ServiceStatus } from './service.models';

@Injectable({ providedIn: 'root' })
export class ServiceStatusService {
  private readonly http = inject(HttpClient);
  private readonly base = `${environment.apiUrl}/issues`;

  /** Read a grievance's government-side service state (public). */
  getStatus(issueId: number): Observable<ServiceState> {
    return this.http.get<ServiceState>(`${this.base}/${issueId}/service-status`);
  }

  /** Move the grievance through its lifecycle (official, health, or police, scoped).
   *  `firRef` is only meaningful for police actors; the backend ignores it otherwise. */
  setStatus(issueId: number, status: ServiceStatus, note?: string, firRef?: string): Observable<ServiceState> {
    return this.http.post<ServiceState>(`${this.base}/${issueId}/service-status`, { status, note, firRef });
  }

  /** Reporter rates the service after resolution (1–5). */
  feedback(issueId: number, rating: number): Observable<ServiceState> {
    return this.http.post<ServiceState>(`${this.base}/${issueId}/service-feedback`, { rating });
  }
}
