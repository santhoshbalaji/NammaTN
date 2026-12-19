import { DOCUMENT, isPlatformBrowser } from '@angular/common';
import { HttpClient } from '@angular/common/http';
import { Injectable, PLATFORM_ID, computed, inject, signal } from '@angular/core';
import { Observable, catchError, of, tap } from 'rxjs';

import { environment } from '../../../environments/environment';

/** MLA branding shown on a per-constituency portal (mirrors the backend payload). */
export interface TenantMLA {
  name?: string;
  party?: string;
  photoUrl?: string;
  source?: string;
}

/** Headline public issue KPIs for the constituency. */
export interface TenantStats {
  open: number;
  resolved: number;
  total: number;
}

/** The resolved constituency behind a portal subdomain (e.g. perambur.nammatn.in). */
export interface ConstituencyTenant {
  /** assembly_constituencies row id — what issues.ac_id references (issue scoping, ?acId=). */
  id: number;
  /** ECI delimitation number — what the boundary layer keys on (?acNumber=). */
  acNumber: number;
  slug: string;
  name: string;
  nameLocal?: string;
  district?: string;
  districtId?: number;
  reservation: string;
  hasBoundary: boolean;
  /** False for a real seat whose portal an admin hasn't turned on yet — the host
   *  resolves but renders a branded "coming soon" instead of the full portal. */
  enabled: boolean;
  mla: TenantMLA;
  stats: TenantStats;
}

/** One live constituency portal, for the scope switcher / directory. */
export interface PortalDirectoryItem {
  acNumber: number;
  slug: string;
  name: string;
  district?: string;
}

/**
 * Host labels that are the apex app or infrastructure — never a constituency
 * portal. A subdomain matching one of these resolves to the normal app.
 */
const RESERVED_LABELS = new Set([
  'www',
  'app',
  'api',
  'media',
  'staging',
  'stage',
  'admin',
  'nammatn',
  'localhost',
]);

/**
 * Resolves the current host to a constituency "tenant" so per-constituency
 * portals can be served from subdomains (perambur.nammatn.in) off the shared
 * backend. Loaded once at startup (app initializer) so the tenant is known
 * before the router first resolves — the portal route matches on it.
 *
 * `tenant()` is:
 *   - `null`          → apex/dev host, render the normal statewide app
 *   - `'not-found'`   → a subdomain that didn't resolve to a live AC
 *   - ConstituencyTenant → a live per-constituency portal
 */
@Injectable({ providedIn: 'root' })
export class TenantService {
  private readonly http = inject(HttpClient);
  private readonly doc = inject(DOCUMENT);
  private readonly isBrowser = isPlatformBrowser(inject(PLATFORM_ID));

  private readonly tenantSignal = signal<ConstituencyTenant | 'not-found' | null>(null);
  readonly tenant = this.tenantSignal.asReadonly();

  /** The resolved constituency, or null (both apex and 'not-found' collapse to null). */
  readonly constituency = computed<ConstituencyTenant | null>(() => {
    const t = this.tenantSignal();
    return t && t !== 'not-found' ? t : null;
  });

  /** The resolved constituency ONLY when its portal is enabled (the live portal). */
  readonly liveConstituency = computed<ConstituencyTenant | null>(() => {
    const c = this.constituency();
    return c && c.enabled ? c : null;
  });

  /** True when the host resolved to a real seat whose portal isn't enabled yet. */
  readonly comingSoon = computed(() => {
    const c = this.constituency();
    return !!c && !c.enabled;
  });

  /** True on any portal host (resolved or not) — switches the app into portal chrome. */
  readonly isPortalHost = computed(() => this.tenantSignal() !== null);

  /** The live (admin-enabled) constituency portals — for the scope switcher. */
  listEnabledPortals(): Observable<PortalDirectoryItem[]> {
    return this.http
      .get<PortalDirectoryItem[]>(`${environment.apiUrl}/constituency-portals`)
      .pipe(catchError(() => of([] as PortalDirectoryItem[])));
  }

  /** Apex domain for the current host — strips a portal subdomain (perambur.nammatn.in → nammatn.in). */
  private apexHost(host: string): string {
    const labels = host.split('.');
    if (labels.length >= 3 && !RESERVED_LABELS.has(labels[0])) return labels.slice(1).join('.');
    return host;
  }

  /** Absolute URL for the statewide app (apex). Dev: drops the ?portal= override. */
  statewideUrl(): string {
    const loc = this.doc.defaultView?.location;
    if (!loc) return 'https://nammatn.in/';
    if (!environment.production) {
      const u = new URL(loc.href);
      u.searchParams.delete('portal');
      u.pathname = '/';
      u.hash = '';
      return u.toString();
    }
    return `${loc.protocol}//${this.apexHost(loc.hostname)}/`;
  }

  /** Absolute URL for a constituency portal by slug. Dev: sets the ?portal= override. */
  portalUrl(slug: string): string {
    const loc = this.doc.defaultView?.location;
    if (!loc) return `https://${slug}.nammatn.in/`;
    if (!environment.production) {
      const u = new URL(loc.href);
      u.searchParams.set('portal', slug);
      u.pathname = '/';
      u.hash = '';
      return u.toString();
    }
    return `${loc.protocol}//${slug}.${this.apexHost(loc.hostname)}/`;
  }

  /**
   * Resolve the tenant from the host once at startup. Never rejects: a failed
   * lookup on a subdomain becomes 'not-found' (portal chrome, "not available"),
   * and the apex host stays the normal app.
   */
  load(): Observable<unknown> {
    // Server-side (prerender): no host tenancy, no backend — the apex app is
    // prerendered and the client re-resolves the tenant on hydration.
    if (!this.isBrowser) return of(null);
    const slug = this.slugFromHost();
    if (!slug) {
      this.tenantSignal.set(null);
      return of(null);
    }
    return this.http
      .get<ConstituencyTenant>(`${environment.apiUrl}/constituency-portal/${encodeURIComponent(slug)}`)
      .pipe(
        tap((t) => this.tenantSignal.set(t)),
        catchError(() => {
          this.tenantSignal.set('not-found');
          return of(null);
        })
      );
  }

  /** Candidate constituency slug from the current host, or null for apex/dev. */
  private slugFromHost(): string | null {
    const loc = this.doc.defaultView?.location;
    const host = (loc?.hostname ?? '').toLowerCase();
    if (!host) return null;

    // Local/dev aid (never in production): ?portal=perambur forces a tenant on a
    // plain host like localhost:4200, since local dev has no wildcard DNS.
    if (!environment.production) {
      const override = this.overrideSlug(loc?.search ?? '');
      if (override) return override;
    }

    // A raw IP host (127.0.0.1, an IPv6 literal, direct-IP or health-check
    // access) has no subdomain — its dotted octets are not a slug.
    if (/^\d+\.\d+\.\d+\.\d+$/.test(host) || host.includes(':')) return null;

    const labels = host.split('.');
    // Dev: perambur.localhost → ['perambur','localhost'].
    if (host.endsWith('.localhost')) {
      return labels.length >= 2 && !RESERVED_LABELS.has(labels[0]) ? labels[0] : null;
    }
    // Prod: need a real subdomain — perambur.nammatn.in → 3+ labels. The apex
    // (nammatn.in) or a bare host is the normal app.
    if (labels.length < 3) return null;
    const label = labels[0];
    return RESERVED_LABELS.has(label) ? null : label;
  }

  private overrideSlug(search: string): string | null {
    try {
      const p = new URLSearchParams(search).get('portal');
      return p ? p.toLowerCase().trim() || null : null;
    } catch {
      return null;
    }
  }
}
