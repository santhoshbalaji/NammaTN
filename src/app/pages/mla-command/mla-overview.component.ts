import { DecimalPipe } from '@angular/common';
import { Component, OnInit, computed, inject, signal, ChangeDetectionStrategy } from '@angular/core';
import { RouterLink } from '@angular/router';

import { I18nService } from '../../core/i18n/i18n.service';
import { Issue, IssuePoint, IssueSummary } from '../../core/issues/issue.models';
import { RepInsights, RepresentativeService } from '../../core/representative/representative.service';
import { RepEngagement } from '../../core/representative/representative.models';
import { TenantService } from '../../core/tenant/tenant.service';
import { BarListComponent, BarListRow } from '../../shared/charts/bar-list.component';
import { MonthTrendComponent, MonthTrendSeries } from '../../shared/charts/month-trend.component';
import { HlmBadge } from '@spartan-ng/helm/badge';
import { HlmButton } from '@spartan-ng/helm/button';
import { HlmTableImports } from '@spartan-ng/helm/table';
import { IssueStatusBadgeComponent } from '../../shared/issues/issue-status-badge.component';
import { ListCardComponent } from '../../ui/list-card.component';
import { PanelComponent } from '../../ui/panel.component';
import { StatTileComponent } from '../../ui/stat-tile.component';
import { TimeAgoPipe } from '../../shared/format/time-ago.pipe';
import { IssuesMapComponent } from '../issues/issues-map.component';

/** Command-centre Overview — the 30-second read: KPI strip, the verified-and-
 *  unanswered "needs your voice" queue, trend, category mix, hotspot mini-map
 *  and the routed-department snapshot. */
@Component({
  selector: 'app-mla-overview',
  imports: [
    DecimalPipe, RouterLink, BarListComponent, MonthTrendComponent, TimeAgoPipe, IssuesMapComponent, HlmBadge, HlmButton, HlmTableImports,
    ListCardComponent, PanelComponent, StatTileComponent,
  ],
  template: `
    <div class="ov">
      <div class="db-kpis" role="list" [attr.aria-label]="i18n.t('Overview')">
        @if (summary(); as s) {
          <ui-stat-tile role="listitem" wrap [value]="s.total" [label]="i18n.t('In your seat')" />
          <ui-stat-tile role="listitem" wrap [value]="openCount()" [label]="i18n.t('Open now')" tone="pending" />
          <ui-stat-tile role="listitem" wrap [value]="s.verified" [label]="i18n.t('Verified, awaiting action')" tone="verified" />
          <ui-stat-tile role="listitem" wrap [value]="resolutionRate() + '%'" [label]="i18n.t('Resolution rate')" />
          @if (insights(); as d) {
            <ui-stat-tile role="listitem" wrap [value]="(d.kpi.medianResolutionDays | number: '1.0-1') + ' d'" [label]="i18n.t('Median resolution')" />
          }
          @if (engagement(); as e) {
            <ui-stat-tile role="listitem" wrap [value]="(e.responseCoverage | number: '1.0-0') + '%'" [label]="i18n.t('Response coverage')" />
          }
        } @else {
          @for (_ of [1, 2, 3, 4]; track $index) { <ui-stat-tile wrap role="listitem" loading /> }
        }
      </div>

      <div class="ov-grid">
        <ui-panel class="ov-voice" [title]="i18n.t('Needs your voice')" [level]="2" [description]="i18n.t('verified · no reply · by confirmations × age')">
          <a actions hlmBtn variant="link" size="sm" routerLink="../inbox">{{ i18n.t('Open inbox') }} →</a>
          @if (voice().length === 0) {
            <p class="ov-muted">{{ i18n.t('Every verified issue has a reply — well done.') }}</p>
          }
          <ol class="ov-list">
            @for (v of voice(); track v.id; let idx = $index) {
              <li>
                <ui-list-card dense asideCompact [title]="v.title" [link]="['/issues', v.id]" [trailing]="v.createdAt | timeAgo">
                  <span media class="ov-rank" aria-hidden="true">{{ idx + 1 }}</span>
                  <ng-container badges>
                    <span hlmBadge variant="brand">▲ {{ v.reportConfirms }}</span>
                    @if (v.categoryName) { <span hlmBadge variant="outline">{{ v.categoryName }}</span> }
                  </ng-container>
                  <a aside hlmBtn variant="outline" size="xs" [routerLink]="['/issues', v.id]" [attr.aria-label]="i18n.t('Reply') + ': ' + v.title">{{ i18n.t('Reply') }}</a>
                </ui-list-card>
              </li>
            }
          </ol>
        </ui-panel>

        <div class="ov-col">
          <ui-panel [title]="i18n.t('Intake vs resolution (12 months)')" [level]="2">
            <app-month-trend [series]="trendSeries()" />
          </ui-panel>
          <ui-panel [title]="i18n.t('Top categories')" [level]="2">
            <app-bar-list [rows]="categoryRows()" colorVar="--brand" />
          </ui-panel>
        </div>

        <div class="ov-col">
          <ui-panel [title]="i18n.t('Your constituency')" [level]="2">
            <a actions hlmBtn variant="link" size="sm" routerLink="../map">{{ i18n.t('Full map') }} →</a>
            <div class="ov-map"><app-issues-map [points]="mapPoints()" [focusAcNumber]="acNumber()" [fluid]="true" /></div>
          </ui-panel>
          <ui-panel [title]="i18n.t('Departments')" [level]="2" [description]="i18n.t('open · oldest')">
            <div hlmTableContainer>
              <table hlmTable>
                <caption class="sr-only">{{ i18n.t('Departments') }}</caption>
                <thead hlmTHead>
                  <tr hlmTr><th hlmTh scope="col">{{ i18n.t('Department') }}</th><th hlmTh scope="col" class="ov-num">{{ i18n.t('Open') }}</th><th hlmTh scope="col" class="ov-num">{{ i18n.t('Oldest') }}</th></tr>
                </thead>
                <tbody hlmTBody>
                  @for (d of departments(); track d.slug) {
                    <tr hlmTr>
                      <td hlmTd class="ov-lab">{{ d.label }}</td>
                      <td hlmTd class="ov-num">{{ d.open }}</td>
                      <td hlmTd class="ov-num" [class.ov-stale]="d.oldestDays > 90">{{ d.oldestDays | number: '1.0-0' }} d</td>
                    </tr>
                  } @empty {
                    <tr hlmTr><td hlmTd colspan="3" class="ov-muted">{{ i18n.t('No routed issues yet.') }}</td></tr>
                  }
                </tbody>
              </table>
            </div>
          </ui-panel>
        </div>
      </div>
    </div>
  `,
  changeDetection: ChangeDetectionStrategy.Eager,
  styles: [
    `
      .ov { display: flex; flex-direction: column; gap: var(--ds-space-lg); padding-top: var(--ds-space-md); }
      .ov-tiles { display: grid; gap: var(--ds-space-xs); grid-template-columns: repeat(auto-fit, minmax(min(9rem, 100%), 1fr)); }
      @media (max-width: 30rem) { .ov-tiles { grid-template-columns: 1fr 1fr; } }
      .ov-muted { margin: 0; color: var(--text-secondary); font-size: var(--ds-text-meta); }
      .ov-grid { display: grid; grid-template-columns: minmax(0, 1.25fr) minmax(0, 1fr) minmax(0, 1fr); gap: var(--ds-space-md); align-items: start; }
      @media (max-width: 1100px) { .ov-grid { grid-template-columns: minmax(0, 1fr) minmax(0, 1fr); } }
      @media (max-width: 720px) { .ov-grid { grid-template-columns: minmax(0, 1fr); } }
      .ov-col { display: flex; flex-direction: column; gap: var(--ds-space-md); min-width: 0; }
      .ov-list { list-style: none; margin: 0; padding: 0; display: flex; flex-direction: column; gap: var(--ds-space-xs); }
      .ov-rank { display: grid; place-items: center; width: 100%; height: 100%; font-weight: 800; color: var(--text-brand); background: var(--brand-soft); }
      .ov-map { height: 15rem; border-radius: var(--ds-radius-md); overflow: hidden; }
      .ov-map app-issues-map { display: block; height: 100%; }
      .ov-lab { color: var(--text-primary); font-weight: 600; white-space: normal; }
      .ov-num { text-align: right; font-variant-numeric: tabular-nums; }
      .ov-stale { color: var(--status-critical-fg); font-weight: 700; }
    `,
  ],
})
export class MlaOverviewComponent implements OnInit {
  readonly i18n = inject(I18nService);
  private readonly rep = inject(RepresentativeService);
  private readonly tenant = inject(TenantService);

  readonly summary = signal<IssueSummary | null>(null);
  readonly insights = signal<RepInsights | null>(null);
  readonly engagement = signal<RepEngagement | null>(null);
  readonly voice = signal<Issue[]>([]);

  readonly acNumber = computed(() => this.tenant.constituency()?.acNumber ?? null);

  readonly openCount = computed(() => {
    const s = this.summary();
    return s ? s.total - s.resolved : 0;
  });

  readonly resolutionRate = computed(() => {
    const s = this.summary();
    if (!s || s.total === 0) return 0;
    return Math.round((s.resolved / s.total) * 1000) / 10;
  });

  readonly trendSeries = computed<MonthTrendSeries[]>(() => {
    const trend = this.insights()?.trend ?? [];
    return [
      { label: this.i18n.t('Opened'), colorVar: '--brand', points: trend.map((t) => ({ month: t.month, count: t.opened })) },
      { label: this.i18n.t('Resolved'), colorVar: '--status-resolved-fg', points: trend.map((t) => ({ month: t.month, count: t.resolved })) },
    ];
  });

  readonly categoryRows = computed<BarListRow[]>(() =>
    (this.summary()?.byCategory ?? []).slice(0, 6).map((c) => ({ label: c.name, count: c.count }))
  );

  readonly departments = computed(() => (this.insights()?.byDepartment ?? []).slice(0, 8));

  readonly mapPoints = computed<IssuePoint[]>(() =>
    this.voice()
      .filter((i) => i.mapLatitude && i.mapLongitude)
      .map((i) => ({
        id: i.id, title: i.title, categorySlug: i.categorySlug, categoryName: i.categoryName, categoryIcon: i.categoryIcon,
        status: i.displayStatus, severity: i.severity, districtName: i.districtName, photoUrl: i.photoUrl,
        latitude: i.mapLatitude as number, longitude: i.mapLongitude as number, acId: i.acId, acName: i.acName, approximate: i.approximate,
      }))
  );

  ngOnInit(): void {
    this.rep.summary().subscribe({ next: (s) => this.summary.set(s), error: () => {} });
    this.rep.insights().subscribe({ next: (d) => this.insights.set(d), error: () => {} });
    this.rep.engagement().subscribe({ next: (e) => this.engagement.set(e), error: () => {} });
    this.rep
      .queue({ verified: true, unanswered: true, sort: 'urgency', limit: 5 })
      .subscribe({ next: (items) => this.voice.set(items), error: () => {} });
  }
}
