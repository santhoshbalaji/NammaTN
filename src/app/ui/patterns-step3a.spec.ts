import { ChangeDetectionStrategy, Component } from '@angular/core';
import { TestBed } from '@angular/core/testing';
import { provideRouter, Router, RouterLink, RouterLinkActive } from '@angular/router';
import { afterEach, beforeEach, describe, expect, it } from 'vitest';
import { HlmTabsLink, HlmTabsNav } from '@spartan-ng/helm/tabs';
import { ListCardComponent } from './list-card.component';
import { PageHeaderComponent } from './page-header.component';
import { StatTileComponent } from './stat-tile.component';

// Step 3a (public pages onto spartan): route tab-nav, linked stat tile,
// dense list card, page-header lead paragraph.

@Component({ template: '' })
class Blank {}

@Component({
  imports: [HlmTabsNav, HlmTabsLink, RouterLink, RouterLinkActive, StatTileComponent, ListCardComponent, PageHeaderComponent],
  changeDetection: ChangeDetectionStrategy.Eager,
  template: `
    <ui-page-header title="Hospitals" subtitle="மருத்துவமனைகள்" description="Government hospitals across Tamil Nadu." />
    <nav hlmTabsNav variant="line" aria-label="Sections">
      <a hlmTabsLink id="t-a" routerLink="/a" routerLinkActive #ra="routerLinkActive" [active]="ra.isActive" ariaCurrentWhenActive="page">A</a>
      <a hlmTabsLink id="t-b" routerLink="/b" routerLinkActive #rb="routerLinkActive" [active]="rb.isActive" ariaCurrentWhenActive="page">B</a>
    </nav>
    <ui-stat-tile id="tel" value="100" label="Police" href="tel:100" ariaLabel="Call 100 — Police" />
    <ui-list-card id="dense" dense title="Chennai City" [link]="['/b']" />
  `,
})
class Host {}

const settle = async (f: { detectChanges(): void; whenStable(): Promise<unknown> }) => {
  f.detectChanges();
  await f.whenStable();
  await new Promise((r) => setTimeout(r, 0));
  f.detectChanges();
};

beforeEach(() => TestBed.configureTestingModule({ providers: [provideRouter([{ path: 'a', component: Blank }, { path: 'b', component: Blank }])] }));
afterEach(() => TestBed.resetTestingModule());

describe('step 3a patterns', () => {
  it('route tabs are real links; the active one is marked and aria-current', async () => {
    await TestBed.inject(Router).navigateByUrl('/b');
    const f = TestBed.createComponent(Host);
    await settle(f);
    const el = f.nativeElement as HTMLElement;
    const a = el.querySelector('#t-a')!, b = el.querySelector('#t-b')!;
    expect(a.getAttribute('href')).toBe('/a');
    expect(b.hasAttribute('data-active')).toBe(true);
    expect(b.getAttribute('aria-current')).toBe('page');
    expect(a.hasAttribute('data-active')).toBe(false);
    expect(a.getAttribute('aria-current')).toBeNull();
    expect(el.querySelector('nav')?.getAttribute('data-orientation')).toBe('horizontal');
  });

  it('page header renders a real h1, the Tamil tagline and the lead', async () => {
    const f = TestBed.createComponent(Host);
    await settle(f);
    const el = f.nativeElement as HTMLElement;
    expect(el.querySelector('ui-page-header h1')?.textContent?.trim()).toBe('Hospitals');
    expect(el.querySelector('ui-page-header [lang="ta"]')?.textContent).toContain('மருத்துவமனைகள்');
    expect(el.querySelector('.ui-ph-desc')?.textContent).toContain('Government hospitals');
  });

  it('a stat tile with href is one named link; a dense list card is compact', async () => {
    const f = TestBed.createComponent(Host);
    await settle(f);
    const el = f.nativeElement as HTMLElement;
    const tel = el.querySelector('#tel a')!;
    expect(tel.getAttribute('href')).toBe('tel:100');
    expect(tel.getAttribute('aria-label')).toBe('Call 100 — Police');
    expect(el.querySelector('#dense article')?.classList).toContain('ui-lc--dense');
  });
});
