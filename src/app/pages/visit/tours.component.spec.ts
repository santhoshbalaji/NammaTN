import { provideHttpClient } from '@angular/common/http';
import { HttpTestingController, provideHttpClientTesting } from '@angular/common/http/testing';
import { TestBed } from '@angular/core/testing';
import { ActivatedRoute, convertToParamMap, provideRouter } from '@angular/router';
import { of } from 'rxjs';
import type { GovTour } from '../../core/heritage/heritage.models';
import { ToursComponent } from './tours.component';

const tour = (id: string, operator: GovTour['operator'], more: Partial<GovTour> = {}): GovTour => ({
  id, operator, title: { en: id, ta: id }, route: { en: '', ta: '' }, when: { en: 'Daily', ta: '' },
  from: [{ id: 'chennai', en: 'Chennai', ta: 'சென்னை' }], days: 1, for: ['pilgrim'], url: `https://example.test/${id}`, ...more,
});

describe('ToursComponent', () => {
  function setup(query: Record<string, string> = {}) {
    const map = convertToParamMap(query);
    TestBed.configureTestingModule({
      imports: [ToursComponent],
      providers: [
        provideHttpClient(), provideHttpClientTesting(), provideRouter([]),
        { provide: ActivatedRoute, useValue: { snapshot: { queryParamMap: map }, queryParamMap: of(map) } },
      ],
    });
    const f = TestBed.createComponent(ToursComponent);
    f.detectChanges();
    const http = TestBed.inject(HttpTestingController);
    http.expectOne((r) => r.url.endsWith('/heritage/tours')).flush({
      checkedOn: '2026-12-22',
      tours: [tour('t1', 'ttdc'), tour('t2', 'ttdc'), tour('i1', 'irctc', { days: 3 }), tour('b1', 'tnstc', { from: [{ id: 'madurai', en: 'Madurai', ta: 'மதுரை' }] })],
    });
    f.detectChanges();
    const cards = () => [...(f.nativeElement as HTMLElement).querySelectorAll('app-gov-tour-card')].map((c) => c.textContent ?? '');
    return { f, http, cards };
  }

  it('takes the operators in turn, and shows today’s fare once it is read', () => {
    const { f, http, cards } = setup();
    expect(f.componentInstance.found().map((t) => t.id)).toEqual(['t1', 'b1', 'i1', 't2']);
    expect(cards()[0]).not.toContain('₹');
    http.expectOne((r) => r.url.endsWith('/tours/fares')).flush({ fares: { t1: 12300 }, gone: ['t2'], checkedAt: { ttdc: '2026-12-22T14:00:00Z' } });
    f.detectChanges();
    expect(cards()).toHaveLength(3);
    expect(cards()[0]).toContain('₹12,300');
    expect(cards()[1]).toContain('Fare on the official page');
  });

  it('filters by operator and length, and ignores a city no tour starts from', () => {
    const { f } = setup({ by: 'irctc', days: '2-3', from: 'salem' });
    expect(f.componentInstance.found().map((t) => t.id)).toEqual(['i1']);
    expect(f.componentInstance.from()).toBe('');
  });
});
