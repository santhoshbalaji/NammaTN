import { inject } from '@angular/core';
import { CanActivateFn, Router } from '@angular/router';
import { catchError, map, of } from 'rxjs';
import { AuthService } from './auth.service';

export const authGuard: CanActivateFn = (_route, state) => {
  const auth = inject(AuthService);
  const router = inject(Router);

  if (auth.isAuthenticated()) {
    return true;
  }

  // Session not hydrated yet (deep link before the startup probe finished, or an
  // expired access cookie). Ask the server once; the interceptor handles refresh.
  // On failure, send to login carrying a returnUrl so the user resumes where they
  // were headed (e.g. /report) after signing in.
  return auth.fetchMe().pipe(
    map(() => true),
    catchError(() => of(router.createUrlTree(['/login'], { queryParams: { returnUrl: state.url } })))
  );
};

// Guests-only routes (login, the public landing). Signed-in users are
// sent to the in-app home hub instead.
export const guestGuard: CanActivateFn = () => {
  const auth = inject(AuthService);
  const router = inject(Router);

  if (!auth.isAuthenticated()) {
    return true;
  }
  return router.createUrlTree(['/']);
};

// The app root ('/') shows the signed-in home hub. Anonymous visitors are routed
// to the public landing page — their front door into the platform.
// Query params ride along so `/?lang=ta` lands on `/welcome?lang=ta` in Tamil.
export const landingGuard: CanActivateFn = (route) => {
  const auth = inject(AuthService);
  const router = inject(Router);

  return auth.isAuthenticated() ? true : router.createUrlTree(['/welcome'], { queryParams: route.queryParams });
};
