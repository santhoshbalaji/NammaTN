import { Component, OnDestroy, OnInit, computed, inject, ChangeDetectionStrategy } from '@angular/core';
import { RouterLink, RouterOutlet } from '@angular/router';
import { HlmButton } from '@spartan-ng/helm/button';
import { BudgetStateStore } from '../../core/budget/budget-state.store';
import { ChartLegendComponent, type ChartLegendItem } from '../../ui/chart-legend.component';
import { DashboardPageComponent } from '../../ui/dashboard/dashboard-page.component';
import { injectDashboardI18n } from '../../ui/dashboard/dashboard.i18n';
import { SourceNoteComponent, type SourceLink } from '../../ui/dashboard/source-note.component';
import { TabNavComponent, type UiTab } from '../../ui/dashboard/tab-nav.component';
import { PageHeaderComponent } from '../../ui/page-header.component';
import { SelectDirective } from '../../ui/select.directive';

/**
 * /budget — the state-budget hub on `ui-dashboard-page`: the header (the hub's
 * one `<h1>`, no eyebrow; the year's source note with the figure-type key in
 * its meta slot; actions = financial-year select, then the announcements
 * tracker link), `ui-tab-nav` route tabs (no icons, no counts) and the active
 * tab in a child outlet (each tab wraps its content in `.db-body`).
 * The selected year lives in `BudgetStateStore`, so it persists across tabs.
 */
@Component({
  selector: 'app-budget-hub',
  standalone: true,
  imports: [
    RouterLink, RouterOutlet, HlmButton, ChartLegendComponent, DashboardPageComponent, PageHeaderComponent,
    SelectDirective, SourceNoteComponent, TabNavComponent,
  ],
  templateUrl: './budget-hub.component.html',
  changeDetection: ChangeDetectionStrategy.Eager,
  styleUrl: './budget-hub.component.css',
})
export class BudgetHubComponent implements OnInit, OnDestroy {
  readonly store = inject(BudgetStateStore);
  readonly i18n = injectDashboardI18n();

  private readonly tabDefs: readonly { link: string; label: string }[] = [
    { link: '/budget/overview', label: 'Overview' },
    { link: '/budget/spending', label: 'Receipts & spending' },
    { link: '/budget/fiscal-health', label: 'Fiscal health' },
    { link: '/budget/departments', label: 'Departments' },
    { link: '/budget/revisions', label: 'Revision comparison' },
    { link: '/budget/works', label: 'Works' },
    { link: '/budget/local', label: 'My district' },
    { link: '/budget/sources', label: 'Sources & downloads' },
  ];
  /** Section tabs — no icons, no counts (dashboard tab rule). */
  readonly tabs = computed<UiTab[]>(() => this.tabDefs.map((t) => ({ key: t.link, label: this.i18n.t(t.label), link: t.link })));

  /** The selected year's official documents (Citizen Budget / budget highlights, final RBE speech). */
  readonly sources = computed<SourceLink[]>(() => {
    const st = this.store.overview()?.state;
    const out: SourceLink[] = [];
    if (st?.sourceUrl) {
      out.push({ label: this.i18n.t(st.sourceUrl.includes('/budget-highlights/') ? 'Budget highlights' : 'Citizen Budget'), href: st.sourceUrl });
    }
    if (st?.secondarySourceUrl) out.push({ label: this.i18n.t('Final RBE speech'), href: st.secondarySourceUrl });
    return out;
  });

  /** What the three kinds of figures on the hub mean (was the legend-chip row). */
  readonly figureTypes = computed<ChartLegendItem[]>(() => [
    { label: this.i18n.t('Published estimate'), colorVar: '--brand' },
    { label: this.i18n.t('Mapped allocation'), colorVar: '--status-pending-fg' },
    { label: this.i18n.t('Evidence-linked actual'), colorVar: '--status-resolved-fg' },
  ]);

  ngOnInit(): void {
    // Public: published years only, even for signed-in Finance staff.
    this.store.setStaffMode(false);
    this.store.init();
  }

  /** Leaving /budget closes the live stream (the store is a root singleton). */
  ngOnDestroy(): void {
    this.store.disconnectLive();
  }

  onYearChange(year: string): void {
    if (year && year !== this.store.selectedYear()) this.store.setYear(year);
  }
}
