import { provideHttpClient } from '@angular/common/http';
import { HttpTestingController, provideHttpClientTesting } from '@angular/common/http/testing';
import { Component, input } from '@angular/core';
import { DeferBlockBehavior, TestBed } from '@angular/core/testing';
import { provideRouter } from '@angular/router';
import { describe, expect, it } from 'vitest';
import type { JJMDistricts, SchemeDistricts, WDCDistricts } from '../../core/api/generated/models';
import jjmJson from '../../../../backend/internal/budgetdata/scheme_districts_jjm.json';
import wdcJson from '../../../../backend/internal/budgetdata/scheme_districts_wdc_pmksy.json';
import { BarListComponent } from '../../shared/charts/bar-list.component';
import { SchemeDistrictsComponent } from './scheme-districts.component';
import { districtViewFor, indian, jjmMapMetrics, jjmRows, jjmSpendLakh, jjmYearBars, lakhs, pctOf, pctText, wdcRows, wdcYearBars } from './scheme-districts';

// The embedded snapshots the API serves (scripts/scheme-districts/*/build.py).
const jjmFile = jjmJson as unknown as JJMDistricts & { asOf: string; departmentSlugs: string[] };
const wdcFile = wdcJson as unknown as WDCDistricts & { asOf: string; departmentSlugs: string[] };
const jjmData: SchemeDistricts = { scheme: 'jjm', asOf: jjmFile.asOf, departmentSlugs: jjmFile.departmentSlugs, jjm: jjmFile as JJMDistricts };
const wdcData: SchemeDistricts = { scheme: 'wdc-pmksy', asOf: wdcFile.asOf, departmentSlugs: wdcFile.departmentSlugs, wdc: wdcFile as WDCDistricts };

describe('scheme districts helpers', () => {
  it('formats percentages and Indian digit groups', () => {
    expect(pctText(11594000, 12522219)).toBe('92.59%');
    expect(pctText(2176071, 12522219, 1)).toBe('17.4%');
    expect(pctOf(1, 0)).toBe(0);
    expect(indian(11594000)).toBe('1,15,94,000');
    expect(lakhs(1408637)).toBe('14.09');
  });

  it('JJM: rows, map metrics and year bars come from the snapshot', () => {
    const j = jjmFile as JJMDistricts;
    const all = jjmRows(j, 'all', (d) => d.name);
    expect(all).toHaveLength(37);
    expect(all.reduce((t, r) => t + r.without, 0)).toBe(12522219 - 11594000);
    const rama = all.find((r) => r.lgdCode === 583)!;
    expect(rama.pct).toBe(47.88);
    // one year's spend is that year's central + state
    const d = j.districts.find((x) => x.lgdCode === 583)!;
    expect(jjmSpendLakh(d, '2024-25')).toBeCloseTo(10551.748 + 36684.299, 3);
    expect(jjmRows(j, '2024-25', (x) => x.name).reduce((t, r) => t + r.spendCr, 0)).toBeCloseTo(4624.31, 2);
    expect(jjmMapMetrics(j, 'coverage').find((m) => m.lgdCode === '583')!.value).toBe(47.88);
    expect(jjmMapMetrics(j, 'coverage').some((m) => m.lgdCode === '568')).toBe(false); // Chennai has no value
    const bars = jjmYearBars(j.years);
    expect(bars.release.at(-1)).toEqual({ label: '2025-26', count: 0 });
    expect(bars.spent.map((b) => b.label)).toHaveLength(7);
  });

  it('WDC: rows and year bars come from the snapshot', () => {
    const w = wdcFile as WDCDistricts;
    const rows = wdcRows(w, (d) => d.name);
    expect(rows).toHaveLength(8);
    expect(rows.find((r) => r.lgdCode === 733)).toMatchObject({ projects: 1, spentCr: 0 });
    const bars = wdcYearBars(w.years);
    expect(bars.releases.find((b) => b.label === '2022-23')!.count).toBe(42.8);
    // 2021-22 has no yearly expenditure on the portal, so it has no spending bar
    expect(bars.spent.map((b) => b.label)).toEqual(['2022-23', '2023-24', '2024-25', '2025-26']);
  });

  it('links the statewide scheme rows to the district view', () => {
    expect(districtViewFor('Jal Jeevan Mission(JJM)/National Rural Drinking Water Mission')).toEqual({ slug: 'rural-development', fragment: 'jjm' });
    expect(districtViewFor('Pradhan Mantri Krishi Sinchayee Yojana (Watershed Development)')).toEqual({ slug: 'agriculture', fragment: 'wdc-pmksy' });
    expect(districtViewFor('Swachh Bharat Mission (Rural)')).toBeNull();
  });
});

/** Stands in for the ECharts bar list: jsdom has no canvas, and a chart that
 *  keeps animating after its test ends throws into the next test file. */
@Component({ selector: 'app-bar-list', template: '' })
class BarListStub {
  readonly rows = input<unknown[]>([]);
  readonly colorVar = input('--brand');
  readonly max = input<number | undefined>(undefined);
}

async function render(data: SchemeDistricts): Promise<HTMLElement> {
  TestBed.configureTestingModule({
    providers: [provideHttpClient(), provideHttpClientTesting(), provideRouter([])],
    // The map is behind @defer (on viewport); jsdom has no IntersectionObserver,
    // so keep deferred blocks on their placeholder.
    deferBlockBehavior: DeferBlockBehavior.Manual,
  });
  TestBed.overrideComponent(SchemeDistrictsComponent, { remove: { imports: [BarListComponent] }, add: { imports: [BarListStub] } });
  await TestBed.compileComponents();
  const f = TestBed.createComponent(SchemeDistrictsComponent);
  f.componentRef.setInput('data', data);
  TestBed.inject(HttpTestingController).match(() => true).forEach((r) => r.flush([]));
  f.detectChanges();
  return f.nativeElement as HTMLElement;
}

describe('scheme districts panel', () => {
  it('shows the Jal Jeevan Mission snapshot', async () => {
    const el = await render(jjmData);
    expect(el.querySelector('h2')!.textContent).toContain('Jal Jeevan Mission');
    const kpis = el.querySelector('.sd-kpis')!.textContent!;
    expect(kpis).toContain('92.59%');
    expect(kpis).toContain('1,15,94,000 of 1,25,22,219 homes');
    expect(kpis).toContain('18 of 37');
    expect(kpis).toContain('₹14,292 cr');
    expect(kpis).toContain('₹5,900 cr');
    expect(el.textContent).toContain('As read on');
    expect(el.textContent).toContain('not audited');
    // the table is paged (10 of 37) and lists the lowest coverage first
    const body = el.querySelectorAll('tbody tr');
    expect(body.length).toBe(10);
    expect(body[0].textContent).toContain('Ramanathapuram');
    // no issue or complaint counts anywhere near the panel
    expect(el.textContent!.toLowerCase()).not.toMatch(/complaint|issues? (reported|open)/);
  });

  it('shows the WDC-PMKSY 2.0 snapshot with the project named as the portal names it', async () => {
    const el = await render(wdcData);
    expect(el.querySelector('h2')!.textContent).toContain('WDC-PMKSY 2.0');
    const kpis = el.querySelector('.sd-kpis')!.textContent!;
    expect(kpis).toContain('34');
    expect(kpis).toContain('₹368.66 cr');
    expect(kpis).toContain('₹270.99 cr');
    expect(kpis).toContain('1.66 lakh ha');
    expect(el.querySelectorAll('tbody tr').length).toBeGreaterThanOrEqual(8);
    expect(el.textContent).toContain('Union release orders listed on the scheme portal');
    expect(el.textContent).not.toMatch(/latest release/i);
    expect(el.textContent).toContain('CAG’s audited accounts are on the Budget page');
  });
});
