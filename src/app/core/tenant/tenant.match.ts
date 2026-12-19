import { DOCUMENT, isPlatformBrowser } from '@angular/common';
import { PLATFORM_ID, inject } from '@angular/core';
import { CanActivateFn, CanMatchFn } from '@angular/router';

import { TenantService } from './tenant.service';

/**
 * Matches a portal subdomain that resolved to a LIVE (admin-enabled) constituency
 * (e.g. perambur.nammatn.in) — the router then serves the white-label
 * ConstituencyPortalShell instead of the statewide app. On the apex host this
 * returns false, so the normal ShellComponent route matches as before.
 *
 * Runs before landingGuard, so it pre-empts the anonymous → /welcome redirect
 * for portal hosts.
 */
export const portalResolvedMatch: CanMatchFn = () => !!inject(TenantService).liveConstituency();

/**
 * Matches a real seat whose portal an admin hasn't enabled yet — the router shows
 * a branded "coming soon" page (with the seat's name/MLA) instead of the app.
 */
export const portalComingSoonMatch: CanMatchFn = () => inject(TenantService).comingSoon();

/**
 * Matches a portal subdomain that did NOT resolve to a constituency (unknown
 * slug) — the router shows a small "portal not available" page instead of the
 * statewide app.
 */
export const portalNotFoundMatch: CanMatchFn = () => inject(TenantService).tenant() === 'not-found';

/**
 * On a live portal, any path the portal itself doesn't serve (statewide pages
 * linked from portal content — /departments/…, /assemblies/…, /government/… —
 * or a staff landing like /rep, /department-portal) continues on the statewide
 * app at the same path instead of dead-ending. The session cookie is shared
 * across nammatn.in subdomains. Server-side (no navigation possible) it lets the
 * not-found page render.
 */
export const portalToStatewideGuard: CanActivateFn = (_route, state) => {
  if (!isPlatformBrowser(inject(PLATFORM_ID))) return true;
  const loc = inject(DOCUMENT).defaultView?.location;
  const base = inject(TenantService).statewideUrl().replace(/\/$/, '');
  // Never redirect a host to itself (would reload forever): show not-found.
  if (!loc || !base || new URL(base).origin === loc.origin) return true;
  loc.replace(base + state.url);
  return false;
};
