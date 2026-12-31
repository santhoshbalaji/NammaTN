import { AuthService } from '../auth/auth.service';
import { provideHttpClient } from '@angular/common/http';
import { HttpTestingController, provideHttpClientTesting } from '@angular/common/http/testing';
import { TestBed } from '@angular/core/testing';
import { Component } from '@angular/core';
import { provideRouter, Router } from '@angular/router';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { firstVisits, LAST_VISIT_KEY, otherSite, seenBefore, statsPath, visitSource, VisitorsService } from './visitors.service';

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

  describe('visit statistics', () => {
    afterEach(() => { vi.unstubAllGlobals(); });

    it('keep public pages, and never which report, petition or ward', () => {
      const kept: [string, string | null][] = [
        ['/', '/'], ['/dams/mettur-dam', '/dams/mettur-dam'], ['/visit/plan', '/visit/plan'],
        ['/issues', '/issues'], ['/issues/161', '/issues/report'],
        ['/makkal-arangam', '/makkal-arangam'], ['/makkal-arangam/42-my-own-words', '/makkal-arangam/petition'],
        ['/my-ward/hosur-12', '/my-ward'], ['/my-area', '/my-area'],
      ];
      for (const [path, url] of kept) expect(statsPath(path), path).toBe(url);
      for (const path of ['/report', '/feedback', '/login', '/admin-login', '/profile', '/contributions', '/notifications',
        '/makkal-arangam/new', '/admin/visits', '/portal', '/police-portal/issues/161', '/rep/queue', '/hospitals/12/manage', '/embed/dams',
        '/new-section', '/dams/a%20name']) {
        expect(statsPath(path), path).toBeNull();
      }
    });

    it('keep only the address of the other website', () => {
      expect(otherSite('https://www.google.co.in/search?q=my+name')).toBe('https://www.google.co.in');
      expect(otherSite('https://nammatn.in/issues/161')).toBe('');
      expect(otherSite('android-app://com.google.android.gm/')).toBe('');
      expect(otherSite('')).toBe('');
    });

    it('send fixed fields without cookies, title or referring page, and nothing after a form is opened', () => {
      const fetched = vi.fn((_url: string, _init: RequestInit) => Promise.resolve(new Response()));
      vi.stubGlobal('fetch', fetched);
      TestBed.configureTestingModule({ providers: [provideHttpClient(), provideHttpClientTesting(), provideRouter([])] });
      const s = TestBed.inject(VisitorsService);
      s.sendToStats('/issues/161', true);
      const [url, init] = fetched.mock.calls[0];
      expect(url).toBe('https://stats.nammatn.in/api/send');
      expect(init).toMatchObject({ credentials: 'omit', referrerPolicy: 'no-referrer' });
      expect(JSON.parse(init.body as string)).toEqual({ type: 'event', payload: {
        website: expect.any(String), hostname: 'nammatn.in', url: '/issues/report', language: 'en',
        screen: expect.stringMatching(/^\d+x\d+$/), referrer: '',
      } });
      s.sendToStats('/admin', true);
      s.sendToStats('/dams', false);
      expect(fetched).toHaveBeenCalledTimes(2);
      s.sendToStats('/report', false);
      s.sendToStats('/issues/162', false); // "View my report"
      s.sendToStats('/dams', false);
      expect(fetched).toHaveBeenCalledTimes(2);
    });

    it('send nothing for a browser that asks not to be tracked', () => {
      const fetched = vi.fn(() => Promise.resolve(new Response()));
      vi.stubGlobal('fetch', fetched);
      TestBed.configureTestingModule({ providers: [provideHttpClient(), provideHttpClientTesting(), provideRouter([])] });
      const s = TestBed.inject(VisitorsService);
      vi.stubGlobal('navigator', { globalPrivacyControl: true });
      s.sendToStats('/dams', true);
      expect(fetched).not.toHaveBeenCalled();
    });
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
