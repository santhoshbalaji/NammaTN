import { HttpErrorResponse, HttpInterceptorFn } from '@angular/common/http';
import { inject } from '@angular/core';
import { catchError, switchMap, throwError } from 'rxjs';
import { AuthService } from './auth.service';
import { environment } from '../../../environments/environment';
import { APP_VERSION, CLIENT_TYPE } from '../config/app-version';

let refreshInFlight = false;

export const authInterceptor: HttpInterceptorFn = (req, next) => {
  const auth = inject(AuthService);

  const isAuthEndpoint =
    req.url.includes('/auth/login') ||
    req.url.includes('/auth/register') ||
    req.url.includes('/auth/refresh');

  // External absolute URLs (e.g. the Wikipedia API used by Government sync) must
  // never receive our credentials. Everything else is same-origin API traffic
  // that needs the httpOnly auth cookies attached via withCredentials.
  // `location` is undefined under SSR/prerender — treat absolute URLs as external
  // there too (our own API is reached via the relative `/api/v1` base anyway).
  const origin = typeof location !== 'undefined' ? location.origin : '';
  const isExternal = /^https?:\/\//i.test(req.url) && (!origin || !req.url.startsWith(origin));

  // Same-origin API calls get the client type/version headers so the backend can
  // apply its version policy + feature flags (see AppConfigService). External
  // requests stay untouched.
  const isApi = !isExternal && req.url.includes(environment.apiUrl);

  let apiReq = isExternal ? req : req.clone({ withCredentials: true });
  if (isApi) {
    apiReq = apiReq.clone({
      setHeaders: { 'X-Client-Type': CLIENT_TYPE, 'X-Client-Version': APP_VERSION },
    });
  }

  return next(apiReq).pipe(
    catchError((err: HttpErrorResponse) => {
      // Only attempt a silent refresh when a session actually exists. Anonymous
      // visitors browsing public reference pages must never be bounced to /login
      // by an incidental 401 — let it propagate so the component can render an
      // empty/error state instead.
      if (
        err.status !== 401 ||
        isAuthEndpoint ||
        isExternal ||
        refreshInFlight ||
        !auth.isAuthenticated()
      ) {
        return throwError(() => err);
      }

      refreshInFlight = true;
      return auth.refreshSession().pipe(
        switchMap(() => {
          refreshInFlight = false;
          // Retry the original request; the refreshed access cookie rides along.
          // Re-apply the client headers on the replay.
          return next(
            req.clone({
              withCredentials: true,
              setHeaders: { 'X-Client-Type': CLIENT_TYPE, 'X-Client-Version': APP_VERSION },
            })
          );
        }),
        catchError((refreshErr) => {
          refreshInFlight = false;
          auth.logout().subscribe();
          return throwError(() => refreshErr);
        })
      );
    })
  );
};
