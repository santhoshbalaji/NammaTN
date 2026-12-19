import {
  ApplicationConfig,
  ErrorHandler,
  PLATFORM_ID,
  inject,
  isDevMode,
  provideAppInitializer,
  provideBrowserGlobalErrorListeners,
} from '@angular/core';
import { DOCUMENT, isPlatformBrowser } from '@angular/common';
import { provideServiceWorker } from '@angular/service-worker';
import { provideHttpClient, withInterceptors, withXhr } from '@angular/common/http';
import {
  RouterStateSnapshot,
  TitleStrategy,
  provideRouter,
  withInMemoryScrolling,
  withNavigationErrorHandler,
} from '@angular/router';
import { Title, provideClientHydration, withNoIncrementalHydration } from '@angular/platform-browser';
import { Injectable } from '@angular/core';
import { firstValueFrom } from 'rxjs';

import { routes } from './app.routes';
import { authInterceptor } from './core/auth/auth.interceptor';
import { GlobalErrorHandler } from './core/error/global-error-handler';
import { AuthService } from './core/auth/auth.service';
import { AppConfigService } from './core/config/app-config.service';
import { TenantService } from './core/tenant/tenant.service';
import { I18nService } from './core/i18n/i18n.service';
import { MetaService } from './core/meta/meta.service';
import { chunkLoadNavigationErrorHandler, initChunkRecovery } from './core/pwa/chunk-recovery';
import { environment } from '../environments/environment';

/** "Citizen issues · NammaTN" in tabs/history instead of a wall of "NammaTN". */
@Injectable({ providedIn: 'root' })
class NammaTitleStrategy extends TitleStrategy {
  private readonly title = inject(Title);
  private readonly doc = inject(DOCUMENT);
  private readonly isBrowser = isPlatformBrowser(inject(PLATFORM_ID));
  private readonly i18n = inject(I18nService);
  override updateTitle(snapshot: RouterStateSnapshot): void {
    const raw = this.buildTitle(snapshot);
    // Route titles are plain English keys; run them through the same dictionary so
    // the browser tab + screen-reader route announcer follow the language toggle.
    const t = raw ? this.i18n.t(raw) : raw;
    const full = t ? `${t} · NammaTN` : 'NammaTN';
    this.title.setTitle(full);
    // Announce the new page to screen readers on SPA navigation (WCAG): single-
    // page apps don't fire a native page-load announcement, so we write the page
    // name into a polite live region the shell renders.
    if (this.isBrowser) {
      const el = this.doc.getElementById('route-announcer');
      if (el) el.textContent = t || 'NammaTN';
    }
  }
}

export const appConfig: ApplicationConfig = {
  providers: [
    provideBrowserGlobalErrorListeners(),
    { provide: ErrorHandler, useClass: GlobalErrorHandler },
    // anchorScrolling lets fragment links (e.g. /profile#privacy from the privacy
    // policy) jump to in-page anchors; scrollPositionRestoration keeps back/forward
    // returning to the prior scroll spot.
    provideRouter(
      routes,
      withInMemoryScrolling({ anchorScrolling: 'enabled', scrollPositionRestoration: 'enabled' }),
      // A lazy route whose content-hashed chunk vanished on a deploy fails the
      // navigation; reload onto fresh HTML instead of silently freezing the app.
      withNavigationErrorHandler(chunkLoadNavigationErrorHandler),
    ),
    { provide: TitleStrategy, useClass: NammaTitleStrategy },
    provideHttpClient(withXhr(), withInterceptors([authInterceptor])),
    // Resolve the constituency tenant from the host before the app renders, so
    // the portal route (canMatch) matches on the first navigation for a
    // per-constituency subdomain (e.g. perambur.nammatn.in). Never blocks.
    provideAppInitializer(() => firstValueFrom(inject(TenantService).load())),
    // Hydrate the auth session from the httpOnly cookie before the app renders,
    // so route guards see an accurate auth state on first paint.
    provideAppInitializer(() => firstValueFrom(inject(AuthService).loadSession())),
    // Load the backend app-config (feature flags + version policy) before first
    // paint so flag-gated UI renders correctly. Never blocks: load() can't reject.
    provideAppInitializer(() => firstValueFrom(inject(AppConfigService).load())),
    // Tamil readers (saved choice or ?lang=ta): load the lazy Tamil dictionary
    // chunk before the first render, so the first paint is already Tamil. A no-op
    // for English and under SSR/prerender (always English). Never rejects.
    provideAppInitializer(() => inject(I18nService).ready()),
    // PWA: offline app shell + cached reference data for flaky mobile networks.
    provideServiceWorker('ngsw-worker.js', {
      enabled: !isDevMode(),
      registrationStrategy: 'registerWhenStable:30000',
    }),
    // Recover service-worker clients stranded on a stale build (dead-chunk
    // imports) and pick up new deploys once the tab is backgrounded.
    provideAppInitializer(initChunkRecovery),
    // Instantiate MetaService before the first navigation so its per-route
    // reset (canonical, description, robots) covers the very first page too.
    provideAppInitializer(() => { inject(MetaService); }),
    // Development uses the client-only dev server and has no serialized SSR
    // state to hydrate. Production is statically prerendered, so hydration is
    // enabled there only. No withEventReplay(): it injects an inline bootstrap
    // <script> that the strict CSP blocks on the static prerender.
    ...(environment.production ? [provideClientHydration(withNoIncrementalHydration())] : []),
  ],
};
