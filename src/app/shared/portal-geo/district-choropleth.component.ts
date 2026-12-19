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
import * as L from 'leaflet';
import { ThemeService } from '../../core/theme/theme.service';
import { tokenColor, tokenColors } from '../../core/theme/token-color';
import { MapFrameComponent, rampLegend, type MapLegendGroup } from '../../ui/map/map-frame.component';
import { MapFit, TN_BOUNDS, TN_DISTRICTS_GEOJSON, createTnMap, observeMapSize } from '../../ui/map/tn-map';
import { injectMapI18n } from '../../ui/map/map.i18n';

// 5-stop sequential fill ramp, resolved through the runtime token bridge
// (Leaflet's setStyle needs literal colour strings, not var(...)).
// Resolved at use time so a light/dark switch (which clears the token cache) recolours.
const fillRamp = (): string[] => tokenColors(['--map-fill-1', '--map-fill-2', '--map-fill-3', '--map-fill-4', '--map-fill-5']);
const fillEmpty = (): string => tokenColor('--map-fill-empty');

const esc = (v: unknown): string =>
  String(v ?? '').replace(/[&<>"']/g, (c) => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;' }[c]!));

/**
 * Small, self-contained district choropleth for the portal "Map" tab — its own
 * Leaflet map (does NOT share state/machinery with `<app-issues-map>`).
 *
 * Fetches the static `/geo/tn-districts.geojson` asset (features carry
 * `lgd_code` + `district`), colours each polygon from `metrics()` (keyed by
 * `lgdCode`) on a linear ramp over the `--map-fill-*` tokens, and emits
 * `selectDistrict` on click.
 */
@Component({
  selector: 'app-district-choropleth',
  standalone: true,
  imports: [MapFrameComponent],
  encapsulation: ViewEncapsulation.None,
  // The shared map frame: bare TN district outline (no street tiles — a
  // statewide choropleth gains nothing from them), legend chip bottom-left,
  // home + zoom bottom-right, token colours in light and dark.
  template: `
    <ui-map-frame size="fill" [basemaps]="['outline']" [legend]="legendGroups()" [(legendOpen)]="legendOpen">
      <div #mapEl class="ui-map-canvas" role="img" [attr.aria-label]="ariaLabel()"></div>
    </ui-map-frame>
  `,
  changeDetection: ChangeDetectionStrategy.Eager,
  styles: [
    `
      app-district-choropleth { display: block; width: 100%; height: 100%; }
      app-district-choropleth ui-map-frame { min-height: 320px; }
    `
  ]
})
export class DistrictChoroplethComponent implements AfterViewInit, OnDestroy {
  private readonly http = inject(HttpClient);
  private readonly zone = inject(NgZone);
  readonly i18n = injectMapI18n();
  private readonly theme = inject(ThemeService);
  private readonly mapEl = viewChild.required<ElementRef<HTMLDivElement>>('mapEl');

  readonly metrics = input<{ lgdCode: string; value: number }[]>([]);
  readonly metricLabel = input('');
  /** Value at the light end of the ramp (default 0). A coverage % map sets it to a floor so the ramp spreads. */
  readonly metricMin = input(0);
  /** Legend text for districts with no value (default "None / no data"). */
  readonly emptyLabel = input('');
  /** Appended to each tooltip value, e.g. "%". */
  readonly valueSuffix = input('');
  readonly ariaLabel = input('Tamil Nadu district map');
  readonly selectedLgdCode = input('');
  readonly selectDistrict = output<{ lgdCode: string; name: string }>();

  /** Legend swatches — re-read when the theme flips. */
  readonly rampColors = signal(fillRamp());
  readonly emptyColor = signal(fillEmpty());
  /** A choropleth is unreadable without its scale — the chip starts open. */
  readonly legendOpen = signal(true);

  /** Bucketed legend matching fillFor(): 0 / no data, then 5 equal steps of the max. */
  readonly legendGroups = computed<MapLegendGroup[]>(() => {
    const vals = this.metrics().map((m) => m.value);
    if (!vals.length) return [];
    const min = this.metricMin();
    const max = Math.max(min + 1, ...vals);
    const step = (max - min) / 5;
    const fmt = (n: number) => (max >= 10 ? Math.round(n) : Math.round(n * 10) / 10).toLocaleString();
    const at = (i: number) => min + step * i;
    const labels = [0, 1, 2, 3, 4].map((i) => (i === 4 ? `${fmt(at(4))}–${fmt(max)}` : `${fmt(at(i))}–${fmt(at(i + 1))}`));
    return [{
      title: this.metricLabel() || this.i18n.t('Legend'),
      rows: [{ label: this.emptyLabel() || this.i18n.t('None / no data'), color: this.emptyColor(), mark: 'swatch' as const }, ...rampLegend(this.rampColors(), labels)],
    }];
  });

  private map?: L.Map;
  private fit?: MapFit;
  private geoLayer?: L.GeoJSON;
  private fc?: GeoJSON.FeatureCollection;
  private resizeObserver?: ResizeObserver;
  private readonly metricByLgd = new Map<string, number>();

  constructor() {
    // Follow the app theme: Positron / Dark Matter tiles + the fill ramp.
    effect(() => {
      this.theme.isDark();
      untracked(() => {
        this.rampColors.set(fillRamp());
        this.emptyColor.set(fillEmpty());
        if (this.geoLayer) this.restyle();
      });
    });
    // Repaint whenever the metrics input changes (once the geometry is loaded).
    effect(() => {
      const rows = this.metrics();
	  const selected = this.selectedLgdCode();
      this.metricByLgd.clear();
      for (const r of rows) this.metricByLgd.set(String(r.lgdCode), r.value);
	  void selected;
      if (this.geoLayer) this.restyle();
    });
  }

  ngAfterViewInit(): void {
    this.zone.runOutsideAngular(() => this.initMap());
  }

  ngOnDestroy(): void {
    this.resizeObserver?.disconnect();
    this.map?.remove();
  }

  private initMap(): void {
    const el = this.mapEl().nativeElement;
    const map = createTnMap(el, {
      homeLabel: this.i18n.t('Reset to Tamil Nadu view'),
      onHome: () => this.fit?.goHome(),
      maxZoom: 12,
    });
    this.map = map;
    this.fit = new MapFit(map);
    this.fit.setHome(TN_BOUNDS, { padding: [8, 8] });

    this.http.get<GeoJSON.FeatureCollection>(TN_DISTRICTS_GEOJSON).subscribe({
      next: (fc) => { this.fc = fc; this.drawDistricts(fc); },
      error: () => { /* geometry failed to load — the metric legend stays empty */ }
    });

    this.resizeObserver = observeMapSize(map, el, this.fit);
  }

  private drawDistricts(fc: GeoJSON.FeatureCollection): void {
    if (!this.map) return;
    this.geoLayer = L.geoJSON(fc, {
      style: (f) => this.districtStyle(f as GeoJSON.Feature),
      onEachFeature: (feat, lyr) => {
        const props = (feat.properties ?? {}) as Record<string, unknown>;
        const name = String(props['district'] ?? '');
        const lgd = String(props['lgd_code'] ?? '');
        lyr.bindTooltip(this.tooltipHtml(name, lgd), { sticky: true, direction: 'top', opacity: 0.96 });
        (lyr as L.Path).on({
          mouseover: () => (lyr as L.Path).setStyle({ weight: 1.8, color: tokenColor('--mapline-strong') }),
          mouseout: () => this.geoLayer?.resetStyle(lyr as L.Path),
          click: () => this.zone.run(() => this.selectDistrict.emit({ lgdCode: lgd, name }))
        });
      }
    }).addTo(this.map);
    this.raiseSelected();
    this.fit?.goHome();
  }

  /**
   * Draw the selected district's outline above its neighbours: SVG paints in
   * document order, so a later-drawn neighbour hid half of the 2.4px
   * selection stroke and the highlight read as the wrong district.
   */
  private raiseSelected(): void {
    const selected = String(this.selectedLgdCode());
    if (!selected || !this.geoLayer) return;
    this.geoLayer.eachLayer((l) => {
      const f = (l as unknown as { feature?: GeoJSON.Feature }).feature;
      const lgd = String((f?.properties as Record<string, unknown> | undefined)?.['lgd_code'] ?? '');
      if (lgd === selected) (l as L.Path).bringToFront();
    });
  }

  private restyle(): void {
    this.geoLayer?.setStyle((f) => this.districtStyle(f as GeoJSON.Feature));
    this.raiseSelected();
    if (this.fc) {
      this.geoLayer?.eachLayer((l) => {
        const f = (l as unknown as { feature?: GeoJSON.Feature }).feature;
        if (!f) return;
        const props = (f.properties ?? {}) as Record<string, unknown>;
        (l as L.Layer).setTooltipContent(this.tooltipHtml(String(props['district'] ?? ''), String(props['lgd_code'] ?? '')));
      });
    }
  }

  private districtStyle(feature?: GeoJSON.Feature): L.PathOptions {
    const lgd = String((feature?.properties as Record<string, unknown> | undefined)?.['lgd_code'] ?? '');
    const value = this.metricByLgd.get(lgd);
	const selected = lgd !== '' && lgd === String(this.selectedLgdCode());
    return {
	  color: selected ? tokenColor('--mapline-strong') : tokenColor('--map-boundary-district'),
	  weight: selected ? 2.4 : 0.9,
	  opacity: 0.95,
	  fillColor: this.fillFor(value),
	  fillOpacity: value != null ? (selected ? 0.9 : 0.75) : 0.2
    };
  }

  /** Linear ramp over the 5-stop `--map-fill-*` scale, scaled to the current max value. */
  private fillFor(value: number | undefined): string {
    if (value == null) return fillEmpty();
    if (value <= 0) return fillEmpty();
    const min = this.metricMin();
    const max = Math.max(...this.metricByLgd.values(), min + 1);
    const t = Math.max(0, Math.min(1, (value - min) / (max - min)));
    const ramp = fillRamp();
    const idx = Math.min(ramp.length - 1, Math.floor(t * ramp.length));
    return ramp[idx];
  }

  private tooltipHtml(name: string, lgd: string): string {
    const value = this.metricByLgd.get(lgd);
    const shown = value != null ? value.toLocaleString() + this.valueSuffix() : '—';
    return `${esc(name)}: ${esc(shown)}`;
  }
}
