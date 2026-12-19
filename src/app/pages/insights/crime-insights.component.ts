import { Component, OnInit, computed, inject, signal, ChangeDetectionStrategy } from '@angular/core';
import { DecimalPipe } from '@angular/common';
import { LucideShield } from '@lucide/angular';
import { AsyncComponent } from '../../ui/async.component';
import { DataTableCellDirective, DataTableComponent, type DataTableColumn } from '../../ui/data-table.component';
import { NoticeComponent } from '../../ui/notice.component';
import { DashboardPageComponent } from '../../ui/dashboard/dashboard-page.component';
import { PageHeaderComponent } from '../../ui/page-header.component';
import { PanelComponent } from '../../ui/panel.component';
import { StatTileComponent } from '../../ui/stat-tile.component';
import { CrimeInsightsService } from '../../core/insights/crime-insights.service';
import { CrimeInsights } from '../../core/insights/crime-insights.models';
import { PoliceService } from '../../core/police/police.service';
import { PoliceResponsiveness, PoliceResponsivenessDistrict } from '../../core/police/police.models';
import { BarListComponent } from '../../shared/charts/bar-list.component';
import { MonthTrendComponent, MonthTrendSeries } from '../../shared/charts/month-trend.component';
import { I18nService } from '../../core/i18n/i18n.service';
import { TabNavComponent, type UiTab } from '../../ui/dashboard/tab-nav.component';
import { ActivatedRoute as TabRoute } from '@angular/router';
import { takeUntilDestroyed as tabUntilDestroyed } from '@angular/core/rxjs-interop';

type RespRow = PoliceResponsivenessDistrict;

type Tab = 'overview' | 'corruption' | 'crime' | 'women' | 'public' | 'responsiveness';

/** Format minutes → "Xh Ym" or "X min" (null → "—"). */
function fmtMinutes(mins: number | null | undefined): string {
  if (mins == null) return '—';
  const m = Math.round(mins);
  if (m < 60) return `${m} min`;
  const h = Math.floor(m / 60);
  const rem = m % 60;
  return rem === 0 ? `${h}h` : `${h}h ${rem}m`;
}

@Component({
  selector: 'app-crime-insights',
  imports: [
    TabNavComponent,
    DecimalPipe, BarListComponent, MonthTrendComponent, AsyncComponent, DataTableComponent, DataTableCellDirective,
    NoticeComponent, DashboardPageComponent, PageHeaderComponent, PanelComponent, StatTileComponent,
  ],
  templateUrl: './crime-insights.component.html',
  changeDetection: ChangeDetectionStrategy.Eager,
  styleUrl: './crime-insights.component.css',
})
export class CrimeInsightsComponent implements OnInit {
  readonly i18n = inject(I18nService);
  private readonly service = inject(CrimeInsightsService);
  private readonly policeService = inject(PoliceService);

  loading = signal(true);
  error = signal('');
  data = signal<CrimeInsights | null>(null);
  activeTab = signal<Tab>('overview');
  readonly tabNav = computed<UiTab[]>(() => this.tabs.map((t) => ({ key: t.id, label: t.label, queryParams: { tab: t.id } })));


  respLoading = signal(true);
  respData = signal<PoliceResponsiveness | null>(null);

  /** Expose the formatter to the template. */
  readonly fmtMinutes = fmtMinutes;

  readonly tabs: { id: Tab; label: string }[] = [
    { id: 'overview', label: this.i18n.t('Overview') },
    { id: 'corruption', label: this.i18n.t('Corruption') },
    { id: 'crime', label: this.i18n.t('Crime Reports') },
    { id: 'women', label: this.i18n.t('Women Safety') },
    { id: 'public', label: this.i18n.t('Public Safety') },
    { id: 'responsiveness', label: this.i18n.t('Police Responsiveness') },
  ];

  /** Section tabs are links on `?tab=` (ui-tab-nav): Back / Forward and deep links switch them. */
  private readonly tabSync = inject(TabRoute).queryParamMap.pipe(tabUntilDestroyed()).subscribe((p) => {
    const t = p.get('tab') ?? 'overview';   // no ?tab= → the first tab (Back to the bare URL)
    if ((this.tabs.map((x) => x.id) as string[]).includes(t)) this.setTab(t as Tab);
  });

  readonly icons = { shield: LucideShield };
  readonly respKey = (r: RespRow) => r.districtId ?? r.districtName;
  readonly respColumns = computed<DataTableColumn<RespRow>[]>(() => [
    { key: 'districtName', header: this.i18n.t('District'), sortable: true },
    { key: 'total', header: this.i18n.t('Total'), sortable: true, align: 'end' },
    { key: 'resolved', header: this.i18n.t('Resolved'), sortable: true, align: 'end' },
    { key: 'resolvedRate', header: this.i18n.t('Rate'), sortable: true },
    { key: 'avg', header: this.i18n.t('Avg response'), sortable: true, align: 'end', value: (r) => r.avgResponseMinutes ?? -1 },
  ]);

  ngOnInit(): void {
    this.load();
  }

  load(): void {
    this.loading.set(true);
    this.error.set('');
    this.respLoading.set(true);
    this.service.crime().subscribe({
      next: (d) => {
        this.data.set(d);
        this.loading.set(false);
      },
      error: () => {
        this.error.set(this.i18n.t('Could not load insights. Please try again.'));
        this.loading.set(false);
      },
    });

    this.policeService.policeResponsiveness().subscribe({
      next: (r) => { this.respData.set(r); this.respLoading.set(false); },
      error: () => this.respLoading.set(false),
    });
  }

  setTab(tab: Tab): void {
    this.activeTab.set(tab);
  }

  /** Monthly report trend as a single-series line for `<app-month-trend>`. */
  readonly trendSeries = computed<MonthTrendSeries[]>(() => [
    { label: this.i18n.t('Reports'), colorVar: '--brand', points: this.data()?.trend ?? [] }
  ]);

  /** Width % of a resolution-rate bar (already 0-100). */
  ratePct(rate: number | null | undefined): number {
    return Math.min(100, Math.max(0, rate ?? 0));
  }

  /** Format a rupee amount with Indian locale grouping. */
  formatInr(amount: number): string {
    return amount.toLocaleString('en-IN');
  }
}
