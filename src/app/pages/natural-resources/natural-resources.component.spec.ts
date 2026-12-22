import { provideHttpClient } from '@angular/common/http';
import { provideHttpClientTesting } from '@angular/common/http/testing';
import { DeferBlockBehavior, TestBed } from '@angular/core/testing';
import { provideRouter } from '@angular/router';
import { Observable, of, throwError } from 'rxjs';
import { beforeEach, describe, expect, it } from 'vitest';

import { MineralAssetPoint, PortalAssetsService } from '../../core/portal/portal-assets.service';
import { NaturalResourcesComponent } from './natural-resources.component';

const quarry: MineralAssetPoint = {
  id: 9, name: 'Test quarry', kind: 'quarry', mineral: 'granite', status: 'active',
  latitude: 11, longitude: 78, openIssues: 0, leaseExpired: false,
};
const NOTE = 'No quarries or leases are listed here yet';

describe('mines page register', () => {
  beforeEach(() => TestBed.resetTestingModule());

  function open(points$: Observable<MineralAssetPoint[]>): HTMLElement {
    TestBed.configureTestingModule({
      deferBlockBehavior: DeferBlockBehavior.Manual, // the map is not under test
      providers: [
        provideRouter([]),
        provideHttpClient(),
        provideHttpClientTesting(),
        { provide: PortalAssetsService, useValue: { mineralAssetPoints: () => points$ } },
      ],
    });
    const fixture = TestBed.createComponent(NaturalResourcesComponent);
    fixture.detectChanges();
    return fixture.nativeElement as HTMLElement;
  }

  it('says nothing is listed instead of showing zeros and filters', () => {
    const el = open(of([]));
    expect(el.textContent).toContain(NOTE);
    expect(el.querySelector('.mp-kpis')).toBeNull();
    expect(el.querySelector('.mp-filters')).toBeNull();
    expect(el.textContent).toContain('Report illegal mining');
  });

  it('shows the counts and filters once a record exists', () => {
    const el = open(of([quarry]));
    expect(el.textContent).not.toContain(NOTE);
    expect(el.querySelector('.mp-kpis')).not.toBeNull();
    expect(el.textContent).toContain('Test quarry');
  });

  it('a failed load is an error, not an empty register', () => {
    const el = open(throwError(() => new Error('offline')));
    expect(el.textContent).not.toContain(NOTE);
    expect(el.textContent).toContain('Could not load mineral assets.');
  });
});
