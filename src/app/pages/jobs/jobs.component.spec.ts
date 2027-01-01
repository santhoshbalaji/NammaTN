import { provideHttpClient } from '@angular/common/http';
import { HttpTestingController, provideHttpClientTesting } from '@angular/common/http/testing';
import { TestBed } from '@angular/core/testing';
import { Router, provideRouter } from '@angular/router';
import { RouterTestingHarness } from '@angular/router/testing';
import { BenefitsService } from '../../core/benefits/benefits.service';
import type { JobBoard, JobRow } from '../../core/jobs/jobs.models';
import { I18nService } from '../../core/i18n/i18n.service';
import { aheadText, clockText, jobName, leftText, staleSources } from './job-text';
import { JobsComponent } from './jobs.component';

const job = (over: Partial<JobRow>): JobRow => ({
  id: 'x', source: 'district-salem', office: { en: 'Salem district administration', ta: 'சேலம் மாவட்ட நிர்வாகம்' }, group: 'health', title: 'A notice', posts: [], url: 'https://salem.nic.in/', ...over,
});
const salem = { district: { en: 'Salem', ta: 'சேலம்' }, districtSlug: 'salem' };
const BOARD: JobBoard = {
  now: '2026-12-23T20:15',
  open: [
    job({ id: 'n', ...salem, posts: [{ en: 'Staff Nurse', ta: 'செவிலியர்' }], lastDate: '2026-12-24', lastTime: '17:00', new: true, formUrl: 'https://cdn.s3waas.gov.in/f.pdf' }),
    job({ id: 'c', source: 'district-karur', group: 'welfare', district: { en: 'Karur', ta: 'கரூர்' }, districtSlug: 'karur', posts: [{ en: 'Case Worker', ta: 'வழக்குப் பணியாளர்' }], lastDate: '2027-01-05',
      read: { apply: ['post'], note: { en: 'Interview in Karur', ta: 'கரூரில் நேர்காணல்' }, posts: [
        { name: { en: 'Counsellor', ta: 'ஆலோசகர்' }, routes: [{ level: 'degree', text: { en: 'Any degree', ta: 'ஏதேனும் பட்டம்' } }], vacancies: 2, pay: { min: 20000, per: 'month' } },
        { name: { en: 'Cook', ta: 'சமையலர்' }, routes: [{ level: '8', text: { en: 'Class 8', ta: '8-ஆம் வகுப்பு' } }], vacancies: 1 },
        { name: { en: 'Guard', ta: 'காவலர்' }, routes: [{ level: '10', text: { en: 'Class 10', ta: '10-ஆம் வகுப்பு' } }] },
      ] } }),
    job({ id: 't', source: 'tnpsc', group: 'state', title: 'Combined Technical Services Examination', titleLocal: 'ஒருங்கிணைந்த தொழில்நுட்பப் பணிகள் தேர்வு', lastDate: '2027-01-06', urlLocal: 'https://tnpsc.gov.in/ta' }),
  ],
  ahead: [job({ id: 'p', source: 'tnpsc-planner', group: 'state', title: 'Group I', planned: true, posted: '2027-07-14', exam: '2027-10-03' })],
  groups: [{ key: 'state', name: { en: 'State exams', ta: 'மாநிலத் தேர்வுகள்' } }, { key: 'health', name: { en: 'Health', ta: 'சுகாதாரம்' } }, { key: 'welfare', name: { en: 'Welfare', ta: 'நலன்' } }],
  sources: [
    { key: 'tnpsc', name: { en: 'TNPSC', ta: 'TNPSC' }, url: 'https://tnpsc.gov.in', readAt: '2026-12-23T14:00:00Z' },
    { key: 'district-salem', name: { en: 'Salem district administration', ta: 'சேலம் மாவட்ட நிர்வாகம்' }, districtSlug: 'salem', url: 'https://salem.nic.in', readAt: '2026-12-23T14:00:00Z' },
    { key: 'district-karur', name: { en: 'Karur district administration', ta: 'கரூர் மாவட்ட நிர்வாகம்' }, districtSlug: 'karur', url: 'https://karur.nic.in', readAt: '2026-12-21T14:00:00Z' },
    { key: 'district-theni', name: { en: 'Theni district administration', ta: 'தேனி மாவட்ட நிர்வாகம்' }, districtSlug: 'theni', url: 'https://theni.nic.in', readAt: '2026-12-23T14:00:00Z' },
  ],
  questions: [
    { key: 'age', label: { en: 'Age?', ta: 'வயது?' }, type: 'number' },
    { key: 'passed', label: { en: 'Passed?', ta: 'படிப்பு?' }, type: 'one', options: ['10', 'degree'].map((value) => ({ value, label: { en: value, ta: value } })) },
  ],
  sites: [{ name: { en: 'SSC', ta: 'SSC' }, about: { en: 'x', ta: 'x' }, url: 'https://ssc.gov.in' }],
};

describe('government jobs', () => {
  let http: HttpTestingController;
  let harness: RouterTestingHarness;
  const page = () => harness.routeNativeElement as HTMLElement;
  const titles = () => [...page().querySelectorAll('.ui-lc-title')].map((e) => e.textContent!.trim());
  const open = async (url: string) => {
    harness = await RouterTestingHarness.create(url);
    http.expectOne((r) => r.url.endsWith('/jobs')).flush(BOARD);
    await harness.fixture.whenStable();
  };

  beforeEach(() => {
    TestBed.configureTestingModule({
      providers: [provideHttpClient(), provideHttpClientTesting(), provideRouter([{ path: 'jobs', component: JobsComponent }, { path: 'jobs/:district', component: JobsComponent }])],
    });
    http = TestBed.inject(HttpTestingController);
    sessionStorage.clear();
  });

  it('shows each post with its number, pay and rules, and says when a notice was not read', async () => {
    await open('/jobs');
    const cards = [...page().querySelectorAll('.dp-grid > li')].map((e) => e.textContent!.replace(/\s+/g, ' '));
    expect(cards[0]).toContain('We have not read this notice yet');
    expect(cards[1]).toContain('Counsellor2 posts · ₹20,000 a monthAny degree');
    expect(cards[1]).toContain('Show all 3 kinds of post');
    expect(cards[1]).not.toContain('Guard');
    expect(cards[1]).toContain('Interview in Karur');
    expect(cards[1]).toContain('How to apply: By post');
  });

  it('puts what fits the answers first, and keeps the answers out of the address', async () => {
    TestBed.inject(BenefitsService).set({ age: ['30'], passed: ['10'] });
    await open('/jobs');
    expect(titles()[0]).toBe('Guard, Cook, Counsellor');
    const first = page().querySelector('.dp-grid > li')!;
    expect(first.textContent).toContain('You may apply');
    expect([...first.querySelectorAll('app-job-posts strong')].map((e) => e.textContent)).toEqual(['Guard', 'Cook']);
    await harness.navigateByUrl('/jobs?fit=check');
    await harness.fixture.whenStable();
    expect(titles()).toEqual(['Staff Nurse', 'Combined Technical Services Examination']);
    expect(TestBed.inject(Router).url).toBe('/jobs?fit=check');
  });

  it('lists the open jobs with their last date, notice and form', async () => {
    await open('/jobs');
    expect(titles()).toEqual(['Staff Nurse', 'Case Worker', 'Combined Technical Services Examination']);
    const first = page().querySelector('.dp-grid li')!;
    expect(first.textContent).toContain('Ends tomorrow');
    expect(first.textContent).toMatch(/Last date: Thursday,? 24 December, 5:00.pm/i);
    expect([...first.querySelectorAll('a')].map((a) => a.getAttribute('href'))).toEqual(['https://salem.nic.in/', 'https://cdn.s3waas.gov.in/f.pdf']);
    expect(page().textContent).toContain('Government jobs are never sold');
  });

  it('names an official page that could not be read for a day', async () => {
    await open('/jobs');
    expect(page().textContent).toContain('so something new may be missing: Karur district administration');
  });

  it('puts the district first and keeps the exams open to everyone', async () => {
    await open('/jobs/salem');
    expect(titles()).toEqual(['Staff Nurse', 'Combined Technical Services Examination']);
    expect(page().querySelector('h1')!.textContent).toContain('Government jobs in Salem district');
    expect(page().textContent).not.toContain('Karur district administration');
  });

  it('says so when the district has nothing open, and when there is no such district', async () => {
    await open('/jobs/theni');
    expect(page().textContent).toContain('lists no open job now');
    const url = harness.navigateByUrl('/jobs/nowhere');
    await url;
    await harness.fixture.whenStable();
    expect(page().textContent).toContain('We have no district at this address.');
  });

  it('shows the exams ahead and filters by kind and word', async () => {
    await open('/jobs?view=ahead');
    expect(titles()).toEqual(['Group I']);
    expect(page().textContent).toContain('Notice planned for 14 July 2027');
    await harness.navigateByUrl('/jobs?kind=welfare');
    await harness.fixture.whenStable();
    expect(titles()).toEqual(['Case Worker']);
    await harness.navigateByUrl('/jobs?q=செவிலியர்');
    await harness.fixture.whenStable();
    expect(titles()).toEqual(['Staff Nurse']);
  });

  it('words names, days and hours', () => {
    const i18n = TestBed.inject(I18nService);
    const posts = ['A', 'B', 'C', 'D', 'E'].map((en) => ({ en, ta: en }));
    expect(jobName(job({ posts }), i18n)).toBe('A, B, C and 2 more');
    expect(jobName(job({ title: 'TAMIL NADU TEACHER ELIGIBILITY TEST' }), i18n)).toBe('Tamil Nadu Teacher Eligibility Test');
    expect(leftText('2026-12-23', job({ lastDate: '2026-12-23' }), i18n)).toBe('Last day today');
    expect(leftText('2026-12-23', job({}), i18n)).toBe('');
    expect(aheadText('2026-12-23', job({ exam: '2027-01-10' }), i18n)).toBe('Exam on 10 January 2027 · In 18 days');
    expect(clockText('17:45', i18n)).toMatch(/5:45.pm/i);
    expect(staleSources(BOARD.sources, Date.parse('2026-12-23T14:45:00Z')).map((s) => s.key)).toEqual(['district-karur']);
  });
});
