import { HttpClient } from '@angular/common/http';
import { Injectable, inject } from '@angular/core';
import { Observable } from 'rxjs';
import { environment } from '../../../environments/environment';
import type { CommitmentEvidence, DeliveryStage } from './announcements.models';

/** An official listing the daily commitment watcher reads. */
export interface CommitmentWatchSource {
  key: string;
  name: string;
  url: string;
  lastAttemptAt?: string;
  lastSuccessAt?: string;
  lastError?: string;
  lastItems: number;
  lastMatches: number;
}

/** An official document the watcher matched to one or more pledges. */
export interface CommitmentCandidate {
  id: number;
  sourceKey: string;
  sourceName: string;
  url: string;
  title: string;
  publishedOn: string;
  commitmentIds: number[];
  pledges: string[];
  /** Budget announcements the title matched (registry ids of `fiscalYear`), labelled "A-006 · Vetri Laptop Scheme". */
  fiscalYear?: string;
  registryIds: string[];
  announcements: string[];
  matched: string[];
  status: 'pending' | 'approved' | 'rejected';
  reviewNote?: string;
  reviewedAt?: string;
  evidenceId?: number;
  createdAt: string;
}

export interface ApproveCandidateRequest {
  /** What the document supports: a manifesto pledge or a budget announcement. */
  target: 'commitment' | 'announcement';
  registryId: string;
  commitmentId: number;
  stage: Exclude<DeliveryStage, 'pledged'>;
  date: string;
  summary: string;
  publisher: string;
  coverage: 'full' | 'partial';
  note?: string;
}

/**
 * Staff review of documents the commitment watcher queued. Approving one is
 * the only way it becomes public evidence; the public page only reads
 * `watchSources()` (freshness).
 */
@Injectable({ providedIn: 'root' })
export class CommitmentReviewService {
  private readonly http = inject(HttpClient);
  private readonly base = environment.apiUrl;

  watchSources(): Observable<CommitmentWatchSource[]> {
    return this.http.get<CommitmentWatchSource[]>(`${this.base}/announcements/watch-sources`);
  }

  candidates(status: CommitmentCandidate['status']): Observable<{ items: CommitmentCandidate[]; sources: CommitmentWatchSource[] }> {
    return this.http.get<{ items: CommitmentCandidate[]; sources: CommitmentWatchSource[] }>(`${this.base}/admin/commitment-candidates`, { params: { status } });
  }

  approve(id: number, body: ApproveCandidateRequest): Observable<CommitmentEvidence> {
    return this.http.post<CommitmentEvidence>(`${this.base}/admin/commitment-candidates/${id}/approve`, body);
  }

  reject(id: number, note: string): Observable<void> {
    return this.http.post<void>(`${this.base}/admin/commitment-candidates/${id}/reject`, { note });
  }

  runNow(): Observable<{ status: string }> {
    return this.http.post<{ status: string }>(`${this.base}/admin/commitment-watch/run`, {});
  }
}
