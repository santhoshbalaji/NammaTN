import { provideHttpClient } from '@angular/common/http';
import { provideHttpClientTesting } from '@angular/common/http/testing';
import { Component, input, output } from '@angular/core';
import { TestBed } from '@angular/core/testing';
import { provideRouter } from '@angular/router';
import { afterEach, describe, expect, it } from 'vitest';
import type { DistrictIndustry, IndustriesOverview } from '../../core/industries/industries.models';
import { DistrictChoroplethComponent } from '../../shared/portal-geo/district-choropleth.component';
import { IndustriesOverviewComponent } from './industries-overview.component';

/** Leaflet needs a real layout engine; the overview logic does not. */
@Component({ selector: 'app-district-choropleth', template: '' })
class ChoroplethStub {
  readonly metrics = input<{ lgdCode: string; value: number }[]>([]);
  readonly metricLabel = input('');
  readonly ariaLabel = input('');
  readonly selectedLgdCode = input('');
  readonly selectDistrict = output<{ lgdCode: string; name: string }>();
}

function district(lgdCode: number, name: string, udyamTotal: number, acres = 0): DistrictIndustry {
  return {
    id: lgdCode, lgdCode, slug: name.toLowerCase(), name, majorIndustries: [], leadingSectors: [],
    udyamTotal, udyamMicro: 0, udyamSmall: 0, udyamMedium: 0, udyamManufacturing: 0, udyamServices: 0,
    gddpCrore: 0, manufacturingGvaCrore: udyamTotal / 10, perCapitaIncomeRupees: 0,
    mouCount: 0, committedInvestmentCrore: 0, committedJobs: 0, operatingProjects: 0,
    industrialSites: acres ? 1 : 0, industrialAvailableAcres: acres, commercialAvailableAcres: 0, openConstraints: 0,
    dataCompletenessPct: 100, hasDistrictEmploymentData: false,
  };
}

const DATA = {
  generatedAt: '2026-11-26T00:00:00Z',
  headline: {
    udyamRegistrations: 4155776, registeredFactories: 41221, factoryWorkers: 2605996, factoryPersonsEngaged: 3147520,
    verifiedMous: 31, committedInvestmentCrore: 0, committedJobs: 0, operatingProjects: 0,
    industrialSites: 63, industrialAvailableAcres: 907.11, commercialAvailableAcres: 141,
  },
  coverage: {} as IndustriesOverview['coverage'],
  stages: [], gaps: [], mous: [],
  districts: [district(568, 'Chennai', 451575), district(569, 'Coimbatore', 311048), district(591, 'Tiruchirappalli', 138007, 308.23)],
  events: [
    { id: 1, slug: 'aug', name: 'Vettri Tamil Nadu Investment Conclave 2026', occurredOn: '2026-08-13', captureStatus: 'concluded', verificationState: 'verified', breakdowns: [],
      reportedSummary: { companyMouCount: 97, institutionalPactCount: 7, committedInvestmentCrore: 67452, projectedJobs: 106998, individualRegisterStatus: 'not_published' } },
    { id: 2, slug: 'nov', name: 'Vettri Tamil Nadu Investment and Conversion Conclave 2026', occurredOn: '2026-11-25', captureStatus: 'concluded', verificationState: 'verified',
      reportedSummary: { companyMouCount: 78, institutionalPactCount: 0, committedInvestmentCrore: 58214, projectedJobs: 65786, individualRegisterStatus: 'partial' },
      breakdowns: [
        { id: 1, scope: 'implementation', dimension: 'project_status', category: 'Foundation stones laid at the Conclave', projectCount: 15 },
        { id: 2, scope: 'implementation', dimension: 'project_status', category: 'Projects launched at the Conclave', projectCount: 6 },
      ] },
  ],
  sources: [{ id: 1, key: 'sipcot-land-availability', name: 'SIPCOT', publisher: 'SIPCOT', url: '', kind: 'operator', cadence: 'daily', lastSuccessAt: '2026-11-26T05:13:00Z' }],
  officialAggregates: [
    { slug: 'total', kind: 'commitments', title: 'Investment commitments since 10 May 2026', periodLabel: 'Since 10 May 2026 · to 25 Nov 2026', mouCount: 190, investmentCrore: 173025.91, jobs: 198557, namedParties: [], headline: true, sourceName: 'DIPR', sourceUrl: 'https://dipr.tn.gov.in/' },
    { slug: 'nov', kind: 'commitments', title: 'Nov', periodLabel: '25 November 2026', asOf: '2026-11-25', eventSlug: 'nov', mouCount: 78, investmentCrore: 58214, namedParties: [], headline: false, sourceName: 'DIPR', sourceUrl: 'https://dipr.tn.gov.in/' },
    { slug: 'msme', kind: 'implementation', title: 'MSME', periodLabel: 'TNGIM', asOf: '2026-05-31', mouCount: 2921, baseMouCount: 5068, namedParties: [], headline: false, sourceName: 'MSME Policy Note', sourceUrl: 'https://cms.tn.gov.in/' },
  ],
  stateMetrics: [
    { key: 'asi_persons_engaged', periodLabel: '2024-25', value: 3147520, unit: 'persons', provisional: false, sourceKey: 'asi', sourceName: 'ASI', sourceUrl: '' },
    { key: 'asi_rank_persons_engaged', periodLabel: '2024-25', value: 1, unit: 'rank', provisional: false, sourceKey: 'asi', sourceName: 'ASI', sourceUrl: '' },
  ],
} as unknown as IndustriesOverview;

describe('Industries · Overview', () => {
  afterEach(() => TestBed.resetTestingModule());

  function render() {
    TestBed.configureTestingModule({
      imports: [IndustriesOverviewComponent],
      providers: [provideRouter([]), provideHttpClient(), provideHttpClientTesting()],
    });
    TestBed.overrideComponent(IndustriesOverviewComponent, { remove: { imports: [DistrictChoroplethComponent] }, add: { imports: [ChoroplethStub] } });
    const f = TestBed.createComponent(IndustriesOverviewComponent);
    f.componentRef.setInput('data', DATA);
    f.detectChanges();
    return { f, el: f.nativeElement as HTMLElement, c: f.componentInstance };
  }

  it('shows three dated facts with their meaning', () => {
    const { el } = render();
    const facts = [...el.querySelectorAll('.ov-fact')].map((n) => n.textContent ?? '');
    expect(facts).toHaveLength(3);
    expect(facts[0]).toContain('10.8%');
    expect(facts[0]).toContain('2025-26 estimate');
    expect(facts[1]).toContain('2nd of 8 states compared');
    expect(facts[2]).toContain('31.48 lakh');
    expect(facts[2]).toContain('the most of any state');
  });

  it('builds the latest update from the newest event', () => {
    const { el } = render();
    const text = el.querySelector('.ov-latest')?.textContent ?? '';
    expect(text).toContain('Vettri Tamil Nadu Investment and Conversion Conclave 2026');
    expect(text).toContain('78 agreements (₹58,214 crore), 15 foundation stones, 6 projects opened');
  });

  it('ranks the nine comparison measures best first', () => {
    const { el } = render();
    const ranks = [...el.querySelectorAll('.ov-rank-badge strong')].map((n) => n.textContent?.trim());
    expect(ranks).toHaveLength(9);
    expect(ranks[0]).toBe('1st');
    expect(ranks[ranks.length - 1]).toBe('5th');
  });

  it('keeps announced and in-production separate', () => {
    const { el } = render();
    const inv = el.querySelector('.ov-inv')?.textContent ?? '';
    expect(inv).toContain('₹1.73 lakh crore');
    expect(inv).toContain('190');
    expect(inv).toContain('2,921 / 5,068 · 58%');
  });

  it('re-ranks the district list when the map measure changes', () => {
    const { f, el, c } = render();
    expect(el.querySelector('.ov-top-name')?.textContent).toContain('Chennai');
    c.mapMetric.set('industrialAvailableAcres');
    f.detectChanges();
    expect(el.querySelector('.ov-top-name')?.textContent).toContain('Tiruchirappalli');
  });

  it('opens a picked district', () => {
    const { c } = render();
    let opened = 0;
    c.openDistrict.subscribe((lgd) => (opened = lgd));
    c.pickedDistrictLgd.set(569);
    c.openPicked();
    expect(opened).toBe(569);
  });
});
