import { DOCUMENT } from '@angular/common';
import { provideHttpClient } from '@angular/common/http';
import { provideHttpClientTesting } from '@angular/common/http/testing';
import { TestBed } from '@angular/core/testing';
import { ActivatedRoute, convertToParamMap, provideRouter } from '@angular/router';
import { Observable, Subject, of, throwError } from 'rxjs';
import { afterEach, beforeEach, describe, expect, it } from 'vitest';

import { IssueService } from '../../core/issues/issue.service';
import { Issue } from '../../core/issues/issue.models';
import { WaterAssetDetail } from '../../core/water-assets/water-asset.models';
import { WaterAssetService } from '../../core/water-assets/water-asset.service';
import { WaterAssetDetailComponent } from './water-asset-detail.component';

const asset = (name: string): WaterAssetDetail => ({
  id: 7, name, type: 'tank', latitude: 11, longitude: 78, openIssues: 0, resolvedIssues: 0,
  encroachmentReports: 0, ownerDepartmentSlug: 'water-resources', ownerDepartmentName: 'Water Resources',
  relatedDepartments: [],
});
const issue = (isPublic: boolean) => ({ id: 1, title: 'Blocked sluice', isPublic }) as Issue;

describe('water body page indexing', () => {
  let doc: Document;

  const robots = () => doc.head.querySelector('meta[name="robots"]')?.getAttribute('content') ?? null;
  const clearHead = () => doc.head
    .querySelectorAll('meta[name="robots"], link[rel="canonical"], link[rel="alternate"]')
    .forEach((el) => el.remove());

  function open(issues$: Observable<Issue[]>, name = 'Periya Eri') {
    TestBed.configureTestingModule({
      providers: [
        provideRouter([]),
        provideHttpClient(),
        provideHttpClientTesting(),
        { provide: ActivatedRoute, useValue: { snapshot: { paramMap: convertToParamMap({ id: '7' }) } } },
        { provide: WaterAssetService, useValue: { waterAsset: () => of(asset(name)), storageHistory: () => of([]) } },
        { provide: IssueService, useValue: { list: () => issues$ } },
      ],
    });
    // Indexing is decided in the class; the template (map, lists) is not under test.
    TestBed.overrideComponent(WaterAssetDetailComponent, { set: { template: '', imports: [] } });
    doc = TestBed.inject(DOCUMENT);
    clearHead();
    const fixture = TestBed.createComponent(WaterAssetDetailComponent);
    fixture.detectChanges();
    return fixture;
  }

  beforeEach(() => TestBed.resetTestingModule());
  afterEach(() => clearHead());

  it('is noindex when there is no public report', () => {
    open(of([]));
    expect(robots()).toBe('noindex, follow');
    expect(doc.head.querySelectorAll('link[rel="alternate"][hreflang]').length).toBe(0);
  });

  it('does not count the reporter\'s own hidden report', () => {
    open(of([issue(false)]));
    expect(robots()).toBe('noindex, follow');
  });

  it('stays indexable with a public report', () => {
    open(of([issue(true)]));
    expect(robots()).toBeNull();
    expect(doc.head.querySelectorAll('link[rel="alternate"][hreflang]').length).toBe(3);
  });

  it('keeps a placeholder-named tank noindex even with a report', () => {
    open(of([issue(true)]), 'Tank');
    expect(robots()).toBe('noindex, follow');
  });

  it('decides nothing when the reports fail to load', () => {
    open(throwError(() => ({ status: 500 })));
    expect(robots()).toBeNull();
  });

  it('ignores a reply that arrives after the page is left', () => {
    const late = new Subject<Issue[]>();
    open(late).destroy();
    late.next([]);
    expect(robots()).toBeNull();
  });
});
