import { Component, OnInit, computed, inject, signal, ChangeDetectionStrategy } from '@angular/core';
import { ActivatedRoute, RouterLink } from '@angular/router';
import {
  LucideArrowRight,
  LucideBriefcase,
  LucideBuilding2,
  LucideExternalLink,
  LucideInfo,
  LucideMapPin,
  provideLucideIcons,
} from '@lucide/angular';
import { HlmAvatarImports } from '@spartan-ng/helm/avatar';
import { HlmBadge } from '@spartan-ng/helm/badge';
import { HlmButton } from '@spartan-ng/helm/button';
import { AsyncComponent, AsyncState } from '../../ui/async.component';
import { SourceNoteComponent } from '../../ui/dashboard/source-note.component';
import { BreadcrumbComponent } from '../../ui/detail/breadcrumb.component';
import { DetailPageComponent } from '../../ui/detail/detail-page.component';
import { injectDetailI18n } from '../../ui/detail/detail.i18n';
import { nameInitials } from '../../ui/display-text';
import { ListCardComponent } from '../../ui/list-card.component';
import { NoticeComponent } from '../../ui/notice.component';
import { PageHeaderComponent } from '../../ui/page-header.component';
import { PanelComponent } from '../../ui/panel.component';
import { PublicRecordMetricsComponent } from './public-record-metrics.component';
import { MetaService } from '../../core/meta/meta.service';
import { ministerMeta } from '../../core/meta/page-meta';
import { PublicMinisterDashboard } from '../../core/public-dashboards/public-dashboard.models';
import { PublicDashboardService } from '../../core/public-dashboards/public-dashboard.service';
import { BarListComponent, BarListRow } from '../../shared/charts/bar-list.component';
import { MonthTrendComponent, MonthTrendSeries } from '../../shared/charts/month-trend.component';

@Component({
  selector: 'app-minister-dashboard',
  imports: [
    RouterLink, LucideArrowRight, LucideBriefcase, LucideExternalLink, LucideMapPin,
    BarListComponent, MonthTrendComponent, BreadcrumbComponent, DetailPageComponent, ListCardComponent, PageHeaderComponent,
    PanelComponent, NoticeComponent, AsyncComponent, SourceNoteComponent, PublicRecordMetricsComponent, HlmButton, HlmBadge, HlmAvatarImports,
  ],
  providers: [provideLucideIcons(LucideInfo, LucideBuilding2)],
  template: `
    <ui-detail-page [fallbackTitle]="state() === 'ready' ? '' : i18n.t('Minister portfolio public record')">
      <ui-breadcrumb [items]="[
        { label: i18n.t('Government'), link: '/government' },
        { label: i18n.t('Ministers'), link: '/government/ministers' },
        { label: dashboard()?.minister?.name ?? '' }]" />
      <ui-async class="dt-content" [state]="state()" skeleton="cards" [skeletonRows]="3" [emptyText]="i18n.t('This Minister record is not available.')">
        <a emptyActions hlmBtn variant="outline" size="sm" routerLink="/government/ministers">{{ i18n.t('Return to the Minister directory') }}</a>
        @if (dashboard(); as d) {
          <ui-page-header class="dt-head" [title]="d.minister.name" [subtitle]="i18n.lang() === 'ta' ? '' : (d.minister.nameLocal || '')">
            <p meta class="dt-meta">
              <span><svg lucideBriefcase aria-hidden="true"></svg>{{ i18n.t(d.minister.position) }}</span>
              @if (d.minister.constituency) { <span><svg lucideMapPin aria-hidden="true"></svg>{{ d.minister.constituency }}</span> }
            </p>
            <div meta class="dt-badges">
              @if (d.minister.party) { <span hlmBadge variant="outline">{{ d.minister.party }}</span> }
              <span hlmBadge variant="secondary">{{ d.minister.departments.length }} {{ i18n.t('mapped departments') }}</span>
            </div>
            <ui-source-note meta [asOfLabel]="i18n.t('Dashboard generated at')" [asOf]="d.dataAsOf"
              [sources]="d.minister.sourceUrl ? [{ label: i18n.t('Council source'), href: d.minister.sourceUrl }] : []" />
            @if (d.minister.assemblySlug) {
              <a actions hlmBtn variant="outline" size="sm" class="dt-link" [routerLink]="['/assemblies', d.minister.assemblySlug]">{{ i18n.t('Open constituency public record') }}</a>
            }
            <a actions hlmBtn variant="outline" size="sm" class="dt-link" routerLink="/government/departments">{{ i18n.t('Browse all departments') }}</a>
          </ui-page-header>

          <ui-notice class="dt-notice" [icon]="'info'"><strong>{{ i18n.t('Portfolio association, not official receipt.') }}</strong> {{ i18n.t('Reports are included because NammaTN associates them with a department listed under this Minister. This does not mean the Minister received, acknowledged, resolved or was personally responsible for them.') }}</ui-notice>

          @if (!d.minister.departments.length) {
            <ui-notice class="dt-notice" tone="warn" [icon]="'building-2'" [title]="i18n.t('Department mapping not yet published')">{{ i18n.t('The portfolio text is shown as a reference, but NammaTN does not infer report counts until a canonical department relationship exists.') }}</ui-notice>
          }

          <app-public-record-metrics [counts]="d.minister.publicIssues" [totalHint]="i18n.t('across mapped departments')" [label]="i18n.t('Minister portfolio public report summary')" />

          <div class="dt-body">
            <div class="dt-main">
              <ui-panel [title]="i18n.t('Reports opened and fixes confirmed')" [description]="i18n.t('Twelve-month portfolio record')" [level]="2">
                @if (hasTrendData()) { <app-month-trend class="rec-trend" [series]="trendSeries()" /> }
                @else { <p class="rec-empty rec-trend-empty">{{ i18n.t('No public report activity was recorded for these portfolios in the last 12 months.') }}</p> }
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

            <aside class="dt-rail" [attr.aria-label]="i18n.t('Minister')">
              <ui-panel [title]="i18n.t('Minister')" [level]="2">
                <div class="rec-person">
                  <hlm-avatar class="rec-photo">
                    @if (d.minister.photoUrl) { <img hlmAvatarImage [src]="d.minister.photoUrl" [alt]="d.minister.name" width="56" height="56" /> }
                    <span hlmAvatarFallback aria-hidden="true">{{ initials(d.minister.name) }}</span>
                  </hlm-avatar>
                  <div class="rec-person-body">
                    <strong>{{ d.minister.name }}</strong>
                    <span>{{ i18n.t(d.minister.position) }}</span>
                    @if (d.minister.party) { <span>{{ d.minister.party }}</span> }
                  </div>
                </div>
                <dl class="dt-facts">
                  <div><dt>{{ i18n.t('Assembly constituency') }}</dt><dd>{{ d.minister.constituency || i18n.t('Not recorded') }}@if (d.minister.assemblyNumber) { · AC {{ d.minister.assemblyNumber }} }</dd></div>
                </dl>
                <div class="rec-links">
                  @if (d.minister.assemblySlug) {
                    <a [routerLink]="['/assemblies', d.minister.assemblySlug]">{{ i18n.t('Open Assembly record') }} <svg lucideArrowRight aria-hidden="true"></svg></a>
                  } @else {
                    <span class="rec-empty">{{ i18n.t('Assembly record linkage pending') }}</span>
                  }
                  @if (d.minister.sourceUrl) {
                    <a [href]="d.minister.sourceUrl" target="_blank" rel="noopener noreferrer">{{ i18n.t('Council source') }} <svg lucideExternalLink aria-hidden="true"></svg></a>
                  }
                </div>
              </ui-panel>

              <ui-panel [title]="i18n.t('Published portfolio')" [level]="2">
                <p class="rec-text">{{ d.minister.ministry }}</p>
              </ui-panel>

              <ui-panel [title]="i18n.t('Departments in this record')" [count]="d.minister.departments.length || null" [level]="2">
                @if (d.minister.departments.length) {
                  <ul class="dt-list">
                    @for (department of d.minister.departments; track department.slug) {
                      <li>
                        <ui-list-card dense chevron [title]="department.shortName || department.name" [link]="['/departments', department.slug, 'dashboard']" [level]="3">
                          <ng-container meta><span>{{ department.category || i18n.t('Government department') }}</span></ng-container>
                          <ng-container stats><span><strong>{{ department.publicIssues.total }}</strong> {{ i18n.t('reports') }}</span></ng-container>
                        </ui-list-card>
                      </li>
                    }
                  </ul>
                } @else {
                  <p class="rec-empty">{{ i18n.t('No canonical department relationship is available for this portfolio yet.') }}</p>
                }
              </ui-panel>
            </aside>
          </div>
        }
      </ui-async>
    </ui-detail-page>
  `,
  changeDetection: ChangeDetectionStrategy.Eager,
  styleUrl: './public-record.css',
})
export class MinisterDashboardComponent implements OnInit {
  private readonly route = inject(ActivatedRoute);
  private readonly api = inject(PublicDashboardService);
  readonly i18n = injectDetailI18n();
  private readonly meta = inject(MetaService);
  readonly dashboard = signal<PublicMinisterDashboard | null>(null);
  readonly loading = signal(true);
  readonly error = signal(false);
  readonly state = computed<AsyncState>(() => (this.loading() ? 'loading' : this.error() || !this.dashboard() ? 'empty' : 'ready'));

  readonly trendSeries = computed<MonthTrendSeries[]>(() => [
    { label: this.i18n.t('Reported'), colorVar: '--brand', points: (this.dashboard()?.trend ?? []).map((point) => ({ month: point.month, count: point.reported })) },
    { label: this.i18n.t('Community-confirmed fixed'), colorVar: '--status-resolved-fg', points: (this.dashboard()?.trend ?? []).map((point) => ({ month: point.month, count: point.resolved })) },
  ]);
  readonly hasTrendData = computed(() => (this.dashboard()?.trend ?? []).some((point) => point.reported > 0 || point.resolved > 0));
  readonly categoryRows = computed<BarListRow[]>(() => (this.dashboard()?.categories ?? []).map((row) => ({ label: row.name, count: row.total })));
  readonly districtRows = computed<BarListRow[]>(() => (this.dashboard()?.districts ?? []).map((row) => ({ label: row.name, count: row.total })));

  ngOnInit(): void {
    this.api.minister(this.route.snapshot.paramMap.get('slug') ?? '').subscribe({
      next: (dashboard) => {
        this.dashboard.set(dashboard);
        this.loading.set(false);
        this.meta.set(ministerMeta(dashboard.minister, this.i18n));
      },
      error: (e: { status?: number }) => {
        this.error.set(true);
        this.loading.set(false);
        if (e?.status === 404) this.meta.noindex();
      }
    });
  }

  readonly initials = nameInitials;
}
