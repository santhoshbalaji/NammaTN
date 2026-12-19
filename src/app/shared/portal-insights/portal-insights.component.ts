import { ChangeDetectionStrategy, Component, OnInit, computed, inject, input, signal } from '@angular/core';
import { DecimalPipe } from '@angular/common';
import { RouterLink } from '@angular/router';
import { Observable } from 'rxjs';
import { HlmButton } from '@spartan-ng/helm/button';
import { BarListComponent, BarListRow } from '../charts/bar-list.component';
import { SvgDonutComponent, DonutSegment } from '../charts/svg-donut.component';
import { MonthTrendComponent, MonthTrendSeries } from '../charts/month-trend.component';
import { OfficialInsights, OfficialInsightsCategorySeverity, OfficialInsightsDistrictRow } from '../../core/official/official-insights.models';
import { AsyncComponent, type AsyncState } from '../../ui/async.component';
import { DataTableCellDirective, DataTableComponent, type DataTableColumn } from '../../ui/data-table.component';
import { DashboardPageComponent } from '../../ui/dashboard/dashboard-page.component';
import { PanelComponent } from '../../ui/panel.component';
import { SourceNoteComponent } from '../../ui/dashboard/source-note.component';
import { injectStaffI18n } from '../../ui/staff/staff.i18n';
import { PageHeaderComponent } from '../../ui/page-header.component';
import { StatTileComponent } from '../../ui/stat-tile.component';

/** Maps a pipeline stage label to a sensible existing status token. Falls back
 *  to --brand for anything unrecognised so a new backend stage never breaks. */
function pipelineColorVar(label: string): string {
  const l = label.toLowerCase();
  if (l.includes('reject')) return '--status-critical-fg';
  if (l.includes('resolv')) return '--status-resolved-fg';
  if (l.includes('progress') || l.includes('acknowledg')) return '--status-pending-fg';
  if (l.includes('receiv') || l.includes('new') || l.includes('open')) return '--text-muted';
  return '--brand';
}

/**
 * Reusable, config-by-input insights view — mounted by each portal
 * (department/health/police) against its own `insights()` endpoint via the
 * `fetch` input. All layout/markup lives here once; portals only supply the
 * data source and an optional heading.
 */
@Component({
  selector: 'app-portal-insights',
  standalone: true,
  changeDetection: ChangeDetectionStrategy.OnPush,
  imports: [
    DecimalPipe, RouterLink, HlmButton, BarListComponent, SvgDonutComponent, MonthTrendComponent, AsyncComponent,
    DataTableComponent, DataTableCellDirective, DashboardPageComponent, PageHeaderComponent, PanelComponent, SourceNoteComponent, StatTileComponent,
  ],
  template: `
    <ui-dashboard-page>
      <ui-page-header class="db-head" [level]="2" [title]="i18n.t(heading())"
        [description]="i18n.t('How quickly issues in your scope are acknowledged and resolved, and where the backlog is.')" />

      <ui-async [state]="state()" [errorText]="error()" skeleton="cards" [skeletonRows]="3" (retry)="load()">
        @if (data(); as d) {
          <div class="db-body">
            <!-- 1. KPI strip -->
            <div class="db-kpis" role="list" [attr.aria-label]="i18n.t('Key performance indicators')">
              <ui-stat-tile role="listitem" wrap [value]="d.kpi.total" [label]="i18n.t('Total')" />
              <ui-stat-tile role="listitem" wrap [value]="d.kpi.open" [label]="i18n.t('Open')" tone="pending" />
              <ui-stat-tile role="listitem" wrap [value]="(d.kpi.resolvedRate | number: '1.0-1') + '%'" [label]="i18n.t('Resolved rate')" />
              <ui-stat-tile role="listitem" wrap [value]="(d.kpi.medianResolutionDays | number: '1.0-1') + ' d'" [label]="i18n.t('Median resolution')" />
              <ui-stat-tile role="listitem" wrap [value]="(d.kpi.p90ResolutionDays | number: '1.0-1') + ' d'" [label]="i18n.t('P90 resolution')" />
              <ui-stat-tile role="listitem" wrap [value]="(d.kpi.avgAckHours | number: '1.0-1') + ' h'" [label]="i18n.t('Avg ack time')" />
              <ui-stat-tile role="listitem" wrap [value]="(d.kpi.avgRating | number: '1.0-1') + ' ★'" [label]="i18n.t('Avg rating')" />
            </div>

            <!-- 2. Trend -->
            <ui-panel [title]="i18n.t('Intake vs resolution (12 months)')">
              <app-month-trend [series]="trendSeries()" />
            </ui-panel>

            <div class="db-grid">
              <!-- 3. Pipeline (the donut carries the one ui-chart-legend) -->
              <ui-panel [title]="i18n.t('Service pipeline')">
                <app-svg-donut [segments]="pipelineSegments()" />
              </ui-panel>

              <!-- 4. Aging backlog (single series — no legend) -->
              <ui-panel [title]="i18n.t('Open backlog by age')">
                <app-bar-list [rows]="d.aging" colorVar="--status-pending-fg" />
              </ui-panel>
            </div>

            <!-- 5. Category x severity matrix -->
            @if (d.categorySeverity.length) {
              <ui-panel [title]="i18n.t('Issue mix (category × severity)')">
                <ui-data-table [columns]="mixColumns()" [rows]="d.categorySeverity" [rowKey]="mixKey" [pageSize]="10" [pageSizes]="[10, 25, 50]"
                  [caption]="i18n.t('Issue mix (category × severity)')" [sort]="{ key: 'total', dir: 'desc' }">
                  <ng-template uiCell="category" let-row><span class="pi-strong">{{ row.category }}</span></ng-template>
                  <ng-template uiCell="medium" let-row><span class="pi-sev" data-sev="medium">{{ row.medium }}</span></ng-template>
                  <ng-template uiCell="high" let-row><span class="pi-sev" data-sev="high">{{ row.high }}</span></ng-template>
                  <ng-template uiCell="critical" let-row><span class="pi-sev" data-sev="critical">{{ row.critical }}</span></ng-template>
                  <ng-template uiCell="total" let-row><strong class="pi-strong">{{ row.total }}</strong></ng-template>
                  <ng-template uiCell="share" let-row>
                    <span class="pi-track" aria-hidden="true"><span class="pi-fill" [style.width.%]="catSeverityPct(row.total)"></span></span>
                  </ng-template>
                </ui-data-table>
              </ui-panel>
            }

            <!-- 6. District benchmark (statewide only) -->
            <ui-panel [title]="i18n.t('District benchmark')">
              @if (d.scope.statewide) {
                <ui-data-table [columns]="districtColumns()" [rows]="d.byDistrict" [rowKey]="districtKey" [pageSize]="10" [pageSizes]="[10, 25, 50]"
                  [caption]="i18n.t('District benchmark')" [emptyText]="i18n.t('No district data yet.')" [sort]="{ key: 'total', dir: 'desc' }">
                  <ng-template uiCell="name" let-row><span class="pi-strong">{{ row.name }}</span></ng-template>
                  <ng-template uiCell="breached" let-row><span class="pi-sev" data-sev="critical">{{ row.breached }}</span></ng-template>
                  <ng-template uiCell="resolvedRate" let-row>
                    <span class="pi-rate">
                      <strong>{{ row.resolvedRate | number: '1.0-1' }}%</strong>
                      <span class="pi-track" aria-hidden="true"><span class="pi-fill pi-fill--done" [style.width.%]="row.resolvedRate"></span></span>
                    </span>
                  </ng-template>
                  <ng-template uiCell="medianResolutionDays" let-row>{{ row.medianResolutionDays | number: '1.0-1' }}</ng-template>
                  <ng-template uiCell="action" let-row>
                    <a hlmBtn variant="link" size="xs" [routerLink]="[queueLink()]" [queryParams]="{ districtId: row.districtId }">{{ i18n.t('Open queue') }}</a>
                  </ng-template>
                </ui-data-table>
              } @else {
                <p class="pi-caption">{{ i18n.t('Showing figures for') }} {{ d.scope.districtName }} {{ i18n.t('only.') }}</p>
              }
            </ui-panel>

            <!-- 7. Citizen satisfaction -->
            <ui-panel [title]="i18n.t('Citizen satisfaction')">
              <div class="pi-sat-grid">
                <div class="pi-sat-tile">
                  <ui-stat-tile [value]="(d.satisfaction.avgRating | number: '1.0-1') + ' ★'" [label]="i18n.t('Avg rating')"
                    [hint]="d.satisfaction.ratingCount + ' ' + i18n.t('ratings')" />
                </div>
                <app-bar-list [rows]="ratingRows()" colorVar="--civic-mid" />
              </div>
              <div class="pi-sat-rates">
                <p class="pi-sat-rate" data-tone="resolved">
                  {{ i18n.t('Community-confirmed fixes') }} {{ d.satisfaction.communityConfirmedRate | number: '1.0-1' }}%
                </p>
                <p class="pi-sat-rate" data-tone="disputed">
                  {{ i18n.t('Contested fixes') }} {{ d.satisfaction.contestedRate | number: '1.0-1' }}%
                </p>
              </div>
              <ui-source-note foot compact [coverage]="i18n.t('Community-confirmed = at least 3 citizens verified the reported fix.')" />
            </ui-panel>
          </div>
        }
      </ui-async>

      <!-- Optional per-portal extension slice (e.g. the highways road-class
           card) — projected by the host portal; empty for other consumers. -->
      <ng-content />
    </ui-dashboard-page>
  `,
  styles: [
    `
            .pi-caption { margin: 0; color: var(--text-muted); font-size: var(--ds-text-meta); }
      .pi-strong { color: var(--text-primary); font-weight: 600; }
      .pi-sev[data-sev='medium'] { color: var(--status-pending-fg); }
      .pi-sev[data-sev='high'] { color: var(--status-disputed-fg); }
      .pi-sev[data-sev='critical'] { color: var(--status-critical-fg); font-weight: 600; }
      .pi-rate { display: inline-flex; align-items: center; gap: var(--ds-space-xs); }
      .pi-track { display: inline-block; position: relative; width: 5rem; height: 0.45rem; background: var(--border-soft); border-radius: var(--ds-radius-pill); overflow: hidden; vertical-align: middle; }
      .pi-fill { position: absolute; inset: 0 auto 0 0; border-radius: var(--ds-radius-pill); background: var(--brand-fill); }
      .pi-fill--done { background: var(--status-resolved-fg); }
      @media (max-width: 640px) { .pi-track { display: none; } }
      .pi-sat-grid { display: grid; grid-template-columns: minmax(9rem, 14rem) 1fr; gap: var(--ds-space-md); align-items: center; }
      @media (max-width: 560px) { .pi-sat-grid { grid-template-columns: 1fr; } }
      .pi-sat-tile { display: flex; }
      .pi-sat-rates { display: flex; gap: var(--ds-space-md); flex-wrap: wrap; }
      .pi-sat-rate { margin: 0; font-size: var(--ds-text-body); font-weight: 700; }
      .pi-sat-rate[data-tone='resolved'] { color: var(--status-resolved-fg); }
      .pi-sat-rate[data-tone='disputed'] { color: var(--status-disputed-fg); }
    `
  ]
})
export class PortalInsightsComponent implements OnInit {
  readonly i18n = injectStaffI18n();
  /** Data source — each portal supplies its own scoped `insights()` call. */
  readonly fetch = input.required<() => Observable<OfficialInsights>>();
  readonly heading = input('Insights');
  /** Router link for the district benchmark's "Open queue" action. */
  readonly queueLink = input('/department-portal/issues');

  readonly data = signal<OfficialInsights | null>(null);
  readonly loading = signal(true);
  readonly error = signal('');
  readonly state = computed<AsyncState>(() => (this.error() ? 'error' : this.loading() ? 'loading' : 'ready'));

  readonly mixKey = (r: OfficialInsightsCategorySeverity) => r.category;
  readonly districtKey = (r: OfficialInsightsDistrictRow) => r.districtId;
  readonly mixColumns = computed<DataTableColumn<OfficialInsightsCategorySeverity>[]>(() => [
    { key: 'category', header: this.i18n.t('Category'), sortable: true },
    { key: 'low', header: this.i18n.t('Low'), sortable: true, align: 'end' },
    { key: 'medium', header: this.i18n.t('Medium'), sortable: true, align: 'end' },
    { key: 'high', header: this.i18n.t('High'), sortable: true, align: 'end' },
    { key: 'critical', header: this.i18n.t('Critical'), sortable: true, align: 'end' },
    { key: 'total', header: this.i18n.t('Total'), sortable: true, align: 'end' },
    { key: 'share', header: this.i18n.t('Share') },
  ]);
  readonly districtColumns = computed<DataTableColumn<OfficialInsightsDistrictRow>[]>(() => [
    { key: 'name', header: this.i18n.t('District'), sortable: true },
    { key: 'total', header: this.i18n.t('Total'), sortable: true, align: 'end' },
    { key: 'open', header: this.i18n.t('Open'), sortable: true, align: 'end' },
    { key: 'breached', header: this.i18n.t('Breached'), sortable: true, align: 'end' },
    { key: 'resolvedRate', header: this.i18n.t('Resolved rate'), sortable: true },
    { key: 'medianResolutionDays', header: this.i18n.t('Median days'), sortable: true, align: 'end' },
    { key: 'action', header: '', align: 'end' },
  ]);

  readonly trendSeries = computed<MonthTrendSeries[]>(() => {
    const trend = this.data()?.trend ?? [];
    return [
      { label: this.i18n.t('Opened'), colorVar: '--brand', points: trend.map((t) => ({ month: t.month, count: t.opened })) },
      { label: this.i18n.t('Resolved'), colorVar: '--status-resolved-fg', points: trend.map((t) => ({ month: t.month, count: t.resolved })) }
    ];
  });

  readonly pipelineSegments = computed<DonutSegment[]>(() =>
    (this.data()?.pipeline ?? []).map((p) => ({ label: p.label, value: p.count, colorVar: pipelineColorVar(p.label) }))
  );

  readonly ratingRows = computed<BarListRow[]>(() =>
    (this.data()?.satisfaction.ratingHistogram ?? []).map((r) => ({ label: r.label, count: r.count }))
  );

  private readonly maxCategoryTotal = computed(() =>
    (this.data()?.categorySeverity ?? []).reduce((m, r) => Math.max(m, r.total), 0)
  );

  ngOnInit(): void {
    this.load();
  }

  load(): void {
    this.loading.set(true);
    this.error.set('');
    this.fetch()().subscribe({
      next: (d) => { this.data.set(d); this.loading.set(false); },
      error: (e: any) => {
        this.error.set(e?.status === 403 ? this.i18n.t("You don't have access to these insights.") : this.i18n.t('Could not load insights. Please try again.'));
        this.loading.set(false);
      }
    });
  }

  catSeverityPct(total: number): number {
    const max = this.maxCategoryTotal();
    return max <= 0 ? 0 : Math.round((total / max) * 100);
  }
}
