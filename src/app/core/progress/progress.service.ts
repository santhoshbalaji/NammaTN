import { HttpClient } from '@angular/common/http';
import { Injectable, inject } from '@angular/core';
import { Observable } from 'rxjs';
import { environment } from '../../../environments/environment';
import {
  Achievement,
  AchievementInput,
  Commitment,
  CommitmentInput,
  DepartmentProgress,
  SectorScorecard
} from './progress.models';

@Injectable({ providedIn: 'root' })
export class ProgressService {
  private readonly http = inject(HttpClient);
  private readonly base = environment.apiUrl;

  /** Public: a department's promises + achievements + summary. */
  departmentProgress(slug: string): Observable<DepartmentProgress> {
    return this.http.get<DepartmentProgress>(`${this.base}/departments/${slug}/progress`);
  }

  /** Public: sector-level rollups of commitment progress. */
  scorecards(): Observable<SectorScorecard[]> {
    return this.http.get<SectorScorecard[]>(`${this.base}/progress/scorecards`);
  }

  // ---- Admin CRUD ----

  createCommitment(input: CommitmentInput): Observable<Commitment> {
    return this.http.post<Commitment>(`${this.base}/progress/commitments`, input);
  }

  updateCommitment(id: number, input: CommitmentInput): Observable<Commitment> {
    return this.http.put<Commitment>(`${this.base}/progress/commitments/${id}`, input);
  }

  deleteCommitment(id: number): Observable<{ ok: boolean }> {
    return this.http.delete<{ ok: boolean }>(`${this.base}/progress/commitments/${id}`);
  }

  createAchievement(input: AchievementInput): Observable<Achievement> {
    return this.http.post<Achievement>(`${this.base}/progress/achievements`, input);
  }

  updateAchievement(id: number, input: AchievementInput): Observable<Achievement> {
    return this.http.put<Achievement>(`${this.base}/progress/achievements/${id}`, input);
  }

  deleteAchievement(id: number): Observable<{ ok: boolean }> {
    return this.http.delete<{ ok: boolean }>(`${this.base}/progress/achievements/${id}`);
  }
}
