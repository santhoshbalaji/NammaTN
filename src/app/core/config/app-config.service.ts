import { HttpClient, HttpContext, HttpContextToken } from '@angular/common/http';
import { Injectable, PLATFORM_ID, computed, inject, signal } from '@angular/core';
import { isPlatformBrowser } from '@angular/common';
import { Observable, catchError, of, tap } from 'rxjs';
import { environment } from '../../../environments/environment';
import { AppConfig } from '../api/generated/models';
import { Endpoints } from '../api/generated/endpoints';
import { CLIENT_TYPE } from './app-version';

/**
 * Marks the `/app-config` request so the auth interceptor can attach the
 * `X-Client-Type` / `X-Client-Version` headers without parsing every URL. (All
 * API requests get these headers; this token is purely a fast-path signal.)
 */
export const APP_CONFIG_REQUEST = new HttpContextToken<boolean>(() => false);

/**
 * Loads the backend app-config once at startup and exposes feature flags +
 * version policy as signals.
 *
 * The web app is evergreen (always the latest deploy), so `upgradeRequired` is
 * never expected to be true here — but the backend still reports
 * `upgradeAvailable` after a deploy bumps `latestVersion`, which we surface as a
 * soft, dismissible "refresh" banner. Feature flags are real and gate UI (e.g.
 * the Open Data link).
 */
@Injectable({ providedIn: 'root' })
export class AppConfigService {
  private readonly http = inject(HttpClient);
  private readonly isBrowser = isPlatformBrowser(inject(PLATFORM_ID));

  private readonly configSignal = signal<AppConfig | null>(null);
  /** Whether the user has dismissed the "new version available" banner this session. */
  private readonly dismissedSignal = signal(false);

  readonly config = this.configSignal.asReadonly();
  readonly featureFlags = computed(() => this.configSignal()?.featureFlags ?? {});

  /** Show a soft refresh banner when the server reports a newer build and it isn't dismissed. */
  readonly upgradeAvailable = computed(
    () => !!this.configSignal()?.upgradeAvailable && !this.dismissedSignal()
  );

  /**
   * Fetch the app-config at startup. Never rejects — a transient failure just
   * leaves flags empty (features fall back to their default-on/off behaviour),
   * so app bootstrap is never blocked by this call.
   */
  load(): Observable<AppConfig | null> {
    // Skip on the server: there's no backend during prerender, and a hanging
    // request would block route extraction. Flags load on the client instead.
    if (!this.isBrowser) return of(null);
    return this.http
      .get<AppConfig>(`${environment.apiUrl}${Endpoints.getAppConfig.path}`, {
        context: new HttpContext().set(APP_CONFIG_REQUEST, true),
      })
      .pipe(
        tap((cfg) => this.configSignal.set(cfg)),
        catchError(() => of(null))
      );
  }

  /**
   * Read a feature flag. Returns `defaultValue` (default `false`) when the flag
   * is absent — callers pass `true` for features that should stay on if the
   * config never loaded.
   */
  featureFlag(name: string, defaultValue = false): boolean {
    const flags = this.configSignal()?.featureFlags;
    if (!flags || !(name in flags)) return defaultValue;
    return !!flags[name];
  }

  dismissUpgradeBanner(): void {
    this.dismissedSignal.set(true);
  }

  /** Re-export for callers that need the client type without importing the constant. */
  readonly clientType = CLIENT_TYPE;
}
