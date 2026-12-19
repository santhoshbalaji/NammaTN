import { provideHttpClient } from '@angular/common/http';
import { provideHttpClientTesting } from '@angular/common/http/testing';
import type { Type } from '@angular/core';
import { TestBed } from '@angular/core/testing';
import { provideRouter } from '@angular/router';
import { afterEach, describe, expect, it } from 'vitest';
import type { EnergyStateCapacity, EnergyStats } from '../energy-portal/energy-portal.models';
import { capacityMix, ordinal, peerRanks } from './energy-data';
import { EnergyCompareComponent, EnergyOverviewComponent } from './energy-sections.component';

function cap(state: string, totalMw: number, renewableSharePct: number, part: Partial<EnergyStateCapacity> = {}): EnergyStateCapacity {
  return { state, coalMw: 0, ligniteMw: 0, gasMw: 0, dieselMw: 0, hydroMw: 0, resMw: 0, nuclearMw: 0, totalMw, renewableSharePct, ...part };
}

// CEA 31 Oct 2026 and MNRE figures for Tamil Nadu; Grid-India 25 Nov 2026 peers.
const TN = cap('Tamil Nadu', 49457.4, 61.57, { coalMw: 12202.5, ligniteMw: 3640, gasMw: 724.58, nuclearMw: 2440, hydroMw: 2203.2, resMw: 28247.12 });
const STATS: EnergyStats = {
  capacity: {
    asOf: '2026-10-31', sourceUrl: 'https://npp.gov.in/', stateSectorMw: 0, privateSectorMw: 0, centralSectorMw: 0,
    states: [TN, cap('Maharashtra', 61079.13, 40), cap('Gujarat', 80285.82, 55), cap('Karnataka', 39313.76, 70), cap('Uttar Pradesh', 42067.72, 20),
      cap('Telangana', 20637.85, 30), cap('Andhra Pradesh', 33109.46, 45), cap('Kerala', 5567.35, 60), cap('All India', 563113.33, 53.89)],
  },
  renewables: {
    asOf: '2026-10-31', sourceUrl: 'https://mnre.gov.in/', solarGroundMw: 12000, solarRooftopMw: 1676.98, solarOffgridMw: 1003.64, solarMw: 14680.62,
    windMw: 12339.02, bioMw: 1055.12, smallHydroMw: 123.05, largeHydroMw: 0, totalMw: 0,
  },
  daily: {
    sourceUrl: 'https://grid-india.in/',
    points: [
      { date: '2026-11-24', demandMetMw: 18782, peakShortageMw: 0, energyMetMu: 380, energyShortageMu: 0 },
      { date: '2026-11-25', demandMetMw: 18019, peakShortageMw: 0, energyMetMu: 370, energyShortageMu: 0 },
    ],
    peers: [['Maharashtra', 28989], ['Gujarat', 24853], ['Uttar Pradesh', 18816], ['Karnataka', 18300], ['Tamil Nadu', 18019],
      ['Telangana', 13486], ['Andhra Pradesh', 10843], ['Kerala', 4852]].map(([state, mw]) => ({ state: state as string, date: '2026-11-25', demandMetMw: mw as number, energyMetMu: (mw as number) / 50 })),
  },
  utility: { year: '2024-25', utility: 'TNPDCL', atcLossPct: 10.96, collectionEfficiencyPct: 98.58, billingEfficiencyPct: 90.32, sourceUrl: 'https://pfcindia.com/' },
  // PFC 2024-25 Annexure 1.8 state totals; CEA General Review 2025 Table 9.9; PFC 14th Integrated Rating.
  annual: {
    measures: [
      { key: 'atc', unit: 'percent', periodLabel: '2024-25', sourceUrl: 'https://pfc/', sourcePage: 'Annexure 1.8 (state totals)', india: 15.4,
        values: [['Tamil Nadu', 10.96], ['Maharashtra', 17.69], ['Gujarat', 8.25], ['Karnataka', 11.92], ['Uttar Pradesh', 19.54],
          ['Telangana', 19.84], ['Andhra Pradesh', 7.87], ['Kerala', 6.61]].map(([state, value]) => ({ state: state as string, value: value as number })) },
      { key: 'perCapita', unit: 'kWh/person', periodLabel: '2023-24', sourceUrl: 'https://cea/', india: 1400,
        values: [['Tamil Nadu', 1935], ['Maharashtra', 1772], ['Gujarat', 2473], ['Karnataka', 1680], ['Uttar Pradesh', 750],
          ['Telangana', 2508], ['Andhra Pradesh', 1784], ['Kerala', 996]].map(([state, value]) => ({ state: state as string, value: value as number })) },
    ],
    grades: [
      { state: 'Gujarat', utility: 'UGVCL', grade: 'A+', score: 98.94, rank: 4 },
      { state: 'Tamil Nadu', utility: 'TNPDCL', grade: 'B-', score: 43.92, rank: 39 },
      { state: 'Kerala', utility: 'KSEBL', grade: 'B', score: 63.25, rank: 24 },
    ],
    gradesOf: 54, gradesYear: '2024-25', gradesUrl: 'https://pfc/rating', gradesPages: 'pp. 15–16',
  },
  sources: [],
};

describe('energy data', () => {
  it('splits CEA renewables with MNRE and still adds up to the CEA total', () => {
    const mix = capacityMix(TN, STATS.renewables);
    const total = mix.reduce((s, m) => s + m.mw, 0);
    expect(total).toBeCloseTo(TN.totalMw, 1);
    expect(mix[0].key).toBe('solar');
    expect(mix.find((m) => m.key === 'other')?.mw).toBeCloseTo(28247.12 - 12339.02 - 14680.62 - 1055.12, 2);
  });

  it('keeps one renewables slice when MNRE does not fit inside CEA', () => {
    const mix = capacityMix(TN, { ...STATS.renewables!, windMw: 40000 });
    expect(mix.some((m) => m.key === 'res')).toBe(true);
    expect(mix.some((m) => m.key === 'wind')).toBe(false);
  });

  it('ranks Tamil Nadu among the eight peers only', () => {
    const ranks = Object.fromEntries(peerRanks(STATS).map((r) => [r.key, r.rank]));
    expect(ranks).toEqual({ capacity: 3, renewable: 2, peak: 5, energy: 5, atc: 4, perCapita: 3 });
    expect(ordinal(3, false)).toBe('3rd');
    expect(ordinal(11, false)).toBe('11th');
  });
});

describe('energy sections', () => {
  afterEach(() => TestBed.resetTestingModule());

  function render<T>(cmp: Type<T>, inputs: Record<string, unknown>): HTMLElement {
    TestBed.configureTestingModule({ providers: [provideRouter([]), provideHttpClient(), provideHttpClientTesting()] });
    const f = TestBed.createComponent(cmp);
    for (const [k, v] of Object.entries(inputs)) f.componentRef.setInput(k, v);
    f.detectChanges();
    return f.nativeElement as HTMLElement;
  }

  it('overview shows dated official facts, the services row and no shortage', () => {
    const el = render(EnergyOverviewComponent, { stats: STATS });
    const text = el.textContent ?? '';
    expect(text).toContain('18,019 MW');
    expect(text).toContain('49.5 GW');
    expect(text).toContain('61.6%');
    expect(text).toContain('10.96%');
    expect(text).toContain('No shortage on any day');
    expect(el.querySelector('a[href="tel:+919498794987"]')).not.toBeNull();
    expect(el.querySelectorAll('.en-bar').length).toBe(2);
  });

  it('compare ranks the chosen measure with Tamil Nadu highlighted', () => {
    const el = render(EnergyCompareComponent, { stats: STATS, measure: 'peak' });
    const rows = [...el.querySelectorAll('.en-hbars li')];
    expect(rows.length).toBe(8);
    expect(rows[0].textContent).toContain('Maharashtra');
    expect(rows[4].classList.contains('is-tn')).toBe(true);
  });

  it('compare lists AT&C losses lowest first, with India and the utility grades', () => {
    const el = render(EnergyCompareComponent, { stats: STATS, measure: 'atc' });
    const rows = [...el.querySelectorAll('.en-hbars li')];
    expect(rows[0].textContent).toContain('Kerala');
    expect(rows[3].classList.contains('is-tn')).toBe(true);
    expect(rows[3].textContent).toContain('10.96%');
    expect(el.textContent).toContain('15.40%');
    const grades = [...el.querySelectorAll('.en-grades li')];
    expect(grades[0].textContent).toContain('TNPDCL');
    expect(grades[1].textContent).toContain('UGVCL');
    expect(el.textContent).toContain('ranked 39 of 54');
  });
});
