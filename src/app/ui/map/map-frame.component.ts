import {
  ChangeDetectionStrategy,
  Component,
  Directive,
  ViewEncapsulation,
  booleanAttribute,
  computed,
  contentChild,
  inject,
  input,
  model,
} from '@angular/core';
import {
  LucideChevronDown,
  LucideChevronUp,
  LucideDynamicIcon,
  LucideInfo,
  LucideLayers,
  LucideMap,
  LucideMapPin,
  LucideMountain,
  LucideSatellite,
  LucideLandPlot,
  provideLucideIcons,
} from '@lucide/angular';
import { HlmButton } from '@spartan-ng/helm/button';
import { HlmToggleGroup, HlmToggleGroupItem } from '@spartan-ng/helm/toggle-group';
import { cartoTileUrl } from '../../core/maps/carto-basemap';
import { injectMapI18n } from './map.i18n';

/** What sits under the data. `outline` = no tiles: only Tamil Nadu's own
 *  boundary polygons on the canvas, so neighbouring states never show. */
export type MapBasemap = 'outline' | 'streets' | 'satellite' | 'terrain';

/** Legend mark shapes: dot = point marker, swatch = area fill, line = polyline,
 *  ring = hollow outline marker, dashed = approximate / dashed outline. */
export type MapLegendMark = 'dot' | 'swatch' | 'line' | 'ring' | 'dashed';

export interface MapLegendRow {
  /** Already-translated label. */
  label: string;
  /** Any CSS colour — `var(--token)` or a resolved token string. */
  color?: string;
  mark?: MapLegendMark;
  /** A one-character glyph inside the swatch (e.g. "~" for approximate). */
  glyph?: string;
}

export interface MapLegendGroup {
  /** Already-translated group heading. */
  title: string;
  rows: MapLegendRow[];
}

/** Bucketed legend rows for a sequential ramp (`colors[i]` ↔ `labels[i]`). */
export function rampLegend(colors: readonly string[], labels: readonly string[]): MapLegendRow[] {
  return labels.map((label, i) => ({ label, color: colors[i], mark: 'swatch' as const }));
}

const BASEMAP_META: Record<MapBasemap, { label: string; icon: string }> = {
  outline: { label: 'Outline', icon: 'land-plot' },
  streets: { label: 'Streets', icon: 'map' },
  satellite: { label: 'Satellite', icon: 'satellite' },
  terrain: { label: 'Terrain', icon: 'mountain' },
};

/** Marks the consumer's extra Layers-menu content (overlay toggles). */
@Directive({ selector: '[uiMapLayers]', host: { class: 'umap-layers-extra' } })
export class MapLayersDirective {}

/**
 * `ui-map-frame` — the one map chrome every public map shares, extracted from
 * the /issues board map. The consumer owns the Leaflet map (see `tn-map.ts`)
 * and projects its canvas element (`class="ui-map-canvas"`); the frame lays
 * the standard controls around it:
 *
 *   top-left     count pill ("112 on the map") — or a title pill / note
 *   top-right    "Layers" menu: basemap switch + the consumer's [uiMapLayers]
 *   bottom-left  collapsible "Legend" chip (legend API below)
 *   bottom-right home + zoom (Leaflet controls added by `createTnMap`) and
 *                the attribution
 *
 *   <ui-map-frame size="fill" flush [count]="n" [legend]="legend()" [(basemap)]="basemap">
 *     <div #canvas class="ui-map-canvas" role="img" [attr.aria-label]="…"></div>
 *     <div uiMapLayers>
 *       <div class="umap-switch" role="group" [attr.aria-label]="i18n.t('Overlays')">
 *         <button hlmToggle variant="segment" class="umap-btn" …>{{ i18n.t('Rivers') }}</button>
 *       </div>
 *     </div>
 *   </ui-map-frame>
 *
 * Basemap: `outline` (no tiles) is the default everywhere; `basemaps` lists
 * what the Layers menu offers. Streets need the CARTO key from the runtime
 * config and are hidden when it is absent. Colours are tokens only — light
 * and dark (`--map-canvas-bg`, `--map-control-*`, `--map-tooltip-*`).
 *
 * Sizes: `fill` (100% of a sized parent — the map-page rail), `section`
 * (a map inside a data page), `compact` (detail-page previews). `flush`
 * drops the card border/shadow and shows the page through the canvas (rails).
 */
@Component({
  selector: 'ui-map-frame',
  imports: [HlmButton, HlmToggleGroup, HlmToggleGroupItem, LucideDynamicIcon, LucideLayers, LucideInfo, LucideMapPin, LucideChevronDown, LucideChevronUp],
  providers: [provideLucideIcons(LucideMap, LucideSatellite, LucideMountain, LucideLandPlot)],
  encapsulation: ViewEncapsulation.None,
  changeDetection: ChangeDetectionStrategy.OnPush,
  host: {
    class: 'ui-map-frame',
    '[attr.data-size]': 'size()',
    '[class.umap-flush]': 'flush()',
  },
  template: `
    <div class="umap">
      <ng-content />

      @if (pill()) {
        <div class="umap-pill"><svg lucideMapPin class="umap-accent" aria-hidden="true"></svg><span class="umap-pill-main">{{ pill() }}</span>
          @if (pillHint()) { <span class="umap-pill-hint">{{ pillHint() }}</span> }
        </div>
      } @else if (count() !== null && count()! > 0) {
        <div class="umap-pill" role="status"><svg lucideMapPin class="umap-accent" aria-hidden="true"></svg>{{ count() }} {{ countLabel() || i18n.t('on the map') }}</div>
      } @else if (note()) {
        <div class="umap-pill umap-note" role="status">{{ note() }}</div>
      }

      @if (hasLayers()) {
        <div class="umap-tr">
          <button hlmBtn variant="outline" type="button" class="umap-layers-btn" [class.active]="layersOpen()"
            (click)="layersOpen.set(!layersOpen())" [attr.aria-expanded]="layersOpen()" [title]="i18n.t('Map layers & overlays')">
            <svg lucideLayers aria-hidden="true"></svg><span>{{ i18n.t('Layers') }}</span>
            @if (layersOpen()) { <svg lucideChevronUp class="umap-caret" aria-hidden="true"></svg> }
            @else { <svg lucideChevronDown class="umap-caret" aria-hidden="true"></svg> }
          </button>
          @if (layersOpen()) {
            @if (basemapOptions().length > 1) {
              <div hlmToggleGroup class="umap-switch" variant="segment" [spacing]="0.5" type="single" [nullable]="false"
                [value]="basemap()" (valueChange)="setBasemap($event)" [attr.aria-label]="i18n.t('Map background')">
                @for (b of basemapOptions(); track b.key) {
                  <button hlmToggleGroupItem type="button" class="umap-btn" [value]="b.key" [title]="i18n.t(b.label)">
                    <svg [lucideIcon]="b.icon" aria-hidden="true"></svg><span class="umap-btn-lbl">{{ i18n.t(b.label) }}</span>
                  </button>
                }
              </div>
            }
            <ng-content select="[uiMapLayers]" />
          }
        </div>
      }

      @if (legend().length) {
        <div class="umap-legend" [class.open]="legendOpen()">
          <button hlmBtn variant="ghost" type="button" class="umap-legend-head" (click)="legendOpen.set(!legendOpen())" [attr.aria-expanded]="legendOpen()">
            <svg lucideInfo class="umap-accent" aria-hidden="true"></svg> {{ i18n.t('Legend') }}
            @if (legendOpen()) { <svg lucideChevronDown class="umap-caret" aria-hidden="true"></svg> }
            @else { <svg lucideChevronUp class="umap-caret" aria-hidden="true"></svg> }
          </button>
          @if (legendOpen()) {
            <div class="umap-legend-body">
              @for (g of legend(); track g.title) {
                <p class="umap-legend-group">{{ g.title }}</p>
                @for (r of g.rows; track r.label) {
                  <span class="umap-legend-row">
                    <span class="umap-mark" [attr.data-mark]="r.mark || 'dot'" [style.--mk]="r.color || null">{{ r.glyph || '' }}</span>
                    {{ r.label }}
                  </span>
                }
              }
            </div>
          }
        </div>
      }

      <ng-content select="[uiMapOverlay]" />
    </div>
  `,
  styles: [`
    /* ── Dark-mode map tokens ──────────────────────────────────────────────
       The light terrain canvas, near-black tooltip / label ink and pale
       boundary greys kept the TN / district maps bright in dark mode. They are
       re-pointed here (not in theme-overrides.css) so the fix ships with the
       lazy map chunk and the initial stylesheet does not grow; every value is
       a var() onto an existing dark token — no new raw colours. Global
       (ViewEncapsulation.None) on purpose: tokenColor() reads :root. */
    :root[data-theme='dark'] {
      --terrain-canvas: color-mix(in srgb, var(--surface-page), var(--surface-card));
      --mapline-strong: var(--text-secondary);
      --mapline: var(--border-strong);
      --mapline-marker: var(--text-secondary);
      --mapline-faint: var(--border-default);
      --map-cat-stroke: var(--surface-page);
      --map-tooltip-text-primary: var(--text-primary);
      --map-tooltip-text-secondary: var(--text-secondary);
      --map-label-primary: var(--text-primary);
      --map-label-secondary: var(--text-secondary);
      --map-control-text: var(--text-secondary);
    }

    /* ── Frame + sizes ─────────────────────────────────────────────────── */
    ui-map-frame { display: block; position: relative; width: 100%; }
    ui-map-frame .umap {
      position: relative; width: 100%; height: 100%; overflow: hidden; isolation: isolate;
      border-radius: var(--ds-radius-lg); border: 1px solid var(--border-default); box-shadow: var(--shadow-lg);
      background: var(--map-canvas-bg);
    }
    ui-map-frame[data-size='fill'] { height: 100%; min-height: 300px; }
    ui-map-frame[data-size='section'] { height: clamp(22rem, 58vh, 34rem); }
    ui-map-frame[data-size='compact'] { height: 340px; min-height: 240px; }
    ui-map-frame.umap-flush .umap { border: 0; border-radius: 0; box-shadow: none; background: transparent; }
    ui-map-frame .ui-map-canvas { position: absolute; inset: 0; }
    ui-map-frame .leaflet-container { font: inherit; background: var(--map-canvas-bg); outline: none; }
    ui-map-frame.umap-flush .leaflet-container { background: transparent; }
    ui-map-frame .leaflet-interactive { cursor: pointer; }
    ui-map-frame svg { display: inline-block; vertical-align: middle; }

    /* ── Leaflet controls: home + zoom bottom-right, attribution ───────── */
    ui-map-frame .leaflet-control-zoom, ui-map-frame .umap-home { border: none !important; box-shadow: var(--shadow-sm); }
    ui-map-frame .umap-home { margin-bottom: 0.4rem !important; }
    ui-map-frame .leaflet-bar a {
      display: grid; place-items: center;
      border-radius: var(--ds-radius-sm) !important; color: var(--map-control-text);
      border: 1px solid var(--map-control-border); background: var(--map-control-bg);
    }
    ui-map-frame .leaflet-bar a:hover { background: var(--map-control-hover-bg); color: var(--map-control-text); }
    ui-map-frame .leaflet-bar a.leaflet-disabled { opacity: 0.45; background: var(--map-control-bg); }
    ui-map-frame .umap-home a svg { display: block; }
    /* .leaflet-container prefix: out-ranks Leaflet's own translucent-white attribution box. */
    ui-map-frame .leaflet-container .leaflet-control-attribution {
      background: var(--map-control-bg); color: var(--map-control-text); border-radius: var(--ds-radius-sm) 0 0 0;
    }
    ui-map-frame .leaflet-control-attribution a { color: var(--text-brand); }

    /* ── Tooltips + popups (white floating card; dark surfaces in dark) ── */
    ui-map-frame .leaflet-tooltip {
      background: var(--map-tooltip-bg); border: 1px solid var(--map-tooltip-border);
      color: var(--map-tooltip-text-primary); box-shadow: var(--shadow-tooltip);
      font: inherit; font-size: var(--ds-text-meta); font-weight: 600; border-radius: var(--ds-radius-sm);
    }
    ui-map-frame .leaflet-tooltip small, ui-map-frame .leaflet-tooltip .tip-c { font-weight: 400; color: var(--map-tooltip-text-secondary); }
    ui-map-frame .leaflet-tooltip small { display: block; }
    ui-map-frame .leaflet-tooltip .tip-x { color: var(--status-critical-fg); font-weight: 700; }
    ui-map-frame .leaflet-tooltip-top::before { border-top-color: var(--map-tooltip-border); }
    ui-map-frame .leaflet-tooltip-bottom::before { border-bottom-color: var(--map-tooltip-border); }
    ui-map-frame .leaflet-tooltip-left::before { border-left-color: var(--map-tooltip-border); }
    ui-map-frame .leaflet-tooltip-right::before { border-right-color: var(--map-tooltip-border); }
    ui-map-frame .leaflet-popup-content-wrapper, ui-map-frame .leaflet-popup-tip {
      background: var(--map-tooltip-bg); color: var(--map-tooltip-text-primary); box-shadow: var(--shadow-dropdown);
    }
    ui-map-frame .leaflet-popup-content-wrapper { border-radius: var(--ds-radius-lg); }
    /* Permanent place labels (district names) — no card, haloed ink. */
    ui-map-frame .leaflet-tooltip.umap-label {
      background: transparent; border: 0; box-shadow: none; padding: 0;
      color: var(--map-label-secondary); font-size: var(--ds-text-micro); font-weight: 700;
      letter-spacing: 0.05em; text-transform: uppercase; pointer-events: none;
      text-shadow: 0 1px 2px var(--surface-page), 0 -1px 2px var(--surface-page), 1px 0 2px var(--surface-page), -1px 0 2px var(--surface-page);
    }
    ui-map-frame .leaflet-tooltip.umap-label::before { display: none; }

    /* Numbered pins (the stops of a trip). */
    ui-map-frame .umap-num {
      display: grid; place-items: center; border-radius: var(--ds-radius-pill); border: 2px solid var(--map-pin-stroke);
      background: var(--brand-fill); color: var(--text-inverse); box-shadow: var(--ds-shadow-xs);
      font-size: var(--ds-text-micro); font-weight: 700; line-height: 1;
    }
    ui-map-frame .umap-num.active { font-size: var(--ds-text-meta); box-shadow: 0 0 0 4px var(--brand-soft), var(--ds-shadow-md); }

    /* ── Overlay chrome (count pill · Layers · Legend) ─────────────────── */
    ui-map-frame .umap-accent { color: var(--brand); width: 14px; height: 14px; flex-shrink: 0; }
    ui-map-frame .umap-caret { color: var(--text-muted); width: 14px; height: 14px; }
    ui-map-frame .umap-pill {
      position: absolute; left: 0.85rem; top: 0.85rem; z-index: 700; max-width: calc(100% - 9rem);
      display: inline-flex; align-items: center; gap: 0.35rem; flex-wrap: wrap;
      font-size: var(--ds-text-meta); font-weight: 650; color: var(--text-primary);
      background: var(--map-control-bg); padding: 0.34rem 0.7rem; border-radius: var(--ds-radius-pill);
      box-shadow: var(--shadow-sm); border: 1px solid var(--map-control-border);
    }
    ui-map-frame .umap-pill-hint { font-weight: 400; color: var(--text-secondary); }
    ui-map-frame .umap-note { font-weight: 500; color: var(--text-secondary); }

    ui-map-frame .umap-tr {
      position: absolute; right: 0.85rem; top: 0.85rem; z-index: 710; max-width: calc(100% - 1.7rem);
      display: flex; flex-direction: column; gap: 0.4rem; align-items: flex-end;
    }
    ui-map-frame .umap-layers-btn {
      height: auto; gap: 0.35rem; font-size: var(--ds-text-tagline); font-weight: 650; line-height: inherit; color: var(--text-primary);
      background: var(--map-control-bg); border: 1px solid var(--map-control-border); border-radius: var(--ds-radius-pill);
      padding: 0.34rem 0.75rem; box-shadow: var(--shadow-sm);
    }
    ui-map-frame .umap-layers-btn svg { width: 14px; height: 14px; }
    ui-map-frame .umap-layers-btn:hover { background: var(--surface-hover); color: var(--text-primary); }
    ui-map-frame .umap-layers-btn.active { color: var(--text-brand); border-color: var(--border-brand); }
    ui-map-frame .umap-layers-extra { display: contents; }
    ui-map-frame .umap-switch {
      display: inline-flex; align-items: center; flex-wrap: wrap; justify-content: flex-end; gap: 0.15rem; background: var(--map-control-bg);
      border: 1px solid var(--map-control-border); border-radius: var(--ds-radius-pill); padding: 0.2rem 0.3rem; box-shadow: var(--shadow-sm);
    }
    ui-map-frame .umap-switch-lbl {
      font-size: var(--ds-text-micro); font-weight: 700; color: var(--text-muted); text-transform: uppercase;
      letter-spacing: 0.04em; margin: 0 0.15rem 0 0.35rem;
    }
    /* helm toggle / toggle-group items (variant "segment") — compact pill geometry. */
    ui-map-frame .umap-btn {
      height: auto; min-width: 0; border: 0; padding: 0.22rem 0.55rem; border-radius: var(--ds-radius-pill);
      font-size: var(--ds-text-tagline); font-weight: 650; line-height: inherit; white-space: nowrap; gap: 0.3rem;
    }
    ui-map-frame .umap-btn svg { width: 14px; height: 14px; }
    ui-map-frame .umap-hint {
      margin: 0; max-width: 16rem; font-size: var(--ds-text-micro); color: var(--text-secondary); text-align: right;
      background: var(--map-control-bg); border: 1px solid var(--map-control-border); border-radius: var(--ds-radius-md);
      padding: 0.3rem 0.55rem; box-shadow: var(--shadow-sm);
    }
    @media (max-width: 560px) { ui-map-frame .umap-btn-lbl { display: none; } }

    ui-map-frame .umap-legend {
      position: absolute; left: 0.85rem; bottom: 0.85rem; z-index: 700; max-width: min(220px, calc(100% - 5rem));
      background: var(--map-control-bg); border: 1px solid var(--map-control-border); border-radius: var(--ds-radius-md);
      box-shadow: var(--shadow-sm); overflow: hidden;
    }
    ui-map-frame .umap-legend-head {
      display: flex; justify-content: flex-start; height: auto; gap: 0.35rem; width: 100%; background: none; border: none; border-radius: 0;
      font-size: var(--ds-text-tagline); font-weight: 700; line-height: inherit; color: var(--text-primary); padding: 0.45rem 0.65rem;
    }
    ui-map-frame .umap-legend-head .umap-caret { margin-left: auto; }
    ui-map-frame .umap-legend-body { padding: 0 0.65rem 0.55rem; display: flex; flex-direction: column; gap: 0.28rem; max-height: 16rem; overflow-y: auto; }
    ui-map-frame .umap-legend-group {
      margin: 0.3rem 0 0.1rem; font-size: var(--ds-text-micro); font-weight: 700; text-transform: uppercase;
      letter-spacing: 0.05em; color: var(--text-muted);
    }
    ui-map-frame .umap-legend-row { display: flex; align-items: center; gap: 0.45rem; font-size: var(--ds-text-tagline); color: var(--text-secondary); }
    ui-map-frame .umap-mark {
      flex-shrink: 0; display: grid; place-items: center; width: 11px; height: 11px; border-radius: var(--ds-radius-pill);
      background: var(--mk, var(--map-cat-dim)); border: 1.5px solid var(--map-pin-stroke); box-shadow: 0 0 0 1px var(--border-default);
      font-size: var(--ds-text-micro); font-weight: 800; color: var(--text-inverse); line-height: 1;
    }
    ui-map-frame .umap-mark[data-mark='swatch'] { width: 16px; height: 16px; border-radius: calc(var(--ds-radius-sm) * 0.6); border-color: var(--map-cat-stroke); }
    ui-map-frame .umap-mark[data-mark='line'] { width: 16px; height: 3px; border: 0; box-shadow: none; }
    ui-map-frame .umap-mark[data-mark='ring'] { background: transparent; border: 2px solid var(--mk, var(--border-strong)); box-shadow: none; }
    ui-map-frame .umap-mark[data-mark='dashed'] { width: 16px; height: 16px; border-radius: calc(var(--ds-radius-sm) * 0.6); border: 1.5px dashed var(--mk, var(--border-strong)); background: transparent; box-shadow: none; color: var(--text-secondary); }
  `],
})
export class MapFrameComponent {
  readonly i18n = injectMapI18n();

  /** Mapped-item count for the top-left pill (null or 0 → `note`, if any). */
  readonly count = input<number | null>(null);
  /** Pill suffix after the count (translated). Default "on the map". */
  readonly countLabel = input('');
  /** Shown in the pill slot when nothing is mapped (translated). */
  readonly note = input('');
  /** Free-text pill instead of a count — e.g. the revenue map's drill title. */
  readonly pill = input('');
  readonly pillHint = input('');

  readonly legend = input<readonly MapLegendGroup[]>([]);
  readonly legendOpen = model(false);
  readonly layersOpen = model(false);

  /** Basemaps the Layers menu offers (streets drop out without a CARTO key). */
  readonly basemaps = input<readonly MapBasemap[]>(['outline', 'streets']);
  readonly basemap = model<MapBasemap>('outline');

  readonly size = input<'fill' | 'section' | 'compact'>('section');
  readonly flush = input(false, { transform: booleanAttribute });
  /** Force the Layers button even with no basemap choice / extra layers. */
  readonly layersMenu = input(false, { transform: booleanAttribute });

  private readonly layersExtra = contentChild(MapLayersDirective);

  readonly basemapOptions = computed(() => {
    const streets = typeof window !== 'undefined' && cartoTileUrl() !== null;
    return this.basemaps()
      .filter((b) => b !== 'streets' || streets)
      .map((key) => ({ key, ...BASEMAP_META[key] }));
  });

  readonly hasLayers = computed(() => this.layersMenu() || this.basemapOptions().length > 1 || !!this.layersExtra());

  setBasemap(v: unknown): void {
    if (v === 'outline' || v === 'streets' || v === 'satellite' || v === 'terrain') this.basemap.set(v);
  }
}
