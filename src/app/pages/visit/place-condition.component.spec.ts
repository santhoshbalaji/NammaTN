import { provideHttpClient } from '@angular/common/http';
import { HttpTestingController, provideHttpClientTesting } from '@angular/common/http/testing';
import { TestBed } from '@angular/core/testing';
import { provideRouter } from '@angular/router';
import type { HeritageSite, PlaceVisit } from '../../core/heritage/heritage.models';
import { PlaceConditionComponent } from './place-condition.component';

const site = { slug: 'x', name: 'X temple', latitude: 11, longitude: 78 } as HeritageSite;
const visit = {
  conditionDays: 30, openReports: 2, fixedReports: 1,
  condition: [{ item: 'toilets', good: 0, poor: 0 }, { item: 'water', good: 3, poor: 1 }],
} as PlaceVisit;

describe('PlaceConditionComponent', () => {
  function setup() {
    TestBed.configureTestingModule({ imports: [PlaceConditionComponent], providers: [provideHttpClient(), provideHttpClientTesting(), provideRouter([])] });
    const f = TestBed.createComponent(PlaceConditionComponent);
    f.componentRef.setInput('site', site);
    f.componentRef.setInput('visit', visit);
    f.detectChanges();
    return { f, el: f.nativeElement as HTMLElement, http: TestBed.inject(HttpTestingController) };
  }

  it('says when nobody has answered and shows the counts otherwise', () => {
    const { el } = setup();
    expect(el.textContent).toContain('No answers in the last 30 days');
    expect(el.textContent).toContain('3 good, 1 poor in the last 30 days');
    expect(el.textContent).toContain('2 open, 1 confirmed fixed');
  });

  it('counts a "poor" answer and offers a report with the right category', () => {
    const { f, el, http } = setup();
    el.querySelectorAll('button')[1].click();
    const req = http.expectOne((r) => r.url.endsWith('/heritage/sites/x/condition'));
    expect(req.request.body).toEqual({ item: 'toilets', good: false });
    req.flush({ counted: true, condition: [{ item: 'toilets', good: 0, poor: 1 }, visit.condition[1]] });
    f.detectChanges();
    expect(el.textContent).toContain('0 good, 1 poor');
    expect(el.textContent).toContain('Your answer is counted');
    expect(el.querySelector('a')?.getAttribute('href')).toContain('category=garbage-sanitation');
    expect(el.querySelectorAll('button')[0].disabled).toBe(true);
  });

  it('lets the visitor try again after a failure', () => {
    const { f, el, http } = setup();
    el.querySelectorAll('button')[0].click();
    http.expectOne((r) => r.url.endsWith('/condition')).flush('', { status: 503, statusText: 'busy' });
    f.detectChanges();
    expect(el.textContent).toContain('not saved');
    expect(el.querySelectorAll('button')[0].disabled).toBe(false);
  });
});
