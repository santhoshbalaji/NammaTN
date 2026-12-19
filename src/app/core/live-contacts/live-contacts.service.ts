import { HttpClient } from '@angular/common/http';
import { Injectable, PLATFORM_ID, Signal, computed, inject, signal } from '@angular/core';
import { isPlatformBrowser } from '@angular/common';
import { environment } from '../../../environments/environment';
import type { LiveContact, LiveContacts } from '../api/generated/models';

export type { LiveContact, LiveContacts };

/** Official source pages (used for link-outs when no live data exists). */
export const OFFICIAL_CONTACT_PAGES = {
  // The public "District / City Offices" contact page (the portal's own
  // tables of office landlines and role mailboxes).
  police: 'https://www.police.tn.gov.in/citizenportal/contact-us/dist',
  collectors: 'https://www.tn.gov.in/district_collector.php',
  secretaries: 'https://www.tn.gov.in/secret_to_govt.php',
  hods: 'https://www.tn.gov.in/cont_dir_All_hod_list.php',
  // tn.gov.in/minister_list.php lists no phone/email; the Assembly members
  // roster publishes each MLA's (ministers are MLAs) official email.
  ministers: 'https://assembly.tn.gov.in/17thassembly_members.php',
} as const;

export type LiveContactsStatus = 'idle' | 'loading' | 'ready' | 'error';

// Mirrors backend/internal/livecontacts NameKey / ContactKey so client-side
// lookups match the server's `key` field.
const HONORIFIC_RE = /\b(dr|thiru|thirumathi|tmt|selvi|kumari|mr|mrs|ms|er|prof|sri|smt|shri)\b\.?/gi;
const CADRE_RE = /\b(i\.?\s?a\.?\s?s|i\.?\s?p\.?\s?s|i\.?\s?f\.?\s?s)\b\.?/gi;

/** Normalises a name: honorifics/cadre dropped, punctuation, case and token order ignored. */
export function nameKey(name: string | null | undefined): string {
  const s = (name ?? '').replace(CADRE_RE, ' ').replace(HONORIFIC_RE, ' ');
  return s
    .toLowerCase()
    .replace(/[^a-z0-9]+/g, ' ')
    .trim()
    .split(/\s+/)
    .filter(Boolean)
    .sort()
    .join('');
}

export function normalizeKey(s: string | null | undefined): string {
  return (s ?? '').toLowerCase().replace(/[^a-z0-9]+/g, '');
}

export function contactKey(name: string | null | undefined, designation: string | null | undefined): string {
  return nameKey(name) + '|' + normalizeKey(designation);
}

/**
 * One context's live contacts (a police unit, a district's collector, a
 * department). Read it from templates: `set.find(name, designation)` and the
 * status/result signals are reactive.
 */
export class LiveContactSet {
  private readonly _status = signal<LiveContactsStatus>('idle');
  private readonly _result = signal<LiveContacts | null>(null);
  readonly status: Signal<LiveContactsStatus> = this._status.asReadonly();
  readonly result: Signal<LiveContacts | null> = this._result.asReadonly();
  readonly contacts = computed(() => this._result()?.contacts ?? []);
  private readonly byKey = computed(() => {
    const m = new Map<string, LiveContact>();
    for (const c of this.contacts()) if (!m.has(c.key)) m.set(c.key, c);
    return m;
  });
  private readonly byName = computed(() => {
    const m = new Map<string, LiveContact[]>();
    for (const c of this.contacts()) {
      const k = nameKey(c.name);
      if (!k) continue;
      const list = m.get(k) ?? [];
      list.push(c);
      m.set(k, list);
    }
    return m;
  });

  private readonly byPost = computed(() => {
    const m = new Map<string, LiveContact[]>();
    for (const c of this.contacts()) {
      const k = normalizeKey(c.designation);
      if (!k) continue;
      const list = m.get(k) ?? [];
      list.push(c);
      m.set(k, list);
    }
    return m;
  });

  /**
   * `fallbackUrl` is the official page to link to when nothing live is
   * available. `matchSolePost`: when the name doesn't match, use the contact
   * of a post the source lists exactly once (a district's SP, a city's
   * Commissioner). Police sources publish per-post office lines and role
   * mailboxes, so the post's contact is right even when the two sources spell
   * the holder differently. Never for person-keyed sources.
   */
  constructor(
    readonly fallbackUrl: string,
    private readonly matchSolePost = false,
  ) {}

  /** @internal */ setLoading() { this._status.set('loading'); }
  /** @internal */ setResult(r: LiveContacts) { this._result.set(r); this._status.set('ready'); }
  /** @internal */ setError() { this._status.set('error'); }

  /**
   * The live contact for an official: exact name + designation first, then a
   * name-only match when it is unambiguous (same person, one phone/email).
   */
  find(name: string | null | undefined, designation?: string | null): LiveContact | undefined {
    if (!nameKey(name)) return undefined;
    const exact = this.byKey().get(contactKey(name, designation));
    if (exact) return exact;
    const list = this.byName().get(nameKey(name));
    if (list?.length) {
      const first = list[0];
      const unambiguous = list.every((c) => c.phone === first.phone && c.email === first.email);
      return unambiguous ? first : undefined;
    }
    if (this.matchSolePost && designation) {
      const holders = this.byPost().get(normalizeKey(designation));
      if (holders?.length === 1) return holders[0];
    }
    return undefined;
  }

  /** The source page to cite / link (live result's, else the fallback). */
  readonly sourceUrl = computed(() => this._result()?.sourceUrl || this.fallbackUrl);
}

/**
 * Fetches official phone numbers / emails live from the government source via
 * the backend (`/contacts/*`). Nothing is stored; the backend caches in memory.
 * Fetching only happens in the browser (never during SSR / prerender), and
 * each context is fetched once per page session.
 */
@Injectable({ providedIn: 'root' })
export class LiveContactsService {
  private readonly http = inject(HttpClient);
  private readonly isBrowser = isPlatformBrowser(inject(PLATFORM_ID));
  private readonly base = `${environment.apiUrl}/contacts`;
  private readonly sets = new Map<string, { set: LiveContactSet; at: number }>();
  /** Client-side reuse window; the server's own cache is longer (6h). */
  private static readonly CLIENT_TTL_MS = 30 * 60 * 1000;

  policeUnit(unitId: number | null | undefined): LiveContactSet {
    return this.load(unitId ? `/police-units/${unitId}` : '', OFFICIAL_CONTACT_PAGES.police, true);
  }

  collector(districtId: number | null | undefined): LiveContactSet {
    return this.load(districtId ? `/collectors/${districtId}` : '', OFFICIAL_CONTACT_PAGES.collectors);
  }

  department(slug: string | null | undefined): LiveContactSet {
    return this.load(slug ? `/departments/${encodeURIComponent(slug)}` : '', OFFICIAL_CONTACT_PAGES.secretaries);
  }

  private load(path: string, fallbackUrl: string, matchSolePost = false): LiveContactSet {
    const cacheKey = path || `none:${fallbackUrl}`;
    const existing = this.sets.get(cacheKey);
    if (existing && Date.now() - existing.at < LiveContactsService.CLIENT_TTL_MS) return existing.set;
    const set = new LiveContactSet(fallbackUrl, matchSolePost);
    this.sets.set(cacheKey, { set, at: Date.now() });
    if (!path || !this.isBrowser) return set;
    set.setLoading();
    this.http.get<LiveContacts>(`${this.base}${path}`).subscribe({
      next: (r) => {
        set.setResult({ ...r, contacts: r?.contacts ?? [] });
        // Nothing ever fetched (source down): show the fallback now, but don't
        // reuse this empty answer — retry on the next visit.
        if (!r?.fetchedAt) this.sets.delete(cacheKey);
      },
      error: () => {
        set.setError();
        // A failed fetch should be retryable on the next visit.
        this.sets.delete(cacheKey);
      },
    });
    return set;
  }
}
