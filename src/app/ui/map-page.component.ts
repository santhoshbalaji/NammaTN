import { ChangeDetectionStrategy, Component, ViewEncapsulation, booleanAttribute, inject, input, model } from '@angular/core';
import { LucideLayoutGrid, LucideMapPin } from '@lucide/angular';
import { HlmToggleGroup, HlmToggleGroupItem } from '@spartan-ng/helm/toggle-group';
import { injectMapI18n } from './map/map.i18n';

/**
 * `ui-map-page` — the /issues board layout for every public map page: the
 * list column on the left (header · notice · KPI tiles · filter chips ·
 * search + selects · results count · cards · pager) and a full-height map
 * rail on the right (the map, then a ranked companion panel like Hotspots).
 *
 *   <ui-map-page [mapLabel]="i18n.t('Heritage map')">
 *     <ui-page-header class="mp-head" … />
 *     <div class="mp-kpis">…ui-stat-tile…</div>
 *     <ui-filter-chips class="mp-chips" … />
 *     <div class="mp-filters"><div class="mp-search">…</div><select hlmSelect>…</select></div>
 *     <p class="mp-count">…</p>
 *     <ul class="mp-cards">…ui-list-card…</ul>
 *     <ui-pager class="mp-pager" … />
 *     <ng-container mpMap>@defer (when isBrowser) { <app-x-map /> }</ng-container>
 *     <ui-rank-panel mpRail … />
 *   </ui-map-page>
 *
 * Desktop (≥1024px): `viewport` (default) makes the page exactly one screen
 * tall — only the list column scrolls, the rail never moves (the /issues
 * board). Inside a hub with its own header, set `[viewport]="false"`: the
 * page scrolls and the rail is sticky instead. Below 1024px a List | Map
 * toggle shows one at a time and the map gets 70vh (call `showMap()` from a
 * "show on map" action so phones switch to it).
 *
 * The `mp-*` classes are the list-column slots — same spacing, sticky filter
 * bar and type scale as /issues. Map in the rail: `<ui-map-frame size="fill" flush>`.
 */
@Component({
  selector: 'ui-map-page',
  imports: [HlmToggleGroup, HlmToggleGroupItem, LucideLayoutGrid, LucideMapPin],
  encapsulation: ViewEncapsulation.None,
  changeDetection: ChangeDetectionStrategy.OnPush,
  host: {
    class: 'ui-map-page',
    '[class.mp-viewport]': 'viewport() && !contained()',
    '[class.mp-contained]': 'contained()',
    '[class.mp-m-map]': "view() === 'map'",
  },
  template: `
    <div hlmToggleGroup class="mp-toggle" variant="segment" [spacing]="0" type="single" [nullable]="false"
      [value]="view()" (valueChange)="setView($event)" [attr.aria-label]="i18n.t('Board view')">
      <button hlmToggleGroupItem type="button" value="list" data-view="list" class="mp-toggle-btn">
        <svg lucideLayoutGrid class="h-4 w-4" aria-hidden="true"></svg> {{ i18n.t('List') }}
      </button>
      <button hlmToggleGroupItem type="button" value="map" data-view="map" class="mp-toggle-btn">
        <svg lucideMapPin class="h-4 w-4" aria-hidden="true"></svg> {{ i18n.t('Map') }}
      </button>
    </div>
    <div class="mp-layout">
      <section class="mp-list" [attr.aria-label]="listLabel() || null"><ng-content /></section>
      <aside class="mp-rail" [attr.aria-label]="mapLabel() || i18n.t('Map')">
        <div class="mp-map"><ng-content select="[mpMap]" /></div>
        <ng-content select="[mpRail]" />
      </aside>
    </div>
  `,
  styles: [`
    ui-map-page { display: flex; flex-direction: column; --mp-gutter: var(--ds-space-lg); --mp-sticky-top: 0px; }
    ui-map-page .mp-layout { display: grid; grid-template-columns: minmax(0, 1.55fr) minmax(0, 1fr); gap: 0; }
    ui-map-page .mp-list { display: flex; flex-direction: column; min-width: 0; min-height: 0; padding: 0 var(--mp-gutter) var(--mp-gutter); }
    ui-map-page .mp-rail { display: flex; flex-direction: column; min-width: 0; border-left: 1px solid var(--border-default); background: var(--surface-page); }
    ui-map-page .mp-map { flex: 1 1 auto; min-height: 0; position: relative; }
    /* Defer placeholder for the client-only map. */
    ui-map-page .mp-map-defer { width: 100%; height: 100%; min-height: 18rem; background: var(--surface-muted); }

    @media (min-width: 1024px) {
      /* Viewport mode (/issues): one screen tall, only the list scrolls
         (the shell's .app-content pads 2rem top + bottom). */
      ui-map-page.mp-viewport { height: calc(100vh - 4rem); overflow: hidden; }
      ui-map-page.mp-viewport .mp-layout { flex: 1; min-height: 0; align-items: stretch; }
      ui-map-page.mp-viewport .mp-list {
        height: 100%; overflow-y: auto; overflow-x: hidden;
        scrollbar-width: thin; scrollbar-color: var(--stone-300) transparent;
      }
      ui-map-page.mp-viewport .mp-rail { height: 100%; overflow: hidden; }
      /* Page-scroll mode (inside a hub): the rail sticks while the list scrolls past. */
      ui-map-page:not(.mp-viewport) .mp-layout { align-items: start; }
      ui-map-page:not(.mp-viewport) .mp-rail { position: sticky; top: 2rem; height: calc(100vh - 4rem); overflow: hidden; }
      /* Contained (a staff portal's padded, scrolling column): the rail is a
         rounded card that sticks under the portal's header + tabs. */
      ui-map-page.mp-contained .mp-list { padding: 0 var(--ds-space-lg) 0 0; }
      ui-map-page.mp-contained .mp-rail {
        top: 0; height: calc(100dvh - 8.5rem); border: 1px solid var(--border-default);
        border-radius: var(--ds-radius-lg); background: var(--surface-card);
      }
    }
    ui-map-page.mp-contained .mp-head { padding-top: 0; }
    ui-map-page.mp-contained { --mp-sticky-top: 0px; }

    /* Mobile / tablet: one view at a time via the List | Map toggle. */
    ui-map-page .mp-toggle { display: none; }
    @media (max-width: 1023px) {
      ui-map-page { --mp-gutter: 0px; --mp-sticky-top: 3.5rem; }
      ui-map-page .mp-layout { grid-template-columns: 1fr; }
      ui-map-page .mp-toggle {
        display: flex; border: 1px solid var(--border-strong); border-radius: var(--ds-radius-md);
        overflow: hidden; width: fit-content; background: var(--surface-card); margin-bottom: var(--ds-space-xs);
      }
      ui-map-page .mp-toggle-btn { height: auto; min-height: 44px; gap: 0.4rem; padding: 0.55rem 1.1rem; border: 0; font-size: var(--ds-text-body); font-weight: 600; }
      ui-map-page .mp-rail { display: none; }
      ui-map-page.mp-m-map .mp-rail { display: flex; border-left: none; border: 1px solid var(--border-default); border-radius: var(--ds-radius-lg); overflow: hidden; }
      ui-map-page.mp-m-map .mp-map { flex: 0 0 auto; height: 70vh; min-height: 22rem; }
      ui-map-page.mp-m-map .mp-list { display: none; }
    }

    /* ── List-column slots (the /issues spacing + type scale) ───────────── */
    ui-map-page .mp-head { flex-shrink: 0; padding-block: 0.85rem; padding-inline: 0; gap: 0.75rem; }
    ui-map-page .mp-notice { display: block; margin: 0 0 0.65rem; }
    ui-map-page .mp-notice + .mp-notice { margin-top: 0.5rem; }
    /* KPI tiles: one row, scrolls sideways when narrow (flex: as a scroll
       container it would otherwise collapse in the column and clip). */
    ui-map-page .mp-kpis {
      display: flex; gap: var(--ds-space-xs); padding: 0.7rem 0 0.4rem; overflow-x: auto;
      flex: 0 0 auto; scrollbar-width: none;
    }
    ui-map-page .mp-kpis::-webkit-scrollbar { display: none; }
    ui-map-page .mp-chips { display: block; padding: 0.5rem 0; flex-shrink: 0; min-height: 2.9rem; }
    ui-map-page .mp-applied { display: flex; align-items: center; gap: var(--ds-space-xs); flex-wrap: wrap; padding: 0 0 0.5rem; }
    ui-map-page .mp-applied .mp-applied-ico { color: var(--text-muted-warm); flex-shrink: 0; width: 1rem; height: 1rem; }
    /* Sticky filter bar — cards slide beneath it as the list scrolls. */
    ui-map-page .mp-filters {
      position: sticky; top: var(--mp-sticky-top); z-index: 4; background: var(--surface-page);
      display: flex; gap: 0.55rem; flex-wrap: wrap; align-items: center;
      margin: 0 calc(-1 * var(--mp-gutter)) 0.15rem; padding: 0.6rem var(--mp-gutter) 0.7rem;
      border-bottom: 1px solid var(--border-soft);
    }
    ui-map-page .mp-search { position: relative; flex: 1.5 1 190px; min-width: 170px; display: flex; align-items: center; }
    ui-map-page .mp-search .mp-search-ico { position: absolute; left: 0.6rem; width: 1rem; height: 1rem; color: var(--text-muted); pointer-events: none; }
    ui-map-page .mp-search input { padding-left: 2rem; }
    ui-map-page .mp-filters select[hlmSelect] { flex: 1 1 130px; min-width: 118px; width: auto; }
    ui-map-page .mp-count {
      display: flex; align-items: baseline; justify-content: space-between; flex-wrap: wrap; gap: 0.25rem 0.75rem;
      margin: 0 0 0.6rem; font-size: var(--ds-text-meta); color: var(--text-secondary);
    }
    ui-map-page .mp-count strong { color: var(--text-primary); font-weight: 700; }
    ui-map-page .mp-cards { list-style: none; margin: 0; padding: 0; display: flex; flex-direction: column; gap: 0.75rem; }
    ui-map-page .mp-pager { display: block; margin-top: var(--ds-space-lg); padding-top: 0.6rem; border-top: 1px solid var(--border-soft); }
    /* Further sections in the list column (department financials, schemes …). */
    ui-map-page .mp-section { display: block; margin-top: var(--ds-space-lg); }
  `],
})
export class MapPageComponent {
  readonly i18n = injectMapI18n();

  /** Desktop: one screen tall with only the list scrolling (default), or page scroll + sticky rail. */
  readonly viewport = input(true, { transform: booleanAttribute });
  /**
   * Inside a staff portal's padded, scrolling column: page scroll, no list
   * gutter, the rail a rounded card that sticks under the portal header.
   */
  readonly contained = input(false, { transform: booleanAttribute });
  readonly listLabel = input('');
  readonly mapLabel = input('');
  /** Mobile view (desktop always shows both). */
  readonly view = model<'list' | 'map'>('list');

  setView(v: unknown): void {
    if (v === 'list' || v === 'map') this.view.set(v);
  }

  /** Switch phones to the map (desktop: no-op — the rail is always visible). */
  showMap(): void {
    this.view.set('map');
  }
}
