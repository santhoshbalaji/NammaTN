import { provideHttpClient } from '@angular/common/http';
import { HttpTestingController, provideHttpClientTesting } from '@angular/common/http/testing';
import { TestBed } from '@angular/core/testing';
import { beforeEach, describe, expect, it } from 'vitest';
import { LAST_VISIT_KEY, seenBefore, VisitorsService } from './visitors.service';

describe('visitors service', () => {
  beforeEach(() => { localStorage.clear(); sessionStorage.clear(); });

  it('describes the last visit coarsely', () => {
    const on = (last: string | null) => seenBefore(last, '2026-12-22');
    expect(on(null)).toBe('never');
    expect(on('not a date')).toBe('never');
    expect(on('2026-12-22')).toBeNull();
    expect(on('2026-12-21')).toBe('week');
    expect(on('2026-12-15')).toBe('week');
    expect(on('2026-12-14')).toBe('month');
    expect(on('2026-11-22')).toBe('month');
    expect(on('2026-11-21')).toBe('older');
  });

  it('sends only the coarse answer and keeps only a date', () => {
    TestBed.configureTestingModule({ providers: [provideHttpClient(), provideHttpClientTesting()] });
    localStorage.setItem(LAST_VISIT_KEY, '2020-01-01');
    TestBed.inject(VisitorsService).init();
    const req = TestBed.inject(HttpTestingController).expectOne((r) => r.url.endsWith('/stats/visit'));
    expect(req.request.body).toEqual({ seen: 'older' });
    expect(localStorage.getItem(LAST_VISIT_KEY)).toMatch(/^\d{4}-\d{2}-\d{2}$/);
  });
});
