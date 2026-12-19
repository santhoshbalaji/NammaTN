import { Component, OnInit, computed, inject, signal, ChangeDetectionStrategy } from '@angular/core';
import { ActivatedRoute, RouterLink } from '@angular/router';
import { LucideExternalLink, LucideInfo, LucideMapPin, LucideMegaphone, provideLucideIcons } from '@lucide/angular';
import { MetaService } from '../../core/meta/meta.service';
import { assemblyMeta } from '../../core/meta/page-meta';
import { PublicAssemblyDashboard } from '../../core/public-dashboards/public-dashboard.models';
import { PublicDashboardService } from '../../core/public-dashboards/public-dashboard.service';
import { BarListComponent, BarListRow } from '../../shared/charts/bar-list.component';
import { MonthTrendComponent, MonthTrendSeries } from '../../shared/charts/month-trend.component';
import { HlmAvatarImports } from '@spartan-ng/helm/avatar';
import { HlmBadge } from '@spartan-ng/helm/badge';
import { HlmButton } from '@spartan-ng/helm/button';
import { AsyncComponent, AsyncState } from '../../ui/async.component';
import { SourceNoteComponent } from '../../ui/dashboard/source-note.component';
import { BreadcrumbComponent } from '../../ui/detail/breadcrumb.component';
import { DetailPageComponent } from '../../ui/detail/detail-page.component';
import { injectDetailI18n } from '../../ui/detail/detail.i18n';
import { DisplayCasePipe, nameInitials } from '../../ui/display-text';
import { NoticeComponent } from '../../ui/notice.component';
import { PageHeaderComponent } from '../../ui/page-header.component';
import { PanelComponent } from '../../ui/panel.component';
import { PublicRecordMetricsComponent } from './public-record-metrics.component';

@Component({
  selector: 'app-assembly-dashboard',
  imports: [
    RouterLink, LucideExternalLink, LucideMapPin, LucideMegaphone,
    BarListComponent, MonthTrendComponent, BreadcrumbComponent, DetailPageComponent, DisplayCasePipe, PageHeaderComponent,
    PanelComponent, NoticeComponent, AsyncComponent, SourceNoteComponent, PublicRecordMetricsComponent, HlmButton, HlmBadge, HlmAvatarImports,
  ],
  template: `
    <ui-detail-page [fallbackTitle]="state() === 'ready' ? '' : i18n.t('Assembly constituency public record')">
      <ui-breadcrumb [items]="[{ label: i18n.t('Assembly constituencies'), link: '/assemblies' }, { label: dashboard()?.assembly?.name ?? '' }]" />
      <ui-async class="dt-content" [state]="state()" skeleton="cards" [skeletonRows]="3" [emptyText]="i18n.t('This constituency record is not available.')">
        <a emptyActions hlmBtn variant="outline" size="sm" routerLink="/assemblies">{{ i18n.t('Return to the Assembly directory') }}</a>
        @if (dashboard(); as d) {
          <ui-page-header class="dt-head" [title]="d.assembly.name" [subtitle]="i18n.lang() === 'ta' ? '' : (d.assembly.nameLocal || '')">
            <p meta class="dt-meta">
              <span><svg lucideMapPin aria-hidden="true"></svg>{{ d.assembly.district || i18n.t('District not recorded') }}</span>
            </p>
            <div meta class="dt-badges">
              <span hlmBadge variant="outline">AC {{ d.assembly.acNumber }}</span>
              <span hlmBadge variant="secondary">{{ d.assembly.reservation || i18n.t('General') }}</span>
            </div>
            <ui-source-note meta [asOfLabel]="i18n.t('Dashboard generated at')" [asOf]="d.dataAsOf"
              [sources]="d.assembly.mlaSource ? [{ label: i18n.t('Representative source'), href: d.assembly.mlaSource }] : []" />
            <a actions hlmBtn variant="outline" size="sm" class="dt-link" [routerLink]="['/issues']" [queryParams]="{ acId: d.assembly.id, context: d.assembly.name }">{{ i18n.t('View public reports in this constituency') }}</a>
            <a actions hlmBtn size="sm" class="dt-primary" [routerLink]="['/report']" [queryParams]="{ acId: d.assembly.id }">
              <svg lucideMegaphone class="h-4 w-4" aria-hidden="true"></svg>{{ i18n.t('Report an issue here') }}
            </a>
          </ui-page-header>

          <ui-notice class="dt-notice" [icon]="'info'"><strong>{{ i18n.t('What this record means:') }}</strong> {{ i18n.t('These figures describe public reports and community activity recorded on NammaTN. They do not measure whether the MLA or a government department received or acted on a report.') }}</ui-notice>

          <app-public-record-metrics [counts]="d.assembly.publicIssues" [totalHint]="i18n.t('published on NammaTN')" [label]="i18n.t('Public report summary')" />

          <div class="dt-body">
            <div class="dt-main">
              <ui-panel [title]="i18n.t('Reports opened and fixes confirmed')" [description]="i18n.t('Twelve-month record')" [level]="2">
                @if (hasTrendData()) { <app-month-trend class="rec-trend" [series]="trendSeries()" /> }
                @else { <p class="rec-empty rec-trend-empty">{{ i18n.t('No public report activity was recorded in the last 12 months.') }}</p> }
              </ui-panel>
              <div class="dt-grid">
                <ui-panel [title]="i18n.t('Issue categories')" [description]="i18n.t('Cells below') + ' ' + d.minimumCell + ' ' + i18n.t('are hidden')" [level]="2">
                  @if (categoryRows().length) { <app-bar-list [rows]="categoryRows()" colorVar="--brand" /> }
                  @else { <p class="rec-empty">{{ i18n.t('Not enough public data for a safe category breakdown yet.') }}</p> }
                </ui-panel>
                <ui-panel [title]="i18n.t('Departments associated with reports')" [description]="i18n.t('Classification only')" [level]="2">
                  @if (departmentRows().length) { <app-bar-list [rows]="departmentRows()" colorVar="--status-verified-fg" /> }
                  @else { <p class="rec-empty">{{ i18n.t('Not enough public data for a safe department breakdown yet.') }}</p> }
                </ui-panel>
              </div>
              <ui-panel [title]="i18n.t('How to read this dashboard')" [level]="2">
                <p class="rec-text">{{ d.methodology }}</p>
              </ui-panel>
            </div>

            <aside class="dt-rail" [attr.aria-label]="i18n.t('Current MLA on record')">
              <ui-panel [title]="i18n.t('Current MLA on record')" [level]="2">
                <div class="rec-person">
                  <hlm-avatar class="rec-photo">
                    @if (d.assembly.mlaPhotoUrl) { <img hlmAvatarImage [src]="d.assembly.mlaPhotoUrl" [alt]="d.assembly.mlaName || ''" /> }
                    <span hlmAvatarFallback aria-hidden="true">{{ d.assembly.mlaName && d.assembly.mlaName !== 'Vacant' ? initials(d.assembly.mlaName) : 'AC' }}</span>
                  </hlm-avatar>
                  <div class="rec-person-body">
                    <strong>{{ (d.assembly.mlaName | displayCase) || i18n.t('Not available') }}</strong>
                    @if (d.assembly.mlaParty) { <span>{{ d.assembly.mlaParty }}</span> }
                    <span>AC {{ d.assembly.acNumber }} · {{ d.assembly.name }}</span>
                  </div>
                </div>
                @if (d.assembly.mlaSource) {
                  <div class="rec-links">
                    <a [href]="d.assembly.mlaSource" target="_blank" rel="noopener noreferrer">{{ i18n.t('Representative source') }} <svg lucideExternalLink aria-hidden="true"></svg></a>
                  </div>
                }
              </ui-panel>
            </aside>
          </div>
        }
      </ui-async>
    </ui-detail-page>
  `,
  providers: [provideLucideIcons(LucideInfo)],
  changeDetection: ChangeDetectionStrategy.Eager,
  styleUrl: './public-record.css',
})
export class AssemblyDashboardComponent implements OnInit {
  private readonly route = inject(ActivatedRoute);
  private readonly api = inject(PublicDashboardService);
  readonly i18n = injectDetailI18n();
  private readonly meta = inject(MetaService);
  readonly dashboard = signal<PublicAssemblyDashboard | null>(null);
  readonly loading = signal(true);
  readonly error = signal(false);
  readonly state = computed<AsyncState>(() => (this.loading() ? 'loading' : this.error() || !this.dashboard() ? 'empty' : 'ready'));

  readonly trendSeries = computed<MonthTrendSeries[]>(() => [
    { label: this.i18n.t('Reported'), colorVar: '--brand', points: (this.dashboard()?.trend ?? []).map((p) => ({ month: p.month, count: p.reported })) },
    { label: this.i18n.t('Community-confirmed fixed'), colorVar: '--status-resolved-fg', points: (this.dashboard()?.trend ?? []).map((p) => ({ month: p.month, count: p.resolved })) },
  ]);
  readonly hasTrendData = computed(() => (this.dashboard()?.trend ?? []).some((point) => point.reported > 0 || point.resolved > 0));
  readonly categoryRows = computed<BarListRow[]>(() => (this.dashboard()?.categories ?? []).map((r) => ({ label: r.name, count: r.total })));
  readonly departmentRows = computed<BarListRow[]>(() => (this.dashboard()?.departments ?? []).map((r) => ({ label: r.name, count: r.total })));

  readonly initials = nameInitials;

  ngOnInit(): void {
    this.api.assembly(this.route.snapshot.paramMap.get('slug') ?? '').subscribe({
      next: (d) => {
        this.dashboard.set(d);
        this.loading.set(false);
        this.meta.set(assemblyMeta(d.assembly, this.i18n));
      },
      error: (e: { status?: number }) => {
        this.error.set(true);
        this.loading.set(false);
        if (e?.status === 404) this.meta.noindex();
      }
    });
  }
}
