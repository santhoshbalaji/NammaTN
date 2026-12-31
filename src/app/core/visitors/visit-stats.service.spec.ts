import { TestBed } from '@angular/core/testing';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { campaign, errorFacts, otherSite, statsPath, VisitStatsService } from './visit-stats.service';

describe('visit statistics', () => {
  const fetched = vi.fn((_url: string, _init: RequestInit) => Promise.resolve(new Response()));
  const sent = () => fetched.mock.calls.map(([, init]) => {
    const { type, payload } = JSON.parse(init.body as string);
    return [type, payload.name, payload.url, payload.tag].filter(Boolean).join(' ');
  });
  let stats: VisitStatsService;
  beforeEach(() => {
    fetched.mockClear();
    vi.stubGlobal('fetch', fetched);
    stats = TestBed.inject(VisitStatsService);
  });
  // The report form silences this test's click listener on the document.
  afterEach(() => { stats.page('/report'); vi.unstubAllGlobals(); document.body.innerHTML = ''; });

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

  it('keep only the labels of our own links', () => {
    expect(campaign('?q=my+name&utm_source=x&utm_campaign=ward-page&utm_term=me&fbclid=1')).toBe('?utm_source=x&utm_campaign=ward-page');
    expect(campaign('?utm_source=My%20Name&utm_medium=a@b.in')).toBe('');
    expect(campaign('')).toBe('');
  });

  it('send fixed fields, without cookies, title or referring page', () => {
    stats.page('/issues/161', { entry: true, returning: 'back' });
    const [url, init] = fetched.mock.calls[0];
    expect(url).toBe('https://stats.nammatn.in/api/send');
    expect(init).toMatchObject({ credentials: 'omit', referrerPolicy: 'no-referrer' });
    expect(JSON.parse(init.body as string)).toEqual({ type: 'event', payload: {
      website: expect.any(String), hostname: 'nammatn.in', url: '/issues/report', language: 'en',
      screen: expect.stringMatching(/^\d+x\d+$/), referrer: '', tag: 'back',
    } });
  });

  it('keep one visit together with the last answer, in memory only', async () => {
    const stored = vi.spyOn(Storage.prototype, 'setItem');
    fetched.mockResolvedValueOnce(new Response('{"cache":"abc"}'));
    stats.page('/dams');
    await new Promise((r) => setTimeout(r));
    stats.page('/jobs');
    const headers = fetched.mock.calls.map(([, init]) => (init.headers as Record<string, string>)['x-umami-cache']);
    expect(headers).toEqual([undefined, 'abc']);
    expect(JSON.stringify(stored.mock.calls)).not.toContain('abc');
    stored.mockRestore();
  });

  it('send nothing after the report or petition form is opened', () => {
    stats.page('/dams');
    stats.page('/report');
    stats.page('/issues/162'); // "View my report"
    stats.page('/jobs');
    stats.action('Follow a district', '/my-area');
    expect(sent()).toEqual(['event /dams']);
  });

  it('count the few actions, without the choice, and none on a report, a petition or a page that is left out', () => {
    stats.action('Finish the exam finder'); // before the first page: another host, or opted out
    stats.page('/jobs/madurai', { returning: 'new' });
    stats.action('Follow a district', '/my-area');
    for (const path of ['/issues/161', '/makkal-arangam/42', '/profile']) { stats.page(path); stats.action('Open an official link'); }
    expect(sent()).toEqual(['event /jobs/madurai new', 'event Follow a district /my-area new', 'event /issues/report', 'event /makkal-arangam/petition']);
  });

  it('count official links and phone numbers, not other links', () => {
    document.body.innerHTML = `<a id="a" href="https://www.tnpsc.gov.in/x?id=7"><b>Apply</b></a><a id="b" href="tel:104">104</a>
      <a id="c" href="https://example.com/">Other</a><a id="d" href="https://notgov.in/">Other</a><a id="e" href="/dams">Dams</a>`;
    document.body.addEventListener('click', (e) => e.preventDefault());
    stats.page('/hospitals/12');
    for (const q of ['#a b', '#b', '#c', '#d', '#e']) document.querySelector<HTMLElement>(q)!.click();
    expect(sent()).toEqual(['event /hospitals/12', 'event Open an official link /hospitals/12', 'event Tap a phone number /hospitals/12']);
  });

  it('keep the type of an error and the place in our code, never its text', async () => {
    const typed = Object.assign(new TypeError('my name and 98400 12345'), {
      stack: 'TypeError: my name\n    at t.x (https://nammatn.in/main-ZX4.js:5:82868)\n    at https://other.example/a.js:1:2',
    });
    expect(errorFacts(typed)).toEqual({ name: 'TypeError', message: '', stack: 'at https://nammatn.in/main-ZX4.js:5:82868' });
    expect(errorFacts(new TypeError('Failed to fetch dynamically imported module: https://nammatn.in/chunk-A.js')).message).toBe('A page file could not be loaded');
    expect(errorFacts(new Error('NG0750: my text')).name).toBe('NG0750');
    expect(errorFacts({ name: 'HttpErrorResponse', status: 502, message: 'Http failure for /api/v1/x?q=my' })).toEqual({ name: 'HttpErrorResponse', message: 'Status 502', stack: '' });
    expect(errorFacts('my words')).toEqual({ name: 'Error', message: '', stack: '' });
    expect(errorFacts(undefined).name).toBe('Error');

    const settle = () => new Promise((r) => setTimeout(r));
    stats.page('/dams'); // answered without a token: Umami did not take it
    stats.error(typed);
    await settle();
    fetched.mockResolvedValueOnce(new Response('{"cache":"abc"}'));
    stats.page('/jobs');
    stats.error(typed);
    await settle();
    stats.page('/profile');
    stats.error(typed); // a page that is left out
    await settle();
    expect(sent()).toEqual(['event /dams', 'event /jobs', 'error TypeError /jobs']);
    expect(fetched.mock.calls[2][1].body).not.toMatch(/my name|98400|other\.example/);
  });

  it('send nothing for a browser that asks not to be tracked', () => {
    vi.stubGlobal('navigator', { globalPrivacyControl: true });
    stats.page('/dams');
    stats.action('Follow a district', '/my-area');
    expect(fetched).not.toHaveBeenCalled();
  });
});
