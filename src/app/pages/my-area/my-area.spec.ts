import { provideHttpClient } from '@angular/common/http';
import { HttpTestingController, provideHttpClientTesting } from '@angular/common/http/testing';
import { TestBed } from '@angular/core/testing';
import { provideRouter } from '@angular/router';
import { SwPush } from '@angular/service-worker';
import { NEVER } from 'rxjs';
import type { AreaNews, DamRow } from '../../core/areas/area.models';
import { AreaService, MAX_FOLLOWS } from '../../core/areas/area.service';
import { damMeta } from '../../core/meta/page-meta';
import { AreaTodayComponent } from '../../shared/area/area-today.component';
import { byStorage, changeText, dayText, daysAway, levelText, pctText, readsZero } from '../../shared/area/dam-text';
import { FollowDistrictComponent, districtRef } from '../../shared/area/follow-district.component';

const i18n = (lang: 'en' | 'ta') => ({
  lang: () => lang,
  t: (k: string) => k,
  tf: (k: string, p: Record<string, string | number>) => k.replace(/\{(\w+)\}/g, (_, x: string) => String(p[x])),
  pick: (en: string, ta?: string | null) => (lang === 'ta' && ta ? ta : en),
}) as never;

const dam = (level: Partial<NonNullable<DamRow['level']>> | null): DamRow => ({
  slug: 'mettur-dam', name: { en: 'Mettur Dam', ta: 'மேட்டூர் அணை' }, kind: 'dam', district: { en: 'Salem', ta: 'சேலம்' }, districtSlug: 'salem',
  river: 'cauvery', riverName: { en: 'Cauvery', ta: 'காவிரி' },
  level: level && { day: '2026-12-22', levelFt: 62.21, fullFt: 120, storageMcft: 26362, capacityMcft: 93470, pct: 28.2, ...level },
});

describe('dam text', () => {
  const en = i18n('en');
  it('writes the level, the change and the share', () => {
    expect(levelText(dam({}), en)).toBe('62.21 ft of 120 ft');
    expect(levelText(dam({ fullFt: undefined }), en)).toBe('62.21 ft');
    expect(levelText(dam(null), en)).toBe('No reading this week');
    expect(changeText(dam({ changeFt: -0.08 }), en)).toBe('Down 0.08 ft since the last report');
    expect(changeText(dam({ changeFt: 1.3 }), en)).toBe('Up 1.3 ft since the last report');
    expect(changeText(dam({ changeFt: 0 }), en)).toBe('No change since the last report');
    expect(changeText(dam({}), en)).toBe('');
    expect([pctText(28.2), pctText(0), pctText(0.3)]).toEqual(['28%', '0%', '<1%']);
  });

  it('marks a zero reading and puts dams without one last', () => {
    expect(readsZero(dam({ levelFt: 0, storageMcft: 0 }))).toBe(true);
    expect(readsZero(dam(null))).toBe(false);
    expect([dam(null), dam({ storageMcft: 0 }), dam({})].sort(byStorage).map((d) => d.level?.storageMcft)).toEqual([26362, 0, undefined]);
  });

  it('writes days', () => {
    expect(dayText('2026-12-25', en)).toBe('Friday, 25 December');
    expect(daysAway('2026-12-24', '2026-12-25', en)).toBe('Tomorrow');
    expect(daysAway('2026-12-22', '2027-01-01', en)).toBe('In 10 days');
  });

  it('puts the level in the search description', () => {
    expect(damMeta(dam({}), en)).toMatchObject({
      title: 'Mettur Dam water level today', url: '/dams/mettur-dam',
      description: 'Mettur Dam water level on 22 December 2026: 62.21 ft. It holds 28% of its capacity. See the change since yesterday and the level a year ago.',
    });
    expect(damMeta(dam(null), en).description).toContain('Salem district');
  });
});

describe('following a district', () => {
  let http: HttpTestingController;
  beforeEach(() => {
    localStorage.clear();
    TestBed.configureTestingModule({
      providers: [
        provideHttpClient(), provideHttpClientTesting(), provideRouter([]),
        { provide: SwPush, useValue: { isEnabled: false, subscription: NEVER, unsubscribe: () => Promise.resolve() } },
      ],
    });
    http = TestBed.inject(HttpTestingController);
  });
  afterEach(() => localStorage.clear());

  const answer = async (method: string) => {
    const r = http.expectOne((x) => x.method === method && x.url.endsWith('/area-follows'));
    r.flush(null);
    await new Promise((done) => setTimeout(done));
    return r.request.body as { follower: string; district: string };
  };

  it('makes the page address from the name', () => {
    expect(districtRef('The Nilgiris')).toEqual({ slug: 'the-nilgiris', name: 'The Nilgiris' });
  });

  it('follows with a random key and forgets it with the last district', async () => {
    const f = TestBed.createComponent(FollowDistrictComponent);
    f.componentRef.setInput('district', districtRef('Salem'));
    f.detectChanges();
    const button = f.nativeElement.querySelector('button') as HTMLButtonElement;
    expect(button.getAttribute('aria-pressed')).toBe('false');
    button.click();
    const sent = await answer('POST');
    expect(sent).toMatchObject({ district: 'salem' });
    expect(sent.follower).toMatch(/^[0-9a-f-]{36}$/);
    f.detectChanges();
    expect(button.getAttribute('aria-pressed')).toBe('true');
    expect(localStorage.getItem('tn_my_areas')).toContain('salem');

    button.click();
    expect((await answer('DELETE')).follower).toBe(sent.follower);
    expect(localStorage.getItem('tn_my_areas')).toBeNull();
    expect(localStorage.getItem('tn_area_key')).toBeNull();
  });

  it('keeps nothing when the server refuses', async () => {
    const s = TestBed.inject(AreaService);
    const done = s.follow(districtRef('Salem')).then(() => 'ok', () => 'failed');
    http.expectOne((x) => x.method === 'POST').flush('no', { status: 500, statusText: 'x' });
    expect(await done).toBe('failed');
    expect(s.following()).toEqual([]);
  });

  it('stops at the limit without asking the server', async () => {
    localStorage.setItem('tn_my_areas', JSON.stringify(Array.from({ length: MAX_FOLLOWS }, (_, i) => ({ slug: 'd' + i, name: 'D' + i }))));
    const f = TestBed.createComponent(FollowDistrictComponent);
    f.componentRef.setInput('district', districtRef('Salem'));
    f.detectChanges();
    await f.componentInstance.toggle();
    http.expectNone((x) => x.url.endsWith('/area-follows'));
    expect(TestBed.inject(AreaService).following().length).toBe(MAX_FOLLOWS);
  });
});

describe('the jobs of a district', () => {
  const job = (id: string, en: string, lastDate?: string) => ({ id, source: 'district-salem', office: { en: 'Salem', ta: 'சேலம்' }, group: 'health', title: 'A notice', posts: [{ en, ta: en }], url: `https://salem.nic.in/${id}`, lastDate });
  const news = (over: Partial<AreaNews>): AreaNews => ({
    district: { id: 1, slug: 'salem', name: 'Salem', nameLocal: 'சேலம்' }, today: '2026-12-23', dams: [], holidays: [], holidayOrder: { name: 'G.O.', url: 'https://tn.gov.in/' },
    petitions: [], petitionTotal: 0, jobs: [], jobTotal: 0, officers: [], officerTotal: 0, officerDays: 30, reports: { month: 0, open: 0, fixed: 0 }, ...over,
  });
  const show = async (n: AreaNews) => {
    TestBed.configureTestingModule({ providers: [provideHttpClient(), provideHttpClientTesting(), provideRouter([])] });
    const f = TestBed.createComponent(AreaTodayComponent);
    f.componentRef.setInput('slug', 'salem');
    f.detectChanges();
    TestBed.inject(HttpTestingController).expectOne((r) => r.url.includes('/areas/salem')).flush(n);
    await f.whenStable();
    return (f.nativeElement as HTMLElement).querySelector('[aria-labelledby="at-jobs"]')!;
  };

  it('shows the first ones with the last date, and the way to all', async () => {
    const el = await show(news({ jobs: [job('a', 'Staff Nurse', '2027-01-05'), job('b', 'Case Worker')], jobTotal: 5 }));
    expect(el.textContent).toContain('Staff Nurse');
    expect(el.textContent).toMatch(/Last date: Tuesday,? 5 January/);
    expect([...el.querySelectorAll('a')].map((a) => a.getAttribute('href'))).toEqual(['https://salem.nic.in/a', 'https://salem.nic.in/b', '/jobs/salem']);
    expect(el.textContent).toContain('All 5 jobs of this district');
  });

  it('says so when there is none', async () => {
    const el = await show(news({}));
    expect(el.textContent).toContain('list no open job now');
    expect(el.querySelector('a')!.getAttribute('href')).toBe('/jobs/salem');
  });
});
