import { ChangeDetectionStrategy, Component, computed, inject } from '@angular/core';
import { LucideInfo, provideLucideIcons } from '@lucide/angular';
import { HlmProgress, HlmProgressIndicator } from '@spartan-ng/helm/progress';
import { BudgetStateStore } from '../../core/budget/budget-state.store';
import type { MonthlyActuals, MonthlyActualsResponse, MonthlyIndicator } from '../../core/budget/budget-transparency.models';
import { injectDashboardI18n } from '../../ui/dashboard/dashboard.i18n';
import { SourceNoteComponent, type SourceLink } from '../../ui/dashboard/source-note.component';
import { DataTableCellDirective, DataTableComponent, type DataTableColumn } from '../../ui/data-table.component';
import { NoticeComponent } from '../../ui/notice.component';
import { PanelComponent } from '../../ui/panel.component';
import { StatTileComponent } from '../../ui/stat-tile.component';

/** Lines shown in the table, in CAG's order (sub-lines indented). */
const TABLE_KEYS: readonly { key: string; sub?: boolean }[] = [
  { key: 'revenue_receipts' },
  { key: 'tax_revenue', sub: true },
  { key: 'non_tax_revenue', sub: true },
  { key: 'grants_in_aid', sub: true },
  { key: 'borrowings' },
  { key: 'revenue_expenditure' },
  { key: 'interest', sub: true },
  { key: 'salaries', sub: true },
  { key: 'pension', sub: true },
  { key: 'subsidy', sub: true },
  { key: 'capital_expenditure' },
  { key: 'loans_disbursed' },
  { key: 'revenue_balance' },
  { key: 'fiscal_balance' },
];

const LABELS: Record<string, string> = {
  revenue_receipts: 'Revenue receipts',
  tax_revenue: 'Tax revenue (incl. share of Union taxes)',
  non_tax_revenue: 'Non-tax revenue',
  grants_in_aid: 'Grants from the Union',
  borrowings: 'Borrowings and other liabilities',
  revenue_expenditure: 'Revenue expenditure',
  interest: 'Interest payments',
  salaries: 'Salaries and wages',
  pension: 'Pensions',
  subsidy: 'Subsidies',
  capital_expenditure: 'Capital expenditure',
  loans_disbursed: 'Loans and advances given',
  revenue_balance: 'Revenue deficit (−)',
  fiscal_balance: 'Fiscal deficit (−)',
};

const TREND_KEYS = ['revenue_receipts', 'revenue_expenditure', 'capital_expenditure'] as const;

interface Row extends MonthlyIndicator {
  sub: boolean;
}

interface TrendRow {
  month: string;
  values: Record<string, number | null>;
}

/**
 * "Spending so far this year" — CAG's Monthly Key Indicators for Tamil Nadu:
 * the state's official in-year receipts and spending to the end of the latest
 * month, against the Budget Estimates column CAG uses. State-level only.
 */
@Component({
  selector: 'app-budget-monthly-actuals',
  standalone: true,
  imports: [
    HlmProgress, HlmProgressIndicator, DataTableComponent, DataTableCellDirective, NoticeComponent, PanelComponent,
    SourceNoteComponent, StatTileComponent,
  ],
  providers: [provideLucideIcons(LucideInfo)],
  changeDetection: ChangeDetectionStrategy.OnPush,
  styleUrls: ['./budget-common.css'],
  styles: [`
    .bma-body { display: flex; flex-direction: column; gap: var(--ds-space-md); min-width: 0; }
    .bma-label { display: inline-block; }
    .bma-label[data-sub='true'] { padding-left: var(--ds-space-md); color: var(--text-secondary); }
    .bma-pct { display: inline-flex; align-items: center; gap: var(--ds-space-xs); justify-content: flex-end; min-width: 7rem; }
    .bma-bar { width: 4rem; }
    .bma-fill { background: var(--brand); }
    .bma-muted { color: var(--text-muted); }
  `],
  template: `
    @if (data(); as d) {
      @if (latest(); as m) {
        <ui-panel [level]="2" [title]="i18n.t('Spending so far this year')" [description]="i18n.t('Actuals to the end of') + ' ' + monthLabel(m.month)">
          <div class="bma-body">
            <ui-notice tone="civic" [icon]="'info'">{{ i18n.t(d.budgetBasis) }}</ui-notice>
            <div class="db-kpis">
              @for (k of kpis(); track k.key) {
                <ui-stat-tile wrap [label]="k.label" [value]="k.value" [hint]="k.hint" />
              }
            </div>
            <ui-data-table [columns]="columns()" [rows]="rows()" [paginate]="false" [caption]="i18n.t('Spending so far this year')">
              <ng-template uiCell="label" let-r>
                <span class="bma-label" [attr.data-sub]="r.sub">{{ i18n.t(labelFor(r)) }}</span>
              </ng-template>
              <ng-template uiCell="actual" let-r>
                <span class="num">{{ r.actual === null ? i18n.t('Being compiled') : store.formatCr(mag(r, r.actual)) }}</span>
              </ng-template>
              <ng-template uiCell="pct" let-r>
                @if (r.pctOfBudget !== null) {
                  <span class="bma-pct">
                    <span hlmProgress class="bma-bar" [value]="clamp(r.pctOfBudget)" [attr.aria-label]="i18n.t(labelFor(r))">
                      <span hlmProgressIndicator class="bma-fill"></span>
                    </span>
                    <span class="num">{{ r.pctOfBudget.toFixed(1) }}%</span>
                  </span>
                } @else {
                  <span class="bma-muted">—</span>
                }
              </ng-template>
            </ui-data-table>

            @if (trend().length > 1) {
              <h3 class="bt-subtitle">{{ i18n.t('Month by month (% of budget reached)') }}</h3>
              <ui-data-table [columns]="trendColumns()" [rows]="trend()" [paginate]="false"
                [caption]="i18n.t('Month by month (% of budget reached)')" />
            }
          </div>
          <ui-source-note foot compact [asOf]="monthLabel(m.month)" [asOfLabel]="i18n.t('Accounts to the end of')"
            [sources]="sources(m, d)"
            [coverage]="i18n.t('Un-audited provisional figures published every month by CAG. Department-wise monthly spending is not published, so it is not shown. NammaTN checks for a new month every day.')" />
        </ui-panel>
      }
    }
  `,
})
export class BudgetMonthlyActualsComponent {
  readonly store = inject(BudgetStateStore);
  readonly i18n = injectDashboardI18n();

  /** Loaded once per year by the shared store (also used by Overview). */
  readonly data = computed(() => this.store.monthly() ?? null);

  readonly latest = computed<MonthlyActuals | null>(() => {
    const months = this.data()?.months ?? [];
    return months.length ? months[months.length - 1] : null;
  });

  private ind(m: MonthlyActuals | null, key: string): MonthlyIndicator | undefined {
    return m?.indicators.find((i) => i.key === key);
  }

  readonly kpis = computed(() => {
    const m = this.latest();
    const t = (k: string) => this.i18n.t(k);
    const tile = (key: string, label: string) => {
      const i = this.ind(m, key);
      return {
        key, label: t(label),
        value: i?.actual == null ? '—' : this.store.formatCr(i.actual),
        hint: i?.pctOfBudget == null ? '' : `${i.pctOfBudget.toFixed(1)}% ${t('of budget')}`,
      };
    };
    const fd = this.ind(m, 'fiscal_balance');
    return [
      tile('revenue_receipts', 'Revenue receipts'),
      tile('revenue_expenditure', 'Revenue expenditure'),
      tile('capital_expenditure', 'Capital expenditure'),
      {
        key: 'fiscal_balance', label: t('Fiscal deficit so far'),
        value: fd?.actual == null ? '—' : this.store.formatCr(Math.abs(fd.actual)),
        hint: fd ? `${t('Budgeted for the year')}: ${this.store.formatCr(Math.abs(fd.budgetEstimate))}` : '',
      },
    ];
  });

  readonly rows = computed<Row[]>(() => {
    const m = this.latest();
    if (!m) return [];
    return TABLE_KEYS.flatMap(({ key, sub }) => {
      const i = this.ind(m, key);
      return i ? [{ ...i, sub: !!sub }] : [];
    });
  });

  readonly columns = computed<DataTableColumn<Row>[]>(() => {
    const t = (k: string) => this.i18n.t(k);
    return [
      { key: 'label', header: t('Item'), value: (r) => t(this.labelFor(r)) },
      { key: 'be', header: t('Budget estimate'), align: 'end', value: (r) => this.store.formatCr(this.mag(r, r.budgetEstimate)) },
      { key: 'actual', header: t('Actual to date'), align: 'end', value: (r) => r.actual },
      { key: 'pct', header: t('% of budget'), align: 'end', value: (r) => r.pctOfBudget },
      { key: 'prev', header: t('Same period last year'), align: 'end', value: (r) => (r.prevYearPct == null ? '—' : `${r.prevYearPct.toFixed(1)}%`) },
    ];
  });

  readonly trend = computed<TrendRow[]>(() =>
    (this.data()?.months ?? []).map((m) => ({
      month: m.month,
      values: Object.fromEntries(TREND_KEYS.map((k) => [k, this.ind(m, k)?.pctOfBudget ?? null])),
    })),
  );

  readonly trendColumns = computed<DataTableColumn<TrendRow>[]>(() => {
    const t = (k: string) => this.i18n.t(k);
    const pct = (k: string) => (r: TrendRow) => (r.values[k] == null ? '—' : `${(r.values[k] as number).toFixed(1)}%`);
    return [
      { key: 'month', header: t('Month'), value: (r) => this.monthLabel(r.month) },
      ...TREND_KEYS.map((k) => ({ key: k, header: t(LABELS[k]), align: 'end' as const, value: pct(k) })),
    ];
  });

  /** Deficit rows are labelled "(−)", so their amounts are shown as magnitudes. */
  mag(r: MonthlyIndicator, v: number): number {
    return r.key.endsWith('_balance') ? Math.abs(v) : v;
  }

  labelFor(r: MonthlyIndicator): string {
    return LABELS[r.key] ?? r.label;
  }

  clamp(v: number): number {
    return Math.max(0, Math.min(100, v));
  }

  monthLabel(month: string): string {
    const [y, mo] = month.split('-').map(Number);
    if (!y || !mo) return month;
    return new Date(Date.UTC(y, mo - 1, 1)).toLocaleDateString(this.i18n.lang() === 'ta' ? 'ta-IN' : 'en-IN', { month: 'long', year: 'numeric', timeZone: 'UTC' });
  }

  sources(m: MonthlyActuals, d: MonthlyActualsResponse): SourceLink[] {
    return [
      { label: this.i18n.t('CAG Accounts at a Glance'), href: m.sourceUrl },
      { label: this.i18n.t('All monthly reports'), href: d.listingUrl },
    ];
  }
}
