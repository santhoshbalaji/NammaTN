import { provideHttpClient } from '@angular/common/http';
import { HttpTestingController, provideHttpClientTesting } from '@angular/common/http/testing';
import { TestBed } from '@angular/core/testing';
import { Router, provideRouter } from '@angular/router';
import { RouterTestingHarness } from '@angular/router/testing';
import type { BenefitBook, BenefitScheme } from '../../core/benefits/benefits.models';
import { BenefitsService } from '../../core/benefits/benefits.service';
import { I18nService } from '../../core/i18n/i18n.service';
import { BenefitComponent } from './benefit.component';
import { BenefitsComponent } from './benefits.component';

const t = (en: string, ta = en) => ({ en, ta });
const scheme = (over: Partial<BenefitScheme>): BenefitScheme => ({
  slug: 'x', kind: 'monthly', name: t('X'), get: t('₹1,200 a month'), needs: [], steps: [t('Go to the e-Sevai centre')], office: t('Tahsildar'), sources: [{ label: t('Policy Note'), url: 'https://www.tn.gov.in/' }], checked: '2026-12-23', ...over,
});
const BOOK: BenefitBook = {
  checked: '2026-12-23',
  kinds: [{ key: 'monthly', name: t('Monthly help') }, { key: 'study', name: t('Study') }],
  questions: [
    { key: 'age', label: t('How old are you?'), type: 'number' },
    { key: 'gender', label: t('Are you a woman or a man?'), type: 'one', options: [{ value: 'woman', label: t('Woman') }, { value: 'man', label: t('Man') }] },
    { key: 'life', label: t('Which of these is true?'), type: 'many', options: [{ value: 'widow', label: t('Widow') }, { value: 'nohouse', label: t('No house') }, { value: 'none', label: t('None of these') }] },
  ],
  schemes: [
    scheme({ slug: 'old-age', name: t('Old age pension', 'முதியோர் ஓய்வூதியம்'), needs: [{ q: 'age', min: 60, text: t('60 or older') }], also: [t('No other pension')] }),
    scheme({ slug: 'widow', name: t('Widow pension'), needs: [{ q: 'age', min: 18, text: t('18 or older') }, { q: 'life', any: ['widow'], text: t('A widow') }] }),
    scheme({ slug: 'school', kind: 'study', name: t('School help'), needs: [{ q: 'age', max: 18, text: t('Up to 18') }], docs: [t('Aadhaar')] }),
  ],
};

describe('benefits finder', () => {
  let http: HttpTestingController;
  let harness: RouterTestingHarness;
  const page = () => harness.routeNativeElement as HTMLElement;
  const titles = () => [...page().querySelectorAll('.ui-lc-title')].map((e) => e.textContent!.trim());
  const button = (name: string) => [...page().querySelectorAll('button')].find((b) => b.textContent!.trim().startsWith(name))!;
  const press = async (name: string) => { button(name).click(); await harness.fixture.whenStable(); };
  const open = async (url: string) => {
    harness = await RouterTestingHarness.create(url);
    http.expectOne((r) => r.url.endsWith('/benefits')).flush(BOOK);
    await harness.fixture.whenStable();
  };
  const age = async (value: string) => {
    const box = page().querySelector<HTMLInputElement>('#bq-age')!;
    box.value = value;
    box.dispatchEvent(new Event('input'));
    await harness.fixture.whenStable();
  };

  beforeEach(() => {
    sessionStorage.clear();
    TestBed.configureTestingModule({
      providers: [provideHttpClient(), provideHttpClientTesting(), provideRouter([{ path: 'benefits', component: BenefitsComponent }, { path: 'benefits/:slug', component: BenefitComponent }])],
    });
    http = TestBed.inject(HttpTestingController);
  });
  afterEach(() => http.verify());

  it('lists every scheme before a question is answered', async () => {
    await open('/benefits');
    expect(titles()).toEqual(['Old age pension', 'Widow pension', 'School help']);
    expect(page().textContent).toContain('Your answers stay on this device');
    expect(page().textContent).toContain('1064');
  });

  it('asks, sorts into two groups and sends nothing', async () => {
    await open('/benefits');
    await press('Start');
    expect(page().textContent).toContain('Question 1 of 3');
    expect(Number(page().querySelector('hlm-progress')!.getAttribute('aria-valuenow'))).toBeCloseTo(33.3, 0);
    await age('65');
    await press('Next');
    expect(document.activeElement?.textContent).toContain('Are you a woman or a man?');
    await press('Skip');
    await press('See my results');
    expect(titles()).toEqual(['Old age pension']);
    expect(page().textContent).toContain('Also needed: No other pension');
    await press('Check these');
    expect(titles()).toEqual(['Widow pension']);
    expect(page().querySelector('[data-fit="unsure"]')!.textContent).toContain('A widow');
    expect(TestBed.inject(Router).url).toBe('/benefits?show=check');
    expect(TestBed.inject(BenefitsService).answers()).toEqual({ age: ['65'] });
  });

  it('refuses an impossible age and stays on the question', async () => {
    await open('/benefits');
    await press('Start');
    await age('400');
    expect(page().textContent).toContain('Enter an age from 0 to 120.');
    await press('Skip');
    expect(page().textContent).toContain('Question 1 of 3');
  });

  it('lets "None of these" and the others clear each other', async () => {
    TestBed.inject(BenefitsService).set({ life: ['widow', 'nohouse'] });
    await open('/benefits');
    await press('Widow; No house');
    page().querySelector<HTMLElement>('#bq-none')!.click();
    await harness.fixture.whenStable();
    expect(TestBed.inject(BenefitsService).answers()).toEqual({ life: ['none'] });
    page().querySelector<HTMLElement>('#bq-widow')!.click();
    await harness.fixture.whenStable();
    expect(TestBed.inject(BenefitsService).answers()).toEqual({ life: ['widow'] });
  });

  it('starts again with no answers', async () => {
    TestBed.inject(BenefitsService).set({ age: ['65'] });
    await open('/benefits');
    await press('Start again');
    expect(sessionStorage.getItem('tn_benefit_answers')).toBeNull();
    expect(page().textContent).toContain('Question 1 of 3');
  });

  it('shows one scheme with its rules, papers, steps and source', async () => {
    await open('/benefits/school');
    expect(page().querySelector('h1')!.textContent).toContain('School help');
    for (const s of ['Up to 18', 'Aadhaar', 'gives no list', 'Go to the e-Sevai centre', 'Tahsildar', 'Policy Note']) expect(page().textContent).toContain(s);
    expect(page().querySelector('.verdict')).toBeNull();
  });

  it('marks the rules by the answers', async () => {
    TestBed.inject(BenefitsService).set({ age: ['65'] });
    await open('/benefits/school');
    expect(page().querySelector('.verdict')!.textContent).toContain('does not fit you');
    expect(page().querySelector('[data-fit="no"]')!.textContent).toContain('Does not fit');
    expect(page().querySelector('.verdict')!.textContent).not.toContain('may qualify');
  });

  it('keeps an unknown address out of search', async () => {
    await open('/benefits/nothing');
    expect(page().textContent).toContain('We have no scheme at this address.');
    expect(document.querySelector('meta[name="robots"]')!.getAttribute('content')).toContain('noindex');
  });

  it('reads in Tamil', async () => {
    const i18n = TestBed.inject(I18nService);
    i18n.toggle();
    await vi.waitFor(() => expect(i18n.lang()).toBe('ta'));
    await open('/benefits');
    expect(page().querySelector('h1')!.textContent).toContain('எனக்கு எந்த அரசு உதவிகள் கிடைக்கும்?');
    expect(titles()[0]).toBe('முதியோர் ஓய்வூதியம்');
    i18n.toggle();
  });
});
