import { ChangeDetectionStrategy, Component, NO_ERRORS_SCHEMA } from '@angular/core';
import { provideHttpClient } from '@angular/common/http';
import { provideHttpClientTesting } from '@angular/common/http/testing';
import { TestBed } from '@angular/core/testing';
import { provideRouter } from '@angular/router';
import { LucideBuilding2 } from '@lucide/angular';
import { afterEach, describe, expect, it } from 'vitest';
import { FeedbackOutletComponent } from './feedback-outlet.component';
import { PanelComponent } from './panel.component';
import { PromptService } from './prompt.service';
import { PortalShellComponent } from '../shared/portal-shell/portal-shell.component';
import { SvgDonutComponent } from '../shared/charts/svg-donut.component';
import { EchartComponent } from '../shared/charts/echart.component';

// Step 4a: the staff portals on the design-system primitives — the new
// PromptService / ui-prompt-dialog, ui-panel, the portal shell's heading and
// helm badges/tabs, and the donut's HTML legend.

// jsdom gaps used by brain overlays / sonner / echarts.
globalThis.ResizeObserver ??= class {
  observe(): void {}
  unobserve(): void {}
  disconnect(): void {}
} as unknown as typeof ResizeObserver;
window.matchMedia ??= ((q: string) => ({
  matches: false, media: q, onchange: null,
  addListener() {}, removeListener() {}, addEventListener() {}, removeEventListener() {}, dispatchEvent: () => false,
})) as unknown as typeof window.matchMedia;

const settle = async (f: { detectChanges(): void; whenStable(): Promise<unknown> }) => {
  f.detectChanges();
  await f.whenStable();
  await new Promise((r) => setTimeout(r, 0));
  f.detectChanges();
};

afterEach(() => {
  TestBed.resetTestingModule();
  document.querySelectorAll('.cdk-overlay-container').forEach((n) => n.remove());
});

@Component({
  imports: [FeedbackOutletComponent],
  changeDetection: ChangeDetectionStrategy.OnPush,
  template: `<ui-feedback-outlet />`,
})
class OutletHost {}

const field = () => document.querySelector<HTMLInputElement>('.ui-pr input');
const submit = () => document.querySelector<HTMLButtonElement>('.ui-pr button[type="submit"]');
const cancel = () => document.querySelector<HTMLButtonElement>('.ui-pr button[type="button"]');

describe('PromptService (ui-prompt-dialog via ui-feedback-outlet)', () => {
  it('renders a labelled field, keeps Save disabled while empty, and resolves the trimmed answer', async () => {
    const f = TestBed.createComponent(OutletHost);
    const svc = TestBed.inject(PromptService);
    await settle(f);

    const answer = svc.ask({ title: 'Save current view', label: 'Name this view', initial: '' });
    await settle(f);
    const input = field()!;
    expect(input).toBeTruthy();
    const label = document.querySelector<HTMLLabelElement>(`label[for="${input.id}"]`);
    expect(label?.textContent?.trim()).toBe('Name this view');
    expect(submit()!.disabled).toBe(true);

    input.value = '  Breached in Chennai  ';
    input.dispatchEvent(new Event('input'));
    await settle(f);
    expect(submit()!.disabled).toBe(false);
    submit()!.click();
    await settle(f);
    await expect(answer).resolves.toBe('Breached in Chennai');
    expect(field()).toBeNull();
  });

  it('resolves null on cancel', async () => {
    const f = TestBed.createComponent(OutletHost);
    const svc = TestBed.inject(PromptService);
    await settle(f);
    const answer = svc.ask({ title: 'Save current view', label: 'Name this view', initial: 'Mine' });
    await settle(f);
    expect(field()!.value).toBe('Mine');
    cancel()!.click();
    await settle(f);
    await expect(answer).resolves.toBeNull();
  });
});

@Component({
  imports: [PanelComponent],
  changeDetection: ChangeDetectionStrategy.OnPush,
  template: `
    <ui-panel id="card" title="By category" [count]="3" description="Open issues"><button actions>All</button><p>body</p></ui-panel>
    <ui-panel id="plain" plain title="Registry" [level]="2"><p>table</p></ui-panel>
  `,
})
class PanelHost {}

describe('ui-panel', () => {
  it('labels the section by its heading, shows the count, and supports level + plain', () => {
    const f = TestBed.createComponent(PanelHost);
    f.detectChanges();
    const el = f.nativeElement as HTMLElement;
    const card = el.querySelector('#card section')!;
    const h3 = card.querySelector('h3')!;
    expect(h3.textContent).toContain('By category');
    expect(h3.textContent).toContain('(3)');
    expect(card.getAttribute('aria-labelledby')).toBe(h3.id);
    expect(card.querySelector('.ui-pn-actions button')?.textContent).toBe('All');
    expect(el.querySelector('#plain h2')?.textContent).toContain('Registry');
    expect(el.querySelector('#plain')?.classList.contains('ui-pn--plain')).toBe(true);
  });
});

@Component({
  imports: [PortalShellComponent],
  changeDetection: ChangeDetectionStrategy.OnPush,
  template: `
    <app-portal-shell id="staff" [brand]="brand" [chips]="chips" [navItems]="nav" />
  `,
})
class ShellHost {
  brand = { title: 'Department Portal', subtitle: 'Tamil Nadu', icon: LucideBuilding2 };
  chips = [{ label: 'Highways', tone: 'brand' as const }, { label: 'Acting as admin', tone: 'civic' as const }];
  nav = [{ label: 'Home', link: '/x', icon: LucideBuilding2 }, { label: 'Hidden', link: '/y', icon: LucideBuilding2, visible: false }];
}

describe('app-portal-shell', () => {
  it('owns the one <h1>, renders scope chips as helm badges and the nav as helm link-tabs', () => {
    TestBed.configureTestingModule({ providers: [provideRouter([]), provideHttpClient(), provideHttpClientTesting()] });
    const f = TestBed.createComponent(ShellHost);
    f.detectChanges();
    const el = f.nativeElement as HTMLElement;
    expect(el.querySelectorAll('h1').length).toBe(1);
    expect(el.querySelector('h1')?.textContent).toContain('Department Portal');
    const badges = [...el.querySelectorAll('.ps__meta [data-slot="badge"], .ps__meta .ps__chip')];
    expect(badges.map((b) => b.getAttribute('data-variant'))).toEqual(['brand', 'civic']);
    const nav = el.querySelector('nav[data-slot="tabs-nav"]')!;
    expect(nav).toBeTruthy();
    expect(nav.querySelectorAll('a[data-slot="tabs-trigger"]').length).toBe(1);
  });
});

@Component({
  imports: [SvgDonutComponent],
  changeDetection: ChangeDetectionStrategy.OnPush,
  template: `<app-svg-donut [segments]="segs" />`,
})
class DonutHost {
  segs = [
    { label: 'Resolved', value: 3, colorVar: '--status-resolved-fg' },
    { label: 'Open', value: 1, colorVar: '--status-pending-fg' },
    { label: 'Rejected', value: 0, colorVar: '--text-muted' },
  ];
}

describe('app-svg-donut legend', () => {
  it('renders an HTML legend (not the canvas one) with values and shares for non-zero segments', () => {
    // The ring itself is ECharts (canvas) — stub it out; jsdom has no 2D context.
    TestBed.overrideComponent(SvgDonutComponent, { remove: { imports: [EchartComponent] }, add: { schemas: [NO_ERRORS_SCHEMA] } });
    const f = TestBed.createComponent(DonutHost);
    f.detectChanges();
    const items = [...(f.nativeElement as HTMLElement).querySelectorAll('.dn-legend li')];
    expect(items.length).toBe(2);
    expect(items[0].textContent).toContain('Resolved');
    expect(items[0].textContent).toContain('75%');
  });
});
