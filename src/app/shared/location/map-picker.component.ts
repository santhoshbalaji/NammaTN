import { AfterViewInit, ChangeDetectorRef, Component, ElementRef, OnDestroy, ViewChild, computed, effect, inject, input, output, signal, untracked, ChangeDetectionStrategy } from '@angular/core';
import * as L from 'leaflet';
import { ThemeService } from '../../core/theme/theme.service';
import { MapFrameComponent, type MapBasemap, type MapLegendGroup } from '../../ui/map/map-frame.component';
import { MapFit, TN_BOUNDS, basemapLayer, createTnMap } from '../../ui/map/tn-map';
import { outerRingsOf, pointInFeatureCollection } from './point-in-polygon';
import { injectMapI18n } from '../../ui/map/map.i18n';

/**
 * Opt-in map picker: a real street map (Leaflet + OpenStreetMap) with a draggable
 * pin. Tapping the map or dragging the pin emits a lat/lng, which the report form
 * reverse-resolves into a district/constituency/taluk/village. Created on demand
 * so it never affects the default 30-second flow.
 *
 * With an optional `boundary` (a single AC's GeoJSON, passed by a constituency
 * portal's locked report), the map is framed to that seat, everything outside is
 * dimmed, panning is fenced, and the pin can only be dropped inside the seat.
 */
@Component({
  selector: 'app-map-picker',
  imports: [MapFrameComponent],
  // The shared map frame (home + zoom bottom-right, Layers, legend chip). Picking
  // an exact spot needs streets, so this is the one map whose default basemap
  // is street tiles (CARTO when configured, else OpenStreetMap).
  template: `
    <div class="picker" [class.osm]="osm()">
      <ui-map-frame class="map" size="compact" [basemaps]="['streets', 'satellite']" [basemap]="basemap()" (basemapChange)="setBasemap($event)"
        [legend]="legend()">
        <div #mapEl class="ui-map-canvas" role="application" [attr.aria-label]="i18n.t('Pick a location on the map')"></div>
      </ui-map-frame>
      @if (outside()) {
        <p class="hint warn">{{ i18n.t('That spot is outside this constituency — pick a spot inside it.') }}</p>
      } @else {
        <p class="hint">{{ boundary() ? i18n.t('Pick a spot inside the highlighted constituency.') : i18n.t('Tap the map or drag the pin to the exact spot.') }}</p>
      }
    </div>
  `,
  changeDetection: ChangeDetectionStrategy.Eager,
  styles: [
    `
      .picker { display: flex; flex-direction: column; gap: 0.4rem; }
      .map { height: 18rem; min-height: 18rem; z-index: 0; }
      .hint { font-size: 0.78rem; color: var(--text-muted); margin: 0; }
      .hint.warn { color: var(--brand); font-weight: 700; }
      :host ::ng-deep .pick-pin { line-height: 0; filter: drop-shadow(0 2px 2px var(--surface-backdrop)); cursor: grab; }
      :host ::ng-deep .pick-pin svg { width: 28px; height: 28px; display: block; }
      :host ::ng-deep .pick-pin .pin-body { fill: var(--brand-fill); stroke: var(--text-inverse); stroke-width: 1.5; }
      :host ::ng-deep .pick-pin .pin-dot { fill: var(--civic); }
      /* OSM has no dark style: in dark mode, invert the street tiles only (not
         the pin, outline or mask) into a dark map that keeps OSM's detail. */
      :host-context([data-theme='dark']) .osm ::ng-deep .leaflet-tile-pane {
        filter: invert(1) hue-rotate(180deg) brightness(0.92) contrast(0.88) saturate(0.55);
      }
      :host-context([data-theme='dark']) ::ng-deep .leaflet-container { background: var(--surface-page); }
    `
  ]
})
export class MapPickerComponent implements AfterViewInit, OnDestroy {
  readonly i18n = injectMapI18n();
  private readonly cdr = inject(ChangeDetectorRef);
  private readonly theme = inject(ThemeService);
  readonly basemap = signal<MapBasemap>('streets');
  /** Using the OpenStreetMap fallback (no CARTO key) — dark mode inverts those tiles. */
  readonly osm = signal(false);
  readonly legend = computed<MapLegendGroup[]>(() => [{
    title: this.i18n.t('Map'),
    rows: [
      { label: this.i18n.t('Report location'), color: 'var(--brand-fill)' },
      ...(this.boundary() ? [{ label: this.i18n.t('Constituency boundary'), color: 'var(--brand)', mark: 'line' as const }] : []),
    ],
  }]);
  private tiles?: L.TileLayer;
  private fit?: MapFit;
  @ViewChild('mapEl') mapEl!: ElementRef<HTMLDivElement>;

  readonly lat = input<number | null>(null);
  readonly lng = input<number | null>(null);
  /** Optional AC boundary — when set, the map is framed to it, everything
   *  outside is dimmed, and the pin can only be dropped inside it. */
  readonly boundary = input<GeoJSON.FeatureCollection | null>(null);
  readonly picked = output<{ lat: number; lng: number }>();

  /** Momentary "outside the boundary" warning after a rejected pick. */
  readonly outside = signal(false);

  private map?: L.Map;
  private marker?: L.Marker;
  private maskLayer?: L.Polygon;
  private outlineLayer?: L.GeoJSON;
  private lastValid?: L.LatLng;
  private dragFrom?: L.LatLng;
  private outsideTimer?: ReturnType<typeof setTimeout>;

  constructor() {
    // The boundary may arrive after the map is built (async fetch) — re-apply.
    effect(() => {
      const b = this.boundary();
      if (this.map) this.applyBoundary(b);
    });
    effect(() => {
      this.theme.isDark();
      untracked(() => this.applyTiles());
    });
  }

  ngAfterViewInit(): void {
    const hasStart = this.lat() != null && this.lng() != null;
    // Default view: centre of Tamil Nadu when no pin yet.
    const start: L.LatLngExpression = hasStart ? [this.lat()!, this.lng()!] : [11.1271, 78.6569];

    this.map = createTnMap(this.mapEl.nativeElement, {
      homeLabel: this.i18n.t('Back to the pin'),
      onHome: () => this.home(),
      maxZoom: 19,
      maxBounds: null,
      minZoom: 5,
    }).setView(start, hasStart ? 15 : 7);
    this.fit = new MapFit(this.map);
    this.applyTiles();

    // A CSS pin (divIcon) avoids Leaflet's broken default-marker image paths.
    // Token-coloured SVG pin (brand fill + slate dot) so it follows the palette
    // and dark mode; the 📍 emoji rendered as a fixed red glyph.
    const pin = '<svg viewBox="0 0 24 24" aria-hidden="true"><path class="pin-body" d="M12 23c-3-4.5-7-9-7-14a7 7 0 1 1 14 0c0 5-4 9.5-7 14z"/><circle class="pin-dot" cx="12" cy="9" r="2.8"/></svg>';
    const icon = L.divIcon({ className: 'pick-pin', html: pin, iconSize: [28, 28], iconAnchor: [14, 27] });
    this.marker = L.marker(start, { draggable: true, icon }).addTo(this.map);
    if (hasStart) this.lastValid = L.latLng(this.lat()!, this.lng()!);

    this.marker.on('dragstart', () => { this.dragFrom = this.marker!.getLatLng(); });
    this.marker.on('dragend', () => this.tryCommit(this.marker!.getLatLng(), true));
    this.map.on('click', (e: L.LeafletMouseEvent) => this.tryCommit(e.latlng, false));

    this.applyBoundary(this.boundary());

    // The picker mounts inside a just-revealed container — recompute tile layout.
    setTimeout(() => this.map?.invalidateSize(), 0);
  }

  setBasemap(b: MapBasemap): void {
    this.basemap.set(b);
    this.applyTiles();
  }

  /** Street tiles: CARTO when configured, else OpenStreetMap; or satellite. */
  private applyTiles(): void {
    if (!this.map) return;
    if (this.tiles) this.map.removeLayer(this.tiles);
    let next = basemapLayer(this.basemap(), this.theme.isDark());
    const osm = !next && this.basemap() === 'streets';
    if (osm) next = L.tileLayer('https://{s}.tile.openstreetmap.org/{z}/{x}/{y}.png', { maxZoom: 19, attribution: '© OpenStreetMap contributors' });
    this.osm.set(osm);
    this.tiles = next ?? undefined;
    this.tiles?.addTo(this.map).bringToBack();
  }

  /** Home: the seat (portal), else the pin, else the whole state. */
  private home(): void {
    const map = this.map;
    if (!map) return;
    const b = this.outlineLayer?.getBounds();
    if (b?.isValid()) { map.fitBounds(b, { padding: [12, 12] }); return; }
    if (this.lastValid) { map.setView(this.lastValid, 15); return; }
    this.fit?.fit(TN_BOUNDS, { padding: [8, 8], animate: true });
  }

  /** Accept a candidate point only when it falls inside the boundary (if any). */
  private tryCommit(ll: L.LatLng, fromDrag: boolean): void {
    const b = this.boundary();
    if (b && !pointInFeatureCollection(b, ll.lng, ll.lat)) {
      // Revert the marker and warn — never emit an out-of-bounds point.
      const revert = this.lastValid ?? this.dragFrom;
      if (revert) this.marker!.setLatLng(revert);
      this.flashOutside();
      return;
    }
    if (!fromDrag) this.marker!.setLatLng(ll);
    this.lastValid = ll;
    this.outside.set(false);
    this.emit();
  }

  private flashOutside(): void {
    this.outside.set(true);
    if (this.outsideTimer) clearTimeout(this.outsideTimer);
    this.outsideTimer = setTimeout(() => { this.outside.set(false); this.cdr.markForCheck(); }, 3000);
  }

  /** Draw (or clear) the AC framing: outside-dimming mask, crimson outline, and
   *  a fenced view. Idempotent — safe to call again when the boundary changes. */
  private applyBoundary(fc: GeoJSON.FeatureCollection | null): void {
    const map = this.map;
    if (!map) return;
    if (this.maskLayer) { map.removeLayer(this.maskLayer); this.maskLayer = undefined; }
    if (this.outlineLayer) { map.removeLayer(this.outlineLayer); this.outlineLayer = undefined; }
    if (!fc || !fc.features?.length) return;

    const gj = L.geoJSON(fc);
    const bounds = gj.getBounds();
    if (!bounds.isValid()) return;

    // Dim everything outside the AC: a world rectangle with the seat punched out.
    const world: L.LatLngExpression[] = [[-89, -179.9], [-89, 179.9], [89, 179.9], [89, -179.9]];
    const holes = outerRingsOf(fc).map((r) => r.map(([lng, lat]) => [lat, lng] as L.LatLngExpression));
    // Leaflet draws SVG attributes, so read the themed tokens (dark mode tracks).
    const css = getComputedStyle(this.mapEl.nativeElement);
    const token = (name: string) => css.getPropertyValue(name).trim() || 'currentColor';
    this.maskLayer = L.polygon([world, ...holes], { stroke: false, fillColor: token('--stone-950'), fillOpacity: 0.55, interactive: false }).addTo(map);

    // Crisp brand-crimson outline.
    const brand = token('--brand');
    this.outlineLayer = L.geoJSON(fc, { interactive: false, style: { color: brand, weight: 2, opacity: 0.95, fill: false } }).addTo(map);

    // Frame + fence the view to the seat so only it is in play.
    const fitZoom = map.getBoundsZoom(bounds);
    map.fitBounds(bounds, { padding: [12, 12] });
    map.setMaxBounds(bounds.pad(0.4));
    map.setMinZoom(Math.max(0, fitZoom - 1));

    // Nudge an out-of-bounds default pin to a sensible spot inside the seat.
    // (No emit — the user still explicitly picks their exact spot.)
    if (this.marker) {
      const m = this.marker.getLatLng();
      if (!pointInFeatureCollection(fc, m.lng, m.lat)) {
        const c = bounds.getCenter();
        const anchor = pointInFeatureCollection(fc, c.lng, c.lat) ? c : this.firstInside(fc) ?? c;
        this.marker.setLatLng(anchor);
      }
    }
  }

  /** Best-effort guaranteed-inside point: the centroid of the first ring that
   *  actually contains it (handles concave seats where bounds-centre is outside). */
  private firstInside(fc: GeoJSON.FeatureCollection): L.LatLng | null {
    for (const r of outerRingsOf(fc)) {
      if (!r.length) continue;
      let sx = 0, sy = 0;
      for (const [x, y] of r) { sx += x; sy += y; }
      const cx = sx / r.length, cy = sy / r.length;
      if (pointInFeatureCollection(fc, cx, cy)) return L.latLng(cy, cx);
    }
    return null;
  }

  private emit(): void {
    const ll = this.marker!.getLatLng();
    this.picked.emit({ lat: +ll.lat.toFixed(5), lng: +ll.lng.toFixed(5) });
  }

  ngOnDestroy(): void {
    if (this.outsideTimer) clearTimeout(this.outsideTimer);
    this.map?.remove();
  }
}
