import {
  ChangeDetectionStrategy, Component, Directive, TemplateRef, computed, contentChildren, effect,
  inject, input, model, booleanAttribute,
} from '@angular/core';
import { NgTemplateOutlet } from '@angular/common';
import { LucideArrowDown, LucideArrowUp, LucideChevronLeft, LucideChevronRight, LucideChevronsUpDown } from '@lucide/angular';
import { HlmButton } from '@spartan-ng/helm/button';
import { HlmPagination, HlmPaginationContent, HlmPaginationItem, HlmPaginationLink } from '@spartan-ng/helm/pagination';
import { HlmTableImports } from '@spartan-ng/helm/table';
import { I18nService } from '../core/i18n/i18n.service';
import { SelectDirective } from './select.directive';

export interface DataTableColumn<T> {
  /** Column id; also the default field read from the row. */
  key: string;
  /** Translated header text. */
  header: string;
  sortable?: boolean;
  align?: 'start' | 'end';
  /** Plain-text cell value (and the sort key). Defaults to `row[key]`. */
  value?: (row: T) => string | number | null | undefined;
}

export interface DataTableSort {
  key: string;
  dir: 'asc' | 'desc';
}

/** Custom cell template: `<ng-template uiCell="status" let-row>…</ng-template>`. */
@Directive({ selector: 'ng-template[uiCell]' })
export class DataTableCellDirective {
  readonly key = input.required<string>({ alias: 'uiCell' });
  readonly tpl = inject(TemplateRef);
}

/**
 * `ui-data-table` — helm table + sortable headers + helm pagination (+ the
 * /issues "Per page" select), client- or server-paged.
 *
 *   <ui-data-table [columns]="cols" [rows]="stations()" [rowKey]="byId"
 *                  [caption]="i18n.t('Police stations')" [(sort)]="sort" [(page)]="page">
 *     <ng-template uiCell="name" let-row><a [routerLink]="['/police/stations', row.id]">{{ row.name }}</a></ng-template>
 *   </ui-data-table>
 *
 * - `mode="client"` (default): sorts and slices `rows` itself.
 * - `mode="server"`: `rows` is the current page; pass `total`, react to the
 *   `page` / `pageSize` / `sort` models and refetch.
 * Headers expose `aria-sort`; the caption is visually hidden but labels the
 * table. Page is 1-based.
 */
@Component({
  selector: 'ui-data-table',
  imports: [
    NgTemplateOutlet, HlmTableImports, HlmButton, HlmPagination, HlmPaginationContent, HlmPaginationItem,
    HlmPaginationLink, SelectDirective, LucideArrowUp, LucideArrowDown, LucideChevronsUpDown,
    LucideChevronLeft, LucideChevronRight,
  ],
  changeDetection: ChangeDetectionStrategy.OnPush,
  template: `
    <div hlmTableContainer class="ui-dt-wrap">
      <table hlmTable>
        @if (caption()) { <caption class="sr-only">{{ caption() }}</caption> }
        <thead hlmTHead>
          <tr hlmTr>
            @for (c of columns(); track c.key) {
              <th hlmTh scope="col" [class.text-end]="c.align === 'end'"
                [attr.aria-sort]="c.sortable ? ariaSort(c.key) : null">
                @if (c.sortable) {
                  <button hlmBtn variant="ghost" size="xs" type="button" class="ui-dt-sort" (click)="toggleSort(c.key)">
                    {{ c.header }}
                    @switch (sortDir(c.key)) {
                      @case ('asc') { <svg lucideArrowUp class="h-3 w-3" aria-hidden="true"></svg> }
                      @case ('desc') { <svg lucideArrowDown class="h-3 w-3" aria-hidden="true"></svg> }
                      @default { <svg lucideChevronsUpDown class="h-3 w-3 opacity-50" aria-hidden="true"></svg> }
                    }
                  </button>
                } @else {
                  {{ c.header }}
                }
              </th>
            }
          </tr>
        </thead>
        <tbody hlmTBody>
          @for (row of pageRows(); track trackKey(row, $index)) {
            <tr hlmTr>
              @for (c of columns(); track c.key) {
                <td hlmTd [class.text-end]="c.align === 'end'" class="ui-dt-td">
                  @if (cellTpl(c.key); as tpl) {
                    <ng-container [ngTemplateOutlet]="tpl" [ngTemplateOutletContext]="{ $implicit: row }" />
                  } @else {
                    {{ cellValue(c, row) }}
                  }
                </td>
              }
            </tr>
          } @empty {
            <tr hlmTr>
              <td hlmTd class="ui-dt-empty" [attr.colspan]="columns().length">
                {{ loading() ? i18n.t('Loading…') : (emptyText() || i18n.t('No rows to show.')) }}
              </td>
            </tr>
          }
        </tbody>
      </table>
    </div>

    @if (paged()) {
      <div class="ui-dt-pager">
        <span class="ui-dt-range">
          <strong>{{ rangeStart() }}–{{ rangeEnd() }}</strong> {{ i18n.t('of') }} <strong>{{ totalRows() }}</strong>
        </span>
        <nav hlmPagination [aria-label]="i18n.t('Pagination')" class="ui-dt-nav">
          <ul hlmPaginationContent>
            <li hlmPaginationItem>
              <button hlmPaginationLink type="button" size="icon-sm" [disabled]="page() <= 1"
                [attr.aria-label]="i18n.t('Previous page')" (click)="go(page() - 1)">
                <svg lucideChevronLeft class="h-4 w-4" aria-hidden="true"></svg>
              </button>
            </li>
            @for (p of pageList(); track $index) {
              <li hlmPaginationItem>
                @if (p === 0) {
                  <span class="ui-dt-gap" aria-hidden="true">…</span>
                } @else {
                  <button hlmPaginationLink type="button" size="icon-sm" [isActive]="p === page()"
                    [attr.aria-label]="i18n.t('Page') + ' ' + p" (click)="go(p)">{{ p }}</button>
                }
              </li>
            }
            <li hlmPaginationItem>
              <button hlmPaginationLink type="button" size="icon-sm" [disabled]="page() >= pageCount()"
                [attr.aria-label]="i18n.t('Next page')" (click)="go(page() + 1)">
                <svg lucideChevronRight class="h-4 w-4" aria-hidden="true"></svg>
              </button>
            </li>
          </ul>
        </nav>
        <label class="ui-dt-size">
          {{ i18n.t('Per page') }}
          <select hlmSelect [value]="pageSize()" (change)="setPageSize($any($event.target).value)">
            @for (s of pageSizes(); track s) { <option [value]="s" [selected]="s === pageSize()">{{ s }}</option> }
          </select>
        </label>
      </div>
    }
  `,
  styles: [`
    :host { display: block; min-width: 0; }
    .ui-dt-wrap {
      background: var(--surface-card); border: 1px solid var(--border-default);
      border-radius: var(--ds-radius-lg); box-shadow: var(--ds-shadow-xs);
    }
    .ui-dt-wrap ::ng-deep th, .ui-dt-td { padding-inline: var(--ds-space-md); }
    .ui-dt-sort { margin-inline: -0.5rem; font: inherit; color: inherit; gap: 0.3rem; }
    .ui-dt-sort:hover { color: var(--text-primary); }
    .ui-dt-td { padding-block: var(--ds-space-sm); color: var(--text-primary); }
    .ui-dt-empty { padding: var(--ds-space-2xl) var(--ds-space-md); text-align: center; color: var(--text-secondary); }
    .ui-dt-pager {
      display: flex; align-items: center; justify-content: space-between; flex-wrap: wrap; gap: var(--ds-space-md);
      padding: var(--ds-space-sm) 0 0; font-size: var(--ds-text-meta); color: var(--text-secondary);
    }
    .ui-dt-range strong { color: var(--text-primary); font-weight: 700; }
    .ui-dt-nav { width: auto; margin: 0; }
    .ui-dt-gap { padding: 0 0.35rem; color: var(--text-muted); }
    .ui-dt-size { display: inline-flex; align-items: center; gap: 0.45rem; white-space: nowrap; }
    .ui-dt-size select { width: auto; padding-top: 0.3rem; padding-bottom: 0.3rem; }
  `],
})
export class DataTableComponent<T extends object> {
  protected readonly i18n = inject(I18nService);

  readonly columns = input.required<readonly DataTableColumn<T>[]>();
  readonly rows = input.required<readonly T[]>();
  readonly rowKey = input<((row: T) => string | number) | null>(null);
  readonly mode = input<'client' | 'server'>('client');
  /** Server mode: total row count across all pages. */
  readonly total = input<number | null>(null);
  readonly caption = input('');
  readonly emptyText = input('');
  readonly loading = input(false, { transform: booleanAttribute });
  readonly pageSizes = input<readonly number[]>([10, 25, 50, 100]);
  /** 1-based current page. */
  readonly page = model(1);
  readonly pageSize = model(25);
  readonly sort = model<DataTableSort | null>(null);
  /** Hide the pager entirely (e.g. short reference tables). */
  readonly paginate = input(true, { transform: booleanAttribute });

  private readonly cells = contentChildren(DataTableCellDirective);

  protected readonly sorted = computed(() => {
    const rows = this.rows();
    const s = this.sort();
    if (this.mode() === 'server' || !s) return rows;
    const col = this.columns().find((c) => c.key === s.key);
    if (!col) return rows;
    return [...rows].sort((a, b) => compareSorted(this.rawValue(col, a), this.rawValue(col, b), s.dir));
  });

  readonly totalRows = computed(() => (this.mode() === 'server' ? (this.total() ?? this.rows().length) : this.rows().length));
  readonly pageCount = computed(() => Math.max(1, Math.ceil(this.totalRows() / Math.max(1, this.pageSize()))));
  protected readonly paged = computed(() => this.paginate() && this.totalRows() > 0);

  protected readonly pageRows = computed(() => {
    const rows = this.sorted();
    if (this.mode() === 'server' || !this.paginate()) return rows;
    const start = (this.page() - 1) * this.pageSize();
    return rows.slice(start, start + this.pageSize());
  });

  protected readonly rangeStart = computed(() => (this.totalRows() === 0 ? 0 : (this.page() - 1) * this.pageSize() + 1));
  protected readonly rangeEnd = computed(() => Math.min(this.totalRows(), this.page() * this.pageSize()));

  /** Page numbers with 0 as an ellipsis marker: 1 … 4 5 6 … 20. */
  protected readonly pageList = computed(() => pageWindow(this.page(), this.pageCount()));

  constructor() {
    // Client mode: clamp the page when the data shrinks (e.g. a filter narrowed it).
    effect(() => {
      const max = this.pageCount();
      if (this.mode() === 'client' && this.page() > max) this.page.set(max);
    });
  }

  go(p: number): void {
    const clamped = Math.min(Math.max(1, p), this.pageCount());
    if (clamped !== this.page()) this.page.set(clamped);
  }

  setPageSize(v: string | number): void {
    const n = Number(v);
    if (!Number.isFinite(n) || n <= 0) return;
    this.pageSize.set(n);
    this.page.set(1);
  }

  toggleSort(key: string): void {
    const s = this.sort();
    // asc → desc → unsorted
    this.sort.set(!s || s.key !== key ? { key, dir: 'asc' } : s.dir === 'asc' ? { key, dir: 'desc' } : null);
    this.page.set(1);
  }

  protected sortDir(key: string): 'asc' | 'desc' | null {
    const s = this.sort();
    return s && s.key === key ? s.dir : null;
  }

  protected ariaSort(key: string): 'ascending' | 'descending' | 'none' {
    const d = this.sortDir(key);
    return d === 'asc' ? 'ascending' : d === 'desc' ? 'descending' : 'none';
  }

  protected cellTpl(key: string): TemplateRef<unknown> | null {
    return this.cells().find((c) => c.key() === key)?.tpl ?? null;
  }

  protected cellValue(col: DataTableColumn<T>, row: T): string {
    const v = this.rawValue(col, row);
    return v === null || v === undefined ? '—' : String(v);
  }

  protected trackKey(row: T, index: number): string | number {
    const fn = this.rowKey();
    return fn ? fn(row) : index;
  }

  private rawValue(col: DataTableColumn<T>, row: T): string | number | null | undefined {
    if (col.value) return col.value(row);
    const v = (row as Record<string, unknown>)[col.key];
    return typeof v === 'number' || typeof v === 'string' ? v : v == null ? null : String(v);
  }
}

type SortValue = string | number | null | undefined;

/** Sort order for one direction; empty cells go last in both directions. */
export function compareSorted(a: SortValue, b: SortValue, dir: 'asc' | 'desc'): number {
  if (a == null && b == null) return 0;
  if (a == null) return 1;
  if (b == null) return -1;
  const c = typeof a === 'number' && typeof b === 'number'
    ? a - b
    : String(a).localeCompare(String(b), 'en', { numeric: true, sensitivity: 'base' });
  return dir === 'asc' ? c : -c;
}

/** 1-based window of page numbers around `page`, with 0 marking a gap. */
export function pageWindow(page: number, count: number, span = 1): number[] {
  if (count <= 7) return Array.from({ length: count }, (_, i) => i + 1);
  const out: number[] = [1];
  const from = Math.max(2, page - span);
  const to = Math.min(count - 1, page + span);
  if (from > 2) out.push(0);
  for (let p = from; p <= to; p++) out.push(p);
  if (to < count - 1) out.push(0);
  out.push(count);
  return out;
}
