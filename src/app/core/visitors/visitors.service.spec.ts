import { AuthService } from '../auth/auth.service';
import { provideHttpClient } from '@angular/common/http';
import { HttpTestingController, provideHttpClientTesting } from '@angular/common/http/testing';
import { TestBed } from '@angular/core/testing';
import { Component } from '@angular/core';
import { provideRouter, Router } from '@angular/router';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { firstVisits, LAST_VISIT_KEY, seenBefore, unlikelyPerson, visitSource, VisitorsService } from './visitors.service';

@Component({ template: '' })
class EmptyComponent {}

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

  it('knows the first visit of a week and of a month', () => {
    const on = (last: string | null, today: string) => firstVisits(last, today);
    expect(on(null, '2026-12-23')).toEqual({ weekFirst: true, monthFirst: true });
    expect(on('2026-12-21', '2026-12-27')).toEqual({ weekFirst: false, monthFirst: false }); // Monday to Sunday
    expect(on('2026-12-27', '2026-12-28')).toEqual({ weekFirst: true, monthFirst: false });
    expect(on('2026-12-31', '2027-01-01')).toEqual({ weekFirst: false, monthFirst: true });
  });

  it('names the kind of place a visit came from', () => {
    const from = (r: string) => visitSource(r, 'nammatn.in');
    expect(from('')).toBe('direct');
    expect(from('https://www.google.co.in/')).toBe('search');
    expect(from('android-app://com.google.android.googlequicksearchbox/')).toBe('search');
    expect(from('https://gemini.google.com/app')).toBe('ai');
    expect(from('https://l.facebook.com/')).toBe('social');
    expect(from('https://notx.com/')).toBe('other');
    expect(from('https://nammatn.in/dams')).toBeNull();
  });

  it('sends only the coarse answer and keeps only a date', () => {
    TestBed.configureTestingModule({ providers: [provideHttpClient(), provideHttpClientTesting()] });
    localStorage.setItem(LAST_VISIT_KEY, '2020-01-01');
    TestBed.inject(VisitorsService).init();
    const req = TestBed.inject(HttpTestingController).expectOne((r) => r.url.endsWith('/stats/visit'));
    expect(req.request.body).toEqual({ seen: 'older', weekFirst: true, monthFirst: true, source: 'direct' });
    expect(localStorage.getItem(LAST_VISIT_KEY)).toMatch(/^\d{4}-\d{2}-\d{2}$/);
  });

  it('says that the visitor is signed in, and nothing about who', () => {
    TestBed.configureTestingModule({ providers: [provideHttpClient(), provideHttpClientTesting(), { provide: AuthService, useValue: { isAuthenticated: () => true, user: () => ({ id: 'u1' }) } }] });
    localStorage.setItem(LAST_VISIT_KEY, '2020-01-01');
    TestBed.inject(VisitorsService).init();
    const req = TestBed.inject(HttpTestingController).expectOne((r) => r.url.endsWith('/stats/visit'));
    expect(req.request.body).toEqual({ seen: 'older', weekFirst: true, monthFirst: true, source: 'direct', signedIn: true });
  });

  it('doubts only a ready-filled report form opened from nowhere', () => {
    expect(unlikelyPerson('', '/report', '?category=x&lat=11&lng=77')).toBe(true);
    expect(unlikelyPerson('', '/report', '')).toBe(false); // the app shortcut, a typed address
    expect(unlikelyPerson('https://www.google.com/', '/report', '?category=x')).toBe(false);
    expect(unlikelyPerson('https://nammatn.in/hospitals/1', '/report', '?category=x')).toBe(false);
    expect(unlikelyPerson('', '/issues', '?district=4')).toBe(false);
  });

  it('counts such a visit, with its page, only once a person shows', async () => {
    const seen: ((e: Partial<Event>) => void)[] = [];
    vi.spyOn(window, 'addEventListener').mockImplementation((type, fn) => { if (type === 'pointerdown') seen.push(fn as never); });
    const fetched = vi.fn((_url: string, _init: RequestInit) => Promise.resolve(new Response()));
    vi.stubGlobal('fetch', fetched);
    history.replaceState({}, '', '/report?category=x&lat=11&lng=77');
    try {
      TestBed.configureTestingModule({ providers: [provideHttpClient(), provideHttpClientTesting(), provideRouter([{ path: 'report', component: EmptyComponent }])] });
      const s = TestBed.inject(VisitorsService);
      const http = TestBed.inject(HttpTestingController);
      const visits = () => http.match((r) => r.url.endsWith('/stats/visit')).length;
      s.init();
      s.countPages();
      await TestBed.inject(Router).navigateByUrl('/report?category=x&lat=11&lng=77');
      seen[0]({ isTrusted: false });
      await new Promise((r) => setTimeout(r));
      expect([visits(), fetched.mock.calls.length, localStorage.getItem(LAST_VISIT_KEY)]).toEqual([0, 0, null]);
      seen[0]({ isTrusted: true });
      await new Promise((r) => setTimeout(r));
      expect(visits()).toBe(1);
      expect(fetched.mock.calls.map(([, init]) => JSON.parse(init.body as string))).toEqual([{ path: '/report', tamil: false, entry: true }]);
    } finally {
      history.replaceState({}, '', '/');
      vi.restoreAllMocks();
      vi.unstubAllGlobals();
    }
  });

  describe('page views', () => {
    const sent: { path: string; entry: boolean; tamil: boolean }[] = [];
    let options: RequestInit | undefined;
    const start = async () => {
      sent.length = 0;
      vi.stubGlobal('fetch', vi.fn((_url: string, init: RequestInit) => {
        options = init;
        sent.push(JSON.parse(init.body as string));
        return Promise.resolve(new Response());
      }));
      TestBed.configureTestingModule({
        providers: [provideHttpClient(), provideHttpClientTesting(),
          provideRouter([{ path: 'dams/:slug', component: EmptyComponent }, { path: 'issues', component: EmptyComponent }, { path: '**', component: EmptyComponent }])],
      });
      const s = TestBed.inject(VisitorsService);
      s.init();
      s.countPages();
      for (const url of ['/issues?search=my%20name', '/issues?search=other#top', '/dams/mettur-dam', '/no-such-page']) {
        await TestBed.inject(Router).navigateByUrl(url);
      }
    };
    afterEach(() => { vi.unstubAllGlobals(); });

    it('sends the page without its search, once, and without cookies', async () => {
      await start();
      expect(sent).toEqual([{ path: '/issues', tamil: false, entry: true }, { path: '/dams/mettur-dam', tamil: false, entry: false }]);
      expect(options?.credentials).toBe('omit');
    });

    it('counts nothing for a browser that asks not to be tracked', async () => {
      vi.stubGlobal('navigator', { doNotTrack: '1' });
      await start();
      expect(sent).toEqual([]);
      TestBed.inject(HttpTestingController).expectNone((r) => r.url.endsWith('/stats/visit'));
      expect(localStorage.getItem(LAST_VISIT_KEY)).toBeNull();
    });
  });
});
