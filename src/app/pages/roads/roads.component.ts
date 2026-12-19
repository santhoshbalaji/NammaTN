import { Component, OnInit, computed, inject, signal, ChangeDetectionStrategy } from '@angular/core';
import { RouterLink } from '@angular/router';
import { LucideTriangleAlert } from '@lucide/angular';
import { HlmBadge } from '@spartan-ng/helm/badge';
import { HlmButton } from '@spartan-ng/helm/button';
import { AsyncComponent, type AsyncState } from '../../ui/async.component';
import { DataTableCellDirective, DataTableComponent, type DataTableColumn, type DataTableSort } from '../../ui/data-table.component';
import { FilterChipsComponent, type FilterChipOption } from '../../ui/filter-chips.component';
import { urlListState } from '../../ui/list-query';
import { NoticeComponent } from '../../ui/notice.component';
import { PageHeaderComponent } from '../../ui/page-header.component';
import { ChartLegendComponent, type ChartLegendItem } from '../../ui/chart-legend.component';
import { DashboardPageComponent } from '../../ui/dashboard/dashboard-page.component';
import { injectDashboardI18n } from '../../ui/dashboard/dashboard.i18n';
import { SourceNoteComponent } from '../../ui/dashboard/source-note.component';
import { PanelComponent } from '../../ui/panel.component';
import { StatTileComponent } from '../../ui/stat-tile.component';
import { AuthService } from '../../core/auth/auth.service';
import { WaterAssetService } from '../../core/water-assets/water-asset.service';
import { DepartmentScorecard, RoadAssetPoint, ScorecardDistrictRow, ScorecardRoadClassRow } from '../../core/water-assets/water-asset.models';

/** Segmented filter over the by-road-class panel — display-only (the scorecard
 *  endpoint is not class-filterable), matching the roads-potholes roadClass
 *  attribute values the backend buckets by. */
const ROAD_CLASSES: { key: string; label: string }[] = [
  { key: 'all', label: 'All' },
  { key: 'National highway', label: 'National highway' },
  { key: 'State highway', label: 'State highway' },
  { key: 'District road', label: 'District road' },
  { key: 'City / town street', label: 'City / town street' },
  { key: 'Village / panchayat road', label: 'Village / panchayat road' },
];

@Component({
  selector: 'app-roads',
  imports: [
    RouterLink, DashboardPageComponent, PageHeaderComponent, NoticeComponent, AsyncComponent, ChartLegendComponent, FilterChipsComponent,
    DataTableComponent, DataTableCellDirective, PanelComponent, SourceNoteComponent, StatTileComponent, HlmButton, HlmBadge, LucideTriangleAlert,
  ],
  template: `
    <ui-dashboard-page>
      <ui-page-header class="db-head"
        [title]="i18n.t('Roads & highways')"
        [subtitle]="i18n.lang() === 'ta' ? '' : 'சாலைகள் & நெடுஞ்சாலைகள்'"
        [description]="i18n.t('district scorecard for the Highways department')">
        <ui-source-note meta [sources]="[{ label: i18n.t('Citizen reports on NammaTN'), link: '/issues', queryParams: { category: 'roads-potholes' } }]"
          [coverage]="i18n.t('Road and pothole reports associated with the Highways department for public reference, by district.')" />
        <a actions hlmBtn size="sm" class="db-primary" routerLink="/report" [queryParams]="{ category: 'roads-potholes' }">
          <svg lucideTriangleAlert class="h-4 w-4" aria-hidden="true"></svg> {{ i18n.t('Report a road issue') }}
        </a>
      </ui-page-header>

      <ui-async [state]="state()" skeleton="cards" [skeletonRows]="3" [errorText]="error()" (retry)="load()">
        @if (scorecard(); as sc) {
          <div class="db-body">
            <!-- KPI strip (from the same scorecard) -->
            <div class="db-kpis" role="list" [attr.aria-label]="i18n.t('Roads & highways')">
              <ui-stat-tile role="listitem" wrap [value]="totals().reports" [label]="i18n.t('Road reports')" />
              <ui-stat-tile role="listitem" wrap tone="pending" [value]="totals().open" [label]="i18n.t('Open')" />
              <ui-stat-tile role="listitem" wrap [value]="totals().districts" [label]="i18n.t('Districts with reports')" />
              <ui-stat-tile role="listitem" wrap [value]="divisions().length || '—'" [label]="i18n.t('Highways divisions')" />
            </div>

            <!-- Open issues by road class -->
            <ui-panel [level]="2" [title]="i18n.t('Open issues by road class')">
              <ui-filter-chips controlled [options]="classChips()" [value]="classFilter()"
                [ariaLabel]="i18n.t('Filter by road class')" (picked)="setClass($event)" />
              @if (filteredClasses().length === 0) {
                <p class="rd-muted">{{ i18n.t('No road issues in this class yet.') }}</p>
              } @else {
                <div class="rd-bars">
                  @for (row of filteredClasses(); track row.class) {
                    <div class="rd-bar-row">
                      <span class="rd-bar-label">{{ i18n.t(row.class) }}</span>
                      <span class="rd-bar-track" aria-hidden="true"><span class="rd-bar-fill" [style.width.%]="barWidth(row)"></span></span>
                      <span class="rd-bar-num">{{ row.open }} <em>/ {{ row.total }}</em></span>
                    </div>
                  }
                </div>
                <ui-chart-legend layout="inline" [items]="classLegend()" />
              }
            </ui-panel>

            <!-- District scorecard -->
            <ui-panel [level]="2" [title]="i18n.t('District scorecard')" [count]="sc.districts.length">
              <ui-data-table [columns]="districtColumns()" [rows]="sc.districts" [rowKey]="districtKey" [pageSizes]="[10, 25, 50]"
                [sort]="sort()" (sortChange)="sort.set($event)" [caption]="i18n.t('District scorecard')"
                [emptyText]="i18n.t('No road reports on record yet.')">
                <ng-template uiCell="districtName" let-row>
                  {{ row.districtName }}
                  @if (row.districtId === myDistrictId) { <span hlmBadge variant="brand" class="rd-mine">{{ i18n.t('Your district') }}</span> }
                </ng-template>
                <ng-template uiCell="resolutionRate" let-row>
                  <span class="rd-rate" [attr.data-band]="rateBand(row.resolutionRate)">{{ row.resolutionRate }}%</span>
                </ng-template>
              </ui-data-table>
            </ui-panel>

            <!-- Highways divisions + minor ports -->
            <ui-panel [level]="2" [title]="i18n.t('Highways divisions & minor ports')">
              @if (divisions().length) {
                <h3 class="rd-h3">{{ i18n.t('Highways divisions') }}</h3>
                <ul class="rd-assets">
                  @for (a of divisions(); track a.id) {
                    <li hlmBadge variant="outline" class="rd-asset">
                      <span class="rd-asset-name">{{ i18n.pick(a.name, a.nameLocal) }}</span>
                      @if (a.circleName) { <span class="rd-asset-meta">{{ a.circleName }}</span> }
                    </li>
                  }
                </ul>
              }
              @if (ports().length) {
                <h3 class="rd-h3">{{ i18n.t('Minor ports') }}</h3>
                <ul class="rd-assets">
                  @for (a of ports(); track a.id) {
                    <li hlmBadge variant="outline" class="rd-asset">
                      <span class="rd-asset-name">{{ i18n.pick(a.name, a.nameLocal) }}</span>
                      @if (a.openIssues > 0) { <span class="rd-asset-open">{{ a.openIssues }} {{ i18n.t('open') }}</span> }
                    </li>
                  }
                </ul>
              }
              @if (!divisions().length && !ports().length) {
                <p class="rd-muted">{{ i18n.t('No highway assets on record yet.') }}</p>
              }
            </ui-panel>

            <!-- Report on-ramp -->
            <ui-notice tone="muted" [icon]="icons.alert">
              {{ i18n.t('Spotted a bad stretch? Report it — every report lands on the district scorecard above.') }}
              <a actions hlmBtn variant="outline" size="sm" routerLink="/report" [queryParams]="{ category: 'roads-potholes' }">{{ i18n.t('Report a road issue') }}</a>
            </ui-notice>
          </div>
        }
      </ui-async>
    </ui-dashboard-page>
  `,
  changeDetection: ChangeDetectionStrategy.Eager,
  styles: [`
    /* Sub-heading inside a panel (label size, no icon, no caps). */
    .rd-h3 { margin: var(--ds-space-2xs) 0 0; font-size: var(--ds-text-label); font-weight: 700; line-height: 1.3; color: var(--text-primary); }
    .rd-muted { margin: 0; font-size: var(--ds-text-body); color: var(--text-muted); }
    .rd-bars { display: flex; flex-direction: column; gap: var(--ds-space-xs); }
    .rd-bar-row { display: grid; grid-template-columns: minmax(7rem, 12rem) 1fr auto; align-items: center; gap: var(--ds-space-xs); }
    .rd-bar-label { font-size: var(--ds-text-label); color: var(--text-secondary); }
    .rd-bar-track { height: 0.55rem; background: var(--surface-muted); border-radius: var(--ds-radius-pill); overflow: hidden; }
    .rd-bar-fill { display: block; height: 100%; background: var(--status-pending-fg); border-radius: var(--ds-radius-pill); }
    .rd-bar-num { font-size: var(--ds-text-label); font-weight: 700; color: var(--text-primary); white-space: nowrap; font-variant-numeric: tabular-nums; }
    .rd-bar-num em { font-style: normal; font-weight: 400; color: var(--text-muted); }
    .rd-mine { margin-left: var(--ds-space-2xs); }
    .rd-rate { font-weight: 700; color: var(--status-critical-fg); }
    .rd-rate[data-band='good'] { color: var(--status-resolved-fg); }
    .rd-rate[data-band='mid'] { color: var(--status-pending-fg); }
    .rd-assets { list-style: none; margin: 0; padding: 0; display: flex; flex-wrap: wrap; gap: var(--ds-space-xs); }
    .rd-asset { gap: var(--ds-space-2xs); height: auto; white-space: normal; padding: var(--ds-space-2xs) var(--ds-space-sm); }
    .rd-asset-name { font-weight: 600; color: var(--text-primary); }
    .rd-asset-meta { font-weight: 400; color: var(--text-muted); }
    .rd-asset-open { font-weight: 700; color: var(--status-critical-fg); }
  `],
})
export class RoadsComponent implements OnInit {
  private readonly service = inject(WaterAssetService);
  readonly i18n = injectDashboardI18n();

  readonly loading = signal(true);
  readonly error = signal('');
  readonly scorecard = signal<DepartmentScorecard | null>(null);
  readonly divisions = signal<RoadAssetPoint[]>([]);
  readonly ports = signal<RoadAssetPoint[]>([]);
  readonly icons = { alert: LucideTriangleAlert };

  /** The road-class filter is in the URL (`/roads?class=State%20highway`). */
  private readonly query = urlListState({ class: 'all' });
  readonly classFilter = computed(() => this.query.get('class'));
  readonly sort = signal<DataTableSort | null>({ key: 'total', dir: 'desc' });

  readonly state = computed<AsyncState>(() => this.loading() ? 'loading' : this.error() ? 'error' : 'ready');

  readonly classChips = computed<FilterChipOption[]>(() => {
    const rows = this.scorecard()?.byRoadClass ?? [];
    return ROAD_CLASSES.map((c) => ({
      value: c.key,
      label: this.i18n.t(c.label),
      count: c.key === 'all' ? rows.reduce((n, r) => n + r.open, 0) : rows.find((r) => r.class === c.key)?.open ?? 0,
    }));
  });

  readonly districtKey = (row: ScorecardDistrictRow) => row.districtId;
  readonly districtColumns = computed<DataTableColumn<ScorecardDistrictRow>[]>(() => [
    { key: 'districtName', header: this.i18n.t('District'), sortable: true },
    { key: 'total', header: this.i18n.t('Total'), sortable: true, align: 'end' },
    { key: 'open', header: this.i18n.t('Open'), sortable: true, align: 'end' },
    { key: 'resolutionRate', header: this.i18n.t('Resolved %'), sortable: true, align: 'end' },
    { key: 'medianResolutionDays', header: this.i18n.t('Median days'), sortable: true, align: 'end', value: (r) => r.medianResolutionDays ?? '—' },
  ]);

  /** Place-aware highlight: the signed-in citizen's saved district row. */
  readonly myDistrictId = inject(AuthService).user()?.districtId ?? null;

  readonly filteredClasses = computed(() => {
    const rows = this.scorecard()?.byRoadClass ?? [];
    const f = this.classFilter();
    return f === 'all' ? rows : rows.filter((r) => r.class === f);
  });

  /** KPI strip totals across the district scorecard. */
  readonly totals = computed(() => {
    const rows = this.scorecard()?.districts ?? [];
    return {
      reports: rows.reduce((n, r) => n + r.total, 0),
      open: rows.reduce((n, r) => n + r.open, 0),
      districts: rows.filter((r) => r.total > 0).length,
    };
  });

  /** Key for the road-class bars (the shared chart legend). */
  readonly classLegend = computed<ChartLegendItem[]>(() => [
    { label: this.i18n.t('Open issues') + ' / ' + this.i18n.t('total reports'), colorVar: '--status-pending-fg' },
  ]);

  /** Bar length relative to the busiest class (open counts). */
  barWidth(row: ScorecardRoadClassRow): number {
    const max = Math.max(...(this.scorecard()?.byRoadClass ?? []).map((r) => r.open), 1);
    return Math.max((row.open / max) * 100, row.open > 0 ? 3 : 0);
  }

  /** ≥70% green, 40–70% amber, <40% red — same thresholds as the CM scorecard. */
  rateBand(rate: number): 'good' | 'mid' | 'low' {
    if (rate >= 70) return 'good';
    if (rate >= 40) return 'mid';
    return 'low';
  }

  setClass(key: string): void {
    // Clicking the active class falls back to All (the /issues chip rail).
    this.query.setFilters({ class: key === this.classFilter() ? 'all' : key });
  }

  ngOnInit(): void {
    this.load();
    this.service.roadPoints('division').subscribe({ next: (a) => this.divisions.set(a), error: () => {} });
    this.service.roadPoints('minor_port').subscribe({ next: (a) => this.ports.set(a), error: () => {} });
  }

  load(): void {
    this.loading.set(true);
    this.error.set('');
    this.service.scorecard('highways').subscribe({
      next: (sc) => {
        this.scorecard.set(sc);
        this.loading.set(false);
      },
      error: () => {
        this.error.set(this.i18n.t('Could not load the roads scorecard.'));
        this.loading.set(false);
      },
    });
  }
}
