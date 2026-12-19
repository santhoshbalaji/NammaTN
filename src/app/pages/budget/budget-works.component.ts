import { ChangeDetectionStrategy, Component, DestroyRef, ElementRef, computed, effect, inject, signal, viewChild } from '@angular/core';
import { LucideExternalLink, LucideSearch } from '@lucide/angular';
import { HlmBadge } from '@spartan-ng/helm/badge';
import { HlmButton } from '@spartan-ng/helm/button';
import { HlmCollapsibleImports } from '@spartan-ng/helm/collapsible';
import type { BudgetWorkLine, WorksBooksPage } from '../../core/api/generated/models';
import { BudgetStateStore } from '../../core/budget/budget-state.store';
import { BudgetTransparencyService } from '../../core/budget/budget-transparency.service';
import { AsyncComponent, type AsyncState } from '../../ui/async.component';
import { SourceNoteComponent, type SourceLink } from '../../ui/dashboard/source-note.component';
import { injectDashboardI18n } from '../../ui/dashboard/dashboard.i18n';
import { FilterChipsComponent, type FilterChipOption } from '../../ui/filter-chips.component';
import { FilterTagComponent } from '../../ui/filter-tag.component';
import { InputDirective } from '../../ui/input.directive';
import { ListCardComponent } from '../../ui/list-card.component';
import { urlListState } from '../../ui/list-query';
import { NoticeComponent } from '../../ui/notice.component';
import { PagerComponent } from '../../ui/pager.component';
import { PanelComponent } from '../../ui/panel.component';
import { SelectDirective } from '../../ui/select.directive';
import { StatTileComponent } from '../../ui/stat-tile.component';
import {
  WORKS_SORTS, WORKS_SORT_LABELS, booksTotal, differenceParts, districtBasisLabel, districtName, isTokenProvision, worksAmount,
  type WorksSort,
} from './budget-works';

const PAGE_SIZES = [25, 50, 100] as const;
const WORKS_YEAR = '2026-27';

/**
 * /budget/works — every line of the 2026-27 works books (Publication 58
 * Public Works buildings, 59 Highways, 67 Water Resources), server-paged:
 * book chips, search, district and sort (URL: `?pub=&q=&district=&sort=&page=&size=`).
 * Each work shows its four money columns, its executing division and district,
 * and a link to its page in the official PDF. Heads whose printed totals do
 * not add up are listed with the difference.
 */
@Component({
  selector: 'app-budget-works',
  standalone: true,
  imports: [
    LucideExternalLink, LucideSearch, HlmBadge, HlmButton, HlmCollapsibleImports, AsyncComponent, FilterChipsComponent, FilterTagComponent,
    InputDirective, ListCardComponent, NoticeComponent, PagerComponent, PanelComponent, SelectDirective, SourceNoteComponent, StatTileComponent,
  ],
  changeDetection: ChangeDetectionStrategy.OnPush,
  styleUrls: ['./budget-common.css'],
  styles: [`
    .bw-body { display: flex; flex-direction: column; gap: var(--ds-space-md); min-width: 0; }
    .bw-kpis { display: grid; grid-template-columns: repeat(auto-fit, minmax(11rem, 1fr)); gap: var(--ds-space-sm); }
    .bw-kpis > ui-stat-tile { min-width: 0; }
    @media (max-width: 30rem) { .bw-kpis { grid-template-columns: 1fr 1fr; } }
    .bw-filters { display: flex; flex-direction: column; gap: var(--ds-space-sm); }
    .bw-toolbar { display: flex; flex-wrap: wrap; align-items: center; gap: var(--ds-space-xs) var(--ds-space-sm); }
    .bw-toolbar .bt-search { flex: 1 1 16rem; }
    .bw-select { flex: 0 1 15rem; min-width: 11rem; }
    .bw-applied { display: flex; flex-wrap: wrap; align-items: center; gap: var(--ds-space-2xs) var(--ds-space-xs); }
    .bw-top { scroll-margin-top: var(--ds-space-lg); }
    .bw-cards { display: flex; flex-direction: column; gap: var(--ds-space-xs); margin: 0; padding: 0; list-style: none; }
    .bw-metrics { display: grid; grid-template-columns: repeat(4, minmax(0, 1fr)); gap: var(--ds-space-2xs); margin: var(--ds-space-xs) 0 0; }
    @media (max-width: 36rem) { .bw-metrics { grid-template-columns: 1fr 1fr; } }
    .bw-metrics > div { display: flex; flex-direction: column; padding: var(--ds-space-2xs) var(--ds-space-xs); border-radius: var(--ds-radius-sm); background: var(--surface-muted); min-width: 0; }
    .bw-metrics dt { font-size: var(--ds-text-micro); font-weight: 500; color: var(--text-muted); }
    .bw-metrics dd { margin: 0; font-size: var(--ds-text-meta); font-weight: 700; color: var(--text-primary); font-variant-numeric: tabular-nums; overflow-wrap: anywhere; }
    .bw-metrics .bw-rbe dd { color: var(--text-brand); }
    .bw-foot {
      display: flex; flex-wrap: wrap; align-items: center; justify-content: space-between; gap: var(--ds-space-2xs) var(--ds-space-sm);
      margin-top: var(--ds-space-xs); padding-top: var(--ds-space-xs); border-top: 1px solid var(--border-soft);
      font-size: var(--ds-text-micro); color: var(--text-muted);
    }
    .bw-link { display: inline-flex; align-items: center; gap: var(--ds-space-2xs); color: var(--text-brand); font-weight: 600; text-decoration: none; }
    .bw-link:hover { text-decoration: underline; }
    .bw-link svg { width: 0.8rem; height: 0.8rem; flex-shrink: 0; }
    .bw-diffs { margin: var(--ds-space-xs) 0 0; padding-left: 1.1rem; display: grid; gap: var(--ds-space-xs); font-size: var(--ds-text-meta); color: var(--text-secondary); }
    .bw-diffs ul { margin: var(--ds-space-2xs) 0 0; padding-left: 1rem; }
    .bw-explain { margin: 0; padding-left: 1.1rem; display: grid; gap: var(--ds-space-2xs); font-size: var(--ds-text-meta); line-height: 1.5; color: var(--text-secondary); }
  `],
  template: `
    <div class="db-body">
      <ui-panel [level]="2" [title]="i18n.t('Works in the budget')"
        [description]="i18n.t('Every work listed in the 2026-27 works books of Public Works (buildings), Highways and Water Resources: its estimate, what was spent to 31 March 2025, and what this year’s budget gives it.')">
        <div class="bw-body">
          @if (store.selectedYear() && store.selectedYear() !== worksYear) {
            <ui-notice tone="muted" [icon]="'info'">{{ i18n.tf('Works books are on file for {year} only; these are the {year} works.', { year: worksYear }) }}</ui-notice>
          }
          <ui-async [state]="state()" skeleton="cards" [skeletonRows]="3"
            [errorText]="i18n.t('Could not load budget works.')" (retry)="reload()">
            @if (data(); as d) {
              <div class="bw-kpis">
                <ui-stat-tile wrap [label]="i18n.t('Works listed')" [value]="totals().works.toLocaleString('en-IN')"
                  [hint]="i18n.t('Across the three works books')" />
                <ui-stat-tile wrap [label]="i18n.t('Revised budget 2026-27')" [value]="amount(totals().rbe2026)"
                  [hint]="i18n.t('For these works, in the revised budget')" />
                <ui-stat-tile wrap [label]="i18n.t('Account heads that add up')" [value]="totals().reconciled + ' / ' + totals().heads"
                  [hint]="i18n.t('Works under a head match its printed total')" />
              </div>

              <div class="bw-filters">
                <ui-filter-chips controlled [options]="bookChips()" [value]="list.get('pub') || 'all'"
                  [ariaLabel]="i18n.t('Works book')" (picked)="setPublication($event)" />
                <div class="bw-toolbar">
                  <div class="bt-search">
                    <svg lucideSearch class="bt-search__icon" aria-hidden="true"></svg>
                    <input hlmInput type="search" class="bt-search__input" [value]="list.get('q')" (input)="onSearch($any($event.target).value)"
                      [placeholder]="i18n.t('Search a work, road, tank, division or G.O.…')" [attr.aria-label]="i18n.t('Search budget works')" />
                  </div>
                  <select hlmSelect class="bw-select" [value]="list.get('district')" (change)="setFilter('district', $any($event.target).value)"
                    [attr.aria-label]="i18n.t('District')">
                    <option value="">{{ i18n.t('All districts') }}</option>
                    @for (c of d.districts; track c.slug) {
                      <option [value]="c.slug" [selected]="c.slug === list.get('district')">{{ district(c.slug) }} ({{ c.works }})</option>
                    }
                  </select>
                  <select hlmSelect class="bw-select" [value]="sort()" (change)="setFilter('sort', $any($event.target).value)"
                    [attr.aria-label]="i18n.t('Sort')">
                    @for (s of sorts; track s) { <option [value]="s" [selected]="s === sort()">{{ i18n.t(sortLabels[s]) }}</option> }
                  </select>
                </div>
                @if (hasFilters()) {
                  <div class="bw-applied">
                    @if (list.get('q'); as q) { <ui-filter-tag (remove)="setFilter('q', '')">"{{ q }}"</ui-filter-tag> }
                    @if (list.get('district'); as dd) { <ui-filter-tag (remove)="setFilter('district', '')">{{ district(dd) }}</ui-filter-tag> }
                    <button hlmBtn variant="link" size="xs" type="button" (click)="clearAll()">{{ i18n.t('Clear all') }}</button>
                  </div>
                }
              </div>

              <div #listTop class="bw-top"></div>
              @if (d.total) {
                <p class="bt-range"><strong>{{ d.offset + 1 }}–{{ d.offset + d.items.length }}</strong> {{ i18n.t('of') }} <strong>{{ d.total.toLocaleString('en-IN') }}</strong> {{ i18n.t('works') }}</p>
                <ul class="bw-cards">
                  @for (w of d.items; track w.id) {
                    <li>
                      <ui-list-card [title]="w.title" [level]="3">
                        <ng-container badges>
                          <span hlmBadge variant="secondary">{{ i18n.t('Pub.') }} {{ w.publication }}</span>
                          @if (w.code && w.code !== 'C') { <span hlmBadge variant="outline">{{ w.code }}</span> }
                          @if (token(w.rbe2026)) { <span hlmBadge variant="pending">{{ i18n.t('Token provision') }}</span> }
                        </ng-container>
                        <ng-container meta>
                          @if (w.division) { <span>{{ w.division }}</span> }
                          @if (w.districts.length) {
                            <span [title]="i18n.t(basisLabel(w.districtBasis))">{{ districts(w) }}</span>
                          }
                          @if (w.sanction) { <span>{{ w.sanction }}</span> }
                        </ng-container>
                        <dl class="bw-metrics">
                          <div><dt>{{ i18n.t('Estimate') }}</dt><dd>{{ amount(w.estimate) }}</dd></div>
                          <div><dt>{{ i18n.t('Spent to 31 Mar 2025') }}</dt><dd>{{ amount(w.spentTo2025) }}</dd></div>
                          <div><dt>{{ i18n.t('Revised estimate 2025-26') }}</dt><dd>{{ amount(w.re2025) }}</dd></div>
                          <div class="bw-rbe"><dt>{{ i18n.t('Revised budget 2026-27') }}</dt><dd>{{ amount(w.rbe2026) }}</dd></div>
                        </dl>
                        <div class="bw-foot">
                          <span>{{ w.head }}@if (w.headTitle) { · {{ w.headTitle }} }</span>
                          <a class="bw-link" [href]="w.pageUrl" target="_blank" rel="noopener">{{ i18n.tf('PDF page {n}', { n: w.page }) }}
                            <svg lucideExternalLink aria-hidden="true"></svg></a>
                        </div>
                      </ui-list-card>
                    </li>
                  }
                </ul>
                @if (pageCount() > 1 || list.pageSize() !== pageSizes[0]) {
                  <ui-pager class="bt-pager" [page]="list.page()" [hasMore]="list.page() < pageCount()" [lastPage]="pageCount()"
                    [pageSize]="list.pageSize()" [pageSizes]="pageSizes" [sizeLabel]="i18n.t('Works per page')"
                    (first)="go(1)" (prev)="go(list.page() - 1)" (next)="go(list.page() + 1)" (last)="go(pageCount())"
                    (pageSizeChange)="list.setPageSize($event)" />
                }
              } @else {
                <ui-async state="empty" [emptyText]="i18n.t('No works match this filter.')">
                  <button emptyActions hlmBtn variant="outline" size="sm" type="button" (click)="clearAll()">{{ i18n.t('Clear filters') }}</button>
                </ui-async>
              }

              <ul class="bw-explain">
                <li>{{ i18n.t('A token provision of ₹1,000 keeps a work open in the budget without funding it this year.') }}</li>
                <li>{{ i18n.t('District: named in the work’s own description where it says so; otherwise the district of the division carrying it out. Works with neither are not placed.') }}</li>
                <li>{{ i18n.t('PWD building works include their electrical component.') }}</li>
              </ul>

              @if (d.differences.length) {
                <hlm-collapsible>
                  <button hlmCollapsibleTrigger hlmBtn variant="ghost" size="sm" type="button" class="h-auto max-w-full whitespace-normal py-ds-2xs text-left">
                    {{ i18n.tf('{n} account heads whose printed totals differ from their own lines', { n: d.differences.length }) }}
                  </button>
                  <hlm-collapsible-content>
                    <ol class="bw-diffs">
                      @for (x of d.differences; track x.head + x.page) {
                        <li>
                          <a class="bw-link" [href]="x.pageUrl" target="_blank" rel="noopener">{{ i18n.t('Pub.') }} {{ x.publication }} · {{ x.head }} · {{ i18n.tf('PDF page {n}', { n: x.page }) }}
                            <svg lucideExternalLink aria-hidden="true"></svg></a>
                          <ul>
                            @for (p of diffParts(x); track p.column) {
                              <li>{{ i18n.t(p.column) }}: {{ i18n.tf(p.more ? 'the lines add up to {amount} more than the printed total' : 'the lines add up to {amount} less than the printed total', { amount: p.amount }) }}</li>
                            }
                          </ul>
                        </li>
                      }
                    </ol>
                  </hlm-collapsible-content>
                </hlm-collapsible>
              }
            }
          </ui-async>
          <ui-source-note foot compact [sources]="sources()"
            [coverage]="i18n.t('Read line by line from the Finance Department’s works books (₹ thousand as printed, shown in ₹). Every account head was checked against its printed total; the budget columns add up in all of them.')" />
        </div>
      </ui-panel>
    </div>
  `,
})
export class BudgetWorksComponent {
  readonly i18n = injectDashboardI18n();
  readonly store = inject(BudgetStateStore);
  private readonly service = inject(BudgetTransparencyService);

  readonly worksYear = WORKS_YEAR;
  readonly sorts = WORKS_SORTS;
  readonly sortLabels = WORKS_SORT_LABELS;
  readonly pageSizes = PAGE_SIZES;

  /** URL-backed state: ?pub=&q=&district=&sort=&page=&size= (defaults omitted). */
  readonly list = urlListState({ q: '', pub: '', district: '', sort: 'rbe' }, { pageSize: PAGE_SIZES[0], pageSizes: PAGE_SIZES });

  readonly data = signal<WorksBooksPage | null>(null);
  private readonly loading = signal(true);
  private readonly failed = signal(false);
  private readonly reloadTick = signal(0);
  private readonly listTop = viewChild<ElementRef<HTMLElement>>('listTop');
  private searchTimer: ReturnType<typeof setTimeout> | null = null;

  readonly state = computed<AsyncState>(() => this.data() ? 'ready' : this.loading() ? 'loading' : this.failed() ? 'error' : 'ready');
  readonly sort = computed<WorksSort>(() => (WORKS_SORTS as readonly string[]).includes(this.list.get('sort')) ? this.list.get('sort') as WorksSort : 'rbe');
  readonly totals = computed(() => booksTotal(this.data()?.books ?? []));
  readonly pageCount = computed(() => Math.max(1, Math.ceil((this.data()?.total ?? 0) / this.list.pageSize())));
  readonly hasFilters = computed(() => !!(this.list.get('q') || this.list.get('district')));
  readonly bookChips = computed<FilterChipOption[]>(() => {
    const books = this.data()?.books ?? [];
    return [
      { value: 'all', label: this.i18n.t('All works books'), count: this.totals().works },
      ...books.map((b) => ({ value: b.publication, label: this.i18n.t(bookLabel(b.departmentSlug)), count: b.works })),
    ];
  });
  readonly sources = computed<SourceLink[]>(() => (this.data()?.books ?? []).map((b) => ({
    label: `${this.i18n.t('Works book')} — ${this.i18n.t('Publication')} ${b.publication} (${this.i18n.t(bookLabel(b.departmentSlug))})`,
    href: b.sourceUrl,
  })));

  constructor() {
    inject(DestroyRef).onDestroy(() => { if (this.searchTimer) clearTimeout(this.searchTimer); });
    effect((onCleanup) => {
      this.reloadTick();
      const size = this.list.pageSize();
      const req = {
        publication: this.list.get('pub'), district: this.list.get('district'), q: this.list.get('q'), sort: this.sort(),
        offset: (this.list.page() - 1) * size, limit: size,
      };
      this.loading.set(true);
      this.failed.set(false);
      const sub = this.service.worksBooks(req).subscribe({
        next: (v) => { this.data.set(v); this.loading.set(false); },
        error: () => { this.failed.set(true); this.loading.set(false); },
      });
      onCleanup(() => sub.unsubscribe());
    });
  }

  reload(): void { this.data.set(null); this.reloadTick.update((n) => n + 1); }

  /** Debounced search → URL (the first keystroke pushes a history entry, later ones replace it). */
  onSearch(value: string): void {
    if (this.searchTimer) clearTimeout(this.searchTimer);
    this.searchTimer = setTimeout(() => this.list.setFilters({ q: value.trim() }, { replace: !!this.list.get('q') }), 250);
  }

  setFilter(key: 'q' | 'district' | 'sort', value: string): void { this.list.setFilters({ [key]: value }); }

  /** Chip click: 'all' clears; clicking the active book falls back to All. */
  setPublication(pub: string): void {
    const p = pub === 'all' ? '' : pub;
    this.list.setFilters({ pub: this.list.get('pub') === p ? '' : p });
  }

  clearAll(): void {
    if (this.searchTimer) clearTimeout(this.searchTimer);
    this.list.clear();
  }

  go(page: number): void {
    this.list.go(page);
    this.listTop()?.nativeElement.scrollIntoView?.({ block: 'start' });
  }

  amount(v: number | null | undefined): string { return worksAmount(v); }
  token(v: number | null | undefined): boolean { return isTokenProvision(v); }
  district(slug: string): string { return districtName(slug); }
  districts(w: BudgetWorkLine): string { return w.districts.map(districtName).join(', '); }
  basisLabel(b: string): string { return districtBasisLabel(b); }
  diffParts = differenceParts;
}

/** English label key for a works book, by its department. */
export function bookLabel(departmentSlug: string): string {
  return departmentSlug === 'public-works' ? 'Public Works (buildings)'
    : departmentSlug === 'highways' ? 'Highways'
    : departmentSlug === 'water-resources' ? 'Water Resources' : departmentSlug;
}
