import {
  Component,
  computed,
  linkedSignal,
  inject,
  OnInit,
  signal,
  ChangeDetectionStrategy
} from '@angular/core';
import { FormsModule } from '@angular/forms';
import { BudgetService } from '../../core/budget/budget.service';
import { BudgetStateStore } from '../../core/budget/budget-state.store';
import { AllocationInput, DepartmentActualsInput, DepartmentBudget, DepartmentRowSaveInput } from '../../core/budget/budget.models';
import { I18nService } from '../../core/i18n/i18n.service';
import { LucideSearch } from '@lucide/angular';
import { HlmBadge } from '@spartan-ng/helm/badge';
import { HlmTableImports } from '@spartan-ng/helm/table';
import { UiEditableTableImports } from '../../ui/editable-table';
import { AsyncComponent } from '../../ui/async.component';
import { InputDirective } from '../../ui/input.directive';
import { DashboardPageComponent } from '../../ui/dashboard/dashboard-page.component';
import { PageHeaderComponent } from '../../ui/page-header.component';
import { PagerComponent } from '../../ui/pager.component';

/** Per-row editor state */
interface DeptRow {
  dept: DepartmentBudget;
  // Editable field values (string so the input is naturally editable)
  demandNo: string;
  allocatedRevenue: string;
  allocatedCapital: string;
  revisedEstimate: string;
  spentToDate: string;
  openingDebt: string;
  /** Provenance of the direct actuals: link and "YYYY-MM" as-of month. */
  sourceUrl: string;
  asOf: string;
  // UI state
  editing: boolean;
  saving: boolean;
  saved: boolean;
  error: string;
}

type SaveState = 'idle' | 'saving' | 'saved' | 'error';

@Component({
  selector: 'app-finance-portal-departments',
  standalone: true,
  imports: [
    FormsModule, UiEditableTableImports, LucideSearch, HlmBadge, HlmTableImports, AsyncComponent, InputDirective, DashboardPageComponent,
    PageHeaderComponent, PagerComponent,
  ],
  templateUrl: './finance-portal-departments.component.html',
  changeDetection: ChangeDetectionStrategy.Eager,
  styleUrls: ['./finance-portal-shared.css', './finance-portal-departments.component.css'],
})
export class FinancePortalDepartmentsComponent implements OnInit {
  private readonly service = inject(BudgetService);
  readonly store = inject(BudgetStateStore);
  readonly i18n = inject(I18nService);

  // ---- State ---------------------------------------------------------------

  readonly rows = signal<DeptRow[]>([]);
  readonly filter = signal('');
  private lastLoadedYear = '';

  // ---- Computed ------------------------------------------------------------

  /** Page of the (filtered) grid — 25 rows; back to 1 when the filter changes. */
  readonly page = linkedSignal(() => { this.filter(); return 1; });
  readonly pagedRows = computed(() => {
    const all = this.filteredRows();
    const size = 25;
    const pageCount = Math.max(1, Math.ceil(all.length / size));
    const page = Math.min(Math.max(1, this.page()), pageCount);
    return { items: all.slice((page - 1) * size, page * size), page, pageCount };
  });

  headDescription(): string {
    return [
      this.i18n.t("Edit every department's Budget Estimate (allocation), actuals and opening debt for the selected financial year."),
      this.i18n.t("Click a row's"), this.i18n.t('Edit'), this.i18n.t('button, update values, then'), this.i18n.t('Save') + '.',
      this.i18n.t('Column totals update live as you type.'),
    ].join(' ');
  }

  emptyText(): string {
    return `${this.i18n.t('No department budget data for')} ${this.store.selectedYear() || this.i18n.t('this year')}. ${this.i18n.t('Allocations are seeded from the official Budget Estimate; run the backend seed if the table is empty.')}`;
  }

  readonly filteredRows = computed(() => {
    const q = this.filter().toLowerCase().trim();
    if (!q) return this.rows();
    return this.rows().filter(
      (r) =>
        r.dept.departmentName.toLowerCase().includes(q) ||
        r.dept.sector?.toLowerCase().includes(q) ||
        r.dept.departmentSlug.toLowerCase().includes(q),
    );
  });

  /** Column totals over all rows (not just filtered). */
  readonly totals = computed(() => {
    const rs = this.rows();
    const sum = (f: (r: DeptRow) => number) =>
      rs.reduce((acc, r) => acc + (f(r) || 0), 0);
    const allocRev = sum((r) => parseOrZero(r.allocatedRevenue));
    const allocCap = sum((r) => parseOrZero(r.allocatedCapital));
    return {
      allocRev,
      allocCap,
      allocated: allocRev + allocCap,
      revisedEstimate: sum((r) => parseOrZero(r.revisedEstimate)),
      spentToDate: sum((r) => parseOrZero(r.spentToDate)),
      openingDebt: sum((r) => parseOrZero(r.openingDebt)),
    };
  });

  // ---- Lifecycle -----------------------------------------------------------

  ngOnInit(): void {
    this.store.init();
    this.watchYear();
  }

  private watchYear(): void {
    const tick = () => {
      const yr = this.store.selectedYear();
      if (yr && yr !== this.lastLoadedYear) {
        this.lastLoadedYear = yr;
        this.buildRows();
      }
      requestAnimationFrame(tick);
    };
    requestAnimationFrame(tick);
  }

  private buildRows(): void {
    const depts = this.store.overview()?.departments ?? [];
    // If overview not yet loaded for this year, subscribe
    if (!depts.length) {
      const yr = this.store.selectedYear();
      this.service.overview(yr, true).subscribe({
        next: (ov) => {
          this.rows.set((ov?.departments ?? []).map(makeDeptRow));
        },
        error: () => this.rows.set([]),
      });
      return;
    }
    this.rows.set(depts.map(makeDeptRow));
  }

  // ---- Per-row actions -----------------------------------------------------

  editRow(row: DeptRow): void {
    row.editing = true;
    row.saved = false;
    row.error = '';
    this.rows.update((rs) => [...rs]); // trigger change detection
  }

  cancelRow(row: DeptRow): void {
    // Reset to last-known server values
    const fresh = makeDeptRow(row.dept);
    Object.assign(row, fresh);
    this.rows.update((rs) => [...rs]);
  }

  saveRow(row: DeptRow): void {
    if (row.saving) return;
    row.error = '';
    row.saved = false;

    const yr = this.store.selectedYear();
    if (!yr) {
      row.error = this.i18n.t('No financial year selected.');
      return;
    }

    const slug = row.dept.departmentSlug;
    const plan = planDeptSave(row);
    if (plan.error) {
      row.error = this.i18n.t(plan.error);
      this.rows.update((rs) => [...rs]);
      return;
    }
    const body = deptSaveRequest(plan);
    if (!body) {
      // Nothing changed — leave edit mode without writing.
      Object.assign(row, makeDeptRow(row.dept));
      this.rows.update((rs) => [...rs]);
      return;
    }

    row.saving = true;
    this.rows.update((rs) => [...rs]);

    // Only the parts that changed are sent, in ONE request that the server
    // applies in one transaction: the row is saved whole or not at all, so
    // on an error nothing changed and the row simply stays in edit mode.
    this.service.financeSaveDepartmentRow(slug, body, yr).subscribe({
      next: (d) => {
        const updated = makeDeptRow(d);
        updated.saved = true;
        Object.assign(row, updated);
        this.store.load();
        this.rows.update((rs) => [...rs]);
      },
      error: (err) => this.handleError(row, err),
    });
  }

  private handleError(row: DeptRow, err: unknown): void {
    const e = err as { error?: { error?: string }; message?: string };
    row.error = e?.error?.error || e?.message || this.i18n.t('Could not save. Try again.');
    row.saving = false;
    this.rows.update((rs) => [...rs]);
  }

  // ---- Helpers -------------------------------------------------------------

  onFilter(event: Event): void {
    this.filter.set((event.target as HTMLInputElement).value);
  }

  onField(
    row: DeptRow,
    field: 'demandNo' | 'allocatedRevenue' | 'allocatedCapital' | 'revisedEstimate' | 'spentToDate' | 'openingDebt' | 'sourceUrl' | 'asOf',
    event: Event,
  ): void {
    const val = (event.target as HTMLInputElement).value;
    row[field] = val;
    this.rows.update((rs) => [...rs]);
  }

  /** True when the row has a revised estimate or spend figure that ought to cite a source. */
  hasActuals(row: DeptRow): boolean {
    return (row.dept.revisedEstimate ?? 0) > 0 || (row.dept.spentToDate ?? 0) > 0;
  }

  formatCr(v: number | null | undefined): string {
    return this.store.formatCr(v);
  }

  /** Live derived total for a row (uses the editable signal values). */
  rowTotal(row: DeptRow): number {
    return parseOrZero(row.allocatedRevenue) + parseOrZero(row.allocatedCapital);
  }

  trackBySlug(_: number, row: DeptRow): string {
    return row.dept.departmentSlug;
  }
}

// ---- Pure helpers ----------------------------------------------------------

function makeDeptRow(d: DepartmentBudget): DeptRow {
  return {
    dept: d,
    demandNo: d.demandNo != null ? String(d.demandNo) : '',
    allocatedRevenue: fmtNum(d.allocatedRevenue),
    allocatedCapital: fmtNum(d.allocatedCapital),
    revisedEstimate: d.revisedEstimate != null ? fmtNum(d.revisedEstimate) : '',
    spentToDate: fmtNum(d.spentToDate),
    openingDebt: fmtNum(d.openingDebt),
    sourceUrl: d.actualsSourceUrl ?? '',
    asOf: d.asOfDate ? d.asOfDate.slice(0, 7) : '',
    editing: false,
    saving: false,
    saved: false,
    error: '',
  };
}

/** What a row save writes: only the parts that differ from the stored row. */
export interface DeptSavePlan {
  allocation?: AllocationInput;
  actuals?: DepartmentActualsInput;
  openingDebt?: number;
  /** English i18n key of a validation error. */
  error?: string;
}

const SAME = (a: number | null | undefined, b: number | null | undefined) =>
  (a == null || b == null) ? (a == null) === (b == null) : Math.abs(a - b) < 0.005;

export function planDeptSave(row: Pick<DeptRow, 'dept' | 'demandNo' | 'allocatedRevenue' | 'allocatedCapital' | 'revisedEstimate' | 'spentToDate' | 'openingDebt' | 'sourceUrl' | 'asOf'>): DeptSavePlan {
  const d = row.dept;
  const demandNo = parseIntOrNull(row.demandNo);
  const allocRev = coerce(row.allocatedRevenue);
  const allocCap = coerce(row.allocatedCapital);
  const revised = row.revisedEstimate.trim() === '' ? null : coerce(row.revisedEstimate);
  const spent = coerce(row.spentToDate);
  const openingDebt = coerce(row.openingDebt);
  const src = row.sourceUrl.trim();
  const asOf = row.asOf.trim();
  if ([row.allocatedRevenue, row.allocatedCapital, row.spentToDate, row.openingDebt, row.revisedEstimate].some((v) => parseOrZero(v) < 0)) {
    return { error: 'Values must be non-negative.' };
  }
  if (src && !/^https?:\/\/[^\s/]+\.[^\s]+$/i.test(src)) return { error: 'The source must be a full http(s) link.' };
  if (asOf && !/^\d{4}-(0[1-9]|1[0-2])$/.test(asOf)) return { error: 'The as-of month must be YYYY-MM.' };

  const plan: DeptSavePlan = {};
  if (demandNo !== (d.demandNo ?? null) || !SAME(allocRev, d.allocatedRevenue) || !SAME(allocCap, d.allocatedCapital)) {
    plan.allocation = { demandNo, allocatedRevenue: allocRev, allocatedCapital: allocCap };
  }
  const oldAsOf = d.asOfDate ? d.asOfDate.slice(0, 7) : '';
  const amountsChanged = !SAME(revised, d.revisedEstimate) || !SAME(spent, d.spentToDate);
  const provenanceChanged = src !== (d.actualsSourceUrl ?? '') || asOf !== oldAsOf;
  if (amountsChanged || provenanceChanged) {
    // Source and month are sent as shown, so they always describe the
    // figures being saved; the note is left to the server's rule (kept if
    // the amounts are unchanged, cleared if they changed).
    plan.actuals = { revisedEstimate: revised, spentToDate: spent, sourceUrl: src, asOfDate: asOf };
  }
  if (!SAME(openingDebt, d.openingDebt)) plan.openingDebt = openingDebt;
  return plan;
}

/** The single request body for a plan; null when it changes nothing. */
export function deptSaveRequest(plan: DeptSavePlan): DepartmentRowSaveInput | null {
  if (plan.error) return null;
  const body: DepartmentRowSaveInput = {};
  if (plan.allocation) body.allocation = plan.allocation;
  if (plan.actuals) body.actuals = plan.actuals;
  if (plan.openingDebt != null) body.openingDebt = plan.openingDebt;
  return Object.keys(body).length ? body : null;
}

function fmtNum(v: number | null | undefined): string {
  if (v == null || v === 0) return '0';
  return String(v);
}

function parseOrZero(s: string | null | undefined): number {
  if (s == null || s === '') return 0;
  const n = parseFloat(s);
  return isNaN(n) ? 0 : n;
}

function coerce(s: string | null | undefined): number {
  return Math.max(0, parseOrZero(s));
}

function parseIntOrNull(s: string | null | undefined): number | null {
  if (s == null || s.trim() === '') return null;
  const n = parseInt(s, 10);
  return isNaN(n) ? null : n;
}
