import { provideHttpClient, withXhr } from '@angular/common/http';
import { HttpTestingController, TestRequest, provideHttpClientTesting } from '@angular/common/http/testing';
import { TestBed } from '@angular/core/testing';
import { ActivatedRoute, convertToParamMap, provideRouter } from '@angular/router';
import { afterEach, beforeEach, describe, expect, it } from 'vitest';
import { ReportIssueComponent } from './report-issue.component';

/**
 * /report deep links (?category= with ?acId= / ?districtId= / a facility id)
 * fill the form asynchronously. The duplicate-suggestions lookup must run once
 * the category AND a location are known — not only when the citizen types or
 * picks — and only once per set of inputs.
 */
describe('Report issue — duplicate check on deep-link prefill', () => {
  const category = { slug: 'water-supply', name: 'Water supply', nameLocal: null, attributes: [] };

  beforeEach(() => { try { sessionStorage.clear(); } catch { /* no storage */ } });
  afterEach(() => { TestBed.inject(HttpTestingController).verify(); TestBed.resetTestingModule(); });

  function setup(query: Record<string, string>) {
    TestBed.configureTestingModule({
      imports: [ReportIssueComponent],
      providers: [
        provideHttpClient(withXhr()), provideHttpClientTesting(), provideRouter([]),
        { provide: ActivatedRoute, useValue: { snapshot: { queryParamMap: convertToParamMap(query) } } },
      ],
    });
    const c = TestBed.createComponent(ReportIssueComponent).componentInstance;
    const http = TestBed.inject(HttpTestingController);
    c.ngOnInit(); // the prefill logic under test; no need to render the form
    const one = (path: string): TestRequest => http.expectOne((r) => r.url === `/api/v1${path}`);
    const similar = () => http.match((r) => r.url === '/api/v1/issues/similar');
    /** Flush every other request still open (catalogs not under test). */
    const drain = () => http.match(() => true).forEach((r) => r.flush([]));
    return { c, http, one, similar, drain };
  }

  it('runs once the ?acId= constituency resolves its district (after the category)', () => {
    const { c, one, similar, drain } = setup({ category: 'water-supply', acId: '12' });
    one('/issues/categories').flush([category]);
    expect(similar()).toHaveLength(0); // category known, location not yet
    one('/assembly-constituencies').flush([{ id: 12, name: 'Perambur', number: 12, districtId: 3, districtName: 'Chennai' }]);
    const reqs = similar();
    expect(reqs).toHaveLength(1);
    expect(reqs[0].request.params.get('category')).toBe('water-supply');
    expect(reqs[0].request.params.get('districtId')).toBe('3');
    reqs[0].flush([{ id: 99, title: 'No water', status: 'open' }]);
    expect(c.similarIssues().map((i) => i.id)).toEqual([99]);
    drain();
  });

  it('runs once the ?districtId= deep link lands, whichever response comes first', () => {
    const { one, similar, drain } = setup({ category: 'water-supply', districtId: '5' });
    one('/issues/categories').flush([category]);
    one('/jurisdiction/districts').flush([{ id: 5, name: 'Madurai' }]);
    const reqs = similar();
    expect(reqs).toHaveLength(1);
    expect(reqs[0].request.params.get('districtId')).toBe('5');
    reqs[0].flush([]);
    drain();
    expect(similar()).toHaveLength(0); // later prefill steps don't repeat it
  });

  it('runs with the pin of a ?waterAssetId= facility link', () => {
    const { one, similar, drain } = setup({ category: 'water-supply', waterAssetId: '77' });
    one('/issues/categories').flush([category]);
    expect(similar()).toHaveLength(0);
    one('/water-assets/77').flush({ id: 77, name: 'Big tank', latitude: 10.5, longitude: 78.1 });
    const reqs = similar();
    expect(reqs).toHaveLength(1);
    expect(reqs[0].request.params.get('lat')).toBe('10.5');
    expect(reqs[0].request.params.get('lng')).toBe('78.1');
    reqs[0].flush([]);
    drain();
  });

  it('asks for one line or a photo before sending, but not for a confidential report', () => {
    const { c, one, http, drain } = setup({});
    one('/issues/categories').flush([category, { slug: 'women-safety', name: 'Women safety', confidential: true }]);
    drain();
    const sent = () => http.match((r) => r.method === 'POST');
    c.category = 'water-supply';
    c.acId = 12;
    c.submit();
    expect(c.error()).toContain('one line');
    expect(sent()).toHaveLength(0);

    c.title = 'No water since Monday';
    c.submit();
    expect(c.error()).toBe('');
    sent().forEach((r) => r.flush({ id: 1 }));

    c.title = '';
    c.category = 'women-safety';
    c.submit();
    const confidential = sent();
    expect(confidential).toHaveLength(1);
    confidential[0].flush({ id: 2 });
    drain();
  });
});
