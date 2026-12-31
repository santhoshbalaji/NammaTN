import { provideHttpClient } from '@angular/common/http';
import { HttpTestingController, provideHttpClientTesting } from '@angular/common/http/testing';
import { TestBed } from '@angular/core/testing';
import { provideRouter } from '@angular/router';
import { SwPush } from '@angular/service-worker';
import { NEVER } from 'rxjs';
import { AreaLinksComponent } from './area-links.component';

describe('AreaLinksComponent', () => {
  function make(district: string, districtId?: number) {
    TestBed.configureTestingModule({
      providers: [provideRouter([]), provideHttpClient(), provideHttpClientTesting(), { provide: SwPush, useValue: { isEnabled: false, subscription: NEVER } }],
    });
    const f = TestBed.createComponent(AreaLinksComponent);
    f.componentRef.setInput('district', district);
    f.componentRef.setInput('districtId', districtId);
    f.detectChanges();
    const el = f.nativeElement as HTMLElement;
    return { f, el, http: TestBed.inject(HttpTestingController), hrefs: () => [...el.querySelectorAll('a')].map((a) => a.getAttribute('href')) };
  }

  it('links to the district’s pages before the figures arrive, and keeps them when they fail', () => {
    const { f, el, http, hrefs } = make('The Nilgiris', 7);
    const links = ['/jobs/the-nilgiris', '/my-ward?in=The%20Nilgiris', '/hospitals?district=7', '/benefits', '/districts/the-nilgiris'];
    expect(hrefs()).toEqual(links);
    http.expectOne((r) => r.url.endsWith('/areas/the-nilgiris')).flush('', { status: 500, statusText: 'x' });
    f.detectChanges();
    expect(hrefs()).toEqual(links);
    expect(el.textContent).toContain('Collector, MLAs, taluks and what is new');
  });

  it('fills in jobs, the next holiday and the largest dam', () => {
    const { f, el, http, hrefs } = make('Salem');
    http.expectOne((r) => r.url.endsWith('/areas/salem')).flush({
      jobTotal: 3, holidays: [{ date: '2027-01-15', name: 'Pongal', nameLocal: 'பொங்கல்' }],
      dams: [{ name: { en: 'Small', ta: '' }, level: null }, { name: { en: 'Mettur Dam', ta: '' }, level: { storageMcft: 5, pct: 62.4 } }],
    });
    f.detectChanges();
    expect(el.textContent).toContain('3 jobs open now');
    expect(el.textContent).toContain('Next holiday: Pongal, Friday, 15 January');
    expect(el.textContent).toContain('Mettur Dam: 62% full');
    expect(hrefs().at(-1)).toBe('/dams?in=salem');
    expect(hrefs()).toContain('/hospitals');
  });
});
