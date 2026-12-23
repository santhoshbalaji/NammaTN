import { provideHttpClient } from '@angular/common/http';
import { HttpTestingController, provideHttpClientTesting } from '@angular/common/http/testing';
import { TestBed } from '@angular/core/testing';
import { Component, input } from '@angular/core';
import { provideRouter } from '@angular/router';
import { describe, expect, it } from 'vitest';
import type { PageReport } from '../../core/api/generated/models';
import { EchartComponent } from '../../shared/charts/echart.component';
import { BarListComponent } from '../../shared/charts/bar-list.component';
import { MonthTrendComponent } from '../../shared/charts/month-trend.component';
import { AdminPageViewsComponent, percent } from './admin-page-views.component';

const report = (days: number, views: number): PageReport => ({
  days, since: '2026-12-23', views, tamil: 20, weekUnique: 1234, monthUnique: 2345,
  daily: [{ day: '2026-12-23', views, visitors: 50 }, { day: '2026-12-24', views, visitors: 745, signedIn: 25 }],
  sections: [{ path: '/police', views: 60, visitors: 40, entries: 30, tamil: 5 }, { path: '/dams', views: 40, visitors: 30, entries: 10, tamil: 15 }],
  pages: [{ path: '/dams/mettur-dam', views: 40, visitors: 30, entries: 10, tamil: 15 }],
  sources: [{ name: 'search', visits: 9 }], devices: [{ name: 'phone', visits: 9 }],
});

// The test DOM has no canvas to draw on.
@Component({ selector: 'app-echart', template: '' })
class NoChartComponent {
  readonly option = input<unknown>();
  readonly height = input('');
  readonly ariaLabel = input('');
}

describe('admin page views', () => {
  it('shows totals, shares, sections and pages, and ignores an answer for a period no longer picked', () => {
    TestBed.configureTestingModule({ providers: [provideRouter([]), provideHttpClient(), provideHttpClientTesting()] });
    for (const chart of [BarListComponent, MonthTrendComponent]) {
      TestBed.overrideComponent(chart, { remove: { imports: [EchartComponent] }, add: { imports: [NoChartComponent] } });
    }
    const http = TestBed.inject(HttpTestingController);
    const f = TestBed.createComponent(AdminPageViewsComponent);
    const el = f.nativeElement as HTMLElement;
    http.expectOne((r) => r.url.endsWith('/admin/area-follows')).flush({ people: 12, alerts: 3, districts: {} });
    const first = http.expectOne((r) => r.url.endsWith('/admin/page-views') && r.params.get('days') === '28');
    f.componentInstance.pick('7');
    http.expectOne((r) => r.params.get('days') === '7').flush(report(7, 100));
    first.flush(report(28, 999));
    f.detectChanges();
    expect(f.componentInstance.report()?.days).toBe(7);
    expect(el.querySelector('.db-kpis')?.textContent).toContain('1,234');
    expect(el.querySelector('.db-kpis')?.textContent).toContain('40%'); // outside the police pages
    expect(el.querySelector('.db-kpis')?.textContent).toContain('12');
    const rows = [...el.querySelectorAll('tbody tr')].map((r) => r.textContent ?? '');
    expect(rows.some((r) => r.includes('Dam levels') && r.includes('38%'))).toBe(true);
    const days = f.componentInstance.accountDays();
    expect(days.map((d) => d.day)).toEqual(['2026-12-24']); // the day before has no split
    expect(rows.some((r) => r.includes('720') && r.includes('25') && r.includes('3%'))).toBe(true);
    expect(el.querySelector('a[href="/dams/mettur-dam"]')).not.toBeNull();
  });

  it('has no share of nothing', () => {
    expect(percent(0, 0)).toBeNull();
    expect(percent(1, 3)).toBe(33);
  });
});
