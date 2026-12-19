import { Component, computed, inject, OnInit, signal, ChangeDetectionStrategy } from '@angular/core';
import { RouterLink } from '@angular/router';
import {
  LucideDynamicIcon,
  LucideBarChart2,
  LucideBuilding,
  LucideCalendarRange,
  LucideChartArea,
  LucideTrendingUp,
  provideLucideIcons,
  type LucideIcon,
} from '@lucide/angular';
import { BudgetStateStore } from '../../core/budget/budget-state.store';
import { BudgetService, ActivityEntry } from '../../core/budget/budget.service';
import { I18nService } from '../../core/i18n/i18n.service';
import { HlmBadge } from '@spartan-ng/helm/badge';
import { AsyncComponent } from '../../ui/async.component';
import { ListCardComponent } from '../../ui/list-card.component';
import { NoticeComponent } from '../../ui/notice.component';
import { SourceNoteComponent } from '../../ui/dashboard/source-note.component';
import { DashboardPageComponent } from '../../ui/dashboard/dashboard-page.component';
import { PageHeaderComponent } from '../../ui/page-header.component';
import { PanelComponent } from '../../ui/panel.component';
import { StatTileComponent } from '../../ui/stat-tile.component';

interface QuickLink {
  label: string;
  desc: string;
  icon: LucideIcon;
  link: string;
}

@Component({
  selector: 'app-finance-portal-home',
  standalone: true,
  imports: [LucideDynamicIcon, HlmBadge, AsyncComponent, ListCardComponent, NoticeComponent, DashboardPageComponent, PageHeaderComponent, PanelComponent, StatTileComponent, SourceNoteComponent],
  providers: [
    provideLucideIcons(
      LucideBarChart2,
      LucideBuilding,
      LucideCalendarRange,
      LucideChartArea,
      LucideTrendingUp,
    ),
  ],
  templateUrl: './finance-portal-home.component.html',
  changeDetection: ChangeDetectionStrategy.Eager,
  styleUrl: './finance-portal-home.component.css',
})
export class FinancePortalHomeComponent implements OnInit {
  readonly store = inject(BudgetStateStore);
  private readonly budgetService = inject(BudgetService);
  readonly i18n = inject(I18nService);
  readonly Math = Math;

  // ---- Recent changes feed ------------------------------------------------
  readonly activity = signal<ActivityEntry[]>([]);
  readonly activityLoading = signal(false);
  readonly activityError = signal('');

  /** Headline cards drawn from the budget overview + analysis. */
  readonly headlines = computed(() => {
    const ov = this.store.overview();
    const an = this.store.analysis();
    if (!ov) return null;

    const revenueDeficit = ov.revenueDeficit ?? 0;
    const fiscalDeficit = ov.fiscalDeficit ?? 0;
    const outstandingDebt = ov.state?.outstandingDebt ?? an?.closingDebt ?? 0;

    return {
      revenueReceipts: ov.revenueReceipts,
      totalOutlay: ov.totalOutlay,
      revenueDeficit,
      fiscalDeficit,
      outstandingDebt,
    };
  });

  /** "What's in the system" summary row. */
  readonly systemSummary = computed(() => {
    const ov = this.store.overview();
    const an = this.store.analysis();
    if (!ov && !an) return null;
    return {
      departmentCount: an?.departmentCount ?? ov?.departments?.length ?? 0,
      lastUpdatedByName: ov?.lastUpdatedByName ?? '—',
      lastUpdatedAt: ov?.lastUpdatedAt ?? null,
    };
  });

  /** Editor quick-links — all live in P0–P5. */
  readonly quickLinks: QuickLink[] = [
    { label: this.i18n.t('State position editor'), desc: this.i18n.t('Update consolidated revenue, expenditure & deficit figures'), icon: LucideChartArea, link: '/finance-portal/state-position' },
    { label: this.i18n.t('Department allocations'), desc: this.i18n.t('Set demand-for-grants and capital / revenue split by department'), icon: LucideBuilding, link: '/finance-portal/departments' },
    { label: this.i18n.t('Quarterly actuals'), desc: this.i18n.t('Record quarter-by-quarter income, expenditure & borrowings'), icon: LucideCalendarRange, link: '/finance-portal/quarterly' },
    { label: this.i18n.t('Scheme budgets'), desc: this.i18n.t('Wire scheme commitments to fiscal-year allocations'), icon: LucideBarChart2, link: '/finance-portal/schemes' },
    { label: this.i18n.t('Fiscal trends'), desc: this.i18n.t('Edit the multi-year trajectory + clone a financial year forward'), icon: LucideTrendingUp, link: '/finance-portal/trends' },
  ];

  ngOnInit(): void {
    this.store.init();
    this.loadActivity();
  }

  reloadActivity(): void { this.loadActivity(); }

  private loadActivity(): void {
    this.activityLoading.set(true);
    this.activityError.set('');
    this.budgetService.activityFeed(10).subscribe({
      next: (entries) => {
        this.activity.set(entries ?? []);
        this.activityLoading.set(false);
      },
      error: () => {
        this.activityError.set(this.i18n.t('Could not load recent changes.'));
        this.activityLoading.set(false);
      },
    });
  }

  formatCr(v: number | null | undefined): string {
    return this.store.formatCr(v);
  }

  formatDate(iso: string | null | undefined): string {
    if (!iso) return '—';
    return new Date(iso).toLocaleDateString('en-IN', { day: 'numeric', month: 'short', year: 'numeric' });
  }

  /** Sign-sensitive label: in this payload a positive value is a deficit (the amount
   *  to be financed); a negative value would be a surplus. */
  deficitLabel(v: number): string {
    return v > 0 ? this.i18n.t('Deficit') : this.i18n.t('Surplus');
  }

  isDeficit(v: number): boolean {
    return v > 0;
  }
}
