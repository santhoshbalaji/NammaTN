import { provideHttpClient, withXhr } from '@angular/common/http';
import { HttpTestingController, provideHttpClientTesting } from '@angular/common/http/testing';
import { ComponentFixture, TestBed } from '@angular/core/testing';
import { Router, provideRouter } from '@angular/router';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { AuthService } from '../../core/auth/auth.service';
import { ToastService } from '../../ui/toast.service';
import { EMPTY_DRAFT, PetitionDraft, bodyCounts, bodyMinimum, readDraft, writeDraft } from './petition-draft';
import { PetitionStartComponent } from './petition-start.component';

const KEY = 'nammatn-petition-draft';

/** A finished draft, waiting to be checked. */
const DRAFT: PetitionDraft = {
  ...EMPTY_DRAFT, choice: 'change', step: 2, title: 'A reading room for every taluk',
  body: 'Students in our taluk travel very far to read. Please open a public library with evening hours.',
  district: '3', area: 'Ponneri', department: 'school-education',
};

const checked = (over: object = {}) => ({ problems: [], warnings: [], similar: [], ...over });

function setup(options: { draft?: Partial<PetitionDraft> | null; signedIn?: boolean } = {}) {
  if (options.draft !== null && options.draft) writeDraft({ ...EMPTY_DRAFT, ...options.draft });
  TestBed.configureTestingModule({
    providers: [provideHttpClient(withXhr()), provideHttpClientTesting(), provideRouter([])],
  });
  Object.defineProperty(TestBed.inject(AuthService), 'isAuthenticated', { value: () => options.signedIn ?? true });
  const router = TestBed.inject(Router);
  const navigate = vi.spyOn(router, 'navigate').mockResolvedValue(true);
  const toast = vi.spyOn(TestBed.inject(ToastService), 'success').mockImplementation(() => undefined as never);
  const f = TestBed.createComponent(PetitionStartComponent);
  f.detectChanges();
  const http = TestBed.inject(HttpTestingController);
  for (const r of http.match((q) => q.url.endsWith('/districts'))) r.flush([{ id: 3, name: 'Thiruvallur', nameLocal: 'திருவள்ளூர்' }]);
  for (const r of http.match((q) => q.url.endsWith('/catalog'))) r.flush([{ id: 'school-education', name: 'School Education' }]);
  return { f, http, navigate, toast };
}

async function settle(f: ComponentFixture<unknown>): Promise<HTMLElement> {
  f.detectChanges();
  await f.whenStable();
  f.detectChanges();
  return f.nativeElement as HTMLElement;
}

const button = (el: HTMLElement, text: string) =>
  [...el.querySelectorAll<HTMLButtonElement>('button')].find((b) => b.textContent!.trim() === text)!;

const links = (el: HTMLElement) => [...el.querySelectorAll('.ps-answer a')].map((a) => a.getAttribute('href'));

function submit(el: HTMLElement): void {
  el.querySelector('form')!.dispatchEvent(new Event('submit'));
}

beforeEach(() => sessionStorage.clear());
afterEach(() => {
  TestBed.resetTestingModule();
  vi.restoreAllMocks();
  sessionStorage.clear();
});

describe('petition start: what is this about', () => {
  async function pick(value: number) {
    const s = setup();
    let el = await settle(s.f);
    expect(el.querySelectorAll('h1').length).toBe(1);
    el.querySelectorAll<HTMLInputElement>('.ps-choices input[type="radio"]')[value].click();
    el = await settle(s.f);
    return { ...s, el };
  }

  it('sends a problem at a place to /report', async () => {
    const { el } = await pick(0);
    expect(links(el)).toEqual(['/report']);
    expect(button(el, 'Continue')).toBeUndefined();
  });

  it('sends a personal request to the CM Helpline, with no other outside link', async () => {
    const { el } = await pick(1);
    expect(links(el)).toEqual(['https://cmhelpline.tnega.org/portal/en/home', 'tel:1100', '/departments/mudhalvarin-mugavari']);
    expect(button(el, 'Continue')).toBeUndefined();
  });

  it('goes on to writing for a change many people want', async () => {
    const { el, f } = await pick(2);
    button(el, 'Continue').click();
    const next = await settle(f);
    expect(next.querySelector('#ps-title')).not.toBeNull();
    expect(next.textContent).toContain('Your first name and district will be public');
  });
});

describe('petition start: writing', () => {
  it('counts words and letters as the server does', () => {
    expect(bodyCounts('தெரு சாலை https://example.com/a-long-link')).toEqual({ words: 2, letters: 4 });
    const clear = 'Open a government hospital in Perumbakkam village';
    const short = { minWords: 5, minLetters: 25 }, full = { minWords: 12, minLetters: 60 };
    expect(bodyMinimum({ title: clear, district: 'statewide', area: '' })).toEqual(short);
    expect(bodyMinimum({ title: clear, district: '3', area: 'Perumbakkam' })).toEqual(short);
    expect(bodyMinimum({ title: clear, district: '3', area: ' ' })).toEqual(full);
    expect(bodyMinimum({ title: 'Hospital needed', district: 'statewide', area: '' })).toEqual(full);
  });

  it('says how much is still needed until the minimum is met', async () => {
    const { f } = setup({ draft: { ...DRAFT, body: 'Too short' } });
    let el = await settle(f);
    expect(el.querySelector('#ps-body-hint')!.textContent).toContain('So far 2 words, 8 letters');
    f.componentInstance.patch({ body: DRAFT.body }, 'body');
    el = await settle(f);
    expect(el.querySelector('#ps-body-hint')!.textContent).toContain(`${DRAFT.body.length} / 5,000`);
  });

  it('brings a kept draft back after a sign-in', async () => {
    const { f } = setup({ draft: DRAFT });
    const el = await settle(f);
    expect(el.querySelector<HTMLInputElement>('#ps-title')!.value).toBe(DRAFT.title);
    expect(el.querySelector<HTMLTextAreaElement>('#ps-body')!.value).toBe(DRAFT.body);
    expect(el.querySelector<HTMLSelectElement>('#ps-place')!.value).toBe('3');
    expect(el.querySelector<HTMLInputElement>('#ps-area')!.value).toBe('Ponneri');
    expect(el.querySelector<HTMLSelectElement>('#ps-dept')!.value).toBe('school-education');
  });

  it('starts clean when the kept draft cannot be read', () => {
    sessionStorage.setItem(KEY, '{not json');
    expect(readDraft()).toEqual(EMPTY_DRAFT);
  });

  it('asks a guest to sign in before the check, keeping the draft', async () => {
    const { f, http, navigate } = setup({ draft: DRAFT, signedIn: false });
    const el = await settle(f);
    expect(button(el, 'Sign in to continue')).toBeDefined();
    submit(el);
    expect(navigate).toHaveBeenCalledWith(['/login'], { queryParams: { returnUrl: '/makkal-arangam/new' } });
    http.expectNone((r) => r.url.includes('/petitions'));
    expect(readDraft().title).toBe(DRAFT.title);
  });
});

describe('petition start: check and publish', () => {
  async function check(response: object) {
    const s = setup({ draft: DRAFT });
    let el = await settle(s.f);
    submit(el);
    const request = s.http.expectOne((r) => r.url.endsWith('/petitions/check'));
    expect(request.request.body).toEqual({
      title: DRAFT.title, body: DRAFT.body, statewide: false, districtId: 3, area: 'Ponneri',
    });
    request.flush(response);
    el = await settle(s.f);
    return { ...s, el };
  }

  it('puts each problem under its field and moves to the first', async () => {
    const { el, f } = await check(checked({
      problems: [{ code: 'place_required', field: 'place' }, { code: 'title_short', field: 'title' }],
    }));
    expect(el.querySelector('#ps-title-errors')!.textContent).toContain('The title is too short.');
    expect(el.querySelector('#ps-place-errors')!.textContent).toContain('Choose a district, or Statewide.');
    expect(el.querySelector('#ps-title')!.getAttribute('aria-invalid')).toBe('true');
    expect(el.querySelector('#ps-title')!.getAttribute('aria-describedby')).toContain('ps-title-errors');
    // Typing in a field clears what was said about it.
    f.componentInstance.patch({ title: 'A better title' }, 'title');
    const next = await settle(f);
    expect(next.querySelector('#ps-title-errors')!.textContent!.trim()).toBe('');
    expect(next.querySelector('#ps-place-errors')!.textContent).toContain('Choose a district');
  });

  it('uses the server’s sentence for a code this page does not know', async () => {
    const { el, f, http } = await check(checked());
    button(el, 'Publish petition').click();
    http.expectOne((r) => r.method === 'POST' && r.url.endsWith('/petitions')).flush(
      { error: 'A new rule from the server.', code: 'petition_quality', problems: [{ code: 'brand_new', field: 'body' }] },
      { status: 422, statusText: 'Unprocessable' },
    );
    const next = await settle(f);
    expect(next.querySelector('#ps-body-errors')!.textContent).toContain('A new rule from the server.');
  });

  it('publishes, clears the draft and opens the new petition', async () => {
    const { el, f, http, navigate, toast } = await check(checked());
    expect(el.textContent).toContain('Your first name and district will be public');
    button(el, 'Publish petition').click();
    const request = http.expectOne((r) => r.method === 'POST' && r.url.endsWith('/petitions'));
    expect(request.request.body.departmentSlug).toBe('school-education');
    request.flush({ id: 41 }, { status: 201, statusText: 'Created' });
    await settle(f);
    expect(toast).toHaveBeenCalled();
    expect(navigate).toHaveBeenCalledWith(['/makkal-arangam', 41]);
    expect(sessionStorage.getItem(KEY)).toBeNull();
  });

  it('says a post held for review is saved and will be checked, and still opens it', async () => {
    const { el, f, http, navigate, toast } = await check(checked());
    const info = vi.spyOn(TestBed.inject(ToastService), 'info').mockImplementation(() => undefined as never);
    button(el, 'Publish petition').click();
    http.expectOne((r) => r.method === 'POST' && r.url.endsWith('/petitions')).flush(
      { id: 42, displayStatus: 'hidden', hiddenReason: 'review', reviewReasons: ['new_account'] },
      { status: 201, statusText: 'Created' },
    );
    await settle(f);
    expect(info).toHaveBeenCalledWith('Petition saved. NammaTN will check it before it goes public; you will be told.');
    expect(toast).not.toHaveBeenCalled();
    expect(navigate).toHaveBeenCalledWith(['/makkal-arangam', 42]);
    expect(sessionStorage.getItem(KEY)).toBeNull();
  });

  it('keeps the draft and says so when publishing fails', async () => {
    const { el, f, http } = await check(checked());
    button(el, 'Publish petition').click();
    http.expectOne((r) => r.method === 'POST' && r.url.endsWith('/petitions'))
      .flush({ error: 'too many requests' }, { status: 429, statusText: 'Too Many Requests' });
    const next = await settle(f);
    expect(next.textContent).toContain('You have started several petitions.');
    expect(readDraft().title).toBe(DRAFT.title);
  });

  it('says when the account can post again on its own limit, and keeps the draft', async () => {
    const { el, f, http, navigate } = await check(checked());
    const error = vi.spyOn(TestBed.inject(ToastService), 'error').mockImplementation(() => undefined as never);
    button(el, 'Publish petition').click();
    http.expectOne((r) => r.method === 'POST' && r.url.endsWith('/petitions')).flush(
      { error: 'you have started as many petitions as you can for now', code: 'petition_quota', retryAfterSeconds: 7200 },
      { status: 429, statusText: 'Too Many Requests', headers: { 'Retry-After': '7200' } },
    );
    const next = await settle(f);
    expect(error).toHaveBeenCalledTimes(1);
    expect(error.mock.calls[0][0]).toMatch(
      /^You have started as many petitions as you can for now\. You can post again after .+\. Your draft is kept\.$/);
    expect(next.textContent).not.toContain('You have started several petitions.');
    expect(navigate).not.toHaveBeenCalled();
    expect(readDraft().title).toBe(DRAFT.title);
    // Still on the last step, so it can be posted later from here.
    expect(button(next, 'Publish petition')).toBeDefined();
  });

  it('offers a similar petition to sign instead', async () => {
    const { el, f, http, navigate } = await check(checked({
      warnings: ['similar'],
      similar: [{ id: 9, title: 'A library in every taluk', signatureCount: 12, districtName: 'Thiruvallur', statewide: false }],
    }));
    expect(el.textContent).toContain('A petition like this may already exist');
    expect(button(el, 'Publish petition').disabled).toBe(true);
    button(el, 'Sign this one').click();
    http.expectOne((r) => r.method === 'POST' && r.url.endsWith('/petitions/9/sign'))
      .flush({ id: 9, signatureCount: 13, signed: true, displayStatus: 'gathering', milestoneReached: false });
    await settle(f);
    expect(navigate).toHaveBeenCalledWith(['/makkal-arangam', 9]);
    expect(sessionStorage.getItem(KEY)).toBeNull();
  });

  it('holds publishing until each suggestion is passed', async () => {
    const { el, f } = await check(checked({
      warnings: ['looks_personal', 'looks_like_place_problem', 'similar'],
      similar: [{ id: 9, title: 'A library in every taluk', signatureCount: 1, districtName: '', statewide: true }],
    }));
    expect(el.querySelector('a[href="tel:1100"]')).not.toBeNull();
    expect(el.querySelector('a[href="/report"]')).not.toBeNull();
    expect(el.textContent).toContain('Answer each suggestion above to publish.');
    button(el, 'Mine is different').click();
    let next = await settle(f);
    expect(button(next, 'Publish petition').disabled).toBe(true);
    button(next, 'This is for many people — continue').click();
    next = await settle(f);
    button(next, 'This is for many people — continue').click();
    next = await settle(f);
    expect(button(next, 'Publish petition').disabled).toBe(false);
  });

  it('asks for a reason and for personal details to be removed', async () => {
    const { el, f } = await check(checked({ warnings: ['thin_details', 'personal_details'] }));
    expect(el.textContent).toContain('Say why it matters');
    expect(el.textContent).toContain('Remove personal details');
    expect(button(el, 'Publish petition').disabled).toBe(true);
    button(el, 'Publish as it is').click();
    let next = await settle(f);
    expect(button(next, 'Publish petition').disabled).toBe(true);
    button(next, 'Nothing personal in it — continue').click();
    next = await settle(f);
    expect(button(next, 'Publish petition').disabled).toBe(false);
  });
});
