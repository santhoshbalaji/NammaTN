import { provideHttpClient } from '@angular/common/http';
import { HttpTestingController, provideHttpClientTesting } from '@angular/common/http/testing';
import { TestBed } from '@angular/core/testing';
import { provideRouter } from '@angular/router';
import { afterEach, describe, expect, it } from 'vitest';
import type { PolicyNoteTable } from '../../core/budget/policy-note-review.service';
import { AdminPolicyNotesReviewComponent } from './admin-policy-notes-review.component';

const TABLE: PolicyNoteTable = {
  id: 16, departmentSlug: 'health', noteUrl: 'https://cms.tn.gov.in/cms_migrated/document/docfiles/hfw_e_pn_2026_27.pdf',
  noteYear: '2026-27', pdfPage: 190, pdfPageEnd: 190, printedPage: '187', title: 'Table 3.7: Budget Allocation under FC-XV',
  titleIsDescriptive: false, unit: 'Rs. in Crore', period: '2021-22 to 2025-26', scope: 'National Health Mission',
  columns: ['Financial Year', 'Amount Approved (Rs. in Crore)'], rows: [['2021-2022', '806'], ['Total', '4,250']],
  notes: '', sourceText: '2021-2022   806', checks: 'total row matches sum of rows', status: 'pending', reviewNote: '',
  reviewedBy: '', reviewedAt: null, createdAt: '2026-11-30T03:00:00Z', resubmitted: true,
};

describe('admin policy note review', () => {
  afterEach(() => TestBed.resetTestingModule());

  function setup() {
    TestBed.configureTestingModule({ providers: [provideRouter([]), provideHttpClient(), provideHttpClientTesting()] });
    const f = TestBed.createComponent(AdminPolicyNotesReviewComponent);
    const http = TestBed.inject(HttpTestingController);
    const q = http.expectOne((r) => r.url.endsWith('/admin/policy-note-tables'));
    expect(q.request.params.get('status')).toBe('pending');
    q.flush({ items: [TABLE], counts: { pending: 1, approved: 0, rejected: 0 } });
    f.detectChanges();
    return { f, http };
  }

  it('shows the table as printed, its PDF page and that it changed since review', () => {
    const { f } = setup();
    const el = f.nativeElement as HTMLElement;
    const text = el.textContent ?? '';
    expect(text).toContain('Table 3.7: Budget Allocation under FC-XV');
    expect(text).toContain('4,250');
    expect(text).toContain('Changed since review');
    const link = [...el.querySelectorAll('a')].find((a) => a.href.includes('hfw_e_pn_2026_27.pdf'));
    expect(link?.getAttribute('href')).toBe('https://cms.tn.gov.in/cms_migrated/document/docfiles/hfw_e_pn_2026_27.pdf#page=190');
  });

  it('publishes only after the reviewer confirms the PDF check', () => {
    const { f, http } = setup();
    const cmp = f.componentInstance;
    cmp.approve(TABLE);
    http.expectNone((r) => r.url.includes('/approve'));

    cmp.setChecked(16, true);
    cmp.approve(TABLE);
    const req = http.expectOne((r) => r.url.endsWith('/admin/policy-note-tables/16/approve'));
    expect(req.request.body).toEqual({ note: '', checked: true });
  });
});
