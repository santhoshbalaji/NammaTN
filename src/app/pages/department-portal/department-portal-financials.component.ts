import { ChangeDetectionStrategy, ChangeDetectorRef, Component, OnInit, computed, inject, signal } from '@angular/core';
import { DecimalPipe } from '@angular/common';
import { RouterLink } from '@angular/router';
import { OfficialService } from '../../core/official/official.service';
import { BudgetService } from '../../core/budget/budget.service';
import { DepartmentBudget, StateBudget } from '../../core/budget/budget.models';
import { SchemeService } from '../../core/schemes/scheme.service';
import { Scheme } from '../../core/schemes/scheme.models';
import { I18nService } from '../../core/i18n/i18n.service';
import { BarListComponent, BarListRow } from '../../shared/charts/bar-list.component';
import { EmptyStateComponent } from '../../ui/empty-state.component';
import { SkeletonComponent } from '../../ui/skeleton.component';
import { HlmBadge } from '@spartan-ng/helm/badge';
import { HlmButton } from '@spartan-ng/helm/button';
import { DataTableCellDirective, DataTableComponent, type DataTableColumn } from '../../ui/data-table.component';
import { InputDirective } from '../../ui/input.directive';
import { NoticeComponent } from '../../ui/notice.component';
import { DashboardPageComponent } from '../../ui/dashboard/dashboard-page.component';
import { PageHeaderComponent } from '../../ui/page-header.component';
import { PanelComponent } from '../../ui/panel.component';
import { StatTileComponent } from '../../ui/stat-tile.component';

/** Bar chart shows only the top N departments by allocation — the full
 *  breakdown is always available in the table below. */
const TOP_N_BARS = 15;

interface DeptFinancialRow {
  slug: string;
  name: string;
  sector: string;
  allocatedRevenue: number;
  allocatedCapital: number;
  allocated: number;
  spentToDate: number;
  utilisation: number;
  schemeCount: number;
  schemeTotal: number;
}

/**
 * HR Management "Financials" portal tab (H4 extension, docs/nrd-hrm-
 * departmental-portals.md §5.2, §8) — the last HRM tab: a cross-department
 * financial roll-up (allocation + scheme totals, sortable) plus the
 * state-level establishment aggregate (salaries/pensions/interest/subsidies),
 * clearly labelled so it is never mistaken for a per-department payroll
 * figure — which does not exist anywhere on the platform (§7, G12).
 *
 * Reuses the two already-public budget/scheme reads as-is — no new backend
 * surface:
 *  - `BudgetService.overview()` → `GET /budget` — already returns every
 *    department's budget line (`departments: DepartmentBudget[]`) in ONE
 *    call, plus the consolidated `state: StateBudget` (salaries, pensions,
 *    interestPayments, subsidies). This *is* the "all departments" list the
 *    doc asks to look for — no per-slug fan-out needed (43 calls avoided).
 *  - `SchemeService.list()` → `GET /schemes` (no filters) → every scheme,
 *    grouped client-side by `departmentSlug` for a count + ₹ total per dept.
 *    Same aggregation shape the public /workforce page and department-detail
 *    page already do per-department; this tab just does it for all of them
 *    at once, entirely client-side (no new endpoint).
 */
@Component({
  selector: 'app-department-portal-financials',
  standalone: true,
  changeDetection: ChangeDetectionStrategy.OnPush,
  imports: [
    RouterLink, DecimalPipe, BarListComponent, EmptyStateComponent, SkeletonComponent, HlmBadge, HlmButton, DataTableComponent,
    DataTableCellDirective, InputDirective, NoticeComponent, DashboardPageComponent, PageHeaderComponent, PanelComponent, StatTileComponent,
  ],
  template: `
    <ui-dashboard-page>
      <ui-page-header class="db-head" [level]="2" [title]="i18n.t('Financials')"
        [description]="scoped() ? i18n.t('Per-department allocation, capital/revenue split, spend and scheme totals — from the public budget & schemes datasets. No figures are entered or estimated here.') : ''">
        @if (scoped() && fiscalYear()) { <span meta hlmBadge variant="outline" class="fn-fy">{{ fiscalYear() }}</span> }
      </ui-page-header>

      @if (!scoped() && !assignmentsLoading()) {
        <ui-empty-state
          title="Not an HR Management assignment"
          message="The cross-department financial roll-up is for HR Management officials. Nothing to show here for your account.">
        </ui-empty-state>
      } @else if (loading()) {
        <ui-skeleton class="fn-skel" />
      } @else if (loadError()) {
        <ui-notice tone="critical">{{ loadError() }}</ui-notice>
      } @else {
        <!-- ===== State establishment (clearly state-level, never per-dept) ===== -->
        <ui-panel [title]="i18n.t('State establishment')">
          <span actions hlmBadge variant="civic">{{ i18n.t('state-level') }}</span>
          @if (state(); as s) {
            <div class="db-kpis" role="list" [attr.aria-label]="i18n.t('State establishment')">
              <ui-stat-tile role="listitem" wrap [value]="formatCr(s.salaries)" [label]="i18n.t('Salaries')" />
              <ui-stat-tile role="listitem" wrap [value]="formatCr(s.pensions)" [label]="i18n.t('Pensions')" />
              <ui-stat-tile role="listitem" wrap [value]="formatCr(s.interestPayments)" [label]="i18n.t('Interest payments')" />
              <ui-stat-tile role="listitem" wrap [value]="formatCr(s.subsidies)" [label]="i18n.t('Subsidies')" />
            </div>
            @if (s.sourceUrl) {
              <a hlmBtn variant="link" size="xs" class="fn-source" [href]="s.sourceUrl" target="_blank" rel="noopener noreferrer">{{ i18n.t('Source') }} ↗</a>
            }
          } @else {
            <p class="fn-muted">{{ i18n.t('State establishment figures are not available yet.') }}</p>
          }
          <ui-notice tone="muted" [title]="i18n.t('Per-department payroll: not available.')">
            {{ i18n.t('Per-department payroll/establishment spend is not available — only budget allocation & spend are tracked at department level; staff payroll exists only as a state-level aggregate.') }}
          </ui-notice>
        </ui-panel>

        <div class="db-kpis" role="list" [attr.aria-label]="i18n.t('Financials')">
          <ui-stat-tile role="listitem" wrap [value]="formatCr(totalAllocated())" [label]="i18n.t('Total allocation (all departments)')" />
          <ui-stat-tile role="listitem" wrap [value]="formatCr(totalSchemeValue())" [label]="i18n.t('Annual scheme allocation')" />
          <ui-stat-tile role="listitem" wrap [value]="totalSchemeCount()" [label]="i18n.t('Schemes tracked')" />
          <ui-stat-tile role="listitem" wrap [value]="rows().length" [label]="i18n.t('Departments tracked')" />
        </div>

        <ui-panel [title]="i18n.t('Top departments by allocation')" [count]="i18n.t('top') + ' ' + barRows().length">
          <app-bar-list [rows]="barRows()" colorVar="--brand" />
        </ui-panel>

        <ui-panel plain [title]="i18n.t('Department financial roll-up')" [count]="filtered().length">
          <ng-container actions>
            <input hlmInput class="fn-search" type="search"
              [attr.placeholder]="i18n.t('Filter by department…')"
              [attr.aria-label]="i18n.t('Filter departments by name')"
              (input)="query.set($any($event.target).value)" />
            <a hlmBtn variant="link" size="sm" routerLink="/budget">{{ i18n.t('View full public budget') }} →</a>
          </ng-container>
          <ui-data-table [columns]="columns()" [rows]="filtered()" [rowKey]="rowKey" [pageSize]="25" [pageSizes]="[25, 50, 100]"
            [caption]="i18n.t('Department financial roll-up')" [emptyText]="i18n.t('No departments match your filter.')"
            [sort]="{ key: 'allocated', dir: 'desc' }">
            <ng-template uiCell="name" let-row><a class="fn-link" [routerLink]="['/departments', row.slug]">{{ row.name }}</a></ng-template>
            <ng-template uiCell="allocated" let-row><strong class="fn-strong">{{ formatCr(row.allocated) }}</strong></ng-template>
            <ng-template uiCell="split" let-row><span class="fn-split">{{ formatCr(row.allocatedCapital) }} {{ i18n.t('capital') }} · {{ formatCr(row.allocatedRevenue) }} {{ i18n.t('revenue') }}</span></ng-template>
            <ng-template uiCell="utilisation" let-row>{{ row.utilisation | number: '1.0-1' }}%</ng-template>
            <ng-template uiCell="schemeTotal" let-row>
              @if (row.schemeCount) {
                {{ row.schemeCount }} · {{ formatCr(row.schemeTotal) }}
              } @else {
                <span class="fn-na">{{ i18n.t('none') }}</span>
              }
            </ng-template>
          </ui-data-table>
        </ui-panel>
      }
    </ui-dashboard-page>
  `,
  styles: [
    `
      .page-head { padding: 0 0 var(--ds-space-md); }
      .fn-fy { margin-top: var(--ds-space-2xs); }
      .fn-muted { color: var(--text-secondary); font-size: var(--ds-text-body); margin: 0; }
      .fn-skel { display: block; height: 12rem; }
      .fn-tiles { display: grid; gap: var(--ds-space-xs); grid-template-columns: repeat(auto-fit, minmax(min(9.5rem, 100%), 1fr)); }
      @media (max-width: 30rem) { .fn-tiles { grid-template-columns: 1fr 1fr; } }
      .fn-source { align-self: flex-start; padding-inline: 0; }
      .fn-search { width: min(14rem, 100%); }
      .fn-link { color: var(--text-primary); font-weight: 600; text-decoration: none; }
      .fn-link:hover { color: var(--text-brand); text-decoration: underline; }
      .fn-strong { color: var(--text-primary); }
      .fn-split { font-size: var(--ds-text-meta); color: var(--text-muted); }
      .fn-na { color: var(--text-muted); font-style: italic; }
    `,
  ],
})
export class DepartmentPortalFinancialsComponent implements OnInit {
  readonly i18n = inject(I18nService);
  private readonly official = inject(OfficialService);
  private readonly budgetApi = inject(BudgetService);
  private readonly schemeApi = inject(SchemeService);
  private readonly cdr = inject(ChangeDetectorRef);

  /** Whether the signed-in official holds an hr-management assignment — the
   *  nav already hides this tab otherwise, but a direct link degrades to an
   *  explanatory empty state rather than a blank page. */
  readonly scoped = signal(false);
  readonly assignmentsLoading = signal(true);

  readonly budgetLoading = signal(true);
  readonly schemesLoading = signal(true);
  readonly loading = computed(() => this.budgetLoading() || this.schemesLoading());
  readonly loadError = signal('');

  readonly fiscalYear = signal('');
  readonly state = signal<StateBudget | null>(null);
  readonly departments = signal<DepartmentBudget[]>([]);
  readonly schemes = signal<Scheme[]>([]);

  readonly query = signal('');
  readonly rowKey = (r: DeptFinancialRow) => r.slug;
  readonly columns = computed<DataTableColumn<DeptFinancialRow>[]>(() => [
    { key: 'name', header: this.i18n.t('Department'), sortable: true },
    { key: 'allocated', header: this.i18n.t('Allocation'), sortable: true, align: 'end' },
    { key: 'split', header: this.i18n.t('Capital / revenue split'), align: 'end' },
    { key: 'utilisation', header: this.i18n.t('Spent'), sortable: true, align: 'end' },
    { key: 'schemeTotal', header: this.i18n.t('Schemes'), sortable: true, align: 'end' },
  ]);

  /** Every scheme, grouped by department; only annual allocations are additive. */
  private readonly schemesByDept = computed(() => {
    const map = new Map<string, { count: number; total: number }>();
    for (const s of this.schemes()) {
      const cur = map.get(s.departmentSlug) ?? { count: 0, total: 0 };
      cur.count += 1;
      if (!s.amountType || s.amountType === 'annual_allocation') cur.total += s.allocation;
      map.set(s.departmentSlug, cur);
    }
    return map;
  });

  readonly rows = computed<DeptFinancialRow[]>(() => {
    const schemesByDept = this.schemesByDept();
    return this.departments().map((d) => {
      const s = schemesByDept.get(d.departmentSlug);
      return {
        slug: d.departmentSlug,
        name: d.departmentName,
        sector: d.sector,
        allocatedRevenue: d.allocatedRevenue,
        allocatedCapital: d.allocatedCapital,
        allocated: d.allocated,
        spentToDate: d.spentToDate,
        utilisation: d.utilisation,
        schemeCount: s?.count ?? 0,
        schemeTotal: s?.total ?? 0,
      };
    });
  });

  readonly filtered = computed(() => {
    const needle = this.query().trim().toLowerCase();
    return needle ? this.rows().filter((r) => r.name.toLowerCase().includes(needle)) : this.rows();
  });

  readonly totalAllocated = computed(() => this.rows().reduce((sum, r) => sum + r.allocated, 0));
  readonly totalSchemeValue = computed(() => this.rows().reduce((sum, r) => sum + r.schemeTotal, 0));
  readonly totalSchemeCount = computed(() => this.rows().reduce((sum, r) => sum + r.schemeCount, 0));

  readonly barRows = computed<BarListRow[]>(() =>
    [...this.rows()]
      .sort((a, b) => b.allocated - a.allocated)
      .slice(0, TOP_N_BARS)
      .filter((r) => r.allocated > 0)
      .map((r) => ({ label: r.name, count: r.allocated }))
  );

  ngOnInit(): void {
    this.official.myAssignments().subscribe({
      next: (r) => {
        const assignments = r.assignments ?? [];
        this.scoped.set(assignments.some((a) => a.departmentSlug === 'hr-management'));
        this.assignmentsLoading.set(false);
        this.cdr.markForCheck();
      },
      error: () => {
        this.assignmentsLoading.set(false);
        this.cdr.markForCheck();
      },
    });

    this.budgetApi.overview().subscribe({
      next: (overview) => {
        this.fiscalYear.set(overview.fiscalYear);
        this.state.set(overview.state);
        this.departments.set(overview.departments ?? []);
        this.budgetLoading.set(false);
        this.cdr.markForCheck();
      },
      error: () => {
        this.budgetLoading.set(false);
        this.loadError.set(this.i18n.t('Could not load department budget data. Try again later.'));
        this.cdr.markForCheck();
      },
    });

    this.schemeApi.list().subscribe({
      next: (schemes) => {
        this.schemes.set(schemes);
        this.schemesLoading.set(false);
        this.cdr.markForCheck();
      },
      error: () => {
        // Non-fatal — the roll-up still shows allocation/spend without scheme
        // totals rather than blocking the whole tab.
        this.schemesLoading.set(false);
        this.cdr.markForCheck();
      },
    });
  }

  formatCr(v: number | null | undefined): string {
    if (v == null) return '—';
    if (Math.abs(v) >= 100000) return '₹' + (v / 100000).toFixed(2) + ' L cr';
    return '₹' + Math.round(v).toLocaleString('en-IN') + ' cr';
  }
}
