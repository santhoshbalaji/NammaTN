import { Component, OnInit, computed, inject, signal, ChangeDetectionStrategy } from '@angular/core';
import { LucideMapPin, LucideShieldCheck, provideLucideIcons } from '@lucide/angular';
import { HlmBadge } from '@spartan-ng/helm/badge';
import { HlmButton } from '@spartan-ng/helm/button';
import { PublicMinisterRow } from '../../core/public-dashboards/public-dashboard.models';
import { PublicDashboardService } from '../../core/public-dashboards/public-dashboard.service';
import { AsyncComponent, AsyncState } from '../../ui/async.component';
import { DirectoryPageComponent, DirectoryToolbarComponent, ResultCountComponent } from '../../ui/directory-page.component';
import { injectDirectoryI18n } from '../../ui/directory/directory.i18n';
import { FilterChipOption, FilterChipsComponent } from '../../ui/filter-chips.component';
import { FilterTagComponent } from '../../ui/filter-tag.component';
import { ListCardComponent } from '../../ui/list-card.component';
import { matchesQuery, pageSlice, urlListState } from '../../ui/list-query';
import { NoticeComponent } from '../../ui/notice.component';
import { PageHeaderComponent } from '../../ui/page-header.component';
import { PagerComponent } from '../../ui/pager.component';
import { StatTileComponent } from '../../ui/stat-tile.component';

type MinisterFilter = '' | 'reports' | 'unmapped';

/**
 * Council of Ministers directory (Government hub tab), on the directory
 * pattern: level-2 header under the hub, portfolio notice, KPI strip, chips,
 * search, count, a paged grid of person cards. Search, the All / With
 * reports / Mapping pending filter and the page live in the URL
 * (?q=…&filter=reports&page=2) so links and Back restore the view.
 */
@Component({
  selector: 'app-minister-directory',
  imports: [
    LucideMapPin, HlmBadge, HlmButton, AsyncComponent, FilterChipsComponent, FilterTagComponent, ListCardComponent, NoticeComponent,
    DirectoryPageComponent, DirectoryToolbarComponent, ResultCountComponent, PageHeaderComponent, PagerComponent, StatTileComponent,
  ],
  providers: [provideLucideIcons(LucideShieldCheck)],
  template: `
    <ui-directory-page inHub>
      <ui-page-header class="dp-head" [level]="2" [bordered]="false"
        [title]="i18n.t('Ministers')"
        [description]="i18n.t('Explore the public reports associated with each Minister’s mapped departments. The record follows portfolios, not personal claims of performance.')" />

      <ui-notice class="dp-notice" [icon]="'shield-check'"><strong>{{ i18n.t('Portfolio association, not official receipt.') }}</strong> {{ i18n.t('NammaTN groups public reports by departments listed under each Minister. It does not mean a Minister received, acknowledged or acted on those reports.') }}</ui-notice>

      <div class="dp-kpis" role="list" [attr.aria-label]="i18n.t('Minister directory summary')">
        <ui-stat-tile role="listitem" [loading]="loading()" [value]="rows().length" [label]="i18n.t('Ministers')" />
        <ui-stat-tile role="listitem" [loading]="loading()" [value]="portfolioLinks()" [label]="i18n.t('Minister–department links')" />
        <ui-stat-tile role="listitem" [loading]="loading()" [value]="withReports()" [label]="i18n.t('with public records')" />
      </div>

      <ui-filter-chips class="dp-chips" controlled [options]="filterOptions()" [value]="list.get('filter') || 'all'"
        (picked)="setFilter($event)" [ariaLabel]="i18n.t('Filter Ministers')" />

      @if (anyFilter()) {
        <div class="dp-applied">
          @if (list.get('q'); as q) { <ui-filter-tag (remove)="list.setFilters({ q: '' })">"{{ q }}"</ui-filter-tag> }
          @if (filterLabel(); as fl) { <ui-filter-tag (remove)="list.setFilters({ filter: '' })">{{ fl }}</ui-filter-tag> }
          <button hlmBtn variant="link" size="xs" type="button" (click)="list.clear()">{{ i18n.t('Clear all') }}</button>
        </div>
      }

      <ui-directory-toolbar class="dp-toolbar" [query]="list.get('q')" (queryChange)="list.setFilters({ q: $event }, { replace: true })"
        [placeholder]="i18n.t('Search Minister, constituency or portfolio…')" [searchLabel]="i18n.t('Search Ministers')" />

      <ui-async [state]="state()" skeleton="cards" [skeletonRows]="4"
        [emptyText]="i18n.t('No Ministers match these filters.') + ' ' + i18n.t('Try a name, constituency or portfolio, or show all records.')"
        [errorText]="i18n.t('The Minister directory could not be loaded.') + ' ' + i18n.t('Please try again shortly.')" (retry)="load()">
        @if (anyFilter()) {
          <button emptyActions hlmBtn variant="outline" size="sm" type="button" (click)="list.clear()">{{ i18n.t('Clear filters') }}</button>
        }
        <ui-result-count id="minister-list-head" class="dp-count" [start]="view().start" [end]="view().end" [total]="view().total" [noun]="i18n.t('ministers')" />
        <ul class="dp-grid" data-grid="people">
          @for (minister of view().items; track minister.id) {
            <li>
              <ui-list-card [title]="minister.name" [link]="['/government/ministers', minister.slug]" [level]="3" chevron portrait statsGrid
                [subtitle]="minister.position === 'Chief Minister' ? '' : i18n.t(minister.position)" [description]="minister.ministry"
                [photo]="minister.photoUrl" [photoAlt]="minister.name" [initials]="initials(minister.name)">
                <ng-container badges>
                  @if (minister.position === 'Chief Minister') { <span hlmBadge variant="brand">{{ i18n.t('Chief Minister') }}</span> }
                  @if (minister.party) { <span hlmBadge variant="secondary">{{ minister.party }}</span> }
                  @if (!minister.departments.length) { <span hlmBadge variant="pending">{{ i18n.t('Mapping pending') }}</span> }
                </ng-container>
                <ng-container meta>
                  <span><svg lucideMapPin aria-hidden="true"></svg>{{ minister.constituency || i18n.t('Constituency not recorded') }}</span>
                  @if (minister.nameLocal) { <span lang="ta">{{ minister.nameLocal }}</span> }
                </ng-container>
                <ng-container stats>
                  <span><strong>{{ minister.departments.length }}</strong> {{ i18n.t('departments') }}</span>
                  <span><strong>{{ minister.publicIssues.total }}</strong> {{ i18n.t('Reports') }}</span>
                  <span><strong>{{ minister.publicIssues.open }}</strong> {{ i18n.t('Open') }}</span>
                  <span><strong>{{ minister.publicIssues.resolved }}</strong> {{ i18n.t('Confirmed fixed') }}</span>
                </ng-container>
              </ui-list-card>
            </li>
          }
        </ul>

        @if (view().total > list.pageSizes[0]) {
          <ui-pager class="dp-pager" [page]="view().page" [lastPage]="view().pageCount" [hasMore]="view().page < view().pageCount"
            [pageSize]="list.pageSize()" [pageSizes]="list.pageSizes" [sizeLabel]="i18n.t('Ministers per page')"
            (first)="go(1)" (prev)="go(view().page - 1)" (next)="go(view().page + 1)" (last)="go(view().pageCount)"
            (pageSizeChange)="list.setPageSize($event)" />
        }
      </ui-async>
    </ui-directory-page>
  `,
  changeDetection: ChangeDetectionStrategy.Eager,
  styles: [`
    :host { display: block; }
  `],
})
export class MinisterDirectoryComponent implements OnInit {
  private readonly api = inject(PublicDashboardService);
  readonly i18n = injectDirectoryI18n();
  readonly rows = signal<PublicMinisterRow[]>([]);
  /** Search + filter + page in the URL (?q=…&filter=reports|unmapped&page=2). */
  readonly list = urlListState({ q: '', filter: '' }, { pageSize: 24, pageSizes: [24, 48, 96] });
  readonly loading = signal(true);
  readonly error = signal(false);
  readonly state = computed<AsyncState>(() =>
    this.loading() ? 'loading' : this.error() ? 'error' : this.filtered().length ? 'ready' : 'empty');

  readonly portfolioLinks = computed(() => this.rows().reduce((sum, row) => sum + row.departments.length, 0));
  readonly withReports = computed(() => this.rows().filter((row) => row.publicIssues.total > 0).length);
  readonly unmapped = computed(() => this.rows().filter((row) => row.departments.length === 0).length);
  readonly filterOptions = computed<FilterChipOption[]>(() => [
    { value: 'all', label: this.i18n.t('All'), count: this.rows().length },
    { value: 'reports', label: this.i18n.t('With reports'), count: this.withReports() },
    { value: 'unmapped', label: this.i18n.t('Mapping pending'), count: this.unmapped() },
  ]);
  readonly filterLabel = computed(() => this.filterOptions().find((o) => o.value === this.list.get('filter'))?.label ?? '');
  readonly anyFilter = computed(() => !!(this.list.get('q') || this.list.get('filter')));
  readonly filtered = computed(() => {
    const q = this.list.get('q');
    const filter = this.list.get('filter') as MinisterFilter;
    return this.rows().filter((row) => {
      if (filter === 'reports' && row.publicIssues.total === 0) return false;
      if (filter === 'unmapped' && row.departments.length !== 0) return false;
      return matchesQuery(q, row.name, row.nameLocal, row.position, row.party, row.constituency, row.ministry,
        ...row.departments.flatMap((department) => [department.name, department.shortName, department.category]));
    });
  });
  readonly view = computed(() => pageSlice(this.filtered(), this.list.page(), this.list.pageSize()));

  setFilter(v: string): void {
    const cur = this.list.get('filter');
    this.list.setFilters({ filter: v === 'all' || v === cur ? '' : v });
  }

  go(page: number): void {
    this.list.go(page);
    if (typeof document !== 'undefined') document.getElementById('minister-list-head')?.scrollIntoView?.({ block: 'start' });
  }

  ngOnInit(): void {
    this.load();
  }

  load(): void {
    this.loading.set(true);
    this.error.set(false);
    this.api.ministers().subscribe({
      next: (rows) => { this.rows.set(rows); this.loading.set(false); },
      error: () => { this.error.set(true); this.loading.set(false); }
    });
  }

  initials(name: string): string {
    return name.split(/[\s.]+/).filter(Boolean).slice(0, 2).map((part) => part[0]).join('').toUpperCase();
  }
}
