import { inject } from '@angular/core';
import { CanActivateFn, Router } from '@angular/router';
import { AuthService } from '../auth/auth.service';

// PORTAL_MODULES (./portal-modules.ts) is the canonical map of each portal's
// common-core + department-specific tabs. This guard just routes a signed-in
// staff user to the right portal "front door" by role — see PORTAL_MODULES
// for what they'll find once they land there.

/**
 * One-door smart landing for `/portal`. Signed-in staff with a single,
 * specific role are redirected straight to their standalone portal, exactly
 * as before. A plain admin — the one role that can legitimately act across
 * every department — instead falls through (`true`) to the `/portal`
 * directory component, which lists every department and links each to its
 * resolved portal (see `resolvePortalForDepartment` in `./portal-modules`).
 *
 * Ordering mirrors `AuthService.defaultLanding()`'s role precedence
 * (extended with police and the admin fallback), independent of that method
 * (which drives the post-login redirect and is left untouched):
 *
 *   health_dept / health_district / hospital_manager → /health-portal
 *   police / crime_insights                          → /police-portal
 *   energy                                            → /energy-portal
 *   official                                          → /department-portal
 *   finance                                           → /finance-portal
 *   representative                                    → /rep
 *   admin (none of the above)                         → allow (directory)
 *   otherwise                                         → /
 *
 * `authGuard` must run first on the route so `auth.roles()` is guaranteed to
 * be hydrated before this guard evaluates.
 */
export const portalLandingGuard: CanActivateFn = () => {
  const auth = inject(AuthService);
  const router = inject(Router);

  if (auth.hasAnyRole(['health_dept', 'health_district', 'hospital_manager'])) {
    return router.createUrlTree(['/health-portal']);
  }
  if (auth.hasAnyRole(['police', 'crime_insights'])) {
    return router.createUrlTree(['/police-portal']);
  }
  // A department lead with a standalone portal holds both that portal's role and
  // the generic 'official' role — route them to the specialised portal before the
  // generic official desk. (Police is handled above, ahead of 'official' too.)
  if (auth.hasRole('energy')) {
    return router.createUrlTree(['/energy-portal']);
  }
  if (auth.hasRole('finance')) {
    return router.createUrlTree(['/finance-portal']);
  }
  if (auth.hasRole('official')) {
    return router.createUrlTree(['/department-portal']);
  }
  if (auth.hasRole('representative')) {
    return router.createUrlTree(['/rep']);
  }
  if (auth.hasRole('admin')) {
    // The frontend doesn't know a plain official's department assignments at
    // guard time, so only admin — who can legitimately browse every
    // department — gets the directory; everyone else above already resolved.
    return true;
  }
  return router.createUrlTree(['/']);
};
