import { HttpClient } from '@angular/common/http';
import { Injectable, inject, signal } from '@angular/core';
import { NavigationEnd, Router } from '@angular/router';
import { catchError, filter, of } from 'rxjs';
import { environment } from '../../../environments/environment';
import { AuthService } from '../auth/auth.service';
import { I18nService } from '../i18n/i18n.service';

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

/** "Do not track" and Global Privacy Control: the visitor is not counted at all. */
function optedOut(): boolean {
  const n = navigator as Navigator & { globalPrivacyControl?: boolean };
  return n.globalPrivacyControl === true || n.doNotTrack === '1';
}

/** Our own Umami, which holds the visit statistics of several sites. Not a third party's. */
const STATS_URL = 'https://stats.nammatn.in/api/send';
const STATS_SITE = 'b302d3ca-518f-4d53-8457-8a22c6c6f04f';
const STATS_HOST = 'nammatn.in';

/**
 * Sections whose pages go to the visit statistics. Sign-in, account, report,
 * feedback, staff and unknown pages are absent on purpose: a new section is
 * left out until someone adds it here. The Privacy page describes this list.
 */
const STATS_SECTIONS = new Set(
  `about announcements assemblies benefits budget dams departments disclaimer districts energy exams explore
  government heritage hospitals industries issues jobs makkal-arangam my-area my-ward natural-resources
  open-data police privacy roads tamil-nadu terms visit water-resources welcome workforce`.split(/\s+/),
);

/**
 * The address the visit statistics may keep for a page, or null for none.
 * Those records join the pages of one visit, so they never say which report or
 * petition was read, or which ward was looked up.
 */
export function statsPath(path: string): string | null {
  const parts = path.toLowerCase().split('/').filter(Boolean);
  if (!parts.length) return '/';
  const [section, page] = parts;
  if (!STATS_SECTIONS.has(section) || parts.length > 5 || !parts.every((p) => /^[a-z0-9][a-z0-9_-]{0,100}$/.test(p))) return null;
  if (section === 'my-area' || section === 'my-ward') return `/${section}`;
  if (section === 'hospitals' && parts[2] === 'manage') return null;
  if (page && section === 'issues') return '/issues/report';
  if (page && section === 'makkal-arangam') return page === 'new' ? null : '/makkal-arangam/petition';
  return `/${parts.join('/')}`;
}

/** The other website a visit came from: its address only, never the page there. */
export function otherSite(referrer: string): string {
  try {
    const { protocol, hostname, origin } = new URL(referrer);
    return /^https?:$/.test(protocol) && hostname !== STATS_HOST ? origin : '';
  } catch {
    return '';
  }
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
 * On nammatn.in each public page also goes to our own Umami (see `statsPath`),
 * sent from here because Umami's script would send page titles and searches.
 * Browsers that ask not to be tracked are left out of all counts.
 * Every failure is swallowed — the counter must never disrupt the app.
 */
@Injectable({ providedIn: 'root' })
export class VisitorsService {
  private readonly http = inject(HttpClient);
  private readonly router = inject(Router);
  private readonly i18n = inject(I18nService);
  private readonly auth = inject(AuthService);
  private readonly base = `${environment.apiUrl}/stats`;
  private entry = false;
  /** The visitor opened a form that ends in a public post; see `sendToStats`. */
  private quiet = false;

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

    // Marked before the answer comes back, so a quick reload is not a second visit.
    try {
      sessionStorage.setItem(SESSION_KEY, '1');
    } catch {
      /* ignore */
    }
    const source = visitSource(document.referrer, location.hostname);
    this.entry = source !== null;
    this.http
      .post<VisitorStats | { ok: boolean }>(`${this.base}/visit`, { ...this.answer(), ...(source ? { source } : {}), ...(this.auth.isAuthenticated() ? { signedIn: true } : {}) })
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
    let last = '';
    const count = () => {
      const path = this.router.url.split(/[?#]/)[0];
      let route = this.router.routerState.snapshot.root;
      while (route.firstChild) route = route.firstChild;
      // A new search or filter on the same page is not another view.
      if (path === last || route.routeConfig?.path === '**') return;
      last = path;
      const body = JSON.stringify({ path, tamil: this.i18n.lang() === 'ta', entry: this.entry });
      if (location.hostname === STATS_HOST) this.sendToStats(path, this.entry);
      this.entry = false;
      void fetch(`${this.base}/page`, {
        method: 'POST', body, credentials: 'omit', keepalive: true, headers: { 'Content-Type': 'application/json' },
      }).catch(() => {});
    };
    if (this.router.navigated) count();
    this.router.events.pipe(filter((e) => e instanceof NavigationEnd)).subscribe(count);
  }

  /**
   * No cookies, no page title, nothing kept in the browser. After the report or
   * petition form is opened, nothing more of the visit is sent: the time of the
   * next page ("View my report") would show which visit an anonymous report is from.
   */
  sendToStats(path: string, entry: boolean): void {
    this.quiet ||= /^\/(report|makkal-arangam\/new)(\/|$)/i.test(path);
    const url = statsPath(path);
    if (!url || this.quiet || optedOut()) return;
    const body = JSON.stringify({
      type: 'event',
      payload: {
        website: STATS_SITE, hostname: STATS_HOST, url, language: this.i18n.lang(),
        screen: `${screen.width}x${screen.height}`, referrer: entry ? otherSite(document.referrer) : '',
      },
    });
    void fetch(STATS_URL, {
      method: 'POST', body, credentials: 'omit', referrerPolicy: 'no-referrer', keepalive: true,
      headers: { 'Content-Type': 'application/json' },
    }).catch(() => {});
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
