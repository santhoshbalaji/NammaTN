import { provideHttpClient } from '@angular/common/http';
import { HttpTestingController, provideHttpClientTesting } from '@angular/common/http/testing';
import { TestBed } from '@angular/core/testing';
import { provideRouter } from '@angular/router';
import { afterEach, describe, expect, it } from 'vitest';
import type { AnnouncementCandidate } from '../../core/budget/announcement-review.service';
import { AdminBudgetAnnouncementsReviewComponent } from './admin-budget-announcements-review.component';

// A made-up 2027-28 draft: test data only.
const DRAFT: AnnouncementCandidate = {
  id: 9, fiscalYear: '2027-28', registryId: 'A-001', departmentSlug: 'energy', departmentGroup: '', demandNo: 14,
  title: 'TEST FIXTURE announcement', announcementType: 'Test', targetScope: 'Fixture units', geography: 'Statewide',
  districtSlugs: [], districtMappingBasis: '', districtMappingNote: '',
  currentYearAmount: { value: 250, unit: 'INR lakh' }, totalProjectCost: null, nonAdditive: false, reconciliationNote: '',
  speechReference: 'Para 1', sourceUrl: 'https://financedept.tn.gov.in/test-fixture-speech.pdf', page: 4, sourceText: 'fixture',
  status: 'pending', reviewNote: '', reviewedBy: '', reviewedAt: null, createdAt: '2027-02-20T03:00:00Z', resubmitted: true,
};

describe('admin budget announcement review', () => {
  afterEach(() => TestBed.resetTestingModule());

  function setup() {
    TestBed.configureTestingModule({ providers: [provideRouter([]), provideHttpClient(), provideHttpClientTesting()] });
    const f = TestBed.createComponent(AdminBudgetAnnouncementsReviewComponent);
    const http = TestBed.inject(HttpTestingController);
    const q = http.expectOne((r) => r.url.endsWith('/admin/budget-announcement-candidates'));
    expect(q.request.params.get('status')).toBe('pending');
    q.flush({ items: [DRAFT], counts: { pending: 1, approved: 0, rejected: 0 } });
    f.detectChanges();
    return { f, http };
  }

  it('shows the draft with its amount in the stated unit and links the speech page', () => {
    const { f } = setup();
    const el = f.nativeElement as HTMLElement;
    const text = el.textContent ?? '';
    expect(text).toContain('TEST FIXTURE announcement');
    expect(text).toContain('₹250 lakh');
    expect(text).toContain('Not stated');
    expect(text).toContain('Changed since review');
    const link = [...el.querySelectorAll('a')].find((a) => a.href.includes('test-fixture-speech.pdf'));
    expect(link?.getAttribute('href')).toBe('https://financedept.tn.gov.in/test-fixture-speech.pdf#page=4');
  });

  it('publishes only after the reviewer confirms the speech page check', () => {
    const { f, http } = setup();
    const cmp = f.componentInstance;
    cmp.approve(DRAFT);
    http.expectNone((r) => r.url.includes('/approve'));

    cmp.setChecked(9, true);
    cmp.approve(DRAFT);
    const req = http.expectOne((r) => r.url.endsWith('/admin/budget-announcement-candidates/9/approve'));
    expect(req.request.body).toEqual({ note: '', checked: true });
  });
});
