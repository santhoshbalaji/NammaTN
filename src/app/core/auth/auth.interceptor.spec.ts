import { TestBed } from '@angular/core/testing';
import { HttpClient, provideHttpClient, withInterceptors, withXhr } from '@angular/common/http';
import { HttpTestingController, provideHttpClientTesting } from '@angular/common/http/testing';
import { of, throwError } from 'rxjs';
import { describe, it, expect, beforeEach, afterEach, vi } from 'vitest';

import { authInterceptor } from './auth.interceptor';
import { AuthService } from './auth.service';
import { environment } from '../../../environments/environment';

/**
 * The interceptor's job under test: a single 401 on an API request triggers
 * exactly one silent refresh (handled by AuthService) and then replays the
 * original request — provided a session exists. We stub AuthService so no real
 * HTTP `/auth/refresh` is made; the refresh is observed via the spy, and the
 * replay via a second HttpTestingController expectation.
 */
describe('authInterceptor — single-flight token refresh', () => {
  const API = `${environment.apiUrl}/issues`;

  let http: HttpClient;
  let httpMock: HttpTestingController;
  let auth: {
    isAuthenticated: ReturnType<typeof vi.fn>;
    refreshSession: ReturnType<typeof vi.fn>;
    logout: ReturnType<typeof vi.fn>;
  };

  beforeEach(() => {
    auth = {
      isAuthenticated: vi.fn().mockReturnValue(true),
      refreshSession: vi.fn().mockReturnValue(of({ id: 'u1' })),
      logout: vi.fn().mockReturnValue(of(undefined)),
    };

    TestBed.configureTestingModule({
      providers: [
        provideHttpClient(withXhr(), withInterceptors([authInterceptor])),
        provideHttpClientTesting(),
        { provide: AuthService, useValue: auth },
      ],
    });

    http = TestBed.inject(HttpClient);
    httpMock = TestBed.inject(HttpTestingController);
  });

  afterEach(() => {
    httpMock.verify();
  });

  it('refreshes once on a 401 and replays the original request', () => {
    let result: unknown;
    http.get(API).subscribe((r) => (result = r));

    // First attempt → 401.
    const first = httpMock.expectOne(API);
    expect(first.request.headers.get('X-Client-Type')).toBe('web');
    first.flush({ error: 'unauthorized' }, { status: 401, statusText: 'Unauthorized' });

    // Exactly one refresh attempt.
    expect(auth.refreshSession).toHaveBeenCalledTimes(1);

    // The replayed request succeeds and is delivered to the original caller.
    const replay = httpMock.expectOne(API);
    expect(replay.request.headers.get('X-Client-Version')).toBeTruthy();
    replay.flush([{ id: 7 }]);

    expect(result).toEqual([{ id: 7 }]);
    expect(auth.logout).not.toHaveBeenCalled();
  });

  it('does NOT refresh for anonymous visitors (no session) — the 401 propagates', () => {
    auth.isAuthenticated.mockReturnValue(false);

    let errored = false;
    http.get(API).subscribe({ error: () => (errored = true) });

    httpMock.expectOne(API).flush({ error: 'unauthorized' }, { status: 401, statusText: 'Unauthorized' });

    expect(auth.refreshSession).not.toHaveBeenCalled();
    expect(errored).toBe(true);
  });

  it('does NOT refresh on the /auth/refresh endpoint itself (no loop)', () => {
    let errored = false;
    http.post(`${environment.apiUrl}/auth/refresh`, {}).subscribe({ error: () => (errored = true) });

    httpMock
      .expectOne(`${environment.apiUrl}/auth/refresh`)
      .flush({ error: 'unauthorized' }, { status: 401, statusText: 'Unauthorized' });

    expect(auth.refreshSession).not.toHaveBeenCalled();
    expect(errored).toBe(true);
  });

  it('logs out and propagates when the refresh itself fails', () => {
    auth.refreshSession.mockReturnValue(
      throwError(() => ({ status: 401, statusText: 'Unauthorized' }))
    );

    let errored = false;
    http.get(API).subscribe({ error: () => (errored = true) });

    httpMock.expectOne(API).flush({ error: 'unauthorized' }, { status: 401, statusText: 'Unauthorized' });

    expect(auth.refreshSession).toHaveBeenCalledTimes(1);
    expect(auth.logout).toHaveBeenCalledTimes(1);
    expect(errored).toBe(true);
  });
});
