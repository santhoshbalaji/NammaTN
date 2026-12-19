import { HttpClient } from '@angular/common/http';
import { Injectable, inject } from '@angular/core';
import type { Observable } from 'rxjs';
import { environment } from '../../../environments/environment';
import type { AnnouncementAmount, AnnouncementCandidate, AnnouncementCandidateQueue } from '../api/generated/models';

export type { AnnouncementAmount, AnnouncementCandidate, AnnouncementCandidateQueue };
export type AnnouncementCandidateStatus = 'pending' | 'approved' | 'rejected';

/** Staff review queue for announcements drafted from a budget speech (admin only). */
@Injectable({ providedIn: 'root' })
export class AnnouncementReviewService {
  private readonly http = inject(HttpClient);
  private readonly base = `${environment.apiUrl}/admin/budget-announcement-candidates`;

  list(status: AnnouncementCandidateStatus): Observable<AnnouncementCandidateQueue> {
    return this.http.get<AnnouncementCandidateQueue>(this.base, { params: { status } });
  }

  /** `checked` must be true: the reviewer compared it with the speech page. */
  approve(id: number, note: string, checked: boolean): Observable<void> {
    return this.http.post<void>(`${this.base}/${id}/approve`, { note, checked });
  }

  reject(id: number, note: string): Observable<void> {
    return this.http.post<void>(`${this.base}/${id}/reject`, { note });
  }
}
