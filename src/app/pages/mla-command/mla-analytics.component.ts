import { DecimalPipe } from '@angular/common';
import { Component, OnInit, computed, inject, signal, ChangeDetectionStrategy } from '@angular/core';

import { I18nService } from '../../core/i18n/i18n.service';
import { RepresentativeService } from '../../core/representative/representative.service';
import { RepEngagement, RepWardRow } from '../../core/representative/representative.models';
import { BarListComponent, BarListRow } from '../../shared/charts/bar-list.component';
import { PortalInsightsComponent } from '../../shared/portal-insights/portal-insights.component';
import { AsyncComponent } from '../../ui/async.component';
import { DataTableCellDirective, DataTableComponent, type DataTableColumn } from '../../ui/data-table.component';
import { PanelComponent } from '../../ui/panel.component';
import { StatTileComponent } from '../../ui/stat-tile.component';

/** Command-centre Analytics — the shared insights view scoped to the seat,
 *  plus the ward/locality leaderboard and the reply-coverage mirror. */
@Component({
  selector: 'app-mla-analytics',
  imports: [
    DecimalPipe, BarListComponent, PortalInsightsComponent, AsyncComponent, DataTableComponent, DataTableCellDirective, PanelComponent,
    StatTileComponent,
  ],
  template: `
    <div class="an">
      <app-portal-insights [fetch]="fetchInsights" heading="Constituency analytics" queueLink="../inbox" />

      <div class="an-grid">
        <ui-panel plain [title]="i18n.t('Ward leaderboard')" [description]="i18n.t('by locality · open first')">
          <ui-data-table [columns]="wardColumns()" [rows]="wards()" [rowKey]="wardKey" [pageSize]="10" [pageSizes]="[10, 25, 50]"
            [caption]="i18n.t('Ward leaderboard')" [emptyText]="i18n.t('No locality data yet.')">
            <ng-template uiCell="label" let-wd><span class="an-lab">{{ wd.label }}</span></ng-template>
            <ng-template uiCell="open" let-wd><strong class="an-open">{{ wd.open }}</strong></ng-template>
            <ng-template uiCell="median" let-wd>{{ wd.medianDays > 0 ? (wd.medianDays | number: '1.0-1') : '—' }}</ng-template>
          </ui-data-table>
        </ui-panel>

        <ui-panel [title]="i18n.t('Your response record')">
          <ui-async [state]="engagement() ? 'ready' : 'loading'" [skeletonRows]="3">
            @if (engagement(); as e) {
              <div class="an-cov">
                <ui-stat-tile [value]="(e.responseCoverage | number: '1.0-0') + '%'" [label]="i18n.t('Response coverage')" />
                <p class="an-note">
                  <b>{{ e.verifiedReplied }}</b> {{ i18n.t('of') }} <b>{{ e.verifiedTotal }}</b>
                  {{ i18n.t('verified issues carry a badged office reply.') }}<br />
                  {{ i18n.t('Median first reply') }}: <b>{{ e.medianFirstReplyDays | number: '1.0-1' }} {{ i18n.t('days') }}</b>
                </p>
              </div>
              <h4 class="an-h4">{{ i18n.t('Replies per month') }}</h4>
              <app-bar-list [rows]="replyRows()" colorVar="--brand" />
            }
          </ui-async>
        </ui-panel>
      </div>
    </div>
  `,
  changeDetection: ChangeDetectionStrategy.Eager,
  styles: [
    `
      .an { display: flex; flex-direction: column; gap: var(--ds-space-lg); padding-top: var(--ds-space-md); }
      .an-grid { display: grid; grid-template-columns: minmax(0, 1.2fr) minmax(0, 1fr); gap: var(--ds-space-md); align-items: start; }
      @media (max-width: 860px) { .an-grid { grid-template-columns: minmax(0, 1fr); } }
      .an-lab { color: var(--text-primary); font-weight: 600; white-space: normal; }
      .an-open { color: var(--text-brand); }
      .an-cov { display: flex; gap: var(--ds-space-md); align-items: center; flex-wrap: wrap; }
      .an-cov ui-stat-tile { flex: 0 0 auto; }
      .an-note { margin: 0; flex: 1 1 14rem; font-size: var(--ds-text-label); color: var(--text-secondary); line-height: 1.5; }
      .an-h4 { margin: var(--ds-space-sm) 0 0; font-size: var(--ds-text-label); font-weight: 700; color: var(--text-muted); }
    `,
  ],
})
export class MlaAnalyticsComponent implements OnInit {
  readonly i18n = inject(I18nService);
  private readonly rep = inject(RepresentativeService);

  readonly wards = signal<RepWardRow[]>([]);
  readonly engagement = signal<RepEngagement | null>(null);

  readonly fetchInsights = () => this.rep.insights();
  readonly wardKey = (w: RepWardRow) => w.label;
  readonly wardColumns = computed<DataTableColumn<RepWardRow>[]>(() => [
    { key: 'label', header: this.i18n.t('Ward / locality'), sortable: true },
    { key: 'open', header: this.i18n.t('Open'), sortable: true, align: 'end' },
    { key: 'total', header: this.i18n.t('Total'), sortable: true, align: 'end' },
    { key: 'median', header: this.i18n.t('Median days'), sortable: true, align: 'end', value: (w) => w.medianDays },
  ]);

  replyRows(): BarListRow[] {
    return (this.engagement()?.repliesByMonth ?? []).map((m) => ({ label: m.label, count: m.count }));
  }

  ngOnInit(): void {
    this.rep.insightsWards().subscribe({ next: (r) => this.wards.set((r.wards ?? []).slice(0, 12)), error: () => {} });
    this.rep.engagement().subscribe({ next: (e) => this.engagement.set(e), error: () => {} });
  }
}
