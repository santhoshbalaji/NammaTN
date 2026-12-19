/**
 * BudgetStateStore — shared injectable store for the budget hub + child tabs.
 *
 * Holds signals for: overview, analysis, years, selectedYear, loading, error.
 * Also owns the SSE EventSource subscription so it lives at hub level and
 * persists across tab switches (no duplicate connections, no re-loading data
 * when the user clicks between tabs). The stream opens a few seconds after the
 * first data load (it never ends, so opening it with the page would keep the
 * first load from ever reaching network idle) and the public hub closes it
 * when the user leaves /budget — this store is a root singleton, so its own
 * ngOnDestroy only runs when the app is torn down.
 */
import { Injectable, OnDestroy, computed, inject, signal } from '@angular/core';
import { environment } from '../../../environments/environment';
import { BudgetService } from './budget.service';
import { BudgetAnalysis, BudgetOverview, DepartmentBudget } from './budget.models';
import { BudgetTransparencyService } from './budget-transparency.service';
import type { MonthlyActualsResponse } from './budget-transparency.models';
import { I18nService } from '../i18n/i18n.service';

/** How long after `init()` the live-update stream opens (see the file comment). */
export const BUDGET_LIVE_DELAY_MS = 5000;

@Injectable({ providedIn: 'root' })
export class BudgetStateStore implements OnDestroy {
  private readonly service = inject(BudgetService);
  private readonly transparency = inject(BudgetTransparencyService);
  private readonly i18n = inject(I18nService);

  // ---- Public state signals -----------------------------------------------

  readonly loading = signal(true);
  readonly error = signal('');
  readonly overview = signal<BudgetOverview | null>(null);
  readonly analysis = signal<BudgetAnalysis | null>(null);
  readonly years = signal<string[]>([]);
  readonly selectedYear = signal('');
  /** Years cloned forward and not yet published — listed only in staff mode (Finance Portal). */
  readonly draftYears = signal<ReadonlySet<string>>(new Set());
  /** Staff mode (Finance Portal) lists unpublished years and loads the full
   * figures the editors save from; the public hub never uses it. */
  private staff = false;
  /** CAG monthly accounts (official provisional actuals) for the selected
   * year and for the year before it, for same-month comparisons. `undefined`
   * while loading, `null` when unavailable. */
  readonly monthly = signal<MonthlyActualsResponse | null | undefined>(undefined);
  readonly monthlyPrev = signal<MonthlyActualsResponse | null | undefined>(undefined);

  /** Publication stage for the selected state source. This is derived from
   * provenance instead of assuming every fiscal year is an RBE. */
  readonly isRevisedEstimate = computed(() => {
    const state = this.overview()?.state;
    if (!state) return false;
    return /revised|\brbe\b/i.test(`${state.note} ${state.secondarySourceUrl}`);
  });
  readonly estimateStageShort = computed(() => this.isRevisedEstimate() ? 'RBE' : 'BE');
  readonly estimateStage = computed(() => this.isRevisedEstimate()
    ? 'Revised Budget Estimate (RBE)'
    : 'Budget Estimate (BE)');

  // ---- Private bookkeeping ------------------------------------------------

  private es?: EventSource;
  private liveTimer: ReturnType<typeof setTimeout> | null = null;
  private initialised = false;

  // ---- Lifecycle ----------------------------------------------------------

  /**
   * Call from the hub component's ngOnInit.
   * Idempotent for data — repeated calls don't duplicate the year fetch; the
   * live stream is (re)connected if a previous page closed it.
   */
  init(): void {
    this.connectLive();
    if (this.initialised) return;
    this.initialised = true;
    this.loadYears();
  }

  /**
   * Staff mode (Finance Portal: true; public hub: false). In staff mode the
   * year list includes drafts (years cloned forward and not yet published)
   * and the overview is the full one — opening debt and actuals without a
   * source — so an editor never saves back the public projection. Changing
   * it after init() reloads, keeping the selected year if still listed.
   */
  setStaffMode(on: boolean): void {
    if (on === this.staff) return;
    this.staff = on;
    if (!on) this.draftYears.set(new Set());
    if (this.initialised) {
      this.overview.set(null);
      this.loadYears();
    }
  }

  /** Reload the year list (after a year is created or published). */
  reloadYears(): void {
    if (this.initialised) this.loadYears();
  }

  private loadYears(): void {
    if (this.staff) {
      this.service.adminYears().subscribe({
        next: (ys) => this.draftYears.set(new Set((ys ?? []).filter((y) => y.status === 'draft').map((y) => y.fiscalYear))),
        error: () => this.draftYears.set(new Set()),
      });
    }
    this.service.years(this.staff).subscribe({
      next: (ys) => {
        const list = ys ?? [];
        this.years.set(list);
        const cur = this.selectedYear();
        this.selectedYear.set(cur && list.includes(cur) ? cur : this.defaultYear(list));
        this.load();
      },
      error: () => {
        // If years endpoint fails, still try to load with the current year.
        this.selectedYear.set(this.currentFiscalYear());
        this.load();
      },
    });
  }

  /**
   * SSE: reload whenever any department publishes a budget change. Opens after
   * {@link BUDGET_LIVE_DELAY_MS} (browser only — no EventSource during SSR);
   * idempotent while connected or pending.
   */
  connectLive(): void {
    if (typeof EventSource === 'undefined' || this.es || this.liveTimer) return;
    this.liveTimer = setTimeout(() => {
      this.liveTimer = null;
      this.es = new EventSource(`${environment.apiUrl}/budget/stream`);
      this.es.onmessage = () => this.load();
    }, BUDGET_LIVE_DELAY_MS);
  }

  /** Close the live stream (or cancel a pending open) — the hub calls this on destroy. */
  disconnectLive(): void {
    if (this.liveTimer) clearTimeout(this.liveTimer);
    this.liveTimer = null;
    this.es?.close();
    this.es = undefined;
  }

  ngOnDestroy(): void {
    this.disconnectLive();
  }

  // ---- Actions ------------------------------------------------------------

  setYear(year: string): void {
    this.selectedYear.set(year);
    this.load();
  }

  load(): void {
    const year = this.selectedYear();
    // Responses for a year the reader has already moved away from are dropped,
    // so a slow earlier request can never overwrite the newer year's figures.
    const current = () => this.selectedYear() === year;
    this.loading.set(true);
    this.service.overview(year || undefined, this.staff).subscribe({
      next: (ov) => {
        if (!current()) return;
        this.overview.set(ov);
        this.loading.set(false);
      },
      error: () => {
        if (!current()) return;
        this.error.set(this.i18n.t('Could not load the budget dashboard.'));
        this.loading.set(false);
      },
    });
    this.service.analysis(year || undefined).subscribe({
      next: (a) => { if (current()) this.analysis.set(a); },
      error: () => { if (current()) this.analysis.set(null); },
    });
    this.loadMonthly(year);
  }

  /** CAG's monthly accounts change at most once a month, so they are fetched
   * once per selected year (not on every live budget update). */
  private monthlyYear = '';
  private loadMonthly(year: string): void {
    if (!year || year === this.monthlyYear) return;
    this.monthlyYear = year;
    this.monthly.set(undefined);
    this.monthlyPrev.set(undefined);
    const prev = previousFiscalYear(year);
    this.transparency.monthlyActuals(year).subscribe({
      next: (d) => { if (this.monthlyYear === year) this.monthly.set(d.months.length ? d : null); },
      error: () => { if (this.monthlyYear === year) this.monthly.set(null); },
    });
    if (!prev) { this.monthlyPrev.set(null); return; }
    this.transparency.monthlyActuals(prev).subscribe({
      // The API falls back to another year when one is unknown; keep only an exact match.
      next: (d) => { if (this.monthlyYear === year) this.monthlyPrev.set(d.fiscalYear === prev && d.months.length ? d : null); },
      error: () => { if (this.monthlyYear === year) this.monthlyPrev.set(null); },
    });
  }

  // ---- Shared computed signals (used by multiple child tabs) --------------

  /** Public totals use only source-linked actuals; raw evidence-missing ledger
   * entries remain available to authorised reviewers but are not published as fact. */
  readonly consolidated = computed(() => {
    const ds = this.overview()?.departments ?? [];
    const sum = (f: (d: DepartmentBudget) => number) => ds.reduce((a, d) => a + (f(d) || 0), 0);
    const allocated = sum((d) => d.allocated);
    const expenditure = sum((d) => d.sourceLinkedSpentToDate);
    const evidenceLinkedDepartments = ds.filter((d) =>
      d.actualsEvidenceStatus === 'source_linked' || d.actualsEvidenceStatus === 'mixed'
    ).length;
    const evidenceMissingDepartments = ds.filter((d) => d.actualsEvidenceStatus === 'evidence_missing').length;
    return {
      allocated,
      income: sum((d) => d.sourceLinkedIncome),
      expenditure,
      borrowed: sum((d) => d.sourceLinkedBorrowed),
      repaid: sum((d) => d.sourceLinkedRepaid),
      utilisation: allocated > 0 ? (expenditure * 100) / allocated : 0,
      evidenceLinkedDepartments,
      evidenceMissingDepartments,
    };
  });

  sourceLinkedUtilisation(d: DepartmentBudget): number {
    return d.allocated > 0 ? (d.sourceLinkedSpentToDate * 100) / d.allocated : 0;
  }

  // ---- Shared utility methods (pure, format helpers) ----------------------

  /** Format a ₹-crore amount compactly: lakh-crore for large totals. */
  formatCr(v: number | null | undefined): string {
    if (v == null) return '—';
    if (Math.abs(v) >= 100000) return '₹' + (v / 100000).toFixed(2) + ' L cr';
    return '₹' + Math.round(v).toLocaleString('en-IN') + ' cr';
  }

  pct(v: number | null | undefined): string {
    if (v == null) return '0%';
    return Math.round(v) + '%';
  }

  /** Clamp a percentage to a 0–100 bar width. */
  barWidth(v: number | null | undefined): string {
    if (v == null) return '0%';
    return Math.max(0, Math.min(100, v)) + '%';
  }

  /** A figure as a share of GSDP, e.g. "28.3% of GSDP". */
  pctOfGsdp(value: number | null | undefined, gsdp: number | null | undefined): string {
    if (!value || !gsdp || gsdp <= 0) return '';
    return ((Math.abs(value) * 100) / gsdp).toFixed(1) + '% of GSDP';
  }

  /** Bar width (0–100%) for a value relative to the largest in a ranking. */
  rankWidth(value: number, list: { value: number }[]): string {
    const max = list.reduce((m, s) => Math.max(m, s.value), 0);
    if (max <= 0) return '0%';
    return Math.max(4, Math.min(100, (value * 100) / max)) + '%';
  }

  // ---- Private helpers ----------------------------------------------------

  /** Current Indian financial year (April–March), e.g. "2026-27". */
  private currentFiscalYear(): string {
    const now = new Date();
    const y = now.getFullYear();
    const start = now.getMonth() >= 3 ? y : y - 1;
    return `${start}-${String(start + 1).slice(-2)}`;
  }

  private defaultYear(years: string[]): string {
    const cur = this.currentFiscalYear();
    if (years.includes(cur)) return cur;
    return years[0] ?? cur;
  }
}

/** "2026-27" → "2025-26"; '' when the label is not a fiscal year. */
export function previousFiscalYear(fy: string): string {
  const m = /^(\d{4})-\d{2}$/.exec(fy);
  if (!m) return '';
  const start = Number(m[1]) - 1;
  return `${start}-${String((start + 1) % 100).padStart(2, '0')}`;
}
