import { HttpClient, HttpParams } from '@angular/common/http';
import { Injectable, inject, signal } from '@angular/core';
import { Observable, tap } from 'rxjs';
import { environment } from '../../../environments/environment';
import { ContributorRow, Reputation } from './reputation.models';

/** Citizen reputation & badges, derived server-side from civic activity. */
@Injectable({ providedIn: 'root' })
export class ReputationService {
  private readonly http = inject(HttpClient);
  private readonly api = environment.apiUrl;

  /** The signed-in user's reputation, cached so home + profile share one fetch. */
  private readonly cache = signal<Reputation | null>(null);
  readonly mine = this.cache.asReadonly();

  loadMine(force = false): Observable<Reputation> {
    return this.http.get<Reputation>(`${this.api}/users/me/reputation`).pipe(tap((r) => this.cache.set(r)));
  }

  /** Public reputation (points/level/badges only) for any user. */
  forUser(userId: string): Observable<Reputation> {
    return this.http.get<Reputation>(`${this.api}/users/${userId}/reputation`);
  }

  /** Opt in/out of the public Top Contributors board. Refreshes the cache. */
  setLeaderboardOptIn(optIn: boolean): Observable<{ optIn: boolean }> {
    return this.http.post<{ optIn: boolean }>(`${this.api}/users/me/leaderboard-opt-in`, { optIn }).pipe(
      tap(() => {
        const cur = this.cache();
        if (cur) this.cache.set({ ...cur, leaderboardOptIn: optIn });
      })
    );
  }

  /** Public Top Contributors leaderboard (opted-in citizens, ranked by points). */
  contributorLeaderboard(limit = 50): Observable<ContributorRow[]> {
    const params = new HttpParams().set('limit', limit);
    return this.http.get<ContributorRow[]>(`${this.api}/users/leaderboard`, { params });
  }

  clear(): void {
    this.cache.set(null);
  }
}
