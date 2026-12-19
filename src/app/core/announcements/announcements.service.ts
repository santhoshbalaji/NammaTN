import { HttpClient } from '@angular/common/http';
import { Injectable, inject } from '@angular/core';
import { Observable } from 'rxjs';
import { environment } from '../../../environments/environment';
import { Commitment, DeliveryRecordRelationship, DepartmentAnnouncements, GovernmentScorecard } from './announcements.models';

@Injectable({ providedIn: 'root' })
export class AnnouncementsService {
  private readonly http = inject(HttpClient);
  private readonly base = `${environment.apiUrl}/announcements`;

  /** Commitment counts by delivery stage, overall and per department. */
  scorecard(): Observable<GovernmentScorecard> {
    return this.http.get<GovernmentScorecard>(`${this.base}/scorecard`);
  }

  /** Every commitment with its delivery stage, dated official evidence and the government's version. */
  commitments(): Observable<Commitment[]> {
    return this.http.get<Commitment[]>(`${this.base}/commitments`);
  }

  /** Commitments (with stages), achievements and a summary for one department. */
  department(slug: string): Observable<DepartmentAnnouncements> {
    return this.http.get<DepartmentAnnouncements>(`${this.base}/departments/${slug}`);
  }

  /** Explicit, source-reviewed links across the three public registers. */
  relationships(year?: string): Observable<DeliveryRecordRelationship[]> {
    return this.http.get<DeliveryRecordRelationship[]>(`${this.base}/relationships`, {
      params: year ? { year } : {},
    });
  }
}
