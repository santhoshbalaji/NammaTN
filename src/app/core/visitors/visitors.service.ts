import { HttpClient } from '@angular/common/http';
import { Injectable, Injector, inject, signal } from '@angular/core';
import { NavigationEnd, Router } from '@angular/router';
import { catchError, filter, of } from 'rxjs';
import { environment } from '../../../environments/environment';
import { AuthService } from '../auth/auth.service';
import { I18nService } from '../i18n/i18n.service';
import type { VisitStatsService } from './visit-stats.service';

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

/** Monday of the week a YYYY-MM-DD date is in, as a day number. */
const week = (day: string): number => Math.floor((Date.parse(day) / 86_400_000 + 3) / 7);

/** Whether this is the browser's first visit of the week and of the month. */
export function firstVisits(last: string | null, today: string): { weekFirst: boolean; monthFirst: boolean } {
  const known = last !== null && !Number.isNaN(Date.parse(last));
  return {
    weekFirst: !known || week(last) !== week(today),
    monthFirst: !known || last.slice(0, 7) !== today.slice(0, 7),
  };
}

export type VisitSource = 'search' | 'ai' | 'social' | 'other' | 'direct';

const SOURCES: readonly [VisitSource, RegExp][] = [
  ['ai', /(^|\.)(chatgpt\.com|openai\.com|perplexity\.ai|claude\.ai|gemini\.google\.com|copilot\.microsoft\.com)$/],
  ['search', /(^|\.)(google\.[a-z.]+|bing\.com|duckduckgo\.com|yahoo\.com|ecosia\.org|brave\.com|yandex\.[a-z.]+|googlequicksearchbox)$/],
  ['social', /(^|\.)(facebook\.com|instagram\.com|threads\.(net|com)|t\.co|x\.com|twitter\.com|youtube\.com|whatsapp\.com|t\.me|telegram\.org|telegram|linkedin\.com|reddit\.com|sharechat\.com)$/],
];

/** The kind of place a visit came from, or null for a new tab opened from this site. */
export function visitSource(referrer: string, host: string): VisitSource | null {
  let from = '';
  try {
    from = new URL(referrer).hostname.toLowerCase();
  } catch {
    return 'direct';
  }
  if (from === host) return null;
  return SOURCES.find(([, re]) => re.test(from))?.[0] ?? 'other';
}

/**
 * Whether a visit has to show a person before it counts. Links to the report form
 * carry the place in their address and are made for a click on our own pages.
 * Robots that call themselves an ordinary Chrome open them from nowhere: about 110
 * a day in December 2026, more than on any other page.
 */
export function unlikelyPerson(referrer: string, path: string, search: string): boolean {
  return referrer === '' && /^\/report\/?$/i.test(path) && search.length > 1;
}

/** Resolves when someone taps, scrolls by hand or types. Nothing about it is kept or sent. */
function firstSign(): Promise<void> {
  return new Promise((resolve) => {
    const done = new AbortController();
    const seen = (e: Event) => {
      if (!e.isTrusted) return; // made by a script
      done.abort();
      resolve();
    };
    for (const type of ['pointerdown', 'touchstart', 'wheel', 'keydown']) {
      window.addEventListener(type, seen, { capture: true, passive: true, signal: done.signal });
    }
  });
}

/** "Do not track" and Global Privacy Control: the visitor is not counted at all. */
export function optedOut(): boolean {
  const n = navigator as Navigator & { globalPrivacyControl?: boolean };
  return n.globalPrivacyControl === true || n.doNotTrack === '1';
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
 *
 * A visit also says whether the visitor was signed in when it began (the session
 * is known before the app starts), never who it was.
 *
 * It also counts views of public pages: the page's address without its search or
 * filters, and whether it was read in Tamil. That request carries no cookies, so
 * it cannot be tied to an account, and the server keeps totals per page only.
 *
 * On nammatn.in each public page also goes to our own Umami (`VisitStatsService`).
 * Browsers that ask not to be tracked are left out of all counts. A visit that looks
 * like a robot's (`unlikelyPerson`) counts from the first tap, scroll or key.
 * Every failure is swallowed — the counter must never disrupt the app.
 */
@Injectable({ providedIn: 'root' })
export class VisitorsService {
  private readonly http = inject(HttpClient);
  private readonly router = inject(Router);
  private readonly i18n = inject(I18nService);
  private readonly auth = inject(AuthService);
  private readonly injector = inject(Injector);
  private readonly base = `${environment.apiUrl}/stats`;
  private entry = false;
  private returning?: 'new' | 'back';
  /** Set when this visit counts only after a sign of a person. */
  private person: Promise<void> | null = null;
  private umami: Promise<VisitStatsService | null> | null = null;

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

    if (counted || optedOut()) {
      this.refresh();
      return;
    }
    if (unlikelyPerson(document.referrer, location.pathname, location.search)) {
      this.refresh();
      this.person = firstSign();
      void this.person.then(() => this.record());
      return;
    }
    this.record();
  }

  private record(): void {
    // Marked before the answer comes back, so a quick reload is not a second visit.
    try {
      sessionStorage.setItem(SESSION_KEY, '1');
    } catch {
      /* ignore */
    }
    const source = visitSource(document.referrer, location.hostname);
    this.entry = source !== null;
    const answer = this.answer();
    if (answer.seen) this.returning = answer.seen === 'never' ? 'new' : 'back';
    this.http
      .post<VisitorStats | { ok: boolean }>(`${this.base}/visit`, { ...answer, ...(source ? { source } : {}), ...(this.auth.isAuthenticated() ? { signedIn: true } : {}) })
      .pipe(catchError(() => of(null)))
      .subscribe((res) => {
        if (res && typeof (res as VisitorStats).totalVisitors === 'number') {
          this._stats.set(res as VisitorStats);
        } else {
          this.refresh();
        }
      });
  }

  /** Count each public page that is opened. Call once, after init(). */
  countPages(): void {
    if (optedOut()) return;
    if (this.person) void this.person.then(() => this.watchPages());
    else this.watchPages();
  }

  private watchPages(): void {
    // Loaded apart, so the first page does not wait for it. Automated browsers, our own tests too, are not visitors.
    this.umami = location.hostname === 'nammatn.in' && !navigator.webdriver
      ? import('./visit-stats.service').then((m) => this.injector.get(m.VisitStatsService)).catch(() => null)
      : null;
    let last = '';
    const count = () => {
      const path = this.router.url.split(/[?#]/)[0];
      let route = this.router.routerState.snapshot.root;
      while (route.firstChild) route = route.firstChild;
      // A new search or filter on the same page is not another view.
      if (path === last || route.routeConfig?.path === '**') return;
      last = path;
      const body = JSON.stringify({ path, tamil: this.i18n.lang() === 'ta', entry: this.entry });
      const entry = this.entry;
      void this.umami?.then((s) => s?.page(path, { entry, returning: this.returning }));
      this.entry = false;
      void fetch(`${this.base}/page`, {
        method: 'POST', body, credentials: 'omit', keepalive: true, headers: { 'Content-Type': 'application/json' },
      }).catch(() => {});
    };
    if (this.router.navigated) count();
    this.router.events.pipe(filter((e) => e instanceof NavigationEnd)).subscribe(count);
  }

  /** An error the visitor met; only its type, the page and the place in our code go to Umami. */
  error(error: unknown): void {
    void this.umami?.then((s) => s?.error(error)).catch(() => {});
  }

  private answer(): { seen?: SeenBefore; weekFirst?: boolean; monthFirst?: boolean } {
    try {
      const day = today();
      const last = localStorage.getItem(LAST_VISIT_KEY);
      const seen = seenBefore(last, day);
      localStorage.setItem(LAST_VISIT_KEY, day);
      return seen ? { seen, ...firstVisits(last, day) } : {};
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
