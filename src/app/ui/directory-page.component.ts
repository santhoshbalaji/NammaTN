import {
  ChangeDetectionStrategy, Component, DestroyRef, ViewEncapsulation, booleanAttribute, computed, inject, input, numberAttribute, output,
} from '@angular/core';
import { LucideSearch } from '@lucide/angular';
import { InputDirective } from './input.directive';
import { injectDirectoryI18n } from './directory/directory.i18n';

/**
 * `ui-directory-page` — the /issues list column as a page of its own, for
 * every directory / list page (hospitals, police stations, Assembly
 * constituencies, Ministers, departments, officers, districts …). Same slot
 * order, spacing and type scale as the /issues board (`ui-map-page`'s list
 * column), minus the map rail:
 *
 *   <ui-directory-page>
 *     <ui-page-header class="dp-head" … />                 1 header
 *     <ui-notice class="dp-notice" … />                    2 notice (optional)
 *     <div class="dp-kpis">…ui-stat-tile…</div>            3 KPI strip
 *     <ui-filter-chips class="dp-chips" … />               4 filter chips
 *     <div class="dp-applied">…ui-filter-tag…</div>        (applied filters, when any)
 *     <ui-directory-toolbar class="dp-toolbar" …>          5 search left · selects right · Near me / sort last
 *       <select hlmSelect>…</select>
 *     </ui-directory-toolbar>
 *     <ui-async …>
 *       <ui-result-count class="dp-count" … />             6 "1–24 of 234 constituencies", left
 *       <ul class="dp-grid" data-grid="places">…</ul>      7 cards (ui-list-card)
 *       <ui-pager class="dp-pager" … />                    8 pager
 *     </ui-async>
 *     <section class="dp-section">…</section>              further sections (police leadership …)
 *   </ui-directory-page>
 *
 * Rules (also on /design-system and docs/design-system/directory-pages):
 * - Header: a top-level page is `<h1>` (+ the Tamil tagline, hidden in
 *   Tamil). A tab inside the Government or Tamil Nadu hub is `[level]="2"`,
 *   `[bordered]="false"`, titled with the tab's name and with no eyebrow or
 *   tagline — the hub header above it already has them. No sub-heading row
 *   between the header and the list.
 * - Notice: `tone="civic"` (default, slate bar) for "independent / not
 *   official" disclaimers; `tone="muted"` for source-date and coverage notes.
 * - KPI strip: plain `ui-stat-tile`s — no icons; `tone` only for a semantic
 *   value (a status: pending / resolved / critical), never decoration.
 * - Grid: `data-grid="places"` for compact place records (3 columns at
 *   desktop: hospitals, stations, offices, districts); `data-grid="people"`
 *   for person / record cards with a photo or a rich body (2 columns:
 *   constituencies, Ministers, officers, departments).
 * - Paging: every list uses `ui-pager` once it is longer than one page.
 * - Count: `ui-result-count` — "1–24 of 234 constituencies", left-aligned.
 */
@Component({
  selector: 'ui-directory-page',
  encapsulation: ViewEncapsulation.None,
  changeDetection: ChangeDetectionStrategy.OnPush,
  host: { class: 'ui-directory-page', '[class.dp-in-hub]': 'inHub()' },
  template: `<ng-content />`,
  styles: [`
    ui-directory-page { display: flex; flex-direction: column; min-width: 0; --dp-sticky-top: 0px; }
    @media (max-width: 1023px) { ui-directory-page { --dp-sticky-top: 3.5rem; } }

    /* 1 · header — the /issues head (no side gutter: the shell pads the page). */
    ui-directory-page .dp-head { flex-shrink: 0; padding: 0 0 0.85rem; gap: 0.75rem; }
    ui-directory-page.dp-in-hub .dp-head { padding-top: 0; }
    /* Header actions wrap instead of overflowing a phone (long Tamil labels). */
    ui-directory-page .dp-head .ui-ph-actions { max-width: 100%; min-width: 0; }
    ui-directory-page .dp-head .ui-ph-actions > [hlmBtn] { max-width: 100%; height: auto; min-height: 2.25rem; white-space: normal; text-align: left; }
    /* 2 · notices */
    ui-directory-page .dp-notice { display: block; margin: 0.85rem 0 0; }
    ui-directory-page .dp-notice + .dp-notice { margin-top: 0.5rem; }
    /* 3 · KPI strip: one row of tiles, scrolls sideways when narrow (the /issues row). */
    ui-directory-page .dp-kpis {
      display: flex; gap: var(--ds-space-xs); padding: 0.85rem 0 0.4rem; overflow-x: auto;
      flex: 0 0 auto; scrollbar-width: none;
    }
    ui-directory-page .dp-kpis::-webkit-scrollbar { display: none; }
    ui-directory-page .dp-kpis > ui-stat-tile { flex: 1 0 auto; }
    /* 4 · chips (one scrolling row) + applied filters */
    ui-directory-page .dp-chips { display: block; padding: 0.5rem 0; flex-shrink: 0; }
    ui-directory-page .dp-applied { display: flex; align-items: center; gap: var(--ds-space-xs); flex-wrap: wrap; padding: 0 0 0.5rem; }
    /* 5 · toolbar — sticky like the /issues filter bar. */
    ui-directory-page .dp-toolbar {
      position: sticky; top: var(--dp-sticky-top); z-index: 4; background: var(--surface-page);
      margin: 0 0 0.15rem; padding: 0.6rem 0 0.7rem; border-bottom: 1px solid var(--border-soft);
    }
    /* 6 · count */
    ui-directory-page .dp-count { display: block; margin: 0.6rem 0; scroll-margin-top: calc(var(--dp-sticky-top) + 4.5rem); }
    /* 7 · card grids */
    ui-directory-page .dp-grid { list-style: none; margin: 0; padding: 0; display: grid; gap: 0.75rem; }
    ui-directory-page .dp-grid[data-grid='places'] { grid-template-columns: repeat(auto-fill, minmax(min(100%, 20rem), 1fr)); }
    ui-directory-page .dp-grid[data-grid='people'] { grid-template-columns: repeat(auto-fill, minmax(min(100%, 26rem), 1fr)); }
    ui-directory-page .dp-grid > li { display: flex; min-width: 0; }
    ui-directory-page .dp-grid > li > * { flex: 1; min-width: 0; }
    /* 8 · pager */
    ui-directory-page .dp-pager { display: flex; margin-top: var(--ds-space-lg); padding-top: 0.6rem; border-top: 1px solid var(--border-soft); }
    /* Further sections after the list (police leadership, wings …). */
    ui-directory-page .dp-section { display: flex; flex-direction: column; gap: var(--ds-space-sm); margin-top: var(--ds-space-xl); }
    ui-directory-page .dp-section-title {
      margin: 0; font-size: var(--ds-text-section-title); font-weight: var(--ds-text-section-title-weight);
      line-height: var(--ds-text-section-title-leading); color: var(--text-primary);
    }
    ui-directory-page .dp-section-note { margin: 0; max-width: 68ch; font-size: var(--ds-text-meta); color: var(--text-secondary); }
  `],
})
export class DirectoryPageComponent {
  /** The page is a tab inside the Government / Tamil Nadu hub (its header is level 2). */
  readonly inHub = input(false, { transform: booleanAttribute });
}

/**
 * `ui-directory-toolbar` — the /issues filter bar: the search box on the left
 * (it grows), the page's selects on the right, then "Near me" or the sort
 * select last (project them in that order). One row on desktop; wraps on
 * phones with the search on its own line.
 *
 *   <ui-directory-toolbar class="dp-toolbar" [query]="list.get('q')" (queryChange)="list.setFilters({ q: $event }, { replace: true })"
 *     [placeholder]="i18n.t('Search hospitals…')">
 *     <select hlmSelect …>…</select>
 *     <button hlmBtn variant="outline">Near me</button>
 *   </ui-directory-toolbar>
 *
 * `queryChange` is debounced (`debounce`, default 250 ms; Enter flushes it).
 * Keep `query` bound to the URL value so back/forward refill the box.
 */
@Component({
  selector: 'ui-directory-toolbar',
  imports: [InputDirective, LucideSearch],
  changeDetection: ChangeDetectionStrategy.OnPush,
  template: `
    <div class="dp-tb-search" role="search">
      <svg lucideSearch class="dp-tb-ico" aria-hidden="true"></svg>
      <input hlmInput type="search" class="dp-tb-input" [value]="query()" (input)="onInput($any($event.target).value)"
        (keydown.enter)="flush($any($event.target).value)" [placeholder]="placeholder()" [attr.aria-label]="searchLabel() || placeholder()" />
    </div>
    <ng-content />
  `,
  styles: [`
    :host { display: flex; gap: 0.55rem; flex-wrap: wrap; align-items: center; min-width: 0; }
    .dp-tb-search { position: relative; flex: 1.5 1 16rem; min-width: min(100%, 12rem); display: flex; align-items: center; }
    .dp-tb-ico { position: absolute; left: 0.6rem; width: 1rem; height: 1rem; color: var(--text-muted); pointer-events: none; }
    .dp-tb-input { padding-left: 2rem; }
    :host ::ng-deep > select[hlmSelect] { flex: 0 1 13rem; min-width: 9rem; width: auto; }
    :host ::ng-deep > [hlmBtn] { flex: 0 0 auto; }
    @media (max-width: 640px) {
      .dp-tb-search { flex-basis: 100%; }
      :host ::ng-deep > select[hlmSelect] { flex: 1 1 9rem; }
    }
  `],
})
export class DirectoryToolbarComponent {
  /** Current search text (bind the URL value). */
  readonly query = input('');
  /** Translated placeholder; also the accessible name unless `searchLabel` is set. */
  readonly placeholder = input('');
  readonly searchLabel = input('');
  readonly debounce = input(250, { transform: numberAttribute });
  /** Debounced search text. */
  readonly queryChange = output<string>();

  private timer: ReturnType<typeof setTimeout> | null = null;

  constructor() {
    inject(DestroyRef).onDestroy(() => this.clear());
  }

  protected onInput(value: string): void {
    this.clear();
    this.timer = setTimeout(() => { this.timer = null; this.emit(value); }, this.debounce());
  }

  protected flush(value: string): void {
    this.clear();
    this.emit(value);
  }

  private emit(value: string): void {
    if (value !== this.query()) this.queryChange.emit(value);
  }

  private clear(): void {
    if (this.timer) clearTimeout(this.timer);
    this.timer = null;
  }
}

/**
 * `ui-result-count` — the /issues results line, left-aligned:
 * "1–24 of 234 constituencies" (Tamil: "மொத்தம் 234 தொகுதிகள் · 1–24").
 * `noun` is the translated plural. With `nearest` it reads "12 nearest
 * stations" (a distance-sorted result has no pages). `aria-live` announces
 * filter changes politely.
 *
 *   <ui-result-count class="dp-count" [start]="v.start" [end]="v.end" [total]="v.total" [noun]="i18n.t('hospitals')" />
 */
@Component({
  selector: 'ui-result-count',
  changeDetection: ChangeDetectionStrategy.OnPush,
  host: { 'aria-live': 'polite' },
  template: `
    @if (nearest()) {
      <strong>{{ fmt(total()) }}</strong> {{ noun() }}
    } @else if (total() > 0) {
      @for (part of parts(); track $index) {
        @if (part.strong) { <strong>{{ part.text }}</strong> } @else { {{ part.text }} }
      }
    } @else {
      <strong>0</strong> {{ noun() }}
    }
  `,
  styles: [`
    :host { display: block; font-size: var(--ds-text-meta); color: var(--text-secondary); }
    strong { color: var(--text-primary); font-weight: 700; }
  `],
})
export class ResultCountComponent {
  protected readonly i18n = injectDirectoryI18n();
  private readonly nf = new Intl.NumberFormat('en-IN');
  readonly start = input(0);
  readonly end = input(0);
  readonly total = input(0);
  /** Translated plural noun, e.g. `i18n.t('hospitals')`. */
  readonly noun = input('');
  /** "N nearest …" (no range) — a distance-sorted result. */
  readonly nearest = input(false, { transform: booleanAttribute });

  protected fmt(n: number): string {
    return this.nf.format(n);
  }

  /** The translated "{range} of {total} {noun}" template split into plain / bold runs. */
  protected readonly parts = computed(() => {
    const range = `${this.fmt(this.start())}–${this.fmt(this.end())}`;
    const vals: Record<string, { text: string; strong: boolean }> = {
      range: { text: range, strong: true },
      total: { text: this.fmt(this.total()), strong: true },
      noun: { text: this.noun(), strong: false },
    };
    return this.i18n.t('{range} of {total} {noun}').split(/(\{\w+\})/).filter(Boolean)
      .map((p) => vals[p.slice(1, -1)] ?? { text: p, strong: false });
  });
}
