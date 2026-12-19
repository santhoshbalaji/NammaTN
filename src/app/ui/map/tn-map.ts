/**
 * Leaflet side of the shared map frame (`ui-map-frame`): one way to create a
 * Tamil Nadu map, place its controls, fit it, swap its basemap and draw the
 * bare TN outline. Import this only from lazy, client-only code (it pulls in
 * Leaflet); the frame component itself does not.
 */
import * as L from 'leaflet';
import { CARTO_ATTRIBUTION, cartoTileUrl } from '../../core/maps/carto-basemap';
import { tokenColor } from '../../core/theme/token-color';
import type { MapBasemap } from './map-frame.component';

/** Tamil Nadu's extent — every public map frames (and clamps panning to) this. */
export const TN_CENTER: L.LatLngExpression = [11.05, 78.5];
export const TN_BOUNDS = L.latLngBounds([7.9, 76.0], [13.7, 80.6]);

/** Bundled district outline — the default "bare TN" shape for point maps. */
export const TN_DISTRICTS_GEOJSON = '/geo/tn-districts.geojson';

const HOME_SVG =
  '<svg viewBox="0 0 24 24" width="16" height="16" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" ' +
  'stroke-linejoin="round" aria-hidden="true"><path d="M3 9.5 12 3l9 6.5"/><path d="M5 10v10h14V10"/></svg>';

export interface TnMapOptions {
  /** Translated label for the home button ("Reset to Tamil Nadu view"). */
  homeLabel: string;
  /** What "home" does — usually `fit.home()`. */
  onHome: () => void;
  minZoom?: number;
  maxZoom?: number;
  /** Pan clamp. Default: TN padded 20%. `null` = no clamp. */
  maxBounds?: L.LatLngBounds | null;
  zoomAnimation?: boolean;
  fadeAnimation?: boolean;
  /** Extra Leaflet map options (rarely needed). */
  extra?: L.MapOptions;
}

/**
 * Create a map with the standard frame controls: zoom bottom-right and a home
 * button directly above it, attribution bottom-right, no top-left zoom.
 */
export function createTnMap(el: HTMLElement, o: TnMapOptions): L.Map {
  const map = L.map(el, {
    zoomControl: false,
    attributionControl: true,
    minZoom: o.minZoom ?? 6,
    maxZoom: o.maxZoom ?? 18,
    zoomSnap: 0,
    maxBounds: o.maxBounds === null ? undefined : (o.maxBounds ?? TN_BOUNDS.pad(0.2)),
    maxBoundsViscosity: 0.75,
    zoomAnimation: o.zoomAnimation ?? true,
    fadeAnimation: o.fadeAnimation ?? true,
    ...o.extra,
  }).setView(TN_CENTER, 7);
  // In a bottom corner Leaflet stacks later controls higher: home lands above zoom.
  L.control.zoom({ position: 'bottomright' }).addTo(map);
  addHomeControl(map, o.homeLabel, o.onHome);
  return map;
}

/** The home / reset-view button (also used by maps that build their own L.map). */
export function addHomeControl(map: L.Map, label: string, onHome: () => void): void {
  const Home = L.Control.extend({
    options: { position: 'bottomright' as L.ControlPosition },
    onAdd: () => {
      const box = L.DomUtil.create('div', 'leaflet-bar umap-home');
      const a = L.DomUtil.create('a', '', box) as HTMLAnchorElement;
      a.href = '#';
      a.title = label;
      a.setAttribute('role', 'button');
      a.setAttribute('aria-label', label);
      a.innerHTML = HOME_SVG;
      L.DomEvent.disableClickPropagation(box);
      L.DomEvent.on(a, 'click', (e) => { L.DomEvent.stop(e); onHome(); });
      return box;
    },
  });
  new Home().addTo(map);
}

/**
 * Remembers the intended framing and re-applies it once the container has a
 * real size, and again after a large resize. Leaflet fits against its cached
 * size, so a map created inside a still-collapsed box (a deferred block, a
 * loading list, the mobile List|Map toggle) otherwise stays framed on a
 * corner of the state — the /natural-resources "empty corner" bug.
 */
export class MapFit {
  private target: { bounds: L.LatLngBounds; opts: L.FitBoundsOptions } = { bounds: TN_BOUNDS, opts: { padding: [8, 8] } };
  private home: { bounds: L.LatLngBounds; opts: L.FitBoundsOptions } = this.target;
  private fittedAt = { x: 0, y: 0 };

  constructor(private readonly map: L.Map) {}

  /** Frame `bounds` now (or as soon as the map is sized) and keep it as the target. */
  fit(bounds: L.LatLngBounds, opts: L.FitBoundsOptions = { padding: [8, 8] }): void {
    if (!bounds.isValid()) return;
    this.target = { bounds, opts };
    this.apply(opts.animate ?? false);
  }

  /** Set what the home button returns to (default: all of Tamil Nadu) and go there. */
  setHome(bounds: L.LatLngBounds, opts: L.FitBoundsOptions = { padding: [8, 8] }): void {
    this.home = { bounds, opts };
    this.fit(bounds, opts);
  }

  /** Home button: back to the home framing. */
  goHome(): void {
    this.target = this.home;
    this.apply(true);
  }

  /** Point at one place (list → "show on map"); a resize no longer refits. */
  flyTo(latlng: L.LatLngExpression, zoom: number): void {
    this.fittedAt = this.size();
    this.map.flyTo(latlng, Math.max(this.map.getZoom(), zoom), { duration: 0.6 });
  }

  /** Call after every container resize (see `observeMapSize`). */
  onResize(): void {
    const s = this.size();
    if (s.x === 0 || s.y === 0) return;
    if (Math.abs(s.x - this.fittedAt.x) > 60 || Math.abs(s.y - this.fittedAt.y) > 60) this.apply(false);
  }

  private apply(animate: boolean): void {
    this.map.invalidateSize({ animate: false });
    const s = this.size();
    if (s.x === 0 || s.y === 0) return; // not laid out yet — onResize() retries
    this.fittedAt = s;
    this.map.fitBounds(this.target.bounds, { ...this.target.opts, animate });
  }

  private size(): { x: number; y: number } {
    const s = this.map.getSize();
    return { x: s.x, y: s.y };
  }
}

/** Keep Leaflet's size in step with the container (deferred a frame so the
 *  observe → resize cycle can't thrash), then let `fit` re-frame. */
export function observeMapSize(map: L.Map, el: HTMLElement, fit?: MapFit, after?: () => void): ResizeObserver {
  const ro = new ResizeObserver(() =>
    requestAnimationFrame(() => {
      map.invalidateSize({ animate: false });
      fit?.onResize();
      after?.();
    }),
  );
  ro.observe(el);
  setTimeout(() => { map.invalidateSize(); fit?.onResize(); }, 0);
  return ro;
}

const ESRI_ATTRIBUTION = 'Tiles &copy; Esri — Source: Esri, Maxar, Earthstar Geographics';
const TOPO_ATTRIBUTION =
  'Map data: &copy; <a href="https://www.openstreetmap.org/copyright">OpenStreetMap</a>, SRTM | &copy; <a href="https://opentopomap.org">OpenTopoMap</a> (CC-BY-SA)';

/** Tile layer for a basemap, or null for `outline` (and for streets without a CARTO key). */
export function basemapLayer(key: MapBasemap, dark: boolean): L.TileLayer | null {
  switch (key) {
    case 'streets': {
      const url = cartoTileUrl(dark);
      return url ? L.tileLayer(url, { attribution: CARTO_ATTRIBUTION, subdomains: 'abcd', maxZoom: 19, maxNativeZoom: 19, detectRetina: true }) : null;
    }
    case 'satellite':
      return L.tileLayer('https://server.arcgisonline.com/ArcGIS/rest/services/World_Imagery/MapServer/tile/{z}/{y}/{x}', {
        attribution: ESRI_ATTRIBUTION, maxZoom: 18, maxNativeZoom: 18, detectRetina: true,
      });
    case 'terrain':
      return L.tileLayer('https://{s}.tile.opentopomap.org/{z}/{x}/{y}.png', {
        attribution: TOPO_ATTRIBUTION, subdomains: 'abc', maxZoom: 17, maxNativeZoom: 17, detectRetina: true,
      });
    default:
      return null;
  }
}

/** Replace `current` with the tiles for `key` (kept beneath every data layer). */
export function swapBasemap(map: L.Map, current: L.TileLayer | undefined, key: MapBasemap, dark: boolean): L.TileLayer | undefined {
  if (current) map.removeLayer(current);
  const next = basemapLayer(key, dark);
  if (!next) return undefined;
  next.addTo(map);
  next.bringToBack();
  return next;
}

/**
 * The bare-TN outline style (the /issues board look): crimson boundary with a
 * faint crimson fill, so Tamil Nadu's own shape is the map. `fine` = thinner
 * strokes for dense layers (constituencies, taluks). On a street basemap the
 * outline steps back to a neutral line so the streets stay readable.
 */
export function tnOutlineStyle(fine = false, onTiles = false): L.PathOptions {
  if (onTiles) {
    return { color: tokenColor('--mapline-strong'), weight: fine ? 0.8 : 1.2, opacity: 0.8, fillColor: tokenColor('--map-cat-dim'), fillOpacity: 0.04 };
  }
  const brand = tokenColor('--brand');
  return { color: brand, weight: fine ? 0.7 : 1.1, opacity: 0.55, fillColor: brand, fillOpacity: 0.06 };
}

/** HTML-escape for tooltip strings. */
export const escMapText = (v: unknown): string =>
  String(v ?? '').replace(/[&<>"']/g, (c) => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;' }[c]!));
