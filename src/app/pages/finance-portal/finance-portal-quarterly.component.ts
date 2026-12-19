import {
  Component,
  computed,
  inject,
  OnInit,
  signal,
  ChangeDetectionStrategy
} from '@angular/core';
import { FormsModule } from '@angular/forms';
import { BudgetService } from '../../core/budget/budget.service';
import { BudgetStateStore } from '../../core/budget/budget-state.store';
import { DepartmentBudget, QuarterEntry } from '../../core/budget/budget.models';
import { I18nService } from '../../core/i18n/i18n.service';
import { HlmBadge } from '@spartan-ng/helm/badge';
import { HlmLabel } from '@spartan-ng/helm/label';
import { HlmSkeleton } from '@spartan-ng/helm/skeleton';
import { HlmTableImports } from '@spartan-ng/helm/table';
import { UiEditableTableImports } from '../../ui/editable-table';
import { AsyncComponent } from '../../ui/async.component';
import { InputDirective } from '../../ui/input.directive';
import { DashboardPageComponent } from '../../ui/dashboard/dashboard-page.component';
import { PageHeaderComponent } from '../../ui/page-header.component';
import { SelectDirective } from '../../ui/select.directive';
import { StatTileComponent } from '../../ui/stat-tile.component';

/** Editable form state for a single quarter row. */
interface QuarterRow {
  quarter: number; // 1..4
  // String fields so native number inputs work naturally
  income: string;
  expenditure: string;
  debtRaised: string;
  debtRepaid: string;
  note: string;
  sourceUrl: string;
  // Live-computed outstanding debt (read-only)
  outstandingDebt: number;
  // Saved server values (to restore on cancel)
  _server: QuarterEntry;
  // UI state
  editing: boolean;
  saving: boolean;
  saved: boolean;
  error: string;
}

@Component({
  selector: 'app-finance-portal-quarterly',
  standalone: true,
  imports: [
    FormsModule, UiEditableTableImports, HlmBadge, HlmLabel, HlmSkeleton, HlmTableImports, AsyncComponent, InputDirective, DashboardPageComponent,
    PageHeaderComponent, SelectDirective, StatTileComponent,
  ],
  templateUrl: './finance-portal-quarterly.component.html',
  changeDetection: ChangeDetectionStrategy.Eager,
  styleUrls: ['./finance-portal-shared.css', './finance-portal-quarterly.component.css'],
})
export class FinancePortalQuarterlyComponent implements OnInit {
  private readonly service = inject(BudgetService);
  readonly store = inject(BudgetStateStore);
  readonly i18n = inject(I18nService);

  // ---- State ---------------------------------------------------------------

  /** The department the user has picked from the picker. */
  readonly selectedSlug = signal<string>('');

  /** The full department budget (from the overview) for the selected slug. */
  readonly selectedDept = computed<DepartmentBudget | null>(() => {
    const slug = this.selectedSlug();
    if (!slug) return null;
    return this.store.overview()?.departments?.find((d) => d.departmentSlug === slug) ?? null;
  });

  /** Opening debt for the selected department (read-only context). */
  readonly openingDebt = computed<number>(() => this.selectedDept()?.openingDebt ?? 0);

  /** Sorted list of departments for the picker. */
  readonly departments = computed(() =>
    (this.store.overview()?.departments ?? [])
      .slice()
      .sort((a, b) => a.departmentName.localeCompare(b.departmentName)),
  );

  /** Quarter rows — rebuilt whenever a dept is selected or data reloaded. */
  readonly rows = signal<QuarterRow[]>([]);

  /** True while loading dept data after picking. */
  readonly loading = signal(false);

  private lastLoadedKey = ''; // "slug:year"

  // ---- Computed ------------------------------------------------------------

  /** Live-computed closing debt = opening + Σ(raised − repaid) across all Q. */
  readonly closingDebt = computed<number>(() => {
    const rs = this.rows();
    if (!rs.length) return this.openingDebt();
    return rs[rs.length - 1].outstandingDebt;
  });

  /** Year-end net borrowing = Σ raised − Σ repaid */
  headDescription(): string {
    return [
      this.i18n.t("Record any department's quarter-by-quarter income, expenditure and borrowings for the selected financial year. Non-zero figures require a public source URL before they can appear in citizen totals."),
      this.i18n.t('The'), this.i18n.t('running debt'), this.i18n.t('column updates live as you type.'),
    ].join(' ');
  }

  netBorrowingLabel(): string {
    const n = this.netBorrowing();
    return (n > 0 ? '+' : n < 0 ? '−' : '') + this.formatCr(Math.abs(n));
  }

  readonly netBorrowing = computed<number>(() =>
    this.rows().reduce(
      (acc, r) => acc + parseOrZero(r.debtRaised) - parseOrZero(r.debtRepaid),
      0,
    ),
  );

  /** Column totals across all 4 quarters. */
  readonly totals = computed(() => {
    const rs = this.rows();
    return {
      income: rs.reduce((a, r) => a + parseOrZero(r.income), 0),
      expenditure: rs.reduce((a, r) => a + parseOrZero(r.expenditure), 0),
      debtRaised: rs.reduce((a, r) => a + parseOrZero(r.debtRaised), 0),
      debtRepaid: rs.reduce((a, r) => a + parseOrZero(r.debtRepaid), 0),
    };
  });

  // ---- Lifecycle -----------------------------------------------------------

  ngOnInit(): void {
    this.store.init();
    this.watchYearAndDept();
  }

  private watchYearAndDept(): void {
    const tick = () => {
      const yr = this.store.selectedYear();
      const slug = this.selectedSlug();
      const key = `${slug}:${yr}`;
      if (slug && yr && key !== this.lastLoadedKey) {
        this.lastLoadedKey = key;
        this.loadQuarters(slug, yr);
      }
      requestAnimationFrame(tick);
    };
    requestAnimationFrame(tick);
  }

  private loadQuarters(slug: string, yr: string): void {
    this.loading.set(true);
    this.rows.set([]);
    this.service.department(slug, yr).subscribe({
      next: (dept) => {
        const quarters: QuarterEntry[] = dept.quarters?.length
          ? dept.quarters
          : [1, 2, 3, 4].map((q) => ({
              quarter: q,
              income: 0,
              expenditure: 0,
              debtRaised: 0,
              debtRepaid: 0,
              outstandingDebt: dept.openingDebt ?? 0,
            }));
        // Recompute running balance from opening debt in case the server
        // returned flat zeros (no quarters saved yet).
        const opening = dept.openingDebt ?? 0;
        let running = opening;
        const rows: QuarterRow[] = quarters.slice(0, 4).map((q) => {
          running += (q.debtRaised ?? 0) - (q.debtRepaid ?? 0);
          return makeRow(q, running);
        });
        this.rows.set(rows);
        this.loading.set(false);
      },
      error: () => {
        // Fallback: show 4 empty rows
        const opening = this.openingDebt();
        const rows = [1, 2, 3, 4].map((q) =>
          makeRow(
            { quarter: q, income: 0, expenditure: 0, debtRaised: 0, debtRepaid: 0, outstandingDebt: opening },
            opening,
          ),
        );
        this.rows.set(rows);
        this.loading.set(false);
      },
    });
  }

  // ---- Event handlers ------------------------------------------------------

  onDeptChange(slug: string): void {
    this.selectedSlug.set(slug);
    // Reset rows immediately so stale data is not shown
    this.rows.set([]);
    this.lastLoadedKey = '';
  }

  onField(
    row: QuarterRow,
    field: 'income' | 'expenditure' | 'debtRaised' | 'debtRepaid',
    event: Event,
  ): void {
    row[field] = (event.target as HTMLInputElement).value;
    this.recomputeBalance();
    this.rows.update((rs) => [...rs]);
  }

  onTextField(row: QuarterRow, field: 'note' | 'sourceUrl', event: Event): void {
    row[field] = (event.target as HTMLInputElement).value;
    this.rows.update((rs) => [...rs]);
  }

  // ---- Per-row actions -----------------------------------------------------

  editRow(row: QuarterRow): void {
    row.editing = true;
    row.saved = false;
    row.error = '';
    this.rows.update((rs) => [...rs]);
  }

  cancelRow(row: QuarterRow): void {
    const fresh = makeRow(row._server, row.outstandingDebt);
    fresh.outstandingDebt = row.outstandingDebt; // preserve live balance
    Object.assign(row, fresh);
    // Recompute balances from opening
    this.recomputeBalance();
    this.rows.update((rs) => [...rs]);
  }

  saveRow(row: QuarterRow): void {
    if (row.saving) return;
    row.error = '';
    row.saved = false;

    const income = coerce(row.income);
    const expenditure = coerce(row.expenditure);
    const debtRaised = coerce(row.debtRaised);
    const debtRepaid = coerce(row.debtRepaid);

    if (income < 0 || expenditure < 0 || debtRaised < 0 || debtRepaid < 0) {
      row.error = this.i18n.t('All values must be non-negative.');
      this.rows.update((rs) => [...rs]);
      return;
    }
    if ((income > 0 || expenditure > 0 || debtRaised > 0 || debtRepaid > 0) && !row.sourceUrl.trim()) {
      row.error = this.i18n.t('A public source URL is required for non-zero quarterly figures.');
      this.rows.update((rs) => [...rs]);
      return;
    }

    const yr = this.store.selectedYear();
    const slug = this.selectedSlug();
    if (!yr || !slug) {
      row.error = this.i18n.t('No department or year selected.');
      return;
    }

    row.saving = true;
    this.rows.update((rs) => [...rs]);

    this.service
      .financeUpsertQuarter(slug, row.quarter, { income, expenditure, debtRaised, debtRepaid, note: row.note.trim(), sourceUrl: row.sourceUrl.trim() }, yr)
      .subscribe({
        next: (dept) => {
          // Rebuild all rows from the fresh server response so balances are authoritative
          const opening = dept.openingDebt ?? 0;
          const quarters = dept.quarters?.length
            ? dept.quarters
            : [1, 2, 3, 4].map((q) => ({ quarter: q, income: 0, expenditure: 0, debtRaised: 0, debtRepaid: 0, outstandingDebt: opening }));
          let running = opening;
          const fresh = quarters.slice(0, 4).map((q) => {
            running += (q.debtRaised ?? 0) - (q.debtRepaid ?? 0);
            const r = makeRow(q, running);
            if (q.quarter === row.quarter) {
              r.saved = true;
              r.editing = false;
            }
            return r;
          });
          this.rows.set(fresh);
          // Refresh store totals
          this.store.load();
        },
        error: (err) => {
          const e = err as { error?: { error?: string }; message?: string };
          row.error = e?.error?.error || e?.message || this.i18n.t('Could not save. Try again.');
          row.saving = false;
          this.rows.update((rs) => [...rs]);
        },
      });
  }

  // ---- Helpers -------------------------------------------------------------

  /** Recompute running outstanding-debt balances from the current form values. */
  private recomputeBalance(): void {
    const opening = this.openingDebt();
    let running = opening;
    for (const r of this.rows()) {
      running += parseOrZero(r.debtRaised) - parseOrZero(r.debtRepaid);
      r.outstandingDebt = running;
    }
  }

  formatCr(v: number | null | undefined): string {
    return this.store.formatCr(v);
  }

  trackByQ(_: number, row: QuarterRow): number {
    return row.quarter;
  }
}

// ---- Pure helpers ----------------------------------------------------------

function makeRow(q: QuarterEntry, outstandingDebt: number): QuarterRow {
  return {
    quarter: q.quarter,
    income: fmtNum(q.income),
    expenditure: fmtNum(q.expenditure),
    debtRaised: fmtNum(q.debtRaised),
    debtRepaid: fmtNum(q.debtRepaid),
    note: q.note ?? '',
    sourceUrl: q.sourceUrl ?? '',
    outstandingDebt,
    _server: { ...q },
    editing: false,
    saving: false,
    saved: false,
    error: '',
  };
}

function fmtNum(v: number | null | undefined): string {
  if (v == null || v === 0) return '0';
  return String(v);
}

function parseOrZero(s: string | number | null | undefined): number {
  if (s == null || s === '') return 0;
  const n = parseFloat(String(s));
  return isNaN(n) ? 0 : n;
}

function coerce(s: string | number | null | undefined): number {
  return Math.max(0, parseOrZero(s));
}
