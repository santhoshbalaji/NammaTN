import { HttpClient } from '@angular/common/http';
import { Injectable, inject } from '@angular/core';
import { Observable } from 'rxjs';
import { map } from 'rxjs/operators';
import { environment } from '../../../environments/environment';
import { HealthInsights, PortalContext, PortalIssue, PortalIssueUpdate } from './health-portal.models';

@Injectable({ providedIn: 'root' })
export class HealthPortalService {
  private readonly http = inject(HttpClient);

  /** Returns the signed-in user's health portal scope (tier + districts/hospitals). */
  me(): Observable<PortalContext> {
    return this.http.get<PortalContext>(`${environment.apiUrl}/health-portal/me`);
  }

  /** Returns the scoped health insights dashboard data. */
  insights(): Observable<HealthInsights> {
    return this.http.get<HealthInsights>(`${environment.apiUrl}/health-portal/insights`).pipe(
      map(d => ({
        ...d,
        // Guarantee arrays/objects for new fields so the template never crashes
        // on an old backend that doesn't yet return them.
        issuesByStatus:  d.issuesByStatus  ?? [],
        dataQuality:     d.dataQuality     ?? { noBeds: 0, noDoctors: 0, stale: 0, total: 0 },
        districtLeague:  d.districtLeague  ?? [],
        taluks:          d.taluks          ?? [],
        hospitalsDetail: d.hospitalsDetail ?? [],
        occupancyKnown:        d.occupancyKnown ?? false,
        bedsReportedHospitals: d.bedsReportedHospitals ?? 0,
      }))
    );
  }

  /** Returns scoped health issues. status='open' (default) excludes resolved/rejected/closed. */
  issues(status: 'open' | 'all' = 'open'): Observable<PortalIssue[]> {
    return this.http.get<PortalIssue[]>(`${environment.apiUrl}/health-portal/issues`, {
      params: { status }
    });
  }

  /** Returns an issue's update/reply timeline (reuses the public issues endpoint). */
  issueUpdates(id: number): Observable<PortalIssueUpdate[]> {
    return this.http.get<PortalIssueUpdate[]>(`${environment.apiUrl}/issues/${id}/updates`);
  }

  /** Posts a badged official reply to an issue. Comment-only — status changes
   *  go through the shared Right-to-Service track (ServiceStatusService). */
  replyToIssue(id: number, body: string, photoUrl?: string): Observable<PortalIssueUpdate> {
    return this.http.post<PortalIssueUpdate>(
      `${environment.apiUrl}/health-portal/issues/${id}/reply`,
      { body, ...(photoUrl ? { photoUrl } : {}) }
    );
  }

  /** Operational check-in: report the hospital's currently-available beds.
   *  Stamps the freshness clock so the cockpit can show how recent it is. */
  reportBedStatus(hospitalId: number, bedsAvailable: number): Observable<unknown> {
    return this.http.post(
      `${environment.apiUrl}/health-portal/hospitals/${hospitalId}/bed-status`,
      { bedsAvailable }
    );
  }
}
