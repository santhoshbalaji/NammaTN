import { provideHttpClient, withXhr } from '@angular/common/http';
import { HttpTestingController, provideHttpClientTesting } from '@angular/common/http/testing';
import { ComponentRef, Type } from '@angular/core';
import { TestBed } from '@angular/core/testing';
import { provideRouter } from '@angular/router';
import { beforeEach, describe, expect, it } from 'vitest';
import { AuthService } from '../../core/auth/auth.service';
import type { IssueDetail } from '../../core/issues/issue.models';
import type { XRecipient } from '../../core/social/social.service';
import { IssueAuthorityComponent } from './issue-authority.component';
import { IssueVerificationComponent } from './issue-verification.component';

// The report page's two shared bands: the slim verification strip and the
// "Relevant public authority" list.

const ISSUE = {
  id: 7, title: 'Street light', displayStatus: 'unverified', severity: 'low', isReporter: false,
  reportStatus: 'pending', reportConfirms: 1, reportDisputes: 0, fixStatus: 'none', fixConfirms: 0, fixDisputes: 0,
  acId: 39, acName: 'Sholinghur', mlaName: 'G. Kapil', mlaParty: 'TVK', mpName: 'Dr. S Jagathratchakan', mpParty: 'DMK',
  routedTo: { departmentSlug: 'maws', departmentName: 'Municipal Administration', officeName: 'Chennai District Collectorate', localBodyName: 'Greater Chennai Corporation' },
} as unknown as IssueDetail;
const x = (role: string, handle: string, label: string) => ({ role, handle, label }) as unknown as XRecipient;

function render<T>(type: Type<T>, inputs: Record<string, unknown>) {
  const f = TestBed.createComponent(type);
  const set = (more: Record<string, unknown>) => {
    for (const [k, v] of Object.entries(more)) (f.componentRef as ComponentRef<T>).setInput(k, v);
    f.detectChanges();
  };
  set(inputs);
  const el = f.nativeElement as HTMLElement;
  return { f, el, set, text: () => (el.textContent ?? '').replace(/\s+/g, ' '), button: (label: string) => [...el.querySelectorAll('button')].find((b) => b.textContent?.trim() === label) };
}

beforeEach(() => {
  TestBed.configureTestingModule({ providers: [provideHttpClient(withXhr()), provideHttpClientTesting(), provideRouter([])] });
});

function signIn(): void {
  TestBed.inject(AuthService).fetchMe().subscribe();
  TestBed.inject(HttpTestingController).expectOne((r) => r.url.endsWith('/auth/me')).flush({ id: 'u', roles: [] });
}

describe('app-issue-verification', () => {
  it('asks a signed-out visitor to sign in, and shows the tally', () => {
    const { el, text } = render(IssueVerificationComponent, { issue: ISSUE });
    expect(el.querySelector('a[href^="/login"]')?.textContent).toContain('Sign in to confirm');
    expect(el.querySelectorAll('.iv-slots i.on')).toHaveLength(1);
    expect(text()).toContain('1 confirmed');
    expect(text()).toContain("The reporter hasn't marked this fixed yet.");
    expect(el.querySelector('h2')?.textContent).toBe('Community verification');
  });

  it('renders every report and fix state without failing', () => {
    const r = render(IssueVerificationComponent, { issue: ISSUE, level: 3 });
    expect(r.el.querySelector('h3')).not.toBeNull();
    for (const reportStatus of ['pending', 'verified', 'disputed']) {
      for (const fixStatus of ['none', 'pending', 'verified', 'disputed']) {
        r.set({ issue: { ...ISSUE, reportStatus, fixStatus } });
        expect(r.el.querySelectorAll('.iv-state'), `${reportStatus}/${fixStatus}`).toHaveLength(2);
        expect([...r.el.querySelectorAll('.iv-state')].every((s) => s.textContent?.trim())).toBe(true);
      }
    }
  });

  it('sends a vote, withdraws it on a second press and reports the new state', () => {
    signIn();
    const r = render(IssueVerificationComponent, { issue: ISSUE });
    const http = TestBed.inject(HttpTestingController);
    const seen: IssueDetail[] = [];
    r.f.componentInstance.changed.subscribe((i) => seen.push(i));
    r.button('Confirm')!.click();
    const vote = http.expectOne((q) => q.url.includes('/issues/7/') && q.method === 'POST');
    vote.flush({ ...ISSUE, myReportVote: 'confirm' });
    expect(seen.at(-1)?.myReportVote).toBe('confirm');
    r.set({ issue: seen.at(-1) });
    expect(r.button('Confirm')!.getAttribute('aria-pressed')).toBe('true');
    r.button('Confirm')!.click();
    http.expectOne((q) => q.url.includes('/issues/7/') && q.method === 'DELETE');
  });

  it('never lets the reporter vote, and opens the fix form for them', () => {
    signIn();
    const r = render(IssueVerificationComponent, { issue: { ...ISSUE, isReporter: true } });
    expect(r.button('Confirm')).toBeUndefined();
    r.button('Mark as fixed')!.click();
    r.f.detectChanges();
    expect(r.el.querySelector('textarea')).not.toBeNull();
  });

  it('keeps how verification works behind its button', () => {
    const r = render(IssueVerificationComponent, { issue: ISSUE });
    const how = r.button('How this works')!;
    const body = r.el.querySelector<HTMLElement>('#' + how.getAttribute('aria-controls'))!;
    expect(body.hidden).toBe(true);
    how.click();
    r.f.detectChanges();
    expect(body.hidden).toBe(false);
    expect(body.textContent).toContain('Citizens update this status, not a department.');
  });
});

describe('app-issue-authority', () => {
  const ministers = [{ id: 1, name: 'N. Anand', position: 'Minister', slug: 'n-anand' }];

  it('says nothing was sent, and lists each office and person once', () => {
    const { el, text } = render(IssueAuthorityComponent, {
      issue: ISSUE, collector: 'Tmt N. Priya, IAS', ministers,
      x: [x('minister', 'BussyAnand', 'Thiru N Anand'), x('minister', 'Other', 'K. Vignesh'), x('cm_office', 'CMOTamilnadu', 'Chief Minister’s Office')],
    });
    expect(text()).toContain('This report was not sent to or acknowledged by');
    const names = [...el.querySelectorAll('.ui-rr-name')].map((n) => n.textContent?.replace(/\s+/g, ' ').trim());
    expect(names).toEqual(['Municipal Administration', 'Tmt N. Priya, IAS', 'G. Kapil · TVK', 'Dr. S Jagathratchakan · DMK', 'N. Anand', 'K. Vignesh', 'Chief Minister’s Office']);
    expect(text().match(/@BussyAnand/g)).toHaveLength(1);
  });

  it('puts the local body’s own account apart from the department’s', () => {
    const { f } = render(IssueAuthorityComponent, { issue: ISSUE, x: [x('institution', 'chennaicorp', 'Chennai Corporation'), x('institution', 'TNMAWS', 'MAWS Department')] });
    const { local, dept } = f.componentInstance.institutions();
    expect([local.map((h) => h.handle), dept.map((h) => h.handle)]).toEqual([['chennaicorp'], ['TNMAWS']]);
  });

  it('folds the representatives behind a labelled button', () => {
    const r = render(IssueAuthorityComponent, { issue: ISSUE, ministers });
    const fold = r.el.querySelector<HTMLButtonElement>('.ia-fold')!;
    expect(fold.textContent).toContain('G. Kapil, Dr. S Jagathratchakan, N. Anand');
    expect(fold.getAttribute('aria-expanded')).toBe('false');
    fold.click();
    r.f.detectChanges();
    expect(fold.getAttribute('aria-expanded')).toBe('true');
    expect(r.el.querySelector('#' + fold.getAttribute('aria-controls'))?.classList).not.toContain('ia-folded');
  });

  it('works with no routing and no representatives', () => {
    const { el, text } = render(IssueAuthorityComponent, { issue: { ...ISSUE, routedTo: undefined, acId: undefined, acName: '', mlaName: '', mpName: '' } });
    expect(text()).toContain('Classification pending.');
    expect(el.querySelector('.ia-reps')).toBeNull();
  });

  it('leaves public-record links out inside a staff portal', () => {
    const { el } = render(IssueAuthorityComponent, { issue: ISSUE, ministers: [], records: false });
    expect(el.querySelector('a[href$="/dashboard"]')).toBeNull();
  });
});
