import { ChangeDetectionStrategy, Component } from '@angular/core';
import { TestBed } from '@angular/core/testing';
import { provideRouter } from '@angular/router';
import { afterEach, describe, expect, it } from 'vitest';
import { StatTileComponent } from './stat-tile.component';

// Step 3b: KPI tiles that drill down inside the app (the industries
// conversion rail) are router links, not toggle buttons.

@Component({
  imports: [StatTileComponent],
  changeDetection: ChangeDetectionStrategy.OnPush,
  template: `
    <ui-stat-tile id="lnk" [value]="12" label="Approvals" [link]="['/industries']" [queryParams]="{ view: 'agreements', stage: 'approvals' }" />
    <ui-stat-tile id="plain" [value]="3" label="Operations" />
  `,
})
class LinkHost {}

afterEach(() => TestBed.resetTestingModule());

describe('ui-stat-tile link', () => {
  it('renders a router link with the query params; plain tiles stay a div', () => {
    TestBed.configureTestingModule({ providers: [provideRouter([])] });
    const f = TestBed.createComponent(LinkHost);
    f.detectChanges();
    const el = f.nativeElement as HTMLElement;
    const a = el.querySelector('#lnk a') as HTMLAnchorElement;
    expect(a).toBeTruthy();
    expect(a.getAttribute('href')).toBe('/industries?view=agreements&stage=approvals');
    expect(a.textContent).toContain('Approvals');
    expect(el.querySelector('#plain a')).toBeNull();
    expect(el.querySelector('#plain div.ui-st')).toBeTruthy();
  });
});
