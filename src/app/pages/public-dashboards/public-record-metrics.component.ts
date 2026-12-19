import { ChangeDetectionStrategy, Component, inject, input } from '@angular/core';
import { I18nService } from '../../core/i18n/i18n.service';
import { PublicDashboardCounts } from '../../core/public-dashboards/public-dashboard.models';
import { StatTileComponent } from '../../ui/stat-tile.component';

/**
 * The six public-report KPIs shared by the Minister, Assembly and Department
 * public records — `ui-stat-tile`s (number over label, status-tone number,
 * muted hint), wrapping on narrow screens.
 */
@Component({
  selector: 'app-public-record-metrics',
  imports: [StatTileComponent],
  changeDetection: ChangeDetectionStrategy.OnPush,
  host: { role: 'group', '[attr.aria-label]': 'label()' },
  template: `
    <ui-stat-tile wrap [value]="counts().total" [label]="i18n.t('Public reports')" [hint]="totalHint()" />
    <ui-stat-tile wrap [value]="counts().open" tone="pending" [label]="i18n.t('Open')" [hint]="i18n.t('not community-confirmed fixed')" />
    <ui-stat-tile wrap [value]="counts().verified" tone="verified" [label]="i18n.t('Community verified')" [hint]="i18n.t('report confirmation threshold met')" />
    <ui-stat-tile wrap [value]="counts().fixPending" tone="fix" [label]="i18n.t('Fix awaiting review')" [hint]="i18n.t('a fix has been reported')" />
    <ui-stat-tile wrap [value]="counts().resolved" tone="resolved" [label]="i18n.t('Community-confirmed fixed')" [hint]="i18n.t('fix confirmation threshold met')" />
    <ui-stat-tile wrap [value]="counts().disputed" tone="disputed" [label]="i18n.t('Disputed')" [hint]="i18n.t('report or fix disputed')" />
  `,
  styles: [`
    :host { display: flex; flex-wrap: wrap; gap: var(--ds-space-xs); }
    ui-stat-tile { flex: 1 1 9.5rem; }
    @media (max-width: 600px) { ui-stat-tile { flex-basis: 40%; } }
  `],
})
export class PublicRecordMetricsComponent {
  protected readonly i18n = inject(I18nService);
  readonly counts = input.required<PublicDashboardCounts>();
  /** Translated caption under "Public reports" (e.g. "published on NammaTN"). */
  readonly totalHint = input('');
  /** Translated accessible name for the group. */
  readonly label = input('');
}
