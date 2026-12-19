import { ChangeDetectionStrategy, ChangeDetectorRef, Component, OnInit, computed, inject, signal } from '@angular/core';
import { FormsModule } from '@angular/forms';
import { AuthService } from '../../core/auth/auth.service';
import { OfficialService } from '../../core/official/official.service';
import { OfficialAssignment } from '../../core/official/official.models';
import { DepartmentService } from '../../core/departments/department.service';
import { Department } from '../../core/departments/department.models';
import { ActingDepartmentService } from '../../core/portal/acting-department.service';
import { BudgetService } from '../../core/budget/budget.service';
import { DepartmentBudget, QuarterEntry } from '../../core/budget/budget.models';
import { I18nService } from '../../core/i18n/i18n.service';
import { ComboboxComponent, ComboboxOption } from '../../ui/combobox.component';
import { EmptyStateComponent } from '../../ui/empty-state.component';
import { SkeletonComponent } from '../../ui/skeleton.component';
import { ButtonComponent } from '../../ui/button.component';
import { InputDirective } from '../../ui/input.directive';
import { SelectDirective } from '../../ui/select.directive';
import { HlmBadge } from '@spartan-ng/helm/badge';
import { HlmButton } from '@spartan-ng/helm/button';
import { HlmLabel } from '@spartan-ng/helm/label';
import { HlmTableImports } from '@spartan-ng/helm/table';
import { NoticeComponent } from '../../ui/notice.component';
import { UiActionsCell } from '../../ui/editable-table';
import { DashboardPageComponent } from '../../ui/dashboard/dashboard-page.component';
import { PageHeaderComponent } from '../../ui/page-header.component';
import { PanelComponent } from '../../ui/panel.component';
import { ToastService } from '../../ui/toast.service';

/** One editable quarter row. Amounts are strings so native number inputs edit
 *  naturally; `outstanding` is the live running debt balance (read-only). */
interface QuarterRow {
  quarter: number;
  income: string;
  expenditure: string;
  debtRaised: string;
  debtRepaid: string;
  outstanding: number;
  editing: boolean;
  saving: boolean;
  error: string;
}

/**
 * Financials tab on the Department Portal — a department reports its own
 * actuals against the allocation the Finance Department sets. It writes to the
 * *department-scoped* budget endpoints (`PUT /budget/departments/{slug}/
 * actuals | opening-debt | quarters/{q}`), which the backend gates with
 * `CanManageDepartment` (an assignment to that department, or admin). Those are
 * the very same `budget_departments` / `budget_quarters` rows the Finance
 * Portal reads, so anything saved here tallies straight into Finance — and the
 * allocation Finance sets flows back down here, shown read-only.
 *
 * Scope: the admin's acting-as department (`?department=`), else the
 * department(s) the caller leads (a picker appears for admins / multi-lead).
 * Allocation is never editable here by design (§ decision: Finance owns it).
 */
@Component({
  selector: 'app-department-portal-my-financials',
  standalone: true,
  changeDetection: ChangeDetectionStrategy.OnPush,
  imports: [
    FormsModule, ComboboxComponent, EmptyStateComponent, SkeletonComponent, ButtonComponent, InputDirective, SelectDirective,
    HlmBadge, HlmButton, HlmLabel, HlmTableImports, NoticeComponent, DashboardPageComponent, UiActionsCell, PageHeaderComponent, PanelComponent,
  ],
  template: `
    <ui-dashboard-page>
      <ui-page-header class="db-head" [level]="2" [title]="i18n.t('Financials')"
        [description]="i18n.t('Report your department’s actual spend and quarterly income, expenditure and debt against the allocation set by Finance. These figures tally directly into the Finance Portal.')">
        <div actions class="head-controls">
          @if (deptOptions().length > 1) {
            <div class="ctl">
              <label hlmLabel for="finDept">{{ i18n.t('Department') }}</label>
              <ui-combobox inputId="finDept" [options]="deptOptions()" [value]="selectedDeptName()" (valueChange)="onDeptChange($event)" [placeholder]="i18n.t('Pick a department')" />
            </div>
          }
          @if (years().length) {
            <div class="ctl">
              <label hlmLabel for="finYear">{{ i18n.t('Financial year') }}</label>
              <select hlmSelect id="finYear" [value]="year()" (change)="onYearChange($any($event.target).value)">
                @for (y of years(); track y) { <option [value]="y">{{ y }}</option> }
              </select>
            </div>
          }
        </div>
      </ui-page-header>

      @if (loading()) {
        <ui-skeleton class="skel" />
      } @else if (!deptSlug()) {
        <ui-empty-state
          title="No department to manage"
          message="Financials editing is for a department’s own leads, or an admin acting on a department. Your account has neither here.">
        </ui-empty-state>
      } @else if (dept(); as d) {
        <ui-notice>{{ i18n.t('Allocation flows down from the Finance Department; the actuals and quarterly figures you enter here flow up into the Finance Portal.') }}</ui-notice>

        <div class="cards">
          <!-- Allocation — read-only (Finance owns it) -->
          <ui-panel [title]="i18n.t('Allocation')">
            <span actions hlmBadge variant="civic">{{ i18n.t('set by Finance') }}</span>
            <dl class="rows">
              <div><dt>{{ i18n.t('Demand no.') }}</dt><dd>{{ d.demandNo ?? '—' }}</dd></div>
              <div><dt>{{ i18n.t('Revenue') }}</dt><dd>{{ formatCr(d.allocatedRevenue) }}</dd></div>
              <div><dt>{{ i18n.t('Capital') }}</dt><dd>{{ formatCr(d.allocatedCapital) }}</dd></div>
              <div class="tot"><dt>{{ i18n.t('Total allocation') }}</dt><dd>{{ formatCr(d.allocated) }}</dd></div>
            </dl>
            <p class="hint">{{ i18n.t('Read-only here — the Finance Department owns allocation.') }}</p>
          </ui-panel>

          <!-- Actuals — editable -->
          <ui-panel [title]="i18n.t('Actuals')">
            <span actions hlmBadge variant="resolved">{{ i18n.t('editable') }}</span>
            <dl class="rows">
              <div><dt><label hlmLabel for="revEst">{{ i18n.t('Revised estimate') }}</label></dt><dd><input id="revEst" type="number" min="0" hlmInput class="num-in" [(ngModel)]="revisedEstimate" name="revEst" /></dd></div>
              <div><dt>{{ i18n.t('Spent to date') }}</dt><dd>{{ formatCr(d.spentToDate) }}</dd></div>
              <div class="tot"><dt>{{ i18n.t('Utilisation') }}</dt><dd class="good">{{ utilisation() }}%</dd></div>
            </dl>
            <p class="hint">{{ i18n.t('Spent to date is summed from the quarterly expenditure you enter below.') }}</p>
            @if (actualsError()) { <ui-notice tone="critical" live>{{ actualsError() }}</ui-notice> }
            <div class="acts">
              <ui-button type="button" [loading]="actualsSaving()" [disabled]="actualsSaving()" (click)="saveActuals()">{{ actualsSaving() ? i18n.t('Saving…') : i18n.t('Save revised estimate') }}</ui-button>
            </div>
          </ui-panel>

          <!-- Debt — editable opening; closing computed -->
          <ui-panel [title]="i18n.t('Debt position')">
            <span actions hlmBadge variant="resolved">{{ i18n.t('editable') }}</span>
            <dl class="rows">
              <div><dt><label hlmLabel for="openDebt">{{ i18n.t('Opening debt') }}</label></dt><dd><input id="openDebt" type="number" min="0" hlmInput class="num-in" [(ngModel)]="openingDebt" name="openDebt" /></dd></div>
              <div><dt>{{ i18n.t('Net borrowing (year to date)') }}</dt><dd>{{ signed(netBorrowing()) }}</dd></div>
              <div class="tot"><dt>{{ i18n.t('Closing (computed)') }}</dt><dd>{{ formatCr(closingDebt()) }}</dd></div>
            </dl>
            @if (debtError()) { <ui-notice tone="critical" live>{{ debtError() }}</ui-notice> }
            <div class="acts">
              <ui-button type="button" [loading]="debtSaving()" [disabled]="debtSaving()" (click)="saveOpeningDebt()">{{ debtSaving() ? i18n.t('Saving…') : i18n.t('Save opening debt') }}</ui-button>
            </div>
          </ui-panel>
        </div>

        <!-- Quarterly ledger -->
        <ui-panel [title]="i18n.t('Quarterly ledger')" [description]="i18n.t('₹ crore · running outstanding debt')">
          <div hlmTableContainer class="tbl-wrap">
            <table hlmTable class="grid">
              <caption class="sr-only">{{ i18n.t('Quarterly ledger') }}</caption>
              <thead hlmTHead>
                <tr hlmTr>
                  <th hlmTh scope="col">{{ i18n.t('Quarter') }}</th>
                  <th hlmTh scope="col" class="r">{{ i18n.t('Income') }}</th>
                  <th hlmTh scope="col" class="r">{{ i18n.t('Expenditure') }}</th>
                  <th hlmTh scope="col" class="r">{{ i18n.t('Debt raised') }}</th>
                  <th hlmTh scope="col" class="r">{{ i18n.t('Debt repaid') }}</th>
                  <th hlmTh scope="col" class="r">{{ i18n.t('Outstanding') }}</th>
                  <th hlmTh uiActionsCell scope="col"><span class="sr-only">{{ i18n.t('Actions') }}</span></th>
                </tr>
              </thead>
              <tbody hlmTBody>
                @for (row of rows(); track row.quarter) {
                  <tr hlmTr [class.editing]="row.editing">
                    <th hlmTh scope="row" class="q">{{ quarterLabel(row.quarter) }}</th>
                    @if (row.editing) {
                      <td hlmTd class="r"><input type="number" min="0" hlmInput class="cell-in" [(ngModel)]="row.income" name="q{{row.quarter}}inc" (ngModelChange)="recompute()" [attr.aria-label]="i18n.t('Income')" /></td>
                      <td hlmTd class="r"><input type="number" min="0" hlmInput class="cell-in" [(ngModel)]="row.expenditure" name="q{{row.quarter}}exp" [attr.aria-label]="i18n.t('Expenditure')" /></td>
                      <td hlmTd class="r"><input type="number" min="0" hlmInput class="cell-in" [(ngModel)]="row.debtRaised" name="q{{row.quarter}}dr" (ngModelChange)="recompute()" [attr.aria-label]="i18n.t('Debt raised')" /></td>
                      <td hlmTd class="r"><input type="number" min="0" hlmInput class="cell-in" [(ngModel)]="row.debtRepaid" name="q{{row.quarter}}dp" (ngModelChange)="recompute()" [attr.aria-label]="i18n.t('Debt repaid')" /></td>
                      <td hlmTd class="r strong">{{ formatCr(row.outstanding) }}</td>
                      <td hlmTd uiActionsCell><div class="rowacts">
                        <button hlmBtn size="xs" type="button" (click)="saveQuarter(row)" [disabled]="row.saving">{{ row.saving ? i18n.t('Saving…') : i18n.t('Save') }}</button>
                        <button hlmBtn variant="ghost" size="xs" type="button" (click)="cancelQuarter(row)">{{ i18n.t('Cancel') }}</button>
                      </div></td>
                    } @else {
                      <td hlmTd class="r">{{ formatCr(num(row.income)) }}</td>
                      <td hlmTd class="r">{{ formatCr(num(row.expenditure)) }}</td>
                      <td hlmTd class="r">{{ formatCr(num(row.debtRaised)) }}</td>
                      <td hlmTd class="r">{{ formatCr(num(row.debtRepaid)) }}</td>
                      <td hlmTd class="r strong">{{ formatCr(row.outstanding) }}</td>
                      <td hlmTd uiActionsCell><button hlmBtn variant="ghost" size="xs" type="button" (click)="editQuarter(row)">{{ i18n.t('Edit') }}</button></td>
                    }
                  </tr>
                  @if (row.error) { <tr hlmTr><td hlmTd colspan="7" class="err" role="alert">{{ row.error }}</td></tr> }
                }
              </tbody>
              <tfoot hlmTFoot>
                <tr hlmTr class="total">
                  <th hlmTh scope="row">{{ i18n.t('Year to date') }}</th>
                  <td hlmTd class="r">{{ formatCr(totals().income) }}</td>
                  <td hlmTd class="r">{{ formatCr(totals().expenditure) }}</td>
                  <td hlmTd class="r">{{ formatCr(totals().debtRaised) }}</td>
                  <td hlmTd class="r">{{ formatCr(totals().debtRepaid) }}</td>
                  <td hlmTd class="r">{{ formatCr(closingDebt()) }}</td>
                  <td hlmTd uiActionsCell></td>
                </tr>
              </tfoot>
            </table>
          </div>
        </ui-panel>
      } @else {
        <ui-empty-state title="No budget data" message="No budget line has been set for this department and year yet. Ask the Finance Department to add its allocation first." />
      }
    </ui-dashboard-page>
  `,
  styles: [`
    .page-head { padding: 0 0 var(--ds-space-md); }
    .head-controls { display: flex; gap: var(--ds-space-sm); flex-wrap: wrap; }
    .ctl { display: flex; flex-direction: column; gap: var(--ds-space-2xs); min-width: min(11rem, 100%); }
    .skel { display: block; height: 12rem; }
    .cards { display: grid; grid-template-columns: repeat(auto-fit, minmax(min(15rem, 100%), 1fr)); gap: var(--ds-space-md); }
    .rows { display: flex; flex-direction: column; gap: var(--ds-space-xs); margin: 0; }
    .rows > div { display: flex; align-items: center; justify-content: space-between; gap: var(--ds-space-sm); }
    .rows dt { color: var(--text-secondary); font-size: var(--ds-text-label); margin: 0; }
    .rows dd { color: var(--text-primary); font-weight: 700; margin: 0; font-variant-numeric: tabular-nums; }
    .rows .tot { border-top: 1px solid var(--border-soft); padding-top: var(--ds-space-xs); }
    .rows .tot dd { font-size: var(--ds-text-card-title); }
    .rows .good { color: var(--status-resolved-fg); }
    .num-in { width: 9rem; text-align: right; }
    .hint { font-size: var(--ds-text-meta); color: var(--text-muted); margin: 0; }
    .err { color: var(--status-critical-fg); font-size: var(--ds-text-meta); }
    .acts { display: flex; align-items: center; gap: var(--ds-space-sm); margin-top: auto; }
    .tbl-wrap { border: 1px solid var(--border-default); border-radius: var(--ds-radius-md); }
    .grid { min-width: 40rem; }
    .r { text-align: right; font-variant-numeric: tabular-nums; }
    .q { color: var(--text-primary); font-weight: 600; }
    .strong { color: var(--text-primary); font-weight: 700; }
    tr.editing > * { background: var(--brand-soft); }
    tr.total > * { font-weight: 800; color: var(--text-primary); }
    .cell-in { width: 6rem; margin-left: auto; text-align: right; }
    .rowacts { display: flex; gap: var(--ds-space-2xs); justify-content: flex-end; }
  `],
})
export class DepartmentPortalMyFinancialsComponent implements OnInit {
  readonly i18n = inject(I18nService);
  private readonly auth = inject(AuthService);
  private readonly officialApi = inject(OfficialService);
  private readonly deptService = inject(DepartmentService);
  private readonly acting = inject(ActingDepartmentService);
  private readonly budget = inject(BudgetService);
  private readonly cdr = inject(ChangeDetectorRef);
  private readonly toast = inject(ToastService);

  readonly loading = signal(true);
  private readonly assignments = signal<OfficialAssignment[]>([]);
  private readonly catalog = signal<Department[]>([]);

  readonly deptSlug = signal<string>('');
  readonly years = signal<string[]>([]);
  readonly year = signal<string>('');
  readonly dept = signal<DepartmentBudget | null>(null);
  readonly rows = signal<QuarterRow[]>([]);

  // editable actuals / debt fields (ngModel)
  revisedEstimate = '';
  spentToDate = '';
  openingDebt = '';

  readonly actualsSaving = signal(false);
  readonly actualsSaved = signal(false);
  readonly actualsError = signal('');
  readonly debtSaving = signal(false);
  readonly debtSaved = signal(false);
  readonly debtError = signal('');

  private readonly isAdmin = computed(() => this.auth.hasRole('admin'));
  private readonly ledSlugs = computed(() =>
    Array.from(new Set(
      this.assignments()
        .filter((a) => a.roleLevel === 'lead' && !a.districtId && a.departmentSlug)
        .map((a) => a.departmentSlug as string),
    ))
  );

  private readonly byId = computed(() => new Map(this.catalog().map((d) => [d.id, d.name] as const)));
  private readonly byName = computed(() => new Map(this.catalog().map((d) => [d.name, d.id] as const)));

  /** Departments the caller may report financials for — their own led ones, or
   *  any (admin). Values are department names (the combobox is a text widget). */
  readonly deptOptions = computed<ComboboxOption[]>(() => {
    if (this.isAdmin()) return this.catalog().map((d) => ({ value: d.name }));
    const byId = this.byId();
    return this.ledSlugs().map((s) => byId.get(s)).filter((n): n is string => !!n).map((n) => ({ value: n }));
  });
  readonly selectedDeptName = computed(() => this.byId().get(this.deptSlug()) ?? '');

  readonly utilisation = computed(() => {
    const d = this.dept();
    const alloc = d?.allocated ?? 0;
    // Spent-to-date is derived server-side as Σ(quarterly expenditure); read it
    // from the loaded budget, never from the (removed) editable field.
    const spent = d?.spentToDate ?? 0;
    return alloc > 0 ? Math.round((spent / alloc) * 1000) / 10 : 0;
  });
  readonly netBorrowing = computed(() =>
    this.rows().reduce((a, r) => a + this.num(r.debtRaised) - this.num(r.debtRepaid), 0)
  );
  readonly closingDebt = computed(() => {
    const rs = this.rows();
    return rs.length ? rs[rs.length - 1].outstanding : this.num(this.openingDebt);
  });
  readonly totals = computed(() => ({
    income: this.rows().reduce((a, r) => a + this.num(r.income), 0),
    expenditure: this.rows().reduce((a, r) => a + this.num(r.expenditure), 0),
    debtRaised: this.rows().reduce((a, r) => a + this.num(r.debtRaised), 0),
    debtRepaid: this.rows().reduce((a, r) => a + this.num(r.debtRepaid), 0),
  }));

  ngOnInit(): void {
    this.deptService.catalog().subscribe({
      next: (list) => { this.catalog.set(list); this.tryResolve(); this.cdr.markForCheck(); },
      error: () => this.cdr.markForCheck(),
    });
    this.officialApi.myAssignments().subscribe({
      next: (r) => { this.assignments.set(r.assignments ?? []); this.tryResolve(); this.cdr.markForCheck(); },
      error: () => { this.tryResolve(); this.cdr.markForCheck(); },
    });
    this.budget.years().subscribe({
      next: (ys) => { this.years.set(ys); if (!this.year() && ys.length) this.year.set(ys[0]); this.tryLoad(); this.cdr.markForCheck(); },
      error: () => this.cdr.markForCheck(),
    });
  }

  /** Pick the initial department (slugs): acting-as wins, then a led dept, then
   *  the first catalog entry for an admin. */
  private tryResolve(): void {
    if (this.deptSlug()) { this.tryLoad(); return; }
    const actingSlug = this.acting.slug();
    if (actingSlug) { this.deptSlug.set(actingSlug); this.tryLoad(); return; }
    const led = this.ledSlugs();
    if (led.length) { this.deptSlug.set(led[0]); this.tryLoad(); return; }
    if (this.isAdmin() && this.catalog().length) { this.deptSlug.set(this.catalog()[0].id); this.tryLoad(); return; }
    // Nothing to manage — stop the skeleton so the empty state shows.
    if (this.catalog().length) this.loading.set(false);
  }

  private tryLoad(): void {
    const slug = this.deptSlug();
    if (!slug) return;
    // Year is optional — with none set the backend returns the latest FY, so a
    // missing /budget/years never leaves the page stuck on the skeleton.
    const yr = this.year() || undefined;
    this.loading.set(true);
    this.budget.department(slug, yr).subscribe({
      next: (d) => { if (!this.year() && d.fiscalYear) this.year.set(d.fiscalYear); this.applyDept(d); this.loading.set(false); this.cdr.markForCheck(); },
      error: () => { this.dept.set(null); this.loading.set(false); this.cdr.markForCheck(); },
    });
  }

  private applyDept(d: DepartmentBudget): void {
    // Set the plain ngModel fields + rows BEFORE the dept() signal, so the
    // computeds that read them (utilisation) recompute against fresh values.
    this.revisedEstimate = d.revisedEstimate != null ? String(d.revisedEstimate) : '';
    this.spentToDate = d.spentToDate ? String(d.spentToDate) : '0';
    this.openingDebt = d.openingDebt ? String(d.openingDebt) : '0';
    this.rows.set(this.buildRows(d));
    this.actualsError.set('');
    this.debtError.set('');
    // Callers that just saved re-set their own saved flag to true right after
    // this returns; a plain (re)load clears any stale "Saved" chip.
    this.actualsSaved.set(false);
    this.debtSaved.set(false);
    this.dept.set(d);
  }

  private buildRows(d: DepartmentBudget): QuarterRow[] {
    const opening = d.openingDebt ?? 0;
    const source: QuarterEntry[] = d.quarters?.length
      ? d.quarters
      : [1, 2, 3, 4].map((q) => ({ quarter: q, income: 0, expenditure: 0, debtRaised: 0, debtRepaid: 0, outstandingDebt: opening }));
    let running = opening;
    return source.slice(0, 4).map((q) => {
      running += (q.debtRaised ?? 0) - (q.debtRepaid ?? 0);
      return {
        quarter: q.quarter,
        income: String(q.income ?? 0),
        expenditure: String(q.expenditure ?? 0),
        debtRaised: String(q.debtRaised ?? 0),
        debtRepaid: String(q.debtRepaid ?? 0),
        outstanding: running,
        editing: false,
        saving: false,
        error: '',
      };
    });
  }

  onDeptChange(name: string): void {
    const slug = this.byName().get(name.trim());
    if (!slug || slug === this.deptSlug()) return;
    this.deptSlug.set(slug);
    this.tryLoad();
  }

  onYearChange(y: string): void {
    if (!y || y === this.year()) return;
    this.year.set(y);
    this.tryLoad();
  }

  // ---- Actuals (revised estimate only — spent-to-date is derived from quarters) ----
  saveActuals(): void {
    const slug = this.deptSlug();
    if (!slug || this.actualsSaving()) return;
    const revised = this.spentTrim(this.revisedEstimate);
    if (revised != null && revised < 0) { this.actualsError.set(this.i18n.t('Values must be non-negative.')); return; }
    this.actualsSaving.set(true);
    this.actualsError.set('');
    // spentToDate is ignored server-side (recomputed from quarters) — send the
    // current derived value so the request stays a no-op for it.
    this.budget.updateActuals(slug, { revisedEstimate: revised, spentToDate: this.dept()?.spentToDate ?? 0 }, this.year()).subscribe({
      next: (d) => { this.applyDept(d); this.actualsSaving.set(false); this.actualsSaved.set(true); this.toast.success(this.i18n.t('Saved')); this.cdr.markForCheck(); },
      error: (e) => { this.actualsError.set(this.errMsg(e)); this.actualsSaving.set(false); this.cdr.markForCheck(); },
    });
  }

  // ---- Opening debt ----
  saveOpeningDebt(): void {
    const slug = this.deptSlug();
    if (!slug || this.debtSaving()) return;
    const opening = this.coerce(this.openingDebt);
    if (opening < 0) { this.debtError.set(this.i18n.t('Values must be non-negative.')); return; }
    this.debtSaving.set(true);
    this.debtError.set('');
    this.budget.setOpeningDebt(slug, opening, this.year()).subscribe({
      next: (d) => { this.applyDept(d); this.debtSaving.set(false); this.debtSaved.set(true); this.toast.success(this.i18n.t('Saved')); this.cdr.markForCheck(); },
      error: (e) => { this.debtError.set(this.errMsg(e)); this.debtSaving.set(false); this.cdr.markForCheck(); },
    });
  }

  // ---- Quarterly ----
  editQuarter(row: QuarterRow): void { row.editing = true; row.error = ''; this.rows.update((rs) => [...rs]); }

  cancelQuarter(row: QuarterRow): void {
    const d = this.dept();
    if (d) this.rows.set(this.buildRows(d));
  }

  saveQuarter(row: QuarterRow): void {
    const slug = this.deptSlug();
    if (!slug || row.saving) return;
    const income = this.coerce(row.income);
    const expenditure = this.coerce(row.expenditure);
    const debtRaised = this.coerce(row.debtRaised);
    const debtRepaid = this.coerce(row.debtRepaid);
    if (income < 0 || expenditure < 0 || debtRaised < 0 || debtRepaid < 0) {
      row.error = this.i18n.t('All values must be non-negative.');
      this.rows.update((rs) => [...rs]);
      return;
    }
    row.saving = true;
    row.error = '';
    this.rows.update((rs) => [...rs]);
    this.budget.updateQuarter(slug, row.quarter, { income, expenditure, debtRaised, debtRepaid }, this.year()).subscribe({
      next: (d) => { this.applyDept(d); this.cdr.markForCheck(); },
      error: (e) => { row.saving = false; row.error = this.errMsg(e); this.rows.update((rs) => [...rs]); this.cdr.markForCheck(); },
    });
  }

  /** Recompute the running outstanding-debt balances from the editable rows. */
  recompute(): void {
    let running = this.num(this.openingDebt);
    for (const r of this.rows()) {
      running += this.num(r.debtRaised) - this.num(r.debtRepaid);
      r.outstanding = running;
    }
    this.rows.update((rs) => [...rs]);
  }

  // ---- helpers ----
  quarterLabel(q: number): string {
    const m = ['', this.i18n.t('Q1 · Apr–Jun'), this.i18n.t('Q2 · Jul–Sep'), this.i18n.t('Q3 · Oct–Dec'), this.i18n.t('Q4 · Jan–Mar')];
    return m[q] ?? `Q${q}`;
  }
  num(s: string | number | null | undefined): number {
    if (s == null || s === '') return 0;
    const n = parseFloat(String(s));
    return isNaN(n) ? 0 : n;
  }
  private coerce(s: string | number): number { return Math.max(0, this.num(s)); }
  // `type="number"` ngModel binds a number (or '' when blank), never a bare
  // string — so normalise via String() before testing for empty.
  private spentTrim(s: string | number | null | undefined): number | null {
    return String(s ?? '').trim() === '' ? null : this.coerce(s ?? 0);
  }
  private errMsg(e: { error?: { error?: string }; message?: string }): string {
    return e?.error?.error || e?.message || this.i18n.t('Could not save. Try again.');
  }
  signed(v: number): string { return (v >= 0 ? '+' : '') + this.formatCr(v); }
  formatCr(v: number | null | undefined): string {
    if (v == null) return '—';
    if (Math.abs(v) >= 100000) return '₹' + (v / 100000).toFixed(2) + ' L cr';
    return '₹' + Math.round(v).toLocaleString('en-IN') + ' cr';
  }
}
