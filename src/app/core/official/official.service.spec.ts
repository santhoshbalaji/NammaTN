import { TestBed } from '@angular/core/testing';
import { provideHttpClient, withXhr } from '@angular/common/http';
import { HttpTestingController, provideHttpClientTesting } from '@angular/common/http/testing';
import { describe, it, expect, beforeEach, afterEach, vi } from 'vitest';

import { OfficialService } from './official.service';
import { AuthService } from '../auth/auth.service';
import { ActingDepartmentService } from '../portal/acting-department.service';
import { environment } from '../../../environments/environment';

/**
 * The `department=<slug>` query param that lets a pure-admin caller "act as"
 * a generic department (see ActingDepartmentService + backend admin-scoping
 * on /official/*) must only ever be appended when BOTH:
 *   (a) ActingDepartmentService has a slug set (from the shell's route), and
 *   (b) the signed-in user actually holds the 'admin' role.
 * A real official (no admin role) must never have it appended, even if the
 * signal happened to hold a stale value.
 */
describe('OfficialService — acting-department param', () => {
  let service: OfficialService;
  let httpMock: HttpTestingController;
  let acting: ActingDepartmentService;
  let hasRole: ReturnType<typeof vi.fn>;

  beforeEach(() => {
    hasRole = vi.fn().mockReturnValue(false);
    TestBed.configureTestingModule({
      providers: [
        OfficialService,
        ActingDepartmentService,
        provideHttpClient(withXhr()),
        provideHttpClientTesting(),
        { provide: AuthService, useValue: { hasRole } },
      ],
    });
    service = TestBed.inject(OfficialService);
    httpMock = TestBed.inject(HttpTestingController);
    acting = TestBed.inject(ActingDepartmentService);
  });

  afterEach(() => {
    httpMock.verify();
  });

  it('appends department=<slug> when admin + acting slug are both set', () => {
    hasRole.mockReturnValue(true);
    acting.set('public-works');

    service.myAssignments().subscribe();

    const req = httpMock.expectOne(
      (r) => r.url === `${environment.apiUrl}/official/me`
    );
    expect(req.request.params.get('department')).toBe('public-works');
    req.flush({ assignments: [] });
  });

  it('omits department when the acting slug is set but the caller is not admin', () => {
    hasRole.mockReturnValue(false);
    acting.set('public-works');

    service.summary().subscribe();

    const req = httpMock.expectOne(
      (r) => r.url === `${environment.apiUrl}/official/summary`
    );
    expect(req.request.params.has('department')).toBe(false);
    req.flush({});
  });

  it('omits department when admin but no acting slug is set', () => {
    hasRole.mockReturnValue(true);

    service.insights().subscribe();

    const req = httpMock.expectOne(
      (r) => r.url === `${environment.apiUrl}/official/insights`
    );
    expect(req.request.params.has('department')).toBe(false);
    req.flush({});
  });

  it('carries department onto queue()/points()/hotspots()/geoStats() too', () => {
    hasRole.mockReturnValue(true);
    acting.set('natural-resources');

    service.queue().subscribe();
    service.points().subscribe();
    service.hotspots().subscribe();
    service.geoStats().subscribe();

    for (const url of [
      `${environment.apiUrl}/official/queue`,
      `${environment.apiUrl}/official/points`,
      `${environment.apiUrl}/official/insights/hotspots`,
      `${environment.apiUrl}/official/insights/geo`,
    ]) {
      const req = httpMock.expectOne((r) => r.url === url);
      expect(req.request.params.get('department')).toBe('natural-resources');
      req.flush(url.endsWith('queue') ? [] : {});
    }
  });
});
