import { Component, DestroyRef, ElementRef, computed, effect, inject, signal, viewChild, ChangeDetectionStrategy } from '@angular/core';
import { DecimalPipe } from '@angular/common';
import { LucideSearch } from '@lucide/angular';
import { HlmBadge, type BadgeVariants } from '@spartan-ng/helm/badge';
import { HlmButton } from '@spartan-ng/helm/button';
import { BudgetTransparencyService } from '../../core/budget/budget-transparency.service';
import { BudgetDemand, BudgetRevisionMetric, BudgetSource, BudgetTransparency } from '../../core/budget/budget-transparency.models';
import { BudgetStateStore } from '../../core/budget/budget-state.store';
import { AsyncComponent, type AsyncState } from '../../ui/async.component';
import { DataTableCellDirective, DataTableComponent, type DataTableColumn } from '../../ui/data-table.component';
import { FilterChipsComponent, type FilterChipOption } from '../../ui/filter-chips.component';
import { FilterTagComponent } from '../../ui/filter-tag.component';
import { InputDirective } from '../../ui/input.directive';
import { ListCardComponent } from '../../ui/list-card.component';
import { matchesQuery, pageSlice, urlListState } from '../../ui/list-query';
import { NoticeComponent } from '../../ui/notice.component';
import { PanelComponent } from '../../ui/panel.component';
import { SourceNoteComponent } from '../../ui/dashboard/source-note.component';
import { injectDashboardI18n } from '../../ui/dashboard/dashboard.i18n';
import { PagerComponent } from '../../ui/pager.component';
import { StatTileComponent } from '../../ui/stat-tile.component';
import { formatCrore, signedCrore } from './budget-format';

/** Demand-card scope filter values (`?scope=`); '' = all. */
export type DemandScope = '' | 'standalone' | 'combined' | 'unallocated';

/** English label key for a demand's allocation scope (translate with i18n.t). */
export function demandScopeLabel(scope: string): string {
  return scope === 'combined' ? 'combined parent total' : scope === 'unallocated' ? 'allocation not stated' : 'standalone RBE';
}

/** The scope bucket a demand falls in (anything unknown counts as standalone, as before). */
export function demandScope(d: Pick<BudgetDemand, 'allocationScope'>): Exclude<DemandScope, ''> {
  return d.allocationScope === 'combined' ? 'combined' : d.allocationScope === 'unallocated' ? 'unallocated' : 'standalone';
}

/** Search (every word, over number/title/department/content) + scope, over the WHOLE list. */
export function filterBudgetDemands(list: readonly BudgetDemand[], query: string, scope: DemandScope | string): BudgetDemand[] {
  return list.filter((d) =>
    (!scope || demandScope(d) === scope) &&
    matchesQuery(query, String(d.demandNo), d.demandTitle, d.departmentName, d.keyContent),
  );
}

const DEMAND_PAGE_SIZES = [20, 40, 80] as const;
const SOURCE_PAGE_SIZES = [10, 25, 50] as const;

/**
 * /budget/revisions — RBE versus IBE: source-registry KPI tiles, the fiscal
 * position comparison (`ui-data-table`), the demand books as a paged list of
 * `ui-list-card`s with search + scope chips, and the source inventory table.
 * Demand search/scope/page live in the URL (`?q=&scope=&page=&size=`), the
 * sources table pages on its own keys (`?spage=&ssize=`).
 */
@Component({
  selector: 'app-budget-revisions',
  standalone: true,
  imports: [
    DecimalPipe, LucideSearch, HlmBadge, HlmButton, AsyncComponent, DataTableComponent, DataTableCellDirective,
    FilterChipsComponent, FilterTagComponent, InputDirective, ListCardComponent, NoticeComponent, PanelComponent,
    PagerComponent, SourceNoteComponent, StatTileComponent,
  ],
  template: `
    <div class="db-body">
      <p class="db-lead">
        <strong>{{ i18n.t(store.isRevisedEstimate() ? 'What changed after the interim budget?' : 'Published budget source comparison') }}</strong>
        {{ i18n.t('This comparison view keeps unavailable demand-book amounts blank and marks combined parent allocations so citizens do not double-count them.') }}
      </p>

      <ui-async [state]="state()" skeleton="cards" [skeletonRows]="3"
        [errorText]="i18n.t('Could not load the budget revision explorer.')" (retry)="reload()">
        @if (data(); as d) {
          <div class="db-body">
            <section class="db-kpis" [attr.aria-label]="i18n.t('Source registry')">
              <ui-stat-tile wrap [label]="i18n.t('Sources')" [value]="d.summary.sourceCount" [hint]="i18n.t('selected-year source registry')" />
              <ui-stat-tile wrap [label]="i18n.t('Demand books')" [value]="d.summary.demandCount"
                [hint]="i18n.tf('{n} with standalone amount', { n: d.summary.allocatedDemandCount })" />
              <ui-stat-tile wrap [unavailable]="!d.summary.allocatedDemandCount" [label]="i18n.tf('{stage} allocation', { stage: store.estimateStageShort() })"
                [value]="d.summary.allocatedDemandCount ? formatCr(d.summary.standaloneAllocation) : i18n.t('Not available')"
                [hint]="i18n.t('standalone rows only')" />
              <ui-stat-tile wrap [label]="i18n.t('Combined rows')" [value]="d.summary.combinedDemandCount" [hint]="i18n.t('shared parent totals')" />
            </section>

            @if (!hasComparisonData(d)) {
              <ui-notice tone="warn" [title]="i18n.tf('No revision-comparison registry is published for {year}.', { year: d.fiscalYear })">
                {{ i18n.t('The dashboard is not carrying 2026–27 RBE records into this year. Use the selected year’s official budget source for available BE figures.') }}
              </ui-notice>
            }

            @if (d.revisions.length) {
              <ui-panel [level]="2" [title]="i18n.t('RBE versus IBE fiscal position')"
                [description]="i18n.t('Every headline delta is traceable to the reviewed source figures.')">
                <ui-data-table [columns]="revisionColumns()" [rows]="d.revisions" [rowKey]="revisionKey" [paginate]="false"
                  [caption]="i18n.t('RBE versus IBE fiscal position')">
                  <ng-template uiCell="metric" let-m><span class="brv-wrap brv-wrap--name">{{ m.label }}</span></ng-template>
                  <ng-template uiCell="change" let-m>
                    <span class="brv-change num" [class.bt-positive]="m.change > 0" [class.bt-negative]="m.change < 0">
                      {{ signedCr(m.change) }}<small>{{ m.percentChange | number: '1.1-1' }}%</small>
                    </span>
                  </ng-template>
                  <ng-template uiCell="interpretation" let-m><span class="brv-wrap">{{ m.interpretation }}</span></ng-template>
                </ui-data-table>
                <ui-source-note foot compact [sources]="[{ label: i18n.t('Official speech'), href: sourceUrl(d) }]" />
              </ui-panel>
            }

            @if (d.demands.length) {
              <ui-panel [level]="2" [title]="d.summary.demandCount + ' ' + i18n.t('demand cards')"
                [description]="i18n.t('Use the search to find a demand, department or source-backed budget theme.')">

                <ui-filter-chips controlled [options]="scopeChips()" [value]="list.get('scope') || 'all'"
                  [ariaLabel]="i18n.t('Allocation scope')" (picked)="setScope($event)" />
                <div class="bt-toolbar">
                  <div class="bt-search">
                    <svg lucideSearch class="bt-search__icon" aria-hidden="true"></svg>
                    <input hlmInput type="search" class="bt-search__input" [value]="list.get('q')" (input)="onSearch($any($event.target).value)"
                      [placeholder]="i18n.t('Search demands…')" [attr.aria-label]="i18n.t('Search budget demands')" />
                  </div>
                </div>
                @if (hasFilters()) {
                  <div class="brv-applied">
                    @if (list.get('scope'); as s) { <ui-filter-tag (remove)="setScope('all')">{{ i18n.t(scopeChipLabel(s)) }}</ui-filter-tag> }
                    @if (list.get('q'); as q) { <ui-filter-tag (remove)="list.setFilters({ q: '' })">"{{ q }}"</ui-filter-tag> }
                    <button hlmBtn variant="link" size="xs" type="button" (click)="clearAll()">{{ i18n.t('Clear all') }}</button>
                  </div>
                }

                <div #demandTop class="brv-top"></div>
                @if (demandView().total) {
                  <p class="bt-range">
                    <strong>{{ demandView().start }}–{{ demandView().end }}</strong> {{ i18n.t('of') }} <strong>{{ demandView().total }}</strong> {{ i18n.t('demands') }}
                  </p>
                  <ul class="brv-demands">
                    @for (demand of demandView().items; track demand.demandNo) {
                      <li>
                        <ui-list-card [title]="demand.demandTitle" [description]="demand.keyContent" [level]="4">
                          <ng-container badges>
                            <span hlmBadge variant="secondary" class="num">{{ i18n.t('Demand') }} {{ demand.demandNo }}</span>
                            <span hlmBadge [variant]="scopeBadge(demand)">{{ i18n.t(scopeLabel(demand)) }}</span>
                          </ng-container>
                          <ng-container meta>
                            <span>{{ demand.departmentName }}</span>
                            <span>{{ i18n.t('module:') }} {{ demand.nammatnModuleCoverage }}</span>
                            <span>{{ i18n.t('data:') }} {{ demand.dataCompletenessStatus.replaceAll('_', ' ') }}</span>
                          </ng-container>
                          <div aside class="brv-aside">
                            <strong class="brv-amount num">{{ demand.allocation != null ? formatCr(demand.allocation) : '—' }}</strong>
                            @if (demand.scopeNote) { <small class="brv-scope-note">{{ demand.scopeNote }}</small> }
                            <a class="bt-link" [href]="demand.sourceUrl" target="_blank" rel="noopener">{{ i18n.t('Source') }} ↗</a>
                          </div>
                        </ui-list-card>
                      </li>
                    }
                  </ul>
                  @if (demandView().pageCount > 1 || list.pageSize() !== demandPageSizes[0]) {
                    <ui-pager class="bt-pager" [page]="demandView().page" [hasMore]="demandView().page < demandView().pageCount"
                      [lastPage]="demandView().pageCount" [pageSize]="list.pageSize()" [pageSizes]="demandPageSizes"
                      [sizeLabel]="i18n.t('Demands per page')"
                      (first)="goDemands(1)" (prev)="goDemands(demandView().page - 1)" (next)="goDemands(demandView().page + 1)"
                      (last)="goDemands(demandView().pageCount)" (pageSizeChange)="list.setPageSize($event)" />
                  }
                } @else {
                  <ui-async state="empty" [emptyText]="i18n.t('No demand matches this search.')">
                    <button emptyActions hlmBtn variant="outline" size="sm" type="button" (click)="clearAll()">{{ i18n.t('Clear filters') }}</button>
                  </ui-async>
                }
              </ui-panel>
            }

            @if (d.sources.length) {
              <ui-panel [level]="2" [title]="i18n.t('Source inventory')"
                [description]="i18n.tf('{rbe} official RBE publications and {ibe} IBE comparison baseline are catalogued; parse status and retrieval date remain visible for review.', { rbe: d.summary.officialRbeSourceCount, ibe: d.summary.comparisonBaselineCount })">
                <ui-data-table [columns]="sourceColumns()" [rows]="d.sources" [rowKey]="sourceKey"
                  [caption]="i18n.t('Source inventory')" [pageSizes]="sourcePageSizes"
                  [page]="sources.page()" (pageChange)="sources.go($event)"
                  [pageSize]="sources.pageSize()" (pageSizeChange)="sources.setPageSize($event)">
                  <ng-template uiCell="publication" let-s>
                    <a class="bt-link" [href]="s.sourceUrl" target="_blank" rel="noopener">{{ s.version }} · {{ s.publicationNo }} ↗</a>
                  </ng-template>
                  <ng-template uiCell="title" let-s><span class="brv-wrap">{{ s.title }}</span></ng-template>
                  <ng-template uiCell="status" let-s><span hlmBadge variant="outline">{{ s.parseStatus }}</span></ng-template>
                  <ng-template uiCell="checksum" let-s><span class="brv-checksum">{{ s.checksum || i18n.t('Not supplied') }}</span></ng-template>
                </ui-data-table>

                <ui-source-note foot compact>
                  <p class="bt-note"><strong>{{ i18n.t('Source registry:') }}</strong>
                  {{ i18n.tf('{rbe} official Revised Budget sources are separate from the {ibe} Interim Budget comparison baseline. Line-item IBE extraction remains visibly marked as pending instead of being inferred.', { rbe: d.summary.officialRbeSourceCount, ibe: d.summary.comparisonBaselineCount }) }}</p>
                </ui-source-note>
              </ui-panel>
            }
          </div>
        }
      </ui-async>
    </div>
  `,
  changeDetection: ChangeDetectionStrategy.Eager,
  styleUrls: ['./budget-common.css'],
  styles: [`
    .brv-applied { display: flex; flex-wrap: wrap; align-items: center; gap: var(--ds-space-2xs) var(--ds-space-xs); }
    .brv-top { scroll-margin-top: var(--ds-space-lg); }
    .brv-demands { display: flex; flex-direction: column; gap: var(--ds-space-xs); margin: 0; padding: 0; list-style: none; }
    .brv-aside { display: contents; }
    .brv-amount { font-size: var(--ds-text-section-title); font-weight: 700; color: var(--text-primary); }
    .brv-scope-note { font-size: var(--ds-text-micro); line-height: 1.35; color: var(--text-muted); }
    /* Long text cells wrap inside the (nowrap) helm table cells. */
    .brv-wrap { display: block; min-width: 14rem; max-width: 34rem; white-space: normal; }
    .brv-wrap--name { min-width: 10rem; font-weight: 600; }
    .brv-change { display: inline-flex; flex-direction: column; align-items: flex-end; }
    .brv-change small { font-size: var(--ds-text-micro); color: var(--text-muted); }
    .brv-checksum { display: inline-block; max-width: 12rem; overflow: hidden; text-overflow: ellipsis; vertical-align: bottom; font-size: var(--ds-text-meta); color: var(--text-secondary); }
  `],
})
export class BudgetRevisionsComponent {
  readonly i18n = injectDashboardI18n();
  readonly store = inject(BudgetStateStore);
  private readonly service = inject(BudgetTransparencyService);
  readonly loading = signal(true);
  readonly error = signal(false);
  readonly data = signal<BudgetTransparency | null>(null);

  /** Demand list: ?q=&scope=&page=&size= (defaults omitted). */
  readonly list = urlListState({ q: '', scope: '' }, { pageSize: DEMAND_PAGE_SIZES[0], pageSizes: DEMAND_PAGE_SIZES });
  /** Source inventory table: its own page keys, ?spage=&ssize=. */
  readonly sources = urlListState({}, { pageSize: SOURCE_PAGE_SIZES[0], pageSizes: SOURCE_PAGE_SIZES, pageKey: 'spage', sizeKey: 'ssize' });
  readonly demandPageSizes = DEMAND_PAGE_SIZES;
  readonly sourcePageSizes = SOURCE_PAGE_SIZES;

  private readonly demandTop = viewChild<ElementRef<HTMLElement>>('demandTop');
  private searchTimer: ReturnType<typeof setTimeout> | null = null;
  /** Bumped by Retry to re-run the load effect. */
  private readonly reloadTick = signal(0);

  readonly state = computed<AsyncState>(() => this.loading() ? 'loading' : this.error() ? 'error' : this.data() ? 'ready' : 'empty');

  /** Search applied (not scope) — the base for the scope-chip counts. */
  private readonly searched = computed(() => filterBudgetDemands(this.data()?.demands ?? [], this.list.get('q'), ''));
  readonly filteredDemands = computed(() => {
    const scope = this.list.get('scope');
    return scope ? this.searched().filter((d) => demandScope(d) === scope) : this.searched();
  });
  readonly demandView = computed(() => pageSlice(this.filteredDemands(), this.list.page(), this.list.pageSize()));
  readonly hasFilters = computed(() => !!(this.list.get('q') || this.list.get('scope')));

  readonly scopeChips = computed<FilterChipOption[]>(() => {
    const counts = { standalone: 0, combined: 0, unallocated: 0 };
    for (const d of this.searched()) counts[demandScope(d)]++;
    return [
      { value: 'all', label: this.i18n.t('All demands'), count: this.searched().length },
      { value: 'standalone', label: this.i18n.t('Standalone'), count: counts.standalone },
      { value: 'combined', label: this.i18n.t('Combined parent total'), count: counts.combined },
      { value: 'unallocated', label: this.i18n.t('Allocation not stated'), count: counts.unallocated },
    ];
  });

  readonly revisionKey = (m: BudgetRevisionMetric) => m.metricKey;
  readonly sourceKey = (s: BudgetSource) => s.id;

  readonly revisionColumns = computed<DataTableColumn<BudgetRevisionMetric>[]>(() => [
    { key: 'metric', header: this.i18n.t('Metric'), value: (m) => m.label },
    { key: 'ibe', header: 'IBE', align: 'end', value: (m) => this.formatCr(m.ibeValue) },
    { key: 'rbe', header: 'RBE', align: 'end', value: (m) => this.formatCr(m.rbeValue) },
    { key: 'change', header: this.i18n.t('Change'), align: 'end', value: (m) => m.change },
    { key: 'interpretation', header: this.i18n.t('Interpretation'), value: (m) => m.interpretation },
  ]);

  readonly sourceColumns = computed<DataTableColumn<BudgetSource>[]>(() => [
    { key: 'publication', header: this.i18n.t('Publication'), sortable: true, value: (s) => `${s.version} ${s.publicationNo}` },
    { key: 'title', header: this.i18n.t('Title'), sortable: true, value: (s) => s.title },
    { key: 'status', header: this.i18n.t('Status'), sortable: true, value: (s) => s.parseStatus },
    { key: 'retrieved', header: this.i18n.t('Retrieved'), sortable: true, value: (s) => s.retrievedAt },
    { key: 'checksum', header: this.i18n.t('Checksum'), value: (s) => s.checksum ?? '' },
  ]);

  constructor() {
    inject(DestroyRef).onDestroy(() => { if (this.searchTimer) clearTimeout(this.searchTimer); });
    effect((onCleanup) => {
      const year = this.store.selectedYear();
      this.reloadTick();
      if (!year) return;
      this.loading.set(true);
      this.error.set(false);
      const request = this.service.transparency(year).subscribe({
        next: (v) => { this.data.set(v); this.loading.set(false); },
        error: () => { this.data.set(null); this.error.set(true); this.loading.set(false); },
      });
      onCleanup(() => request.unsubscribe());
    });
  }

  reload(): void { this.reloadTick.update((n) => n + 1); }

  /** Debounced search → URL (the first keystroke pushes a history entry, later ones replace it). */
  onSearch(value: string): void {
    if (this.searchTimer) clearTimeout(this.searchTimer);
    this.searchTimer = setTimeout(() => this.list.setFilters({ q: value.trim() }, { replace: !!this.list.get('q') }), 250);
  }

  /** Chip click: 'all' clears; clicking the active scope falls back to All. */
  setScope(scope: string): void {
    const s = scope === 'all' ? '' : scope;
    this.list.setFilters({ scope: this.list.get('scope') === s ? '' : s });
  }

  clearAll(): void {
    if (this.searchTimer) clearTimeout(this.searchTimer);
    this.list.clear();
  }

  goDemands(page: number): void {
    this.list.go(page);
    this.demandTop()?.nativeElement.scrollIntoView?.({ block: 'start' });
  }

  hasComparisonData(d: BudgetTransparency): boolean { return d.sources.length > 0 || d.demands.length > 0 || d.revisions.length > 0; }
  formatCr(v: number | null | undefined): string { return formatCrore(v); }
  signedCr(v: number): string { return signedCrore(v); }
  scopeLabel(d: BudgetDemand): string { return demandScopeLabel(d.allocationScope); }
  scopeChipLabel(scope: string): string {
    return scope === 'combined' ? 'Combined parent total' : scope === 'unallocated' ? 'Allocation not stated' : 'Standalone';
  }
  scopeBadge(d: BudgetDemand): BadgeVariants['variant'] {
    const s = demandScope(d);
    return s === 'combined' ? 'pending' : s === 'unallocated' ? 'secondary' : 'verified';
  }
  sourceUrl(d: BudgetTransparency): string { return d.sources.find((s) => s.publicationNo === 'RBE-SPEECH')?.sourceUrl ?? 'https://financedept.tn.gov.in/en/budget-publications/'; }
}
