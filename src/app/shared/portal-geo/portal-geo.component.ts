import { DecimalPipe } from '@angular/common';
import { ChangeDetectionStrategy, Component, OnInit, Signal, computed, inject, input, signal } from '@angular/core';
import { Router } from '@angular/router';
import { Observable } from 'rxjs';
import { HlmBadge } from '@spartan-ng/helm/badge';
import { HlmToggle } from '@spartan-ng/helm/toggle';
import { AsyncComponent } from '../../ui/async.component';
import { DataTableCellDirective, DataTableComponent, type DataTableColumn } from '../../ui/data-table.component';
import { FilterChipsComponent, type FilterChipOption } from '../../ui/filter-chips.component';
import { MapPageComponent } from '../../ui/map-page.component';
import { RankPanelComponent, type RankRow } from '../../ui/rank-panel.component';
import { StatTileComponent } from '../../ui/stat-tile.component';
import { displayCase } from '../../ui/display-text';
import { injectStaffI18n } from '../../ui/staff/staff.i18n';
import { PageHeaderComponent } from '../../ui/page-header.component';
import { PanelComponent } from '../../ui/panel.component';
import { IssuesMapComponent } from '../../pages/issues/issues-map.component';
import { DistrictChoroplethComponent } from './district-choropleth.component';
import { IssuePoint } from '../../core/issues/issue.models';
import { GeoUnit, HotspotCell, MapLineLayer, MapOverlay } from './portal-geo.models';

type DistrictMetricKey = 'open' | 'total' | 'resolutionRate' | 'breached';

const METRIC_OPTIONS: { key: DistrictMetricKey; label: string }[] = [
  { key: 'open', label: 'Open' },
  { key: 'total', label: 'Total' },
  { key: 'resolutionRate', label: 'Resolution %' },
  { key: 'breached', label: 'Breached' }
];

/**
 * Reusable GIS view for the department/health/police portal "Map" tab —
 * mounted by each portal against its own scoped points/hotspots/geo endpoints
 * (config-by-input, same shape as `<app-portal-insights>`).
 *
 * Layout: (1) the shared issues map with optional hotspot + facility-overlay
 * toggle chips, (2) a district choropleth with a switchable metric, (3) a
 * ranked "top hotspots" table.
 */
@Component({
  selector: 'app-portal-geo',
  standalone: true,
  changeDetection: ChangeDetectionStrategy.OnPush,
  imports: [
    DecimalPipe, IssuesMapComponent, DistrictChoroplethComponent, HlmBadge, HlmToggle, AsyncComponent, DataTableComponent,
    DataTableCellDirective, FilterChipsComponent, MapPageComponent, PageHeaderComponent, PanelComponent, RankPanelComponent, StatTileComponent,
  ],
  template: `
    <!-- The /issues map layout (ui-map-page, contained in the portal column):
         list column = header · KPI strip · layer chips · district choropleth ·
         top hotspots; rail = the issue map + "Districts by open issues". -->
    <ui-map-page contained [listLabel]="i18n.t(heading())" [mapLabel]="i18n.t('Issue map')">
      <ui-page-header class="mp-head" [level]="2" [title]="i18n.t(heading())"
        [description]="i18n.t('Where issues in your scope are, where they cluster, and how each district is doing.')" />

      <ui-async [state]="error() ? 'error' : 'ready'" [errorText]="error()" (retry)="load()">
        <div class="mp-kpis" role="list" [attr.aria-label]="i18n.t('Issues in your scope')">
          <ui-stat-tile role="listitem" [value]="totals().total" [label]="i18n.t('Total')" [loading]="loading()" />
          <ui-stat-tile role="listitem" [value]="totals().open" [label]="i18n.t('Open')" tone="pending" [loading]="loading()" />
          <ui-stat-tile role="listitem" [value]="totals().breached" [label]="i18n.t('Breached')" tone="critical" [loading]="loading()" />
          <ui-stat-tile role="listitem" [value]="points().length" [label]="i18n.t('On the map')" [loading]="loading()" />
        </div>

        @if ((hotspotsData()?.length ?? 0) > 0 || (activeOverlays()?.length ?? 0) > 0) {
          <div class="mp-chips pg-chips" role="group" [attr.aria-label]="i18n.t('Map layers')">
            @if (hotspotsData()?.length) {
              <button hlmToggle variant="outline" size="sm" type="button" class="pg-toggle"
                [state]="showHotspots() ? 'on' : 'off'" (stateChange)="showHotspots.set($event === 'on')">{{ i18n.t('Hotspots') }}</button>
            }
            @for (ov of activeOverlays(); track ov.key) {
              <span hlmBadge variant="outline">{{ ov.label }} ({{ ov.points.length }})</span>
            }
          </div>
        }

        <div class="pg-stack">
          <ui-panel [title]="i18n.t('District map')" [description]="i18n.t('Choose a district to open its queue.')">
            <ui-filter-chips [options]="metricChips()" [value]="districtMetric()" controlled
              (picked)="districtMetric.set($any($event))" [ariaLabel]="i18n.t('District map metric')" />
            <div class="pg-choro-wrap">
              <app-district-choropleth
                [metrics]="districtMetrics()"
                [metricLabel]="i18n.t(districtMetricLabel())"
                (selectDistrict)="onSelectDistrict($event)"
              />
            </div>
          </ui-panel>

          <ui-panel [title]="i18n.t('Top hotspots')">
            <ui-async [state]="topHotspots().length ? 'ready' : loading() ? 'loading' : 'empty'" [emptyText]="i18n.t('No hotspot data yet.')">
              <ui-data-table [columns]="hotspotColumns()" [rows]="rankedHotspots()" [paginate]="false" [caption]="i18n.t('Top hotspots')">
                <ng-template uiCell="rank" let-h><span class="pg-rank">{{ h.rank }}</span></ng-template>
                <ng-template uiCell="category" let-h><span class="pg-strong">{{ h.cell.topCategory || i18n.t('Mixed') }}</span></ng-template>
                <ng-template uiCell="total" let-h><strong class="pg-strong">{{ h.cell.total }}</strong></ng-template>
                <ng-template uiCell="breached" let-h><span class="pg-crit">{{ h.cell.breached }}</span></ng-template>
                <ng-template uiCell="age" let-h>{{ h.cell.avgOpenAgeDays | number: '1.0-1' }}d</ng-template>
              </ui-data-table>
            </ui-async>
          </ui-panel>
        </div>
      </ui-async>

      <ng-container mpMap>
        <app-issues-map
          [points]="points()"
          [hotspots]="showHotspots() ? hotspotsData() : null"
          [overlays]="activeOverlays()"
          [lineLayers]="lineLayers()"
          [fluid]="true"
        />
      </ng-container>
      <ui-rank-panel mpRail [title]="i18n.t('Districts by open issues')" [subtitle]="i18n.t('Choose one to open its queue')"
        [rows]="districtRank()" [loading]="loading()" [emptyText]="i18n.t('No district data yet.')"
        (picked)="openDistrict($event)" />
    </ui-map-page>
  `,
  styles: [
    `
      .pg-stack { display: flex; flex-direction: column; gap: var(--ds-space-md); margin-top: var(--ds-space-xs); }
      .pg-chips { display: flex; flex-wrap: wrap; align-items: center; gap: var(--ds-space-2xs); }
      .pg-toggle[data-state='on'] { background: var(--control-selected); border-color: var(--brand); color: var(--text-brand); }
      .pg-choro-wrap { height: 26rem; min-height: 20rem; }
      .pg-rank { color: var(--text-muted); font-weight: 700; }
      .pg-strong { color: var(--text-primary); font-weight: 600; }
      .pg-crit { color: var(--status-critical-fg); }
    `
  ]
})
export class PortalGeoComponent implements OnInit {
  private readonly router = inject(Router);
  readonly i18n = injectStaffI18n();

  readonly pointsFetch = input.required<(f: { status?: string; category?: string; districtId?: number }) => Observable<IssuePoint[]>>();
  readonly hotspotsFetch = input.required<() => Observable<{ cells: HotspotCell[] }>>();
  readonly geoFetch = input.required<() => Observable<{ units: GeoUnit[] }>>();
  /** Already-loaded overlays (or null for "no facility overlays on this portal"). */
  readonly overlaysFetch = input<MapOverlay[] | null>(null);
  /** Already-loaded polyline layers (river lines, …) — optional, default none. */
  readonly lineLayers = input<MapLineLayer[] | null>(null);
  /** Where a district-map click should navigate to (issue queue, filtered later if needed). */
  readonly queueLink = input('/department-portal/issues');
  /** View heading (English key — translated here). */
  readonly heading = input('Map');

  readonly loading = signal(true);
  readonly error = signal('');

  readonly points = signal<IssuePoint[]>([]);
  readonly hotspotsData = signal<HotspotCell[] | null>(null);
  readonly geoUnits = signal<GeoUnit[]>([]);
  readonly showHotspots = signal(false);

  readonly metricOptions = METRIC_OPTIONS;
  readonly districtMetric = signal<DistrictMetricKey>('open');
  readonly districtMetricLabel = computed(() => METRIC_OPTIONS.find((m) => m.key === this.districtMetric())?.label ?? '');

  /** overlaysFetch() is already-loaded data (not a fetch fn) per the task contract —
   *  pass straight through, defaulting to null so the map stays a no-op without it. */
  readonly activeOverlays: Signal<MapOverlay[] | null> = computed(() => this.overlaysFetch());

  readonly districtMetrics = computed<{ lgdCode: string; value: number }[]>(() =>
    this.geoUnits().map((u) => ({ lgdCode: u.lgdCode, value: this.metricValue(u) }))
  );

  readonly totals = computed(() =>
    this.geoUnits().reduce((t, u) => ({ total: t.total + u.total, open: t.open + u.open, breached: t.breached + u.breached }), { total: 0, open: 0, breached: 0 })
  );
  /** The rail companion: districts ranked by open issues (the /issues Hotspots card). */
  readonly districtRank = computed<RankRow[]>(() =>
    this.geoUnits().filter((u) => u.open > 0).sort((a, b) => b.open - a.open)
      .map((u) => ({ key: String(u.id), label: displayCase(u.name), value: u.open }))
  );

  readonly topHotspots = computed<HotspotCell[]>(() =>
    [...(this.hotspotsData() ?? [])].sort((a, b) => b.total - a.total).slice(0, 10)
  );
  readonly rankedHotspots = computed(() => this.topHotspots().map((cell, i) => ({ rank: i + 1, cell })));
  readonly metricChips = computed<FilterChipOption[]>(() => METRIC_OPTIONS.map((m) => ({ value: m.key, label: this.i18n.t(m.label) })));
  readonly hotspotColumns = computed<DataTableColumn<{ rank: number; cell: HotspotCell }>[]>(() => [
    { key: 'rank', header: '#' },
    { key: 'category', header: this.i18n.t('Top category') },
    { key: 'open', header: this.i18n.t('Open'), align: 'end', value: (h) => h.cell.open },
    { key: 'total', header: this.i18n.t('Total'), align: 'end' },
    { key: 'breached', header: this.i18n.t('Breached'), align: 'end' },
    { key: 'age', header: this.i18n.t('Avg age'), align: 'end' },
  ]);

  /** Count of the 3 independent fetches (points/hotspots/geo) that have settled
   *  (success or error) — used only to know when to stop showing "Loading…". */
  private settledCount = 0;

  ngOnInit(): void {
    this.load();
  }

  load(): void {
    this.error.set('');
    this.loading.set(true);
    this.settledCount = 0;
    this.pointsFetch()({}).subscribe({
      next: (pts) => { this.points.set(pts); this.settle(); },
      error: () => { this.error.set(this.i18n.t('Could not load map data. Please try again.')); this.settle(); }
    });
    this.hotspotsFetch()().subscribe({
      next: (r) => { this.hotspotsData.set(r.cells ?? []); this.settle(); },
      error: () => { this.error.set(this.i18n.t('Could not load map data. Please try again.')); this.settle(); }
    });
    this.geoFetch()().subscribe({
      next: (r) => { this.geoUnits.set(r.units ?? []); this.settle(); },
      error: () => { this.error.set(this.i18n.t('Could not load map data. Please try again.')); this.settle(); }
    });
  }

  /** Flip loading() off once all three independent fetches have settled. */
  private settle(): void {
    this.settledCount += 1;
    if (this.settledCount >= 3) this.loading.set(false);
  }

  /** Choropleth click → that district's queue (the queue reads `?districtId=`;
   *  it used to get `?districtName=`, which nothing read). */
  onSelectDistrict(d: { lgdCode: string; name: string }): void {
    const unit = this.geoUnits().find((u) => u.lgdCode === d.lgdCode);
    void this.router.navigate([this.queueLink()], { queryParams: unit ? { districtId: unit.id } : {} });
  }

  openDistrict(key: string): void {
    void this.router.navigate([this.queueLink()], { queryParams: { districtId: key } });
  }

  private metricValue(u: GeoUnit): number {
    switch (this.districtMetric()) {
      case 'total': return u.total;
      case 'resolutionRate': return u.resolutionRate;
      case 'breached': return u.breached;
      default: return u.open;
    }
  }
}
