import { ChangeDetectionStrategy, Component, computed } from '@angular/core';
import { TestBed } from '@angular/core/testing';
import { convertToParamMap, provideRouter, Router } from '@angular/router';
import { Location } from '@angular/common';
import { provideLocationMocks } from '@angular/common/testing';
import { afterEach, beforeEach, describe, expect, it } from 'vitest';
import { matchesQuery, pageSlice, parseListQuery, toQueryParams, urlListState } from './list-query';

// Step 3a: URL-backed paging for long client-side lists (hospitals, police
// stations, officers). Filters run over the whole dataset; only the slice is paged.

const DEFAULTS = { q: '', type: '' };
const OPTS = { pageSize: 24, pageSizes: [24, 48, 96] };

describe('parseListQuery', () => {
  it('falls back to defaults for missing / invalid values', () => {
    const s = parseListQuery(convertToParamMap({ page: 'x', size: '13' }), DEFAULTS, OPTS);
    expect(s).toEqual({ filters: { q: '', type: '' }, page: 1, pageSize: 24 });
  });

  it('reads filters, page and an allowed page size', () => {
    const s = parseListQuery(convertToParamMap({ q: 'salem', type: 'PHC', page: '3', size: '48', other: 'kept-out' }), DEFAULTS, OPTS);
    expect(s).toEqual({ filters: { q: 'salem', type: 'PHC' }, page: 3, pageSize: 48 });
  });

  it('rejects page 0 / negative pages', () => {
    expect(parseListQuery(convertToParamMap({ page: '0' }), DEFAULTS, OPTS).page).toBe(1);
    expect(parseListQuery(convertToParamMap({ page: '-2' }), DEFAULTS, OPTS).page).toBe(1);
  });
});

describe('toQueryParams', () => {
  it('drops defaults (null) so URLs stay clean', () => {
    expect(toQueryParams({ filters: { q: '', type: '' }, page: 1, pageSize: 24 }, DEFAULTS, OPTS))
      .toEqual({ q: null, type: null, page: null, size: null });
  });

  it('round-trips through parseListQuery', () => {
    const state = { filters: { q: 'anna nagar', type: 'CHC' }, page: 4, pageSize: 96 };
    const qp = toQueryParams(state, DEFAULTS, OPTS);
    const clean = Object.fromEntries(Object.entries(qp).filter(([, v]) => v != null).map(([k, v]) => [k, String(v)]));
    expect(parseListQuery(convertToParamMap(clean), DEFAULTS, OPTS)).toEqual(state);
  });
});

describe('custom page / size keys', () => {
  const KEYS = { ...OPTS, pageKey: 'spage', sizeKey: 'ssize' };

  it('reads and writes its own keys, ignoring the default ones', () => {
    const s = parseListQuery(convertToParamMap({ page: '5', size: '96', spage: '2', ssize: '48' }), DEFAULTS, KEYS);
    expect(s).toEqual({ filters: { q: '', type: '' }, page: 2, pageSize: 48 });
    expect(toQueryParams({ ...s, page: 3 }, DEFAULTS, KEYS)).toEqual({ q: null, type: null, spage: 3, ssize: 48 });
  });
});

describe('pageSlice', () => {
  const rows = Array.from({ length: 50 }, (_, i) => i + 1);

  it('slices one page with a 1-based range', () => {
    expect(pageSlice(rows, 2, 24)).toEqual({ items: rows.slice(24, 48), page: 2, pageCount: 3, total: 50, start: 25, end: 48 });
  });

  it('clamps an out-of-range page to the last page (a filter narrowed the list)', () => {
    const s = pageSlice(rows, 9, 24);
    expect(s.page).toBe(3);
    expect(s.items).toEqual([49, 50]);
    expect([s.start, s.end]).toEqual([49, 50]);
  });

  it('handles an empty list', () => {
    expect(pageSlice([], 3, 24)).toEqual({ items: [], page: 1, pageCount: 1, total: 0, start: 0, end: 0 });
  });
});

describe('matchesQuery', () => {
  it('matches every word anywhere, case-insensitively', () => {
    expect(matchesQuery('govt salem', 'Government Hospital, Salem', 'Salem')).toBe(false);
    expect(matchesQuery('hospital salem', 'Government Hospital', 'Salem')).toBe(true);
    expect(matchesQuery('', 'anything')).toBe(true);
    expect(matchesQuery('  ', null, undefined)).toBe(true);
  });
});

@Component({
  changeDetection: ChangeDetectionStrategy.OnPush,
  template: `<span id="view">{{ view().page }}/{{ view().pageCount }}:{{ view().items.join(',') }}</span>`,
})
class ListHost {
  readonly list = urlListState({ q: '', type: '' }, { pageSize: 2, pageSizes: [2, 4] });
  /** A second, independently paged list on the same route. */
  readonly other = urlListState({ sq: '' }, { pageSize: 2, pageSizes: [2, 4], pageKey: 'spage', sizeKey: 'ssize' });
  readonly all = ['a1', 'a2', 'b1', 'b2', 'a3'];
  readonly filtered = computed(() => this.all.filter((x) => x.startsWith(this.list.get('type'))));
  readonly view = computed(() => pageSlice(this.filtered(), this.list.page(), this.list.pageSize()));
}

describe('urlListState', () => {
  beforeEach(() => TestBed.configureTestingModule({
    providers: [provideRouter([{ path: 'list', component: ListHost }]), provideLocationMocks()],
  }));
  afterEach(() => TestBed.resetTestingModule());

  const settle = () => new Promise((r) => setTimeout(r, 0));

  async function open(url: string) {
    const router = TestBed.inject(Router);
    router.initialNavigation(); // subscribe to popstate so Location.back() navigates
    await router.navigateByUrl(url);
    const f = TestBed.createComponent(ListHost);
    f.detectChanges();
    return { f, router, text: () => { f.detectChanges(); return (f.nativeElement as HTMLElement).querySelector('#view')!.textContent; } };
  }

  it('restores page + filter from a deep link', async () => {
    const { text } = await open('/list?type=a&page=2');
    expect(text()).toBe('2/2:a3');
  });

  it('writes page / filter changes to the URL and resets the page on a filter change', async () => {
    const { f, router, text } = await open('/list');
    f.componentInstance.list.go(3);
    await settle();
    expect(router.url).toBe('/list?page=3');
    expect(text()).toBe('3/3:a3');

    f.componentInstance.list.setFilters({ type: 'b' });
    await settle();
    expect(router.url).toBe('/list?type=b');
    expect(text()).toBe('1/1:b1,b2');

    f.componentInstance.list.setPageSize(4);
    await settle();
    expect(router.url).toBe('/list?type=b&size=4');

    f.componentInstance.list.clear();
    await settle();
    expect(router.url).toBe('/list?size=4');
  });

  it('follows back/forward through the history', async () => {
    const { f, router, text } = await open('/list');
    const location = TestBed.inject(Location);
    f.componentInstance.list.go(2);
    await settle();
    f.componentInstance.list.go(3);
    await settle();
    expect(router.url).toBe('/list?page=3');

    location.back();
    await settle();
    expect(router.url).toBe('/list?page=2');
    expect(text()).toBe('2/3:b1,b2');

    location.forward();
    await settle();
    expect(text()).toBe('3/3:a3');
  });

  it('two lists with their own page keys page independently', async () => {
    const { f, router } = await open('/list?page=2');
    f.componentInstance.other.go(3);
    await settle();
    expect(router.url).toBe('/list?page=2&spage=3');
    expect(f.componentInstance.list.page()).toBe(2);
    f.componentInstance.list.setFilters({ type: 'a' });
    await settle();
    // A filter change resets only its own list's page.
    expect(router.url).toBe('/list?spage=3&type=a');
    expect(f.componentInstance.other.page()).toBe(3);
  });

  it('search typing replaces the history entry instead of pushing one per keystroke', async () => {
    const { f, router } = await open('/list?page=2');
    const location = TestBed.inject(Location);
    f.componentInstance.list.setFilters({ q: 's' }, { replace: true });
    await settle();
    f.componentInstance.list.setFilters({ q: 'sa' }, { replace: true });
    await settle();
    expect(router.url).toBe('/list?q=sa');
    location.back();
    await settle();
    // 's' pushed one entry (from an empty box), 'sa' replaced it: Back returns to the unsearched page.
    expect(router.url).toBe('/list?page=2');
  });
});
