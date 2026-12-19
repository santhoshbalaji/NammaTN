import { ChangeDetectionStrategy, ChangeDetectorRef, Component, OnInit, computed, effect, inject, signal, untracked } from '@angular/core';
import { LucideX } from '@lucide/angular';
import { HlmBadge } from '@spartan-ng/helm/badge';
import { HlmButton } from '@spartan-ng/helm/button';
import { HlmSkeleton } from '@spartan-ng/helm/skeleton';
import { AsyncComponent, type AsyncState } from '../../ui/async.component';
import { ListCardComponent } from '../../ui/list-card.component';
import { pageSlice, urlListState } from '../../ui/list-query';
import { PageHeaderComponent } from '../../ui/page-header.component';
import { DashboardPageComponent } from '../../ui/dashboard/dashboard-page.component';
import { injectDashboardI18n } from '../../ui/dashboard/dashboard.i18n';
import { SourceNoteComponent } from '../../ui/dashboard/source-note.component';
import { PanelComponent } from '../../ui/panel.component';
import { PagerComponent } from '../../ui/pager.component';
import { StatTileComponent } from '../../ui/stat-tile.component';
import { DepartmentService } from '../../core/departments/department.service';
import { Department, DepartmentWorkforce } from '../../core/departments/department.models';
import { AISOfficerService } from '../../core/ais-officers/ais-officer.service';
import { AISOfficer } from '../../core/ais-officers/ais-officer.models';
import { OfficerAssignment } from '../../core/ais-officers/officer-assignment.models';
import { BudgetService } from '../../core/budget/budget.service';
import { DepartmentBudget } from '../../core/budget/budget.models';
import { SchemeService } from '../../core/schemes/scheme.service';
import { Scheme } from '../../core/schemes/scheme.models';
import { OrgTreeComponent } from '../../shared/org-tree/org-tree.component';
import { DepartmentWorkforceComponent } from '../../shared/department-workforce/department-workforce.component';
import { ComboboxComponent, ComboboxOption } from '../../ui/combobox.component';

/**
 * Public /workforce transparency page (H3, docs/nrd-hrm-departmental-portals.md
 * §4.3) — the HR Management public "window": a state-wide AIS roll-up, a
 * department picker, then that department's staff strength (X2), key-post
 * eligibility (X3), org tree and financials/schemes. Every read below reuses
 * an already-shipped public endpoint (DepartmentService, AISOfficerService,
 * BudgetService, SchemeService) — no new backend surface, no duplicated
 * fetch/aggregation logic.
 *
 * Honesty guardrails (§7), same wording as the department-detail page:
 * AIS counts are "as mapped from postings" (may undercount free-text-only
 * postings); state/subordinate cadre is shown only where curated, otherwise
 * an explicit "not yet available"; there is no per-department payroll figure
 * anywhere in the platform — this page never claims one.
 */
const SCHEME_SIZES = [10, 25, 50] as const;

@Component({
  selector: 'app-workforce',
  imports: [
    OrgTreeComponent, DepartmentWorkforceComponent, ComboboxComponent, DashboardPageComponent, PageHeaderComponent, StatTileComponent,
    AsyncComponent, ListCardComponent, PagerComponent, PanelComponent, SourceNoteComponent, HlmBadge, HlmButton,
    HlmSkeleton, LucideX,
  ],
  template: `
    <ui-dashboard-page>
      <ui-page-header class="db-head"
        [title]="i18n.t('Government workforce')"
        [subtitle]="i18n.lang() === 'ta' ? '' : 'அரசு பணியாளர்கள்'"
        [description]="i18n.t('AIS cadre counts, state establishment & key-post eligibility, by department')">
        <ui-source-note meta [coverage]="i18n.t('AIS counts as mapped from postings currently on the platform; may undercount officers linked only by free-text posting.')" />
        <!-- The department is the page's context control (header action, like the FY select elsewhere). -->
        <div actions class="db-context wf-picker">
          <label for="wf-dept-picker">{{ i18n.t('Department') }}</label>
          <ui-combobox
            inputId="wf-dept-picker"
            name="department"
            [options]="deptOptions()"
            [placeholder]="i18n.t('Type a department name…')"
            [value]="query()"
            (valueChange)="query.set($event)"
            (picked)="onPick($event)"
          />
          @if (selected()) {
            <button hlmBtn variant="ghost" size="xs" type="button" (click)="clearSelection()" [attr.aria-label]="i18n.t('Clear selection')">
              <svg lucideX class="h-3.5 w-3.5" aria-hidden="true"></svg> {{ i18n.t('Clear') }}
            </button>
          }
        </div>
      </ui-page-header>

      <!-- ===== KPI strip: statewide AIS cadre (no colour — none of these is a status) ===== -->
      <div class="db-kpis" role="list" [attr.aria-label]="i18n.t('Statewide AIS cadre')">
        <ui-stat-tile role="listitem" wrap [loading]="rollupLoading()" [value]="rollupTotal()" [label]="i18n.t('Total AIS cadre')" />
        <ui-stat-tile role="listitem" wrap [loading]="rollupLoading()" [value]="rollupByService()['IAS']" label="IAS" />
        <ui-stat-tile role="listitem" wrap [loading]="rollupLoading()" [value]="rollupByService()['IPS']" label="IPS" />
        <ui-stat-tile role="listitem" wrap [loading]="rollupLoading()" [value]="rollupByService()['IFS']" label="IFS" />
        <ui-stat-tile role="listitem" wrap [loading]="!catalog().length" [value]="departmentCount()" [label]="i18n.t('Departments')" />
      </div>

      @if (selectedSlug(); as slug) {
        <!-- ===== Staff strength + key-post eligibility (X2/X3) ===== -->
        @if (workforceLoading()) {
          <ui-panel [level]="2" [title]="i18n.t('Staff strength')">
            <div hlmSkeleton class="wf-skel"></div>
          </ui-panel>
        } @else {
          <app-department-workforce [workforce]="workforce()" />
        }

        <!-- ===== Staff & officers (org tree) ===== -->
        <ui-panel [level]="2" [title]="i18n.t('Staff & officers')">
          @if (deptLoading()) {
            <div hlmSkeleton class="wf-skel"></div>
          } @else if (department(); as d) {
            @if (d.head) {
              <div class="wf-hod">
                <span class="wf-hod-label">{{ i18n.t('Head of Department') }}</span>
                <span class="wf-hod-name">{{ d.head.name }}</span>
                @if (d.head.designation) { <span class="wf-hod-meta">{{ d.head.designation }}</span> }
              </div>
            }
            @if (d.org?.length) {
              <app-org-tree [org]="d.org!" [assignments]="assignments()" />
            } @else {
              <p class="wf-muted">{{ i18n.t("The organisation structure for this department hasn't been added yet.") }}</p>
            }
          } @else {
            <p class="wf-muted">{{ i18n.t('Department information is not available right now.') }}</p>
          }
        </ui-panel>

        <!-- ===== Financials ===== -->
        <ui-panel [level]="2" [title]="i18n.t('Department financials')">
          @if (budget(); as b) { <span actions hlmBadge variant="secondary">{{ b.fiscalYear }}</span> }
          @if (budgetLoading()) {
            <div hlmSkeleton class="wf-skel"></div>
          } @else if (budget(); as b) {
            <div class="db-kpis" role="list" [attr.aria-label]="i18n.t('Department financials')">
              <ui-stat-tile role="listitem" wrap [value]="formatCr(b.allocatedRevenue)" [label]="i18n.t('Allocated (revenue)')" />
              <ui-stat-tile role="listitem" wrap [value]="formatCr(b.allocatedCapital)" [label]="i18n.t('Allocated (capital)')" />
              <ui-stat-tile role="listitem" wrap [value]="formatCr(b.allocated)" [label]="i18n.t('Total allocated')" />
              <ui-stat-tile role="listitem" wrap [value]="formatCr(b.spentToDate)" [label]="i18n.t('Spent to date')" />
            </div>
          } @else {
            <p class="wf-muted">{{ i18n.t('Financials for this department are not available yet.') }}</p>
          }
          @if (!budgetLoading() && budget(); as b) {
            <ui-source-note foot compact [sources]="b.sourceUrl ? [{ label: i18n.t('Source'), href: b.sourceUrl }] : []"
              [coverage]="i18n.t('Per-department payroll/establishment spend is not available — only budget allocation & spend are tracked at department level; staff payroll exists only as a state-level aggregate.')" />
          }
        </ui-panel>

        <!-- ===== Schemes ===== -->
        <ui-panel plain [level]="2" [title]="i18n.t('Schemes')" [count]="schemes().length || null">
          <ui-async [state]="schemesState()" skeleton="cards" [skeletonRows]="2" [emptyText]="i18n.t('No schemes recorded for this department yet.')">
            <ul class="wf-list">
              @for (s of schemeView().items; track s.id) {
                <li>
                  <ui-list-card dense [title]="s.name" [trailing]="formatCr(s.allocation)">
                    @if (s.description) { <p class="wf-desc">{{ s.description }}</p> }
                    <ng-container badges>
                      <span hlmBadge [variant]="s.status === 'new' ? 'brand' : 'secondary'">{{ s.status === 'new' ? i18n.t('New') : i18n.t('On-going') }}</span>
                    </ng-container>
                    <ng-container meta><span>{{ s.sector }}</span></ng-container>
                  </ui-list-card>
                </li>
              }
            </ul>
            @if (schemeView().pageCount > 1 || schemeList.pageSize() !== schemeSizes[0]) {
              <ui-pager class="wf-pager" [page]="schemeView().page" [hasMore]="schemeView().page < schemeView().pageCount"
                [lastPage]="schemeView().pageCount" [pageSize]="schemeList.pageSize()" [pageSizes]="schemeSizes"
                [sizeLabel]="i18n.t('Schemes per page')"
                (first)="schemeList.go(1)" (prev)="schemeList.go(schemeView().page - 1)" (next)="schemeList.go(schemeView().page + 1)"
                (last)="schemeList.go(schemeView().pageCount)" (pageSizeChange)="schemeList.setPageSize($event)" />
            }
          </ui-async>
        </ui-panel>
      } @else {
        <!-- A compact hint, not the old full-height empty state: the picker is in the header. -->
        <ui-panel [level]="2" [title]="i18n.t('Pick a department')">
          <p class="wf-muted">{{ i18n.t('Search for a department above to see its staff strength, key-post eligibility, org tree, financials and schemes.') }}</p>
        </ui-panel>
      }
    </ui-dashboard-page>
  `,
  styles: [`
    /* The department combobox as the header's context control. */
    .wf-picker { flex-wrap: wrap; }
    .wf-picker ui-combobox { display: block; width: min(20rem, 100%); }
    .wf-muted { margin: 0; font-size: var(--ds-text-body); color: var(--text-muted); }
    .wf-skel { height: 3.4rem; border-radius: var(--ds-radius-md); }


    .wf-hod {
      display: flex; flex-wrap: wrap; align-items: baseline; gap: var(--ds-space-xs); padding: var(--ds-space-xs) var(--ds-space-sm);
      border: 1px solid var(--border-default); border-radius: var(--ds-radius-md); background: var(--surface-muted);
    }
    .wf-hod-label { font-size: var(--ds-text-micro); font-weight: 700; text-transform: uppercase; letter-spacing: 0.04em; color: var(--text-muted); }
    .wf-hod-name { font-size: var(--ds-text-label); font-weight: 700; color: var(--text-primary); }
    .wf-hod-meta { font-size: var(--ds-text-meta); color: var(--text-secondary); }

    .wf-list { list-style: none; margin: 0; padding: 0; display: flex; flex-direction: column; gap: var(--ds-space-xs); }
    .wf-desc { margin: 0 0 var(--ds-space-2xs); font-size: var(--ds-text-label); line-height: var(--ds-text-label-leading); color: var(--text-secondary); }
    .wf-pager { margin-top: var(--ds-space-xs); }
  `],
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class WorkforceComponent implements OnInit {
  readonly i18n = injectDashboardI18n();
  private readonly deptService = inject(DepartmentService);
  private readonly ais = inject(AISOfficerService);
  private readonly budgetService = inject(BudgetService);
  private readonly schemeService = inject(SchemeService);
  private readonly cdr = inject(ChangeDetectorRef);

  // ---- Landing roll-up: statewide AIS cadre (client-side sum of the public roster) ----
  readonly rollupLoading = signal(true);
  readonly allOfficers = signal<AISOfficer[]>([]);
  readonly rollupTotal = computed(() => this.allOfficers().length);
  readonly rollupByService = computed<Record<string, number>>(() => {
    const totals: Record<string, number> = { IAS: 0, IPS: 0, IFS: 0 };
    for (const o of this.allOfficers()) {
      if (o.service in totals) totals[o.service]++;
    }
    return totals;
  });

  // ---- Department picker ----
  readonly catalog = signal<Department[]>([]);
  readonly departmentCount = computed(() => this.catalog().length);
  readonly deptOptions = computed<ComboboxOption[]>(() =>
    this.catalog().map((d) => ({ value: d.name, hint: d.category }))
  );
  readonly query = signal('');
  /** The picked department lives in the URL (`/workforce?dept=revenue`) so it
   *  can be linked and survives refresh / Back; schemes page on `?page=&size=`. */
  readonly schemeSizes = SCHEME_SIZES;
  readonly schemeList = urlListState({ dept: '' }, { pageSize: SCHEME_SIZES[0], pageSizes: SCHEME_SIZES });
  readonly selectedSlug = computed(() => {
    const slug = this.schemeList.get('dept');
    if (!slug) return null;
    // An unknown ?dept= (stale link) falls back to the picker once the catalog is in.
    const catalog = this.catalog();
    return catalog.length && !catalog.some((d) => d.id === slug) ? null : slug;
  });
  readonly selected = computed(() => this.catalog().find((d) => d.id === this.selectedSlug()) ?? null);

  // ---- Per-department: full org tree (lazy-loaded once, cached across picks) ----
  private allDepartmentsLoaded = false;
  readonly allDepartments = signal<Department[]>([]);
  readonly assignments = signal<OfficerAssignment[]>([]);
  readonly deptLoading = signal(false);
  readonly department = computed(() => this.allDepartments().find((d) => d.id === this.selectedSlug()) ?? null);

  // ---- Per-department: staff strength + eligibility (X2/X3) ----
  readonly workforceLoading = signal(false);
  readonly workforce = signal<DepartmentWorkforce | null>(null);

  // ---- Per-department: financials ----
  readonly budgetLoading = signal(false);
  readonly budget = signal<DepartmentBudget | null>(null);

  // ---- Per-department: schemes ----
  readonly schemesLoading = signal(false);
  readonly schemes = signal<Scheme[]>([]);
  readonly schemeView = computed(() => pageSlice(this.schemes(), this.schemeList.page(), this.schemeList.pageSize()));
  readonly schemesState = computed<AsyncState>(() => this.schemesLoading() ? 'loading' : this.schemes().length ? 'ready' : 'empty');

  constructor() {
    // Load the department whenever the URL's ?dept= changes (pick, deep link, Back).
    effect(() => {
      const slug = this.selectedSlug();
      if (slug) untracked(() => this.loadDepartment(slug));
    });
    // Show the picked department's name in the combobox once the catalog is in.
    effect(() => {
      const d = this.selected();
      if (d) untracked(() => { if (!this.query()) this.query.set(d.name); });
    });
  }

  ngOnInit(): void {
    this.ais.list().subscribe({
      next: (officers) => {
        this.allOfficers.set(officers);
        this.rollupLoading.set(false);
        this.cdr.markForCheck();
      },
      error: () => {
        this.rollupLoading.set(false);
        this.cdr.markForCheck();
      },
    });
    this.ais.assignments().subscribe({ next: (a) => this.assignments.set(a), error: () => {} });

    this.deptService.catalog().subscribe({
      next: (list) => {
        this.catalog.set(list);
        this.cdr.markForCheck();
      },
      error: () => {},
    });
  }

  onPick(option: ComboboxOption): void {
    const dept = this.catalog().find((d) => d.name === option.value);
    if (!dept) return;
    this.schemeList.setFilters({ dept: dept.id });
  }

  clearSelection(): void {
    this.schemeList.clear();
    this.query.set('');
  }

  private loadDepartment(slug: string): void {
    this.workforceLoading.set(true);
    this.workforce.set(null);
    this.deptService.workforce(slug).subscribe({
      next: (wf) => {
        this.workforce.set(wf);
        this.workforceLoading.set(false);
        this.cdr.markForCheck();
      },
      error: () => {
        this.workforceLoading.set(false);
        this.cdr.markForCheck();
      },
    });

    if (!this.allDepartmentsLoaded) {
      this.allDepartmentsLoaded = true;
      this.deptLoading.set(true);
      this.deptService.departments().subscribe({
        next: (list) => {
          this.allDepartments.set(list);
          this.deptLoading.set(false);
          this.cdr.markForCheck();
        },
        error: () => {
          // Public org tree fetch failed (unlikely — it's a public read) — fall
          // back to just this department's PII-safe catalog metadata so the
          // page still shows a name/head instead of a dead "not available".
          this.deptService.catalogItem(slug).subscribe({
            next: (d) => {
              this.allDepartments.set([d]);
              this.deptLoading.set(false);
              this.cdr.markForCheck();
            },
            error: () => {
              this.deptLoading.set(false);
              this.cdr.markForCheck();
            },
          });
        },
      });
    }

    this.budgetLoading.set(true);
    this.budgetService.department(slug).subscribe({
      next: (b) => {
        this.budget.set(b);
        this.budgetLoading.set(false);
        this.cdr.markForCheck();
      },
      error: () => {
        this.budget.set(null);
        this.budgetLoading.set(false);
        this.cdr.markForCheck();
      },
    });

    this.schemesLoading.set(true);
    this.schemeService.list(undefined, slug).subscribe({
      next: (s) => {
        this.schemes.set(s);
        this.schemesLoading.set(false);
        this.cdr.markForCheck();
      },
      error: () => {
        this.schemes.set([]);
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
