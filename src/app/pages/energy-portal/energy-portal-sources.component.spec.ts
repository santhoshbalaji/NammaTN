import { provideHttpClient } from '@angular/common/http';
import { HttpTestingController, provideHttpClientTesting } from '@angular/common/http/testing';
import { TestBed } from '@angular/core/testing';
import { provideRouter } from '@angular/router';
import { afterEach, describe, expect, it } from 'vitest';
import type { EnergySourceHealth, EnergySourceHealthReport } from './energy-portal.models';
import { EnergyPortalSourcesComponent } from './energy-portal-sources.component';

const CAPACITY: EnergySourceHealth = {
  key: 'cea-installed-capacity', name: 'Installed capacity by state and fuel (location-wise)',
  publisher: 'Central Electricity Authority · National Power Portal', url: 'https://npp.gov.in/publishedReports', cadence: 'monthly',
  automatic: true, status: 'failing', dataAsOf: '2026-10-31T00:00:00Z', expectedAsOf: '2026-10-31T00:00:00Z',
  lastAttemptAt: '2026-11-27T07:34:33Z', values: 99, errorKind: 'not_report', errorDetail: 'https://npp.gov.in/x.pdf: not a PDF',
};
const HOURS: EnergySourceHealth = {
  key: 'supply-hours', name: 'Hours of power supply, rural and urban (2023-24)',
  publisher: 'Ministry of Power', url: 'https://sansad.in/x.pdf', cadence: 'annual (reviewed)',
  automatic: false, status: 'due', dataAsOf: '2024-03-31T00:00:00Z', nextCheck: '2026-03-31T00:00:00Z', values: 18,
};

function report(canRefresh: boolean, sources = [CAPACITY, HOURS]): EnergySourceHealthReport {
  return { checkedAt: '2026-11-27T09:00:00Z', canRefresh, sources };
}

describe('energy portal data sources', () => {
  afterEach(() => TestBed.resetTestingModule());

  function setup(canRefresh: boolean) {
    TestBed.configureTestingModule({ providers: [provideRouter([]), provideHttpClient(), provideHttpClientTesting()] });
    const f = TestBed.createComponent(EnergyPortalSourcesComponent);
    const http = TestBed.inject(HttpTestingController);
    http.expectOne((r) => r.url.endsWith('/energy-portal/sources')).flush(report(canRefresh));
    f.detectChanges();
    return { f, http, text: () => (f.nativeElement as HTMLElement).textContent ?? '' };
  }

  it('explains a failed refresh in plain words and flags a new edition to check', () => {
    const { text } = setup(false);
    expect(text()).toContain('Last refresh failed');
    expect(text()).toContain('The website sent back a web page instead of the report');
    expect(text()).toContain('not a PDF');
    expect(text()).toContain('New edition to check');
    expect(text()).toContain('Look for the next edition from');
    // Not ministry tier: no refresh button.
    expect(text()).not.toContain('Refresh now');
  });

  it('refreshes an automatic source and shows its new state', () => {
    const { f, http, text } = setup(true);
    expect(text()).toContain('Refresh now');
    f.componentInstance.refresh(CAPACITY);
    const req = http.expectOne((r) => r.url.endsWith('/energy-portal/sources/cea-installed-capacity/refresh'));
    expect(req.request.method).toBe('POST');
    req.flush({ ok: true, message: 'capacity for Oct 2026 already stored', source: { ...CAPACITY, status: 'ok', errorKind: undefined, errorDetail: undefined } });
    f.detectChanges();
    expect(f.componentInstance.counts().attention).toBe(0);
    expect(text()).not.toContain('Last refresh failed');
  });
});
