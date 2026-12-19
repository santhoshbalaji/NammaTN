import {
  Component,
  computed,
  inject,
  OnInit,
  signal,
  ChangeDetectionStrategy
} from '@angular/core';
import { FormsModule } from '@angular/forms';
import { BudgetStateStore } from '../../core/budget/budget-state.store';
import { BudgetService, TrendInput, CloneFYResult, ActivityEntry } from '../../core/budget/budget.service';
import { TrendPoint } from '../../core/budget/budget.models';
import { I18nService } from '../../core/i18n/i18n.service';
import { HlmBadge } from '@spartan-ng/helm/badge';
import { HlmButton } from '@spartan-ng/helm/button';
import { HlmLabel } from '@spartan-ng/helm/label';
import { HlmTableImports } from '@spartan-ng/helm/table';
import { UiEditableTableImports } from '../../ui/editable-table';
import { AsyncComponent } from '../../ui/async.component';
import { ConfirmService } from '../../ui/confirm.service';
import { DialogComponent } from '../../ui/dialog.component';
import { InputDirective } from '../../ui/input.directive';
import { NoticeComponent } from '../../ui/notice.component';
import { DashboardPageComponent } from '../../ui/dashboard/dashboard-page.component';
import { PageHeaderComponent } from '../../ui/page-header.component';
import { PanelComponent } from '../../ui/panel.component';
import { SelectDirective } from '../../ui/select.directive';
import { PromptService } from '../../ui/prompt.service';
import { ToastService } from '../../ui/toast.service';
import type { FiscalYearStatus } from '../../core/api/generated/models';

interface TrendRow {
  point: TrendPoint;
  // Editable field strings
  stage: string;
  gsdp: string;
  outstandingDebt: string;
  fiscalDeficit: string;
  revenueDeficit: string;
  // UI state
  editing: boolean;
  saving: boolean;
  saved: boolean;
  error: string;
}

interface AddForm {
  year: string;
  stage: string;
  gsdp: string;
  outstandingDebt: string;
  fiscalDeficit: string;
  revenueDeficit: string;
}

const BLANK_ADD: AddForm = {
  year: '',
  stage: 'Budget',
  gsdp: '0',
  outstandingDebt: '0',
  fiscalDeficit: '0',
  revenueDeficit: '0',
};

@Component({
  selector: 'app-finance-portal-trends',
  standalone: true,
  imports: [
    FormsModule, UiEditableTableImports, HlmBadge, HlmButton, HlmLabel, HlmTableImports, AsyncComponent, DialogComponent, InputDirective, NoticeComponent,
    DashboardPageComponent, PageHeaderComponent, PanelComponent, SelectDirective,
  ],
  templateUrl: './finance-portal-trends.component.html',
  changeDetection: ChangeDetectionStrategy.Eager,
  styleUrls: ['./finance-portal-shared.css', './finance-portal-trends.component.css'],
})
export class FinancePortalTrendsComponent implements OnInit {
  private readonly service = inject(BudgetService);
  readonly store = inject(BudgetStateStore);
  readonly i18n = inject(I18nService);
  private readonly confirm = inject(ConfirmService);
  private readonly toast = inject(ToastService);
  private readonly prompt = inject(PromptService);

  // ---- Trend table state ---------------------------------------------------

  readonly rows = signal<TrendRow[]>([]);
  readonly loadingTrend = signal(false);
  readonly trendError = signal('');

  // ---- Add-year form -------------------------------------------------------

  readonly addOpen = signal(false);
  readonly addForm = signal<AddForm>({ ...BLANK_ADD });
  readonly addSaving = signal(false);
  readonly addError = signal('');
  readonly addSuccess = signal('');

  // ---- Delete confirmation --------------------------------------------------


  // ---- Clone-forward section -----------------------------------------------

  readonly cloneSource = signal('');
  readonly cloneNewYear = signal('');
  readonly cloning = signal(false);
  readonly cloneError = signal('');
  readonly cloneResult = signal<CloneFYResult | null>(null);

  // ---- Financial years: draft / published ----------------------------------

  readonly yearStatuses = signal<FiscalYearStatus[]>([]);
  readonly yearsLoading = signal(false);
  readonly yearsError = signal('');
  readonly publishing = signal('');

  // ---- Activity feed -------------------------------------------------------

  readonly activity = signal<ActivityEntry[]>([]);
  readonly activityLoading = signal(false);
  readonly activityError = signal('');

  // ---- Computed ------------------------------------------------------------

  readonly years = computed(() => this.store.years());

  // ---- Lifecycle -----------------------------------------------------------

  ngOnInit(): void {
    this.store.init();
    this.loadTrend();
    this.loadActivity();
    this.loadYearStatuses();
  }

  loadYearStatuses(): void {
    this.yearsLoading.set(true);
    this.yearsError.set('');
    this.service.adminYears().subscribe({
      next: (ys) => { this.yearStatuses.set(ys ?? []); this.yearsLoading.set(false); },
      error: () => { this.yearsError.set(this.i18n.t('Could not load financial years.')); this.yearsLoading.set(false); },
    });
  }

  /** Publish a draft year: asks for the official document its figures come from. */
  async publishYear(y: FiscalYearStatus): Promise<void> {
    if (this.publishing()) return;
    const link = await this.prompt.ask({
      title: this.i18n.tf('Publish {year}', { year: y.fiscalYear }),
      message: this.i18n.t('The public will see this year on Budget & Spending. Check that its figures have been updated from the new budget, then paste the link to the official budget document they come from.'),
      label: this.i18n.t('Link to the official budget document'),
      placeholder: 'https://financedept.tn.gov.in/…',
      confirmLabel: this.i18n.t('Publish'),
      maxLength: 500,
    });
    const src = link?.trim() ?? '';
    if (!src) return;
    if (!/^https?:\/\/[^\s/]+\.[^\s]+$/i.test(src)) {
      this.toast.error(this.i18n.t('Enter a full http(s) link to the document.'));
      return;
    }
    this.publishing.set(y.fiscalYear);
    this.service.publishFiscalYear(y.fiscalYear, src).subscribe({
      next: () => {
        this.publishing.set('');
        this.toast.success(this.i18n.tf('{year} is now public.', { year: y.fiscalYear }));
        this.loadYearStatuses();
        this.store.reloadYears();
        this.loadActivity();
      },
      error: (err: unknown) => {
        this.publishing.set('');
        const e = err as { error?: { error?: string }; message?: string };
        this.toast.error(e?.error?.error || this.i18n.t('Could not publish the year. Try again.'));
      },
    });
  }

  private loadTrend(): void {
    this.loadingTrend.set(true);
    this.trendError.set('');
    // Trend data comes from the analysis endpoint via the store.
    // Poll via rAF until the store is done loading.
    const wait = () => {
      const an = this.store.analysis();
      if (an && an.fiscalTrend?.length) {
        this.rows.set(an.fiscalTrend.map(makeTrendRow));
        this.loadingTrend.set(false);
      } else if (this.store.loading()) {
        requestAnimationFrame(wait);
      } else {
        // Store loaded but no trend — still set rows from what we have
        this.rows.set((an?.fiscalTrend ?? []).map(makeTrendRow));
        this.loadingTrend.set(false);
      }
    };
    requestAnimationFrame(wait);
  }

  loadActivity(): void {
    this.activityLoading.set(true);
    this.activityError.set('');
    this.service.activityFeed(15).subscribe({
      next: (entries) => {
        this.activity.set(entries ?? []);
        this.activityLoading.set(false);
      },
      error: () => {
        this.activityError.set(this.i18n.t('Could not load activity feed.'));
        this.activityLoading.set(false);
      },
    });
  }

  // ---- Row editing ---------------------------------------------------------

  editRow(row: TrendRow): void {
    row.editing = true;
    row.error = '';
    row.saved = false;
    this.rows.update((rs) => [...rs]);
  }

  cancelRow(row: TrendRow): void {
    Object.assign(row, makeTrendRow(row.point));
    this.rows.update((rs) => [...rs]);
  }

  saveRow(row: TrendRow): void {
    if (row.saving) return;
    row.error = '';
    row.saved = false;
    const input = buildInput(row);
    if (!input) {
      row.error = this.i18n.t('All amounts must be non-negative numbers.');
      this.rows.update((rs) => [...rs]);
      return;
    }
    row.saving = true;
    this.rows.update((rs) => [...rs]);

    this.service.upsertTrend(row.point.fiscalYear, input).subscribe({
      next: (saved) => {
        const fresh = makeTrendRow(saved);
        fresh.saved = true;
        Object.assign(row, fresh);
        // Also refresh store analysis so fiscal chart reflects update
        this.store.load();
        this.loadActivity();
        this.rows.update((rs) => [...rs]);
      },
      error: (err: unknown) => {
        const e = err as { error?: { error?: string }; message?: string };
        row.error = e?.error?.error || e?.message || this.i18n.t('Could not save. Try again.');
        row.saving = false;
        this.rows.update((rs) => [...rs]);
      },
    });
  }

  // ---- Delete ---------------------------------------------------------------

  async askDelete(row: TrendRow): Promise<void> {
    const ok = await this.confirm.ask({
      title: this.i18n.t('Delete this trend year?'),
      message: row.point.fiscalYear,
      confirmLabel: this.i18n.t('Delete'),
      destructive: true,
    });
    if (!ok) return;
    this.service.deleteTrend(row.point.fiscalYear).subscribe({
      next: () => {
        this.rows.update((rs) => rs.filter((r) => r.point.fiscalYear !== row.point.fiscalYear));
        this.toast.success(this.i18n.t('Year deleted'));
        this.store.load();
        this.loadActivity();
      },
      error: (err: unknown) => {
        const e = err as { error?: { error?: string }; message?: string };
        this.toast.error(e?.error?.error || e?.message || this.i18n.t('Could not delete.'));
      },
    });
  }

  // ---- Add year form --------------------------------------------------------

  openAdd(): void {
    this.addForm.set({ ...BLANK_ADD });
    this.addError.set('');
    this.addSuccess.set('');
    this.addOpen.set(true);
  }

  closeAdd(): void {
    this.addOpen.set(false);
    this.addError.set('');
    this.addSuccess.set('');
  }

  updateAdd<K extends keyof AddForm>(key: K, val: AddForm[K]): void {
    this.addForm.update((f) => ({ ...f, [key]: val }));
  }

  saveAdd(): void {
    if (this.addSaving()) return;
    this.addError.set('');
    this.addSuccess.set('');
    const f = this.addForm();
    const year = f.year.trim();
    if (!year) {
      this.addError.set(this.i18n.t('Fiscal year label is required (e.g. 2027-28).'));
      return;
    }
    const input = buildInputFromForm(f);
    if (!input) {
      this.addError.set(this.i18n.t('All amounts must be non-negative numbers.'));
      return;
    }
    this.addSaving.set(true);
    this.service.upsertTrend(year, input).subscribe({
      next: (saved) => {
        this.addSaving.set(false);
        this.toast.success(`${this.i18n.t('Year')} ${saved.fiscalYear} ${this.i18n.t('saved.')}`);
        // Prepend or update row
        this.rows.update((rs) => {
          const existing = rs.findIndex((r) => r.point.fiscalYear === saved.fiscalYear);
          const fresh = makeTrendRow(saved);
          if (existing >= 0) {
            const next = [...rs];
            next[existing] = fresh;
            return next;
          }
          return [...rs, fresh].sort((a, b) => a.point.fiscalYear.localeCompare(b.point.fiscalYear));
        });
        this.store.load();
        this.loadActivity();
        this.closeAdd();
      },
      error: (err: unknown) => {
        const e = err as { error?: { error?: string }; message?: string };
        this.addError.set(e?.error?.error || e?.message || this.i18n.t('Could not save. Try again.'));
        this.addSaving.set(false);
      },
    });
  }

  // ---- Clone-forward -------------------------------------------------------

  cloneYear(): void {
    if (this.cloning()) return;
    const src = this.cloneSource().trim();
    const dst = this.cloneNewYear().trim();
    if (!src || !dst) {
      this.cloneError.set(this.i18n.t('Both source year and new year label are required.'));
      return;
    }
    if (src === dst) {
      this.cloneError.set(this.i18n.t('Source and new year must differ.'));
      return;
    }
    this.cloning.set(true);
    this.cloneError.set('');
    this.cloneResult.set(null);
    this.service.cloneFiscalYear(src, dst).subscribe({
      next: (result) => {
        this.cloning.set(false);
        this.cloneResult.set(result);
        // Reload the year list so the header selector picks up the draft.
        this.store.reloadYears();
        this.loadActivity();
        this.loadYearStatuses();
      },
      error: (err: unknown) => {
        const e = err as { status?: number; error?: { error?: string }; message?: string };
        const msg =
          e?.status === 409
            ? (e?.error?.error ?? `${dst} ${this.i18n.t('already exists')}`)
            : (e?.error?.error || e?.message || this.i18n.t('Could not clone year. Try again.'));
        this.cloneError.set(msg);
        this.cloning.set(false);
      },
    });
  }

  // ---- Helpers -------------------------------------------------------------

  formatCr(v: number | null | undefined): string {
    return this.store.formatCr(v);
  }

  formatPct(v: number | null | undefined): string {
    if (v == null) return '—';
    return v.toFixed(1) + '%';
  }

  formatDate(iso: string | null | undefined): string {
    if (!iso) return '—';
    return new Date(iso).toLocaleDateString('en-IN', { day: 'numeric', month: 'short', year: 'numeric' });
  }

  trackByYear(_: number, row: TrendRow): string {
    return row.point.fiscalYear;
  }

  trackByEntry(_: number, e: ActivityEntry): string {
    return e.entity + e.label + e.updatedAt;
  }
}

// ---- Pure helpers ----------------------------------------------------------

function makeTrendRow(p: TrendPoint): TrendRow {
  return {
    point: p,
    stage: p.stage ?? '',
    gsdp: fmtNum(p.gsdp),
    outstandingDebt: fmtNum(p.outstandingDebt),
    fiscalDeficit: fmtNum(p.fiscalDeficit),
    revenueDeficit: fmtNum(p.revenueDeficit),
    editing: false,
    saving: false,
    saved: false,
    error: '',
  };
}

function fmtNum(v: number | null | undefined): string {
  if (v == null) return '0';
  return String(v);
}

function parsePos(s: string): number | null {
  const n = parseFloat(s);
  if (isNaN(n) || n < 0) return null;
  return n;
}

function buildInput(row: TrendRow): TrendInput | null {
  const gsdp = parsePos(row.gsdp);
  const debt = parsePos(row.outstandingDebt);
  const fd = parsePos(row.fiscalDeficit);
  const rd = parsePos(row.revenueDeficit);
  if (gsdp == null || debt == null || fd == null || rd == null) return null;
  return { stage: row.stage || 'Budget', gsdp, outstandingDebt: debt, fiscalDeficit: fd, revenueDeficit: rd };
}

function buildInputFromForm(f: AddForm): TrendInput | null {
  const gsdp = parsePos(f.gsdp);
  const debt = parsePos(f.outstandingDebt);
  const fd = parsePos(f.fiscalDeficit);
  const rd = parsePos(f.revenueDeficit);
  if (gsdp == null || debt == null || fd == null || rd == null) return null;
  return { stage: f.stage || 'Budget', gsdp, outstandingDebt: debt, fiscalDeficit: fd, revenueDeficit: rd };
}
