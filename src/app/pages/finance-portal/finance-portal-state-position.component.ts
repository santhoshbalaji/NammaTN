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
import { StateBudget, StateBudgetInput } from '../../core/budget/budget.models';
import { I18nService } from '../../core/i18n/i18n.service';
import { HlmButton } from '@spartan-ng/helm/button';
import { HlmLabel } from '@spartan-ng/helm/label';
import { HlmSpinner } from '@spartan-ng/helm/spinner';
import { InputDirective } from '../../ui/input.directive';
import { NoticeComponent } from '../../ui/notice.component';
import { PanelComponent } from '../../ui/panel.component';
import { DashboardPageComponent } from '../../ui/dashboard/dashboard-page.component';
import { PageHeaderComponent } from '../../ui/page-header.component';
import { ToastService } from '../../ui/toast.service';

/** Section grouping for the form layout */
interface FormSection {
  id: string;
  title: string;
  desc: string;
}

@Component({
  selector: 'app-finance-portal-state-position',
  standalone: true,
  imports: [FormsModule, HlmButton, HlmLabel, HlmSpinner, InputDirective, NoticeComponent, DashboardPageComponent, PageHeaderComponent, PanelComponent],
  templateUrl: './finance-portal-state-position.component.html',
  changeDetection: ChangeDetectionStrategy.Eager,
  styleUrls: ['./finance-portal-shared.css', './finance-portal-state-position.component.css'],
})
export class FinancePortalStatePositionComponent implements OnInit {
  private readonly service = inject(BudgetService);
  readonly store = inject(BudgetStateStore);
  readonly i18n = inject(I18nService);
  private readonly toast = inject(ToastService);

  // ---- Form field signals --------------------------------------------------

  // Revenue receipts — top-line
  readonly ownTaxRevenue = signal(0);
  readonly ownNonTaxRevenue = signal(0);
  readonly centralTaxShare = signal(0);
  readonly grantsInAid = signal(0);

  // Own-tax sub-breakdown (must sum to ownTaxRevenue)
  readonly taxCommercial = signal(0);
  readonly taxExcise = signal(0);
  readonly taxStamps = signal(0);
  readonly taxVehicles = signal(0);
  readonly taxOther = signal(0);

  // Expenditure
  readonly revenueExpenditure = signal(0);
  readonly capitalExpenditure = signal(0);
  readonly loansDisbursed = signal(0);

  // Committed expenditure breakdown
  readonly salaries = signal(0);
  readonly pensions = signal(0);
  readonly interestPayments = signal(0);
  readonly subsidies = signal(0);
  readonly operationsMaintenance = signal(0);
  readonly debtRepayment = signal(0);

  // Debt & economy
  readonly gsdp = signal(0);
  readonly outstandingDebt = signal(0);
  readonly broaderDebtExposure = signal(0);
  readonly netBorrowings = signal(0);

  // Provenance
  readonly note = signal('');
  readonly sourceUrl = signal('');

  // ---- UI state -----------------------------------------------------------
  readonly saving = signal(false);
  readonly saveError = signal('');
  readonly saveSuccess = signal(false);

  // ---- Derived / computed live values -------------------------------------

  /** Sum of own-tax components (should equal ownTaxRevenue). */
  readonly taxComponentSum = computed(
    () =>
      this.taxCommercial() +
      this.taxExcise() +
      this.taxStamps() +
      this.taxVehicles() +
      this.taxOther(),
  );

  /** Mismatch between own-tax total and component sum (0 = clean). */
  readonly taxMismatch = computed(
    () => Math.abs(this.ownTaxRevenue() - this.taxComponentSum()) > 0.5,
  );

  /** Total revenue receipts. */
  readonly totalRevenueReceipts = computed(
    () =>
      this.ownTaxRevenue() +
      this.ownNonTaxRevenue() +
      this.centralTaxShare() +
      this.grantsInAid(),
  );

  /** Core committed expenditure: salaries, pensions and interest. */
  readonly committedSum = computed(
    () =>
      this.salaries() +
      this.pensions() +
      this.interestPayments(),
  );

  /** Revenue deficit (positive = deficit, negative = surplus). */
  readonly revenueDeficit = computed(
    () => this.revenueExpenditure() - this.totalRevenueReceipts(),
  );

  /** The legacy API field named netBorrowings stores the published fiscal
   * deficit. A fallback derivation is retained for new rows. */
  readonly fiscalDeficit = computed(() => {
    if (this.netBorrowings() > 0) return this.netBorrowings();
    return (
      this.revenueExpenditure() +
      this.capitalExpenditure() +
      this.loansDisbursed() -
      this.totalRevenueReceipts()
    );
  });

  readonly revenueDeficitPctGsdp = computed(() => {
    const gsdp = this.gsdp();
    if (!gsdp) return null;
    return (Math.abs(this.revenueDeficit()) * 100) / gsdp;
  });

  readonly fiscalDeficitPctGsdp = computed(() => {
    const gsdp = this.gsdp();
    if (!gsdp) return null;
    return (Math.abs(this.fiscalDeficit()) * 100) / gsdp;
  });

  readonly sections: FormSection[] = [
    { id: 'receipts', title: 'Revenue receipts', desc: 'Own tax, central devolution and grants received by the state.' },
    { id: 'expenditure', title: 'Expenditure', desc: 'Revenue, capital and loan outflows for the financial year.' },
    { id: 'debt', title: 'Deficits, debt & economy', desc: 'GSDP, borrowings and liability exposure. Deficits are derived live.' },
    { id: 'provenance', title: 'Provenance', desc: 'Source document and editorial note.' },
  ];

  // ---- Lifecycle ----------------------------------------------------------

  ngOnInit(): void {
    this.store.init();
    this.prefillFromStore();
    // When the selected year changes, re-prefill.
    // We watch via the store's selectedYear signal in the template, but we
    // also need to reload when the FY picker changes.
    this.watchYear();
  }

  private prefillFromStore(): void {
    const state = this.store.overview()?.state;
    if (state) this.applyState(state);
  }

  private lastWatchedYear = '';
  private watchYear(): void {
    // Poll via Angular's reactive graph: the template calls selectedYear()
    // but here we need an effect-like pattern. We use a computed + load.
    const tick = () => {
      const yr = this.store.selectedYear();
      if (yr && yr !== this.lastWatchedYear) {
        this.lastWatchedYear = yr;
        this.loadForYear(yr);
      }
      requestAnimationFrame(tick);
    };
    requestAnimationFrame(tick);
  }

  private loadForYear(year: string): void {
    this.service.overview(year).subscribe({
      next: (ov) => {
        if (ov?.state) this.applyState(ov.state);
        else this.resetForm();
      },
      error: () => this.resetForm(),
    });
  }

  private applyState(s: StateBudget): void {
    this.ownTaxRevenue.set(s.ownTaxRevenue ?? 0);
    this.ownNonTaxRevenue.set(s.ownNonTaxRevenue ?? 0);
    this.centralTaxShare.set(s.centralTaxShare ?? 0);
    this.grantsInAid.set(s.grantsInAid ?? 0);
    this.taxCommercial.set(s.taxCommercial ?? 0);
    this.taxExcise.set(s.taxExcise ?? 0);
    this.taxStamps.set(s.taxStamps ?? 0);
    this.taxVehicles.set(s.taxVehicles ?? 0);
    this.taxOther.set(s.taxOther ?? 0);
    this.revenueExpenditure.set(s.revenueExpenditure ?? 0);
    this.capitalExpenditure.set(s.capitalExpenditure ?? 0);
    this.loansDisbursed.set(s.loansDisbursed ?? 0);
    this.salaries.set(s.salaries ?? 0);
    this.pensions.set(s.pensions ?? 0);
    this.interestPayments.set(s.interestPayments ?? 0);
    this.subsidies.set(s.subsidies ?? 0);
    this.operationsMaintenance.set(s.operationsMaintenance ?? 0);
    this.debtRepayment.set(s.debtRepayment ?? 0);
    this.gsdp.set(s.gsdp ?? 0);
    this.outstandingDebt.set(s.outstandingDebt ?? 0);
    this.broaderDebtExposure.set(s.broaderDebtExposure ?? 0);
    this.netBorrowings.set(s.netBorrowings ?? 0);
    this.note.set(s.note ?? '');
    this.sourceUrl.set(s.sourceUrl ?? '');
    this.saveError.set('');
    this.saveSuccess.set(false);
  }

  private resetForm(): void {
    this.applyState({} as StateBudget);
  }

  // ---- Actions ------------------------------------------------------------

  onFieldChange(sig: ReturnType<typeof signal<number>>, event: Event): void {
    const val = parseFloat((event.target as HTMLInputElement).value);
    sig.set(isNaN(val) ? 0 : val);
  }

  onTextChange(sig: ReturnType<typeof signal<string>>, event: Event): void {
    sig.set((event.target as HTMLInputElement | HTMLTextAreaElement).value);
  }

  save(): void {
    if (this.saving()) return;
    this.saving.set(true);
    this.saveError.set('');
    this.saveSuccess.set(false);

    const fy = this.store.selectedYear();
    if (!fy) {
      this.saveError.set(this.i18n.t('No financial year selected.'));
      this.saving.set(false);
      return;
    }

    const input: StateBudgetInput = {
      fiscalYear: fy,
      ownTaxRevenue: this.ownTaxRevenue(),
      ownNonTaxRevenue: this.ownNonTaxRevenue(),
      centralTaxShare: this.centralTaxShare(),
      grantsInAid: this.grantsInAid(),
      revenueExpenditure: this.revenueExpenditure(),
      capitalExpenditure: this.capitalExpenditure(),
      loansDisbursed: this.loansDisbursed(),
      netBorrowings: this.netBorrowings(),
      outstandingDebt: this.outstandingDebt(),
      gsdp: this.gsdp(),
      note: this.note(),
      sourceUrl: this.sourceUrl(),
      salaries: this.salaries(),
      pensions: this.pensions(),
      interestPayments: this.interestPayments(),
      subsidies: this.subsidies(),
      operationsMaintenance: this.operationsMaintenance(),
      debtRepayment: this.debtRepayment(),
      taxCommercial: this.taxCommercial(),
      taxExcise: this.taxExcise(),
      taxStamps: this.taxStamps(),
      taxVehicles: this.taxVehicles(),
      taxOther: this.taxOther(),
      broaderDebtExposure: this.broaderDebtExposure(),
    };

    this.service.updateState(input).subscribe({
      next: () => {
        this.saveSuccess.set(true);
        this.toast.success(this.i18n.t('Saved successfully. The public budget page and Home will reflect these figures.'));
        this.saving.set(false);
        // Refresh the store so Home + public page pick up the change.
        this.store.load();
      },
      error: (err) => {
        const msg =
          err?.error?.error ||
          err?.message ||
          this.i18n.t('Could not save. Check your connection and try again.');
        this.saveError.set(msg);
        this.saving.set(false);
      },
    });
  }

  // ---- Formatting helpers -------------------------------------------------

  formatCr(v: number | null | undefined): string {
    return this.store.formatCr(v);
  }

  formatPct(v: number | null): string {
    if (v == null) return '—';
    return v.toFixed(2) + '%';
  }

  deficitLabel(v: number): string {
    return v > 0 ? this.i18n.t('Deficit') : this.i18n.t('Surplus');
  }

  isDeficit(v: number): boolean {
    return v > 0;
  }
}
