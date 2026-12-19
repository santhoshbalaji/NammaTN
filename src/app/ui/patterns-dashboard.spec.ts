import { ChangeDetectionStrategy, Component, signal } from '@angular/core';
import { TestBed } from '@angular/core/testing';
import { Router, provideRouter } from '@angular/router';
import { beforeEach, describe, expect, it } from 'vitest';
import { I18nService } from '../core/i18n/i18n.service';
import { TA } from '../core/i18n/translations';
import { SvgDonutComponent, type DonutSegment } from '../shared/charts/svg-donut.component';
import { ChartLegendComponent, type ChartLegendItem } from './chart-legend.component';
import { DashboardPageComponent } from './dashboard/dashboard-page.component';
import { DASHBOARD_TA } from './dashboard/dashboard.i18n';
import { SourceNoteComponent, formatAsOf, type SourceLink } from './dashboard/source-note.component';
import { TabNavComponent, type UiTab } from './dashboard/tab-nav.component';
import { PageHeaderComponent } from './page-header.component';
import { PanelComponent } from './panel.component';
import { StatTileComponent } from './stat-tile.component';

// Consistent dashboard pages: the layout + header-action order, the source
// note, link tabs, the "unavailable" KPI state, the panel foot and the one
// chart legend (also inside the shared donut).

@Component({
  imports: [DashboardPageComponent, PageHeaderComponent, SourceNoteComponent, TabNavComponent, StatTileComponent, PanelComponent, ChartLegendComponent],
  changeDetection: ChangeDetectionStrategy.Eager,
  template: `
    <ui-dashboard-page id="page">
      <ui-page-header class="db-head" title="Budget" description="Lead">
        <ui-source-note meta id="note" [asOf]="asOf()" [sources]="sources" coverage="Covers 32 of 38 districts." />
        <a actions class="db-primary" id="primary" href="/report">Report</a>
        <label actions class="db-context" id="ctx">FY <select></select></label>
        <a actions class="db-link" id="link" href="/map">Map</a>
      </ui-page-header>
      <ui-tab-nav class="db-tabs" id="tabs" [tabs]="tabs" [active]="active()" />
      <div class="db-kpis">
        <ui-stat-tile id="na" wrap unavailable tone="brand" value="Not reported" label="Income" />
        <ui-stat-tile id="dash" wrap tone="pending" value="—" label="Shortfall" />
        <ui-stat-tile id="ok" wrap tone="pending" [value]="14" label="Open" />
      </div>
      <ui-panel id="panel" [level]="2" title="Panel">
        <p>Body</p>
        <ui-source-note foot compact id="foot" [sources]="[{ label: 'Plain source' }]" />
      </ui-panel>
      <ui-panel id="bare" [level]="2" title="No foot"><p>Body</p></ui-panel>
      <ui-chart-legend id="legend" [items]="legend" />
      <ui-chart-legend id="key" layout="inline" [items]="key" />
    </ui-dashboard-page>
  `,
})
class Host {
  readonly asOf = signal<string | null>('2026-11-12');
  readonly active = signal('overview');
  readonly sources: SourceLink[] = [
    { label: 'Citizen Budget', href: 'https://financedept.tn.gov.in/x.pdf' },
    { label: 'Delivery map', link: '/announcements/map', queryParams: { layer: 'budget' } },
  ];
  readonly tabs: UiTab[] = [
    { key: 'overview', label: 'Overview', queryParams: { view: null } },
    { key: 'records', label: 'Records', queryParams: { view: 'records' }, count: 128 },
  ];
  readonly legend: ChartLegendItem[] = [
    { label: 'Own tax', colorVar: '--brand', value: '₹2.27 L cr', share: 43 },
    { label: 'Grants', colorVar: '--status-resolved-fg', value: '₹32,921 cr', share: 6, note: 'Central transfers' },
  ];
  readonly key: ChartLegendItem[] = [{ label: 'Published estimate', colorVar: '--brand' }];
}

const settle = async (f: { detectChanges(): void; whenStable(): Promise<unknown> }) => {
  f.detectChanges();
  await f.whenStable();
  f.detectChanges();
};

beforeEach(() => TestBed.configureTestingModule({ providers: [provideRouter([])] }));

describe('ui-dashboard-page', () => {
  it('orders header actions context → secondary → primary, whatever the source order', async () => {
    const f = TestBed.createComponent(Host);
    await settle(f);
    const el = f.nativeElement as HTMLElement;
    const order = (id: string) => getComputedStyle(el.querySelector('#' + id)!).order;
    expect([order('ctx'), order('link'), order('primary')]).toEqual(['1', '2', '3']);
    // The tab bar's hairline replaces the header's when tabs follow.
    expect(getComputedStyle(el.querySelector('.db-head')!).borderBottomWidth).toBe('0px');
    expect(el.querySelector('#page')!.classList).toContain('ui-dashboard-page');
  });
});

describe('ui-source-note', () => {
  it('shows the as-of date, the sources (external → new tab, internal → router link) and the coverage caveat', async () => {
    const f = TestBed.createComponent(Host);
    await settle(f);
    const note = (f.nativeElement as HTMLElement).querySelector('#note')!;
    expect(note.getAttribute('role')).toBe('note');
    expect(note.textContent).toContain('As of');
    expect(note.querySelector('strong')!.textContent).toBe('12 Nov 2026');
    const links = note.querySelectorAll('a');
    expect(links[0].getAttribute('href')).toBe('https://financedept.tn.gov.in/x.pdf');
    expect(links[0].getAttribute('target')).toBe('_blank');
    expect(links[0].getAttribute('rel')).toBe('noopener');
    expect(links[1].getAttribute('href')).toBe('/announcements/map?layer=budget');
    expect(note.textContent).toContain('Sources:');
    expect(note.querySelector('.ui-sn-caveat')!.textContent).toBe('Covers 32 of 38 districts.');
    expect(note.querySelector('.ui-sn-icon')).not.toBeNull();
  });

  it('passes a ready label through, hides the line when empty, and the compact foot has no icon', async () => {
    const f = TestBed.createComponent(Host);
    f.componentInstance.asOf.set('RBE 2026-27');
    await settle(f);
    const el = f.nativeElement as HTMLElement;
    expect(el.querySelector('#note strong')!.textContent).toBe('RBE 2026-27');
    const foot = el.querySelector('#foot')!;
    expect(foot.querySelector('.ui-sn-icon')).toBeNull();
    expect(foot.textContent).toContain('Source:');
    expect(foot.querySelector('a')).toBeNull(); // a source with no URL is plain text
    expect(formatAsOf('2026-03-31', 'en-IN')).toBe('31 Mar 2026');
    expect(formatAsOf(null)).toBe('');
    expect(formatAsOf('not a date')).toBe('not a date');
  });
});

describe('ui-tab-nav', () => {
  it('renders link tabs with aria-current on the active key, counts only where given, no icons', async () => {
    const f = TestBed.createComponent(Host);
    await settle(f);
    const el = f.nativeElement as HTMLElement;
    const tabs = el.querySelectorAll<HTMLAnchorElement>('#tabs a[hlmTabsLink]');
    expect(tabs.length).toBe(2);
    expect(tabs[0].getAttribute('aria-current')).toBe('page');
    expect(tabs[0].hasAttribute('data-active')).toBe(true);
    expect(tabs[1].getAttribute('aria-current')).toBeNull();
    expect(tabs[1].getAttribute('href')).toBe('/?view=records');
    expect(tabs[0].querySelector('.ui-tn-count')).toBeNull();
    expect(tabs[1].querySelector('.ui-tn-count')!.textContent).toBe('128');
    expect(el.querySelector('#tabs svg')).toBeNull();
    f.componentInstance.active.set('records');
    await settle(f);
    expect(tabs[1].getAttribute('aria-current')).toBe('page');
    expect(tabs[0].getAttribute('aria-current')).toBeNull();
  });
});

@Component({
  imports: [TabNavComponent],
  changeDetection: ChangeDetectionStrategy.Eager,
  template: `<ui-tab-nav [tabs]="tabs" />`,
})
class RouteTabsHost {
  readonly tabs: UiTab[] = [
    { key: 'home', label: 'Home', link: '/' },
    { key: 'other', label: 'Other', link: '/other' },
  ];
}

describe('ui-tab-nav route tabs', () => {
  it('lets the router mark the current route (aria-current via routerLinkActive)', async () => {
    await TestBed.inject(Router).navigateByUrl('/');
    const f = TestBed.createComponent(RouteTabsHost);
    await settle(f);
    const tabs = (f.nativeElement as HTMLElement).querySelectorAll('a[hlmTabsLink]');
    expect(tabs[0].getAttribute('aria-current')).toBe('page');
    expect(tabs[0].hasAttribute('data-active')).toBe(true);
    expect(tabs[1].getAttribute('aria-current')).toBeNull();
  });
});

describe('ui-stat-tile unavailable', () => {
  it('mutes "Not reported" / "—" values and drops their tone; real numbers keep a status tone', async () => {
    const f = TestBed.createComponent(Host);
    await settle(f);
    const el = f.nativeElement as HTMLElement;
    const num = (id: string) => el.querySelector(`#${id} .ui-st-num`)!;
    expect(num('na').hasAttribute('data-unavailable')).toBe(true);
    expect(num('na').getAttribute('data-tone')).toBeNull();
    expect(num('dash').hasAttribute('data-unavailable')).toBe(true);
    expect(num('dash').getAttribute('data-tone')).toBeNull();
    expect(num('ok').hasAttribute('data-unavailable')).toBe(false);
    expect(num('ok').getAttribute('data-tone')).toBe('pending');
  });
});

describe('ui-panel foot', () => {
  it('projects the [foot] source note under a hairline and hides an empty foot', async () => {
    const f = TestBed.createComponent(Host);
    await settle(f);
    const el = f.nativeElement as HTMLElement;
    expect(el.querySelector('#panel h2')!.textContent).toContain('Panel');
    expect(el.querySelector('#panel .ui-pn-foot #foot')).not.toBeNull();
    expect(getComputedStyle(el.querySelector('#bare .ui-pn-foot')!).display).toBe('none');
  });
});

describe('ui-chart-legend', () => {
  it('lists swatch · label · value · share (and an optional note); the inline key has no values', async () => {
    const f = TestBed.createComponent(Host);
    await settle(f);
    const el = f.nativeElement as HTMLElement;
    const rows = el.querySelectorAll('#legend .ui-lg-row');
    expect(rows.length).toBe(2);
    expect(rows[0].querySelector('.ui-lg-l')!.textContent).toBe('Own tax');
    expect(rows[0].querySelector('.ui-lg-v')!.textContent!.replace(/\s+/g, ' ').trim()).toBe('₹2.27 L cr · 43%');
    expect((rows[0].querySelector('.ui-lg-sw') as HTMLElement).style.background).toBe('var(--brand)');
    expect(rows[1].querySelector('.ui-lg-note')!.textContent).toBe('Central transfers');
    expect(el.querySelector('#key')!.getAttribute('data-layout')).toBe('inline');
    expect(el.querySelector('#key .ui-lg-v')).toBeNull();
  });
});

describe('app-svg-donut uses the shared legend', () => {
  // Not rendered: ECharts needs a real canvas (jsdom has none) — the legend
  // rows are the component's `legend()` model, rendered by ui-chart-legend.
  it('feeds ui-chart-legend formatted values and shares, skipping empty slices', () => {
    const f = TestBed.createComponent(SvgDonutComponent);
    const segments: DonutSegment[] = [
      { label: 'Own tax', value: 300, colorVar: '--brand' },
      { label: 'Grants', value: 100, colorVar: '--status-resolved-fg' },
      { label: 'Empty', value: 0, colorVar: '--text-muted' },
    ];
    f.componentRef.setInput('segments', segments);
    f.componentRef.setInput('format', (v: number) => `₹${v} cr`);
    expect(f.componentInstance.legend()).toEqual([
      { label: 'Own tax', colorVar: '--brand', value: '₹300 cr', share: 75 },
      { label: 'Grants', colorVar: '--status-resolved-fg', value: '₹100 cr', share: 25 },
    ]);
    expect(f.componentInstance.ariaLabel()).toContain('Own tax ₹300 cr (75%)');
    f.destroy();
  });
});

describe('dashboard Tamil dictionary', () => {
  it('is lazy (not in the main TA), has no overlap with TA, and every entry is Tamil', () => {
    for (const [k, v] of Object.entries(DASHBOARD_TA)) {
      expect(k in TA, k).toBe(false);
      expect(/[஀-௿]/.test(v), k).toBe(true);
    }
  });

  it('translates the source note in Tamil once a dashboard page registers the dictionary', async () => {
    const i18n = TestBed.inject(I18nService);
    i18n.extend(DASHBOARD_TA);
    await i18n.loadTamil(); // the main Tamil dictionary is a lazy chunk
    if (i18n.lang() === 'en') i18n.toggle();
    const f = TestBed.createComponent(Host);
    await settle(f);
    const note = (f.nativeElement as HTMLElement).querySelector('#note')!;
    expect(note.textContent).toContain(TA['As of']);
    expect(note.textContent).toContain(TA['Sources']);
    i18n.toggle();
  });
});
