import { Component, computed, inject, ChangeDetectionStrategy } from '@angular/core';
import { HlmProgress, HlmProgressIndicator } from '@spartan-ng/helm/progress';
import { BudgetStateStore } from '../../core/budget/budget-state.store';
import { BarListComponent, BarListRow } from '../../shared/charts/bar-list.component';
import { AsyncComponent } from '../../ui/async.component';
import { ChartLegendComponent, type ChartLegendItem } from '../../ui/chart-legend.component';
import { injectDashboardI18n } from '../../ui/dashboard/dashboard.i18n';
import { SourceNoteComponent } from '../../ui/dashboard/source-note.component';
import { PanelComponent } from '../../ui/panel.component';
import { NoticeComponent } from '../../ui/notice.component';
import { StatTileComponent } from '../../ui/stat-tile.component';
import { budgetAsyncState } from './budget-format';
import { BudgetMonthlyActualsComponent } from './budget-monthly-actuals.component';

/**
 * /budget/spending — own-tax breakdown, core committed expenditure (helm
 * progress against receipts), the capital/revenue/loans outlay mix and the
 * major-sector allocations, each a `ui-panel` (level 2); the outlay-mix legend
 * is the shared `ui-chart-legend`.
 */
@Component({
  selector: 'app-budget-spending',
  standalone: true,
  imports: [
    HlmProgress, HlmProgressIndicator, AsyncComponent, ChartLegendComponent, NoticeComponent, PanelComponent, SourceNoteComponent,
    StatTileComponent, BarListComponent, BudgetMonthlyActualsComponent,
  ],
  templateUrl: './budget-spending.component.html',
  changeDetection: ChangeDetectionStrategy.Eager,
  styleUrls: ['./budget-common.css', './budget-spending.component.css'],
})
export class BudgetSpendingComponent {
  readonly store = inject(BudgetStateStore);
  readonly i18n = injectDashboardI18n();
  readonly Math = Math;
  /** English keys with apostrophes (kept out of template attribute quoting). */
  readonly copy = {
    ownTaxTitle: "State's own-tax revenue breakdown",
    ownTaxNote: "Category amounts are derived from the Citizen Budget's rounded percentage shares and may not match detailed accounts to the last crore.",
  };
  readonly state = computed(() => budgetAsyncState(this.store));

  /** Rows for the own-tax breakdown bar chart. */
  readonly ownTaxBars = computed<BarListRow[]>(() => {
    const s = this.store.overview()?.state;
    if (!s || s.ownTaxRevenue <= 0) return [];
    return [
      { label: this.i18n.t('Commercial taxes (GST/VAT)'), count: s.taxCommercial },
      { label: this.i18n.t('State excise'), count: s.taxExcise },
      { label: this.i18n.t('Stamps & registration'), count: s.taxStamps },
      { label: this.i18n.t('Motor vehicles'), count: s.taxVehicles },
      { label: this.i18n.t('Others'), count: s.taxOther },
    ];
  });

  /** Committed-expenditure callout. */
  readonly committedCallout = computed(() => {
    const s = this.store.overview()?.state;
    if (!s) return null;
    const committed = s.salaries + s.pensions + s.interestPayments;
    const receipts = s.ownTaxRevenue + s.ownNonTaxRevenue + s.centralTaxShare + s.grantsInAid;
    const pctOfReceipts = receipts > 0 ? (committed * 100) / receipts : 0;
    return { committed, receipts, pctOfReceipts, subsidies: s.subsidies };
  });

  /** Aggregate department allocations by sector, sorted descending. */
  readonly sectorRollup = computed(() => {
    const ov = this.store.overview();
    const official = ov?.sectorAllocations ?? [];
    if (official.length) {
      const total = official.reduce((sum, row) => sum + row.allocation, 0);
      return official
        .map((row) => ({
          name: row.sector,
          value: row.allocation,
          sharePct: total > 0 ? (row.allocation * 100) / total : 0,
        }))
        .sort((a, b) => b.value - a.value);
    }

    const depts = ov?.departments ?? [];
    const map = new Map<string, number>();
    for (const d of depts) {
      const sector = d.sector || 'General & Fiscal Services';
      map.set(sector, (map.get(sector) ?? 0) + d.allocated);
    }
    const total = Array.from(map.values()).reduce((a, v) => a + v, 0);
    return Array.from(map.entries())
      .map(([name, value]) => ({ name, value, sharePct: total > 0 ? (value * 100) / total : 0 }))
      .sort((a, b) => b.value - a.value);
  });

  /** Sector rollup mapped to bar-list rows (label/count). */
  readonly sectorBars = computed<BarListRow[]>(() =>
    this.sectorRollup().map((s) => ({ label: s.name, count: s.value }))
  );

  /**
   * Breaks total outlay into revenue / capital / loans and surfaces the
   * planned outlay split without treating revenue services as waste or estimates
   * as actual expenditure.
   */
  readonly capitalVsRevenue = computed(() => {
    const s = this.store.overview()?.state;
    const depts = this.store.overview()?.departments ?? [];
    if (!s || s.revenueExpenditure <= 0) return null;

    const rev = s.revenueExpenditure;
    const cap = s.capitalExpenditure;
    const loans = s.loansDisbursed;
    const total = rev + cap + loans;
    if (total <= 0) return null;

    const revPct = (rev / total) * 100;
    const capPct = (cap / total) * 100;
    const loansPct = (loans / total) * 100;

    // Top 5 departments by allocatedCapital.
    const topCapex = depts
      .filter((d) => d.allocatedCapital > 0)
      .sort((a, b) => b.allocatedCapital - a.allocatedCapital)
      .slice(0, 5)
      .map((d) => ({ name: d.departmentName, value: d.allocatedCapital }));

    return { rev, cap, loans, total, revPct, capPct, loansPct, topCapex };
  });

  /** Top capital-spending departments mapped to bar-list rows. */
  readonly topCapexBars = computed<BarListRow[]>(() =>
    (this.capitalVsRevenue()?.topCapex ?? []).map((d) => ({ label: d.name.replace(' Department', ''), count: d.value }))
  );

  /** The capital / revenue / loans split as legend rows (value, share, what it is). */
  mixLegend(cv: { rev: number; cap: number; loans: number; revPct: number; capPct: number; loansPct: number }): ChartLegendItem[] {
    return [
      { label: this.i18n.t('Revenue expenditure') + ' ' + this.i18n.t('(recurring)'), colorVar: '--caprev-rev', value: this.store.formatCr(cv.rev), share: +cv.revPct.toFixed(1),
        note: this.i18n.t('Public services, staff, pensions, interest, subsidies and maintenance; generally not a direct government-owned asset') },
      { label: this.i18n.t('Capital expenditure') + ' ' + this.i18n.t('(asset-creating)'), colorVar: '--caprev-cap', value: this.store.formatCr(cv.cap), share: +cv.capPct.toFixed(1),
        note: this.i18n.t('Roads, metro, buildings, irrigation — lasting public assets') },
      { label: this.i18n.t('Net loans disbursed'), colorVar: '--caprev-loans', value: this.store.formatCr(cv.loans), share: +cv.loansPct.toFixed(1),
        note: this.i18n.t('Loans to state-owned entities and local bodies') },
    ];
  }
}
