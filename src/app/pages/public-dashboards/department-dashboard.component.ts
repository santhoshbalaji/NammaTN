import { Component, OnInit, computed, inject, signal, ChangeDetectionStrategy } from '@angular/core';
import { ActivatedRoute, RouterLink } from '@angular/router';
import { LucideExternalLink, LucideInfo, LucideMapPin, LucideMegaphone, provideLucideIcons } from '@lucide/angular';
import { HlmBadge } from '@spartan-ng/helm/badge';
import { HlmButton } from '@spartan-ng/helm/button';
import { AsyncComponent, AsyncState } from '../../ui/async.component';
import { SourceNoteComponent } from '../../ui/dashboard/source-note.component';
import { TabNavComponent } from '../../ui/dashboard/tab-nav.component';
import { BreadcrumbComponent } from '../../ui/detail/breadcrumb.component';
import { DetailPageComponent } from '../../ui/detail/detail-page.component';
import { departmentTabs } from '../../ui/detail/department-tabs';
import { injectDetailI18n } from '../../ui/detail/detail.i18n';
import { NoticeComponent } from '../../ui/notice.component';
import { PageHeaderComponent } from '../../ui/page-header.component';
import { PanelComponent } from '../../ui/panel.component';
import { PublicRecordMetricsComponent } from './public-record-metrics.component';
import { MetaService } from '../../core/meta/meta.service';
import { departmentDashboardMeta } from '../../core/meta/page-meta';
import { PublicDepartmentDashboard } from '../../core/public-dashboards/public-dashboard.models';
import { PublicDashboardService } from '../../core/public-dashboards/public-dashboard.service';
import { BarListComponent, BarListRow } from '../../shared/charts/bar-list.component';
import { MonthTrendComponent, MonthTrendSeries } from '../../shared/charts/month-trend.component';

@Component({
  selector: 'app-public-department-dashboard',
  imports: [
    RouterLink, LucideExternalLink, LucideMapPin, LucideMegaphone,
    BarListComponent, MonthTrendComponent, BreadcrumbComponent, DetailPageComponent, PageHeaderComponent, PanelComponent,
    NoticeComponent, AsyncComponent, SourceNoteComponent, TabNavComponent, PublicRecordMetricsComponent, HlmButton, HlmBadge,
  ],
  providers: [provideLucideIcons(LucideInfo)],
  template: `
    <ui-detail-page [fallbackTitle]="state() === 'ready' ? '' : i18n.t('Department record')">
      <ui-breadcrumb [items]="[
        { label: i18n.t('Government'), link: '/government' },
        { label: i18n.t('Departments'), link: '/government/departments' },
        { label: dashboard()?.department?.name ?? '', link: dashboard() ? ['/departments', dashboard()!.department.slug] : null },
        { label: dashboard() ? i18n.t('Public record') : '' }]" />
      <ui-async class="dt-content" [state]="state()" skeleton="cards" [skeletonRows]="3" [emptyText]="i18n.t('This department record is not available.')">
        <a emptyActions hlmBtn variant="outline" size="sm" routerLink="/government/departments">{{ i18n.t('Return to departments') }}</a>
        @if (dashboard(); as d) {
          <!-- Same header as /departments/:slug — the two pages are one family (tabs below). -->
          <ui-page-header class="dt-head" [title]="d.department.name" [description]="d.department.description || ''">
            @if (d.department.headquarters) {
              <p meta class="dt-meta"><span><svg lucideMapPin aria-hidden="true"></svg>{{ d.department.headquarters }}</span></p>
            }
            <div meta class="dt-badges">
              <span hlmBadge variant="secondary">{{ i18n.t(d.department.category || 'Government department') }}</span>
            </div>
            <ui-source-note meta [asOfLabel]="i18n.t('Dashboard generated at')" [asOf]="d.dataAsOf"
              [sources]="d.department.sourceUrl ? [{ label: i18n.t('Department source'), href: d.department.sourceUrl }] : []" />
            @if (d.department.website) {
              <a actions hlmBtn variant="outline" size="sm" class="dt-link" [href]="d.department.website" target="_blank" rel="noopener noreferrer">{{ i18n.t('Official website') }} <svg lucideExternalLink class="h-3.5 w-3.5" aria-hidden="true"></svg></a>
            }
            <a actions hlmBtn size="sm" class="dt-primary" routerLink="/report">
              <svg lucideMegaphone class="h-4 w-4" aria-hidden="true"></svg>{{ i18n.t('Report an issue here') }}
            </a>
          </ui-page-header>

          <ui-tab-nav class="dt-tabs" [tabs]="departmentTabs(d.department.slug)" active="record" [ariaLabel]="i18n.t('Department sections')" />

          <ui-notice class="dt-notice" [icon]="'info'"><strong>{{ i18n.t('Classification, not official receipt.') }}</strong> {{ i18n.t('Reports are grouped here because NammaTN associates their category with this department. This does not mean the department received, acknowledged or resolved them.') }}</ui-notice>

          <app-public-record-metrics [counts]="d.department.publicIssues" [totalHint]="i18n.t('classified to this department')" [label]="i18n.t('Department public report summary')" />

          <div class="dt-body">
            <div class="dt-main">
              <ui-panel [title]="i18n.t('Reports opened and fixes confirmed')" [description]="i18n.t('Twelve-month record')" [level]="2">
                <a actions hlmBtn variant="link" size="sm" class="rec-more" [routerLink]="['/issues']" [queryParams]="{ department: d.department.slug }">{{ i18n.t('View associated public reports') }}</a>
                @if (hasTrendData()) { <app-month-trend class="rec-trend" [series]="trendSeries()" /> }
                @else { <p class="rec-empty rec-trend-empty">{{ i18n.t('No public report activity was recorded in the last 12 months.') }}</p> }
              </ui-panel>
              <div class="dt-grid">
                <ui-panel [title]="i18n.t('Issue categories')" [description]="i18n.t('Cells below') + ' ' + d.minimumCell + ' ' + i18n.t('are hidden')" [level]="2">
                  @if (categoryRows().length) { <app-bar-list [rows]="categoryRows()" colorVar="--brand" /> }
                  @else { <p class="rec-empty">{{ i18n.t('Not enough public data for a safe category breakdown yet.') }}</p> }
                </ui-panel>
                <ui-panel [title]="i18n.t('Districts represented')" [description]="i18n.t('Public reports only')" [level]="2">
                  @if (districtRows().length) { <app-bar-list [rows]="districtRows()" colorVar="--status-verified-fg" /> }
                  @else { <p class="rec-empty">{{ i18n.t('Not enough public data for a safe district breakdown yet.') }}</p> }
                </ui-panel>
              </div>
              <ui-panel [title]="i18n.t('How to read this dashboard')" [level]="2">
                <p class="rec-text">{{ d.methodology }}</p>
              </ui-panel>
            </div>
          </div>
        }
      </ui-async>
    </ui-detail-page>
  `,
  changeDetection: ChangeDetectionStrategy.Eager,
  styleUrl: './public-record.css',
})
export class PublicDepartmentDashboardComponent implements OnInit {
  private readonly route = inject(ActivatedRoute);
  private readonly api = inject(PublicDashboardService);
  private readonly meta = inject(MetaService);
  readonly i18n = injectDetailI18n();
  /** Overview · Public record — the tabs shared with /departments/:slug. */
  departmentTabs(slug: string) { return departmentTabs(slug, this.i18n); }
  readonly dashboard = signal<PublicDepartmentDashboard | null>(null);
  readonly loading = signal(true);
  readonly error = signal(false);
  readonly state = computed<AsyncState>(() => (this.loading() ? 'loading' : this.error() || !this.dashboard() ? 'empty' : 'ready'));
  readonly trendSeries = computed<MonthTrendSeries[]>(() => [
    { label: this.i18n.t('Reported'), colorVar: '--brand', points: (this.dashboard()?.trend ?? []).map((p) => ({ month: p.month, count: p.reported })) },
    { label: this.i18n.t('Community-confirmed fixed'), colorVar: '--status-resolved-fg', points: (this.dashboard()?.trend ?? []).map((p) => ({ month: p.month, count: p.resolved })) },
  ]);
  readonly hasTrendData = computed(() => (this.dashboard()?.trend ?? []).some((point) => point.reported > 0 || point.resolved > 0));
  readonly categoryRows = computed<BarListRow[]>(() => (this.dashboard()?.categories ?? []).map((r) => ({ label: r.name, count: r.total })));
  readonly districtRows = computed<BarListRow[]>(() => (this.dashboard()?.districts ?? []).map((r) => ({ label: r.name, count: r.total })));
  ngOnInit(): void {
    this.api.department(this.route.snapshot.paramMap.get('slug') ?? '').subscribe({
      next: (d) => {
        this.dashboard.set(d);
        this.loading.set(false);
        this.meta.set(departmentDashboardMeta(d.department, this.i18n));
      },
      error: (e: { status?: number }) => {
        this.error.set(true);
        this.loading.set(false);
        // Unknown slug → "not available" state + noindex, matching /seo/head; transient errors stay indexable.
        if (e?.status === 404) this.meta.noindex();
      },
    });
  }
}
