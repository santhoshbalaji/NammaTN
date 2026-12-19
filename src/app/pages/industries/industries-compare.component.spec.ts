import { TestBed } from '@angular/core/testing';
import { provideRouter } from '@angular/router';
import { afterEach, describe, expect, it } from 'vitest';
import { IndustriesCompareComponent, formatCompareValue } from './industries-compare.component';
import { COMPARE_MEASURES, STATES } from './industries-compare.data';

describe('Industries · Compare states', () => {
  afterEach(() => TestBed.resetTestingModule());

  function render(measure = '') {
    TestBed.configureTestingModule({ imports: [IndustriesCompareComponent], providers: [provideRouter([])] });
    const f = TestBed.createComponent(IndustriesCompareComponent);
    f.componentRef.setInput('measure', measure);
    f.detectChanges();
    return { f, el: f.nativeElement as HTMLElement };
  }

  it('every measure has all 8 states, a period and an official source', () => {
    for (const m of COMPARE_MEASURES) {
      for (const s of STATES) expect(Number.isFinite(m.values[s.key]), `${m.key}/${s.key}`).toBe(true);
      expect(m.period).toMatch(/^\d{4}(-\d{2})?$/);
      expect(m.sources.length).toBeGreaterThan(0);
      for (const src of m.sources) expect(src.href).toMatch(/^https:\/\/([a-z-]+\.)*(gov\.in|nic\.in)\//);
    }
  });

  it('ranks highest first and highlights Tamil Nadu', () => {
    const { el } = render('growth');
    const rows = [...el.querySelectorAll('.cmp-row')];
    expect(rows).toHaveLength(8);
    expect(rows[0].classList).toContain('is-tn');
    expect(rows[0].textContent).toContain('Tamil Nadu');
    expect(rows[0].textContent).toContain('11.2%');
    expect(el.textContent).toContain('Tamil Nadu: 11.2% — 1st of the 8 states shown.');
    expect(el.textContent).toContain('All-India: 6.5%');
  });

  it('ranks unemployment lowest first', () => {
    const { el } = render('unemployment');
    const rows = [...el.querySelectorAll('.cmp-row')];
    expect(rows[0].textContent).toContain('Gujarat');
    expect(el.textContent).toContain('Tamil Nadu: 3.4% — 5th of the 8 states shown.');
    expect(el.textContent).toContain('Lower is better');
  });

  it('falls back to the first measure for an unknown key', () => {
    const { el } = render('nope');
    expect(el.querySelector('.cmp-title')?.textContent).toContain('Economic growth');
  });

  it('formats values with Indian grouping and plain units', () => {
    expect(formatCompareValue(3147520, 'count')).toBe('31.48 lakh');
    expect(formatCompareValue(41221, 'count')).toBe('41,221');
    expect(formatCompareValue(361619, 'rupees')).toBe('₹3,61,619');
    expect(formatCompareValue(59287.27, 'usdMillion')).toBe('US$59,287 million');
    expect(formatCompareValue(18.2284, 'pct')).toBe('18.2%');
  });
});
