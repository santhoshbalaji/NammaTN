import {
  AfterViewInit,
  ChangeDetectionStrategy,
  Component,
  ElementRef,
  NgZone,
  OnDestroy,
  PLATFORM_ID,
  booleanAttribute,
  effect,
  inject,
  input,
  model,
  output,
  untracked,
  viewChild,
} from '@angular/core';
import { isPlatformBrowser } from '@angular/common';
import { HttpClient } from '@angular/common/http';
import * as L from 'leaflet';
import { ThemeService } from '../../core/theme/theme.service';
import { clearTokenColorCache, tokenColor } from '../../core/theme/token-color';
import { MapFrameComponent, MapLayersDirective, type MapBasemap, type MapLegendGroup } from '../../ui/map/map-frame.component';
import {
  MapFit, TN_BOUNDS, TN_DISTRICTS_GEOJSON, createTnMap, escMapText, observeMapSize, swapBasemap, tnOutlineStyle,
} from '../../ui/map/tn-map';
import { injectMapI18n } from '../../ui/map/map.i18n';

/** One marker on a point map. Colours are token names (`--earth-teal`). */
export interface MapPoint<T = unknown> {
  id: string | number;
  lat: number;
  lng: number;
  /** Fill token. */
  color: string;
  radius?: number;
  /** Text in the pin (a stop number): draws a round badge instead of a dot. */
  label?: string;
  /** A labelled pin that stands out from the others. */
  active?: boolean;
  /** Outline token (default: the white pin stroke). */
  ring?: string;
  ringWeight?: number;
  fillOpacity?: number;
  /** A soft halo behind the marker (flagship sites) — token. */
  halo?: string;
  /** Tooltip: title · sub · alert — the alert text reads in the critical colour. */
  title: string;
  sub?: string;
  alert?: string;
  /** District name — used by `focusFirst` to frame the point's district. */
  district?: string | null;
  data?: T;
}

/**
 * `app-tn-point-map` — the public point map on the shared frame: the bare TN
 * district outline, one circle marker per point, an optional polyline layer
 * (rivers), and the standard controls (count pill, Layers, Legend, home +
 * zoom). Client-only: hosts defer it behind `@defer (when isBrowser)`.
 *
 *   <app-tn-point-map size="fill" flush [points]="pts()" [legend]="legend()"
 *     [countLabel]="i18n.t('sites on the map')" (pointClick)="open($event)" />
 *
 * `focusFirst` (site pages): frame the first point's district, with district
 * name labels; home returns there. `fitTo` frames a subset (a district view)
 * and home returns to the whole state when it clears.
 */
@Component({
  selector: 'app-tn-point-map',
  imports: [MapFrameComponent, MapLayersDirective],
  changeDetection: ChangeDetectionStrategy.OnPush,
  host: { class: 'app-tn-point-map' },
  template: `
    <ui-map-frame [size]="size()" [flush]="flush()" [count]="focusFirst() || hideCount() ? null : points().length" [countLabel]="countLabel()" [note]="focusFirst() ? '' : note()"
      [legend]="legend()" [(legendOpen)]="legendOpen" [basemaps]="basemaps()" [(basemap)]="basemap">
      <div #canvas class="ui-map-canvas" role="img" [attr.aria-label]="ariaLabel()"></div>
      @if (layers()) { <div uiMapLayers><ng-content select="[mapLayers]" /></div> }
      <ng-content select="[uiMapOverlay]" />
    </ui-map-frame>
  `,
  styles: [`:host { display: block; width: 100%; height: 100%; }`],
})
export class TnPointMapComponent<T = unknown> implements AfterViewInit, OnDestroy {
  private readonly http = inject(HttpClient);
  private readonly zone = inject(NgZone);
  private readonly theme = inject(ThemeService);
  readonly i18n = injectMapI18n();
  private readonly isBrowser = isPlatformBrowser(inject(PLATFORM_ID));
  private readonly canvas = viewChild.required<ElementRef<HTMLElement>>('canvas');

  readonly points = input<readonly MapPoint<T>[]>([]);
  /** Optional polyline overlay (e.g. a district's rivers). */
  readonly lines = input<GeoJSON.FeatureCollection | null>(null);
  readonly linesColor = input('--water-2');
  /** Dashed lines: a sequence of places, not a road. */
  readonly linesDashed = input(false, { transform: booleanAttribute });
  readonly showLines = input(true);
  readonly legend = input<readonly MapLegendGroup[]>([]);
  readonly legendOpen = model(false);
  readonly countLabel = input('');
  /** No point count: `note` says what the map shows. */
  readonly hideCount = input(false, { transform: booleanAttribute });
  readonly note = input('');
  readonly ariaLabel = input('');
  readonly size = input<'fill' | 'section' | 'compact'>('fill');
  readonly flush = input(false, { transform: booleanAttribute });
  readonly basemaps = input<readonly MapBasemap[]>(['outline', 'streets']);
  readonly basemap = model<MapBasemap>('outline');
  /** The host projects `[mapLayers]` toggles into the Layers menu. */
  readonly layers = input(false, { transform: booleanAttribute });
  /** Site-page locator: frame the first point's district (with name labels). */
  readonly focusFirst = input(false, { transform: booleanAttribute });
  /** Frame these places whenever they change (a district view); null/empty = all of TN. */
  readonly fitTo = input<readonly { latitude: number; longitude: number }[] | null>(null);
  readonly maxZoom = input(14);
  /** "You are here" pin (Near me). */
  readonly here = input<{ latitude: number; longitude: number } | null>(null);

  readonly pointClick = output<MapPoint<T>>();

  private map?: L.Map;
  private fit?: MapFit;
  private tiles?: L.TileLayer;
  private outline?: L.GeoJSON;
  private outlineFc?: GeoJSON.FeatureCollection;
  private markers?: L.LayerGroup;
  private lineLayer?: L.GeoJSON;
  private hereMarker?: L.CircleMarker;
  private ro?: ResizeObserver;

  constructor() {
    effect(() => {
      const pts = this.points();
      untracked(() => {
        if (!this.map) return;
        this.renderMarkers(pts);
        if (this.focusFirst()) this.frameFirst();
      });
    });
    effect(() => {
      const h = this.here();
      untracked(() => this.renderHere(h));
    });
    effect(() => {
      const places = this.fitTo();
      untracked(() => {
        if (!this.fit) return;
        if (places?.length) this.frameTo(places);
        else if (this.framed) { this.framed = false; this.fit.goHome(); }
      });
    });
    effect(() => {
      const fc = this.lines();
      const show = this.showLines();
      untracked(() => this.renderLines(show ? fc : null));
    });
    // Theme / basemap: swap tiles, repaint tokens (Leaflet styles are literal strings).
    effect(() => {
      const dark = this.theme.isDark();
      const b = this.basemap();
      untracked(() => {
        if (!this.map) return;
        clearTokenColorCache();
        this.tiles = swapBasemap(this.map, this.tiles, b, dark);
        this.outline?.setStyle(() => tnOutlineStyle(false, !!this.tiles));
        this.renderMarkers(this.points());
        this.renderLines(this.showLines() ? this.lines() : null);
      });
    });
  }

  ngAfterViewInit(): void {
    if (!this.isBrowser) return;
    this.zone.runOutsideAngular(() => this.init());
  }

  ngOnDestroy(): void {
    this.ro?.disconnect();
    this.map?.remove();
    this.map = undefined;
  }

  /** List → map: fly to one point (by id). */
  flyTo(id: string | number, zoom = 11): void {
    const p = this.points().find((x) => x.id === id);
    if (p && this.fit) this.fit.flyTo([p.lat, p.lng], zoom);
  }

  private framed = false;

  /** Frame a set of places (e.g. a district's tanks). */
  private frameTo(places: readonly { latitude: number; longitude: number }[]): void {
    const pts = places.filter((p) => p.latitude && p.longitude);
    if (!this.fit || !pts.length) return;
    this.framed = true;
    const b = L.latLngBounds(pts.map((p) => [p.latitude, p.longitude] as [number, number]));
    const target = pts.length === 1 ? L.latLng(pts[0].latitude, pts[0].longitude).toBounds(30000) : b.pad(0.12);
    this.fit.fit(target, { maxZoom: 12, padding: [16, 16], animate: true });
  }

  private renderHere(h: { latitude: number; longitude: number } | null): void {
    this.hereMarker?.remove();
    this.hereMarker = undefined;
    if (!this.map || !h) return;
    this.hereMarker = L.circleMarker([h.latitude, h.longitude], {
      radius: 7, color: tokenColor('--surface-card'), weight: 2.5, fillColor: tokenColor('--brand'), fillOpacity: 1, interactive: false,
    }).addTo(this.map);
  }

  private init(): void {
    const el = this.canvas().nativeElement;
    const map = createTnMap(el, {
      homeLabel: this.i18n.t('Reset to Tamil Nadu view'),
      onHome: () => this.fit?.goHome(),
      maxZoom: this.maxZoom(),
      maxBounds: TN_BOUNDS.pad(0.25),
    });
    this.map = map;
    this.fit = new MapFit(map);
    this.fit.setHome(TN_BOUNDS, { padding: [10, 8] });
    this.tiles = swapBasemap(map, undefined, this.basemap(), this.theme.isDark());
    this.markers = L.layerGroup().addTo(map);
    this.ro = observeMapSize(map, el, this.fit);
    this.loadOutline();
    this.renderMarkers(this.points());
    this.renderLines(this.showLines() ? this.lines() : null);
    const places = this.fitTo();
    if (places?.length) this.frameTo(places);
    this.renderHere(this.here());
  }

  private loadOutline(): void {
    this.http.get<GeoJSON.FeatureCollection>(TN_DISTRICTS_GEOJSON).subscribe({
      next: (fc) => {
        if (!this.map) return;
        this.outlineFc = fc;
        const labels = this.focusFirst();
        this.outline = L.geoJSON(fc, {
          style: () => tnOutlineStyle(false, !!this.tiles),
          interactive: false,
          onEachFeature: (f, lyr) => {
            if (!labels) return;
            const name = String((f.properties as Record<string, unknown> | null)?.['district'] ?? '');
            if (name) (lyr as L.Polygon).bindTooltip(escMapText(name), { permanent: true, direction: 'center', className: 'umap-label' });
          },
        }).addTo(this.map);
        this.outline.bringToBack();
        this.tiles?.bringToBack();
        if (this.focusFirst()) this.frameFirst();
      },
      error: () => {},
    });
  }

  /** Locator: frame the whole district the first point sits in (town view fallback). */
  private frameFirst(): void {
    const p = this.points()[0];
    if (!p || !this.fit) return;
    const norm = (s: string) => s.toLowerCase().replace(/[^a-z]/g, '').replace(/^the/, '');
    let bounds: L.LatLngBounds | undefined;
    if (p.district && this.outlineFc) {
      const f = this.outlineFc.features.find((ft) => norm(String((ft.properties as Record<string, unknown> | null)?.['district'] ?? '')) === norm(p.district!));
      if (f) bounds = L.geoJSON(f).getBounds();
    }
    const target = bounds?.isValid() ? bounds : L.latLng(p.lat, p.lng).toBounds(16000);
    this.fit.setHome(target, { padding: [16, 16] });
  }

  private renderMarkers(pts: readonly MapPoint<T>[]): void {
    if (!this.map || !this.markers) return;
    this.markers.clearLayers();
    const stroke = tokenColor('--map-pin-stroke');
    for (const p of pts) {
      if (!p.lat || !p.lng) continue;
      const r = p.radius ?? 5.5;
      if (p.halo) {
        this.markers.addLayer(L.circleMarker([p.lat, p.lng], {
          radius: r + 4, stroke: false, fillColor: tokenColor(p.halo), fillOpacity: 0.45, interactive: false,
        }));
      }
      const m = p.label ? this.labelPin(p) : L.circleMarker([p.lat, p.lng], {
        radius: r,
        color: p.ring ? tokenColor(p.ring) : stroke,
        weight: p.ringWeight ?? 1.6,
        opacity: 1,
        fillColor: tokenColor(p.color),
        fillOpacity: p.fillOpacity ?? 0.9,
      });
      const tip =
        `<span class="tip-n">${escMapText(p.title)}</span>` +
        (p.sub ? ` · <span class="tip-c">${escMapText(p.sub)}</span>` : '') +
        (p.alert ? ` · <span class="tip-x">${escMapText(p.alert)}</span>` : '');
      m.bindTooltip(tip, { direction: 'top', opacity: 1 });
      m.on('click', () => this.zone.run(() => this.pointClick.emit(p)));
      this.markers.addLayer(m);
    }
  }

  private labelPin(p: MapPoint<T>): L.Marker {
    const size = p.active ? 30 : 24;
    return L.marker([p.lat, p.lng], {
      icon: L.divIcon({ className: `umap-num${p.active ? ' active' : ''}`, html: escMapText(p.label!), iconSize: [size, size] }),
      keyboard: false,
      zIndexOffset: p.active ? 500 : 0,
    });
  }

  private renderLines(fc: GeoJSON.FeatureCollection | null): void {
    if (!this.map) return;
    this.lineLayer?.remove();
    this.lineLayer = undefined;
    if (!fc?.features?.length) return;
    const color = tokenColor(this.linesColor());
    this.lineLayer = L.geoJSON(fc, { style: () => ({ color, weight: this.linesDashed() ? 2.5 : 1.6, opacity: 0.85, dashArray: this.linesDashed() ? '2 7' : undefined }), interactive: false }).addTo(this.map);
    this.lineLayer.bringToBack();
    this.outline?.bringToBack();
    this.tiles?.bringToBack();
  }
}
