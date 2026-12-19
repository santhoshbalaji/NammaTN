import { provideHttpClient } from '@angular/common/http';
import { HttpTestingController, provideHttpClientTesting } from '@angular/common/http/testing';
import { TestBed } from '@angular/core/testing';
import { provideRouter } from '@angular/router';
import { afterEach, describe, expect, it } from 'vitest';
import type { CommitmentCandidate } from '../../core/announcements/commitment-review.service';
import { AdminCommitmentsReviewComponent } from './admin-commitments-review.component';

const CANDIDATE: CommitmentCandidate = {
  id: 7, sourceKey: 'tn-press-releases', sourceName: 'Government press releases (tn.gov.in)',
  url: 'https://cms.tn.gov.in/cms_migrated/document/press_release/pr261126_9999.pdf',
  title: 'Annapoorani Super-6 LPG reimbursement begins', publishedOn: '2026-11-26',
  commitmentIds: [20], pledges: ['Six free LPG cylinders a year'], registryIds: [], announcements: [], matched: ['annapoorani', 'lpg'],
  status: 'pending', createdAt: '2026-11-26T06:00:00Z',
};

describe('admin commitment evidence review', () => {
  afterEach(() => TestBed.resetTestingModule());

  function setup() {
    TestBed.configureTestingModule({ providers: [provideRouter([]), provideHttpClient(), provideHttpClientTesting()] });
    const f = TestBed.createComponent(AdminCommitmentsReviewComponent);
    const http = TestBed.inject(HttpTestingController);
    http.expectOne((r) => r.url.endsWith('/announcements/commitments')).flush([]);
    http.expectOne((r) => r.url.includes('/budget/') && r.url.includes('announcements')).flush([{ registryId: 'A-006', title: 'Vetri Laptop Scheme' }]);
    const q = http.expectOne((r) => r.url.endsWith('/admin/commitment-candidates'));
    expect(q.request.params.get('status')).toBe('pending');
    q.flush({ items: [CANDIDATE], sources: [{ key: 'tn-press-releases', name: 'Government press releases (tn.gov.in)', url: 'https://www.tn.gov.in/press_release.php', lastSuccessAt: '2026-11-27T00:30:00Z', lastItems: 34, lastMatches: 2 }] });
    f.detectChanges();
    return { f, http };
  }

  it('lists queued documents with their suggested pledge and freshness', () => {
    const { f } = setup();
    const text = (f.nativeElement as HTMLElement).textContent ?? '';
    expect(text).toContain('Annapoorani Super-6 LPG reimbursement begins');
    expect(text).toContain('Six free LPG cylinders a year');
    expect(text).toContain('34 documents read');
  });

  it('publishes only with a real summary, sending the reviewed fields', () => {
    const { f, http } = setup();
    const cmp = f.componentInstance;
    cmp.openApprove(CANDIDATE);
    expect(cmp.form.commitmentId).toBe(20);
    expect(cmp.form.date).toBe('2026-11-26');
    expect(cmp.form.publisher).toContain('DIPR');

    cmp.form.summary = 'too short';
    cmp.approve(CANDIDATE);
    http.expectNone((r) => r.url.includes('/approve'));
    expect(cmp.formError()).not.toBe('');

    cmp.form = { ...cmp.form, stage: 'launched', coverage: 'partial', summary: 'The first LPG reimbursements under Annapoorani Super-6 were credited.' };
    cmp.approve(CANDIDATE);
    const req = http.expectOne((r) => r.url.endsWith('/admin/commitment-candidates/7/approve'));
    expect(req.request.body).toMatchObject({ target: 'commitment', commitmentId: 20, stage: 'launched', coverage: 'partial', date: '2026-11-26' });
  });

  it('defaults to the budget announcement when only an announcement matched', () => {
    const { f } = setup();
    const cmp = f.componentInstance;
    const onlyBudget: CommitmentCandidate = { ...CANDIDATE, id: 8, commitmentIds: [], pledges: [], registryIds: ['A-006'], announcements: ['A-006 · Vetri Laptop Scheme'] };
    cmp.openApprove(onlyBudget);
    expect(cmp.form.target).toBe('announcement');
    expect(cmp.form.registryId).toBe('A-006');
    expect(cmp.announcementOptions(onlyBudget)[0].label).toBe('A-006 · Vetri Laptop Scheme');
  });
});
