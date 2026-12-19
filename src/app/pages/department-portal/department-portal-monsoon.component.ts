import { ChangeDetectionStrategy, Component, OnInit, computed, inject, signal } from '@angular/core';
import { DecimalPipe } from '@angular/common';
import { RouterLink } from '@angular/router';
import { HlmBadge, type BadgeVariants } from '@spartan-ng/helm/badge';
import { PanelComponent } from '../../ui/panel.component';
import { AsyncComponent } from '../../ui/async.component';
import { DataTableCellDirective, DataTableComponent, type DataTableColumn } from '../../ui/data-table.component';
import { DashboardPageComponent } from '../../ui/dashboard/dashboard-page.component';
import { PageHeaderComponent } from '../../ui/page-header.component';
import { StatTileComponent } from '../../ui/stat-tile.component';
import { BarListComponent, BarListRow } from '../../shared/charts/bar-list.component';
import { IssueService } from '../../core/issues/issue.service';
import { Issue } from '../../core/issues/issue.models';
import { OfficialService } from '../../core/official/official.service';
import { PortalAssetsService, ScorecardDistrictRow } from '../../core/portal/portal-assets.service';
import { I18nService } from '../../core/i18n/i18n.service';

const DEPT = 'public-works';
/** Water-facing categories that feed the monsoon-readiness view. */
const WATER_CATEGORIES = ['water-bodies', 'dams-canals', 'flooding-drainage'] as const;

/** Attention level per asset row — worst first. */
type AttentionLevel = 'breached' | 'in_progress' | 'acknowledged' | 'received';

const LEVEL_META: Record<AttentionLevel, { label: string; variant: BadgeVariants['variant']; rank: number }> = {
  breached: { label: 'SLA breached', variant: 'critical', rank: 0 },
  in_progress: { label: 'In progress', variant: 'pending', rank: 1 },
  acknowledged: { label: 'Acknowledged', variant: 'reported', rank: 2 },
  received: { label: 'Received', variant: 'outline', rank: 3 }
};

interface AssetAttentionRow {
  waterAssetId: number;
  name: string;
  level: AttentionLevel;
  count: number;
  oldestAgeDays: number;
}

/**
 * PWD "Monsoon readiness" view (Phase 3 extension tab) — the flood-season
 * operational picture for public-works officials: open flooding pressure,
 * waterbodies flagged by citizens, SLA breaches, and per-district load.
 *
 * Every fetch degrades independently to an empty state — one failing source
 * never blocks the rest of the view.
 */
@Component({
  selector: 'app-department-portal-monsoon',
  standalone: true,
  changeDetection: ChangeDetectionStrategy.OnPush,
  imports: [
    DecimalPipe, RouterLink, BarListComponent, HlmBadge, PanelComponent, AsyncComponent, DataTableComponent, DataTableCellDirective,
    DashboardPageComponent, PageHeaderComponent, StatTileComponent,
  ],
  template: `
    <ui-dashboard-page>
      <ui-page-header class="db-head" [level]="2" [title]="i18n.t('Monsoon readiness')"
        [description]="i18n.t('Open flooding pressure, waterbodies flagged by citizens and SLA breaches.')" />

      <!-- KPI row -->
      <div class="db-kpis" role="list" [attr.aria-label]="i18n.t('Monsoon readiness indicators')">
        <ui-stat-tile role="listitem" wrap [loading]="loadingIssues()" [value]="openFlooding()" [label]="i18n.t('Open flooding issues')" tone="pending" />
        <ui-stat-tile role="listitem" wrap [loading]="loadingIssues()" [value]="flaggedWaterbodies()" [label]="i18n.t('Waterbodies flagged')" />
        <ui-stat-tile role="listitem" wrap [value]="slaBreached()" [label]="i18n.t('SLA breached')" tone="critical" />
        <ui-stat-tile role="listitem" wrap [value]="medianDaysLabel()" [label]="i18n.t('Median resolution')" />
      </div>

      <!-- Assets needing attention -->
      <ui-panel [title]="i18n.t('Assets needing attention')">
        <ui-async [state]="loadingIssues() ? 'loading' : assetRows().length ? 'ready' : 'empty'"
          [emptyText]="i18n.t('No open issues are tagged to a water asset right now.')">
          <ui-data-table [columns]="assetColumns()" [rows]="assetRows()" [rowKey]="assetKey" [pageSize]="10" [pageSizes]="[10, 25, 50]"
            [caption]="i18n.t('Assets needing attention')">
            <ng-template uiCell="name" let-row>
              <a class="mr-link" routerLink="/issues" [queryParams]="{ waterAssetId: row.waterAssetId, context: row.name }">{{ row.name }}</a>
            </ng-template>
            <ng-template uiCell="level" let-row>
              <span hlmBadge [variant]="levelMeta(row.level).variant">{{ i18n.t(levelMeta(row.level).label) }}</span>
            </ng-template>
            <ng-template uiCell="oldest" let-row>{{ row.oldestAgeDays | number: '1.0-0' }} {{ i18n.t('days') }}</ng-template>
          </ui-data-table>
        </ui-async>
      </ui-panel>

      <!-- District pressure -->
      <ui-panel [title]="i18n.t('District pressure')" [description]="i18n.t('Open public-works issues per district.')">
        @if (districtRows().length) {
          <app-bar-list [rows]="districtRows()" colorVar="--status-pending-fg" />
        } @else {
          <p class="mr-muted">{{ i18n.t('No district data yet.') }}</p>
        }
      </ui-panel>
    </ui-dashboard-page>
  `,
  styles: [
    `
      .page-head { padding: 0 0 var(--ds-space-md); }
      .mr-tiles { display: grid; gap: var(--ds-space-xs); grid-template-columns: repeat(auto-fit, minmax(min(9rem, 100%), 1fr)); }
      @media (max-width: 30rem) { .mr-tiles { grid-template-columns: 1fr 1fr; } }
      .mr-section { display: flex; flex-direction: column; gap: var(--ds-space-sm); min-width: 0; }
      .mr-h3 {
        margin: 0; font-size: var(--ds-text-card-title); font-weight: var(--ds-text-card-title-weight);
        line-height: var(--ds-text-card-title-leading); color: var(--text-primary);
      }
      .mr-muted { margin: 0; color: var(--text-secondary); font-size: var(--ds-text-body); }
      .mr-caption { margin: 0; color: var(--text-muted); font-size: var(--ds-text-meta); }
      /* Unlayered: beats the helm card recipe. */
      .mr-card { gap: var(--ds-space-sm); padding: var(--ds-space-md) var(--ds-space-lg); border-radius: var(--ds-radius-lg); box-shadow: var(--ds-shadow-xs); min-width: 0; }
      @media (max-width: 560px) { .mr-card { padding: var(--ds-space-md); } }
      .mr-link { color: var(--text-primary); font-weight: 600; text-decoration: none; }
      .mr-link:hover { color: var(--text-brand); text-decoration: underline; }
    `
  ]
})
export class DepartmentPortalMonsoonComponent implements OnInit {
  readonly i18n = inject(I18nService);
  private readonly issuesApi = inject(IssueService);
  private readonly official = inject(OfficialService);
  private readonly assetsApi = inject(PortalAssetsService);

  /** Open PWD issues per water-facing category (each fetch settles independently). */
  private readonly openByCategory = signal<Record<string, Issue[]>>({});
  readonly loadingIssues = signal(true);
  readonly slaBreached = signal<number | string>('—');
  private readonly scorecardDistricts = signal<ScorecardDistrictRow[]>([]);
  private readonly ownDistrictId = signal<number | undefined>(undefined);

  private readonly openIssues = computed<Issue[]>(() =>
    Object.values(this.openByCategory()).flat()
  );

  readonly openFlooding = computed(() => (this.openByCategory()['flooding-drainage'] ?? []).length);

  readonly flaggedWaterbodies = computed(() => {
    const ids = new Set<number>();
    for (const i of this.openIssues()) if (i.waterAssetId) ids.add(i.waterAssetId);
    return ids.size;
  });

  readonly medianDaysLabel = computed(() => {
    const rows = this.scorecardDistricts();
    if (!rows.length) return '—';
    const own = this.ownDistrictId();
    const ownRow = own ? rows.find((r) => r.districtId === own) : undefined;
    if (ownRow?.medianResolutionDays != null) return `${ownRow.medianResolutionDays.toFixed(1)} d`;
    const medians = rows.map((r) => r.medianResolutionDays).filter((m): m is number => m != null);
    if (!medians.length) return '—';
    const avg = medians.reduce((s, m) => s + m, 0) / medians.length;
    return `${avg.toFixed(1)} d`;
  });

  /** Open issues carrying a water asset, grouped per asset, worst state first. */
  readonly assetRows = computed<AssetAttentionRow[]>(() => {
    const byAsset = new Map<number, { name: string; issues: Issue[] }>();
    for (const i of this.openIssues()) {
      if (!i.waterAssetId || !i.waterAssetName) continue;
      const e = byAsset.get(i.waterAssetId);
      if (e) e.issues.push(i);
      else byAsset.set(i.waterAssetId, { name: i.waterAssetName, issues: [i] });
    }
    const now = Date.now();
    const rows: AssetAttentionRow[] = [];
    for (const [id, e] of byAsset) {
      let worst: AttentionLevel = 'received';
      let oldest = 0;
      for (const i of e.issues) {
        const level = this.issueLevel(i, now);
        if (LEVEL_META[level].rank < LEVEL_META[worst].rank) worst = level;
        const age = (now - new Date(i.createdAt).getTime()) / 86400000;
        if (age > oldest) oldest = age;
      }
      rows.push({ waterAssetId: id, name: e.name, level: worst, count: e.issues.length, oldestAgeDays: oldest });
    }
    return rows.sort((a, b) =>
      LEVEL_META[a.level].rank - LEVEL_META[b.level].rank || b.count - a.count || b.oldestAgeDays - a.oldestAgeDays
    );
  });

  readonly districtRows = computed<BarListRow[]>(() =>
    this.scorecardDistricts()
      .filter((r) => r.open > 0)
      .sort((a, b) => b.open - a.open)
      .slice(0, 15)
      .map((r) => ({ label: r.districtName, count: r.open }))
  );

  readonly levelMeta = (level: AttentionLevel) => LEVEL_META[level];
  readonly assetKey = (r: AssetAttentionRow) => r.waterAssetId;
  readonly assetColumns = computed<DataTableColumn<AssetAttentionRow>[]>(() => [
    { key: 'name', header: this.i18n.t('Asset'), sortable: true },
    { key: 'level', header: this.i18n.t('Status'), sortable: true, value: (r) => LEVEL_META[r.level].rank },
    { key: 'count', header: this.i18n.t('Open issues'), sortable: true, align: 'end' },
    { key: 'oldest', header: this.i18n.t('Oldest'), sortable: true, align: 'end', value: (r) => r.oldestAgeDays },
  ]);

  ngOnInit(): void {
    // 1. Open issues per water-facing category (3 independent public fetches).
    let pending = WATER_CATEGORIES.length;
    for (const category of WATER_CATEGORIES) {
      this.issuesApi.list({ department: DEPT, category, limit: 200 }).subscribe({
        next: (issues) => {
          const open = issues.filter((i) => this.isOpen(i));
          this.openByCategory.update((m) => ({ ...m, [category]: open }));
          if (--pending <= 0) this.loadingIssues.set(false);
        },
        error: () => { if (--pending <= 0) this.loadingIssues.set(false); }
      });
    }
    // 2. SLA breaches from the official's own scoped summary.
    this.official.summary().subscribe({
      next: (s) => this.slaBreached.set(s.sla?.breached ?? 0),
      error: () => {}
    });
    // 3. Per-district scorecard (median resolution + district pressure bars).
    this.assetsApi.scorecard(DEPT).subscribe({
      next: (sc) => this.scorecardDistricts.set(sc.districts ?? []),
      error: () => {}
    });
    // District scope (if any) picks the median-resolution row.
    this.official.myAssignments().subscribe({
      next: (r) => this.ownDistrictId.set((r.assignments ?? []).find((a) => a.districtId)?.districtId),
      error: () => {}
    });
  }

  /** Open on the government service track (not resolved/rejected, not community-resolved). */
  private isOpen(i: Issue): boolean {
    if (i.serviceStatus === 'resolved' || i.serviceStatus === 'rejected') return false;
    return i.displayStatus !== 'resolved';
  }

  /** Worst-case attention level for one issue: breached > in progress > acknowledged > received. */
  private issueLevel(i: Issue, now: number): AttentionLevel {
    if (i.slaDueAt && new Date(i.slaDueAt).getTime() < now) return 'breached';
    if (i.serviceStatus === 'in_progress' || i.serviceStatus === 'action_taken') return 'in_progress';
    if (i.serviceStatus === 'acknowledged') return 'acknowledged';
    return 'received';
  }
}
