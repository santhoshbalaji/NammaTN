import { Component, OnInit, computed, inject, signal, ChangeDetectionStrategy } from '@angular/core';
import { DatePipe, DecimalPipe } from '@angular/common';
import { RouterLink } from '@angular/router';
import { HlmButton } from '@spartan-ng/helm/button';
import { OfficialService } from '../../core/official/official.service';
import { Issue, IssuePoint, IssueSummary } from '../../core/issues/issue.models';
import { IssuesMapComponent } from '../issues/issues-map.component';
import { BarListComponent, BarListRow } from '../../shared/charts/bar-list.component';
import { SlaChipComponent } from '../../shared/issues/sla-chip.component';
import { IssueStatusBadgeComponent } from '../../shared/issues/issue-status-badge.component';
import { SeverityBadgeComponent } from '../../shared/issues/severity-badge.component';
import { AsyncComponent, type AsyncState } from '../../ui/async.component';
import { DataTableCellDirective, DataTableComponent, type DataTableColumn } from '../../ui/data-table.component';
import { FilterChipsComponent, type FilterChipOption } from '../../ui/filter-chips.component';
import { DashboardPageComponent } from '../../ui/dashboard/dashboard-page.component';
import { PanelComponent } from '../../ui/panel.component';
import { injectStaffI18n } from '../../ui/staff/staff.i18n';
import { PageHeaderComponent } from '../../ui/page-header.component';
import { StatTileComponent } from '../../ui/stat-tile.component';

const SEVERITY_RANK: Record<string, number> = { critical: 4, high: 3, medium: 2, low: 1 };

/** Department-scoped dashboard: stats, a sortable/filterable triage table, the
 * category breakdown and a jurisdiction map. */
@Component({
  selector: 'app-department-portal-home',
  imports: [
    IssuesMapComponent, RouterLink, DatePipe, DecimalPipe, BarListComponent, SlaChipComponent, IssueStatusBadgeComponent,
    SeverityBadgeComponent, HlmButton, AsyncComponent, DataTableComponent, DataTableCellDirective, FilterChipsComponent,
    DashboardPageComponent, PageHeaderComponent, PanelComponent, StatTileComponent,
  ],
  template: `
    <ui-dashboard-page>
      <ui-page-header class="db-head" [level]="2" [title]="i18n.t('Overview')"
        [description]="i18n.t('Issues in your scope, their service-level status and where they are.')" />

      <ui-async [state]="state()" [errorText]="error()" [skeletonRows]="4" (retry)="load()">
        @if (summary(); as s) {
          <div class="db-kpis" role="list" [attr.aria-label]="i18n.t('Issues in your scope')">
            <ui-stat-tile role="listitem" wrap [value]="s.total" [label]="i18n.t('In your scope')" />
            <ui-stat-tile role="listitem" wrap [value]="s.unverified" [label]="i18n.t('Unverified')" tone="pending" />
            <ui-stat-tile role="listitem" wrap [value]="s.verified" [label]="i18n.t('Verified')" tone="verified" />
            <ui-stat-tile role="listitem" wrap [value]="s.fixPending" [label]="i18n.t('Fix reported')" tone="fix" />
            <ui-stat-tile role="listitem" wrap [value]="s.resolved" [label]="i18n.t('Resolved')" tone="resolved" />
            <ui-stat-tile role="listitem" wrap [value]="s.disputed" [label]="i18n.t('Disputed')" tone="disputed" />
          </div>

          @if (s.sla; as sla) {
            <ui-panel [title]="i18n.t('Service levels')">
              <div class="db-kpis" role="list" [attr.aria-label]="i18n.t('Service levels')">
                <ui-stat-tile role="listitem" wrap [value]="sla.unacknowledged" [label]="i18n.t('Open (unacknowledged)')" tone="pending" />
                <ui-stat-tile role="listitem" wrap [value]="sla.onTime" [label]="i18n.t('On time')" tone="verified" />
                <ui-stat-tile role="listitem" wrap [value]="sla.dueSoon" [label]="i18n.t('Due soon')" tone="fix" />
                <ui-stat-tile role="listitem" wrap [value]="sla.breached" [label]="i18n.t('Breached')" tone="critical" link="/department-portal/issues" />
                <ui-stat-tile role="listitem" wrap [value]="sla.resolved" [label]="i18n.t('Resolved')" tone="resolved" />
                <ui-stat-tile role="listitem" wrap [value]="sla.rejected" [label]="i18n.t('Rejected')" />
                <ui-stat-tile role="listitem" wrap [value]="(sla.medianResolutionDays | number: '1.0-1') + ' d'" [label]="i18n.t('Median resolution')" />
                <ui-stat-tile role="listitem" wrap [value]="(sla.avgAckHours | number: '1.0-1') + ' h'" [label]="i18n.t('Avg ack time')" />
              </div>
            </ui-panel>
          }
        }

        <!-- Sortable / filterable triage table (title links to the detail). -->
        <ui-panel [title]="i18n.t('Triage queue')" [count]="displayQueue().length">
          <a actions hlmBtn variant="outline" size="sm" routerLink="/department-portal/issues">{{ i18n.t('Open the issue queue') }}</a>
          <ui-filter-chips [options]="statusOptions()" [value]="statusFilter() || 'all'" controlled (picked)="setFilter($event)"
            [ariaLabel]="i18n.t('Status')" />
          <ui-data-table [columns]="columns()" [rows]="displayQueue()" [rowKey]="issueKey" [caption]="i18n.t('Triage queue')"
            [pageSize]="25" [pageSizes]="[25, 50, 100]" [emptyText]="i18n.t('No issues match this filter.')"
            [(sort)]="sort">
            <ng-template uiCell="title" let-i>
              <a class="dp-link" [routerLink]="['/department-portal/issues', i.id]">{{ i.title }}</a>
            </ng-template>
            <ng-template uiCell="status" let-i><app-issue-status-badge [status]="i.displayStatus" appearance="tint" /></ng-template>
            <ng-template uiCell="severity" let-i><app-severity-badge [severity]="i.severity" /></ng-template>
            <ng-template uiCell="deadline" let-i><app-sla-chip [serviceStatus]="i.serviceStatus" [slaDueAt]="i.slaDueAt" /></ng-template>
            <ng-template uiCell="created" let-i>{{ i.createdAt | date: 'mediumDate' }}</ng-template>
          </ui-data-table>
        </ui-panel>

        <div class="db-grid">
          @if (categoryRows().length) {
            <ui-panel [title]="i18n.t('By category')">
              <app-bar-list [rows]="categoryRows()" />
            </ui-panel>
          }
          <ui-panel class="dp-map" [title]="i18n.t('Map of your jurisdiction')">
            <a actions hlmBtn variant="outline" size="sm" routerLink="/department-portal/map">{{ i18n.t('Open the map') }}</a>
            <div class="dp-map-box"><app-issues-map [points]="mapPoints()" [fluid]="true" /></div>
          </ui-panel>
        </div>
      </ui-async>
    </ui-dashboard-page>
  `,
  changeDetection: ChangeDetectionStrategy.Eager,
  styles: [
    `
      ui-async { display: flex; flex-direction: column; gap: var(--ds-space-md); }
      .dp-link { color: var(--text-primary); font-weight: 600; text-decoration: none; }
      .dp-link:hover { color: var(--text-brand); text-decoration: underline; }
      .dp-map-box { height: 24rem; border-radius: var(--ds-radius-md); overflow: hidden; }
    `
  ]
})
export class DepartmentPortalHomeComponent implements OnInit {
  private readonly official = inject(OfficialService);
  readonly i18n = injectStaffI18n();

  readonly summary = signal<IssueSummary | null>(null);
  private readonly queueIssues = signal<Issue[]>([]);
  readonly error = signal('');
  private readonly loaded = signal(0);
  readonly state = computed<AsyncState>(() => (this.error() ? 'error' : this.loaded() < 2 ? 'loading' : 'ready'));

  readonly statusFilter = signal('');
  readonly sort = signal<{ key: string; dir: 'asc' | 'desc' } | null>({ key: 'created', dir: 'desc' });
  readonly issueKey = (i: Issue) => i.id;

  readonly statusOptions = computed<FilterChipOption[]>(() => {
    const all = this.queueIssues();
    const count = (st: string) => all.filter((i) => i.displayStatus === st).length;
    return [
      { value: 'all', label: this.i18n.t('All'), count: all.length },
      { value: 'unverified', label: this.i18n.t('Unverified'), count: count('unverified') },
      { value: 'verified', label: this.i18n.t('Verified'), count: count('verified') },
      { value: 'fix_pending', label: this.i18n.t('Fix reported'), count: count('fix_pending') },
      { value: 'resolved', label: this.i18n.t('Resolved'), count: count('resolved') },
      { value: 'disputed', label: this.i18n.t('Disputed'), count: count('disputed') },
    ];
  });

  readonly columns = computed<DataTableColumn<Issue>[]>(() => [
    { key: 'title', header: this.i18n.t('Issue') },
    { key: 'category', header: this.i18n.t('Category'), sortable: true, value: (i) => i.categoryName ?? '' },
    { key: 'status', header: this.i18n.t('Status'), sortable: true, value: (i) => i.displayStatus },
    { key: 'severity', header: this.i18n.t('Severity'), sortable: true, value: (i) => SEVERITY_RANK[i.severity] ?? 0 },
    { key: 'deadline', header: this.i18n.t('Deadline') },
    { key: 'created', header: this.i18n.t('Reported'), sortable: true, value: (i) => i.createdAt ?? '' },
  ]);

  /** Status-filtered queue (the data table sorts and pages it). */
  readonly displayQueue = computed<Issue[]>(() => {
    const filter = this.statusFilter();
    return this.queueIssues().filter((i) => !filter || i.displayStatus === filter);
  });

  readonly categoryRows = computed<BarListRow[]>(() =>
    (this.summary()?.byCategory ?? []).map((c) => ({ label: c.name, count: c.count }))
  );

  setFilter(v: string): void { this.statusFilter.set(v === 'all' ? '' : v); }

  readonly mapPoints = computed<IssuePoint[]>(() =>
    this.queueIssues()
      .filter((i) => i.mapLatitude && i.mapLongitude)
      .map((i) => ({
        id: i.id,
        title: i.title,
        categorySlug: i.categorySlug,
        categoryName: i.categoryName,
        categoryIcon: i.categoryIcon,
        status: i.displayStatus,
        severity: i.severity,
        districtName: i.districtName,
        photoUrl: i.photoUrl,
        latitude: i.mapLatitude as number,
        longitude: i.mapLongitude as number,
        acId: i.acId,
        acName: i.acName,
        approximate: i.approximate
      }))
  );

  ngOnInit(): void {
    this.load();
  }

  load(): void {
    this.error.set('');
    this.loaded.set(0);
    this.official.summary().subscribe({
      next: (s) => { this.summary.set(s); this.loaded.update((n) => n + 1); },
      error: (e) => this.error.set(this.errorMessage(e))
    });
    this.official.queue({ limit: 200 }).subscribe({
      next: (items) => { this.queueIssues.set(items); this.loaded.update((n) => n + 1); },
      error: (e) => this.error.set(this.errorMessage(e))
    });
  }

  private errorMessage(e: any): string {
    if (e?.status === 403) {
      return this.i18n.t('Your account has no official assignment — ask an admin to add one on the People tab.');
    }
    return e?.error?.error ?? this.i18n.t('Could not load your department dashboard. Please try again.');
  }
}
