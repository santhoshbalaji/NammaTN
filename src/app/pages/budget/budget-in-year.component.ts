import { ChangeDetectionStrategy, Component, computed, inject } from '@angular/core';
import { RouterLink } from '@angular/router';
import { HlmButton } from '@spartan-ng/helm/button';
import { BudgetStateStore } from '../../core/budget/budget-state.store';
import { MonthTrendComponent, type MonthTrendSeries } from '../../shared/charts/month-trend.component';
import { injectDashboardI18n } from '../../ui/dashboard/dashboard.i18n';
import { SourceNoteComponent, type SourceLink } from '../../ui/dashboard/source-note.component';
import { DataTableCellDirective, DataTableComponent, type DataTableColumn } from '../../ui/data-table.component';
import { PanelComponent } from '../../ui/panel.component';
import { cumulativePoints, latestMonth, paceRows, shiftYears, type PaceRow } from './budget-in-year';

/** Lines compared with the same months of last year, in CAG's own definitions. */
const PACE_LINES = [
  { key: 'revenue_receipts', label: 'Revenue received' },
  { key: 'tax_revenue', label: 'Tax revenue (incl. share of Union taxes)' },
  { key: 'total_expenditure', label: 'Total spending' },
  { key: 'revenue_expenditure', label: 'Revenue spending' },
  { key: 'capital_expenditure', label: 'Capital spending (assets)' },
  { key: 'fiscal_balance', label: 'Borrowing to cover the gap (fiscal deficit)' },
] as const;

/**
 * "Through the year" on /budget/overview: how much the state has received and
 * spent to the end of the latest month CAG has published, month by month,
 * against the same months of last year. All figures are CAG's un-audited
 * provisional Monthly Key Indicators; the full table is on Receipts & spending.
 */
@Component({
  selector: 'app-budget-in-year',
  standalone: true,
  imports: [RouterLink, HlmButton, MonthTrendComponent, DataTableComponent, DataTableCellDirective, PanelComponent, SourceNoteComponent],
  changeDetection: ChangeDetectionStrategy.OnPush,
  styleUrls: ['./budget-common.css'],
  styles: [`
    .biy-body { display: flex; flex-direction: column; gap: var(--ds-space-md); min-width: 0; }
    .biy-chart h3 { margin: 0 0 var(--ds-space-xs); }
    .biy-up { color: var(--status-resolved-fg); }
    .biy-down { color: var(--status-critical-fg); }
    .biy-muted { color: var(--text-muted); }
  `],
  template: `
    @if (store.monthly(); as d) {
      @if (latest(); as m) {
        <ui-panel [level]="2" [title]="i18n.t('Through the year')"
          [description]="i18n.tf('Money received and spent to the end of {month}, against the same months last year', { month: monthLabel(m.month) })">
          <a actions hlmBtn variant="outline" size="sm" routerLink="/budget/spending">{{ i18n.t('Full monthly accounts') }}</a>
          <div class="biy-body">
            <div class="db-grid">
              <div class="biy-chart">
                <h3 class="bt-subtitle">{{ i18n.t('Spending so far (cumulative)') }}</h3>
                <app-month-trend [series]="spendSeries()" [format]="fmtCr" />
              </div>
              <div class="biy-chart">
                <h3 class="bt-subtitle">{{ i18n.t('Revenue received so far (cumulative)') }}</h3>
                <app-month-trend [series]="receiptSeries()" [format]="fmtCr" />
              </div>
            </div>
            <ui-data-table [columns]="paceColumns()" [rows]="pace()" [paginate]="false"
              [caption]="i18n.t('This year so far against the same months last year')">
              <ng-template uiCell="change" let-r>
                @if (r.change === null) {
                  <span class="biy-muted">—</span>
                } @else {
                  <span class="num" [class.biy-up]="r.change >= 0 && r.key !== 'fiscal_balance'" [class.biy-down]="r.change < 0 && r.key !== 'fiscal_balance'">
                    {{ r.change >= 0 ? '+' : '−' }}{{ abs(r.change).toFixed(1) }}%
                  </span>
                }
              </ng-template>
            </ui-data-table>
            <p class="bt-note bt-note--muted">{{ i18n.t(d.budgetBasis) }}</p>
          </div>
          <ui-source-note foot compact [asOf]="monthLabel(m.month)" [asOfLabel]="i18n.t('Accounts to the end of')"
            [sources]="sources()"
            [coverage]="i18n.t('Un-audited provisional state accounts published every month by CAG; each month is the total from April to that month. Department-wise monthly spending is not published.')" />
        </ui-panel>
      }
    }
  `,
})
export class BudgetInYearComponent {
  readonly store = inject(BudgetStateStore);
  readonly i18n = injectDashboardI18n();
  readonly fmtCr = (v: number): string => this.store.formatCr(v);

  readonly latest = computed(() => latestMonth(this.store.monthly()));

  private series(key: string): MonthTrendSeries[] {
    const now = this.store.monthly();
    const prev = this.store.monthlyPrev();
    const out: MonthTrendSeries[] = [
      { label: now?.fiscalYear ?? this.i18n.t('This year'), colorVar: '--brand', points: cumulativePoints(now, key) },
    ];
    const last = cumulativePoints(prev, key);
    // Last year's months are moved onto this year's axis (April on April).
    if (prev && last.length) {
      const points = shiftYears(last, 1);
      // Draw last year from April only, so the two lines start together.
      if (points[0]?.month.endsWith('-04')) out.push({ label: prev.fiscalYear, colorVar: '--text-muted', points });
    }
    return out;
  }

  readonly spendSeries = computed(() => this.series('total_expenditure'));
  readonly receiptSeries = computed(() => this.series('revenue_receipts'));

  readonly pace = computed<PaceRow[]>(() =>
    paceRows(this.store.monthly(), this.store.monthlyPrev(), PACE_LINES.map((l) => ({ key: l.key, label: this.i18n.t(l.label) }))));

  readonly paceColumns = computed<DataTableColumn<PaceRow>[]>(() => {
    const t = (k: string) => this.i18n.t(k);
    const cr = (v: number | null) => (v == null ? '—' : this.store.formatCr(v));
    const pct = (v: number | null) => (v == null ? '—' : `${v.toFixed(1)}%`);
    return [
      { key: 'label', header: t('Item'), value: (r) => r.label },
      { key: 'actual', header: t('This year so far'), align: 'end', value: (r) => cr(r.actual) },
      { key: 'lastYear', header: t('Same months last year'), align: 'end', value: (r) => cr(r.lastYear) },
      { key: 'change', header: t('Change'), align: 'end', value: (r) => r.change },
      { key: 'pct', header: t('% of the year’s budget'), align: 'end', value: (r) => pct(r.pctOfBudget) },
      { key: 'prev', header: t('Last year by now'), align: 'end', value: (r) => pct(r.prevYearPct) },
    ];
  });

  readonly sources = computed<SourceLink[]>(() => {
    const d = this.store.monthly();
    const m = this.latest();
    if (!d || !m) return [];
    return [
      { label: this.i18n.t('CAG Accounts at a Glance'), href: m.sourceUrl },
      { label: this.i18n.t('All monthly reports'), href: d.listingUrl },
    ];
  });

  abs(v: number): number {
    return Math.abs(v);
  }

  monthLabel(month: string): string {
    const [y, mo] = month.split('-').map(Number);
    if (!y || !mo) return month;
    return new Date(Date.UTC(y, mo - 1, 1)).toLocaleDateString(this.i18n.lang() === 'ta' ? 'ta-IN' : 'en-IN', { month: 'long', year: 'numeric', timeZone: 'UTC' });
  }
}
