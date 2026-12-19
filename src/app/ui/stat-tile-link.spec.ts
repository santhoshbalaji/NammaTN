import { ChangeDetectionStrategy, Component } from '@angular/core';
import { TestBed } from '@angular/core/testing';
import { provideRouter } from '@angular/router';
import { afterEach, describe, expect, it } from 'vitest';
import { StatTileComponent } from './stat-tile.component';

// Step 3b: the signed-in home snapshot tiles are in-app router links, and the
// /welcome funnel tiles project an animated count-up in place of the number.

@Component({
  imports: [StatTileComponent],
  changeDetection: ChangeDetectionStrategy.OnPush,
  template: `
    <ui-stat-tile id="link" [value]="7" label="Reported by you" [link]="['/issues']" [queryParams]="{ mine: true }" />
    <ui-stat-tile id="slot" label="Reported"><b value class="cu">1,234</b></ui-stat-tile>
    <ui-stat-tile id="plain" [value]="3" label="Taluks" />
  `,
})
class LinkHost {}

afterEach(() => TestBed.resetTestingModule());

describe('ui-stat-tile link + value slot', () => {
  it('renders a router link with query params', () => {
    TestBed.configureTestingModule({ providers: [provideRouter([])] });
    const f = TestBed.createComponent(LinkHost);
    f.detectChanges();
    const a = (f.nativeElement as HTMLElement).querySelector('#link a.ui-st') as HTMLAnchorElement;
    expect(a).not.toBeNull();
    expect(a.getAttribute('href')).toBe('/issues?mine=true');
    expect(a.querySelector('.ui-st-num')!.textContent!.trim()).toBe('7');
  });

  it('projects a custom value element into the number slot', () => {
    TestBed.configureTestingModule({ providers: [provideRouter([])] });
    const f = TestBed.createComponent(LinkHost);
    f.detectChanges();
    const el = f.nativeElement as HTMLElement;
    expect(el.querySelector('#slot .ui-st-num .cu')!.textContent).toBe('1,234');
    expect(el.querySelector('#slot a')).toBeNull();
    expect(el.querySelector('#plain div.ui-st')).not.toBeNull();
  });
});
