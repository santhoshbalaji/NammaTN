import { provideHttpClient, withXhr } from '@angular/common/http';
import { HttpTestingController, provideHttpClientTesting } from '@angular/common/http/testing';
import { TestBed } from '@angular/core/testing';
import { provideRouter } from '@angular/router';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { IssueXTrackerComponent } from './issue-x-tracker.component';
import { XTracker } from '../../core/social/social.service';

const tracker = (over: Partial<XTracker> = {}): XTracker => ({
  issueId: 42, eligible: true, resolved: false, ageDays: 15, isReporter: true, hashtag: 'NammaTN',
  dueStage: 'escalation_minister',
  stages: [
    { stage: 'initial', days: 0, dueAt: '2026-10-20T00:00:00Z', posted: true },
    { stage: 'followup', days: 7, dueAt: '2026-10-27T00:00:00Z', posted: false },
    { stage: 'escalation_minister', days: 14, dueAt: '2026-11-03T00:00:00Z', posted: false },
    { stage: 'escalation_cm', days: 30, dueAt: '2026-11-19T00:00:00Z', posted: false },
  ],
  draft: {
    stage: 'escalation_minister', text: '15 days and still no resolution. Escalating to @FixtureMinister @chennaicorp: Streetlight out. #NammaTN',
    url: 'https://nammatn.in/i/42', mentions: ['FixtureMinister', 'chennaicorp'], inReplyTo: '101',
    intentUrl: 'https://x.com/intent/post?text=x', weighted: 120,
    recipients: [
      { role: 'minister', label: 'Minister X', handle: 'FixtureMinister', sourceUrl: 'https://www.tn.gov.in/' },
      { role: 'institution', label: 'Greater Chennai Corporation', handle: 'chennaicorp' },
    ],
  },
  missing: [{ role: 'mla', label: 'MLA, Perambur' }],
  authorities: [
    { role: 'institution', label: 'Greater Chennai Corporation', handle: 'chennaicorp' },
    { role: 'minister', label: 'Minister X', handle: 'FixtureMinister' },
  ],
  posts: [{ id: 1, postId: '101', url: 'https://x.com/citizen_a/status/101', stage: 'initial', authorHandle: 'citizen_a', authorName: 'A Citizen', text: 'Streetlight out @chennaicorp', mentions: ['chennaicorp'], byReporter: true, official: false, recordedAt: '2026-10-20T10:00:00Z', canRemove: true }],
  responses: [{ id: 7, postId: '202', url: 'https://x.com/chennaicorp/status/202', stage: 'response', authorHandle: 'chennaicorp', authorName: 'GCC', text: 'Forwarded to the zonal engineer.', mentions: [], byReporter: false, official: true, officialLabel: 'Greater Chennai Corporation', recordedAt: '2026-10-21T10:00:00Z', canRemove: false }],
  ...over,
});

/** ui-dialog renders in the CDK overlay container, outside the fixture element. */
const clearOverlay = () => document.querySelectorAll('.cdk-overlay-container').forEach((n) => n.remove());

describe('Issue X tracker', () => {
  afterEach(() => { TestBed.inject(HttpTestingController).verify(); TestBed.resetTestingModule(); vi.restoreAllMocks(); clearOverlay(); });

  function setup(t: XTracker) {
    TestBed.configureTestingModule({ imports: [IssueXTrackerComponent], providers: [provideHttpClient(withXhr()), provideHttpClientTesting(), provideRouter([])] });
    const f = TestBed.createComponent(IssueXTrackerComponent);
    f.componentRef.setInput('issueId', 42);
    f.detectChanges();
    const http = TestBed.inject(HttpTestingController);
    http.expectOne((r) => r.url === '/api/v1/issues/42/x').flush(t);
    f.detectChanges();
    return { f, http, c: f.componentInstance, el: f.nativeElement as HTMLElement };
  }

  it('renders only a Post on X button on the page; steps, composer and timeline live in the dialog', () => {
    const { el, c, f } = setup(tracker());
    const btn = el.querySelector('.x-btn') as HTMLButtonElement;
    expect(btn.textContent).toContain('Post on X');
    expect(btn.querySelector('.cnt')?.textContent).toBe('2');
    expect(btn.querySelector('.due')).not.toBeNull();
    expect(el.querySelector('.ladder')).toBeNull();
    expect(el.querySelector('.timeline')).toBeNull();
    btn.click();
    f.detectChanges();
    expect(c.dialogOpen()).toBe(true);
    const dialog = document.querySelector('[role="dialog"]') as HTMLElement;
    expect(dialog.querySelector('.ui-dlg-titles p')?.textContent).toContain('Day 15');
    expect(dialog.querySelector('.ladder li.due')?.textContent).toContain('Minister');
    expect(dialog.querySelector('.compose')).not.toBeNull();
    const text = dialog.textContent ?? '';
    expect(text).toContain('@FixtureMinister');
    expect(text).toContain('MLA, Perambur');
    expect(text).toContain('Forwarded to the zonal engineer.');
    expect(dialog.querySelectorAll('.timeline .post').length).toBe(2);
    expect(dialog.querySelector('.post.official .badge')?.textContent).toContain('Greater Chennai Corporation');
  });

  it("opens X's composer with the edited text, link and thread reply target", () => {
    const { c } = setup(tracker());
    const open = vi.spyOn(window, 'open').mockReturnValue(null);
    c.text.set('Edited text @FixtureMinister');
    c.openX();
    const url = new URL(open.mock.calls[0][0] as string);
    expect(url.origin + url.pathname).toBe('https://x.com/intent/post');
    expect(url.searchParams.get('text')).toBe('Edited text @FixtureMinister');
    expect(url.searchParams.get('url')).toBe('https://nammatn.in/i/42');
    expect(url.searchParams.get('in_reply_to')).toBe('101');
    expect(c.opened()).toBe(true);
  });

  it('blocks posting over the weighted limit', () => {
    const { c } = setup(tracker());
    const open = vi.spyOn(window, 'open').mockReturnValue(null);
    c.text.set('த'.repeat(300));
    expect(c.weight()).toBeGreaterThan(280);
    c.openX();
    expect(open).not.toHaveBeenCalled();
  });

  it('never offers a draft for ineligible (confidential/private) reports', () => {
    const { el, c } = setup(tracker({ eligible: false, draft: undefined, posts: [], responses: [] }));
    expect(el.querySelector('.compose')).toBeNull();
    expect(el.querySelector('.x-btn')).toBeNull();
    expect(c.statusText(c.state()!)).toContain('not prepared for X');
  });

  it('hands the verified official accounts to the page and confirms a linked post in the dialog', () => {
    TestBed.configureTestingModule({ imports: [IssueXTrackerComponent], providers: [provideHttpClient(withXhr()), provideHttpClientTesting(), provideRouter([])] });
    const f = TestBed.createComponent(IssueXTrackerComponent);
    const seen: unknown[] = [];
    f.componentInstance.authorities.subscribe((a) => seen.push(a));
    f.componentRef.setInput('issueId', 42);
    f.detectChanges();
    const http = TestBed.inject(HttpTestingController);
    http.expectOne((r) => r.url === '/api/v1/issues/42/x').flush(tracker());
    expect(seen.at(-1)).toEqual(tracker().authorities);
    const c = f.componentInstance;
    c.openComposer();
    c.postUrl = 'https://x.com/a/status/1';
    c.record();
    http.expectOne('/api/v1/issues/42/x/posts').flush({}, { status: 201, statusText: 'Created' });
    http.expectOne((r) => r.url === '/api/v1/issues/42/x').flush(tracker());
    expect(c.dialogOpen()).toBe(true);
    expect(c.notice()).toContain('Your post is linked');
  });

  it('tolerates null lists from the API (no missing offices) without breaking rendering', () => {
    const t = tracker({ missing: null as unknown as XTracker['missing'], authorities: null as unknown as XTracker['authorities'] });
    const { el, c, f } = setup(t);
    c.openComposer();
    f.detectChanges();
    expect(document.querySelector('.compose')).not.toBeNull();
    expect(document.querySelector('.missing')).toBeNull();
    c.openFeedback('wrong', { role: 'institution', label: 'GCC', handle: 'chennaicorp' });
    f.detectChanges();
    expect(document.querySelector('.feedback')).not.toBeNull();
  });

  it('shows the latest posts until expanded', () => {
    const many = Array.from({ length: 4 }, (_, n) => ({ ...tracker().posts[0], id: n + 1, postId: String(200 + n), recordedAt: `2026-10-2${n}T10:00:00Z` }));
    const { el, f, c } = setup(tracker({ posts: many, responses: [] }));
    c.openComposer();
    f.detectChanges();
    expect(document.querySelectorAll('.timeline .post').length).toBe(2);
    (document.querySelector('.more') as HTMLButtonElement).click();
    f.detectChanges();
    expect(document.querySelectorAll('.timeline .post').length).toBe(4);
  });
});

describe('Issue X tracker image', () => {
  afterEach(() => { TestBed.inject(HttpTestingController).verify(); TestBed.resetTestingModule(); });

  it('describes the escalation on the image: current step, done steps and tagged handles', () => {
    TestBed.configureTestingModule({ imports: [IssueXTrackerComponent], providers: [provideHttpClient(withXhr()), provideHttpClientTesting(), provideRouter([])] });
    const c = TestBed.createComponent(IssueXTrackerComponent).componentInstance as unknown as {
      accountability(t: XTracker): { headline: string; steps: { label: string; state: string }[]; tagged: string[] };
    };
    const a = c.accountability(tracker());
    expect(a.headline).toBe('Day 15 · Escalated to the Minister');
    expect(a.steps.map((s) => s.state)).toEqual(['done', 'next', 'now', 'next']);
    expect(a.tagged).toEqual(['FixtureMinister', 'chennaicorp']);
  });
});

describe('Issue X tracker tag editing and feedback', () => {
  afterEach(() => { TestBed.inject(HttpTestingController).verify(); TestBed.resetTestingModule(); vi.restoreAllMocks(); clearOverlay(); });

  function setup(t: XTracker) {
    TestBed.configureTestingModule({ imports: [IssueXTrackerComponent], providers: [provideHttpClient(withXhr()), provideHttpClientTesting(), provideRouter([])] });
    const f = TestBed.createComponent(IssueXTrackerComponent);
    f.componentRef.setInput('issueId', 42);
    f.detectChanges();
    const http = TestBed.inject(HttpTestingController);
    http.expectOne((r) => r.url === '/api/v1/issues/42/x').flush(t);
    f.detectChanges();
    return { f, http, c: f.componentInstance, el: f.nativeElement as HTMLElement };
  }

  it('removing and adding tags edits the post text and the composer link', () => {
    const { c } = setup(tracker());
    const open = vi.spyOn(window, 'open').mockReturnValue(null);
    c.removeTag('chennaicorp');
    expect(c.text()).not.toContain('@chennaicorp');
    expect(c.tags().map((x) => x.handle)).toEqual(['FixtureMinister']);
    c.newTag = '@gcc_zone6';
    c.addTag();
    expect(c.text()).toContain('@FixtureMinister @gcc_zone6');
    expect(c.tags().at(-1)).toMatchObject({ handle: 'gcc_zone6', custom: true });
    expect(c.lastCustom()).toBe('gcc_zone6');
    c.newTag = 'not a handle!';
    c.addTag();
    expect(c.tagError()).toContain('1–15');
    c.openX();
    expect(new URL(open.mock.calls[0][0] as string).searchParams.get('text')).toContain('@gcc_zone6');
  });

  it('marks a past, never-posted step as skipped', () => {
    const { el, c, f } = setup(tracker());
    c.openComposer();
    f.detectChanges();
    const items = [...document.querySelectorAll('.ladder li')];
    expect(items[1].classList.contains('skipped')).toBe(true);
    expect(items[1].textContent).toContain('Skipped');
  });

  it('shows the next step to a reporter while nothing is due', () => {
    const { el, c, f } = setup(tracker({ dueStage: undefined, draft: undefined, nextStage: { stage: 'followup', days: 7, dueAt: '2099-01-01T00:00:00Z', posted: false } }));
    const btn = el.querySelector('.x-btn') as HTMLButtonElement;
    expect(btn.textContent).toContain('On X');
    expect(btn.querySelector('.due')).toBeNull();
    btn.click();
    f.detectChanges();
    expect(document.querySelector('.ui-dlg-titles p')?.textContent).toContain('7-day follow-up');
    expect(document.querySelector('.compose')).toBeNull();
    expect(c.dialogOpen()).toBe(true);
  });

  it('sends a missing-handle suggestion for the chosen office and a wrong-tag report', () => {
    const { c, http } = setup(tracker());
    c.openFeedback('missing', { role: 'mla', label: 'MLA, Perambur' });
    expect(c.fbOffice).toBe('mla|MLA, Perambur');
    c.fbHandle = '@PeramburMLA';
    c.fbSource = 'https://party.example/mla';
    c.sendFeedback();
    const req = http.expectOne('/api/v1/issues/42/x/handle-suggestions');
    expect(req.request.body).toMatchObject({ kind: 'missing', officeRole: 'mla', officeLabel: 'MLA, Perambur', handle: '@PeramburMLA', sourceUrl: 'https://party.example/mla' });
    req.flush(null, { status: 201, statusText: 'Created' });
    expect(c.feedback()).toBeNull();
    expect(c.notice()).toContain('Thank you');
    c.openFeedback('wrong', { role: 'institution', label: 'GCC', handle: 'chennaicorp' });
    c.fbOffice = 'other|'; c.fbOther = 'ignored for wrong';
    c.sendFeedback();
    expect(http.expectOne('/api/v1/issues/42/x/handle-suggestions').request.body).toMatchObject({ kind: 'wrong', currentHandle: 'chennaicorp' });
  });

  it('translates API errors by code', () => {
    const { c, http, f } = setup(tracker());
    c.postUrl = 'https://x.com/a/status/1';
    c.record();
    http.expectOne('/api/v1/issues/42/x/posts').flush({ error: 'raw english', code: 'x_unrelated' }, { status: 422, statusText: 'x' });
    f.detectChanges();
    expect(c.error()).toContain('does not link to this report');
  });
});
