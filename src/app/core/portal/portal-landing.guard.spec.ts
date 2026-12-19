import { TestBed } from '@angular/core/testing';
import { Router, provideRouter, UrlTree } from '@angular/router';
import { describe, it, expect, beforeEach } from 'vitest';

import { portalLandingGuard } from './portal-landing.guard';
import { AuthService } from '../auth/auth.service';

/**
 * `/portal`'s one-door smart landing: every specific staff role is bounced
 * straight to its standalone portal (unchanged behavior); only a plain admin
 * falls through (`true`) to the directory component that lists every
 * department (see portal-directory.component.ts).
 */
describe('portalLandingGuard', () => {
  let auth: { hasRole: (role: string) => boolean; hasAnyRole: (roles: string[]) => boolean };
  let router: Router;

  function setRoles(roles: string[]): void {
    auth.hasRole = (role: string) => roles.includes(role);
    auth.hasAnyRole = (rs: string[]) => rs.some((r) => roles.includes(r));
  }

  beforeEach(() => {
    auth = { hasRole: () => false, hasAnyRole: () => false };
    TestBed.configureTestingModule({
      providers: [provideRouter([]), { provide: AuthService, useValue: auth }],
    });
    router = TestBed.inject(Router);
  });

  function run(): boolean | UrlTree {
    return TestBed.runInInjectionContext(() => portalLandingGuard({} as never, { url: '/portal' } as never)) as
      | boolean
      | UrlTree;
  }

  it('allows a plain admin through to the directory component', () => {
    setRoles(['admin']);
    expect(run()).toBe(true);
  });

  it('redirects a health role to /health-portal', () => {
    setRoles(['health_dept']);
    const result = run();
    expect(result instanceof UrlTree).toBe(true);
    expect(router.serializeUrl(result as UrlTree)).toBe('/health-portal');
  });

  it('redirects a plain official to /department-portal', () => {
    setRoles(['official']);
    const result = run();
    expect(result instanceof UrlTree).toBe(true);
    expect(router.serializeUrl(result as UrlTree)).toBe('/department-portal');
  });

  it('redirects police/crime_insights to /police-portal', () => {
    setRoles(['police']);
    const result = run();
    expect(router.serializeUrl(result as UrlTree)).toBe('/police-portal');
  });

  it('redirects finance to /finance-portal', () => {
    setRoles(['finance']);
    const result = run();
    expect(router.serializeUrl(result as UrlTree)).toBe('/finance-portal');
  });

  it('redirects representative to /rep', () => {
    setRoles(['representative']);
    const result = run();
    expect(router.serializeUrl(result as UrlTree)).toBe('/rep');
  });

  it('redirects an anonymous/unrecognized user to /', () => {
    setRoles([]);
    const result = run();
    expect(router.serializeUrl(result as UrlTree)).toBe('/');
  });
});
