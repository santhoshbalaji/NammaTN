import { Component, OnInit, computed, inject, signal, ChangeDetectionStrategy } from '@angular/core';
import { LucideMapPin, LucideShieldCheck, LucideUser, provideLucideIcons } from '@lucide/angular';
import { HlmBadge } from '@spartan-ng/helm/badge';
import { HlmButton } from '@spartan-ng/helm/button';
import { PublicAssemblyRow } from '../../core/public-dashboards/public-dashboard.models';
import { PublicDashboardService } from '../../core/public-dashboards/public-dashboard.service';
import { AsyncComponent, AsyncState } from '../../ui/async.component';
import { DirectoryPageComponent, DirectoryToolbarComponent, ResultCountComponent } from '../../ui/directory-page.component';
import { injectDirectoryI18n } from '../../ui/directory/directory.i18n';
import { DisplayCasePipe } from '../../ui/display-text';
import { FilterChipOption, FilterChipsComponent } from '../../ui/filter-chips.component';
import { FilterTagComponent } from '../../ui/filter-tag.component';
import { ListCardComponent } from '../../ui/list-card.component';
import { matchesQuery, pageSlice, urlListState } from '../../ui/list-query';
import { NoticeComponent } from '../../ui/notice.component';
import { PageHeaderComponent } from '../../ui/page-header.component';
import { PagerComponent } from '../../ui/pager.component';
import { SelectDirective } from '../../ui/select.directive';
import { StatTileComponent } from '../../ui/stat-tile.component';

/** Sort choices (?sort=; '' = by name). */
const SORTS = [
  { key: '', label: 'Name (A–Z)' },
  { key: 'ac', label: 'AC number' },
  { key: 'reports', label: 'Most reports' },
] as const;

/**
 * All 234 Assembly constituencies' public records, on the directory pattern
 * (ui-directory-page): header, independence notice, KPI strip, chips,
 * search + district + sort toolbar, count, a paged grid of person cards (the
 * MLA's photo). Page, page size, search, filter, district and sort live in
 * the URL (?q=…&filter=reports&district=Chennai&sort=ac&page=3); search and
 * filters run over all 234 rows first.
 */
@Component({
  selector: 'app-assembly-directory',
  imports: [
    LucideMapPin, LucideUser, HlmBadge, HlmButton, SelectDirective, DisplayCasePipe, AsyncComponent, FilterChipsComponent, FilterTagComponent,
    DirectoryPageComponent, DirectoryToolbarComponent, ResultCountComponent, ListCardComponent, NoticeComponent,
    PageHeaderComponent, PagerComponent, StatTileComponent,
  ],
  providers: [provideLucideIcons(LucideShieldCheck, LucideMapPin)],
  template: `
    <ui-directory-page>
      <ui-page-header class="dp-head"
        [title]="i18n.t('Assembly constituencies')"
        [subtitle]="i18n.lang() === 'ta' ? '' : 'சட்டமன்றத் தொகுதிகள்'"
        [description]="i18n.t('Explore reports published on NammaTN by Assembly constituency. This is a citizen-built record, not a government performance ranking.')" />

      <ui-notice class="dp-notice" [icon]="'shield-check'"><strong>{{ i18n.t('Independent public view.') }}</strong> {{ i18n.t('NammaTN is an independent civic platform, not a government grievance portal. Reports are classified for public tracking and are not sent to or acknowledged by any department, Minister, MLA or their offices.') }}</ui-notice>

      <div class="dp-kpis" role="list" [attr.aria-label]="i18n.t('Directory summary')">
        <ui-stat-tile role="listitem" [loading]="loading()" [value]="rows().length" [label]="i18n.t('constituencies')" />
        <ui-stat-tile role="listitem" [loading]="loading()" [value]="withReports()" [label]="i18n.t('with public reports')" />
        <ui-stat-tile role="listitem" [loading]="loading()" [value]="totalReports()" [label]="i18n.t('reports recorded')" />
      </div>

      <ui-filter-chips class="dp-chips" controlled [options]="filterOptions()" [value]="list.get('filter') || 'all'"
        (picked)="list.setFilters({ filter: $event === 'all' ? '' : $event })" [ariaLabel]="i18n.t('Filter constituencies')" />

      @if (anyFilter()) {
        <div class="dp-applied">
          @if (list.get('q'); as q) { <ui-filter-tag (remove)="list.setFilters({ q: '' })">"{{ q }}"</ui-filter-tag> }
          @if (list.get('district'); as d) { <ui-filter-tag [icon]="'map-pin'" (remove)="list.setFilters({ district: '' })">{{ d }}</ui-filter-tag> }
          @if (list.get('filter')) { <ui-filter-tag (remove)="list.setFilters({ filter: '' })">{{ i18n.t('With reports') }}</ui-filter-tag> }
          <button hlmBtn variant="link" size="xs" type="button" (click)="list.clear()">{{ i18n.t('Clear all') }}</button>
        </div>
      }

      <ui-directory-toolbar class="dp-toolbar" [query]="list.get('q')" (queryChange)="list.setFilters({ q: $event }, { replace: true })"
        [placeholder]="i18n.t('Search constituency, district or MLA…')" [searchLabel]="i18n.t('Search constituencies')">
        <select hlmSelect [attr.aria-label]="i18n.t('Filter by district')" (change)="list.setFilters({ district: $any($event.target).value })">
          <option value="" [selected]="!list.get('district')">{{ i18n.t('All districts') }}</option>
          @for (d of districts(); track d) { <option [value]="d" [selected]="d === list.get('district')">{{ d }}</option> }
        </select>
        <select hlmSelect [attr.aria-label]="i18n.t('Sort constituencies')" (change)="list.setFilters({ sort: $any($event.target).value })">
          @for (o of sorts; track o.key) { <option [value]="o.key" [selected]="o.key === list.get('sort')">{{ i18n.t(o.label) }}</option> }
        </select>
      </ui-directory-toolbar>

      <ui-async [state]="state()" skeleton="cards" [skeletonRows]="4"
        [emptyText]="i18n.t('No constituencies match these filters.') + ' ' + i18n.t('Try a constituency, district or MLA name, or show all records.')"
        [errorText]="i18n.t('The Assembly directory could not be loaded.') + ' ' + i18n.t('Please try again shortly.')" (retry)="load()">
        @if (anyFilter()) {
          <button emptyActions hlmBtn variant="outline" size="sm" type="button" (click)="list.clear()">{{ i18n.t('Clear filters') }}</button>
        }
        <ui-result-count id="assembly-list-head" class="dp-count" [start]="view().start" [end]="view().end" [total]="view().total" [noun]="i18n.t('constituencies')" />
        <ul class="dp-grid" data-grid="people">
          @for (row of view().items; track row.id) {
            <li>
              <ui-list-card [title]="row.name" [link]="['/assemblies', row.slug]" [level]="2" chevron portrait statsGrid
                [photo]="row.mlaPhotoUrl" [photoAlt]="(row.mlaName | displayCase) || ''" [initials]="'AC ' + row.acNumber">
                <ng-container badges>
                  <span hlmBadge variant="outline">AC {{ row.acNumber }}</span>
                  @if (row.reservation && row.reservation !== 'GEN') { <span hlmBadge variant="civic">{{ row.reservation }}</span> }
                  @if (row.mlaParty) { <span hlmBadge variant="secondary">{{ row.mlaParty }}</span> }
                </ng-container>
                <ng-container meta>
                  <span><svg lucideUser aria-hidden="true"></svg><span class="sr-only">{{ i18n.t('Current MLA on record') }}:</span>{{ (row.mlaName | displayCase) || i18n.t('MLA data awaiting sync') }}</span>
                  <span><svg lucideMapPin aria-hidden="true"></svg>{{ row.district || i18n.t('District not recorded') }}</span>
                  @if (row.nameLocal) { <span lang="ta">{{ row.nameLocal }}</span> }
                </ng-container>
                <ng-container stats>
                  <span><strong>{{ row.publicIssues.total }}</strong> {{ i18n.t('Reports') }}</span>
                  <span><strong>{{ row.publicIssues.open }}</strong> {{ i18n.t('Open') }}</span>
                  <span><strong>{{ row.publicIssues.resolved }}</strong> {{ i18n.t('Confirmed fixed') }}</span>
                </ng-container>
              </ui-list-card>
            </li>
          }
        </ul>

        @if (view().total > list.pageSizes[0]) {
          <ui-pager class="dp-pager" [page]="view().page" [lastPage]="view().pageCount" [hasMore]="view().page < view().pageCount"
            [pageSize]="list.pageSize()" [pageSizes]="list.pageSizes" [sizeLabel]="i18n.t('Constituencies per page')"
            (first)="go(1)" (prev)="go(view().page - 1)" (next)="go(view().page + 1)" (last)="go(view().pageCount)"
            (pageSizeChange)="list.setPageSize($event)" />
        }
      </ui-async>
    </ui-directory-page>
  `,
  changeDetection: ChangeDetectionStrategy.Eager,
  styles: [`:host { display: block; }`],
})
export class AssemblyDirectoryComponent implements OnInit {
  private readonly api = inject(PublicDashboardService);
  readonly i18n = injectDirectoryI18n();
  readonly rows = signal<PublicAssemblyRow[]>([]);
  readonly list = urlListState({ q: '', filter: '', district: '', sort: '' }, { pageSize: 24, pageSizes: [24, 48, 96] });
  readonly sorts = SORTS;
  readonly loading = signal(true);
  readonly error = signal(false);

  readonly districts = computed(() => [...new Set(this.rows().map((r) => r.district ?? '').filter(Boolean))].sort((a, b) => a.localeCompare(b)));

  readonly filtered = computed(() => {
    const { q, filter, district, sort } = this.list.filters();
    const rows = this.rows().filter((r) =>
      (filter !== 'reports' || r.publicIssues.total > 0) &&
      (!district || r.district === district) &&
      matchesQuery(q, r.name, r.nameLocal, r.district, r.mlaName, r.mlaParty, String(r.acNumber)));
    if (sort === 'ac') return [...rows].sort((a, b) => a.acNumber - b.acNumber);
    if (sort === 'reports') return [...rows].sort((a, b) => b.publicIssues.total - a.publicIssues.total || a.name.localeCompare(b.name));
    return rows;
  });
  /** The current page of the (whole-dataset) filtered list. */
  readonly view = computed(() => pageSlice(this.filtered(), this.list.page(), this.list.pageSize()));
  readonly withReports = computed(() => this.rows().filter((r) => r.publicIssues.total > 0).length);
  readonly totalReports = computed(() => this.rows().reduce((sum, r) => sum + r.publicIssues.total, 0));
  readonly filterOptions = computed<FilterChipOption[]>(() => [
    { value: 'all', label: this.i18n.t('All'), count: this.rows().length },
    { value: 'reports', label: this.i18n.t('With reports'), count: this.withReports() },
  ]);
  readonly anyFilter = computed(() => {
    const f = this.list.filters();
    return !!(f.q || f.filter || f.district);
  });
  readonly state = computed<AsyncState>(() =>
    this.loading() ? 'loading' : this.error() ? 'error' : this.filtered().length ? 'ready' : 'empty');

  /** Pager → URL (?page=n), then bring the list head back into view. */
  go(page: number): void {
    this.list.go(page);
    if (typeof document !== 'undefined') document.getElementById('assembly-list-head')?.scrollIntoView?.({ block: 'start' });
  }

  ngOnInit(): void {
    this.load();
  }

  load(): void {
    this.loading.set(true);
    this.error.set(false);
    this.api.assemblies().subscribe({
      next: (rows) => { this.rows.set(rows); this.loading.set(false); },
      error: () => { this.error.set(true); this.loading.set(false); }
    });
  }
}
