import { provideHttpClient } from '@angular/common/http';
import { HttpTestingController, provideHttpClientTesting } from '@angular/common/http/testing';
import { TestBed } from '@angular/core/testing';
import { provideRouter } from '@angular/router';
import { RouterTestingHarness } from '@angular/router/testing';
import { BenefitsService } from '../../core/benefits/benefits.service';
import type { Career, CareerBook } from '../../core/careers/careers.models';
import type { Exam, ExamBook } from '../../core/exams/exams.models';
import { I18nService } from '../../core/i18n/i18n.service';
import { ExamComponent } from './exam.component';
import { ExamsComponent } from './exams.component';

const t = (en: string, ta = en) => ({ en, ta });
const exam = (over: Partial<Exam>): Exam => ({
  slug: 'x', kind: 'state', name: t('X'), posts: t('Posts'), age: { min: 18, others: 32, bc: 34, sc: 37, text: t('18 to 32, more for some') }, needs: [], stages: [t('Written exam')],
  apply: { label: t('Apply on the TNPSC website'), url: 'https://apply.tnpscexams.in/' }, notice: { label: t('Notice of 2025'), url: 'https://tnpsc.gov.in/n.pdf' }, noticeDay: '2025-04-25', open: [], ahead: [], ...over,
});
const job = { id: 'j', source: 'tnpsc', office: t('TNPSC'), group: 'state', title: 'Group IV', posts: [], url: 'https://tnpsc.gov.in/g4' };
const BOOK: ExamBook = {
  today: '2026-12-23', checked: '2026-12-23',
  kinds: [{ key: 'state', name: t('State offices') }, { key: 'police', name: t('Police') }],
  questions: [
    { key: 'age', label: t('How old are you?'), type: 'number' },
    { key: 'passed', label: t('What have you passed?'), type: 'one', options: [{ value: '10', label: t('Class 10') }, { value: 'degree', label: t('Degree') }] },
    { key: 'community', label: t('Your community?'), type: 'one', options: [{ value: 'bc', label: t('BC') }, { value: 'other', label: t('Other') }] },
  ],
  exams: [
    exam({ slug: 'group-4', name: t('Group IV', 'குரூப் IV'), needs: [{ q: 'passed', any: ['10', 'degree'], text: t('Class 10') }], ahead: [{ ...job, planned: true, posted: '2027-04-06', exam: '2027-07-11' }] }),
    exam({ slug: 'group-1', name: t('Group I'), needs: [{ q: 'passed', any: ['degree'], text: t('A degree') }], open: [{ ...job, lastDate: '2027-01-06' }] }),
    exam({ slug: 'constable', kind: 'police', name: t('Constable'), age: { min: 18, others: 26, bc: 28, sc: 31, text: t('18 to 26') } }),
  ],
};
const career = (over: Partial<Career>): Career => ({
  id: 'x', board: 'tnpsc', group: 'engineering', department: t('Public Works Department'), name: t('X'), routes: [], source: { title: 'Notice', url: 'https://tnpsc.gov.in/c.pdf', day: '2025-05-27' }, ...over,
});
const CAREERS: CareerBook = {
  checked: '2027-01-02',
  questions: [
    BOOK.questions[0],
    { ...BOOK.questions[1], options: ['10', 'degree', 'pg'].map((value) => ({ value, label: t(value) })) },
    { key: 'ug', label: t('Which degree?'), type: 'many', when: { q: 'passed', any: ['degree', 'pg'] }, options: [{ value: 'civil', label: t('Civil engineering') }, { value: 'mbbs', label: t('Medicine (MBBS)') }] },
  ],
  groups: [{ key: 'engineering', name: t('Engineering') }, { key: 'health', name: t('Health') }, { key: 'office', name: t('Office work') }],
  boards: [{ key: 'tnpsc', name: t('TNPSC'), url: 'https://tnpsc.gov.in' }, { key: 'upsc', name: t('UPSC'), union: true, url: 'https://upsc.gov.in' }],
  careers: [
    career({ id: 'clerk', group: 'office', name: t('Clerk'), routes: [{ level: '10', text: t('Class 10') }] }),
    career({ id: 'ae', name: t('Assistant Engineer'), routes: [{ level: 'degree', ug: ['civil'], text: t('B.E. Civil') }], until: '2027-01-20' }),
    career({ id: 'surgeon', board: 'upsc', group: 'health', name: t('Medical Officer'), routes: [{ level: 'degree', ug: ['mbbs'], text: t('M.B.B.S.') }] }),
  ],
};

describe('which government jobs suit me', () => {
  let http: HttpTestingController;
  let harness: RouterTestingHarness;
  const page = () => harness.routeNativeElement as HTMLElement;
  const section = (key: string) => [...(page().querySelector(`[aria-labelledby="ex-${key}"]`)?.querySelectorAll('.ui-lc-title') ?? [])].map((e) => e.textContent!.trim());
  const open = async (url: string) => {
    harness = await RouterTestingHarness.create(url);
    http.expectOne((r) => r.url.endsWith('/exams')).flush(BOOK);
    http.match((r) => r.url.endsWith('/careers')).forEach((r) => r.flush(CAREERS));
    await harness.fixture.whenStable();
  };

  beforeEach(() => {
    sessionStorage.clear();
    TestBed.configureTestingModule({
      providers: [provideHttpClient(), provideHttpClientTesting(), provideRouter([{ path: 'exams', component: ExamsComponent }, { path: 'exams/:slug', component: ExamComponent }])],
    });
    http = TestBed.inject(HttpTestingController);
  });
  afterEach(() => http.verify());

  const titles = () => [...page().querySelectorAll('.ui-lc-title')].map((e) => e.textContent!.trim());

  it('lists every post with what it asks for, before a question is answered', async () => {
    await open('/exams');
    expect(titles()).toEqual(['Clerk', 'Assistant Engineer', 'Medical Officer']);
    expect(page().textContent).toMatch(/You can apply until 20 January 2027/);
    expect([...page().querySelectorAll('a')].map((a) => a.getAttribute('href'))).toContain('https://tnpsc.gov.in/c.pdf');
  });

  it('puts the posts for the own degree first, then those open to many, and keeps the rest apart', async () => {
    TestBed.inject(BenefitsService).set({ age: ['24'], passed: ['degree'], ug: ['civil'] });
    await open('/exams');
    expect(titles()).toEqual(['Assistant Engineer', 'Clerk']);
    await harness.navigateByUrl('/exams?fit=no');
    await harness.fixture.whenStable();
    expect(titles()).toEqual(['Medical Officer']);
    expect(page().querySelector('[data-fit="no"]')!.textContent).toContain('M.B.B.S.');
  });

  it('finds posts by the name of a degree and by who recruits', async () => {
    await open('/exams?q=civil%20eng');
    expect(titles()).toEqual(['Assistant Engineer']);
    await harness.navigateByUrl('/exams?by=union');
    await harness.fixture.whenStable();
    expect(titles()).toEqual(['Medical Officer']);
  });

  it('downloads the posts in the language of the page, and not at all for the big exams', async () => {
    const asked = () => http.match((r) => r.url.endsWith('/careers')).map((r) => { r.flush(CAREERS); return r.request.params.get('lang'); });
    harness = await RouterTestingHarness.create('/exams?show=exams');
    http.expectOne((r) => r.url.endsWith('/exams')).flush(BOOK);
    await harness.fixture.whenStable();
    expect(asked()).toEqual([]);
    await harness.navigateByUrl('/exams');
    expect(asked()).toEqual(['en']);
    const i18n = TestBed.inject(I18nService);
    i18n.toggle();
    await vi.waitFor(() => expect(i18n.lang()).toBe('ta'));
    await harness.fixture.whenStable();
    expect(asked()).toEqual(['ta']);
    i18n.toggle();
    await harness.fixture.whenStable();
    expect(asked()).toEqual(['en']);
  });

  it('lists every exam by kind, with its next date, before a question is answered', async () => {
    await open('/exams?show=exams');
    expect(section('state')).toEqual(['Group IV', 'Group I']);
    expect(section('police')).toEqual(['Constable']);
    expect(page().textContent).toMatch(/Notice planned for 6 April 2027/);
    expect(page().textContent).toMatch(/You can apply until 6 January 2027/);
    expect(page().querySelector('app-rule-list')).toBeNull();
  });

  it('sorts by the answers and says why an exam does not fit', async () => {
    TestBed.inject(BenefitsService).set({ age: ['30'], passed: ['10'], community: ['bc'], life: ['widow'] });
    await open('/exams?show=exams');
    expect(section('may')).toEqual(['Group IV']);
    expect(section('no')).toEqual(['Group I', 'Constable']);
    const why = [...page().querySelectorAll('[aria-labelledby="ex-no"] [data-fit]')].map((e) => [e.getAttribute('data-fit'), e.textContent]);
    expect(why.map((w) => w[0])).toEqual(['no', 'no']);
    expect(why[0][1]).toContain('A degree');
    expect(why[1][1]).toContain('18 to 26');
  });

  it('starts again without losing the answers of the benefits finder', async () => {
    const answers = TestBed.inject(BenefitsService);
    answers.set({ age: ['30'], life: ['widow'] });
    await open('/exams?show=exams');
    [...page().querySelectorAll('button')].find((b) => b.textContent!.includes('Start again'))!.click();
    await harness.fixture.whenStable();
    expect(page().textContent).toContain('Question 1 of 3');
    expect(answers.answers()).toEqual({ life: ['widow'] });
  });

  it('counts answers to other questions as none', async () => {
    TestBed.inject(BenefitsService).set({ life: ['widow'] });
    await open('/exams?show=exams');
    expect(section('state').length).toBe(2);
  });

  it('shows one exam with its rules, stages, dates and notice', async () => {
    await open('/exams/group-1');
    expect(page().querySelector('h1')!.textContent).toContain('Group I');
    for (const s of ['18 to 32', 'A degree', 'Written exam', '25 April 2025', 'Notice of 2025', 'never sold']) expect(page().textContent).toContain(s);
    expect([...page().querySelectorAll('a')].map((a) => a.getAttribute('href'))).toEqual(expect.arrayContaining(['https://apply.tnpscexams.in/', 'https://tnpsc.gov.in/g4', '/exams/group-4']));
    expect(page().querySelector('.verdict')).toBeNull();
    expect(document.title).toContain('Group I: age limit');
  });

  it('marks the rules by the answers', async () => {
    TestBed.inject(BenefitsService).set({ age: ['30'], passed: ['10'], community: ['bc'] });
    await open('/exams/group-1');
    expect(page().querySelector('.verdict')!.textContent).toContain('does not fit you');
    expect([...page().querySelectorAll('[data-fit]')].map((e) => e.getAttribute('data-fit'))).toEqual(['yes', 'no']);
  });

  it('says so when no date is announced, and keeps an unknown address out of search', async () => {
    await open('/exams/constable');
    expect(page().textContent).toContain('No date is announced now');
    await harness.navigateByUrl('/exams/nothing');
    await harness.fixture.whenStable();
    expect(page().textContent).toContain('We have no exam at this address.');
    expect(document.querySelector('meta[name="robots"]')!.getAttribute('content')).toContain('noindex');
  });

  it('reads in Tamil', async () => {
    const i18n = TestBed.inject(I18nService);
    i18n.toggle();
    await vi.waitFor(() => expect(i18n.lang()).toBe('ta'));
    await open('/exams?show=exams');
    expect(page().querySelector('h1')!.textContent).toContain('எனக்கு ஏற்ற அரசு வேலைகள் எவை?');
    expect(section('state')[0]).toBe('குரூப் IV');
    i18n.toggle();
  });
});
