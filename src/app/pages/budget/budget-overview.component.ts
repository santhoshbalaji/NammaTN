import { Component, computed, inject, ChangeDetectionStrategy } from '@angular/core';
import { toSignal } from '@angular/core/rxjs-interop';
import { catchError, of } from 'rxjs';
import { BudgetTransparencyService } from '../../core/budget/budget-transparency.service';
import { HlmAccordionImports } from '@spartan-ng/helm/accordion';
import { BudgetStateStore } from '../../core/budget/budget-state.store';
import { SvgDonutComponent, DonutSegment } from '../../shared/charts/svg-donut.component';
import { AsyncComponent } from '../../ui/async.component';
import { injectDashboardI18n } from '../../ui/dashboard/dashboard.i18n';
import { SourceNoteComponent } from '../../ui/dashboard/source-note.component';
import { PanelComponent } from '../../ui/panel.component';
import { StatTileComponent } from '../../ui/stat-tile.component';
import { budgetAsyncState, gsdpShare } from './budget-format';
import { BudgetInYearComponent } from './budget-in-year.component';
import { indicator, latestMonth } from './budget-in-year';
import { CentralFundsComponent } from './central-funds.component';
import { CentralTransfersComponent } from './central-transfers.component';

/**
 * /budget/overview — headline KPI strip, the official state fiscal position
 * panel (its note in the panel's source-note foot), the two "where the money
 * comes from & goes" donuts (one shared legend each, values in ₹ crore) and a
 * collapsed glossary (helm accordion). Data comes from the hub's BudgetStateStore;
 * the audited "Money from the Union government" panel loads its own (last closed year).
 */
@Component({
  selector: 'app-budget-overview',
  standalone: true,
  imports: [HlmAccordionImports, AsyncComponent, BudgetInYearComponent, CentralFundsComponent, CentralTransfersComponent, PanelComponent, SourceNoteComponent, StatTileComponent, SvgDonutComponent],
  templateUrl: './budget-overview.component.html',
  changeDetection: ChangeDetectionStrategy.Eager,
  styleUrls: ['./budget-common.css', './budget-overview.component.css'],
})
export class BudgetOverviewComponent {
  readonly store = inject(BudgetStateStore);
  readonly i18n = injectDashboardI18n();
  /** Donut legend / tooltip values in ₹ crore (lakh-crore) form. */
  readonly fmtCr = (v: number): string => this.store.formatCr(v);

  readonly state = computed(() => budgetAsyncState(this.store));

  /** CAG's audited Union transfers — the last closed year, whatever year is selected. */
  readonly centralFunds = toSignal(inject(BudgetTransparencyService).centralFunds().pipe(catchError(() => of(null))), { initialValue: null });
  readonly departmentNames = computed<Record<string, string>>(() =>
    Object.fromEntries((this.store.overview()?.departments ?? []).map((d) => [d.departmentSlug, d.departmentName])));

  /** Spent / received / borrowed so far, from CAG's latest monthly accounts. */
  readonly actualTiles = computed(() => {
    const d = this.store.monthly();
    const m = latestMonth(d);
    const t = (k: string) => this.i18n.t(k);
    const asOf = m ? this.monthLabel(m.month) : '';
    const tile = (key: string, label: string, hintOf: (i: NonNullable<ReturnType<typeof indicator>>) => string) => {
      if (d === undefined) return { key, label: t(label), value: '', hint: '', unavailable: false, loading: true };
      const i = indicator(m, key);
      if (!i || i.actual == null) {
        return { key, label: t(label), value: t('Not published'), hint: t('CAG has not published monthly accounts for this year'), unavailable: true, loading: false };
      }
      return { key, label: t(label), value: this.store.formatCr(Math.abs(i.actual)), hint: hintOf(i), unavailable: false, loading: false };
    };
    const ofBudget = (i: { pctOfBudget: number | null }) => i.pctOfBudget == null
      ? this.i18n.tf('to the end of {month}', { month: asOf })
      : this.i18n.tf('{pct}% of the year\u2019s budget, to the end of {month}', { pct: i.pctOfBudget.toFixed(1), month: asOf });
    return [
      tile('total_expenditure', 'Spent so far', ofBudget),
      tile('revenue_receipts', 'Revenue received so far', ofBudget),
      tile('fiscal_balance', 'Borrowed so far', (i) =>
        this.i18n.tf('Fiscal deficit to {month}; {planned} planned for the year', { month: asOf, planned: this.store.formatCr(Math.abs(i.budgetEstimate)) })),
    ];
  });

  monthLabel(month: string): string {
    const [y, mo] = month.split('-').map(Number);
    if (!y || !mo) return month;
    return new Date(Date.UTC(y, mo - 1, 1)).toLocaleDateString(this.i18n.lang() === 'ta' ? 'ta-IN' : 'en-IN', { month: 'long', year: 'numeric', timeZone: 'UTC' });
  }

  /** "27.0% of GSDP" (translated), or '' when GSDP is unknown. */
  gsdpShare(value: number | null | undefined, gsdp: number | null | undefined): string {
    return gsdpShare(value, gsdp, this.i18n.t('of GSDP'));
  }

  /** Segments for the "How ₹1 is mobilised" donut (receipts + gross public debt). */
  readonly mobilisedSlices = computed<DonutSegment[]>(() => {
    const s = this.store.overview()?.state;
    if (!s) return [];
    const grossPublicDebt = s.grossBorrowingsAvailable ? s.grossBorrowings : 0;
    const total = s.ownTaxRevenue + s.ownNonTaxRevenue + s.centralTaxShare + s.grantsInAid + grossPublicDebt;
    if (total <= 0) return [];
    const slices: DonutSegment[] = [
      { label: this.i18n.t('Own tax'), value: s.ownTaxRevenue, colorVar: '--brand' },
      { label: this.i18n.t('Central devolution'), value: s.centralTaxShare, colorVar: '--status-reported-fg' },
      { label: this.i18n.t('Own non-tax'), value: s.ownNonTaxRevenue, colorVar: '--status-pending-fg' },
      { label: this.i18n.t('Grants'), value: s.grantsInAid, colorVar: '--status-resolved-fg' },
    ];
    if (s.grossBorrowingsAvailable) {
      slices.push({ label: this.i18n.t('Public debt'), value: grossPublicDebt, colorVar: '--civic-mid' });
    }
    return slices;
  });

  readonly mobilisedTitle = computed(() => this.store.overview()?.state?.grossBorrowingsAvailable
    ? this.i18n.t('How ₹1 is mobilised')
    : this.i18n.t('Published revenue sources'));


  /** Segments for the "How ₹1 is spent" donut. */
  readonly spentSlices = computed<DonutSegment[]>(() => {
    const s = this.store.overview()?.state;
    if (!s) return [];
    const total = s.subsidies + s.salaries + s.interestPayments + s.capitalExpenditure
      + s.debtRepayment + s.pensions + s.operationsMaintenance + s.loansDisbursed;
    if (total <= 0) return [];
    return [
      { label: this.i18n.t('Subsidies'), value: s.subsidies, colorVar: '--brand' },
      { label: this.i18n.t('Salaries'), value: s.salaries, colorVar: '--status-reported-fg' },
      { label: this.i18n.t('Interest payments'), value: s.interestPayments, colorVar: '--status-critical-fg' },
      { label: this.i18n.t('Capital expenditure'), value: s.capitalExpenditure, colorVar: '--status-resolved-fg' },
      { label: this.i18n.t('Debt repayment'), value: s.debtRepayment, colorVar: '--civic-mid' },
      { label: this.i18n.t('Pensions'), value: s.pensions, colorVar: '--status-verified-fg' },
      { label: this.i18n.t('Operations & maintenance'), value: s.operationsMaintenance, colorVar: '--status-pending-fg' },
      { label: this.i18n.t('Loan disbursals'), value: s.loansDisbursed, colorVar: '--text-muted' },
    ];
  });

  /** English keys — translated in the template (reacts to the language toggle). */
  readonly glossaryTerms = [
    { term: 'GSDP', def: 'Gross State Domestic Product — the total value of goods and services produced in Tamil Nadu in a year; the yardstick used to measure fiscal health.' },
    { term: 'Revenue receipts', def: 'The government\'s regular income — tax collections plus non-tax income plus central transfers — that does not create a future repayment obligation.' },
    { term: 'Own tax revenue', def: 'Taxes the state itself collects: GST/commercial taxes, state excise, stamps & registration, motor-vehicle taxes, and others.' },
    { term: 'Devolution (central tax share)', def: 'Tamil Nadu\'s share of central taxes — income tax, central GST — distributed by the Finance Commission formula.' },
    { term: 'Grants-in-aid', def: 'One-time or project-linked transfers from the Central Government to fund specific programmes; unlike devolution, these are discretionary.' },
    { term: 'Revenue expenditure', def: 'Recurring and service-delivery spending — including salaries, pensions, interest, subsidies and maintenance. It generally does not directly create a government-owned capital asset.' },
    { term: 'Capital expenditure', def: 'Spending that creates or improves long-lived public assets: roads, bridges, buildings, irrigation works, and metro rail. Builds the state\'s future capacity.' },
    { term: 'Committed expenditure', def: 'The core measure used here is salaries, pensions and interest payments. Subsidies and transfers are shown separately because their policy treatment can change.' },
    { term: 'Subsidies', def: 'Government payments that reduce prices for households or businesses: food, electricity, fertiliser, and welfare cash transfers.' },
    { term: 'Revenue deficit', def: 'When revenue receipts fall short of revenue expenditure — the gap must be borrowed, leaving nothing for capital investment.' },
    { term: 'Fiscal deficit', def: 'The total amount the government must borrow in a year because its total spending exceeds its total income (including grants). The key debt metric.' },
    { term: 'Outstanding debt', def: 'The total stock of money the government owes from all past borrowings that has not yet been repaid.' },
    { term: 'Off-budget liabilities / guarantees', def: 'Borrowings by state-owned entities not reflected in the budget, plus guarantees the government has given on their loans — contingent claims on the public purse.' },
    { term: 'Fiscal responsibility framework', def: 'The legal and policy framework used to assess deficit and debt ratios. The applicable target can vary by year and permitted borrowing path, so the dashboard labels reference values rather than issuing a legal-compliance verdict.' },
    { term: 'Budget Estimate (BE)', def: 'The spending and revenue plan approved by the legislature at the start of the financial year — a projection, not a guarantee.' },
    { term: 'Revised Estimate (RE)', def: 'A mid-year update to the Budget Estimate, reflecting actual receipts and revised spending plans. Often differs materially from BE.' },
  ];
}
