import { Injectable, inject } from '@angular/core';
import { I18nService } from '../i18n/i18n.service';
import { optedOut } from './visitors.service';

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

/** The few actions that are counted. Never one that ends in something public with a time: a report, a signature, a post. */
export type VisitAction =
  | 'Follow a district' | 'Turn on alerts' | 'Open an official link' | 'Tap a phone number'
  | 'Finish the benefits finder' | 'Finish the exam finder' | 'Finish the jobs finder';

/** Government sites, and the state's own booking and scheme sites. */
const OFFICIAL = /(^|\.)(gov\.in|nic\.in|tnpscexams\.in|ttdcbooking\.com|tnstc\.in|irctctourism\.com|tahdco\.com|cmchistn\.com|trektamilnadu\.com|ibps\.in)$/;

/** The labels of links we share ourselves (`?utm_source=youtube&utm_campaign=ward-page`); nothing else after "?" is read. */
export function campaign(search: string): string {
  const asked = new URLSearchParams(search);
  const labels = new URLSearchParams();
  for (const key of ['utm_source', 'utm_medium', 'utm_campaign']) {
    const value = asked.get(key);
    if (value && /^[a-z0-9_-]{1,40}$/.test(value)) labels.set(key, value);
  }
  return labels.size ? `?${labels}` : '';
}

/**
 * What may be kept of an error: its type and the places in our own code. Its
 * text is not, since it can hold an address or something the visitor typed.
 */
export function errorFacts(error: unknown): { name: string; message: string; stack: string } {
  const e = (error ?? {}) as { name?: unknown; message?: unknown; stack?: unknown; status?: unknown };
  const text = String(e.message ?? error);
  const code = /^NG0?\d{3,5}/.exec(text)?.[0]; // Angular's own error number
  const missing = /dynamically imported module|Importing a module script failed|ChunkLoadError/i.test(text);
  const places = [...String(e.stack ?? '').matchAll(/\b((?:main|chunk|polyfills)-[\w-]+\.js):(\d+):(\d+)/g)].slice(0, 10);
  return {
    name: code ?? /^[A-Za-z]{1,40}$/.exec(String(e.name ?? ''))?.[0] ?? 'Error',
    message: missing ? 'A page file could not be loaded' : typeof e.status === 'number' ? `Status ${e.status}` : '',
    stack: places.map(([, file, line, column]) => `at https://${STATS_HOST}/${file}:${line}:${column}`).join('\n'),
  };
}

type Speed = Partial<Record<'lcp' | 'inp' | 'cls' | 'fcp' | 'ttfb', number>>;

/**
 * Sends visits of nammatn.in to our own Umami. Umami's script is not used: it
 * would send page titles and searches. No cookies, no title, no typed text, no
 * chosen place; whether the visitor was here before is only "new" or "back". The Privacy page says exactly what
 * is sent: change both together, with the owner's approval.
 */
@Injectable({ providedIn: 'root' })
export class VisitStatsService {
  private readonly i18n = inject(I18nService);
  private url: string | null = null;
  private returning?: 'new' | 'back';
  private started = false;
  /** Umami's last answer, in memory only: without it a visit is split in two at each full hour. */
  private visit = '';
  private answered: Promise<unknown> = Promise.resolve();
  /**
   * Set once the report or petition form is opened; nothing more is sent after it.
   * The time of the next page ("View my report") would show which visit an
   * anonymous report is from.
   */
  private quiet = false;

  page(path: string, visit: { entry?: boolean; returning?: 'new' | 'back' } = {}): void {
    this.quiet ||= /^\/(report|makkal-arangam\/new)(\/|$)/i.test(path);
    this.url = statsPath(path);
    this.returning = visit.returning;
    const first = !this.started;
    this.started = true;
    if (this.url) {
      const labels = first ? campaign(landingSearch()) : '';
      this.send('event', { url: this.url + labels, referrer: visit.entry ? otherSite(document.referrer) : '' });
    }
    if (!first) return;
    document.addEventListener('click', (e) => this.link(e.target), { capture: true });
    if (this.url) this.watchSpeed(this.url);
  }

  /** `place`: a fixed address for an action whose page would name the visitor's choice. */
  action(name: VisitAction, place?: string): void {
    // Nothing on a report or petition: what someone does there is theirs.
    if (!this.started || !this.url || /\/(report|petition)$/.test(this.url)) return;
    this.send('event', { name, url: place ?? this.url });
  }

  /** Something on the page failed. One type of error on one page is one entry in Umami, also after a release. */
  error(error: unknown): void {
    const url = this.url;
    if (!url) return;
    const facts = errorFacts(error);
    const details = {
      version: 1, eventId: crypto.randomUUID(), timestamp: Date.now(), url, ...facts,
      fingerprint: [facts.name, url, ...(facts.message ? [facts.message] : [])],
    };
    // Only once Umami has accepted the page view: an error that comes first makes a visitor without a state.
    void this.answered.then(() => { if (this.visit) this.post('error', details); });
  }

  private link(target: EventTarget | null): void {
    const a = target instanceof Element ? target.closest<HTMLAnchorElement>('a[href]') : null;
    if (!a) return;
    if (a.protocol === 'tel:') this.action('Tap a phone number');
    else if (/^https?:$/.test(a.protocol) && OFFICIAL.test(a.hostname)) this.action('Open an official link');
  }

  /** How fast the first page was, sent once when the site is left or hidden. */
  private watchSpeed(url: string): void {
    // A page opened in a background tab has no useful timing.
    if (document.visibilityState !== 'visible' || typeof PerformanceObserver === 'undefined') return;
    const speed: Speed = {};
    const here = () => this.url === url; // later pages load differently and are not mixed in
    const watch = (type: string, each: (e: PerformanceEntry) => void, options = {}) => {
      try {
        new PerformanceObserver((list) => { if (here()) list.getEntries().forEach(each); }).observe({ type, buffered: true, ...options });
      } catch { /* this browser does not measure it */ }
    };
    watch('paint', (e) => { if (e.name === 'first-contentful-paint') speed.fcp = Math.round(e.startTime); });
    watch('largest-contentful-paint', (e) => { speed.lcp = Math.round(e.startTime); });
    watch('event', (e) => {
      if ((e as PerformanceEntry & { interactionId?: number }).interactionId) speed.inp = Math.max(speed.inp ?? 0, Math.round(e.duration));
    }, { durationThreshold: 40 });
    // Layout shift is the worst burst: shifts less than 1 s apart, 5 s at most.
    let burst = 0, start = 0, last = 0;
    watch('layout-shift', (entry) => {
      const e = entry as PerformanceEntry & { value: number; hadRecentInput: boolean };
      if (e.hadRecentInput) return;
      if (!burst || e.startTime - last > 1000 || e.startTime - start > 5000) { burst = 0; start = e.startTime; }
      last = e.startTime;
      burst += e.value;
      speed.cls = Math.max(speed.cls ?? 0, Math.round(burst * 1e4) / 1e4);
    });
    const leave = () => {
      if (document.visibilityState !== 'hidden') return;
      document.removeEventListener('visibilitychange', leave);
      if (speed.fcp === undefined) return;
      const ttfb = Math.round(navigation()?.responseStart ?? 0);
      this.send('performance', { url, ...speed, ...(ttfb ? { ttfb } : {}) });
    };
    document.addEventListener('visibilitychange', leave);
  }

  private send(type: 'event' | 'performance', details: Speed & { url: string; name?: string; referrer?: string }): void {
    this.post(type, { hostname: STATS_HOST, ...(this.returning ? { tag: this.returning } : {}), ...details });
  }

  private post(type: string, details: object): void {
    if (this.quiet || optedOut()) return;
    const body = JSON.stringify({
      type,
      payload: { website: STATS_SITE, language: this.i18n.lang(), screen: `${screen.width}x${screen.height}`, ...details },
    });
    this.answered = fetch(STATS_URL, {
      method: 'POST', body, credentials: 'omit', referrerPolicy: 'no-referrer', keepalive: true,
      headers: { 'Content-Type': 'application/json', ...(this.visit ? { 'x-umami-cache': this.visit } : {}) },
    })
      .then((r) => r.json())
      .then((r: { cache?: unknown }) => { if (typeof r?.cache === 'string') this.visit = r.cache; })
      .catch(() => {});
  }
}

const navigation = () => performance.getEntriesByType?.('navigation')[0] as PerformanceNavigationTiming | undefined;

/** The search of the address the visitor opened, before the router redirected it. */
function landingSearch(): string {
  try {
    return new URL(navigation()!.name).search;
  } catch {
    return location.search;
  }
}
