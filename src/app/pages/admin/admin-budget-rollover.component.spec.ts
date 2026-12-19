import { provideHttpClient } from '@angular/common/http';
import { HttpTestingController, provideHttpClientTesting } from '@angular/common/http/testing';
import { TestBed } from '@angular/core/testing';
import { provideRouter } from '@angular/router';
import { afterEach, describe, expect, it } from 'vitest';
import type { BudgetRollover } from '../../core/api/generated/models';
import { NotificationService } from '../../core/notifications/notification.service';
import { AdminBudgetRolloverComponent } from './admin-budget-rollover.component';

const doc = (n: number) => ({
  fiscalYear: '2027-28', dataset: 'demand_books', url: `https://financedept.tn.gov.in/DemandBook_${n}.pdf`, title: `0${n}. DEPARTMENT ${n}`,
  sourceKey: 'budget-finance-publications', sha256: 'abcdef0123456789', sizeBytes: 1_500_000, seenCount: 2, listingOnly: false,
  firstSeenAt: '2027-02-20T05:00:00Z', confirmedAt: '2027-02-20T07:00:00Z',
});

const DATA: BudgetRollover = {
  targetYear: '2027-28',
  scheduled: false,
  running: false,
  datasets: [
    {
      key: 'demand_books', fiscalYear: '2027-28', state: 'arriving', found: 3, expected: 57, firstSeenAt: '2027-02-20T05:00:00Z',
      nextAction: 'Wait for at least 50 of the 57 demand books before ingesting.', documents: [doc(1), doc(2), doc(3)],
    },
    {
      key: 'speech', fiscalYear: '2027-28', state: 'none', found: 0, expected: 0,
      nextAction: 'A link was found but the file failed the checks. Open it and wait for the next check.',
      documents: [{ ...doc(1), dataset: 'speech', title: 'BS.pdf', sha256: undefined, confirmedAt: undefined, checkError: 'not a PDF (the server sent text/html)' }],
    },
  ],
  sources: [
    { key: 'budget-finance-publications', name: 'Finance', url: 'https://financedept.tn.gov.in/en/budget-publications/', lastItems: 1632, lastMatches: 3, lastSuccessAt: '2027-02-20T07:00:00Z' },
    { key: 'budget-policy-notes', name: 'Policy', url: 'https://cms.tn.gov.in/', lastItems: 0, lastMatches: 0, failingSince: '2027-02-19T07:00:00Z', lastError: 'dial tcp: i/o timeout' },
  ],
};

describe('admin budget rollover', () => {
  afterEach(() => TestBed.resetTestingModule());

  function setup() {
    TestBed.configureTestingModule({ providers: [provideRouter([]), provideHttpClient(), provideHttpClientTesting()] });
    const f = TestBed.createComponent(AdminBudgetRolloverComponent);
    const http = TestBed.inject(HttpTestingController);
    http.expectOne((r) => r.url.endsWith('/admin/budget-rollover')).flush(DATA);
    f.detectChanges();
    return { f, http, el: f.nativeElement as HTMLElement, text: () => (f.nativeElement as HTMLElement).textContent ?? '' };
  }

  it('shows each dataset with its state, next action and unreachable sources', () => {
    const { el, text } = setup();
    expect(el.querySelectorAll('h1').length).toBe(1);
    expect(text()).toContain('Arriving (3/57)');
    expect(text()).toContain('Not found yet');
    expect(text()).toContain('Wait for at least 50 of the 57 demand books');
    expect(text()).toContain('All 3 documents');
    expect(text()).toContain('3 of 3 files · 3 of 57 expected');
    expect(text()).toContain('Automatic checks are off');
    expect(text()).toContain('Policy Notes on cms.tn.gov.in: unreachable since');
    expect(text()).toContain('dial tcp: i/o timeout');
    expect(el.querySelector('a[href="https://financedept.tn.gov.in/DemandBook_1.pdf"]')).not.toBeNull();
  });

  it('starts a check', () => {
    const { f, http, text } = setup();
    f.componentInstance.runNow();
    const req = http.expectOne((r) => r.url.endsWith('/admin/budget-rollover/run'));
    expect(req.request.method).toBe('POST');
    req.flush({ status: 'started' });
    f.detectChanges();
    expect(text()).toContain('Checking…');
    TestBed.resetTestingModule(); // clears the poll timer
  });

  it('sends its bell notification here', () => {
    TestBed.configureTestingModule({ providers: [provideRouter([]), provideHttpClient(), provideHttpClientTesting()] });
    const n = TestBed.inject(NotificationService);
    expect(n.destination({ id: 1, type: 'budget_watch_speech_2027-28', title: '', read: false, createdAt: '' })).toBe('/admin/budget-rollover');
  });
});
