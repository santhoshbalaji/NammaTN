import { provideHttpClient } from '@angular/common/http';
import { HttpTestingController, provideHttpClientTesting } from '@angular/common/http/testing';
import { Type } from '@angular/core';
import { TestBed } from '@angular/core/testing';
import { provideRouter } from '@angular/router';
import { SwPush } from '@angular/service-worker';
import { NEVER } from 'rxjs';
import { AreaLinksComponent } from './area-links.component';
import { NextStepsComponent } from './next-steps.component';

function setup() {
  TestBed.configureTestingModule({
    providers: [provideRouter([]), provideHttpClient(), provideHttpClientTesting(), { provide: SwPush, useValue: { isEnabled: false, subscription: NEVER } }],
  });
}

function make<T>(type: Type<T>, inputs: Record<string, unknown>) {
  const f = TestBed.createComponent(type);
  for (const [k, v] of Object.entries(inputs)) f.componentRef.setInput(k, v);
  f.detectChanges();
  const el = f.nativeElement as HTMLElement;
  return { f, el, http: TestBed.inject(HttpTestingController), hrefs: () => [...el.querySelectorAll('a')].map((a) => a.getAttribute('href')) };
}

describe('AreaLinksComponent', () => {
  beforeEach(setup);

  it('links to the district’s pages, and keeps them when its news fails', () => {
    const { f, http, hrefs } = make(AreaLinksComponent, { district: 'The Nilgiris', districtId: 7 });
    const links = ['/my-ward?in=The%20Nilgiris', '/hospitals?district=7', '/districts/the-nilgiris'];
    expect(hrefs()).toEqual(links);
    http.expectOne((r) => r.url.endsWith('/areas/the-nilgiris')).flush('', { status: 500, statusText: 'x' });
    f.detectChanges();
    expect(hrefs()).toEqual(links);
  });

  it('adds the dams where the district has some', () => {
    const { f, http, hrefs } = make(AreaLinksComponent, { district: 'Salem' });
    http.expectOne((r) => r.url.endsWith('/areas/salem')).flush({ jobTotal: 0, holidays: [], dams: [{ name: { en: 'Mettur Dam', ta: '' }, level: null }] });
    f.detectChanges();
    expect(hrefs().at(-1)).toBe('/dams?in=salem');
  });
});

describe('NextStepsComponent', () => {
  beforeEach(setup);

  it('offers a report, the district and its jobs, with one request shared with the chips', () => {
    const { f, el, http, hrefs } = make(NextStepsComponent, { district: 'Salem', districtId: 12, place: 'Ammapet', servicesAnchor: 'police-services' });
    make(AreaLinksComponent, { district: 'Salem' });
    expect(el.textContent).toContain('water near Ammapet?');
    expect(el.textContent).toContain('Follow Salem');
    // The station itself is not part of a road or water report.
    expect(hrefs()).toEqual(['/report?districtId=12', '/#police-services', '/jobs/salem', '/exams', '/benefits']);
    expect(el.textContent).toContain('Jobs here and State exams');
    http.expectOne((r) => r.url.endsWith('/areas/salem')).flush({ jobTotal: 3, holidays: [], dams: [] });
    f.detectChanges();
    expect(el.textContent).toContain('3 jobs open now');
  });

  it('names the district and opens the police portal where the page has no list of services', () => {
    const { el, hrefs } = make(NextStepsComponent, { district: 'Salem' });
    expect(el.textContent).toContain('water near Salem?');
    expect(hrefs()).toContain('https://www.police.tn.gov.in');
  });
});
