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
