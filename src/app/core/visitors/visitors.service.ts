import { HttpClient } from '@angular/common/http';
import { Injectable, inject, signal } from '@angular/core';
import { catchError, of } from 'rxjs';
import { environment } from '../../../environments/environment';

export interface VisitorStats {
  totalVisitors: number; // cumulative daily-unique visitors
  todayVisitors: number;
  totalVisits: number; // cumulative sessions
}

const SESSION_KEY = 'nammatn-visit-counted';

/**
 * Privacy-preserving visitor counter client.
 *
 * The backend counts uniques via a salted, daily-rotating one-way digest and
 * stores no IP, cookie, or personal data. This service pings it once per browser
 * session (guarded by sessionStorage) and exposes the public aggregate counts as
 * a signal. Every failure is swallowed — the counter must never disrupt the app.
 */
@Injectable({ providedIn: 'root' })
export class VisitorsService {
  private readonly http = inject(HttpClient);
  private readonly base = `${environment.apiUrl}/stats`;

  private readonly _stats = signal<VisitorStats | null>(null);
  readonly stats = this._stats.asReadonly();

  /** Record this session once, then keep the displayed counts fresh. */
  init(): void {
    let counted = false;
    try {
      counted = sessionStorage.getItem(SESSION_KEY) === '1';
    } catch {
      /* storage blocked (private mode) — fall through and just record */
    }

    if (counted) {
      this.refresh();
      return;
    }

    this.http
      .post<VisitorStats | { ok: boolean }>(`${this.base}/visit`, {})
      .pipe(catchError(() => of(null)))
      .subscribe((res) => {
        try {
          sessionStorage.setItem(SESSION_KEY, '1');
        } catch {
          /* ignore */
        }
        if (res && typeof (res as VisitorStats).totalVisitors === 'number') {
          this._stats.set(res as VisitorStats);
        } else {
          this.refresh();
        }
      });
  }

  /** Fetch the latest public counts without recording a visit. */
  refresh(): void {
    this.http
      .get<VisitorStats>(`${this.base}/visitors`)
      .pipe(catchError(() => of(null)))
      .subscribe((res) => {
        if (res && typeof res.totalVisitors === 'number') this._stats.set(res);
      });
  }
}
