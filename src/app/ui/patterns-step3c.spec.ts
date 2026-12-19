import { ChangeDetectionStrategy, Component } from '@angular/core';
import { provideHttpClient, withXhr } from '@angular/common/http';
import { HttpTestingController, provideHttpClientTesting } from '@angular/common/http/testing';
import { TestBed } from '@angular/core/testing';
import { provideRouter } from '@angular/router';
import { afterEach, describe, expect, it } from 'vitest';
import { ListCardComponent } from './list-card.component';
import { EmptyStateComponent } from './empty-state.component';
import { LegalLayoutComponent } from '../pages/legal/legal-layout.component';
import { MakkalArangamComponent } from '../pages/makkal-arangam/makkal-arangam.component';

// Step 3c: public pages (notifications, legal, Makkal Arangam …) on the
// design-system primitives.

@Component({
  imports: [ListCardComponent],
  changeDetection: ChangeDetectionStrategy.OnPush,
  template: `
    <ui-list-card id="on" title="Unread" highlight />
    <ui-list-card id="off" title="Read" />
  `,
})
class HighlightHost {}

afterEach(() => TestBed.resetTestingModule());

describe('ui-list-card highlight', () => {
  it('marks only the highlighted card (unread notification)', () => {
    TestBed.configureTestingModule({ providers: [provideRouter([])] });
    const f = TestBed.createComponent(HighlightHost);
    f.detectChanges();
    const el = f.nativeElement as HTMLElement;
    expect(el.querySelector('#on .ui-lc')?.classList.contains('ui-lc--highlight')).toBe(true);
    expect(el.querySelector('#off .ui-lc')?.classList.contains('ui-lc--highlight')).toBe(false);
  });
});

@Component({
  imports: [LegalLayoutComponent],
  changeDetection: ChangeDetectionStrategy.OnPush,
  template: `<app-legal-layout docTitle="Terms of Use" summary="Plain rules." updated="1 Nov 2026"><section class="legal-section"><h2>1. Intro</h2></section></app-legal-layout>`,
})
class LegalHost {}

describe('legal layout', () => {
  it('has one h1, the three document tabs, the independence notice and the sole-maintainer footer', () => {
    TestBed.configureTestingModule({ providers: [provideRouter([])] });
    const f = TestBed.createComponent(LegalHost);
    f.detectChanges();
    const el = f.nativeElement as HTMLElement;
    expect(el.querySelectorAll('h1').length).toBe(1);
    expect(el.querySelector('h1')?.textContent).toContain('Terms of Use');
    const tabs = [...el.querySelectorAll('nav[aria-label="Legal documents"] a')].map((a) => a.getAttribute('href'));
    expect(tabs).toEqual(['/privacy', '/terms', '/disclaimer']);
    expect(el.querySelector('ui-notice')?.textContent).toContain('not a government website');
    expect(el.querySelector('.legal-foot')?.textContent).toContain('Santhosh Balaji S');
    expect(el.textContent).toContain('Last updated 1 Nov 2026');
  });
});

describe('Makkal Arangam', () => {
  it('is one directory page: one h1, the independence notice, the numbers and no dates to respond by', () => {
    TestBed.configureTestingModule({
      imports: [MakkalArangamComponent],
      providers: [provideHttpClient(withXhr()), provideHttpClientTesting(), provideRouter([])],
    });
    const f = TestBed.createComponent(MakkalArangamComponent);
    f.detectChanges();
    const http = TestBed.inject(HttpTestingController);
    for (const r of http.match((q) => q.url.endsWith('/petitions'))) {
      r.flush({ items: [], total: 0, page: 1, pageSize: 12, summary: { petitions: 0, signatures: 0, responseRequested: 0, replied: 0 } });
    }
    for (const r of http.match(() => true)) r.flush([]);
    f.detectChanges();
    const el = f.nativeElement as HTMLElement;
    expect(el.querySelectorAll('h1').length).toBe(1);
    expect(el.querySelector('ui-directory-page')).not.toBeNull();
    expect(el.querySelector('ui-notice')?.textContent).toContain('independent of the Government');
    expect(el.querySelectorAll('ui-stat-tile').length).toBe(4);
    expect(el.textContent).not.toMatch(/deadline|overdue|days left/i);
    f.destroy();
  });
});

@Component({
  imports: [EmptyStateComponent],
  changeDetection: ChangeDetectionStrategy.OnPush,
  template: `<ui-empty-state id="page" title="Page not found" message="Gone." [titleLevel]="1" /><ui-empty-state id="inline" title="Nothing" message="Empty." />`,
})
class EmptyHost {}

describe('ui-empty-state titleLevel', () => {
  it('renders the title as the page <h1> only when asked', () => {
    TestBed.configureTestingModule({ providers: [provideRouter([])] });
    const f = TestBed.createComponent(EmptyHost);
    f.detectChanges();
    const el = f.nativeElement as HTMLElement;
    expect(el.querySelector('#page h1')?.textContent).toContain('Page not found');
    expect(el.querySelector('#inline h1')).toBeNull();
    expect(el.querySelector('#inline p.ues-title')?.textContent).toContain('Nothing');
  });
});
