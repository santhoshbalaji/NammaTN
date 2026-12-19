import { HttpClient } from '@angular/common/http';
import { Injectable, PLATFORM_ID, computed, inject, signal } from '@angular/core';
import { DOCUMENT, isPlatformBrowser } from '@angular/common';
import { Router } from '@angular/router';
import { Observable, catchError, map, of, tap } from 'rxjs';
import { environment } from '../../../environments/environment';
import { LoginRequest, User } from './auth.models';
import { WebPushService } from '../push/web-push.service';

// Non-sensitive hint that a session *may* exist, so anonymous visitors don't
// trigger a /auth/me probe on every page load. The real credentials live in
// httpOnly cookies that JavaScript cannot read; this flag is not a credential
// and is safe to expose to script.
const SESSION_HINT_KEY = 'tn_session';

@Injectable({ providedIn: 'root' })
export class AuthService {
  private readonly http = inject(HttpClient);
  private readonly router = inject(Router);
  private readonly isBrowser = isPlatformBrowser(inject(PLATFORM_ID));
  private readonly webPush = inject(WebPushService);
  private readonly doc = inject(DOCUMENT);

  private readonly userSignal = signal<User | null>(null);
  private readonly initializedSignal = signal(false);

  readonly user = this.userSignal.asReadonly();
  /** True once the initial startup session probe has completed. */
  readonly initialized = this.initializedSignal.asReadonly();
  readonly isAuthenticated = computed(() => !!this.userSignal());
  readonly roles = computed(() => this.userSignal()?.roles ?? []);

  /**
   * Hydrate the session at app startup. Tokens are httpOnly cookies the SPA
   * cannot read, so we ask the server who we are. If the access cookie has
   * expired we try a silent refresh before giving up. Skipped entirely when no
   * session hint is present (the common anonymous case).
   */
  loadSession(): Observable<User | null> {
    // Under SSR/prerender there is no browser session and no cookies to send —
    // render anonymous and let the client re-hydrate after bootstrap.
    if (!this.isBrowser || !this.hasSessionHint()) {
      this.initializedSignal.set(true);
      return of(null);
    }
    return this.http.get<User>(`${environment.apiUrl}/auth/me`).pipe(
      catchError(() => this.http.post<User>(`${environment.apiUrl}/auth/refresh`, {})),
      catchError(() => of(null)),
      tap((user) => {
        this.setSession(user);
        this.initializedSignal.set(true);
      })
    );
  }

  login(payload: LoginRequest): Observable<User> {
    return this.http
      .post<User>(`${environment.apiUrl}/auth/login`, payload)
      .pipe(tap((user) => this.setSession(user)));
  }

  // acId (optional) is the constituency the user is signing in from on a portal
  // subdomain — the backend adopts it as their home seat if they have none yet.
  googleSignIn(idToken: string, acId?: number | null): Observable<User> {
    return this.http
      .post<User>(`${environment.apiUrl}/auth/google`, { idToken, acId: acId ?? undefined })
      .pipe(tap((user) => this.setSession(user)));
  }

  appleSignIn(identityToken: string, rawNonce: string, fullName?: string, acId?: number | null): Observable<User> {
    // The backend reads the email from the verified token; the web client supplies
    // the raw nonce (replay guard) and the full name (first authorization only).
    // No X-Client-Type header → the server sets httpOnly cookies, like Google.
    return this.http
      .post<User>(`${environment.apiUrl}/auth/apple`, { identityToken, rawNonce, fullName, acId: acId ?? undefined })
      .pipe(tap((user) => this.setSession(user)));
  }

  logout(): Observable<void> {
    return this.http.post<{ ok: boolean }>(`${environment.apiUrl}/auth/logout`, {}).pipe(
      catchError(() => of({ ok: true })),
      tap(() => {
        this.setSession(null);
        // After logout the user is anonymous — return them to the public landing.
        void this.router.navigate(['/welcome']);
      }),
      map(() => undefined)
    );
  }

  fetchMe(): Observable<User> {
    return this.http
      .get<User>(`${environment.apiUrl}/auth/me`)
      .pipe(tap((user) => this.setSession(user)));
  }

  /** Exchange the refresh cookie for a fresh access cookie. */
  refreshSession(): Observable<User> {
    return this.http
      .post<User>(`${environment.apiUrl}/auth/refresh`, {})
      .pipe(tap((user) => this.setSession(user)));
  }

  hasRole(role: string): boolean {
    return this.roles().includes(role);
  }

  hasAnyRole(roles: string[]): boolean {
    return roles.some((role) => this.hasRole(role));
  }

  /** True when the user holds any workspace role — i.e. they have a "front door"
   *  other than the citizen home (used to offer a "Citizen view" switch). */
  readonly hasWorkspace = computed(() =>
    this.hasAnyRole(['official', 'representative', 'hospital_manager', 'finance'])
  );

  /**
   * Where a freshly signed-in user should land when no explicit returnUrl was
   * carried in: their role workspace if they have one, otherwise the citizen
   * home. Admins keep the citizen home — their tools live in the sidebar's
   * Administration section, and they usually browse as citizens. A deep-linked
   * returnUrl always wins over this default (handled by the callers).
   */
  defaultLanding(): string {
    // Health-tier staff — including a health-department official (who is granted
    // health_dept) — land on the Health Portal, ahead of the generic official desk.
    if (this.hasAnyRole(['health_dept', 'health_district', 'hospital_manager'])) return '/health-portal';
    // A department lead with a STANDALONE portal holds BOTH that portal's role
    // and the generic 'official' role, so the portal role must be checked first
    // (else the 'official' branch below sends them to the generic desk).
    if (this.hasRole('energy')) return '/energy-portal';
    if (this.hasRole('finance')) return '/finance-portal';
    // A 'home' (Police portal) lead holds both 'police' and 'official'. A plain
    // police officer (no 'official') is intentionally NOT sent here — they keep
    // the citizen home and reach the portal via /portal — so this is gated on
    // holding 'official' too, which only a provisioned home lead does.
    if (this.hasRole('police') && this.hasRole('official')) return '/police-portal';
    if (this.hasRole('official')) return '/department-portal';
    if (this.hasRole('representative')) return '/rep';
    return '/';
  }

  /**
   * Drop the local session without calling the logout endpoint — used after an
   * account-erasure (`DELETE /me`), where the server-side session is already
   * gone and there is nothing to log out of. Clears the in-memory user and the
   * non-sensitive session hint so guards immediately treat the visitor as
   * anonymous.
   */
  clearLocalSession(): void {
    this.setSession(null);
  }

  /**
   * True when a session might exist, so `loadSession` should ask the server.
   *
   * The cookie hint is authoritative because it is scoped to COOKIE_DOMAIN and
   * therefore travels across the apex and every `<seat>.nammatn.in` portal,
   * exactly like the session cookies it accompanies. localStorage is per-ORIGIN
   * and cannot do that — relying on it alone left a user who signed in on one
   * host rendered as a guest on the others. It stays as a fallback so sessions
   * created before the hint cookie existed still hydrate.
   */
  private hasSessionHint(): boolean {
    const fromCookie = this.doc.cookie
      ?.split(';')
      .some((c) => c.trim().startsWith(`${SESSION_HINT_KEY}=`) && !c.trim().endsWith('='));
    return !!fromCookie || !!localStorage.getItem(SESSION_HINT_KEY);
  }

  private setSession(user: User | null): void {
    this.userSignal.set(user);
    if (!this.isBrowser) return; // no localStorage / push under SSR
    if (user) {
      localStorage.setItem(SESSION_HINT_KEY, '1');
      // Re-register this browser for web push if the user already granted it
      // (no prompt). Inert until a Firebase web config + VAPID key are set.
      void this.webPush.syncIfGranted();
    } else {
      localStorage.removeItem(SESSION_HINT_KEY);
      void this.webPush.unregister();
    }
  }
}
