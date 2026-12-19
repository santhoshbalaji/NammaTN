import { provideHttpClient } from '@angular/common/http';
import { HttpTestingController, provideHttpClientTesting } from '@angular/common/http/testing';
import { TestBed } from '@angular/core/testing';
import { provideRouter } from '@angular/router';
import { afterEach, describe, expect, it } from 'vitest';
import { AdminOfficerUpdatesComponent } from './admin-officer-updates.component';
import type { OfficerUpdates } from './officer-updates.service';

const DATA: OfficerUpdates = {
  runId: 7,
  running: false,
  nextRefresh: '2026-12-05T07:20:00Z',
  runs: [
    {
      id: 7, trigger: 'weekly', startedAt: '2026-11-28T07:10:00Z', finishedAt: '2026-11-28T07:11:00Z', status: 'partial',
      summary: { problems: ['tn.gov.in: hods page could not be read (kept as it was)'] }, changes: 2,
    },
  ],
  changes: [
    { source: 'collector', scope: 'Theni', post: 'District Collector', change: 'changed', oldName: 'Old Name', newName: 'New Name' },
    { source: 'police', scope: 'NAGAPATTINAM', post: 'Inspector of Police', change: 'removed', oldName: 'P. Two' },
  ],
};

describe('admin officer updates', () => {
  afterEach(() => TestBed.resetTestingModule());

  function setup() {
    TestBed.configureTestingModule({ providers: [provideRouter([]), provideHttpClient(), provideHttpClientTesting()] });
    const f = TestBed.createComponent(AdminOfficerUpdatesComponent);
    const http = TestBed.inject(HttpTestingController);
    http.expectOne((r) => r.url.endsWith('/admin/officer-updates')).flush(DATA);
    f.detectChanges();
    return { f, http, text: () => (f.nativeElement as HTMLElement).textContent ?? '' };
  }

  it('lists what changed, with the pages that could not be read', () => {
    const { text } = setup();
    expect(text()).toContain('Some pages not read');
    expect(text()).toContain('hods page could not be read');
    expect(text()).toContain('Theni');
    expect(text()).toContain('New holder');
    expect(text()).toContain('New Name');
    expect(text()).toContain('No longer listed');
    expect(text()).toContain('Mark as checked');
  });

  it('marks a run as checked', () => {
    const { f, http } = setup();
    f.componentInstance.markReviewed(DATA.runs[0]);
    const req = http.expectOne((r) => r.url.endsWith('/admin/officer-updates/7/reviewed'));
    expect(req.request.method).toBe('POST');
    req.flush({ reviewed: true });
    http.expectOne((r) => r.url.endsWith('/admin/officer-updates') && r.params.get('run') === '7')
      .flush({ ...DATA, runs: [{ ...DATA.runs[0], reviewedAt: '2026-11-28T08:00:00Z' }] });
    f.detectChanges();
    expect((f.nativeElement as HTMLElement).textContent).not.toContain('Mark as checked');
  });
});
