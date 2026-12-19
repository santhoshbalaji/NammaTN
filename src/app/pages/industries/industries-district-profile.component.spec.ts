import { TestBed } from '@angular/core/testing';
import { provideRouter } from '@angular/router';
import { afterEach, describe, expect, it } from 'vitest';
import type { DistrictIndustry } from '../../core/industries/industries.models';
import { IndustriesDistrictProfileComponent } from './industries-district-profile.component';
import { DISTRICT_EXPORT_STRENGTHS, INDUSTRY_SERVICES } from './industries-district.data';

const LGD_38 = [568, 569, 570, 571, 572, 573, 574, 575, 576, 577, 578, 579, 580, 581, 582, 583, 584, 585, 586, 587, 588, 589, 590, 591, 592, 593, 594, 595, 596, 597, 610, 634, 729, 730, 731, 732, 733, 735];

function district(lgdCode: number, name: string, extra: Partial<DistrictIndustry> = {}): DistrictIndustry {
  return {
    id: lgdCode, lgdCode, slug: name.toLowerCase(), name, majorIndustries: [], leadingSectors: [],
    udyamTotal: 1000, udyamMicro: 900, udyamSmall: 90, udyamMedium: 10, udyamManufacturing: 300, udyamServices: 700,
    gddpCrore: 250000, manufacturingGvaCrore: 50000, perCapitaIncomeRupees: 300000,
    mouCount: 0, committedInvestmentCrore: 0, committedJobs: 0, operatingProjects: 0,
    industrialSites: 0, industrialAvailableAcres: 0, commercialAvailableAcres: 0, openConstraints: 0,
    dataCompletenessPct: 100, hasDistrictEmploymentData: false, ...extra,
  };
}

describe('Industries · district profile', () => {
  afterEach(() => TestBed.resetTestingModule());

  function render(lgd: number) {
    TestBed.configureTestingModule({ imports: [IndustriesDistrictProfileComponent], providers: [provideRouter([])] });
    const f = TestBed.createComponent(IndustriesDistrictProfileComponent);
    f.componentRef.setInput('districts', [
      district(569, 'Coimbatore', { industrialSites: 2, industrialAvailableAcres: 12.5, mouCount: 1 }),
      district(735, 'Mayiladuthurai'),
    ]);
    f.componentRef.setInput('lgd', lgd);
    f.detectChanges();
    return { f, el: f.nativeElement as HTMLElement };
  }

  it('has export strengths for all 38 districts, keyed by LGD code', () => {
    expect(Object.keys(DISTRICT_EXPORT_STRENGTHS).map(Number).sort()).toEqual([...LGD_38].sort());
    for (const items of Object.values(DISTRICT_EXPORT_STRENGTHS)) expect(items.length).toBeGreaterThan(0);
  });

  it('shows the district, its figures, land and MoU links and export strengths', () => {
    const { el } = render(569);
    const text = el.textContent ?? '';
    expect(text).toContain('Coimbatore');
    expect(text).toContain('₹2.5 lakh crore');
    expect(text).toContain('12.5 acres');
    expect(text).toContain('See the land');
    expect(text).toContain('See the MoUs (1)');
    expect(text).toContain('Kovai Kora Cotton Sarees');
  });

  it('hides land and MoU links when a district has none', () => {
    const { el } = render(735);
    const text = el.textContent ?? '';
    expect(text).toContain('No SIPCOT land listed');
    expect(text).not.toContain('See the land');
    expect(text).not.toContain('See the MoUs');
  });

  it('links every service to an official government site', () => {
    for (const s of INDUSTRY_SERVICES) expect(s.href).toMatch(/^https:\/\/([a-z-]+\.)*(gov\.in|tnswp\.com)\//);
  });
});
