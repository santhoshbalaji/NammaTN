import { HttpClient } from '@angular/common/http';
import {
  AfterViewInit,
  Component,
  ElementRef,
  NgZone,
  OnDestroy,
  ViewEncapsulation,
  computed,
  effect,
  inject,
  input,
  output,
  signal,
  untracked,
  viewChild,
  ChangeDetectionStrategy
} from '@angular/core';
import { LucideBuilding2 } from '@lucide/angular';
import * as L from 'leaflet';
import { buttonVariants } from '@spartan-ng/helm/button';
import { HlmSpinner } from '@spartan-ng/helm/spinner';
import { HlmToggle } from '@spartan-ng/helm/toggle';
import { HlmToggleGroup, HlmToggleGroupItem } from '@spartan-ng/helm/toggle-group';
import { environment } from '../../../environments/environment';
import { Router } from '@angular/router';
import { MapFrameComponent, MapLayersDirective, type MapBasemap, type MapLegendGroup, type MapLegendRow } from '../../ui/map/map-frame.component';
import { addHomeControl, swapBasemap } from '../../ui/map/tn-map';
import { ThemeService } from '../../core/theme/theme.service';
import { tokenColor, tokenColors } from '../../core/theme/token-color';
import { issueCategoryStyle } from '../../core/issues/issue-category-style';
import { IssuePoint, LeaderboardRow, LeaderboardScope, displayStatusMeta } from '../../core/issues/issue.models';
import { IssueService } from '../../core/issues/issue.service';
import { OfficeService } from '../../core/offices/office.service';
import { Office } from '../../core/offices/office.models';
import { DistrictsService } from '../../core/districts/districts.service';
import { JurisdictionService } from '../../core/jurisdiction/jurisdiction.service';
import { HotspotCell, MapLineLayer, MapOverlay, MapOverlayPoint, WardGeoFeature } from '../../shared/portal-geo/portal-geo.models';
import { injectMapI18n } from '../../ui/map/map.i18n';

/** Selectable boundary base layer on the issues map. */
type MapLayer = 'ac' | 'district' | 'taluk';
/** Boundary shading mode — civic-pulse metrics plus the political (party) view. */
type PulseMetric = 'none' | 'open' | 'total' | 'resolution' | 'party';

interface Size { w: number; h: number; }


// Civic-pulse colour ramps. Resolved through the runtime token bridge so the
// choropleth tracks design-tokens.css (Leaflet setStyle needs literal strings).
// Issue load → crimson-sequential choropleth scale (light → deep red); resolution
// rate (low→high = bad→good) → diverging red→green scale.
// Resolved at use time (not module load) so a light/dark switch, which clears
// the token cache, recolours the next paint.
const loadRamp = (): string[] => tokenColors(['--map-fill-1', '--map-fill-2', '--map-fill-3', '--map-fill-4', '--map-fill-5']);
const RATE_RAMP = tokenColors(['--red-600', '--orange-600', '--amber-600', '--civic-500', '--status-green-700']);
const pulseNoData = (): string => tokenColor('--map-fill-empty');

/** Bucketed colour for an issue-count metric (more issues → deeper red). */
function loadColor(v: number): string {
  if (v <= 0) return tokenColor('--map-fill-empty');
  if (v <= 2) return loadRamp()[0];
  if (v <= 5) return loadRamp()[1];
  if (v <= 10) return loadRamp()[2];
  if (v <= 20) return loadRamp()[3];
  return loadRamp()[4];
}
/** Bucketed colour for a resolution percentage (higher → greener). */
function rateColor(pct: number): string {
  if (pct < 20) return RATE_RAMP[0];
  if (pct < 40) return RATE_RAMP[1];
  if (pct < 60) return RATE_RAMP[2];
  if (pct < 80) return RATE_RAMP[3];
  return RATE_RAMP[4];
}
function normName(s: string): string { return s.toLowerCase().replace(/[^a-z]/g, ''); }

/** Graduated marker radius for a hotspot cell — bigger cell → bigger circle, clamped. */
function hotspotRadius(total: number): number {
  return Math.min(40, Math.max(8, 8 + Math.sqrt(Math.max(0, total)) * 3));
}
/** Hotspot fill colour keyed on the cell's open share (open/total) — reuses the
 *  same crimson load ramp as the boundary choropleth so the map's colour language
 *  for "issue load" stays consistent everywhere. */
function hotspotColor(cell: HotspotCell): string {
  if (!cell.total) return pulseNoData();
  const share = cell.open / cell.total;
  if (share <= 0) return pulseNoData();
  if (share <= 0.25) return loadRamp()[0];
  if (share <= 0.5) return loadRamp()[1];
  if (share <= 0.75) return loadRamp()[2];
  if (share < 1) return loadRamp()[3];
  return loadRamp()[4];
}

// Tamil Nadu viewport — the map is locked here so it always reads as a TN map.
const TN_CENTER: L.LatLngExpression = [11.05, 78.5];
const TN_BOUNDS = L.latLngBounds([7.9, 76.0], [13.7, 80.6]);

const PIN_SVG =
  '<svg viewBox="0 0 24 24" width="22" height="22" fill="none" stroke="currentColor" stroke-width="2" ' +
  'stroke-linecap="round" stroke-linejoin="round"><path d="M20 10c0 6-8 12-8 12s-8-6-8-12a8 8 0 0 1 16 0Z"/>' +
  '<circle cx="12" cy="10" r="3"/></svg>';

const esc = (v: unknown): string =>
  String(v ?? '').replace(/[&<>"']/g, (c) => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;' }[c]!));

// Government-facility marker colours by office level (mirrors the jurisdiction
// map). Resolved through the token bridge — Leaflet circleMarker fillColor needs
// literal strings — onto the warm-system --map-marker-* office scale.
const OFFICE_COLORS: Record<string, string> = {
  collectorate: tokenColor('--map-marker-collectorate'),
  department: tokenColor('--map-marker-department'),
  rdo: tokenColor('--map-marker-taluk-office'),
  taluk: tokenColor('--map-marker-vao')
};
const OFFICE_LABELS: Record<string, string> = {
  collectorate: 'Collectorate', department: 'Department HQ', rdo: 'Revenue divisional office', taluk: 'Tahsildar office'
};

// Party fill colours for the political view (matched on alpha-only normalised
// name) — the --party-* tokens in maps-design-tokens.css (external party
// colours, a data exception), resolved via the token bridge for Leaflet.
const PARTY_TOKENS: Record<string, string> = {
  dmk: '--party-dmk', aiadmk: '--party-aiadmk', admk: '--party-aiadmk', bjp: '--party-bjp', inc: '--party-inc',
  congress: '--party-inc', tvk: '--party-tvk', pmk: '--party-pmk', vck: '--party-vck', ntk: '--party-ntk',
  cpi: '--party-cpi', cpim: '--party-cpim', mdmk: '--party-mdmk', dmdk: '--party-dmdk', ind: '--party-ind',
  independent: '--party-ind'
};
function partyColor(party?: string): string {
  // Missing / unknown parties use the neutral dim token.
  const t = party ? PARTY_TOKENS[party.toLowerCase().replace(/[^a-z]/g, '')] : undefined;
  return tokenColor(t ?? '--map-cat-dim');
}

/** Create an element with a class (Leaflet popups / divIcons are built as DOM,
 *  not HTML strings, so dynamic colours go through CSSOM — no inline style attributes). */
function el<K extends keyof HTMLElementTagNameMap>(tag: K, cls = '', text?: string): HTMLElementTagNameMap[K] {
  const n = document.createElement(tag);
  if (cls) n.className = cls;
  if (text !== undefined) n.textContent = text;
  return n;
}

/** A helm button (spartan `buttonVariants` recipe) for Leaflet popup DOM,
 *  which Angular does not render; `cls` adds the popup-specific geometry. */
function popupButton(cls: string, variant: 'default' | 'link', label: string): HTMLButtonElement {
  const b = el('button', `${buttonVariants({ variant, size: 'xs' })} ${cls}`, label);
  b.type = 'button';
  return b;
}

/**
 * Interactive Leaflet map of geotagged citizen issues across Tamil Nadu.
 *
 * Built on a real tile basemap (clean by default, with satellite/terrain on
 * demand) so the map is grounded in actual geography. Administrative boundaries
 * (assembly constituency / district / taluk) are drawn on top as a switchable
 * GeoJSON layer, and issues are rendered as square photo tiles that grid-cluster
 * when they overlap. Markers are anonymous — reporter identity is never shown.
 *
 * The public API (points / compact / fluid / selectPoint) is unchanged from the
 * previous d3-geo version so the list, detail and landing usages need no edits.
 *
 * `overlays` and `hotspots` are additive, portal-only inputs (default `null`):
 * when unset they are a strict no-op — no extra layers, controls or legend rows
 * are created — so every existing consumer (citizen issues board, issue detail,
 * landing, district detail, /embed/map, the shared issue-queue, health-portal-issues)
 * renders exactly as before.
 */
@Component({
  selector: 'app-issues-map',
  imports: [MapFrameComponent, MapLayersDirective, HlmSpinner, HlmToggle, HlmToggleGroup, HlmToggleGroupItem, LucideBuilding2],
  encapsulation: ViewEncapsulation.None,
  template: `
    <!-- The shared map frame (ui-map-frame): count pill top-left, Layers top-right,
         Legend bottom-left, home + zoom bottom-right — the same chrome every map uses. -->
    <ui-map-frame [size]="frameSize()" [flush]="bare()" [count]="mappedCount()" [countLabel]="i18n.t('on the map')"
      [note]="i18n.t('No geotagged issues here yet — located reports appear as photo tiles.')"
      [legend]="legendGroups()" [(legendOpen)]="legendOpen" [(layersOpen)]="controlsOpen"
      [basemaps]="basemapChoices()" [basemap]="basemap()" (basemapChange)="setBasemap($event)">
      <div #mapEl class="ui-map-canvas" role="img" [attr.aria-label]="i18n.t('Map of reported issues across Tamil Nadu')"></div>

      <div uiMapLayers>
        <!-- Statewide boundary/shade controls are meaningless on a single-seat
             portal map (there's nothing else to switch to or rank against). -->
        @if (!focusAcNumber() && !compact()) {
          <div hlmToggleGroup class="umap-switch" variant="segment" [spacing]="0.5" type="single" [nullable]="false"
            [value]="baseLayer()" (valueChange)="setBaseLayer($any($event))" [attr.aria-label]="i18n.t('Boundary layer')">
            <span class="umap-switch-lbl">{{ i18n.t('Boundary') }}</span>
            @for (opt of layerOptions; track opt.key) {
              <button hlmToggleGroupItem type="button" class="umap-btn" [value]="opt.key">{{ i18n.t(opt.label) }}</button>
            }
            @if (layerLoading()) { <hlm-spinner class="imap-spin" /> }
          </div>
          @if (baseLayer() !== 'taluk') {
            <div hlmToggleGroup class="umap-switch" variant="segment" [spacing]="0.5" type="single" [nullable]="false"
              [value]="pulseMetric()" (valueChange)="setPulseMetric($any($event))" [attr.aria-label]="i18n.t('Boundary shading')">
              <span class="umap-switch-lbl">{{ i18n.t('Shade') }}</span>
              @for (m of shadeOptions(); track m.key) {
                <button hlmToggleGroupItem type="button" class="umap-btn" [value]="m.key">{{ i18n.t(m.label) }}</button>
              }
              @if (pulseLoading()) { <hlm-spinner class="imap-spin" /> }
            </div>
          }
        }
        @if (!compact()) {
          <!-- On/off layers: helm toggles (aria-pressed), each flips its own layer. -->
          <div class="umap-switch" role="group" [attr.aria-label]="i18n.t('Overlays')">
            <button hlmToggle variant="segment" type="button" class="umap-btn" [state]="showLabels() ? 'on' : 'off'" (click)="toggleLabels()">{{ i18n.t('Labels') }}</button>
            <!-- The statewide offices layer is redundant (and out-of-seat) once a
                 portal supplies its own seat-clipped "Govt. offices" overlay. -->
            @if (!overlayReportable()) {
              <button hlmToggle variant="segment" type="button" class="umap-btn" [state]="showOffices() ? 'on' : 'off'" (click)="toggleOffices()" [title]="i18n.t('Government offices')">
                <svg lucideBuilding2 aria-hidden="true"></svg><span class="umap-btn-lbl">{{ i18n.t('Offices') }}</span>
              </button>
              @if (officeLoading()) { <hlm-spinner class="imap-spin" /> }
            }
          </div>
        }
        <!-- Portal-only: facility overlays + issue-density hotspots. Rendered
             only when a host portal actually supplies them. -->
        @if (overlays(); as ovs) {
          @if (ovs.length) {
            <div class="umap-switch" role="group" [attr.aria-label]="i18n.t('Facility overlays')">
              @for (ov of ovs; track ov.key) {
                <button hlmToggle variant="segment" type="button" class="umap-btn" [state]="isOverlayActive(ov.key) ? 'on' : 'off'"
                  (click)="toggleOverlay(ov.key)">{{ i18n.t(ov.label) }}</button>
              }
            </div>
          }
        }
        @if (lineLayers(); as lls) {
          @if (lls.length) {
            <div class="umap-switch" role="group" [attr.aria-label]="i18n.t('Line layers')">
              @for (ll of lls; track ll.key) {
                <button hlmToggle variant="segment" type="button" class="umap-btn" [state]="isLineLayerActive(ll.key) ? 'on' : 'off'"
                  (click)="toggleLineLayer(ll.key)">{{ i18n.t(ll.label) }}</button>
              }
            </div>
          }
        }
        @if (hotspots()) {
          <div class="umap-switch" role="group" [attr.aria-label]="i18n.t('Hotspots')">
            <button hlmToggle variant="segment" type="button" class="umap-btn" [state]="showHotspots() ? 'on' : 'off'" (click)="toggleHotspots()">{{ i18n.t('Hotspots') }}</button>
          </div>
        }
        @if (wardChoropleth()) {
          <div class="umap-switch" role="group" [attr.aria-label]="i18n.t('Wards')">
            <button hlmToggle variant="segment" type="button" class="umap-btn" [state]="showWards() ? 'on' : 'off'" (click)="toggleWards()">{{ i18n.t('Wards') }}</button>
          </div>
        }
      </div>
    </ui-map-frame>
  `,
  changeDetection: ChangeDetectionStrategy.Eager,
  styles: [
    `
      /* The frame (ui-map-frame) owns the shell, controls, legend and Leaflet
         chrome; only the issue-specific marker / popup styles live here. */
      app-issues-map { display: block; width: 100%; }
      app-issues-map:has(ui-map-frame[data-size='fill']) { height: 100%; }
      /* Stacked (non-desktop) layouts give a fluid map's column no height. */
      @media (max-width: 1023px) {
        app-issues-map ui-map-frame[data-size='fill'] { height: 70vh; }
      }
      app-issues-map .imap-spin { color: var(--brand); margin-right: 0.2rem; font-size: 0.875rem; display: inline-flex; }

      /* ── Issue tiles (Leaflet divIcons — global so they reach generated DOM) ── */
      .leaflet-marker-icon.tile-icon { background: transparent; border: none; }
      .leaflet-marker-icon.tile-icon:hover { z-index: 1000 !important; }
      /* Marker size is driven by --tile (set per-marker from the zoom level), so
         pins shrink to small dots on the state overview and grow as you zoom in.
         Every dependent dimension is expressed relative to --tile. */
      .tile {
        --tile: 52px;
        width: var(--tile); height: var(--tile);
        border: max(1.5px, calc(var(--tile) * 0.04)) solid var(--map-pin-stroke);
        border-radius: calc(var(--tile) * 0.27);
        background: var(--surface-sand); overflow: hidden; cursor: pointer;
        box-shadow: var(--shadow-md);
        transition: transform 0.13s ease, box-shadow 0.13s ease; position: relative;
      }
      .tile-icon:hover .tile { transform: scale(1.14); box-shadow: var(--shadow-lg); z-index: 1000; }
      .tile .tile-photo { width: 100%; height: 100%; object-fit: cover; display: block; }
      .tile .tile-fallback { width: 100%; height: 100%; display: grid; place-items: center; }
      .tile .tile-fallback svg { width: 55%; height: 55%; }
      .tile .status-dot {
        position: absolute; right: -3px; top: -3px;
        width: max(9px, calc(var(--tile) * 0.24)); height: max(9px, calc(var(--tile) * 0.24));
        border-radius: var(--ds-radius-pill); border: 2px solid var(--map-pin-stroke);
      }
      .tile.is-approx { border-style: dashed; border-color: var(--border-strong); opacity: 0.93; box-shadow: var(--shadow-sm); }
      .tile .approx-badge {
        position: absolute; left: -4px; bottom: -4px; width: 16px; height: 16px; border-radius: var(--ds-radius-pill);
        background: var(--stone-600); color: var(--text-inverse); border: 2px solid var(--map-pin-stroke); display: grid; place-items: center;
        font-size: var(--ds-text-micro); font-weight: 800; line-height: 1;
      }
      /* Hide the tiny approx "~" badge on small (zoomed-out) tiles — no room. */
      .tile.is-small .approx-badge { display: none; }
      .tile.cluster .cluster-veil { position: absolute; inset: 0; background: var(--surface-backdrop); }
      .tile.cluster .cluster-count {
        position: absolute; inset: 0; display: grid; place-items: center; color: var(--text-inverse);
        font-weight: 800; font-size: clamp(0.62rem, calc(var(--tile) * 0.36), 1rem); line-height: 1;
        text-shadow: 0 1px 3px var(--surface-backdrop);
      }

      /* ── Issue popup (Leaflet popup — global) ──────────────────────────────── */
      .issue-pop .leaflet-popup-content-wrapper { border-radius: var(--ds-radius-lg); padding: 0; overflow: hidden; background: var(--map-tooltip-bg); box-shadow: var(--shadow-dropdown); }
      .issue-pop .leaflet-popup-content { margin: 0; width: 230px !important; }
      .issue-pop .leaflet-popup-tip { background: var(--map-tooltip-bg); box-shadow: var(--shadow-dropdown); }
      .ip-photo { width: 100%; height: 120px; object-fit: cover; display: block; }
      .ip-photo.fallback { display: grid; place-items: center; }
      .ip-body { padding: 0.7rem 0.8rem 0.85rem; }
      .ip-badge { display: inline-block; color: var(--text-inverse); font-size: var(--ds-text-micro); font-weight: 700; padding: 0.1rem 0.5rem; border-radius: var(--ds-radius-pill); }
      .ip-title { margin: 0.4rem 0 0.3rem; font-size: var(--ds-text-body); font-weight: 650; color: var(--map-tooltip-text-primary); line-height: 1.3; }
      .ip-meta { display: flex; flex-wrap: wrap; gap: 0.5rem; margin: 0 0 0.55rem; font-size: var(--ds-text-tagline); color: var(--map-tooltip-text-secondary); }
      .ip-approx { font-size: var(--ds-text-micro); font-weight: 400; color: var(--map-tooltip-text-secondary); background: var(--surface-muted); border-radius: var(--ds-radius-sm); padding: 0.35rem 0.5rem; margin: 0 0 0.5rem; line-height: 1.35; }
      /* helm link button (popupButton) — popup geometry. */
      .ip-link { height: auto; border: none; background: none; padding: 0; color: var(--brand); font-weight: 650; font-size: var(--ds-text-meta); }
      .ip-link:hover { text-decoration: underline; }
      .ip-out { color: var(--brand); font-weight: 600; font-size: var(--ds-text-meta); text-decoration: none; }
      .ip-out:hover { text-decoration: underline; }

      /* Boundary hover tooltip — white floating card */
      .imap-tip { font: inherit; font-size: var(--ds-text-meta); font-weight: 600; color: var(--map-tooltip-text-primary); border-radius: var(--ds-radius-sm); }
      .imap-tip small { display: block; font-weight: 400; color: var(--map-tooltip-text-secondary); }
      .imap-facility-icon { background: transparent; border: none; }
      /* Sized to stay readable next to the much larger issue photo-tiles: a solid
         token-coloured disc with a white ring so it reads as a deliberate marker. */
      .imap-facility-dot { box-sizing: border-box; display: block; width: 22px; height: 22px; border-radius: 50%; border: 3px solid var(--map-pin-stroke); box-shadow: var(--shadow-md); cursor: pointer; transition: transform 0.1s; }
      .imap-facility-dot:hover { transform: scale(1.2); }
      /* Own popup chrome — the issue popup's class zeroes the content padding
         (it supplies its own .ip-body) and pins width:230px !important, which
         left this card's text flush to the edges and under the close button. */
      .imap-fac-popup .leaflet-popup-content-wrapper { border-radius: var(--ds-radius-lg); background: var(--map-tooltip-bg); box-shadow: var(--shadow-dropdown); }
      .imap-fac-popup .leaflet-popup-content { margin: 0.65rem 0.8rem 0.75rem; }
      .imap-fac-popup .leaflet-popup-tip { background: var(--map-tooltip-bg); box-shadow: var(--shadow-dropdown); }
      .imap-fac-pop { display: flex; flex-direction: column; gap: 0.15rem; }
      /* padding-right keeps a long name clear of the popup's close button */
      .imap-fac-pop strong { padding-right: 1rem; font-size: var(--ds-text-body); font-weight: 650; line-height: 1.3; color: var(--map-tooltip-text-primary); white-space: normal; overflow-wrap: anywhere; }
      .imap-fac-pop span { font-size: var(--ds-text-micro); font-weight: 400; color: var(--map-tooltip-text-secondary); }
      /* helm default button (popupButton) in the civic CTA colours. */
      .imap-fac-report { height: auto; margin-top: 0.5rem; align-self: flex-start; background: var(--civic); color: var(--civic-fg); border: none; border-radius: var(--ds-radius-sm); padding: 0.35rem 0.7rem; font-weight: 700; font-size: var(--ds-text-meta); line-height: 1.2; }
      .imap-fac-report:hover { background: var(--civic-hover); }
      .imap-label-icon { background: transparent; border: none; white-space: nowrap; }
      .imap-label { display: inline-block; transform: translate(-50%, -50%); font-size: var(--ds-text-micro); font-weight: 650; color: var(--map-label-primary); text-shadow: 0 1px 2px var(--surface-card), 0 0 3px var(--surface-card), 1px 0 2px var(--surface-card), -1px 0 2px var(--surface-card); }

    `
  ]
})
export class IssuesMapComponent implements AfterViewInit, OnDestroy {
  private readonly http = inject(HttpClient);
  private readonly issuesApi = inject(IssueService);
  private readonly officeApi = inject(OfficeService);
  private readonly districtsApi = inject(DistrictsService);
  private readonly jurisdictionApi = inject(JurisdictionService);
  private readonly router = inject(Router);
  readonly i18n = injectMapI18n();
  private readonly zone = inject(NgZone);
  private readonly theme = inject(ThemeService);
  private readonly mapEl = viewChild.required<ElementRef<HTMLDivElement>>('mapEl');

  readonly points = input<IssuePoint[]>([]);
  /** Smaller fixed height for embedded previews (issue detail, landing). */
  readonly compact = input(false);
  /** Fills the parent container's height instead of the fixed 72vh default. */
  readonly fluid = input(false);
  /** Zoom-to-fit the supplied points once (for scoped embeds like a district mini-map). */
  readonly focus = input(false);
  /**
   * Frame the map to ONE assembly constituency (by ECI ac_number) instead of all
   * of Tamil Nadu — the constituency-portal board passes its tenant AC so the
   * "TN heatmap" becomes a map of that seat: only its boundary loads (via
   * ?acNumber=), the view fits to it, and panning is bounded to it.
   */
  readonly focusAcNumber = input<number | null>(null);
  /**
   * Welcome-map look: draw ONLY Tamil Nadu (its boundary polygons + issue pins)
   * with NO tile basemap, so there are no neighbouring states — the state shape
   * floats on the page background exactly like the /welcome hero map. The board
   * (/issues) turns this on; every other embed keeps its street/satellite tiles.
   */
  readonly bare = input(false);
  /**
   * Initial civic-pulse choropleth applied on load (default 'none'). The board
   * passes 'open' so the bare TN shape reads as a live issue-density heatmap
   * rather than a hollow outline — constituencies fill with the crimson load
   * ramp. Users can still change or clear it from the Shade control.
   */
  readonly shade = input<PulseMetric>('none');
  readonly selectPoint = output<number>();

  /** Portal-only facility overlays (hospitals / police stations / offices, …).
   *  `null` (the default) renders nothing — every existing consumer is unaffected. */
  readonly overlays = input<MapOverlay[] | null>(null);
  /** Overlay keys switched on at first render (e.g. `['offices']`). Empty (the
   *  default) leaves every layer off until the user toggles it. */
  readonly initialOverlayKeys = input<string[]>([]);
  /** When true, an overlay marker is a "report an issue here" affordance: clicking
   *  it emits `reportOverlayPoint`. Off by default (the department portal, etc.). */
  readonly overlayReportable = input(false);
  /** Emitted when a citizen taps a facility marker while `overlayReportable` is on
   *  — the host builds the pre-filled /report link (facility + category). */
  readonly reportOverlayPoint = output<{ key: string; point: MapOverlayPoint }>();
  /** Portal-only issue-density hotspot grid. `null` (the default) renders nothing. */
  readonly hotspots = input<HotspotCell[] | null>(null);
  /** Portal-only polyline layers (river lines, …). `null` (the default) renders nothing. */
  readonly lineLayers = input<MapLineLayer[] | null>(null);
  /** Seat-portal ward choropleth (ULB ward polygons shaded by open issues).
   *  `null` (the default) renders nothing — every existing consumer is unaffected. */
  readonly wardChoropleth = input<WardGeoFeature[] | null>(null);
  /** When true, a supplied hotspot/ward layer switches itself on the first time
   *  data arrives (the command-centre map wants layers visible without a trip
   *  into the Layers panel). Default false — existing portals keep opt-in. */
  readonly autoLayers = input(false);
  /** Emits the wardId when a choropleth ward polygon is clicked. */
  readonly wardClick = output<number>();

  // ── Basemap ────────────────────────────────────────────────────────────────
  // The bare board (/issues, /embed/map) defaults to the TN outline with no
  // tiles and offers streets as an opt-in; location-precision embeds (issue
  // detail, district card, the seat map, staff queues) keep streets by default.
  private static readonly BASEMAP_KEY = 'nammatn.issuesmap.basemap';
  private static readonly BARE_BASEMAP_KEY = 'nammatn.issuesmap.basemap.bare';
  readonly basemap = signal<MapBasemap>('outline');
  readonly basemapChoices = computed<MapBasemap[]>(() =>
    this.bare() ? ['outline', 'streets'] : ['outline', 'streets', 'satellite', 'terrain']);
  // fluid wins over compact (as the old .fluid rule did): the health portal's
  // queue passes both and fills its column.
  readonly frameSize = computed<'fill' | 'section' | 'compact'>(() =>
    this.fluid() ? 'fill' : this.compact() ? 'compact' : 'section');

  // ── Boundary base layer (AC primary) ────────────────────────────────────────
  private static readonly LAYER_KEY = 'nammatn.issuesmap.layer';
  readonly baseLayer = signal<MapLayer>('ac');
  readonly layerLoading = signal(false);
  private readonly layerCache = new Map<MapLayer, GeoJSON.FeatureCollection>();
  readonly layerOptions: { key: MapLayer; label: string }[] = [
    { key: 'ac', label: 'Constituency' },
    { key: 'district', label: 'District' },
    { key: 'taluk', label: 'Taluk' }
  ];

  // ── Civic-pulse choropleth (shades boundaries by issue load / resolution) ────
  readonly pulseMetric = signal<PulseMetric>('none');
  readonly pulseLoading = signal(false);
  readonly metricOptions: { key: PulseMetric; label: string }[] = [
    { key: 'none', label: 'Off' },
    { key: 'open', label: 'Open' },
    { key: 'total', label: 'Total' },
    { key: 'resolution', label: 'Resolved %' }
  ];
  private readonly pulseCache = new Map<LeaderboardScope, LeaderboardRow[]>();
  private readonly metricByKey = new Map<string, LeaderboardRow>();

  readonly metricLabel = computed(() =>
    this.pulseMetric() === 'party' ? 'Party' : (this.metricOptions.find((o) => o.key === this.pulseMetric())?.label ?? ''));
  readonly pulseScaleRows = computed<{ color: string; label: string }[]>(() => {
    const m = this.pulseMetric();
    if (m === 'none') return [];
    if (m === 'resolution') return [
      { color: RATE_RAMP[0], label: '< 20%' }, { color: RATE_RAMP[1], label: '20–40%' },
      { color: RATE_RAMP[2], label: '40–60%' }, { color: RATE_RAMP[3], label: '60–80%' }, { color: RATE_RAMP[4], label: '80%+' }
    ];
    return [
      { color: pulseNoData(), label: '0' }, { color: loadRamp()[0], label: '1–2' }, { color: loadRamp()[1], label: '3–5' },
      { color: loadRamp()[2], label: '6–10' }, { color: loadRamp()[3], label: '11–20' }, { color: loadRamp()[4], label: '21+' }
    ];
  });

  // ── Government facilities overlay ────────────────────────────────────────────
  readonly showLabels = signal(false);
  readonly showOffices = signal(false);
  readonly officeLoading = signal(false);
  private officesLoaded = false;
  private officeLayer?: L.LayerGroup;
  readonly officeLegend: { label: string; color: string }[] = [
    { label: OFFICE_LABELS['collectorate'], color: OFFICE_COLORS['collectorate'] },
    { label: OFFICE_LABELS['department'], color: OFFICE_COLORS['department'] },
    { label: OFFICE_LABELS['rdo'], color: OFFICE_COLORS['rdo'] },
    { label: OFFICE_LABELS['taluk'], color: OFFICE_COLORS['taluk'] }
  ];

  // ── Portal overlays (additive; no-op while `overlays()` is null) ─────────────
  /** Which overlay keys are switched on. Empty by default (mirrors `showOffices`),
   *  so simply passing `overlays` in does not turn anything on unasked. */
  readonly activeOverlayKeys = signal<ReadonlySet<string>>(new Set());
  private readonly overlayLayers = new Map<string, L.LayerGroup>();
  /** Legend rows for the currently-active overlays, colour resolved via the token bridge. */
  readonly activeOverlayLegend = computed<{ label: string; color: string }[]>(() => {
    const active = this.activeOverlayKeys();
    return (this.overlays() ?? [])
      .filter((o) => active.has(o.key))
      .map((o) => ({ label: o.label, color: tokenColor(o.colorVar) }));
  });

  // ── Portal line layers (additive; no-op while `lineLayers()` is null) ─────────
  readonly activeLineKeys = signal<ReadonlySet<string>>(new Set());
  private readonly lineLayerGroups = new Map<string, L.GeoJSON>();
  /** Legend rows for the currently-active line layers. */
  readonly activeLineLegend = computed<{ label: string; color: string }[]>(() => {
    const active = this.activeLineKeys();
    return (this.lineLayers() ?? [])
      .filter((l) => active.has(l.key))
      .map((l) => ({ label: l.label, color: tokenColor(l.colorVar) }));
  });

  // ── Portal issue-density hotspots (additive; no-op while `hotspots()` is null) ──
  readonly showHotspots = signal(false);
  private hotspotLayer?: L.LayerGroup;
  /** Legend rows for the hotspot fill ramp (bucketed by cell.open / cell.total). */
  readonly hotspotScaleRows: { color: string; label: string }[] = [
    { color: pulseNoData(), label: 'None open' }, { color: loadRamp()[0], label: '≤ 25%' }, { color: loadRamp()[1], label: '25–50%' },
    { color: loadRamp()[2], label: '50–75%' }, { color: loadRamp()[3], label: '75–100%' }, { color: loadRamp()[4], label: 'All open' }
  ];

  // ── Seat ward choropleth (additive; no-op while `wardChoropleth()` is null) ──
  readonly showWards = signal(false);
  private wardLayer?: L.GeoJSON;
  private wardAutoEnabled = false;
  private hotspotAutoEnabled = false;
  /** Legend rows for the ward fill ramp (bucketed by open count, same buckets
   *  as the civic-pulse load ramp so the two never disagree). */
  readonly wardScaleRows: { color: string; label: string }[] = [
    { color: pulseNoData(), label: '0' }, { color: loadRamp()[0], label: '1–2' }, { color: loadRamp()[1], label: '3–5' },
    { color: loadRamp()[2], label: '6–10' }, { color: loadRamp()[3], label: '11–20' }, { color: loadRamp()[4], label: '21+' }
  ];

  // ── Tamil place labels + district cross-link ─────────────────────────────────
  /** lower-cased district name -> { slug, nameLocal } for bilingual tooltips + click-through. */
  private readonly districtMeta = new Map<string, { slug: string; nameLocal: string }>();
  /** GeoJSON lgd_code → normName(DB district name). Joining through the LGD
   *  code survives any future re-spelling of district names (the project's
   *  source-of-truth rule is tn.gov.in spellings) — name equality does not. */
  private readonly lgdToKey = new Map<number, string>();

  /** Canonical stats/meta key for a district feature: LGD bridge first, name fallback. */
  private districtKeyFromProps(props: Record<string, unknown>): string {
    const lgd = Number(props['lgd_code']);
    const viaLgd = Number.isFinite(lgd) && lgd > 0 ? this.lgdToKey.get(lgd) : undefined;
    return viaLgd ?? normName(String(props['district'] ?? props['name'] ?? ''));
  }

  // ── Political (party) view ───────────────────────────────────────────────────
  readonly partyLegend = signal<{ party: string; color: string }[]>([]);
  /** Shade options — the party view only has data on the assembly-constituency layer. */
  readonly shadeOptions = computed<{ key: PulseMetric; label: string }[]>(() =>
    this.baseLayer() === 'ac' ? [...this.metricOptions, { key: 'party', label: 'Party' }] : this.metricOptions
  );

  readonly legendOpen = signal(false);
  /** Full-board map controls collapse behind a "Layers" button so they never cover the map. */
  readonly controlsOpen = signal(false);
  readonly statusMeta = displayStatusMeta;

  /** Status swatches shown in the map legend (decodes the corner dots).
   *  Rendered in DOM via [style.background], so var() tokens resolve; hues are
   *  preserved by mapping each status to its --status-* / --earth-* token. */
  readonly legend: { key: string; label: string; color: string }[] = [
    { key: 'unverified', label: 'Unverified', color: 'var(--status-pending-fg)' },
    { key: 'verified', label: 'Verified', color: 'var(--status-reported-fg)' },
    { key: 'fix_pending', label: 'Fix reported', color: 'var(--earth-plum)' },
    { key: 'resolved', label: 'Resolved', color: 'var(--status-resolved-fg)' },
    { key: 'disputed', label: 'Disputed', color: 'var(--status-critical-fg)' }
  ];

  /** Total located issues for the current filter (every located point is mappable). */
  readonly mappedCount = computed(() => this.points().filter((p) => p.latitude && p.longitude).length);

  /** The frame's legend (groups appear with the layers they decode). */
  readonly legendGroups = computed<MapLegendGroup[]>(() => {
    const t = (k: string) => this.i18n.t(k);
    const g: MapLegendGroup[] = [];
    const swatches = (rows: { color: string; label: string }[], translate = false): MapLegendRow[] =>
      rows.map((r) => ({ label: translate ? t(r.label) : r.label, color: r.color, mark: 'swatch' }));
    const dots = (rows: { color: string; label: string }[]): MapLegendRow[] => rows.map((r) => ({ label: t(r.label), color: r.color, mark: 'dot' }));
    if (this.pulseMetric() === 'party') {
      g.push({ title: t('Ruling party (MLA)'), rows: this.partyLegend().map((p) => ({ label: p.party, color: p.color, mark: 'swatch' })) });
    } else if (this.pulseMetric() !== 'none') {
      g.push({ title: `${t('Civic pulse')} · ${t(this.metricLabel())}`, rows: swatches(this.pulseScaleRows()) });
    }
    if (this.showOffices()) g.push({ title: t('Government offices'), rows: dots(this.officeLegend) });
    if (this.activeOverlayLegend().length) g.push({ title: t('Overlays'), rows: dots(this.activeOverlayLegend()) });
    if (this.activeLineLegend().length) {
      g.push({ title: t('Lines'), rows: this.activeLineLegend().map((l) => ({ label: t(l.label), color: l.color, mark: 'line' as const })) });
    }
    if (this.hotspots() && this.showHotspots()) g.push({ title: `${t('Hotspots')} · ${t('open share')}`, rows: swatches(this.hotspotScaleRows, true) });
    if (this.wardChoropleth() && this.showWards()) g.push({ title: `${t('Wards')} · ${t('open issues')}`, rows: swatches(this.wardScaleRows) });
    g.push({ title: t('Status'), rows: dots(this.legend) });
    g.push({
      title: t('Marker'),
      rows: [
        { label: t('Tile colour = category'), color: 'var(--map-cat-2)', mark: 'swatch' },
        { label: t('Approximate (constituency)'), color: 'var(--stone-600)', mark: 'dashed', glyph: '~' },
      ],
    });
    return g;
  });

  private map?: L.Map;
  private tileLayer?: L.TileLayer;
  private boundaryLayer?: L.GeoJSON;
  private boundaryLayerKind: MapLayer = 'ac';
  private lastBoundaryFc?: GeoJSON.FeatureCollection;
  private labelLayer?: L.LayerGroup;
  private markerLayer?: L.LayerGroup;
  private resizeObserver?: ResizeObserver;
  private fitted = false;
  private fittedTN = false;
  private fittedTNSize = { x: 0, y: 0 };
  /** Set once the view has been framed to the focus AC (focusAcNumber mode). */
  private focusFitted = false;
  /** Container size at the last focus fit — a big change re-fits so the AC stays fully framed. */
  private focusFitSize = { x: 0, y: 0 };

  constructor() {
    // Follow the app theme: swap the Clean basemap's light/dark tiles and repaint fills.
    effect(() => {
      this.theme.isDark();
      untracked(() => {
        if (!this.map) return;
        if (this.basemap() === 'streets') this.applyBasemap('streets');
        this.restyleBoundary();
      });
    });
    // Re-render markers whenever the points input changes (once the map exists).
    effect(() => {
      this.points();
      if (this.map) this.renderMarkers();
    });
    // Re-render portal overlays whenever the input list or the active toggles
    // change. `overlays()` is null on every existing consumer, so this effect
    // reads null, `renderOverlays` returns immediately, and nothing is drawn.
    effect(() => {
      this.overlays();
      this.activeOverlayKeys();
      if (this.map) this.renderOverlays();
    });
    // Re-render portal line layers whenever the input list or the active toggles
    // change. `lineLayers()` is null on every existing consumer — a strict no-op.
    effect(() => {
      this.lineLayers();
      this.activeLineKeys();
      if (this.map) this.renderLineLayers();
    });
    // Re-render the hotspot grid whenever the input cells or the toggle change.
    // `hotspots()` is null on every existing consumer, so this is also a no-op there.
    effect(() => {
      const cells = this.hotspots();
      if (this.autoLayers() && cells?.length && !this.hotspotAutoEnabled) {
        this.hotspotAutoEnabled = true;
        this.showHotspots.set(true);
      }
      this.showHotspots();
      if (this.map) this.renderHotspots();
    });
    // Re-render the ward choropleth whenever the features or the toggle change.
    // `wardChoropleth()` is null on every existing consumer — a strict no-op.
    effect(() => {
      const wards = this.wardChoropleth();
      if (this.autoLayers() && wards?.length && !this.wardAutoEnabled) {
        this.wardAutoEnabled = true;
        this.showWards.set(true);
      }
      this.showWards();
      if (this.map) this.renderWards();
    });
  }

  ngAfterViewInit(): void {
    this.basemap.set(this.initialBasemap());
    this.baseLayer.set(this.readSaved(IssuesMapComponent.LAYER_KEY, ['ac', 'district', 'taluk'], 'ac'));


    // Seat portals switch a facility layer on at first paint (others stay
    // toggle-able); render waits for the async overlay data via the effect.
    const initKeys = this.initialOverlayKeys();
    if (initKeys.length) this.activeOverlayKeys.set(new Set(initKeys));

    this.loadDistrictMeta();
    // Leaflet runs a lot of DOM listeners; keep them out of Angular's zone and
    // hop back in only when we touch Angular state (router navigation).
    this.zone.runOutsideAngular(() => this.initMap());
  }

  ngOnDestroy(): void {
    this.resizeObserver?.disconnect();
    this.map?.remove();
  }

  private initMap(): void {
    const map = L.map(this.mapEl().nativeElement, {
      zoomControl: false,
      minZoom: 6,
      maxZoom: 18,
      // zoomSnap: 0 lets fitBounds compute an exact fractional zoom for any container size
      zoomSnap: 0,
      maxBounds: TN_BOUNDS.pad(0.2),
      maxBoundsViscosity: 0.75,
      attributionControl: true,
      // Compact embeds (district/issue-detail cards) disable the zoom animation:
      // its animation-proxy div carries transform scale(2^Δzoom) — at a focused
      // zoom ~12 that is scale(2048), which Chrome's compositor refuses to
      // rasterize inside the card's rounded overflow clip, blanking the paint of
      // the surrounding page region. Full-page maps keep the smooth animation.
      zoomAnimation: !this.compact(),
      // Focus mode (constituency portal) does an immediate fitBounds + invalidateSize
      // right as the basemap tiles load, which interrupts Leaflet's tile fade-in and
      // leaves them stuck near-transparent (a blank basemap). Disable the fade so
      // tiles paint at full opacity instantly.
      fadeAnimation: !this.focusAcNumber()
    }).setView(TN_CENTER, this.compact() ? 6 : 7);
    this.map = map;

    // Home sits directly above the +/- zoom (shared frame placement).
    L.control.zoom({ position: 'bottomright' }).addTo(map);
    addHomeControl(map, this.i18n.t('Reset to Tamil Nadu view'), () => this.resetView());
    // Outline basemap = no tiles: the TN boundary polygons are the whole
    // picture, so no neighbouring states show.
    this.applyBasemap(this.basemap());

    this.markerLayer = L.layerGroup().addTo(map);
    this.officeLayer = L.layerGroup();
    this.loadBoundary(this.baseLayer());
    // Optional initial choropleth (the board's live density heatmap). Set the
    // metric, then load its data — drawBoundary/restyleBoundary shade once ready.
    const shade = this.shade();
    if (shade !== 'none') {
      this.pulseMetric.set(shade);
      const scope = this.pulseScope();
      if (scope) this.loadPulseData(scope);
    }
    // All are strict no-ops while their inputs are null (every existing consumer).
    this.renderOverlays();
    this.renderLineLayers();
    this.renderHotspots();
    this.renderWards();

    // Recompute markers on pan/zoom and whenever Leaflet detects a resize. The
    // resize hook covers embeds that mount at zero size (e.g. a district mini-map):
    // invalidateSize() fires one 'resize' once the box has real dimensions, which
    // re-renders + re-fits — without the feedback loop of calling render directly.
    map.on('moveend zoomend resize', () => this.renderMarkers());

    // Defer invalidateSize() to the next frame so the observe → resize → observe
    // cycle can't thrash synchronously ("ResizeObserver loop completed with
    // undelivered notifications") — important for embeds like the district mini-map.
    // For fluid maps, reset fittedTN when the container changes significantly so
    // fitBounds recomputes the optimal zoom for the new dimensions.
    this.resizeObserver = new ResizeObserver(() => {
      requestAnimationFrame(() => {
        if (!this.map) return;
        this.map.invalidateSize();
        const s = this.map.getSize();
        // Focus mode: re-frame to the constituency when the container first gets a
        // size, and again if it changes significantly — otherwise a resize leaves
        // the AC partly out of view (the fit is computed for the old dimensions).
        if (this.focusAcNumber()) {
          if (Math.abs(s.x - this.focusFitSize.x) > 60 || Math.abs(s.y - this.focusFitSize.y) > 60) {
            this.focusFitted = false;
          }
          this.fitFocusIfReady();
        }
        if (this.fluid() && !this.compact()) {
          if (Math.abs(s.x - this.fittedTNSize.x) > 100 || Math.abs(s.y - this.fittedTNSize.y) > 100) {
            this.fittedTN = false;
          }
        }
      });
    });
    this.resizeObserver.observe(this.mapEl().nativeElement);
    setTimeout(() => map.invalidateSize(), 0);

    this.renderMarkers();
  }

  /** Return the map to its initial framing (the whole state, or the focused
   *  points for a scoped embed) — same computation as the first render. */
  private resetView(): void {
    const map = this.map;
    if (!map) return;
    // Focus mode: home = back to this constituency's boundary.
    if (this.focusAcNumber() && this.boundaryLayer) {
      const b = this.boundaryLayer.getBounds();
      if (b.isValid()) { map.fitBounds(b, { padding: [16, 16], animate: true }); return; }
    }
    if (this.focus()) {
      const lls = this.points().filter((p) => p.latitude && p.longitude).map((p) => L.latLng(p.latitude, p.longitude));
      if (lls.length === 1) { map.setView(lls[0], 14, { animate: true }); return; }
      if (lls.length > 1) { map.fitBounds(L.latLngBounds(lls).pad(0.3), { maxZoom: 13, animate: true }); return; }
    }
    if (this.compact()) { map.setView(TN_CENTER, 6, { animate: true }); return; }
    map.fitBounds(TN_BOUNDS, { padding: [8, 8], animate: true });
  }

  // ── Basemap ──────────────────────────────────────────────────────────────────

  setBasemap(key: MapBasemap): void {
    if (this.basemap() === key) return;
    this.basemap.set(key);
    this.save(this.bare() ? IssuesMapComponent.BARE_BASEMAP_KEY : IssuesMapComponent.BASEMAP_KEY, key);
    this.applyBasemap(key);
    this.restyleBoundary();
  }

  /** Saved choice, else outline (bare board) / streets (location embeds).
   *  Old saves used 'clean' for the street tiles. */
  private initialBasemap(): MapBasemap {
    if (this.bare()) return this.readSaved(IssuesMapComponent.BARE_BASEMAP_KEY, ['outline', 'streets'], 'outline');
    const raw = this.readSaved(IssuesMapComponent.BASEMAP_KEY, ['clean', 'outline', 'streets', 'satellite', 'terrain'], 'streets');
    return raw === 'clean' ? 'streets' : raw;
  }

  private applyBasemap(key: MapBasemap): void {
    if (!this.map) return;
    this.tileLayer = swapBasemap(this.map, this.tileLayer, key, this.theme.isDark());
  }

  // ── Boundary layers ────────────────────────────────────────────────────────────

  setBaseLayer(layer: MapLayer): void {
    if (this.baseLayer() === layer) return;
    this.baseLayer.set(layer);
    this.save(IssuesMapComponent.LAYER_KEY, layer);
    // The party view only has data on the AC layer.
    if (this.pulseMetric() === 'party' && layer !== 'ac') this.pulseMetric.set('none');
    this.loadBoundary(layer);
    // The civic-pulse choropleth is scoped to the boundary layer — reload on switch.
    const m = this.pulseMetric();
    if (m !== 'none' && m !== 'party') {
      const scope = this.pulseScope();
      if (scope) this.loadPulseData(scope);
    }
  }

  /** URLs (primary + fallbacks) for each base layer's GeoJSON. */
  private layerUrls(layer: MapLayer): string[] {
    switch (layer) {
      case 'ac': {
        // Focus mode: fetch only the one constituency's boundary so the board
        // renders a map of that seat, not all 234 ACs.
        const n = this.focusAcNumber();
        return [n ? `${environment.apiUrl}/assembly-constituency-boundaries?acNumber=${n}` : `${environment.apiUrl}/assembly-constituency-boundaries`];
      }
      case 'taluk': return ['/geo/tn-taluks.geojson'];
      default: return ['/geo/tn-districts.geojson'];
    }
  }

  private loadBoundary(layer: MapLayer): void {
    const cached = this.layerCache.get(layer);
    if (cached) { this.drawBoundary(cached, layer); return; }
    this.zone.run(() => this.layerLoading.set(true));
    this.fetchLayer(
      layer,
      (fc) => { if (this.baseLayer() === layer) this.drawBoundary(fc, layer); this.zone.run(() => this.layerLoading.set(false)); },
      () => this.zone.run(() => this.layerLoading.set(false))
    );
  }

  private fetchLayer(layer: MapLayer, ok: (fc: GeoJSON.FeatureCollection) => void, err?: () => void): void {
    const urls = this.layerUrls(layer);
    const attempt = (i: number): void => {
      this.http.get<GeoJSON.FeatureCollection>(urls[i]).subscribe({
        next: (fc) => { this.layerCache.set(layer, fc); ok(fc); },
        error: () => (i + 1 < urls.length ? attempt(i + 1) : err?.())
      });
    };
    attempt(0);
  }

  private drawBoundary(fc: GeoJSON.FeatureCollection, layer: MapLayer): void {
    if (!this.map) return;
    if (this.boundaryLayer) this.map.removeLayer(this.boundaryLayer);
    this.boundaryLayerKind = layer;
    this.lastBoundaryFc = fc;
    const fine = layer !== 'district';
    this.boundaryLayer = L.geoJSON(fc, {
      style: (f) => this.boundaryStyle(f as GeoJSON.Feature),
      onEachFeature: (feat, lyr) => {
        const props = (feat.properties ?? {}) as Record<string, unknown>;
        // Focus mode: the AC boundary is a fixed backdrop, not an interactive
        // pick — no hover restyle (it would break the dashed crimson line), no
        // click-through (we're already scoped to this seat), no tooltip.
        if (this.focusAcNumber()) return;
        lyr.bindTooltip(this.boundaryTooltip(props, layer), {
          sticky: true, direction: 'top', className: 'imap-tip', opacity: 0.96
        });
        (lyr as L.Path).on({
          // Hover = warm neutral darken (NOT green) + a heavier stroke.
          mouseover: () => (lyr as L.Path).setStyle({ weight: fine ? 1.6 : 2.2, color: tokenColor('--mapline-strong') }),
          mouseout: () => this.boundaryLayer?.resetStyle(lyr as L.Path),
          click: () => this.onBoundaryClick(props)
        });
      }
    }).addTo(this.map);
    this.boundaryLayer.bringToBack();
    this.tileLayer?.bringToBack();
    // Focus mode: frame + bound the map to this single constituency. May be a
    // no-op here if the rail container has no size yet (deferred mount) — the
    // resize hook re-attempts once it does.
    this.fitFocusIfReady();
    if (this.pulseMetric() === 'party' && layer === 'ac') this.computePartyLegend(fc);
    this.refreshLabels();
  }

  /** Frame + bound the map to the focus constituency, once BOTH its boundary and
   *  a real container size are available (fires exactly once). Fixes the blank
   *  map when the board's rail mounts the map at zero height. */
  private fitFocusIfReady(): void {
    const map = this.map;
    if (!map || !this.focusAcNumber() || this.focusFitted || !this.boundaryLayer) return;
    const size = map.getSize();
    if (size.x === 0 || size.y === 0) return;
    const b = this.boundaryLayer.getBounds();
    if (!b.isValid()) return;
    this.focusFitted = true;
    this.focusFitSize = { x: size.x, y: size.y };
    // Fit with NO active clamp first: a tight maxBounds + the map's
    // maxBoundsViscosity otherwise drags the fitted view off-centre, leaving the
    // seat partly out of frame. padding keeps a little breathing room so the whole
    // constituency shows.
    map.setMinZoom(6);
    // Effectively remove the pan clamp (world bounds) so the fit centres cleanly.
    map.setMaxBounds(L.latLngBounds([-90, -180], [90, 180]));
    map.fitBounds(b, { padding: [20, 20], animate: false });
    // Then clamp AROUND the now-centred view: the fitted zoom is the zoom-out
    // floor (can't leave the seat), and panning is bounded to a generous margin.
    map.setMinZoom(Math.max(6, Math.floor(map.getZoom())));
    map.setMaxBounds(b.pad(1.0));
  }

  // ── Civic-pulse choropleth ────────────────────────────────────────────────────

  setPulseMetric(metric: PulseMetric): void {
    if (this.pulseMetric() === metric) return;
    this.pulseMetric.set(metric);
    if (metric === 'party') {
      const fc = this.layerCache.get('ac');
      if (fc) this.computePartyLegend(fc);
      this.restyleBoundary();
      return;
    }
    const scope = this.pulseScope();
    if (metric !== 'none' && scope) this.loadPulseData(scope);
    else this.restyleBoundary();
  }

  /** The leaderboard scope matching the active boundary layer (null for taluk). */
  private pulseScope(): LeaderboardScope | null {
    const l = this.baseLayer();
    return l === 'ac' ? 'ac' : l === 'district' ? 'district' : null;
  }

  private pulseActive(): boolean {
    const m = this.pulseMetric();
    if (m === 'none') return false;
    if (m === 'party') return this.baseLayer() === 'ac';
    return this.pulseScope() !== null;
  }

  /** Fetch (and cache) per-area issue stats, index them, then recolour boundaries. */
  private loadPulseData(scope: LeaderboardScope): void {
    const cached = this.pulseCache.get(scope);
    if (cached) { this.indexRows(cached, scope); this.restyleBoundary(); return; }
    this.zone.run(() => this.pulseLoading.set(true));
    this.issuesApi.leaderboard(scope, 'total', 1).subscribe({
      next: (rows) => {
        this.pulseCache.set(scope, rows);
        this.indexRows(rows, scope);
        this.restyleBoundary();
        this.zone.run(() => this.pulseLoading.set(false));
      },
      error: () => this.zone.run(() => this.pulseLoading.set(false))
    });
  }

  /** Key each stats row by AC number (ac scope) or normalised district name. */
  private indexRows(rows: LeaderboardRow[], scope: LeaderboardScope): void {
    this.metricByKey.clear();
    for (const r of rows) {
      const key = scope === 'ac'
        ? (r.acNumber != null ? `ac:${r.acNumber}` : null)
        : (r.districtName ? `dist:${normName(r.districtName)}` : null);
      if (key) this.metricByKey.set(key, r);
    }
  }

  private restyleBoundary(): void {
    this.boundaryLayer?.setStyle((f) => this.boundaryStyle(f as GeoJSON.Feature));
  }

  /** Per-feature style — subtle outline by default, data-shaded fill in pulse mode. */
  private boundaryStyle(feature?: GeoJSON.Feature): L.PathOptions {
    const fine = this.boundaryLayerKind !== 'district';
    // Constituency portal (focus mode): the AC outline IS the subject — a bold
    // dashed crimson boundary (the authentic official limit) riding over the
    // street basemap, with a barely-there tint so streets stay readable inside.
    if (this.focusAcNumber()) {
      const brand = tokenColor('--brand');
      return {
        color: brand,
        weight: 2.6,
        opacity: 0.95,
        dashArray: '7 5',
        lineJoin: 'round',
        lineCap: 'round',
        fillColor: brand,
        fillOpacity: 0.04,
      };
    }
    if (!this.pulseActive() || !feature) {
      // Bare mode has no basemap behind the polygons, so the outline IS the map —
      // draw it in the brand crimson (like the /welcome hero) with a faint fill
      // so Tamil Nadu's shape reads crisply against the page.
      if (!this.tileLayer) {
        const brand = tokenColor('--brand');
        return { color: brand, weight: fine ? 0.7 : 1.1, opacity: 0.55, fillColor: brand, fillOpacity: 0.06 };
      }
      return { color: tokenColor('--mapline'), weight: fine ? 0.7 : 1, opacity: 0.75, fillColor: tokenColor('--map-cat-dim'), fillOpacity: 0.06 };
    }
    const p = (feature.properties ?? {}) as Record<string, unknown>;
    if (this.pulseMetric() === 'party') {
      const party = String(p['mlaParty'] ?? '');
      return { color: tokenColor('--map-cat-stroke'), weight: fine ? 0.6 : 0.9, opacity: 0.9, fillColor: partyColor(party), fillOpacity: party ? 0.6 : 0.12 };
    }
    const scope = this.pulseScope()!;
    const key = scope === 'ac'
      ? (p['acNumber'] != null ? `ac:${Number(p['acNumber'])}` : null)
      : `dist:${this.districtKeyFromProps(p)}`;
    const fill = this.pulseFill(key ? this.metricByKey.get(key) : undefined);
    // Bare (no-basemap) mode keeps the crisp crimson outline even while shaded —
    // the light --map-cat-stroke vanishes on the transparent page, leaving the
    // shape a ghost. The density fill still rides on top.
    if (!this.tileLayer) {
      const brand = tokenColor('--brand');
      return { color: brand, weight: fine ? 0.7 : 1.1, opacity: 0.5, fillColor: fill.color, fillOpacity: Math.max(fill.opacity, 0.06) };
    }
    return { color: tokenColor('--map-cat-stroke'), weight: fine ? 0.6 : 0.9, opacity: 0.9, fillColor: fill.color, fillOpacity: fill.opacity };
  }

  /** Resolve a stats row to a fill colour + opacity for the active metric. */
  private pulseFill(row?: LeaderboardRow): { color: string; opacity: number } {
    const m = this.pulseMetric();
    if (m === 'resolution') {
      if (!row || (row.total || 0) === 0) return { color: pulseNoData(), opacity: 0.12 };
      let pct = row.resolutionRate;
      if (pct <= 1) pct *= 100; // tolerate a 0–1 fraction
      return { color: rateColor(pct), opacity: 0.62 };
    }
    const v = !row ? 0 : m === 'open' ? row.open : row.total;
    return { color: loadColor(v), opacity: v > 0 ? 0.62 : 0.12 };
  }

  /** Distinct ruling parties present on the AC layer, ranked by seat count. */
  private computePartyLegend(fc: GeoJSON.FeatureCollection): void {
    const counts = new Map<string, number>();
    for (const f of fc.features ?? []) {
      const party = String((f.properties as Record<string, unknown> | null)?.['mlaParty'] ?? '').trim();
      if (party) counts.set(party, (counts.get(party) ?? 0) + 1);
    }
    const rows = [...counts.entries()].sort((a, b) => b[1] - a[1]).map(([party]) => ({ party, color: partyColor(party) }));
    this.zone.run(() => this.partyLegend.set(rows));
  }

  // ── Tamil labels + district cross-link ───────────────────────────────────────

  /** Load district slug + Tamil name once, for bilingual tooltips and click-through. */
  private loadDistrictMeta(): void {
    this.jurisdictionApi.districts().subscribe({
      next: (ds) => {
        for (const d of ds) {
          if (d?.lgdCode && d?.name) this.lgdToKey.set(d.lgdCode, normName(d.name));
        }
      },
      error: () => {}
    });
    this.districtsApi.list().subscribe({
      next: (ds) => {
        for (const d of ds) {
          if (d?.name) this.districtMeta.set(normName(d.name), { slug: d.slug ?? '', nameLocal: d.nameLocal ?? '' });
        }
        // Refresh tooltips if the district layer is already on screen.
        if (this.boundaryLayerKind === 'district') {
          this.boundaryLayer?.eachLayer((l) => {
            const f = (l as unknown as { feature?: GeoJSON.Feature }).feature;
            if (f) (l as L.Layer).setTooltipContent(this.boundaryTooltip((f.properties ?? {}) as Record<string, unknown>, 'district'));
          });
        }
      },
      error: () => { /* district names are a nicety — ignore failures */ }
    });
  }

  /** Boundary tooltip; appends the Tamil district name when we have a real one. */
  private boundaryTooltip(props: Record<string, unknown>, layer: MapLayer): string {
    const lbl = this.featureLabel(props);
    let subtitle = lbl.subtitle;
    if (layer === 'district') {
      const tamil = this.districtMeta.get(this.districtKeyFromProps(props))?.nameLocal ?? '';
      if (tamil && /[஀-௿]/.test(tamil)) subtitle = [tamil, lbl.subtitle].filter(Boolean).join(' · ');
    }
    return `${esc(lbl.title)}${subtitle ? `<small>${esc(subtitle)}</small>` : ''}`;
  }

  /** Click a boundary: district → its profile page; AC (the default civic-pulse
   *  layer) → the issue board filtered to that constituency. */
  private onBoundaryClick(props: Record<string, unknown>): void {
    if (this.boundaryLayerKind === 'ac') {
      const acId = Number(props['id']);
      if (!acId) return;
      const name = String(props['name'] ?? 'Constituency');
      this.zone.run(() => void this.router.navigate(['/issues'], { queryParams: { acId, context: name } }));
      return;
    }
    if (this.boundaryLayerKind !== 'district') return;
    const slug = this.districtMeta.get(this.districtKeyFromProps(props))?.slug;
    if (slug) this.zone.run(() => void this.router.navigate(['/districts', slug]));
  }

  // ── Place labels overlay ─────────────────────────────────────────────────────

  toggleLabels(): void {
    this.showLabels.set(!this.showLabels());
    this.refreshLabels();
  }

  private refreshLabels(): void {
    if (!this.map) return;
    if (this.labelLayer) { this.map.removeLayer(this.labelLayer); this.labelLayer = undefined; }
    if (!this.showLabels() || !this.lastBoundaryFc) return;
    const layer = this.boundaryLayerKind;
    const nameOf = (p: Record<string, unknown>): string => {
      const s = (v: unknown) => (typeof v === 'string' ? v : v == null ? '' : String(v));
      if (layer === 'ac') return s(p['name']);
      if (layer === 'taluk') return s(p['taluk']);
      return s(p['district'] ?? p['name']);
    };
    const group = L.layerGroup();
    for (const f of this.lastBoundaryFc.features) {
      const name = nameOf((f.properties as Record<string, unknown>) ?? {});
      if (!name) continue;
      const center = L.geoJSON(f).getBounds().getCenter();
      group.addLayer(L.marker(center, {
        interactive: false, keyboard: false,
        icon: L.divIcon({ className: 'imap-label-icon', html: `<span class="imap-label">${esc(name)}</span>`, iconSize: [0, 0] })
      }));
    }
    group.addTo(this.map);
    this.labelLayer = group;
  }

  // ── Government facilities overlay ────────────────────────────────────────────

  toggleOffices(): void {
    const next = !this.showOffices();
    this.showOffices.set(next);
    if (!this.map || !this.officeLayer) return;
    if (next) {
      if (!this.officesLoaded) this.loadOffices();
      this.officeLayer.addTo(this.map);
    } else {
      this.map.removeLayer(this.officeLayer);
    }
  }

  private loadOffices(): void {
    this.officesLoaded = true;
    this.zone.run(() => this.officeLoading.set(true));
    this.officeApi.points().subscribe({
      next: (offices) => { this.renderOffices(offices); this.zone.run(() => this.officeLoading.set(false)); },
      error: () => { this.officesLoaded = false; this.zone.run(() => this.officeLoading.set(false)); }
    });
  }

  private renderOffices(offices: Office[]): void {
    const group = this.officeLayer;
    if (!group) return;
    group.clearLayers();
    for (const o of offices) {
      if (!o.latitude || !o.longitude) continue;
      const marker = L.circleMarker([o.latitude, o.longitude], {
        radius: 5, color: tokenColor('--map-pin-stroke'), weight: 1.5, fillColor: OFFICE_COLORS[o.level] ?? tokenColor('--map-marker-vao'), fillOpacity: 0.95
      });
      marker.bindTooltip(esc(o.name), { direction: 'top', className: 'imap-tip', opacity: 0.96 });
      marker.bindPopup(this.officePopupHtml(o), { className: 'issue-pop', closeButton: true, minWidth: 210, maxWidth: 240 });
      group.addLayer(marker);
    }
  }

  private officePopupHtml(o: Office): HTMLElement {
    const lvl = OFFICE_LABELS[o.level] ?? o.level;
    const body = el('div', 'ip-body');
    const badge = el('span', 'ip-badge', lvl);
    badge.style.background = OFFICE_COLORS[o.level] ?? tokenColor('--map-marker-vao');
    body.append(badge, el('p', 'ip-title', o.name));
    const sub = o.address || o.city;
    if (sub) body.append(el('p', 'ip-meta', sub));
    // Phone/email are never stored — link to the office's official contact page.
    const page = [o.source, o.website].find((u) => !!u && /^https?:\/\//.test(u));
    if (page) {
      const a = el('a', 'ip-out', `${this.i18n.t('Contact details on the official site')} ↗`);
      a.href = page; a.target = '_blank'; a.rel = 'noopener noreferrer';
      body.append(a);
    }
    return body;
  }

  /**
   * Title + subtitle for a boundary, inferred from whichever layer's properties
   * the feature carries (AC: name/district/mla · taluk: taluk/district · district).
   */
  private featureLabel(p: Record<string, unknown>): { title: string; subtitle: string } {
    const str = (v: unknown): string => (typeof v === 'string' ? v : v == null ? '' : String(v));
    if (p['acNumber'] !== undefined) {
      const dist = str(p['district']);
      const mla = str(p['mlaName']);
      const sub = [dist && `${dist} district`, mla && `MLA: ${mla}`].filter(Boolean).join(' · ');
      return { title: str(p['name']) || 'Constituency', subtitle: sub || 'Assembly constituency' };
    }
    if (p['taluk'] !== undefined) {
      const dist = str(p['district']);
      return { title: str(p['taluk']) || 'Taluk', subtitle: dist ? `${dist} district` : 'Taluk' };
    }
    return { title: str(p['district'] ?? p['name']) || 'District', subtitle: 'District' };
  }

  // ── Portal overlays (additive; every branch below is skipped while overlays() is null) ──

  /** True once at least one overlay has been switched on for the given key. */
  isOverlayActive(key: string): boolean {
    return this.activeOverlayKeys().has(key);
  }

  toggleOverlay(key: string): void {
    const next = new Set(this.activeOverlayKeys());
    if (next.has(key)) next.delete(key); else next.add(key);
    this.activeOverlayKeys.set(next);
  }

  /** (Re)draw every active overlay as a layer of small circle markers — mirrors
   *  `renderOffices` almost exactly, just keyed per-overlay instead of by office level. */
  private renderOverlays(): void {
    if (!this.map) return;
    const overlays = this.overlays();
    const active = this.activeOverlayKeys();

    // Drop layers for overlays that no longer exist in the input (input changed
    // shape) or were switched off.
    for (const [key, layer] of this.overlayLayers) {
      if (!overlays?.some((o) => o.key === key) || !active.has(key)) {
        this.map.removeLayer(layer);
        this.overlayLayers.delete(key);
      }
    }
    if (!overlays) return; // no-op path for every existing consumer

    const reportable = this.overlayReportable();
    for (const overlay of overlays) {
      if (!active.has(overlay.key)) continue;
      const color = tokenColor(overlay.colorVar);
      const group = L.layerGroup();
      for (const p of overlay.points) {
        if (!p.latitude || !p.longitude) continue;
        if (reportable) {
          // A reportable facility is an HTML (divIcon) marker sitting above the
          // issue tiles. Clicking it opens a popup with a "Report an issue here"
          // button (mirrors the issue-marker popup pattern) — the button emits
          // the pre-filled report intent. Re-enter Angular's zone (Leaflet runs
          // outside it — see initMap) so the host's navigation actually fires.
          const dotEl = el('span', 'imap-facility-dot');
          dotEl.style.background = color;
          const icon = L.divIcon({ className: 'imap-facility-icon', html: dotEl, iconSize: [22, 22], iconAnchor: [11, 11] });
          const marker = L.marker([p.latitude, p.longitude], { icon, keyboard: false, title: p.name, zIndexOffset: 1000 });
          const pop = el('div', 'imap-fac-pop');
          const reportBtn = popupButton('imap-fac-report', 'default', this.i18n.t('Report an issue here'));
          reportBtn.addEventListener('click', () => this.zone.run(() => { this.reportOverlayPoint.emit({ key: overlay.key, point: p }); this.map?.closePopup(); }));
          pop.append(el('strong', '', p.name), el('span', '', this.i18n.t(overlay.label)), reportBtn);
          marker.bindPopup(pop, { className: 'imap-fac-popup', closeButton: true, minWidth: 180, maxWidth: 260, offset: [0, -10] });
          group.addLayer(marker);
        } else {
          const marker = L.circleMarker([p.latitude, p.longitude], {
            radius: 5, color: tokenColor('--map-pin-stroke'), weight: 1.5, fillColor: color, fillOpacity: 0.95
          });
          marker.bindTooltip(`${esc(this.i18n.t(overlay.label))}<small>${esc(p.name)}</small>`, { direction: 'top', className: 'imap-tip', opacity: 0.96 });
          group.addLayer(marker);
        }
      }
      this.overlayLayers.get(overlay.key)?.remove();
      this.overlayLayers.set(overlay.key, group.addTo(this.map));
    }
  }

  // ── Portal line layers (additive; skipped while lineLayers() is null) ─────────

  isLineLayerActive(key: string): boolean {
    return this.activeLineKeys().has(key);
  }

  toggleLineLayer(key: string): void {
    const next = new Set(this.activeLineKeys());
    if (next.has(key)) next.delete(key); else next.add(key);
    this.activeLineKeys.set(next);
  }

  /** (Re)draw every active polyline layer as muted L.geoJSON lines — mirrors
   *  `renderOverlays`, just with line styling instead of circle markers. */
  private renderLineLayers(): void {
    if (!this.map) return;
    const layers = this.lineLayers();
    const active = this.activeLineKeys();

    for (const [key, layer] of this.lineLayerGroups) {
      if (!layers?.some((l) => l.key === key) || !active.has(key)) {
        this.map.removeLayer(layer);
        this.lineLayerGroups.delete(key);
      }
    }
    if (!layers) return; // no-op path for every existing consumer

    for (const ll of layers) {
      if (!active.has(ll.key) || this.lineLayerGroups.has(ll.key)) continue;
      const color = tokenColor(ll.colorVar);
      const layer = L.geoJSON(ll.geojson, {
        style: () => ({ color, weight: 1.6, opacity: 0.65, fill: false }),
        onEachFeature: (feat, lyr) => {
          const name = String((feat.properties as Record<string, unknown> | null)?.['name'] ?? '');
          if (name) lyr.bindTooltip(`${esc(this.i18n.t(ll.label))}<small>${esc(name)}</small>`, { sticky: true, direction: 'top', className: 'imap-tip', opacity: 0.96 });
        }
      });
      this.lineLayerGroups.set(ll.key, layer.addTo(this.map));
    }
  }

  // ── Portal issue-density hotspots (additive; skipped while hotspots() is null) ──

  toggleHotspots(): void {
    this.showHotspots.set(!this.showHotspots());
  }

  /** (Re)draw the graduated hotspot grid — radius by issue count, colour by open share. */
  private renderHotspots(): void {
    if (!this.map) return;
    if (this.hotspotLayer) { this.map.removeLayer(this.hotspotLayer); this.hotspotLayer = undefined; }
    const cells = this.hotspots();
    if (!cells || !this.showHotspots()) return; // no-op path for every existing consumer

    const group = L.layerGroup();
    for (const cell of cells) {
      if (!cell.lat || !cell.lng) continue;
      const marker = L.circleMarker([cell.lat, cell.lng], {
        radius: hotspotRadius(cell.total),
        color: tokenColor('--map-cat-stroke'),
        weight: 1,
        fillColor: hotspotColor(cell),
        fillOpacity: 0.55
      });
      marker.bindTooltip(this.hotspotTooltip(cell), { direction: 'top', className: 'imap-tip', opacity: 0.96 });
      group.addLayer(marker);
    }
    group.addTo(this.map);
    this.hotspotLayer = group;
  }

  toggleWards(): void {
    this.showWards.set(!this.showWards());
  }

  /** (Re)draw the ward choropleth — one polygon per ULB ward, filled by open count. */
  private renderWards(): void {
    if (!this.map) return;
    if (this.wardLayer) { this.map.removeLayer(this.wardLayer); this.wardLayer = undefined; }
    const wards = this.wardChoropleth();
    if (!wards?.length || !this.showWards()) return; // no-op path for every existing consumer

    const features: GeoJSON.Feature[] = wards
      .filter((w) => !!w.geojson)
      .map((w) => ({ type: 'Feature', geometry: w.geojson, properties: { wardId: w.wardId, label: w.label, labelLocal: w.labelLocal ?? '', open: w.open, total: w.total } }));
    const layer = L.geoJSON({ type: 'FeatureCollection', features } as GeoJSON.FeatureCollection, {
      style: (f) => ({
        color: tokenColor('--map-pin-stroke'),
        weight: 1.4,
        opacity: 0.9,
        fillColor: this.wardFill(Number(f?.properties?.['open'] ?? 0)),
        fillOpacity: 0.55
      }),
      onEachFeature: (f, lyr) => {
        const p = (f.properties ?? {}) as Record<string, unknown>;
        const local = String(p['labelLocal'] ?? '');
        lyr.bindTooltip(
          `<strong>${esc(String(p['label'] ?? ''))}${local ? ' · ' + esc(local) : ''}</strong>` +
            `<small>${esc(this.i18n.t('Open'))}: ${Number(p['open'] ?? 0)} · ${esc(this.i18n.t('Total'))}: ${Number(p['total'] ?? 0)}</small>`,
          { direction: 'top', className: 'imap-tip', opacity: 0.96, sticky: true }
        );
        lyr.on('click', () => this.zone.run(() => this.wardClick.emit(Number(p['wardId'] ?? 0))));
      }
    });
    layer.addTo(this.map);
    // Keep issue markers clickable above the ward fills.
    layer.bringToBack();
    this.wardLayer = layer;
  }

  /** Fill colour for a ward by open-issue count — same buckets as the load ramp. */
  private wardFill(open: number): string {
    if (open <= 0) return pulseNoData();
    if (open <= 2) return loadRamp()[0];
    if (open <= 5) return loadRamp()[1];
    if (open <= 10) return loadRamp()[2];
    if (open <= 20) return loadRamp()[3];
    return loadRamp()[4];
  }

  private hotspotTooltip(cell: HotspotCell): string {
    const rows = [
      `${esc(this.i18n.t('Total'))}: ${cell.total}`,
      `${esc(this.i18n.t('Open'))}: ${cell.open}`,
      `${esc(this.i18n.t('Breached'))}: ${cell.breached}`,
      `${esc(this.i18n.t('Avg. age'))}: ${cell.avgOpenAgeDays.toFixed(1)} ${esc(this.i18n.t('days'))}`
    ].join('<br>');
    const title = cell.topCategory ? esc(cell.topCategory) : esc(this.i18n.t('Issue hotspot'));
    return `<strong>${title}</strong><small>${rows}</small>`;
  }

  // ── Markers + clustering ─────────────────────────────────────────────────────

  /** Project every located, in-view issue to screen, grid-cluster, and (re)draw. */
  private renderMarkers(): void {
    const map = this.map;
    const group = this.markerLayer;
    if (!map || !group) return;

    // For scoped embeds, zoom to the points once the box has a real size.
    const size = map.getSize();
    // For fluid (full-page) maps, fit TN to the actual container dimensions.
    // zoomSnap:0 lets fitBounds compute an exact fractional zoom so TN fills the
    // available space as tightly as possible while always showing the complete state.
    // Re-fits when the container is resized by >100px (window resize / orientation change).
    if (this.fluid() && !this.compact() && !this.focus() && !this.focusAcNumber() && !this.fittedTN && size.x > 0 && size.y > 0) {
      this.fittedTN = true;
      this.fittedTNSize = { x: size.x, y: size.y };
      map.fitBounds(TN_BOUNDS, { padding: [8, 8], animate: false });
    }
    // Focus mode: frame to the constituency once the container has a real size.
    this.fitFocusIfReady();
    if (this.focus() && !this.fitted && size.x > 0 && size.y > 0) {
      const lls = this.points().filter((p) => p.latitude && p.longitude).map((p) => L.latLng(p.latitude, p.longitude));
      if (lls.length) {
        this.fitted = true;
        if (lls.length === 1) {
          map.setView(lls[0], 14, { animate: false });
        } else {
          map.fitBounds(L.latLngBounds(lls).pad(0.3), { maxZoom: 13, animate: false });
        }
      }
    }
    group.clearLayers();

    // Zoom-responsive marker size + a matching cluster grid, so pins are small
    // dots on the state overview and grow (and cluster less) as you zoom in.
    const s = this.tileSize();
    const cellPx = Math.round(s + 14);
    const bounds = map.getBounds().pad(0.25);
    const cells = new Map<string, IssuePoint[]>();
    for (const p of this.points()) {
      if (!p.latitude || !p.longitude) continue;
      const ll = L.latLng(p.latitude, p.longitude);
      if (!bounds.contains(ll)) continue; // viewport cull
      const cp = map.latLngToContainerPoint(ll);
      const key = `${Math.floor(cp.x / cellPx)},${Math.floor(cp.y / cellPx)}`;
      const cell = cells.get(key);
      if (cell) cell.push(p);
      else cells.set(key, [p]);
    }

    for (const members of cells.values()) {
      if (members.length === 1) {
        group.addLayer(this.singleMarker(members[0], s));
      } else {
        group.addLayer(this.clusterMarker(members, s));
      }
    }
  }

  /** Marker/cluster pixel size for the current view: ~22px at the state overview,
   *  growing to the full 52px as the user zooms in.
   *
   *  The statewide board scales on raw zoom (z7 → z14), which works because it
   *  always starts fitted to Tamil Nadu. A focus (single-seat) map cannot use
   *  that curve: fitting one constituency lands at z13–14 — max size on the raw
   *  curve — while several kilometres of ground are still on screen, so the very
   *  first paint buries the seat under 52px tiles. Focus mode therefore scales on
   *  ground resolution (metres per pixel), which is what "how much am I actually
   *  looking at" means: small markers while the whole seat is framed, full size
   *  only once the office has zoomed toward street level. */
  private tileSize(): number {
    const map = this.map;
    const z = map?.getZoom() ?? 7;
    if (map && this.focusAcNumber()) {
      const mPerPx = (156543.03392 * Math.cos((map.getCenter().lat * Math.PI) / 180)) / Math.pow(2, z);
      // Anchors: ~2.3 m/px (a few streets) → 52px; ~13 m/px (a whole urban seat) → 30px.
      const s = 52 - 8.8 * (Math.log2(Math.max(mPerPx, 0.1)) - 1.2);
      return Math.round(Math.min(52, Math.max(22, s)));
    }
    const s = 22 + ((z - 7) * (52 - 22)) / (14 - 7);
    return Math.round(Math.min(52, Math.max(22, s)));
  }

  /** Photo, or the category-tinted pin fallback, for a marker tile / popup. */
  private tileInner(p: IssuePoint, imgCls: string, fallbackCls: string, tag: 'span' | 'div' = 'span'): HTMLElement {
    if (p.photoUrl) {
      const img = el('img', imgCls);
      img.src = p.photoUrl; img.alt = ''; img.referrerPolicy = 'no-referrer';
      if (imgCls === 'tile-photo') img.loading = 'lazy';
      return img;
    }
    const cat = issueCategoryStyle(p.categorySlug);
    const fb = el(tag, fallbackCls);
    fb.style.background = cat.bg;
    fb.style.color = cat.color;
    fb.innerHTML = PIN_SVG; // static, trusted SVG constant
    return fb;
  }

  private singleMarker(p: IssuePoint, size = 52): L.Marker {
    const tile = el('div', `tile single${size < 34 ? ' is-small' : ''}${p.approximate ? ' is-approx' : ''}`);
    tile.style.setProperty('--tile', `${size}px`);
    const dot = el('span', 'status-dot');
    dot.style.background = displayStatusMeta(p.status).color;
    tile.append(this.tileInner(p, 'tile-photo', 'tile-fallback'), dot);
    if (p.approximate) tile.append(el('span', 'approx-badge', '~'));
    const half = Math.round(size / 2);
    const marker = L.marker([p.latitude, p.longitude], {
      icon: L.divIcon({ className: 'tile-icon', html: tile, iconSize: [size, size], iconAnchor: [half, half] }),
      keyboard: false,
      title: p.title
    });
    marker.bindPopup(() => this.popupEl(p), { className: 'issue-pop', closeButton: true, minWidth: 230, maxWidth: 230, offset: [0, -8] });
    return marker;
  }

  private clusterMarker(members: IssuePoint[], size = 52): L.Marker {
    let lat = 0, lng = 0;
    for (const m of members) { lat += m.latitude; lng += m.longitude; }
    lat /= members.length; lng /= members.length;
    const rep = members.find((m) => m.photoUrl) ?? members[0];
    // A cluster reads best a touch larger than a single pin, so the count stays legible.
    const cs = Math.min(56, size + 6);
    const tile = el('div', 'tile cluster');
    tile.style.setProperty('--tile', `${cs}px`);
    tile.append(this.tileInner(rep, 'tile-photo', 'tile-fallback'), el('span', 'cluster-veil'), el('span', 'cluster-count', String(members.length)));
    const half = Math.round(cs / 2);
    const marker = L.marker([lat, lng], {
      icon: L.divIcon({ className: 'tile-icon', html: tile, iconSize: [cs, cs], iconAnchor: [half, half] }),
      keyboard: false
    });
    marker.on('click', () => {
      const map = this.map!;
      map.setView([lat, lng], Math.min(map.getZoom() + 2, map.getMaxZoom()));
    });
    return marker;
  }

  /** Issue popup card, built as DOM; "View details" is a helm link button. */
  private popupEl(p: IssuePoint): HTMLElement {
    const meta = displayStatusMeta(p.status);
    const wrap = el('div');
    wrap.append(this.tileInner(p, 'ip-photo', 'ip-photo fallback', 'div'));
    const body = el('div', 'ip-body');
    const badge = el('span', 'ip-badge', this.i18n.t(meta.label));
    badge.style.background = meta.color;
    const metaRow = el('p', 'ip-meta');
    if (p.categoryName) metaRow.append(el('span', '', p.categoryName));
    if (p.districtName) metaRow.append(el('span', '', p.districtName));
    body.append(badge, el('p', 'ip-title', p.title), metaRow);
    if (p.approximate) body.append(el('p', 'ip-approx', this.i18n.t('Approximate — no exact GPS pin; shown at the constituency centre')));
    const link = popupButton('ip-link', 'link', `${this.i18n.t('View details')} ›`);
    link.addEventListener('click', () => this.zone.run(() => { this.selectPoint.emit(p.id); this.map?.closePopup(); }));
    body.append(link);
    wrap.append(body);
    return wrap;
  }

  // ── Persistence helpers ──────────────────────────────────────────────────────

  private readSaved<T extends string>(key: string, allowed: T[], fallback: T): T {
    try {
      const v = localStorage.getItem(key);
      if (v && (allowed as string[]).includes(v)) return v as T;
    } catch { /* private mode */ }
    return fallback;
  }

  private save(key: string, value: string): void {
    try { localStorage.setItem(key, value); } catch { /* ignore */ }
  }
}
