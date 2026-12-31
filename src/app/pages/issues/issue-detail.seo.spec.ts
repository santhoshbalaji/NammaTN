import { provideHttpClient, withXhr } from '@angular/common/http';
import { HttpTestingController, provideHttpClientTesting } from '@angular/common/http/testing';
import { TestBed } from '@angular/core/testing';
import { Meta } from '@angular/platform-browser';
import { ActivatedRoute, convertToParamMap, provideRouter } from '@angular/router';
import { afterEach, describe, expect, it } from 'vitest';
import { IssueDetailComponent } from './issue-detail.component';

/** Load report 7 as the API answers it, without rendering the page. */
function load(over: Record<string, unknown>) {
  TestBed.configureTestingModule({
    providers: [
      provideHttpClient(withXhr()), provideHttpClientTesting(), provideRouter([]),
      { provide: ActivatedRoute, useValue: { snapshot: { paramMap: convertToParamMap({ id: '7' }), queryParamMap: convertToParamMap({}), data: {} } } },
    ],
  });
  TestBed.createComponent(IssueDetailComponent).componentInstance.ngOnInit();
  TestBed.inject(HttpTestingController)
    .expectOne((r) => r.url.endsWith('/issues/7'))
    .flush({ id: 7, title: 'Motor broken, call 9488253981', description: 'Write to me@example.com', displayStatus: 'unverified', severity: 'low', ...over });
  const meta = TestBed.inject(Meta);
  return (name: string) => meta.getTag(`name='${name}'`)?.content;
}

describe('issue page search metadata', () => {
  // The test document's head outlives each TestBed.
  afterEach(() => document.head.querySelectorAll("meta[name='robots']").forEach((m) => m.remove()));

  it('marks a thin or hidden report noindex, as the API says', () => {
    expect(load({ indexable: false })('robots')).toBe('noindex, follow');
  });

  it('leaves an indexable report indexed, with contact details masked', () => {
    const tag = load({ indexable: true });
    expect(tag('robots')).toBeUndefined();
    expect(tag('description')).toBe('Write to [email hidden] Status: Unverified.');
    expect(tag('twitter:title')).toBe('Motor broken, call [phone number hidden] (#7) · NammaTN');
  });
});

describe('issue page layout', () => {
  function render(over: Record<string, unknown>) {
    TestBed.configureTestingModule({
      providers: [
        provideHttpClient(withXhr()), provideHttpClientTesting(), provideRouter([]),
        { provide: ActivatedRoute, useValue: { snapshot: { paramMap: convertToParamMap({ id: '7' }), queryParamMap: convertToParamMap({}), data: {} } } },
      ],
    });
    const f = TestBed.createComponent(IssueDetailComponent);
    f.detectChanges();
    TestBed.inject(HttpTestingController).expectOne((r) => r.url.endsWith('/issues/7')).flush({
      id: 7, title: 'Street light', displayStatus: 'unverified', severity: 'low', categorySlug: 'streetlights', categoryName: 'Street Lights', createdAt: '2026-12-30T04:00:00Z',
      reportStatus: 'pending', reportConfirms: 0, reportDisputes: 0, fixStatus: 'none', fixConfirms: 0, fixDisputes: 0, ...over,
    });
    f.detectChanges();
    const el = f.nativeElement as HTMLElement;
    return { el, order: () => [...el.querySelectorAll('.rp-grid h2')].map((h) => h.textContent?.trim()) };
  }

  it('has one h1, the title as written, and the sections in order', () => {
    const { el, order } = render({});
    expect([...el.querySelectorAll('h1')].map((h) => h.textContent)).toEqual(['Street light']);
    expect(order()).toEqual(['Community verification', 'Location', 'Updates', 'Relevant public authority']);
  });

  it('keeps a women-safety report out of community voting, with help first', () => {
    const { el, order } = render({ categorySlug: 'women-safety' });
    expect(el.querySelector('app-issue-verification')).toBeNull();
    expect(el.querySelector('app-safety-helpline-banner')).not.toBeNull();
    expect(order().slice(0, 2)).toEqual(['Confidential report', 'Official contacts']);
  });

  it('shows bribe amounts and the anti-corruption contact before the updates', () => {
    const { el, order } = render({ categorySlug: 'corruption-bribery', bribeAmountDemanded: 50000 });
    expect(el.querySelector('.rp-asked')?.textContent).toContain('₹');
    expect(order().indexOf('Official contacts')).toBeLessThan(order().indexOf('Updates'));
  });

  it('shows the police track only when there is one', () => {
    expect(render({ policeStatus: 'in_progress', policeFirRef: 'CSR 1' }).order()).toContain('Police status');
  });
});
