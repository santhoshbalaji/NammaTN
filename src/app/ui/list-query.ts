import { DestroyRef, Signal, computed, inject, signal } from '@angular/core';
import { ActivatedRoute, ParamMap, Params, Router } from '@angular/router';

/**
 * URL-backed list state for long client-side lists (hospitals, police
 * stations, officers …) — the /issues paging model with the page, page size,
 * search text and filters kept in the query string, so links, refresh and
 * back/forward all restore the same view.
 *
 *   readonly list = urlListState({ q: '', type: '', district: '' }, { pageSize: 24 });
 *   readonly filtered = computed(() => filterAll(this.all(), this.list.state()));   // whole dataset
 *   readonly view = computed(() => pageSlice(this.filtered(), this.list.page(), this.list.pageSize()));
 *
 *   <ui-pager [page]="view().page" [lastPage]="view().pageCount" [hasMore]="view().page < view().pageCount"
 *             [pageSize]="list.pageSize()" (next)="list.go(view().page + 1)" … />
 *
 * Filtering always runs over the WHOLE dataset; only the rendered slice is
 * paged. Any filter/search change resets to page 1. Default values are left
 * out of the URL (`/hospitals`, not `/hospitals?q=&page=1`). Search typing
 * uses `replaceUrl` after the first keystroke (one history entry per search,
 * not per keystroke); page and filter changes push a history entry so Back
 * steps through them.
 *
 * Must be created in an injection context (a field initialiser).
 */
export interface ListQueryOptions {
  /** Default page size (also the first `pageSizes` choice). */
  pageSize?: number;
  /** Allowed page sizes; anything else in the URL falls back to `pageSize`. */
  pageSizes?: readonly number[];
  /**
   * Query keys for the page and page size (default `page` / `size`). Give a
   * second list on the same page its own keys (e.g. `spage` / `ssize`) so the
   * two page independently; filter names must not reuse them.
   */
  pageKey?: string;
  sizeKey?: string;
  /** Keep the scroll position when the list changes: for a list below other content. */
  keepScroll?: boolean;
}

/** Default reserved query keys (see `pageKey` / `sizeKey`). Filter names must not use them. */
export const PAGE_KEY = 'page';
export const SIZE_KEY = 'size';

export interface ListQuery<F extends Record<string, string>> {
  filters: F;
  page: number;
  pageSize: number;
}

/** Parse a query map into list state; unknown/invalid values fall back to the defaults. */
export function parseListQuery<F extends Record<string, string>>(
  qp: Pick<ParamMap, 'get'>,
  defaults: F,
  opts: ListQueryOptions = {},
): ListQuery<F> {
  const sizes = opts.pageSizes ?? [];
  const defSize = opts.pageSize ?? sizes[0] ?? 25;
  const filters = { ...defaults };
  for (const k of Object.keys(defaults) as (keyof F & string)[]) {
    const v = qp.get(k);
    if (v != null) filters[k] = v as F[typeof k];
  }
  const rawSize = Number(qp.get(opts.sizeKey ?? SIZE_KEY));
  const pageSize = Number.isInteger(rawSize) && rawSize > 0 && (sizes.length === 0 || sizes.includes(rawSize)) ? rawSize : defSize;
  const rawPage = Number(qp.get(opts.pageKey ?? PAGE_KEY));
  const page = Number.isInteger(rawPage) && rawPage >= 1 ? rawPage : 1;
  return { filters, page, pageSize };
}

/**
 * The query params for a list state, as a patch for `router.navigate`
 * (`queryParamsHandling: 'merge'`): defaults become `null` so they are
 * removed from the URL, keeping it clean and canonical.
 */
export function toQueryParams<F extends Record<string, string>>(
  state: ListQuery<F>,
  defaults: F,
  opts: ListQueryOptions = {},
): Params {
  const defSize = opts.pageSize ?? opts.pageSizes?.[0] ?? 25;
  const out: Params = {};
  for (const k of Object.keys(defaults)) {
    const v = state.filters[k];
    out[k] = v === defaults[k] || v === '' ? null : v;
  }
  out[opts.pageKey ?? PAGE_KEY] = state.page > 1 ? state.page : null;
  out[opts.sizeKey ?? SIZE_KEY] = state.pageSize !== defSize ? state.pageSize : null;
  return out;
}

export interface PageSlice<T> {
  /** Rows of the current page. */
  items: T[];
  /** 1-based page, clamped into range. */
  page: number;
  pageCount: number;
  total: number;
  /** 1-based index of the first/last row shown (0 when empty). */
  start: number;
  end: number;
}

/** Slice one page out of a (fully filtered) list, clamping the page into range. */
export function pageSlice<T>(items: readonly T[], page: number, pageSize: number): PageSlice<T> {
  const size = Math.max(1, Math.floor(pageSize) || 1);
  const total = items.length;
  const pageCount = Math.max(1, Math.ceil(total / size));
  const p = Math.min(Math.max(1, Math.floor(page) || 1), pageCount);
  const from = (p - 1) * size;
  const slice = items.slice(from, from + size);
  return { items: slice, page: p, pageCount, total, start: total ? from + 1 : 0, end: from + slice.length };
}

/** Case/diacritic-insensitive "every word appears somewhere in the haystack" match. */
export function matchesQuery(query: string, ...fields: (string | null | undefined)[]): boolean {
  const words = normalise(query).split(/\s+/).filter(Boolean);
  if (!words.length) return true;
  const hay = normalise(fields.filter(Boolean).join(' '));
  return words.every((w) => hay.includes(w));
}

function normalise(s: string): string {
  return s.normalize('NFKD').replace(/[̀-ͯ]/g, '').toLowerCase();
}

export interface UrlListState<F extends Record<string, string>> {
  /** The whole parsed state (filters + page + size). */
  readonly state: Signal<ListQuery<F>>;
  readonly filters: Signal<F>;
  /** Requested 1-based page (clamp with `pageSlice`). */
  readonly page: Signal<number>;
  readonly pageSize: Signal<number>;
  readonly pageSizes: readonly number[];
  /** One filter value (`'q'` for the search text, …). */
  get<K extends keyof F & string>(key: K): F[K];
  /** Change filters / search; resets to page 1. `replace` for keystroke-driven changes. */
  setFilters(patch: Partial<F>, opts?: { replace?: boolean }): void;
  /** Reset every filter (and the page) to its default. */
  clear(): void;
  /** Go to a page (pushes a history entry). */
  go(page: number): void;
  /** Change the page size; resets to page 1. */
  setPageSize(size: number): void;
}

/** See the file comment. */
export function urlListState<F extends Record<string, string>>(defaults: F, opts: ListQueryOptions = {}): UrlListState<F> {
  const route = inject(ActivatedRoute);
  const router = inject(Router);
  const parse = (qp: ParamMap) => parseListQuery(qp, defaults, opts);
  const state = signal(parse(route.snapshot.queryParamMap));
  const sub = route.queryParamMap.subscribe((qp) => {
    const next = parse(qp);
    const cur = state();
    if (JSON.stringify(next) !== JSON.stringify(cur)) state.set(next);
  });
  inject(DestroyRef).onDestroy(() => sub.unsubscribe());

  const navigate = (next: ListQuery<F>, replace: boolean) => {
    // Optimistic local update so the view reacts immediately (and in tests
    // without a router outlet); the URL subscription then confirms it.
    state.set(next);
    void router.navigate([], {
      relativeTo: route,
      queryParams: toQueryParams(next, defaults, opts),
      queryParamsHandling: 'merge',
      replaceUrl: replace,
      ...(opts.keepScroll ? { scroll: 'manual' as const } : {}),
    });
  };

  const sizes = opts.pageSizes ?? [opts.pageSize ?? 25];
  return {
    state: state.asReadonly(),
    filters: computed(() => state().filters),
    page: computed(() => state().page),
    pageSize: computed(() => state().pageSize),
    pageSizes: sizes,
    get: (key) => state().filters[key],
    setFilters: (patch, o) => {
      const cur = state();
      const filters = { ...cur.filters, ...patch };
      if (JSON.stringify(filters) === JSON.stringify(cur.filters)) return;
      // Typing replaces the entry — but the first keystroke from an empty
      // box pushes one, so Back returns to the unsearched list.
      const startsSearch = Object.keys(patch).some((k) => cur.filters[k] === defaults[k]);
      navigate({ ...cur, filters, page: 1 }, !!o?.replace && !startsSearch);
    },
    clear: () => navigate({ ...state(), filters: { ...defaults }, page: 1 }, false),
    go: (page) => {
      const cur = state();
      const p = Math.max(1, Math.floor(page));
      if (p !== cur.page) navigate({ ...cur, page: p }, false);
    },
    setPageSize: (size) => {
      const cur = state();
      const n = Number(size);
      if (!Number.isInteger(n) || n <= 0 || n === cur.pageSize) return;
      navigate({ ...cur, pageSize: n, page: 1 }, false);
    },
  };
}
