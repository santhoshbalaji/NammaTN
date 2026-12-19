import { Component, OnInit, computed, inject, signal, ChangeDetectionStrategy } from '@angular/core';
import { I18nService } from '../../core/i18n/i18n.service';
import { RepresentativeService } from '../../core/representative/representative.service';
import { Issue, IssuePoint, IssueSummary } from '../../core/issues/issue.models';
import { IssuesMapComponent } from '../issues/issues-map.component';
import { PanelComponent } from '../../ui/panel.component';
import { StatTileComponent } from '../../ui/stat-tile.component';

/** Constituency-scoped stats + map for an elected representative. */
@Component({
  selector: 'app-rep-overview',
  imports: [IssuesMapComponent, PanelComponent, StatTileComponent],
  template: `
    <div class="ov">
      <div class="db-kpis" role="list" [attr.aria-label]="i18n.t('Overview')">
        @if (summary(); as s) {
          <ui-stat-tile role="listitem" wrap [value]="s.total" [label]="i18n.t('In your seat')" />
          <ui-stat-tile role="listitem" wrap [value]="s.unverified" [label]="i18n.t('Unverified')" tone="pending" />
          <ui-stat-tile role="listitem" wrap [value]="s.verified" [label]="i18n.t('Verified')" tone="verified" />
          <ui-stat-tile role="listitem" wrap [value]="s.fixPending" [label]="i18n.t('Fix reported')" tone="fix" />
          <ui-stat-tile role="listitem" wrap [value]="s.resolved" [label]="i18n.t('Resolved')" tone="resolved" />
          <ui-stat-tile role="listitem" wrap [value]="s.disputed" [label]="i18n.t('Disputed')" tone="disputed" />
        } @else {
          @for (_ of [1, 2, 3, 4]; track $index) { <ui-stat-tile wrap role="listitem" loading /> }
        }
      </div>
      @if (summary(); as s) {
        @if (resolutionRate() !== null) {
          <ui-panel [title]="i18n.t('Resolution rate')" [level]="2">
            <strong actions class="ov-rate">{{ resolutionRate() }}%</strong>
            <div class="ov-bar" aria-hidden="true"><div class="ov-fill" [style.width.%]="resolutionRate()"></div></div>
            <p class="ov-note">{{ s.resolved }} {{ i18n.t('of') }} {{ s.total }} {{ i18n.t('reported issues resolved & community-verified.') }}</p>
          </ui-panel>
        }
      }
      <ui-panel [title]="i18n.t('Map of your constituency')" [level]="2">
        <div class="ov-map"><app-issues-map [points]="mapPoints()" [fluid]="true" /></div>
      </ui-panel>
    </div>
  `,
  changeDetection: ChangeDetectionStrategy.Eager,
  styles: [
    `
      .ov { display: flex; flex-direction: column; gap: var(--ds-space-lg); padding-top: var(--ds-space-md); }
      .ov-tiles { display: grid; gap: var(--ds-space-xs); grid-template-columns: repeat(auto-fit, minmax(min(8.5rem, 100%), 1fr)); }
      @media (max-width: 30rem) { .ov-tiles { grid-template-columns: 1fr 1fr; } }
      .ov-rate { font-size: var(--ds-text-stat); font-weight: var(--ds-text-stat-weight); color: var(--status-resolved-fg); }
      .ov-bar { height: 0.55rem; background: var(--surface-muted); border-radius: var(--ds-radius-pill); overflow: hidden; }
      .ov-fill { height: 100%; background: var(--status-resolved-fg); }
      .ov-note { margin: 0; font-size: var(--ds-text-meta); color: var(--text-secondary); }
      .ov-map { height: 24rem; border-radius: var(--ds-radius-md); overflow: hidden; }
      .ov-map app-issues-map { display: block; height: 100%; }
    `
  ]
})
export class RepOverviewComponent implements OnInit {
  readonly i18n = inject(I18nService);
  private readonly rep = inject(RepresentativeService);

  readonly summary = signal<IssueSummary | null>(null);
  private readonly queueIssues = signal<Issue[]>([]);

  readonly resolutionRate = computed<number | null>(() => {
    const s = this.summary();
    if (!s || s.total === 0) return null;
    return Math.round((s.resolved / s.total) * 1000) / 10;
  });

  readonly mapPoints = computed<IssuePoint[]>(() =>
    this.queueIssues().filter((i) => i.mapLatitude && i.mapLongitude).map((i) => ({
      id: i.id, title: i.title, categorySlug: i.categorySlug, categoryName: i.categoryName, categoryIcon: i.categoryIcon,
      status: i.displayStatus, severity: i.severity, districtName: i.districtName, photoUrl: i.photoUrl,
      latitude: i.mapLatitude as number, longitude: i.mapLongitude as number, acId: i.acId, acName: i.acName, approximate: i.approximate
    }))
  );

  ngOnInit(): void {
    this.rep.summary().subscribe({ next: (s) => this.summary.set(s), error: () => {} });
    this.rep.queue({ limit: 200 }).subscribe({ next: (items) => this.queueIssues.set(items), error: () => {} });
  }
}
