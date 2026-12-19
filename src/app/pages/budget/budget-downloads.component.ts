import { ChangeDetectionStrategy, Component, input } from '@angular/core';
import { LucideDownload, LucideExternalLink } from '@lucide/angular';
import { HlmButton } from '@spartan-ng/helm/button';
import type { DownloadDataset } from '../../core/api/generated/models';
import { injectDashboardI18n } from '../../ui/dashboard/dashboard.i18n';
import { DATASET_TEXT, PUBLISHER_LABEL, downloadHref, unitLabel } from './budget-sources';

/**
 * The CSV downloads of the Budget & Spending datasets, as a card grid.
 *
 * Usage: `<app-budget-downloads [datasets]="index.datasets" />` — the list
 * comes from GET /budget/source-index (statewide, or `?department=` for one
 * department's rows). Each card links the CSV and the official source.
 */
@Component({
  selector: 'app-budget-downloads',
  standalone: true,
  imports: [HlmButton, LucideDownload, LucideExternalLink],
  changeDetection: ChangeDetectionStrategy.OnPush,
  styles: [`
    :host { display: block; min-width: 0; }
    .bd-grid { list-style: none; margin: 0; padding: 0; display: grid; gap: var(--ds-space-sm);
      grid-template-columns: repeat(auto-fill, minmax(17rem, 1fr)); }
    .bd-card { display: flex; flex-direction: column; gap: var(--ds-space-xs); min-width: 0; padding: var(--ds-space-md);
      border: 1px solid var(--border-default); border-radius: var(--ds-radius-md); background: var(--surface-card); }
    .bd-title { margin: 0; font-size: var(--ds-text-card-title); line-height: var(--ds-text-card-title-leading); font-weight: 700; color: var(--text-primary); }
    .bd-desc { margin: 0; font-size: var(--ds-text-body); line-height: var(--ds-text-body-leading); color: var(--text-secondary); flex: 1; }
    .bd-meta { margin: 0; font-size: var(--ds-text-meta); line-height: var(--ds-text-meta-leading); color: var(--text-secondary);
      font-variant-numeric: tabular-nums; }
    .bd-actions { display: flex; flex-wrap: wrap; align-items: center; gap: var(--ds-space-xs) var(--ds-space-sm); }
    .bd-actions svg { width: 0.9rem; height: 0.9rem; flex-shrink: 0; }
    .bd-src { display: inline-flex; align-items: center; gap: var(--ds-space-2xs); font-size: var(--ds-text-meta);
      font-weight: 600; color: var(--text-brand); text-decoration: none; }
    .bd-src:hover { text-decoration: underline; }
  `],
  template: `
    <ul class="bd-grid">
      @for (d of datasets(); track d.key) {
        <li class="bd-card">
          <h3 class="bd-title">{{ i18n.t(title(d)) }}</h3>
          <p class="bd-desc">{{ i18n.t(description(d)) }}</p>
          <p class="bd-meta">{{ meta(d) }}</p>
          <div class="bd-actions">
            <a hlmBtn variant="outline" size="sm" [href]="href(d)" download
              [attr.aria-label]="i18n.tf('Download {name} as CSV', { name: i18n.t(title(d)) })">
              <svg lucideDownload aria-hidden="true"></svg>{{ i18n.t('Download CSV') }}
            </a>
            @if (d.sourceUrl) {
              <a class="bd-src" [href]="d.sourceUrl" target="_blank" rel="noopener noreferrer">{{ i18n.t('Official source') }}<svg lucideExternalLink aria-hidden="true"></svg></a>
            }
          </div>
        </li>
      }
    </ul>
  `,
})
export class BudgetDownloadsComponent {
  readonly i18n = injectDashboardI18n();
  readonly datasets = input<readonly DownloadDataset[]>([]);

  title(d: DownloadDataset): string { return DATASET_TEXT[d.key]?.title ?? d.key; }
  description(d: DownloadDataset): string { return DATASET_TEXT[d.key]?.description ?? ''; }
  href(d: DownloadDataset): string { return downloadHref(d); }

  meta(d: DownloadDataset): string {
    const parts = [this.i18n.tf(d.rows === 1 ? '{n} row' : '{n} rows', { n: d.rows.toLocaleString('en-IN') })];
    const unit = unitLabel(d.unit);
    if (unit) parts.push(this.i18n.t(unit));
    if (d.edition) parts.push(d.edition);
    const pub = PUBLISHER_LABEL[d.publisher];
    if (pub) parts.push(this.i18n.t(pub));
    return parts.join(' · ');
  }
}
