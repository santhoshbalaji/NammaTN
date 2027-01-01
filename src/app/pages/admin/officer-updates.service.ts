import { HttpClient } from '@angular/common/http';
import { Injectable, inject } from '@angular/core';
import { Observable } from 'rxjs';
import { environment } from '../../../environments/environment';

/** Where a post sits: police roster, district collectors, departments, heads of department, constitutional heads. */
export type OfficerSource = 'police' | 'collector' | 'department' | 'hod' | 'constitutional';

/** One daily (or manual; weekly until January 2027) re-read of the official officer pages. */
export interface OfficerRefreshRun {
  id: number;
  trigger: 'daily' | 'weekly' | 'manual' | string;
  startedAt: string;
  finishedAt?: string;
  status: 'running' | 'ok' | 'partial' | 'failed';
  summary: Record<string, unknown>;
  error?: string;
  changes: number;
  reviewedAt?: string;
}

/** Who holds a post changed between two runs. */
export interface OfficerChange {
  source: OfficerSource;
  scope: string;
  post: string;
  change: 'changed' | 'added' | 'removed';
  oldName?: string;
  newName?: string;
}

export interface OfficerUpdates {
  runs: OfficerRefreshRun[];
  runId: number;
  changes: OfficerChange[];
  nextRefresh?: string;
  running: boolean;
}

@Injectable({ providedIn: 'root' })
export class OfficerUpdatesService {
  private readonly http = inject(HttpClient);
  private readonly base = `${environment.apiUrl}/admin/officer-updates`;

  updates(runId?: number): Observable<OfficerUpdates> {
    return this.http.get<OfficerUpdates>(this.base, { params: runId ? { run: runId } : {} });
  }

  runNow(): Observable<{ started: boolean }> {
    return this.http.post<{ started: boolean }>(`${this.base}/run`, {});
  }

  markReviewed(runId: number): Observable<{ reviewed: boolean }> {
    return this.http.post<{ reviewed: boolean }>(`${this.base}/${runId}/reviewed`, {});
  }
}
