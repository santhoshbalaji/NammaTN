import { provideHttpClient, withXhr } from '@angular/common/http';
import { HttpTestingController, TestRequest, provideHttpClientTesting } from '@angular/common/http/testing';
import { ComponentFixture, TestBed } from '@angular/core/testing';
import { ActivatedRoute, Router, convertToParamMap, provideRouter } from '@angular/router';
import { BehaviorSubject } from 'rxjs';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { AuthService } from '../../core/auth/auth.service';
import { AppConfigService } from '../../core/config/app-config.service';
import { I18nService } from '../../core/i18n/i18n.service';
import { MetaService } from '../../core/meta/meta.service';
import { petitionJsonLd, petitionMeta } from '../../core/meta/page-meta';
import { Petition, PetitionPage, PetitionX } from '../../core/petitions/petition.service';
import { ConfirmService } from '../../ui/confirm.service';
import { ToastService } from '../../ui/toast.service';
import { MakkalArangamComponent } from './makkal-arangam.component';
import { PetitionDetailComponent } from './petition-detail.component';
import { quotaRetryAt, retryTimeLabel } from './petition-view';

const petition = (over: Partial<Petition> = {}): Petition => ({
  id: 4, title: 'Bus service to Perungavoor village', body: 'Run a morning bus.', statewide: false,
  districtId: 3, districtName: 'Thiruvallur', authorFirstName: 'Kavitha', authorDistrict: 'Villupuram',
  authorName: 'Kavitha · Villupuram', signatureCount: 12, signed: false, mine: false, displayStatus: 'gathering',
  nextMilestone: 25, indexable: true, createdAt: '2026-12-01T08:00:00Z', updatedAt: '2026-12-01T08:00:00Z', ...over,
});

const page = (items: Petition[], over: Partial<PetitionPage> = {}): PetitionPage => ({
  items, total: items.length, page: 1, pageSize: 12,
  summary: { petitions: items.length, signatures: 40, responseRequested: 1, replied: 0 }, ...over,
});

/** A route whose query and `:id` can be driven without a router outlet. */
function fakeRoute(query: Record<string, string>, id = '4') {
  const queryParamMap = new BehaviorSubject(convertToParamMap(query));
  const paramMap = new BehaviorSubject(convertToParamMap({ id }));
  return { paramMap, value: { snapshot: { queryParamMap: queryParamMap.value }, queryParamMap, paramMap } };
}

function setup(options: { query?: Record<string, string>; signedIn?: boolean; id?: string } = {}) {
  const route = fakeRoute(options.query ?? {}, options.id);
  TestBed.configureTestingModule({
    providers: [
      provideHttpClient(withXhr()), provideHttpClientTesting(), provideRouter([]),
      { provide: ActivatedRoute, useValue: route.value },
    ],
  });
  Object.defineProperty(TestBed.inject(AuthService), 'isAuthenticated', { value: () => options.signedIn ?? false });
  return { route, http: TestBed.inject(HttpTestingController) };
}

const listRequest = (http: HttpTestingController): TestRequest => http.expectOne((r) => r.url.endsWith('/petitions'));

async function settle(f: ComponentFixture<unknown>): Promise<HTMLElement> {
  f.detectChanges();
  await f.whenStable();
  f.detectChanges();
  return f.nativeElement as HTMLElement;
}

const signButton = (el: HTMLElement) => el.querySelector<HTMLButtonElement>('app-petition-sign button.ps-btn')!;
const signatures = (el: HTMLElement) => el.querySelector('app-petition-sign .ps-num')!.textContent!.trim();

afterEach(() => TestBed.resetTestingModule());

describe('petition list', () => {
  it('sends the filters and the page to the server', async () => {
    const { http } = setup({ query: { q: 'bus', status: 'replied', district: '3', department: 'transport', sort: 'near', page: '2', size: '24' } });
    const f = TestBed.createComponent(MakkalArangamComponent);
    f.detectChanges();
    const p = listRequest(http).request.params;
    expect(Object.fromEntries(p.keys().map((k) => [k, p.get(k)]))).toEqual({
      q: 'bus', status: 'replied', districtId: '3', department: 'transport', sort: 'near', page: '2', pageSize: '24',
    });
  });

  it('asks for statewide petitions by flag, and for "mine" only when signed in', () => {
    const { http } = setup({ query: { district: 'statewide', status: 'mine' }, signedIn: true });
    TestBed.createComponent(MakkalArangamComponent).detectChanges();
    const p = listRequest(http).request.params;
    expect([p.get('statewide'), p.get('mine'), p.get('status'), p.get('districtId')]).toEqual(['true', 'true', null, null]);
    TestBed.resetTestingModule();

    const guest = setup({ query: { status: 'mine' } });
    TestBed.createComponent(MakkalArangamComponent).detectChanges();
    expect(listRequest(guest.http).request.params.get('mine')).toBeNull();
  });

  it('labels a petition across several districts by their number', async () => {
    const { http } = setup();
    const f = TestBed.createComponent(MakkalArangamComponent);
    f.detectChanges();
    listRequest(http).flush(page([petition({
      statewide: true, districtId: null, districtName: '',
      districts: [{ id: 25, name: 'Thanjavur' }, { id: 30, name: 'Tiruchirappalli' }, { id: 37, name: 'Villupuram' }],
    })]));
    const el = await settle(f);
    const card = el.querySelector('ui-list-card')!;
    expect(card.textContent).toContain('3 districts');
    expect(card.textContent).not.toContain('Statewide');
  });

  it('gives a guest a sign-in link that returns to the petition', async () => {
    const { http } = setup();
    const f = TestBed.createComponent(MakkalArangamComponent);
    f.detectChanges();
    listRequest(http).flush(page([petition()]));
    const el = await settle(f);
    const link = el.querySelector<HTMLAnchorElement>('app-petition-sign a.ps-btn')!;
    expect(link.getAttribute('href')).toBe('/login?returnUrl=%2Fmakkal-arangam%2F4');
    expect(el.textContent).not.toMatch(/deadline|overdue|days left/i);
  });

  it('counts a signature at once, keeps the server count, and takes it back when the request fails', async () => {
    const { http } = setup({ signedIn: true });
    const f = TestBed.createComponent(MakkalArangamComponent);
    f.detectChanges();
    listRequest(http).flush(page([petition()]));
    let el = await settle(f);
    expect(signButton(el).getAttribute('aria-pressed')).toBe('false');

    signButton(el).click();
    el = await settle(f);
    // Still focusable while the request is out, and a second press does nothing.
    expect(signButton(el).disabled).toBe(false);
    signButton(el).click();
    expect(signatures(el)).toBe('13');
    expect(signButton(el).getAttribute('aria-pressed')).toBe('true');
    expect(f.componentInstance.data()!.summary.signatures).toBe(41);
    http.expectOne((r) => r.method === 'POST' && r.url.endsWith('/petitions/4/sign'))
      .flush({ id: 4, signatureCount: 15, signed: true, displayStatus: 'gathering', nextMilestone: 25, milestoneReached: false });
    el = await settle(f);
    expect(signatures(el)).toBe('15');

    // Withdrawing asks first, then fails: the signature comes back.
    const ask = vi.spyOn(TestBed.inject(ConfirmService), 'ask').mockResolvedValue(true);
    signButton(el).click();
    el = await settle(f);
    expect(ask).toHaveBeenCalled();
    expect(signatures(el)).toBe('14');
    http.expectOne((r) => r.method === 'DELETE' && r.url.endsWith('/petitions/4/sign'))
      .flush({ error: 'no' }, { status: 500, statusText: 'Server Error' });
    el = await settle(f);
    expect(signatures(el)).toBe('15');
    expect(signButton(el).getAttribute('aria-pressed')).toBe('true');
    expect(f.componentInstance.data()!.summary.signatures).toBe(43);
  });

  it('says when the account can sign again on its own limit, and takes the signature back', async () => {
    const { http } = setup({ signedIn: true });
    const error = vi.spyOn(TestBed.inject(ToastService), 'error').mockImplementation(() => undefined as never);
    const f = TestBed.createComponent(MakkalArangamComponent);
    f.detectChanges();
    listRequest(http).flush(page([petition()]));
    let el = await settle(f);
    signButton(el).click();
    http.expectOne((r) => r.method === 'POST' && r.url.endsWith('/petitions/4/sign')).flush(
      { error: 'you have signed as many petitions as you can for now', code: 'petition_quota', retryAfterSeconds: 300 },
      { status: 429, statusText: 'Too Many Requests', headers: { 'Retry-After': '300' } },
    );
    el = await settle(f);
    expect(signatures(el)).toBe('12');
    expect(signButton(el).getAttribute('aria-pressed')).toBe('false');
    expect(error).toHaveBeenCalledTimes(1);
    expect(error.mock.calls[0][0]).toMatch(/^You have signed many petitions in a short time\. You can sign again after .+\.$/);

    // A per-network 429 says nothing about when.
    signButton(el).click();
    http.expectOne((r) => r.method === 'POST' && r.url.endsWith('/petitions/4/sign'))
      .flush({ error: 'too many requests', code: 'rate_limited' }, { status: 429, statusText: 'Too Many Requests' });
    await settle(f);
    expect(error).toHaveBeenLastCalledWith('Too many requests. Please try again later.');
  });

  it('names itself NammaTN Makkal Arangam, labels itself independent and says “Community goal reached”', async () => {
    const { http } = setup();
    const f = TestBed.createComponent(MakkalArangamComponent);
    f.detectChanges();
    listRequest(http).flush(page([petition({ displayStatus: 'response_requested', signatureCount: 27, nextMilestone: 100 })]));
    const el = await settle(f);
    expect(el.querySelector('h1')?.textContent).toContain('NammaTN Makkal Arangam');
    expect(el.querySelector('app-petition-independence')?.textContent).toContain('Independent — not the Government’s Makkal Arangam portal.');
    expect(el.querySelector('.ui-lc-badges, ui-list-card')?.textContent).toContain('Community goal reached');
    expect(f.componentInstance.chips().map((c) => c.label)).toContain('Community goal reached');
    expect(el.textContent).not.toMatch(/response requested/i);
  });

  it('sends the topic and the stage, and drops a stage it does not know', () => {
    const { http } = setup({ query: { topic: 'water', stage: 'official_10k' } });
    TestBed.createComponent(MakkalArangamComponent).detectChanges();
    const p = listRequest(http).request.params;
    expect([p.get('topic'), p.get('stage')]).toEqual(['water', 'official_10k']);
    TestBed.resetTestingModule();

    const odd = setup({ query: { stage: 'viral' } });
    TestBed.createComponent(MakkalArangamComponent).detectChanges();
    expect(listRequest(odd.http).request.params.get('stage')).toBeNull();
  });

  it('shows the filters as removable tags, and removing one goes back to page 1', async () => {
    const { http } = setup({ query: { topic: 'water', stage: 'community', page: '3' } });
    const f = TestBed.createComponent(MakkalArangamComponent);
    f.detectChanges();
    http.expectOne((r) => r.url.endsWith('/petitions/topics')).flush({ items: [{ slug: 'water', name: 'Water', nameLocal: 'நீர்' }] });
    expect(listRequest(http).request.params.get('page')).toBe('3');
    let el = await settle(f);
    const tags = [...el.querySelectorAll('.dp-applied ui-filter-tag')].map((t) => t.textContent!.trim());
    expect(tags).toEqual(['Water', 'Reached a community goal']);

    el.querySelector<HTMLButtonElement>('.dp-applied ui-filter-tag button')!.click();
    el = await settle(f);
    const p = listRequest(http).request.params;
    expect([p.get('topic'), p.get('stage'), p.get('page')]).toEqual([null, 'community', '1']);
    expect(el.querySelectorAll('.dp-applied ui-filter-tag')).toHaveLength(1);
  });

  it('applies the filter sheet’s four choices in one change, and Reset clears them', async () => {
    const { http } = setup({ query: { sort: 'new', page: '2' } });
    const f = TestBed.createComponent(MakkalArangamComponent);
    f.detectChanges();
    listRequest(http);
    const c = f.componentInstance;
    c.openFilters();
    c.setDraft('district', '7');
    c.setDraft('topic', 'health');
    c.setDraft('stage', 'below_goal');
    expect(c.list.filters().district).toBe('');
    c.applyDraft();
    await settle(f);
    const p = listRequest(http).request.params;
    expect([p.get('districtId'), p.get('topic'), p.get('stage'), p.get('sort'), p.get('page')]).toEqual(['7', 'health', 'below_goal', 'new', '1']);
    expect(c.extraCount()).toBe(3);

    c.resetExtras();
    await settle(f);
    const r = listRequest(http).request.params;
    expect([r.get('districtId'), r.get('topic'), r.get('stage'), r.get('sort')]).toEqual([null, null, null, 'new']);
  });

  it('opens the filter sheet from its button, applies it, and gives focus back to the button', async () => {
    const { http } = setup({ query: { department: 'transport' } });
    const f = TestBed.createComponent(MakkalArangamComponent);
    f.detectChanges();
    listRequest(http).flush(page([petition()]));
    const el = await settle(f);
    const trigger = el.querySelector<HTMLButtonElement>('.ma-narrow button')!;
    expect(trigger.getAttribute('aria-label')).toBe('Filters (1 applied)');
    trigger.focus();
    trigger.click();
    await settle(f);
    const sheet = document.querySelector<HTMLElement>('hlm-sheet-content')!;
    expect(sheet.querySelector('[hlmSheetTitle]')!.textContent).toContain('Filters');
    const selects = sheet.querySelectorAll<HTMLSelectElement>('select');
    expect(selects).toHaveLength(4);
    expect(selects[1].value).toBe('');
    selects[3].value = 'community';
    selects[3].dispatchEvent(new Event('change'));
    [...sheet.querySelectorAll<HTMLButtonElement>('button')].find((b) => b.textContent!.trim() === 'Apply')!.click();
    await settle(f);
    await new Promise((r) => setTimeout(r, 400));
    await settle(f);
    const p = listRequest(http).request.params;
    expect([p.get('department'), p.get('stage')]).toEqual(['transport', 'community']);
    expect(document.querySelector('hlm-sheet-content')).toBeNull();
    expect(document.activeElement).toBe(trigger);
  });

  it('shows the dashboard numbers, every status chip, and a card’s department, topic and progress', async () => {
    const { http } = setup();
    const f = TestBed.createComponent(MakkalArangamComponent);
    f.detectChanges();
    listRequest(http).flush(page([petition({
      signatureCount: 6, departmentName: 'Transport', topic: 'roads-transport', topicName: 'Roads and transport',
    })], { summary: { petitions: 37, signatures: 1240, responseRequested: 1, replied: 1, answered: 2, reachedGoal: 3, districts: 12 } }));
    const el = await settle(f);
    const kpis = [...el.querySelectorAll('.dp-kpis ui-stat-tile')].map((t) =>
      [...t.querySelectorAll('.ui-st-num, .ui-st-lbl, .ui-st-hint')].map((x) => x.textContent!.trim()).join(' '));
    expect(kpis).toEqual(['37 Petitions 12 districts', '1,240 Signatures', '3 Reached a community goal', '2 Answered']);
    expect(f.componentInstance.chips().map((c) => c.value)).toEqual(
      ['all', 'gathering', 'response_requested', 'replied', 'accepted', 'implemented', 'declined']);
    const card = el.querySelector('ui-list-card')!;
    const badges = [...card.querySelectorAll('[hlmBadge]')].map((b) => b.textContent!.trim());
    expect(badges).toEqual(['Collecting signatures', 'Transport', 'Thiruvallur', 'Roads and transport']);
    expect(card.querySelector('app-petition-sign .ps-count')!.textContent!.replace(/\s+/g, ' ').trim())
      .toBe('6 of 25 · 19 to the community goal');
    expect(el.textContent).not.toContain('₹');
  });

  it('offers no signing on a closed petition', async () => {
    const { http } = setup({ signedIn: true });
    const f = TestBed.createComponent(MakkalArangamComponent);
    f.detectChanges();
    listRequest(http).flush(page([petition({ displayStatus: 'declined', nextMilestone: null })]));
    const el = await settle(f);
    expect(signButton(el).disabled).toBe(true);
    expect(el.querySelector('hlm-progress')).toBeNull();
  });
});

describe('petition page', () => {
  async function open(p: Petition, options: Parameters<typeof setup>[0] = {}) {
    const { http, route } = setup(options);
    const f = TestBed.createComponent(PetitionDetailComponent);
    f.detectChanges();
    http.expectOne((r) => r.url.endsWith('/petitions/4')).flush(p);
    return { f, http, route, el: await settle(f) };
  }

  it('shows one h1, the text, the notice and the next milestone', async () => {
    const { el } = await open(petition({ response: 'A bus will run.', responseSource: 'recorded', responseUrl: 'https://tn.gov.in/x', displayStatus: 'replied' }));
    expect(el.querySelectorAll('h1').length).toBe(1);
    expect(el.querySelector('h1')?.textContent).toContain('Bus service to Perungavoor village');
    expect(el.textContent).toContain('Run a morning bus.');
    expect(el.textContent).toContain('independent of the Government');
    expect(el.textContent).toContain('Next NammaTN community goal: 25');
    expect(el.textContent).toContain('Recorded by NammaTN');
    expect(el.querySelector('a.pd-source')?.getAttribute('href')).toBe('https://tn.gov.in/x');
    expect(el.textContent).not.toMatch(/deadline|overdue|days left/i);
  });

  it('names every district of a petition across several', async () => {
    const { el } = await open(petition({
      statewide: true, districtId: null, districtName: '', area: 'Ignored',
      districts: [{ id: 25, name: 'Thanjavur', nameLocal: 'தஞ்சாவூர்' }, { id: 30, name: 'Tiruchirappalli' }, { id: 37, name: 'Villupuram' }],
    }));
    expect(el.querySelector('.dt-meta')?.textContent).toContain('Thanjavur, Tiruchirappalli, Villupuram');
    expect(el.querySelector('.dt-meta')?.textContent).not.toContain('Ignored');
  });

  it('carries the independence label and the G.O. numbers as a reference, never as a request', async () => {
    const { el } = await open(petition({ displayStatus: 'response_requested', signatureCount: 27, nextMilestone: 100 }));
    expect(el.querySelector('app-petition-independence')?.textContent).toContain('Independent — not the Government’s Makkal Arangam portal.');
    // No portal is configured yet, so there is no link to it.
    expect(el.querySelector('app-petition-independence a')).toBeNull();
    expect(el.querySelector('.dt-badges')?.textContent).toContain('Community goal reached');
    const marks = el.querySelector('app-petition-official-marks')!;
    expect([...marks.querySelectorAll('.pom-row')].map((r) => r.textContent!.replace(/\s+/g, ' ').trim())).toEqual([
      '10,000 Taken up for Government consideration 9,973 to go',
      '5,00,000 A one-day Assembly discussion 4,99,973 to go',
    ]);
    expect(marks.textContent).toContain('Signing on NammaTN files nothing with the Government and guarantees no reply.');
    expect(marks.querySelector('a')?.getAttribute('href')).toBe('https://cms.tn.gov.in/cms_migrated/document/GO/it_e_31_2026_Ms.pdf');
    expect(el.textContent).toContain('At each NammaTN community goal the signers are told. Nothing is sent to the Government.');
    expect(el.textContent).not.toMatch(/response requested|milestone/i);
  });

  it('marks an official number as reached on NammaTN only at that count', async () => {
    const cases: [number, string[]][] = [
      [9999, ['1 to go', '4,90,001 to go']],
      [10000, ['Reached on NammaTN', '4,90,000 to go']],
      [500000, ['Reached on NammaTN', 'Reached on NammaTN']],
    ];
    for (const [count, want] of cases) {
      const { el } = await open(petition({ signatureCount: count, nextMilestone: null }));
      expect([...el.querySelectorAll('app-petition-official-marks .pom-state')].map((r) => r.textContent!.trim())).toEqual(want);
      TestBed.resetTestingModule();
    }
  });

  it('links the Government’s portal from the label once it is configured', async () => {
    const { http } = setup();
    TestBed.inject(AppConfigService).load().subscribe();
    http.expectOne((r) => r.url.endsWith('/app-config')).flush({ officialMakkalArangamUrl: 'https://makkalarangam.tn.gov.in/' });
    const f = TestBed.createComponent(PetitionDetailComponent);
    f.detectChanges();
    http.expectOne((r) => r.url.endsWith('/petitions/4')).flush(petition());
    const el = await settle(f);
    const link = el.querySelector<HTMLAnchorElement>('app-petition-independence a')!;
    expect(link.getAttribute('href')).toBe('https://makkalarangam.tn.gov.in/');
    expect(link.getAttribute('rel')).toContain('noopener');
    expect(link.textContent).toContain('Open the Government’s Makkal Arangam portal');
  });

  it('names the department in Tamil in Tamil mode, in the badge and the reply label', async () => {
    const { http } = setup();
    const i18n = TestBed.inject(I18nService);
    await i18n.loadTamil();
    i18n.toggle();
    const f = TestBed.createComponent(PetitionDetailComponent);
    f.detectChanges();
    http.expectOne((r) => r.url.endsWith('/petitions/4')).flush(petition({
      departmentSlug: 'transport', departmentName: 'Transport Department', departmentNameLocal: 'போக்குவரத்துத் துறை',
      displayStatus: 'replied', response: 'Noted.', responseSource: 'official', responderName: 'Transport Department official',
    }));
    const el = await settle(f);
    expect(el.textContent).not.toContain('Transport Department');
    expect(f.componentInstance.responder()).toBe('போக்குவரத்துத் துறை அலுவலர்');
    i18n.toggle();
    expect(f.componentInstance.responder()).toBe('Transport Department official');
  });

  it('describes an indexable petition in structured data, and only that', async () => {
    const script = () => document.head.querySelector('script#seo-ld');
    await open(petition());
    const posting = JSON.parse(script()!.textContent!)['@graph'][0];
    expect(posting.headline).toBe('Bus service to Perungavoor village');
    expect(posting.author.name).toBe('Kavitha');
    TestBed.resetTestingModule();
    await open(petition({ indexable: false }));
    expect(script()).toBeNull();
  });

  it('keeps a thin petition out of search', async () => {
    const noindex = vi.spyOn(MetaService.prototype, 'noindex');
    await open(petition({ indexable: false }));
    expect(noindex).toHaveBeenCalled();
    noindex.mockRestore();
  });

  it('sends a merged petition on to the one that took its signatures', async () => {
    const { http, route } = setup();
    const go = vi.spyOn(TestBed.inject(Router), 'navigate').mockResolvedValue(true);
    const f = TestBed.createComponent(PetitionDetailComponent);
    f.detectChanges();
    http.expectOne((r) => r.url.endsWith('/petitions/4')).flush(petition({ displayStatus: 'merged', mergedIntoId: 9, title: '', body: '' }));
    await settle(f);
    expect(go).toHaveBeenCalledWith(['/makkal-arangam', 9], { replaceUrl: true, queryParamsHandling: 'preserve' });

    // The same component then loads the target.
    route.paramMap.next(convertToParamMap({ id: '9' }));
    f.detectChanges();
    http.expectOne((r) => r.url.endsWith('/petitions/9')).flush(petition({ id: 9 }));
    expect((await settle(f)).querySelector('h1')?.textContent).toContain('Bus service');
  });

  it('tells an author why their petition is not public, with no way to sign it', async () => {
    const { el } = await open(petition({ displayStatus: 'hidden', hiddenReason: 'place_problem', mine: true, indexable: false }), { signedIn: true });
    expect(el.textContent).toContain('Not public');
    expect(el.textContent).toContain('It is about a problem at a place.');
    expect(el.querySelector('ui-notice a[href="/report"]')).not.toBeNull();
    expect(el.querySelector('app-petition-sign')).toBeNull();
    expect(el.querySelector('app-share-button')).toBeNull();
  });

  it('tells an author their post is being checked, with no way to sign or share it yet', async () => {
    const { el } = await open(petition({ displayStatus: 'hidden', hiddenReason: 'review', reviewReasons: ['new_account'], mine: true, indexable: false }), { signedIn: true });
    expect(el.textContent).toContain('Being checked before it goes public');
    expect(el.textContent).toContain('Nobody edits your words.');
    expect(el.textContent).not.toContain('taken down in moderation');
    expect(el.querySelector('ui-notice a')).toBeNull();
    expect(el.querySelector('app-petition-sign')).toBeNull();
    expect(el.querySelector('app-share-button')).toBeNull();
  });

  it('reads "not found" for a petition the viewer may not see', async () => {
    const { http } = setup();
    const noindex = vi.spyOn(MetaService.prototype, 'noindex');
    const f = TestBed.createComponent(PetitionDetailComponent);
    f.detectChanges();
    http.expectOne((r) => r.url.endsWith('/petitions/4')).flush({ error: 'petition not found' }, { status: 404, statusText: 'Not Found' });
    const el = await settle(f);
    expect(el.textContent).toContain('Petition not found.');
    expect(el.querySelectorAll('h1').length).toBe(1);
    expect(noindex).toHaveBeenCalled();
    noindex.mockRestore();
  });

  it('asks nothing of the server for an id that is not a number', async () => {
    const { http } = setup({ id: 'new' });
    const f = TestBed.createComponent(PetitionDetailComponent);
    const el = await settle(f);
    http.expectNone((r) => r.url.includes('/petitions'));
    expect(el.textContent).toContain('Petition not found.');
  });
});

describe('petition page: post on X', () => {
  const TEXT = '27 people signed on NammaTN Makkal Arangam: Bus service, Thiruvallur. @BusMinister @cmo please respond. #NammaTN';
  const offer = (over: Partial<PetitionX> = {}): PetitionX => ({
    eligible: true,
    draft: {
      stage: 'initial', text: TEXT, url: 'https://nammatn.in/makkal-arangam/4', mentions: ['BusMinister', 'cmo'], weighted: 111,
      intentUrl: 'https://x.com/intent/post?text=old&url=https%3A%2F%2Fnammatn.in%2Fmakkal-arangam%2F4',
      recipients: [
        { role: 'minister', label: 'Minister', handle: 'BusMinister', sourceUrl: 'https://www.tn.gov.in/' },
        { role: 'cm_office', label: "Chief Minister's Office", handle: 'cmo' },
      ],
    },
    recipients: [], missing: [{ role: 'district', label: 'District Collector, Thiruvallur' }], ...over,
  });
  const requested = petition({ displayStatus: 'response_requested', signatureCount: 27, nextMilestone: 100 });
  const overlay = () => document.querySelector<HTMLElement>('.cdk-overlay-container')!;

  afterEach(() => document.querySelectorAll('.cdk-overlay-container').forEach((n) => n.remove()));

  async function open(p: Petition, x: PetitionX, signedIn = true) {
    const { http } = setup({ signedIn });
    const f = TestBed.createComponent(PetitionDetailComponent);
    f.detectChanges();
    http.expectOne((r) => r.url.endsWith('/petitions/4')).flush(p);
    await settle(f);
    const request = http.expectOne((r) => r.url.endsWith('/petitions/4/x'));
    expect(request.request.params.get('lang')).toBe('en');
    request.flush(x);
    return { f, http, el: await settle(f) };
  }

  it('asks for no post before a community goal is reached', async () => {
    const { http } = setup({ signedIn: true });
    const f = TestBed.createComponent(PetitionDetailComponent);
    f.detectChanges();
    http.expectOne((r) => r.url.endsWith('/petitions/4')).flush(petition({ signed: true }));
    const el = await settle(f);
    http.expectNone((r) => r.url.endsWith('/x'));
    expect(el.querySelector('app-petition-x-dialog')).toBeNull();
  });

  it('tells someone who has not signed to sign first', async () => {
    const { el } = await open(requested, offer(), false);
    expect(el.textContent).toContain('Sign to post this on X');
    expect(el.querySelector('.px-open')).toBeNull();
  });

  it('shows nothing when the server offers no post', async () => {
    const { el } = await open({ ...requested, signed: true }, offer({ eligible: false, draft: null }));
    expect(el.querySelector('.px-open')).toBeNull();
    expect(el.textContent).not.toContain('Sign to post this on X');
  });

  it('lets the author edit the tags and text before opening X', async () => {
    const { f, http, el } = await open({ ...requested, mine: true }, offer());
    el.querySelector<HTMLButtonElement>('.px-open')!.click();
    await settle(f);
    // Opening reads the post again, for the current count.
    http.expectOne((r) => r.url.endsWith('/petitions/4/x')).flush(offer());
    await settle(f);
    const panel = overlay();
    expect([...panel.querySelectorAll('.px-handle')].map((a) => a.textContent)).toEqual(['@BusMinister', '@cmo']);
    expect(panel.textContent).toContain('District Collector, Thiruvallur');
    expect(panel.textContent).toContain('A post on X is not an official complaint');
    expect(panel.textContent).toContain('NammaTN never posts');
    expect(panel.textContent).not.toMatch(/deadline|overdue|days left/i);
    const post = () => panel.querySelector<HTMLAnchorElement>('a.px-post')!;
    const sent = () => new URL(post().href).searchParams;
    expect(sent().get('text')).toBe(TEXT);
    expect(sent().get('url')).toBe('https://nammatn.in/makkal-arangam/4');

    panel.querySelector<HTMLButtonElement>('button[aria-label="Remove from this post: @cmo"]')!.click();
    await settle(f);
    expect(sent().get('text')).toBe('27 people signed on NammaTN Makkal Arangam: Bus service, Thiruvallur. @BusMinister please respond. #NammaTN');

    const input = panel.querySelector<HTMLInputElement>('#px-add')!;
    const add = async (value: string) => {
      input.value = value;
      input.dispatchEvent(new Event('input'));
      input.closest('form')!.dispatchEvent(new Event('submit'));
      await settle(f);
    };
    await add('not a handle');
    expect(panel.textContent).toContain('An X handle has 1–15');
    await add('@my_mla');
    expect(sent().get('text')).toContain('@BusMinister @my_mla please respond.');

    const box = panel.querySelector<HTMLTextAreaElement>('#px-text')!;
    box.value = 'a'.repeat(257); // 257 + a space + the link's 23 = 281
    box.dispatchEvent(new Event('input'));
    await settle(f);
    expect(panel.querySelector('#px-count')?.textContent).toContain('281/280');
    expect(post()).toBeNull();
    expect(panel.querySelector<HTMLButtonElement>('button.px-post')!.disabled).toBe(true);
  });
});

describe('petitionMeta', () => {
  const i18n = { t: (k: string) => k, tf: (k: string, p: Record<string, string | number>) => k.replace(/\{(\w+)\}/g, (_m, n) => String(p[n])) };

  it('puts the place in the title and the start of the text in the description', () => {
    const m = petitionMeta(petition({ body: `Run a morning bus.\n\n${'And an evening one. '.repeat(20)}` }), i18n);
    expect(m.url).toBe('/makkal-arangam/4');
    expect(m.title.length).toBeLessThanOrEqual(62);
    expect(m.title.startsWith('Bus service to Perungavoor village — petition')).toBe(true);
    expect(m.description!.length).toBeLessThanOrEqual(158);
    expect(petitionMeta(petition({ title: 'Free buses', statewide: true }), i18n).title).toBe('Free buses — petition, Tamil Nadu');
  });

  // Keep in step with seoPetitionJSONLD (seo_petition.go).
  it('builds the same structured data as the server', () => {
    const ld = petitionJsonLd(petition({ body: 'காலைப் பேருந்து வேண்டும், பள்ளி செல்லும் குழந்தைகளுக்காக.', title: 'பேருந்து சேவை' }), i18n, 'https://nammatn.in') as {
      '@graph': Record<string, unknown>[];
    };
    expect(ld['@graph'].map((n) => n['@type'])).toEqual(['DiscussionForumPosting', 'BreadcrumbList']);
    expect(ld['@graph'][0]).toMatchObject({
      url: 'https://nammatn.in/makkal-arangam/4', inLanguage: 'ta', datePublished: '2026-12-01T08:00:00Z',
      interactionStatistic: { interactionType: 'https://schema.org/EndorseAction', userInteractionCount: 12 },
    });
  });
});

describe('quotaRetryAt', () => {
  const now = Date.UTC(2026, 11, 19, 10, 0, 0);
  it('reads the account limit from the body, or else the header', () => {
    expect(quotaRetryAt({ status: 429, error: { code: 'petition_quota', retryAfterSeconds: 90 } }, now)!.getTime()).toBe(now + 90_000);
    const headers = { get: (n: string) => (n === 'Retry-After' ? '120' : null) };
    expect(quotaRetryAt({ status: 429, error: { code: 'petition_quota' }, headers }, now)!.getTime()).toBe(now + 120_000);
  });
  it('is null for any other error', () => {
    expect(quotaRetryAt({ status: 429, error: { code: 'rate_limited' } }, now)).toBeNull();
    expect(quotaRetryAt({ status: 422, error: { code: 'petition_quota', retryAfterSeconds: 9 } }, now)).toBeNull();
    expect(quotaRetryAt({ status: 429, error: { code: 'petition_quota', retryAfterSeconds: 0 } }, now)).toBeNull();
    expect(quotaRetryAt(null, now)).toBeNull();
  });
  it('names the day only when it is not today', () => {
    const i18n = { lang: () => 'en' } as unknown as I18nService;
    const base = new Date(2026, 11, 19, 10, 0, 0);
    expect(retryTimeLabel(new Date(2026, 11, 19, 15, 40), i18n, base)).not.toMatch(/Dec/);
    expect(retryTimeLabel(new Date(2026, 11, 20, 15, 40), i18n, base)).toMatch(/20 Dec/);
  });
});
