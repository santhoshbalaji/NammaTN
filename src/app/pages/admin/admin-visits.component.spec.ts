import { provideHttpClient } from '@angular/common/http';
import { HttpTestingController, provideHttpClientTesting } from '@angular/common/http/testing';
import { TestBed } from '@angular/core/testing';
import { provideRouter } from '@angular/router';
import { describe, expect, it } from 'vitest';
import { AdminVisitsComponent, returningShare } from './admin-visits.component';

const week = (over = {}) => ({
  weekStart: '2026-12-21', visitors: 900, unique: 700, visits: 1200, new: 60, returnedWithinWeek: 30, returnedWithinMonth: 8, returnedLater: 2, ...over,
});

describe('admin visits', () => {
  it('works out the share of devices that came back', () => {
    expect(returningShare(week())).toBe(40);
    expect(returningShare(week({ new: 0, returnedWithinWeek: 0, returnedWithinMonth: 0, returnedLater: 0 }))).toBeNull();
  });

  it('shows a week, and a dash for weeks before returning visitors were counted', () => {
    TestBed.configureTestingModule({ providers: [provideRouter([]), provideHttpClient(), provideHttpClientTesting()] });
    const f = TestBed.createComponent(AdminVisitsComponent);
    TestBed.inject(HttpTestingController).expectOne((r) => r.url.endsWith('/admin/visits'))
      .flush([week(), week({ weekStart: '2026-12-14', unique: 0, new: 0, returnedWithinWeek: 0, returnedWithinMonth: 0, returnedLater: 0 })]);
    f.detectChanges();
    const rows = [...(f.nativeElement as HTMLElement).querySelectorAll('tbody tr')].map((r) => r.textContent ?? '');
    expect(rows[0]).toContain('40%');
    expect(rows[1]).toContain('—');
    expect(rows[1]).not.toContain('0%');
  });
});
