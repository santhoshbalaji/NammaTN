import { Component, DestroyRef, OnInit, computed, inject, signal, ChangeDetectionStrategy } from '@angular/core';
import { takeUntilDestroyed } from '@angular/core/rxjs-interop';
import { DecimalPipe } from '@angular/common';
import { ActivatedRoute, RouterLink } from '@angular/router';
import { LucideChevronRight, LucideDroplets, LucideMapPin, LucideMegaphone } from '@lucide/angular';
import { HlmBadge } from '@spartan-ng/helm/badge';
import { HlmButton } from '@spartan-ng/helm/button';
import { AsyncComponent, type AsyncState } from '../../ui/async.component';
import { BreadcrumbComponent } from '../../ui/detail/breadcrumb.component';
import { DetailMapComponent } from '../../ui/detail/detail-map.component';
import { DetailPageComponent } from '../../ui/detail/detail-page.component';
import { injectDetailI18n } from '../../ui/detail/detail.i18n';
import { DisplayCasePipe, distinctParts } from '../../ui/display-text';
import { ListCardComponent } from '../../ui/list-card.component';
import { PageHeaderComponent } from '../../ui/page-header.component';
import { PanelComponent } from '../../ui/panel.component';
import { StatTileComponent } from '../../ui/stat-tile.component';
import { MetaService } from '../../core/meta/meta.service';
import { isPlaceholderName, waterAssetMeta } from '../../core/meta/page-meta';
import { IssueService } from '../../core/issues/issue.service';
import { Issue } from '../../core/issues/issue.models';
import { WaterAssetService } from '../../core/water-assets/water-asset.service';
import { StorageReading, WaterAssetDetail } from '../../core/water-assets/water-asset.models';
import { IssueStatusBadgeComponent } from '../../shared/issues/issue-status-badge.component';
import { TimeAgoPipe } from '../../shared/format/time-ago.pipe';

@Component({
  selector: 'app-water-asset-detail',
  imports: [
    DecimalPipe, RouterLink, IssueStatusBadgeComponent, TimeAgoPipe, PageHeaderComponent, PanelComponent, StatTileComponent,
    AsyncComponent, BreadcrumbComponent, DetailMapComponent, DetailPageComponent, DisplayCasePipe, ListCardComponent,
    HlmButton, HlmBadge, LucideChevronRight, LucideDroplets, LucideMapPin, LucideMegaphone,
  ],
  template: `
    <ui-detail-page [fallbackTitle]="state() === 'ready' ? '' : i18n.t('Waterbody')">
      <ui-breadcrumb [items]="[{ label: i18n.t('Water bodies & dams'), link: '/water-resources' }, { label: detail() ? i18n.pick(detail()!.name, detail()!.nameLocal) : '' }]" />

      <ui-async class="dt-content" [state]="state()" skeleton="cards" [skeletonRows]="2" [errorText]="error()" (retry)="load()">
        @if (detail(); as d) {
            <ui-page-header class="dt-head" [title]="i18n.pick(d.name, d.nameLocal) | displayCase" [subtitle]="i18n.lang() === 'ta' ? '' : (d.nameLocal || '')">
              <p meta class="dt-meta">
                @if (placeLine(d)) { <span><svg lucideMapPin aria-hidden="true"></svg>{{ placeLine(d) }}</span> }
                <span><svg lucideDroplets aria-hidden="true"></svg>{{ metaLine(d) }}</span>
              </p>
              <!-- Cross-department interlink (docs/nrd-hrm-departmental-portals.md §3.1):
                   the canonical owner plus any other department typed-linked to this
                   asset, e.g. Natural Resources as the sand-mining regulator on a
                   river reach — one asset, correctly attributed in more than one portal. -->
              @if (d.ownerDepartmentName || d.relatedDepartments.length > 0) {
                <div meta class="dt-badges">
                  @if (d.ownerDepartmentName) {
                    <span hlmBadge variant="civic">{{ i18n.t('Managed by') }} {{ d.ownerDepartmentName }}</span>
                  }
                  @for (rel of d.relatedDepartments; track rel.departmentSlug) {
                    <span hlmBadge variant="outline">{{ relationLabel(rel.relation) }} {{ rel.departmentName }}</span>
                  }
                </div>
              }
              <a actions hlmBtn size="sm" class="dt-primary" routerLink="/report"
                [queryParams]="{ category: 'water-bodies', waterAssetId: d.id, districtId: d.districtId || null, lat: d.latitude || null, lng: d.longitude || null }">
                <svg lucideMegaphone class="h-4 w-4" aria-hidden="true"></svg>{{ i18n.t('Report an issue here') }}
              </a>
            </ui-page-header>

            <!-- Issue track record -->
            <div class="dt-kpis" role="group" [attr.aria-label]="i18n.t('Issues at this waterbody')">
              <ui-stat-tile wrap [value]="d.openIssues" [label]="i18n.t('Open issues')" [tone]="d.openIssues > 0 ? 'pending' : 'default'" />
              <ui-stat-tile wrap [value]="d.resolvedIssues" [label]="i18n.t('Resolved')" tone="resolved" />
              <ui-stat-tile wrap [value]="d.encroachmentReports" [label]="i18n.t('Encroachment reports')" />
              <ui-stat-tile wrap [value]="d.avgRating ? (d.avgRating | number: '1.1-1') : '—'" [label]="i18n.t('Citizen rating')" />
            </div>

          <div class="dt-body">
            <div class="dt-main">
            <!-- Storage level — shown only where officials have logged a reading. -->
            @if (d.currentStorageMcft != null) {
              <ui-panel [title]="i18n.t('Storage level')" [level]="2">
                @if (d.storageUpdatedAt) {
                  <span actions class="wa-when">{{ i18n.t('Updated') }} {{ d.storageUpdatedAt | timeAgo }}</span>
                }
                <div class="wa-gauge" role="img" [attr.aria-label]="gaugeLabel(d)">
                  <div class="wa-gauge-fill" [attr.data-band]="pctBand(d.storagePercent ?? 0)" [style.width.%]="clampPct(d.storagePercent ?? 0)"></div>
                </div>
                <p class="wa-gauge-text">
                  <span class="wa-gauge-num">{{ d.currentStorageMcft | number: '1.0-1' }}</span>
                  @if (d.capacityMcft) { / {{ d.capacityMcft | number: '1.0-1' }} } {{ i18n.t('mcft') }}
                  @if (d.storagePercent != null) {
                    <span class="wa-gauge-pct" [attr.data-band]="pctBand(d.storagePercent)">{{ d.storagePercent | number: '1.0-0' }}% {{ i18n.t('full') }}</span>
                  }
                </p>

                @if (history().length > 1) {
                  <div class="wa-history" role="img" [attr.aria-label]="i18n.t('Recent storage readings')">
                    @for (r of history(); track r.recordedAt) {
                      <div class="wa-history-bar" [attr.data-band]="pctBand(readingPct(r))" [style.height.%]="barHeight(r)" [title]="readingTitle(r)"></div>
                    }
                  </div>
                  <p class="wa-note">{{ i18n.t('Recent storage readings, oldest to newest') }}</p>
                }
              </ui-panel>
            }

            <ui-panel [title]="i18n.t('Issues at this waterbody')" [level]="2">
              @if (issues().length) {
                <a actions hlmBtn variant="link" size="sm" class="wa-more" routerLink="/issues" [queryParams]="{ waterAssetId: d.id, context: i18n.pick(d.name, d.nameLocal) }">
                  {{ i18n.t('View all') }} <svg lucideChevronRight class="h-3.5 w-3.5" aria-hidden="true"></svg>
                </a>
              }
              <ui-async [state]="issuesState()" skeleton="cards" [skeletonRows]="2" [emptyText]="i18n.t('No issues reported at this waterbody yet.')">
                <ul class="dt-list">
                  @for (issue of issues(); track issue.id) {
                    <li>
                      <ui-list-card dense chevron [title]="issue.title" [link]="['/issues', issue.id]" [trailing]="'' + (issue.createdAt | timeAgo)" [level]="3">
                        <ng-container badges><app-issue-status-badge [status]="issue.displayStatus" /></ng-container>
                        <ng-container meta>@if (issue.categoryName) { <span>{{ issue.categoryName }}</span> }</ng-container>
                      </ui-list-card>
                    </li>
                  }
                </ul>
              </ui-async>
            </ui-panel>
            </div>

            <aside class="dt-rail" [attr.aria-label]="i18n.t('Location')">
              <ui-panel [title]="i18n.t('Location')" [level]="2">
                <ui-detail-map [lat]="d.latitude" [lng]="d.longitude" [title]="i18n.pick(d.name, d.nameLocal)" [district]="d.districtName" />
              </ui-panel>
            </aside>
          </div>
        }
      </ui-async>
    </ui-detail-page>
  `,
  changeDetection: ChangeDetectionStrategy.Eager,
  styles: [`
    .wa-more { padding-inline: 0; height: auto; font-weight: 600; }
    .wa-when, .wa-note { margin: 0; font-size: var(--ds-text-meta); color: var(--text-muted); }
    .wa-gauge { height: 0.85rem; border-radius: var(--ds-radius-pill); background: var(--surface-muted); border: 1px solid var(--border-default); overflow: hidden; }
    .wa-gauge-fill { height: 100%; min-width: 2px; border-radius: var(--ds-radius-pill); background: var(--text-muted); }
    .wa-gauge-text { display: flex; align-items: center; flex-wrap: wrap; gap: var(--ds-space-2xs); margin: 0; font-size: var(--ds-text-label); color: var(--text-secondary); }
    .wa-gauge-num { font-weight: 700; color: var(--text-primary); }
    .wa-gauge-pct { margin-left: auto; font-weight: 700; color: var(--text-secondary); }
    .wa-history { display: flex; align-items: flex-end; gap: var(--ds-space-2xs); height: 3.2rem; margin-top: var(--ds-space-2xs); }
    .wa-history-bar { flex: 1 1 0; max-width: 1.6rem; min-height: 3px; border-radius: var(--ds-radius-sm) var(--ds-radius-sm) 0 0; background: var(--text-muted); }
    [data-band='high'].wa-gauge-fill, [data-band='high'].wa-history-bar { background: var(--status-verified-fg); }
    [data-band='low'].wa-gauge-fill, [data-band='low'].wa-history-bar { background: var(--status-pending-fg); }
    [data-band='crit'].wa-gauge-fill, [data-band='crit'].wa-history-bar { background: var(--status-critical-fg); }
    .wa-gauge-pct[data-band='high'] { color: var(--status-verified-fg); }
    .wa-gauge-pct[data-band='low'] { color: var(--status-pending-fg); }
    .wa-gauge-pct[data-band='crit'] { color: var(--status-critical-fg); }
  `],
})
export class WaterAssetDetailComponent implements OnInit {
  private readonly service = inject(WaterAssetService);
  private readonly issueSvc = inject(IssueService);
  private readonly route = inject(ActivatedRoute);
  private readonly meta = inject(MetaService);
  /** The noindex decisions below must not land on a page opened afterwards. */
  private readonly destroyRef = inject(DestroyRef);
  readonly i18n = injectDetailI18n();

  readonly loading = signal(true);
  readonly error = signal('');
  readonly detail = signal<WaterAssetDetail | null>(null);
  readonly issues = signal<Issue[]>([]);
  readonly issuesLoading = signal(true);
  /** Last ~12 storage readings, oldest → newest (API is newest first). */
  readonly history = signal<StorageReading[]>([]);
  /** Tallest reading in the window — history bars scale against it. */
  private historyMax = 0;

  readonly state = computed<AsyncState>(() => this.loading() ? 'loading' : this.error() ? 'error' : 'ready');
  readonly issuesState = computed<AsyncState>(() => this.issuesLoading() ? 'loading' : this.issues().length ? 'ready' : 'empty');

  /** Colour band for a % — mirrors the portal registry chips. */
  pctBand(p: number): 'high' | 'mid' | 'low' | 'crit' {
    if (p >= 80) return 'high';
    if (p >= 40) return 'mid';
    if (p >= 20) return 'low';
    return 'crit';
  }

  clampPct(p: number): number { return Math.max(0, Math.min(100, p)); }

  gaugeLabel(d: WaterAssetDetail): string {
    const pct = d.storagePercent != null ? ` (${Math.round(d.storagePercent)}%)` : '';
    return `${this.i18n.t('Storage level')}: ${d.currentStorageMcft} ${this.i18n.t('mcft')}${pct}`;
  }

  readingPct(r: StorageReading): number {
    const total = r.totalMcft ?? this.detail()?.capacityMcft;
    return total && total > 0 ? (r.currentMcft * 100) / total : 50;
  }

  barHeight(r: StorageReading): number {
    return this.historyMax > 0 ? Math.max(6, (r.currentMcft * 100) / this.historyMax) : 6;
  }

  readingTitle(r: StorageReading): string {
    const when = new Date(r.recordedAt).toLocaleDateString(this.i18n.lang() === 'ta' ? 'ta-IN' : 'en-IN', { day: 'numeric', month: 'short', year: 'numeric' });
    return `${when} — ${r.currentMcft} ${this.i18n.t('mcft')}`;
  }

  /** Chip prefix for a non-owner department relation ("Regulated by X" /
   *  "Stakeholder: X"); falls back to the raw relation for any future kind. */
  relationLabel(relation: string): string {
    if (relation === 'regulator') return this.i18n.t('Regulated by');
    if (relation === 'stakeholder') return `${this.i18n.t('Stakeholder')}:`;
    return relation;
  }

  /** district · taluk (the meta line's place item). */
  placeLine(d: WaterAssetDetail): string {
    return distinctParts([d.districtName, d.talukName]).join(' · ');
  }

  /** type · custodian · basin · area (when present). */
  metaLine(d: WaterAssetDetail): string {
    return [
      d.type === 'reservoir' ? this.i18n.t('Reservoir') : this.i18n.t('Tank'),
      d.custodian,
      d.basinName ? `${d.basinName} ${this.i18n.t('basin')}` : '',
      d.areaHa ? `${Math.round(d.areaHa)} ha` : '',
    ]
      .filter(Boolean)
      .join(' · ');
  }

  ngOnInit(): void {
    this.load();
  }

  load(): void {
    const id = Number(this.route.snapshot.paramMap.get('id'));
    this.loading.set(true);
    this.error.set('');
    if (!id) {
      this.error.set(this.i18n.t('Invalid waterbody.'));
      this.loading.set(false);
      this.issuesLoading.set(false);
      this.meta.noindex();
      return;
    }
    this.service.waterAsset(id).pipe(takeUntilDestroyed(this.destroyRef)).subscribe({
      next: (d) => {
        this.detail.set(d);
        this.loading.set(false);
        // Unnamed / placeholder-named tanks stay reachable but unindexed (as server-side).
        if (isPlaceholderName(d.name)) this.meta.noindex();
        this.meta.set(waterAssetMeta(d, this.i18n));
      },
      error: (e: { status?: number }) => {
        this.error.set(this.i18n.t('Could not load this waterbody.'));
        this.loading.set(false);
        // A definite 404 (missing or deactivated) de-indexes the URL; transient errors never do.
        if (e?.status === 404) this.meta.noindex();
      },
    });
    this.service.storageHistory(id).subscribe({
      next: (readings) => {
        const window = readings.slice(0, 12).reverse();
        this.historyMax = Math.max(0, ...window.map((r) => r.currentMcft));
        this.history.set(window);
      },
      error: () => {},
    });
    this.issueSvc.list({ waterAssetId: id, sort: 'recent', limit: 10 }).pipe(takeUntilDestroyed(this.destroyRef)).subscribe({
      next: (list) => {
        this.issues.set(list);
        this.issuesLoading.set(false);
        // No public report: too thin to index (as server-side and in the sitemap).
        // The reporter's own hidden reports are in the list but don't count; a
        // failed request decides nothing.
        if (!list.some((i) => i.isPublic !== false)) this.meta.noindex();
      },
      error: () => this.issuesLoading.set(false),
    });
  }
}
