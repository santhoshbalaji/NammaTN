import { ChangeDetectionStrategy, ChangeDetectorRef, Component, OnInit, computed, inject, signal } from '@angular/core';
import { RouterLink } from '@angular/router';
import { OfficialService } from '../../core/official/official.service';
import { PortalAssetsService } from '../../core/portal/portal-assets.service';
import { HrmConsolidatedWorkforceRow } from '../../core/api/generated/models';
import { I18nService } from '../../core/i18n/i18n.service';
import { BarListComponent, BarListRow } from '../../shared/charts/bar-list.component';
import { PanelComponent } from '../../ui/panel.component';
import { AsyncComponent } from '../../ui/async.component';
import { DataTableCellDirective, DataTableComponent, type DataTableColumn } from '../../ui/data-table.component';
import { EmptyStateComponent } from '../../ui/empty-state.component';
import { InputDirective } from '../../ui/input.directive';
import { DashboardPageComponent } from '../../ui/dashboard/dashboard-page.component';
import { PageHeaderComponent } from '../../ui/page-header.component';
import { StatTileComponent } from '../../ui/stat-tile.component';

const AIS_SERVICES = ['IAS', 'IPS', 'IFS'] as const;
/** Bar chart shows only the top N departments by AIS total — the full
 *  breakdown is always available in the table below. */
const TOP_N_BARS = 15;

/**
 * HR Management "Workforce" portal tab (H1 extension, docs/nrd-hrm-
 * departmental-portals.md §3.2 item 3, §5, §6.2) — the consolidated
 * cross-department cadre matrix: HRM's central counterpart to the
 * per-department Staff strength panel every department page already shows.
 *
 * Reads GET /portal/hrm/cadre-strength, which is gated in-handler on an
 * active hr-management assignment (or admin) — no new JWT role (§6.2). The
 * nav already hides this tab from everyone else; a direct link degrades to
 * an explanatory empty state instead of a blank/broken page.
 */
@Component({
  selector: 'app-department-portal-workforce',
  standalone: true,
  changeDetection: ChangeDetectionStrategy.OnPush,
  imports: [
    RouterLink, BarListComponent, EmptyStateComponent, PanelComponent, AsyncComponent, DataTableComponent, DataTableCellDirective,
    InputDirective, DashboardPageComponent, PageHeaderComponent, StatTileComponent,
  ],
  template: `
    <ui-dashboard-page>
      <ui-page-header class="db-head" [level]="2" [title]="i18n.t('Workforce')"
        [description]="scoped() ? i18n.t('AIS counts as mapped from postings currently on the platform; may undercount officers linked only by free-text posting.') : ''" />

      @if (!scoped() && !loading()) {
        <ui-empty-state
          title="Not an HR Management assignment"
          message="The consolidated cadre-strength matrix is for HR Management officials. Nothing to show here for your account.">
        </ui-empty-state>
      } @else {
        <ui-async [state]="loading() ? 'loading' : loadError() ? 'error' : 'ready'" [errorText]="loadError()" skeleton="cards" [skeletonRows]="2" (retry)="load()">
          <div class="db-body">
            <div class="db-kpis" role="list" [attr.aria-label]="i18n.t('Workforce')">
              <ui-stat-tile role="listitem" wrap [value]="totalAIS()" [label]="i18n.t('Total AIS cadre (mapped)')" />
              <ui-stat-tile role="listitem" wrap [value]="totalByService()['IAS']" [label]="i18n.t('IAS')" />
              <ui-stat-tile role="listitem" wrap [value]="totalByService()['IPS']" [label]="i18n.t('IPS')" />
              <ui-stat-tile role="listitem" wrap [value]="totalByService()['IFS']" [label]="i18n.t('IFS')" />
              <ui-stat-tile role="listitem" wrap [value]="rows().length" [label]="i18n.t('Departments tracked')" />
              <ui-stat-tile role="listitem" wrap [value]="zeroPostingCount()" [label]="i18n.t('Departments with zero mapped postings')" tone="pending" />
            </div>

            <ui-panel [title]="i18n.t('AIS cadre by department')" [description]="i18n.t('top') + ' ' + barRows().length">
              <app-bar-list [rows]="barRows()" colorVar="--brand" />
            </ui-panel>

            <ui-panel [title]="i18n.t('Consolidated cadre matrix')" [count]="filtered().length">
                <input actions hlmInput class="wf-search" type="search"
                  [attr.placeholder]="i18n.t('Filter by department…')"
                  [attr.aria-label]="i18n.t('Filter departments by name')"
                  (input)="query.set($any($event.target).value)" />
              <ui-data-table [columns]="columns()" [rows]="filtered()" [rowKey]="rowKey" [pageSize]="25" [pageSizes]="[25, 50, 100]"
                [caption]="i18n.t('Consolidated cadre matrix')" [emptyText]="i18n.t('No departments match your filter.')">
                <ng-template uiCell="department" let-row>
                  <a class="wf-link" [routerLink]="['/departments', row.departmentSlug]">{{ row.departmentName }}</a>
                </ng-template>
                <ng-template uiCell="aisTotal" let-row><strong>{{ row.aisTotal }}</strong></ng-template>
                <ng-template uiCell="state" let-row>
                  @if (row.stateCadreCurated) {
                    {{ row.stateSanctioned }} / {{ row.stateFilled }}
                  } @else {
                    <span class="wf-na">{{ i18n.t('not yet available') }}</span>
                  }
                </ng-template>
              </ui-data-table>
            </ui-panel>
          </div>
        </ui-async>
      }
    </ui-dashboard-page>
  `,
  styles: [
    `
      .page-head { padding: 0 0 var(--ds-space-md); }
      .wf-stack { display: flex; flex-direction: column; gap: var(--ds-space-lg); }
      .wf-tiles { display: grid; gap: var(--ds-space-xs); grid-template-columns: repeat(auto-fit, minmax(min(9rem, 100%), 1fr)); }
      @media (max-width: 30rem) { .wf-tiles { grid-template-columns: 1fr 1fr; } }
      .wf-section { display: flex; flex-direction: column; gap: var(--ds-space-sm); min-width: 0; }
      /* Unlayered: beats the helm card recipe. */
      .wf-card { gap: var(--ds-space-sm); padding: var(--ds-space-md) var(--ds-space-lg); border-radius: var(--ds-radius-lg); box-shadow: var(--ds-shadow-xs); min-width: 0; }
      @media (max-width: 560px) { .wf-card { padding: var(--ds-space-md); } }
      .wf-h3 {
        margin: 0; font-size: var(--ds-text-card-title); font-weight: var(--ds-text-card-title-weight);
        line-height: var(--ds-text-card-title-leading); color: var(--text-primary);
      }
      .wf-count { color: var(--text-muted); font-weight: 500; }
      .wf-head { display: flex; align-items: center; justify-content: space-between; gap: var(--ds-space-sm); flex-wrap: wrap; }
      .wf-search { width: min(16rem, 100%); }
      .wf-link { color: var(--text-primary); font-weight: 600; text-decoration: none; }
      .wf-link:hover { color: var(--text-brand); text-decoration: underline; }
      .wf-na { color: var(--text-muted); font-style: italic; }
    `
  ]
})
export class DepartmentPortalWorkforceComponent implements OnInit {
  readonly i18n = inject(I18nService);
  private readonly official = inject(OfficialService);
  private readonly portalApi = inject(PortalAssetsService);
  private readonly cdr = inject(ChangeDetectorRef);

  readonly rows = signal<HrmConsolidatedWorkforceRow[]>([]);
  readonly loading = signal(true);
  readonly loadError = signal('');
  /** Whether the signed-in official holds an hr-management assignment (or
   *  admin) — the nav already hides this tab otherwise, but a direct link
   *  degrades to an explanatory empty state rather than a blank/403 page. */
  readonly scoped = signal(false);

  readonly query = signal('');
  readonly rowKey = (r: HrmConsolidatedWorkforceRow) => r.departmentSlug;
  readonly columns = computed<DataTableColumn<HrmConsolidatedWorkforceRow>[]>(() => [
    { key: 'department', header: this.i18n.t('Department'), sortable: true, value: (r) => r.departmentName },
    { key: 'ias', header: this.i18n.t('IAS'), sortable: true, align: 'end', value: (r) => r.ais['IAS'] ?? 0 },
    { key: 'ips', header: this.i18n.t('IPS'), sortable: true, align: 'end', value: (r) => r.ais['IPS'] ?? 0 },
    { key: 'ifs', header: this.i18n.t('IFS'), sortable: true, align: 'end', value: (r) => r.ais['IFS'] ?? 0 },
    { key: 'aisTotal', header: this.i18n.t('AIS total'), sortable: true, align: 'end' },
    { key: 'state', header: this.i18n.t('State cadre (sanctioned/filled)'), align: 'end' },
  ]);

  readonly filtered = computed(() => {
    const needle = this.query().trim().toLowerCase();
    if (!needle) return this.rows();
    return this.rows().filter((r) => r.departmentName.toLowerCase().includes(needle));
  });

  readonly totalAIS = computed(() => this.rows().reduce((sum, r) => sum + r.aisTotal, 0));

  readonly totalByService = computed<Record<string, number>>(() => {
    const totals: Record<string, number> = { IAS: 0, IPS: 0, IFS: 0 };
    for (const r of this.rows()) {
      for (const svc of AIS_SERVICES) {
        totals[svc] += r.ais[svc] ?? 0;
      }
    }
    return totals;
  });

  readonly zeroPostingCount = computed(() => this.rows().filter((r) => r.aisTotal === 0).length);

  readonly barRows = computed<BarListRow[]>(() =>
    [...this.rows()]
      .sort((a, b) => b.aisTotal - a.aisTotal)
      .slice(0, TOP_N_BARS)
      .filter((r) => r.aisTotal > 0)
      .map((r) => ({ label: r.departmentName, count: r.aisTotal }))
  );

  ngOnInit(): void {
    this.official.myAssignments().subscribe({
      next: (r) => {
        const assignments = r.assignments ?? [];
        if (assignments.some((a) => a.departmentSlug === 'hr-management')) this.scoped.set(true);
        this.cdr.markForCheck();
      },
      error: () => {},
    });
    this.load();
  }

  load(): void {
    this.loading.set(true);
    this.loadError.set('');
    this.portalApi.hrmConsolidatedWorkforce().subscribe({
      next: (rows) => {
        this.rows.set(rows);
        // A successful (non-403) response is itself proof of scope — trust it
        // even if myAssignments() hasn't resolved yet (order not guaranteed).
        this.scoped.set(true);
        this.loading.set(false);
        this.cdr.markForCheck();
      },
      error: (err) => {
        this.loading.set(false);
        if (err?.status !== 403) {
          this.loadError.set(this.i18n.t('Could not load the consolidated workforce matrix. Try again later.'));
        }
        this.cdr.markForCheck();
      },
    });
  }
}
