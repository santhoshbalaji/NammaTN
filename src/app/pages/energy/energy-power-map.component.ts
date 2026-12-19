import {
  AfterViewInit,
  ChangeDetectionStrategy,
  Component,
  ElementRef,
  NgZone,
  OnDestroy,
  PLATFORM_ID,
  ViewEncapsulation,
  computed,
  effect,
  inject,
  input,
  signal,
  untracked,
  viewChild,
} from '@angular/core';
import { HttpClient } from '@angular/common/http';
import { isPlatformBrowser } from '@angular/common';
import * as L from 'leaflet';
import { MapFrameComponent, type MapLegendGroup } from '../../ui/map/map-frame.component';
import { MapFit, TN_BOUNDS, TN_DISTRICTS_GEOJSON, createTnMap, escMapText, observeMapSize, tnOutlineStyle } from '../../ui/map/tn-map';
import { injectMapI18n } from '../../ui/map/map.i18n';
import { ThemeService } from '../../core/theme/theme.service';
import { tokenColor } from '../../core/theme/token-color';
import type { GenerationStation, SubstationPoint } from '../energy-portal/energy-portal.models';
import { fuelColorVar, fuelLabel } from '../energy-portal/energy-fuel';

/**
 * Where Tamil Nadu's power infrastructure is (`/energy?view=area`): the major
 * power stations coloured by fuel (sized by capacity) and the substations from
 * the state GIS as small dots, on the bare district outline. Picking a district
 * frames it. Leaflet runs only in the browser.
 *
 *   <app-energy-power-map [stations]="stations()" [substations]="subs()" [district]="'Chennai'" />
 */
@Component({
  selector: 'app-energy-power-map',
  imports: [MapFrameComponent],
  encapsulation: ViewEncapsulation.None,
  changeDetection: ChangeDetectionStrategy.OnPush,
  template: `
    <ui-map-frame size="fill" flush [basemaps]="['outline']" [pill]="pill()" [legend]="legend()">
      <div #mapEl class="ui-map-canvas" role="img" [attr.aria-label]="pill()"></div>
    </ui-map-frame>
  `,
  styles: [`app-energy-power-map { display: block; width: 100%; height: 100%; } app-energy-power-map ui-map-frame { min-height: 320px; }`],
})
export class EnergyPowerMapComponent implements AfterViewInit, OnDestroy {
  readonly i18n = injectMapI18n();
  private readonly zone = inject(NgZone);
  private readonly http = inject(HttpClient);
  private readonly theme = inject(ThemeService);
  private readonly browser = isPlatformBrowser(inject(PLATFORM_ID));
  private readonly mapEl = viewChild.required<ElementRef<HTMLDivElement>>('mapEl');

  readonly stations = input<GenerationStation[]>([]);
  readonly substations = input<SubstationPoint[]>([]);
  /** District name to frame (empty = all of Tamil Nadu). */
  readonly district = input('');

  private map?: L.Map;
  private fit?: MapFit;
  private outline?: L.GeoJSON;
  private points?: L.LayerGroup;
  private ro?: ResizeObserver;
  private readonly geo = signal<GeoJSON.FeatureCollection | null>(null);

  readonly pill = computed(() => {
    const n = this.stations().filter((s) => s.latitude && s.longitude).length;
    return `${n} ${this.i18n.t('power stations')} · ${this.substations().length} ${this.i18n.t('substations')}`;
  });

  readonly legend = computed<MapLegendGroup[]>(() => {
    this.theme.isDark();
    const fuels = [...new Set(this.stations().map((s) => s.fuelType))];
    return [
      { title: this.i18n.t('Power stations'), rows: fuels.map((f) => ({ label: fuelLabel(f, this.i18n), color: tokenColor(fuelColorVar(f)) })) },
      { title: this.i18n.t('Grid'), rows: [{ label: this.i18n.t('Substation'), color: tokenColor('--text-muted'), mark: 'dot' as const }] },
    ];
  });

  constructor() {
    if (this.browser) {
      this.http.get<GeoJSON.FeatureCollection>(TN_DISTRICTS_GEOJSON).subscribe({ next: (g) => this.geo.set(g), error: () => undefined });
    }
    effect(() => {
      this.stations(); this.substations(); this.geo(); this.theme.isDark();
      untracked(() => this.render());
    });
    effect(() => {
      const d = this.district();
      this.geo(); // the outline arrives after the first render; frame again then
      untracked(() => this.frame(d));
    });
  }

  ngAfterViewInit(): void {
    if (!this.browser) return;
    this.zone.runOutsideAngular(() => {
      const el = this.mapEl().nativeElement;
      const map = createTnMap(el, { homeLabel: this.i18n.t('Reset to Tamil Nadu view'), onHome: () => this.fit?.goHome(), maxBounds: TN_BOUNDS.pad(0.25) });
      this.map = map;
      this.fit = new MapFit(map);
      this.fit.setHome(TN_BOUNDS, { padding: [8, 8] });
      this.ro = observeMapSize(map, el, this.fit);
      this.render();
      this.frame(this.district());
    });
  }

  ngOnDestroy(): void {
    this.ro?.disconnect();
    this.map?.remove();
  }

  private render(): void {
    const map = this.map;
    if (!map) return;
    this.outline?.remove();
    this.points?.remove();
    const g = this.geo();
    if (g) this.outline = L.geoJSON(g, { style: () => tnOutlineStyle(), interactive: false }).addTo(map);
    const layer = L.layerGroup();
    const subColor = tokenColor('--text-muted');
    for (const s of this.substations()) {
      L.circleMarker([s.latitude, s.longitude], { radius: 2, color: subColor, weight: 0, fillColor: subColor, fillOpacity: 0.35 })
        .bindTooltip(`${escMapText(s.name)}${s.voltageKv ? ` · ${s.voltageKv} kV` : ''}${s.districtName ? ` · ${escMapText(s.districtName)}` : ''}`)
        .addTo(layer);
    }
    for (const st of this.stations()) {
      if (!st.latitude || !st.longitude) continue;
      const c = tokenColor(fuelColorVar(st.fuelType));
      const r = Math.max(5, Math.min(16, Math.sqrt(st.installedMw ?? 0) / 3.2));
      L.circleMarker([st.latitude, st.longitude], { radius: r, color: tokenColor('--surface-card'), weight: 1.5, fillColor: c, fillOpacity: 0.85 })
        .bindTooltip(`<strong>${escMapText(st.name)}</strong><br>${escMapText(fuelLabel(st.fuelType, this.i18n))}${st.installedMw ? ` · ${Math.round(st.installedMw).toLocaleString('en-IN')} MW` : ''}${st.districtName ? ` · ${escMapText(st.districtName)}` : ''}`)
        .addTo(layer);
    }
    this.points = layer.addTo(map);
  }

  /** Frame one district (by name, from the bundled outline) or all of Tamil Nadu. */
  private frame(district: string): void {
    if (!this.fit) return;
    const g = this.geo();
    if (!district || !g) {
      this.fit.goHome();
      return;
    }
    const key = district.toLowerCase().replace(/[^a-z]/g, '');
    const f = g.features.find((x) => String((x.properties as Record<string, unknown> | null)?.['district'] ?? (x.properties as Record<string, unknown> | null)?.['name'] ?? '')
      .toLowerCase().replace(/[^a-z]/g, '') === key);
    if (f) this.fit.fit(L.geoJSON(f).getBounds(), { padding: [16, 16] });
  }
}
