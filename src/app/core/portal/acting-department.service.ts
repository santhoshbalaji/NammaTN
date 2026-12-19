import { Injectable, signal } from '@angular/core';

/**
 * Holds the `?department=<slug>` a signed-in admin (with no real official
 * assignment) is "acting as" while inside the generic Department Portal
 * (`/department-portal?department=<slug>` — see `resolvePortalForDepartment`
 * in `portal-modules.ts`). Set once, from the route's query param, by
 * `DepartmentPortalShellComponent`; every `/official/*` and `/portal/*` API
 * call reads it back (via `OfficialService`/`PortalService`) and appends
 * `department=<slug>` to the request so the backend's admin-scoping (which
 * fails closed without it) has something to narrow on.
 *
 * A REAL official never sets this — their scope comes from their persisted
 * assignment(s), and the API services only append the param when the caller
 * additionally holds the `admin` role (checked by the caller, not here), so
 * an official is never affected even if this happened to be set.
 */
@Injectable({ providedIn: 'root' })
export class ActingDepartmentService {
  private readonly _slug = signal<string | null>(null);

  /** The department slug the admin is currently acting as, or `null` when
   *  the caller is a real official / hasn't picked one. */
  readonly slug = this._slug.asReadonly();

  set(slug: string | null): void {
    this._slug.set(slug?.trim() || null);
  }

  clear(): void {
    this._slug.set(null);
  }
}
