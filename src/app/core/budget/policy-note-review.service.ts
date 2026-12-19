import { HttpClient } from '@angular/common/http';
import { Injectable, inject } from '@angular/core';
import type { Observable } from 'rxjs';
import { environment } from '../../../environments/environment';
import type { PolicyNoteQueue, PolicyNoteTable } from '../api/generated/models';

export type { PolicyNoteQueue, PolicyNoteTable };
export type PolicyNoteStatus = 'pending' | 'approved' | 'rejected';

/** Staff review queue for tables read from department Policy Notes (admin only). */
@Injectable({ providedIn: 'root' })
export class PolicyNoteReviewService {
  private readonly http = inject(HttpClient);
  private readonly base = `${environment.apiUrl}/admin/policy-note-tables`;

  list(status: PolicyNoteStatus, department = ''): Observable<PolicyNoteQueue> {
    return this.http.get<PolicyNoteQueue>(this.base, { params: department ? { status, department } : { status } });
  }

  /** `checked` must be true: the reviewer compared every value with the PDF page. */
  approve(id: number, note: string, checked: boolean): Observable<void> {
    return this.http.post<void>(`${this.base}/${id}/approve`, { note, checked });
  }

  reject(id: number, note: string): Observable<void> {
    return this.http.post<void>(`${this.base}/${id}/reject`, { note });
  }
}
