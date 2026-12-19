import { Component, OnInit, inject, ChangeDetectionStrategy } from '@angular/core';
import { RouterLink } from '@angular/router';
import {
  LucideDynamicIcon,
  LucideDatabase,
  LucideDownload,
  LucideFileSpreadsheet,
  LucideMapPin,
  LucideChartBar,
  LucideScale,
  type LucideIcon,
} from '@lucide/angular';
import { environment } from '../../../environments/environment';
import { Endpoints } from '../../core/api/generated/endpoints';
import { MetaService } from '../../core/meta/meta.service';
import { HlmBadge } from '@spartan-ng/helm/badge';
import { HlmButton } from '@spartan-ng/helm/button';
import { ListCardComponent } from '../../ui/list-card.component';
import { PageHeaderComponent } from '../../ui/page-header.component';
import { DashboardPageComponent } from '../../ui/dashboard/dashboard-page.component';
import { injectDashboardI18n } from '../../ui/dashboard/dashboard.i18n';
import { SourceNoteComponent } from '../../ui/dashboard/source-note.component';
import { PanelComponent } from '../../ui/panel.component';

interface Export {
  icon: LucideIcon;
  title: string;
  format: string;
  description: string;
  href: string;
  filename: string;
}

/**
 * Open Data — the public dataset hub (roadmap item 8).
 *
 * Explains what NammaTN publishes as open data and links the three backend
 * exports as direct downloads. No account is needed — these mirror the civic-
 * transparency promise the rest of the app makes. Anchors point at the real file
 * endpoints under `environment.apiUrl/open-data/…`; the backend returns file
 * downloads with the right Content-Disposition, so a plain `<a download>` works
 * (no JS/blob handling required, and it's SSR-/prerender-safe).
 */
@Component({
  selector: 'app-open-data',
  imports: [
    RouterLink, LucideDynamicIcon, DashboardPageComponent, PageHeaderComponent, PanelComponent, SourceNoteComponent, ListCardComponent,
    HlmButton, HlmBadge,
  ],
  template: `
    <ui-dashboard-page>
      <ui-page-header class="db-head"
        [title]="i18n.t('Tamil Nadu civic data, open to everyone')"
        [description]="i18n.t('NammaTN is built on open civic data. Citizen-reported issues and the source-linked 2026–27 RBE budget layer are published below as plain, machine-readable files — free to download, analyse and build on. No account needed.')">
        <ui-source-note meta asOf="2026-10-13" [asOfLabel]="i18n.t('Reference data review')"
          [coverage]="i18n.t('Civic API exports are generated at download time. Dated source-review reports remain snapshots of their stated review date.')" />
      </ui-page-header>

      <ui-panel id="reference-sources" class="od-ref" [level]="2" [title]="i18n.t('Reference data review')">
        <p class="od-desc">{{ i18n.t('The reviewed snapshot covers ministers, Assembly members, secretariat posts, collectors, all 39 Lok Sabha MPs, confirmed police and forest leadership, heritage references, police contacts and official GIS facility records. Government delivery events link to individual releases; a launch does not establish that a promise has been fulfilled.') }}</p>
        <div class="od-ref-links">
          <a hlmBtn variant="outline" size="sm" href="/data/officer-source-review-2026-10-13.json" download>
            <svg [lucideIcon]="icons.download" class="h-4 w-4" aria-hidden="true"></svg>{{ i18n.t('Download officer evidence and unresolved directory claims') }}
          </a>
          <a hlmBtn variant="outline" size="sm" href="/data/reference-refresh-2026-10-13.json" download>
            <svg [lucideIcon]="icons.download" class="h-4 w-4" aria-hidden="true"></svg>{{ i18n.t('Download source dates, coverage and unresolved gaps') }}
          </a>
        </div>
        <ui-source-note foot compact [coverage]="i18n.t('Coverage is partial. The IAS master roster and some transfer records still need verification. GIS download dates do not establish when facilities were surveyed. Hospital staffing, live beds, spending actuals and operational performance require separate evidence.')" />
      </ui-panel>

      <ui-panel plain [level]="2" [title]="i18n.t('Dataset downloads')" [count]="exports.length">
        <ul class="od-list">
          @for (e of exports; track e.href) {
            <li>
              <ui-list-card [title]="i18n.t(e.title)" [level]="3">
                <span media class="od-icon"><svg [lucideIcon]="e.icon" aria-hidden="true"></svg></span>
                <ng-container badges><span hlmBadge variant="outline">{{ e.format }}</span></ng-container>
                <!-- Full text (the card's description slot clamps to two lines). -->
                <p class="od-desc">{{ i18n.t(e.description) }}</p>
                <div aside>
                  <a hlmBtn size="sm" [href]="e.href" [attr.download]="e.filename" [attr.aria-label]="i18n.t('Download') + ' · ' + i18n.t(e.title)">
                    <svg [lucideIcon]="icons.download" class="h-4 w-4" aria-hidden="true"></svg>{{ i18n.t('Download') }}
                  </a>
                </div>
              </ui-list-card>
            </li>
          }
        </ul>
      </ui-panel>

      <ui-panel [level]="2" [title]="i18n.t('Using this data')">
        <ul class="od-notes">
          <li>{{ i18n.t('The exports contain only public issues — reports hidden by their author and confidential (women-safety) reports are excluded. No personal or contact information is included.') }}</li>
          <li>{{ i18n.t('NammaTN is an independent civic project and is not an official Government of Tamil Nadu dataset. Please attribute NammaTN if you reuse this data.') }}</li>
        </ul>
      </ui-panel>

      <nav class="db-related" [attr.aria-label]="i18n.t('Related')">
        <span>{{ i18n.t('Prefer to browse?') }}</span>
        <a hlmBtn variant="link" size="sm" routerLink="/issues">{{ i18n.t('Open the issues board & map') }}</a>
        <a hlmBtn variant="link" size="sm" routerLink="/assemblies">{{ i18n.t('See the Assembly public records') }}</a>
      </nav>
    </ui-dashboard-page>
  `,
  changeDetection: ChangeDetectionStrategy.OnPush,
  styles: [`
    .od-ref { scroll-margin-top: var(--ds-space-lg); }
    .od-ref-links { display: flex; flex-wrap: wrap; gap: var(--ds-space-xs); }
    .od-ref-links a { white-space: normal; height: auto; max-width: 100%; text-align: left; }
    .od-desc { margin: 0; font-size: var(--ds-text-body); line-height: var(--ds-text-body-leading); color: var(--text-secondary); }
    .od-list { list-style: none; margin: 0; padding: 0; display: grid; gap: var(--ds-space-xs); grid-template-columns: repeat(auto-fill, minmax(min(100%, 30rem), 1fr)); }
    .od-list > li { display: flex; min-width: 0; }
    .od-list ui-list-card { flex: 1; min-width: 0; }
    .od-icon { position: absolute; inset: 0; display: grid; place-items: center; background: var(--brand-soft); color: var(--text-brand); }
    .od-icon svg { width: 1.25rem; height: 1.25rem; }
    :host ::ng-deep .ui-lc-media:has(.od-icon) { width: 3rem; min-height: 3rem; align-self: flex-start; }
    .od-notes { margin: 0; padding-left: 1.1rem; display: grid; gap: var(--ds-space-xs); list-style: disc; }
    .od-notes li { font-size: var(--ds-text-body); line-height: var(--ds-text-body-leading); color: var(--text-secondary); }
  `],
})
export class OpenDataComponent implements OnInit {
  readonly i18n = injectDashboardI18n();
  private readonly meta = inject(MetaService);

  readonly icons = {
    database: LucideDatabase,
    download: LucideDownload,
  };

  private readonly base = environment.apiUrl;
  readonly exports: Export[] = [
    {
      icon: LucideFileSpreadsheet,
      title: 'Citizen issues',
      format: 'CSV',
      description:
        'Every public civic issue as a row — category, status, district, constituency and dates. Open it in any spreadsheet.',
      href: `${this.base}${Endpoints.getOpenDataIssuesCsv.path}`,
      filename: 'nammatn-issues.csv',
    },
    {
      icon: LucideMapPin,
      title: 'Citizen issues (geo)',
      format: 'GeoJSON',
      description:
        'The same issues as geographic features, ready to drop into QGIS, Leaflet or Mapbox for mapping.',
      href: `${this.base}${Endpoints.getOpenDataIssuesGeojson.path}`,
      filename: 'nammatn-issues.geojson',
    },
    {
      icon: LucideChartBar,
      title: 'Summary statistics',
      format: 'CSV',
      description:
        'Aggregate counts — totals by status and by category — for quick charts and dashboards.',
      href: `${this.base}${Endpoints.getOpenDataSummaryCsv.path}`,
      filename: 'nammatn-summary.csv',
    },
    {
      icon: LucideScale,
      title: 'RBE budget demands',
      format: 'CSV',
      description:
        'All 55 source-linked demand cards, with explicit combined/unallocated scope fields to prevent double-counting.',
      href: `${this.base}/open-data/budget.csv?year=2026-27`,
      filename: 'nammatn-budget-demands.csv',
    },
    {
      icon: LucideDatabase,
      title: 'Budget transparency bundle',
      format: 'JSON',
      description:
        'Fiscal revisions, source registry, announcements, works, MTFP projections and district coverage in one machine-readable payload.',
      href: `${this.base}/open-data/budget.json?year=2026-27`,
      filename: 'nammatn-budget.json',
    },
    {
      icon: LucideFileSpreadsheet,
      title: 'RBE announcement registry',
      format: 'CSV',
      description:
        'The structured source-linked announcement registry with source paragraphs, owners, targets, amount semantics, district mappings and delivery status.',
      href: `${this.base}/open-data/announcements.csv?year=2026-27`,
      filename: 'nammatn-budget-announcements.csv',
    },
    {
      icon: LucideMapPin,
      title: 'Budget works (geo)',
      format: 'GeoJSON',
      description:
        'Verified geocoded budget works for mapping; source-queued rows without coordinates are intentionally excluded.',
      href: `${this.base}/open-data/works.geojson?year=2026-27`,
      filename: 'nammatn-budget-works.geojson',
    },
  ];

  ngOnInit(): void {
      this.meta.set({
        title: this.i18n.t('Open Data'),
        description: this.i18n.t(
          'Download NammaTN’s open civic and budget dataset for Tamil Nadu — citizen issues, 2026–27 RBE demands, announcements, works and fiscal transparency data.',
        ),
      url: '/open-data',
    });
  }
}
