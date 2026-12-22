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
/** The date of this browser's last visit (YYYY-MM-DD, nothing else). */
export const LAST_VISIT_KEY = 'nammatn-last-visit';

export type SeenBefore = 'never' | 'week' | 'month' | 'older';

/** How long ago the last visit was, or null for a second visit the same day. */
export function seenBefore(last: string | null, today: string): SeenBefore | null {
  const days = last ? Math.round((Date.parse(today) - Date.parse(last)) / 86_400_000) : NaN;
  if (Number.isNaN(days)) return 'never';
  if (days <= 0) return null;
  return days <= 7 ? 'week' : days <= 30 ? 'month' : 'older';
}

/** Today in India, so a "day" matches the visitor's own. */
const today = (): string => new Date().toLocaleDateString('en-CA', { timeZone: 'Asia/Kolkata' });

/**
 * Privacy-preserving visitor counter client.
 *
 * The backend counts uniques via a salted, daily-rotating one-way digest and
 * stores no IP, cookie, or personal data. This service pings it once per browser
 * session (guarded by sessionStorage) and exposes the public aggregate counts as
 * a signal. To count returning visitors the browser keeps the date of its last
 * visit and sends only a coarse answer (never / week / month / older).
 * Every failure is swallowed — the counter must never disrupt the app.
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
      .post<VisitorStats | { ok: boolean }>(`${this.base}/visit`, this.answer())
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

  private answer(): { seen?: SeenBefore } {
    try {
      const day = today();
      const seen = seenBefore(localStorage.getItem(LAST_VISIT_KEY), day);
      localStorage.setItem(LAST_VISIT_KEY, day);
      return seen ? { seen } : {};
    } catch {
      return {}; // storage blocked: count the visit, say nothing about earlier ones
    }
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
