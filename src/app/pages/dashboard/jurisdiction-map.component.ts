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
import { HttpClient } from '@angular/common/http';
import * as L from 'leaflet';
import { HlmToggle } from '@spartan-ng/helm/toggle';
import { MapFrameComponent, MapLayersDirective, rampLegend, type MapBasemap, type MapLegendGroup } from '../../ui/map/map-frame.component';
import { MapFit, TN_BOUNDS, createTnMap, observeMapSize, swapBasemap, tnOutlineStyle } from '../../ui/map/tn-map';
import { ThemeService } from '../../core/theme/theme.service';
import { tokenColor, tokenColors } from '../../core/theme/token-color';
import { normalizeDistrictKey } from '../../core/jurisdiction/district-name.util';
import type { District, RevenueDivision, Taluk } from '../../core/jurisdiction/jurisdiction.models';
import type { Office } from '../../core/offices/office.models';
import type { VillageFeatureCollection } from '../../core/tngis/tngis.service';
import { injectMapI18n } from '../../ui/map/map.i18n';

interface RevenueMappingRow { district: string; division: string; taluk: string; }
interface LegendDivision { name: string; color: string; }
/** A village's label anchor — geometry-derived once, re-tested for fit on each zoom. */
interface VillageLabelCell { name: string; bounds: L.LatLngBounds; center: L.LatLng; }

// Categorical (qualitative) division fills — earthy --map-cat-* palette, cycled
// for the 9th. Resolved at render time (Leaflet needs literal colors, and tokens
// only resolve once the DOM exists).
const divisionColorRamp = (): string[] =>
  tokenColors(['--map-cat-1', '--map-cat-2', '--map-cat-3', '--map-cat-4', '--map-cat-5', '--map-cat-6', '--map-cat-7', '--map-cat-8']);
// Office markers by level → --map-marker-* tokens (district → sub-district hierarchy).
const officeColor = (level: string): string => tokenColor({
  collectorate: '--map-marker-collectorate',
  department: '--map-marker-department',
  rdo: '--map-marker-taluk-office',
  taluk: '--map-marker-vao'
}[level] ?? '--map-marker-vao');
const OFFICE_LABELS: Record<string, string> = { collectorate: 'Collectorate', department: 'Department HQ', rdo: 'Revenue divisional office', taluk: 'Tahsildar office' };

const esc = (v: unknown): string =>
  String(v ?? '').replace(/[&<>"']/g, (c) => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;' }[c]!));

/** Only treat a name_local as a real Tamil name when it actually contains Tamil
 *  characters — some districts' name_local is the English name uppercased
 *  (bad seed data), which must NOT shadow the proper English name. Mirrors the
 *  issues map's bilingual-tooltip guard. */
const tamilName = (s?: string | null): string => (s && /[஀-௿]/.test(s) ? s : '');

/**
 * Tamil Nadu revenue-jurisdiction explorer on Leaflet — the same engine, tile
 * basemaps and control/legend language as the citizen issues map. Drill down
 * District → revenue division → taluk → village; each level is a GeoJSON layer
 * fitted to the selection. The @Input/@Output API is unchanged from the previous
 * d3-geo version, so the dashboard parent (which owns the drill state) is untouched.
 */
@Component({
  selector: 'app-jurisdiction-map',
  imports: [MapFrameComponent, MapLayersDirective, HlmToggle],
  encapsulation: ViewEncapsulation.None,
  template: `
    <ui-map-frame size="fill" flush [pill]="mapTitle()" [pillHint]="mapHint()" [legend]="legendGroups()" [(legendOpen)]="legendOpen"
      [basemaps]="['outline', 'streets', 'satellite', 'terrain']" [basemap]="basemap()" (basemapChange)="setBasemap($event)">
      <div #mapEl class="ui-map-canvas" role="img" [attr.aria-label]="mapTitle()"></div>
      <div uiMapLayers>
        <!-- On/off layers: helm toggles (aria-pressed), each flips its own layer. -->
        <div class="umap-switch" role="group" [attr.aria-label]="i18n.t('Overlays')">
          <button hlmToggle variant="segment" type="button" class="umap-btn" [state]="showLabels() ? 'on' : 'off'" (click)="toggleLabels()">{{ i18n.t('Labels') }}</button>
          <button hlmToggle variant="segment" type="button" class="umap-btn" [state]="showOffices() ? 'on' : 'off'" (click)="toggleOffices()">{{ i18n.t('Offices') }}</button>
          <!-- Villages only exist once a taluk is open; disabled elsewhere so the
               control can't silently do nothing. -->
          <button hlmToggle variant="segment" type="button" class="umap-btn" [state]="showVillages() && villagesAvailable() ? 'on' : 'off'"
            [disabled]="!villagesAvailable()" (click)="toggleVillages()"
            [title]="villagesAvailable() ? '' : i18n.t('Open a taluk to see villages')">{{ i18n.t('Villages') }}</button>
        </div>
        @if (!villagesAvailable()) {
          <p class="umap-hint">{{ i18n.t('Open a taluk to see villages') }}</p>
        }
      </div>
      @if (loadError()) { <div uiMapOverlay class="umap-pill umap-note jmap-status" role="status">{{ loadError() }}</div> }
    </ui-map-frame>
  `,
  changeDetection: ChangeDetectionStrategy.Eager,
  styleUrl: './jurisdiction-map.component.css'
})
export class JurisdictionMapComponent implements AfterViewInit, OnDestroy {
  private readonly http = inject(HttpClient);
  private readonly zone = inject(NgZone);
  readonly i18n = injectMapI18n();
  private readonly theme = inject(ThemeService);
  private readonly mapEl = viewChild.required<ElementRef<HTMLDivElement>>('mapEl');

  districts = input.required<District[]>();
  divisions = input<RevenueDivision[]>([]);
  taluks = input<Taluk[]>([]);
  offices = input<Office[]>([]);
  villageBoundaries = input<VillageFeatureCollection | null>(null);
  selectedId = input<number | null>(null);
  selectedDivisionId = input<number | null>(null);
  selectedTalukId = input<number | null>(null);
  maxVillages = input(1);

  districtSelect = output<number>();
  divisionSelect = output<number>();
  talukSelect = output<number>();

  // ── Basemap (outline by default; streets help on the village drill-down) ──────
  private static readonly BASEMAP_KEY = 'nammatn.jmap.basemap.v2';
  readonly basemap = signal<MapBasemap>('outline');
  readonly legendOpen = signal(false);

  // Overlay toggles (persisted, same key/shape as before for continuity).
  readonly showLabels = signal(false);
  readonly showOffices = signal(false);
  readonly showVillages = signal(true);
  private readonly togglesKey = 'nammatn.jmap.overlays';
  private static readonly LEGACY_TOGGLES_KEY = 'tn-arasu.map-overlays'; // pre-rename

  readonly legendDivisions = signal<LegendDivision[]>([]);
  readonly loadError = signal('');
  // Resolved lazily (a getter) so the office swatches read the same --map-marker-*
  // token colors the markers themselves use, once the DOM/tokens are available.
  get officeLegend(): { label: string; color: string }[] {
    return [
      { label: OFFICE_LABELS['collectorate'], color: officeColor('collectorate') },
      { label: OFFICE_LABELS['department'], color: officeColor('department') },
      { label: OFFICE_LABELS['rdo'], color: officeColor('rdo') },
      { label: OFFICE_LABELS['taluk'], color: officeColor('taluk') }
    ];
  }

  /** The open taluk, if any — villages are its content, so it drives the chrome. */
  readonly selectedTaluk = computed(() => this.taluks().find((t) => t.id === this.selectedTalukId()) ?? null);
  /** Villages are fetched per-taluk, so the layer only means anything once one is open. */
  readonly villagesAvailable = computed(() => !!this.selectedTalukId());
  readonly villageLayerVisible = computed(
    () => this.villagesAvailable() && this.showVillages() && !!this.villageBoundaries()?.features?.length
  );
  readonly villageCountLabel = computed(() => {
    const n = this.selectedTaluk()?.villages ?? this.villageBoundaries()?.features?.length ?? 0;
    return `${n.toLocaleString()} ${this.i18n.t('villages')}`;
  });

  // Titles resolve to display strings here (rather than i18n keys) because at taluk
  // level the title is a place name, which must not be run through t().
  readonly mapTitle = computed(() => {
    const t = this.selectedTaluk();
    if (t) return this.i18n.pick(t.name, tamilName(t.nameLocal));
    if (this.selectedDivisionId()) return this.i18n.t('Revenue division view');
    if (this.selectedId()) return this.i18n.t('Taluks & divisions');
    return this.i18n.t('Tamil Nadu districts');
  });
  readonly mapHint = computed(() => {
    if (this.selectedTalukId()) return this.villageCountLabel();
    if (this.selectedId()) return this.i18n.t('Tap a taluk');
    return this.i18n.t('Tap a district to drill in');
  });

  private map?: L.Map;
  private fit?: MapFit;
  private tileLayer?: L.TileLayer;
  private districtLayer?: L.GeoJSON;
  private divisionLayer?: L.GeoJSON;
  private talukLayer?: L.GeoJSON;
  private villageLayer?: L.GeoJSON;
  private villageLabelLayer?: L.LayerGroup;
  private villageLabelCells: VillageLabelCell[] = [];
  private officeLayer?: L.LayerGroup;
  private labelLayer?: L.LayerGroup;
  private resizeObserver?: ResizeObserver;
  private lastFitKey = '';

  private districtGeo: GeoJSON.FeatureCollection | null = null;
  private divisionGeo: GeoJSON.FeatureCollection | null = null;
  private talukGeo: GeoJSON.FeatureCollection | null = null;
  private revenueMapping: RevenueMappingRow[] = [];

  private talukGeoLoading = false;
  private divisionGeoLoading = false;

  constructor() {
    // Follow the app theme: swap the Clean basemap's light/dark tiles and repaint fills.
    effect(() => {
      this.theme.isDark();
      untracked(() => {
        if (!this.map) return;
        if (this.basemap() === 'streets') this.applyBasemap('streets');
        this.render();
      });
    });
    this.restoreToggles();
    // District boundaries are needed for the top level — load eagerly. Taluk
    // boundaries (~1MB) are only used after a drill, so they load lazily via
    // ensureTalukGeo() on first district selection; the top-level choropleth no
    // longer waits on (or downloads) them.
    this.loadGeo('/geo/tn-districts.geojson', (d) => { this.districtGeo = d; this.render(); });
    this.http.get<RevenueMappingRow[]>('/data/lgd/tn-revenue-mapping.json').subscribe({
      next: (rows) => { this.revenueMapping = rows; this.render(); },
      error: () => { /* division names are a nicety — ignore */ }
    });

    // Re-render whenever any drill input changes (once the map exists).
    effect(() => {
      this.districts(); this.divisions(); this.taluks(); this.offices();
      this.villageBoundaries(); this.selectedId(); this.selectedDivisionId();
      this.selectedTalukId(); this.maxVillages();
      if (this.map) this.render();
    });
  }

  ngAfterViewInit(): void {
    this.basemap.set(this.readBasemap());
    this.zone.runOutsideAngular(() => this.initMap());
  }

  ngOnDestroy(): void {
    this.resizeObserver?.disconnect();
    this.map?.remove();
  }

  // ── Lifecycle / map ───────────────────────────────────────────────────────────

  private initMap(): void {
    const el = this.mapEl().nativeElement;
    const map = createTnMap(el, {
      homeLabel: this.i18n.t('Reset to Tamil Nadu view'),
      onHome: () => this.fit?.goHome(),
      maxBounds: TN_BOUNDS.pad(0.25),
    });
    this.map = map;
    this.fit = new MapFit(map);
    this.fit.setHome(TN_BOUNDS, { padding: [8, 8] });
    this.applyBasemap(this.basemap());
    // Village names are fitted to their cell in pixel space, so the set of labels
    // that fit changes with every zoom.
    map.on('zoomend', () => this.renderVillageLabels());
    // MapFit re-applies the intended framing once the container is laid out and
    // after any large resize (a fit computed against a stale size left part of
    // the viewport blank on fast production loads).
    this.resizeObserver = observeMapSize(map, el, this.fit);
    this.render();
  }

  setBasemap(key: MapBasemap): void {
    if (this.basemap() === key) return;
    this.basemap.set(key);
    try { localStorage.setItem(JurisdictionMapComponent.BASEMAP_KEY, key); } catch { /* private mode */ }
    this.applyBasemap(key);
    this.render();
  }

  private applyBasemap(key: MapBasemap): void {
    if (!this.map) return;
    this.tileLayer = swapBasemap(this.map, this.tileLayer, key, this.theme.isDark());
  }

  // ── Overlay toggles ───────────────────────────────────────────────────────────

  toggleLabels(): void { this.showLabels.set(!this.showLabels()); this.persistToggles(); this.render(); }
  toggleOffices(): void { this.showOffices.set(!this.showOffices()); this.persistToggles(); this.render(); }
  toggleVillages(): void {
    if (!this.villagesAvailable()) return;
    this.showVillages.set(!this.showVillages());
    this.persistToggles();
    this.render();
  }

  private restoreToggles(): void {
    try {
      const raw = localStorage.getItem(this.togglesKey)
        ?? localStorage.getItem(JurisdictionMapComponent.LEGACY_TOGGLES_KEY);
      if (!raw) return;
      const s = JSON.parse(raw) as Partial<{ labels: boolean; offices: boolean; villages: boolean }>;
      if (typeof s.labels === 'boolean') this.showLabels.set(s.labels);
      if (typeof s.offices === 'boolean') this.showOffices.set(s.offices);
      if (typeof s.villages === 'boolean') this.showVillages.set(s.villages);
    } catch { /* ignore */ }
  }

  private persistToggles(): void {
    try {
      localStorage.setItem(this.togglesKey, JSON.stringify({ labels: this.showLabels(), offices: this.showOffices(), villages: this.showVillages() }));
    } catch { /* ignore */ }
  }

  private readBasemap(): MapBasemap {
    try {
      const v = localStorage.getItem(JurisdictionMapComponent.BASEMAP_KEY);
      if (v === 'outline' || v === 'streets' || v === 'satellite' || v === 'terrain') return v;
    } catch { /* ignore */ }
    return 'outline';
  }

  /** Frame legend: the village-density choropleth (buckets of the 5-stop ramp)
   *  at state level, revenue divisions once drilled, plus villages / offices. */
  readonly legendGroups = computed<MapLegendGroup[]>(() => {
    const t = (k: string) => this.i18n.t(k);
    const g: MapLegendGroup[] = [];
    const divs = this.legendDivisions();
    if (divs.length) {
      g.push({ title: t('Revenue divisions'), rows: divs.map((d) => ({ label: d.name, color: d.color, mark: 'swatch' as const })) });
    } else if (!this.selectedId()) {
      this.theme.isDark();
      const max = Math.max(1, this.maxVillages());
      const step = max / 5;
      const fmt = (n: number) => Math.round(n).toLocaleString();
      const labels = [0, 1, 2, 3, 4].map((i) => (i === 4 ? `${fmt(step * 4)}+` : `${fmt(step * i)}–${fmt(step * (i + 1))}`));
      g.push({ title: t('Villages per district'), rows: rampLegend(tokenColors(['--map-fill-1', '--map-fill-2', '--map-fill-3', '--map-fill-4', '--map-fill-5']), labels) });
    }
    if (this.villageLayerVisible()) {
      g.push({ title: t('Villages'), rows: [{ label: this.villageCountLabel(), color: tokenColor('--map-cat-dim'), mark: 'swatch' }] });
    }
    if (this.showOffices()) {
      g.push({ title: t('Government offices'), rows: this.officeLegend.map((o) => ({ label: t(o.label), color: o.color })) });
    }
    return g;
  });

  // ── Rendering ─────────────────────────────────────────────────────────────────

  /** Rebuild the boundary / village / office layers for the current drill level. */
  private render(): void {
    const map = this.map;
    // Top level only needs districts; the taluk layer is gated below and loads
    // on demand, so the district choropleth paints without waiting on it.
    if (!map || !this.districtGeo) return;

    for (const l of [this.districtLayer, this.divisionLayer, this.talukLayer, this.villageLayer, this.villageLabelLayer, this.officeLayer, this.labelLayer]) {
      if (l) map.removeLayer(l);
    }
    this.districtLayer = this.divisionLayer = this.talukLayer = this.villageLayer = undefined;
    this.villageLabelLayer = this.officeLayer = this.labelLayer = undefined;

    const districts = this.districts();
    const byLgd = new Map(districts.map((d) => [d.lgdCode, d]));
    const byKey = new Map(districts.map((d) => [normalizeDistrictKey(d.name), d]));
    const talukByLgd = new Map(this.taluks().map((t) => [t.lgdCode, t]));
    const selectedDistrict = districts.find((d) => d.id === this.selectedId()) ?? null;
    const selDiv = this.selectedDivisionId();
    const selTaluk = this.selectedTalukId();
    const maxV = Math.max(1, this.maxVillages());

    if (!selectedDistrict) {
      // Top level: all districts, shaded by village density.
      this.districtLayer = L.geoJSON(this.districtGeo, {
        style: (f) => this.districtStyle(this.districtForFeature(f, byLgd, byKey), maxV),
        onEachFeature: (f, lyr) => {
          const d = this.districtForFeature(f, byLgd, byKey);
          const name = String((f.properties as Record<string, unknown>)?.['district'] ?? '');
          lyr.bindTooltip(this.districtTooltip(name, d), { sticky: true, direction: 'top', opacity: 0.96 });
          (lyr as L.Path).on({
            mouseover: () => (lyr as L.Path).setStyle({ weight: 1.8, color: tokenColor('--mapline-strong') }),
            mouseout: () => this.districtLayer?.resetStyle(lyr as L.Path),
            click: () => { if (d) this.zone.run(() => this.districtSelect.emit(d.id)); }
          });
        }
      }).addTo(map);
      this.setLegend([]);
      if (this.showLabels()) this.addLabels(this.districtGeo.features, (p) => String(p['district'] ?? ''));
    } else {
      // Drilled in: faint district outline + its taluks (coloured by division).
      // Taluk geometry loads lazily; the outline draws immediately and the taluk
      // layer fills in when ensureTalukGeo() resolves and re-renders.
      this.ensureTalukGeo();
      const divisionColors = this.buildDivisionColors();
      // The whole state stays drawn as the bare TN outline (tap another district
      // to switch); the open district gets a strong neutral outline, no fill.
      const onTiles = !!this.tileLayer;
      this.districtLayer = L.geoJSON(this.districtGeo, {
        style: (f) => this.districtForFeature(f, byLgd, byKey)?.id === selectedDistrict.id
          ? { color: tokenColor('--mapline-strong'), weight: 1.6, opacity: 0.8, fill: false }
          : { ...tnOutlineStyle(false, onTiles), opacity: 0.35, fillOpacity: 0.03 },
        onEachFeature: (f, lyr) => {
          const d = this.districtForFeature(f, byLgd, byKey);
          if (!d || d.id === selectedDistrict.id) return;
          const name = String((f.properties as Record<string, unknown>)?.['district'] ?? '');
          lyr.bindTooltip(this.districtTooltip(name, d), { sticky: true, direction: 'top', opacity: 0.96 });
          (lyr as L.Path).on({ click: () => this.zone.run(() => this.districtSelect.emit(d.id)) });
        }
      }).addTo(map);

      const talukFeats = !this.talukGeo ? [] : (this.talukGeo.features || []).filter(
        (f) => Number((f.properties as Record<string, unknown>)?.['district_lgd']) === selectedDistrict.lgdCode
      );
      const maxTalukV = Math.max(1, ...this.taluks().map((t) => t.villages), 1);
      this.talukLayer = L.geoJSON({ type: 'FeatureCollection', features: talukFeats } as GeoJSON.FeatureCollection, {
        style: (f) => this.talukStyle(f, talukByLgd, divisionColors, selectedDistrict.name, selDiv, selTaluk, maxTalukV),
        onEachFeature: (f, lyr) => {
          const props = (f.properties as Record<string, unknown>) ?? {};
          const tName = String(props['taluk'] ?? '');
          const taluk = talukByLgd.get(Number(props['taluk_lgd'])) ?? null;
          const divName = this.divisionForTaluk(taluk, tName, selectedDistrict.name);
          lyr.bindTooltip(this.talukTooltip(tName, taluk, divName), { sticky: true, direction: 'top', opacity: 0.96 });
          (lyr as L.Path).on({
            mouseover: () => (lyr as L.Path).setStyle({ weight: 2, color: tokenColor('--mapline-strong') }),
            mouseout: () => this.talukLayer?.resetStyle(lyr as L.Path),
            click: () => { if (taluk) this.zone.run(() => this.talukSelect.emit(taluk.id)); }
          });
        }
      }).addTo(map);

      // Revenue-division outlines, drawn over the taluk fills so each division
      // reads as one spatial region (its polygon is the union of its taluks —
      // /geo/tn-divisions.geojson, dissolved from the same taluks). The selected
      // division gets a bold outline; the rest are faint seams between divisions.
      // Non-interactive so taluk clicks pass through.
      this.ensureDivisionGeo();
      const divFeats = !this.divisionGeo ? [] : (this.divisionGeo.features || []).filter(
        (f) => Number((f.properties as Record<string, unknown>)?.['district_lgd']) === selectedDistrict.lgdCode
      );
      this.divisionLayer = L.geoJSON({ type: 'FeatureCollection', features: divFeats } as GeoJSON.FeatureCollection, {
        interactive: false,
        style: (f) => this.divisionStyle(f, selDiv),
      }).addTo(map);

      this.setLegend(Array.from(divisionColors.entries()).map(([name, color]) => ({ name, color })));
      if (this.showLabels()) this.addLabels(talukFeats, (p) => String(p['taluk'] ?? ''));
    }

    // Village boundaries (TNGIS) — at taluk level these ARE the content, so they
    // get a readable mosaic, hover feedback and self-fitting names.
    this.villageLabelCells = [];
    if (this.villageLayerVisible()) {
      // The API type models geometry loosely (type: string); Leaflet wants the
      // discriminated GeoJSON union — same cast the other layers use.
      const vb = this.villageBoundaries()! as unknown as GeoJSON.FeatureCollection;
      this.villageLayer = L.geoJSON(vb, {
        style: () => this.villageStyle(),
        onEachFeature: (f, lyr) => {
          const name = String((f.properties as Record<string, unknown>)?.['name'] ?? '');
          lyr.bindTooltip(esc(name), { sticky: true, direction: 'top' });
          (lyr as L.Path).on({
            mouseover: () => (lyr as L.Path).setStyle(this.villageHoverStyle()).bringToFront(),
            mouseout: () => this.villageLayer?.resetStyle(lyr as L.Path)
          });
        }
      }).addTo(map);
      this.villageLabelCells = this.buildVillageLabelCells(vb.features);
      this.renderVillageLabels();
    }

    // Government office markers.
    if (this.showOffices()) {
      const group = L.layerGroup();
      for (const o of this.offices()) {
        if (!o.latitude || !o.longitude) continue;
        const marker = L.circleMarker([o.latitude, o.longitude], {
          radius: 5, color: tokenColor('--map-pin-stroke'), weight: 1.5, fillColor: officeColor(o.level), fillOpacity: 0.95
        });
        marker.bindTooltip(esc(o.name), { direction: 'top', opacity: 0.96 });
        group.addLayer(marker);
      }
      group.addTo(map);
      this.officeLayer = group;
    }

    this.fitToSelection(selectedDistrict, selDiv, selTaluk, byLgd, byKey, talukByLgd);
  }

  /** Fit the view to the active selection — but only when the selection changes. */
  private fitToSelection(
    selectedDistrict: District | null, selDiv: number | null, selTaluk: number | null,
    byLgd: Map<number, District>, byKey: Map<string, District>, talukByLgd: Map<number, Taluk>
  ): void {
    const map = this.map!;
    const key = selTaluk ? `t${selTaluk}` : selDiv ? `dv${selDiv}` : selectedDistrict ? `d${selectedDistrict.id}` : 'tn';
    if (key === this.lastFitKey) return;
    this.lastFitKey = key;

    if (!selectedDistrict) { this.fit?.goHome(); return; }

    // Taluk geometry may not have loaded yet on the first drill — fall back to
    // the district polygon's bounds (handled below when feats stays empty).
    const districtTaluks = !this.talukGeo ? [] : (this.talukGeo.features || []).filter(
      (f) => Number((f.properties as Record<string, unknown>)?.['district_lgd']) === selectedDistrict.lgdCode
    );
    let feats: GeoJSON.Feature[] = districtTaluks;
    if (selTaluk) {
      const t = this.taluks().find((x) => x.id === selTaluk);
      const f = t && districtTaluks.find((ft) => Number((ft.properties as Record<string, unknown>)?.['taluk_lgd']) === t.lgdCode);
      if (f) feats = [f];
    } else if (selDiv) {
      const divTaluks = this.taluks().filter((x) => x.revenueDivisionId === selDiv);
      const f = districtTaluks.filter((ft) => divTaluks.some((t) => t.lgdCode === Number((ft.properties as Record<string, unknown>)?.['taluk_lgd'])));
      if (f.length) feats = f;
    }
    if (!feats.length) {
      feats = (this.districtGeo!.features || []).filter((f) => this.districtForFeature(f, byLgd, byKey)?.id === selectedDistrict.id);
    }
    if (!feats.length) return;
    const bounds = L.geoJSON({ type: 'FeatureCollection', features: feats } as GeoJSON.FeatureCollection).getBounds();
    if (bounds.isValid()) this.applyFit(bounds, { padding: [26, 26], maxZoom: selTaluk ? 13 : 11, animate: true });
  }

  /** Fit the view (MapFit keeps it as the target, re-applied after a resize). */
  private applyFit(bounds: L.LatLngBounds, options: L.FitBoundsOptions): void {
    this.fit?.fit(bounds, options);
  }

  // ── Village mosaic ────────────────────────────────────────────────────────────

  private villageStyle(): L.PathOptions {
    return {
      color: tokenColor('--map-boundary-village'), weight: 0.8, opacity: 0.75,
      fillColor: tokenColor('--map-cat-dim'), fillOpacity: 0.14
    };
  }

  private villageHoverStyle(): L.PathOptions {
    return {
      color: tokenColor('--mapline-strong'), weight: 1.6, opacity: 1,
      fillColor: tokenColor('--map-fill-selected'), fillOpacity: 0.6
    };
  }

  /** Pre-compute each village's centre + bounds once, so zooming only re-tests fit. */
  private buildVillageLabelCells(features: GeoJSON.Feature[]): VillageLabelCell[] {
    const cells: VillageLabelCell[] = [];
    for (const f of features) {
      const name = String((f.properties as Record<string, unknown>)?.['name'] ?? '');
      if (!name) continue;
      const bounds = L.geoJSON(f).getBounds();
      if (bounds.isValid()) cells.push({ name, bounds, center: bounds.getCenter() });
    }
    return cells;
  }

  /**
   * Label only the villages whose cell can actually hold the text at this zoom, so
   * names reveal themselves as you zoom in instead of colliding into a grey mat.
   * Re-runs on zoomend (see initMap).
   */
  private renderVillageLabels(): void {
    const map = this.map;
    if (!map) return;
    if (this.villageLabelLayer) { map.removeLayer(this.villageLabelLayer); this.villageLabelLayer = undefined; }
    if (!this.villageLabelCells.length) return;

    const group = L.layerGroup();
    for (const cell of this.villageLabelCells) {
      const nw = map.latLngToLayerPoint(cell.bounds.getNorthWest());
      const se = map.latLngToLayerPoint(cell.bounds.getSouthEast());
      // ~5.4px per char at the label's 0.72rem/650 — close enough to keep text inside its cell.
      if (Math.abs(se.x - nw.x) < cell.name.length * 5.4 + 8) continue;
      if (Math.abs(se.y - nw.y) < 14) continue;
      group.addLayer(L.marker(cell.center, {
        interactive: false, keyboard: false,
        icon: L.divIcon({ className: 'jmap-label-icon', html: `<span class="jmap-label jmap-label-village">${esc(cell.name)}</span>`, iconSize: [0, 0] })
      }));
    }
    group.addTo(map);
    this.villageLabelLayer = group;
  }

  /** Permanent name labels for the current level's features (when "Labels" is on). */
  private addLabels(features: GeoJSON.Feature[], nameOf: (props: Record<string, unknown>) => string): void {
    if (!this.map) return;
    const group = L.layerGroup();
    for (const f of features) {
      const name = nameOf((f.properties as Record<string, unknown>) ?? {});
      if (!name) continue;
      const center = L.geoJSON(f).getBounds().getCenter();
      group.addLayer(L.marker(center, {
        interactive: false, keyboard: false,
        icon: L.divIcon({ className: 'jmap-label-icon', html: `<span class="jmap-label">${esc(name)}</span>`, iconSize: [0, 0] })
      }));
    }
    group.addTo(this.map);
    this.labelLayer = group;
  }

  // ── Styling + lookups ─────────────────────────────────────────────────────────

  private districtForFeature(f: GeoJSON.Feature | undefined, byLgd: Map<number, District>, byKey: Map<string, District>): District | null {
    const p = (f?.properties as Record<string, unknown>) ?? {};
    return byLgd.get(Number(p['lgd_code'])) ?? byKey.get(normalizeDistrictKey(String(p['district'] ?? ''))) ?? null;
  }

  private districtStyle(d: District | null, maxV: number): L.PathOptions {
    return { color: tokenColor('--map-cat-stroke'), weight: 1, opacity: 0.9, fillColor: this.districtFill(d, maxV), fillOpacity: 0.6 };
  }

  private districtFill(d: District | null, maxV: number): string {
    if (!d) return tokenColor('--map-fill-empty');
    // Crimson sequential density scale (low → high) — the choropleth is the one
    // place red fills area to encode DATA. Bucket the village-density ratio into
    // the 5-stop --map-fill-* ramp.
    const ramp = tokenColors(['--map-fill-1', '--map-fill-2', '--map-fill-3', '--map-fill-4', '--map-fill-5']);
    const ratio = Math.min(1, d.villages / maxV);
    const idx = Math.min(ramp.length - 1, Math.floor(ratio * ramp.length));
    return ramp[idx];
  }

  private talukStyle(
    f: GeoJSON.Feature | undefined, talukByLgd: Map<number, Taluk>, divisionColors: Map<string, string>,
    districtName: string, selDiv: number | null, selTaluk: number | null, maxTalukV: number
  ): L.PathOptions {
    const p = (f?.properties as Record<string, unknown>) ?? {};
    const taluk = talukByLgd.get(Number(p['taluk_lgd'])) ?? null;
    const divName = this.divisionForTaluk(taluk, String(p['taluk'] ?? ''), districtName);
    const divColor = (divName && divisionColors.get(divName)) || tokenColor('--map-cat-dim');
    const isSelected = !!taluk && taluk.id === selTaluk;
    const inDivision = !selDiv || taluk?.revenueDivisionId === selDiv;

    // Selected = committed green state (green selected outline + light-green fill).
    // When the village mosaic sits inside it, the taluk drops to an outline instead:
    // its own fill would otherwise wash out the villages it's made of.
    if (isSelected) {
      return this.villageLayerVisible()
        ? { color: tokenColor('--map-cat-selected-stroke'), weight: 2.2, opacity: 1, fill: false }
        : { color: tokenColor('--map-cat-selected-stroke'), weight: 1.6, opacity: 1, fillColor: tokenColor('--map-fill-selected'), fillOpacity: 0.7 };
    }
    if (selDiv && !inDivision) return { color: tokenColor('--map-cat-stroke'), weight: 0.8, opacity: 0.8, fillColor: tokenColor('--map-cat-dim'), fillOpacity: 0.4 };
    const ratio = taluk ? Math.min(1, taluk.villages / maxTalukV) : 0;
    return { color: tokenColor('--map-cat-stroke'), weight: 0.8, opacity: 0.9, fillColor: divColor, fillOpacity: 0.35 + 0.35 * ratio };
  }

  private divisionStyle(f: GeoJSON.Feature | undefined, selDiv: number | null): L.PathOptions {
    const isSelected = !!selDiv && Number((f?.properties as Record<string, unknown>)?.['division_id']) === selDiv;
    return isSelected
      ? { color: tokenColor('--map-cat-selected-stroke'), weight: 2.4, opacity: 1, fill: false }
      : { color: tokenColor('--mapline-strong'), weight: 1.1, opacity: 0.55, dashArray: '4 3', fill: false };
  }

  private buildDivisionColors(): Map<string, string> {
    const ramp = divisionColorRamp();
    const colors = new Map<string, string>();
    [...new Set(this.divisions().map((d) => d.name).filter(Boolean))].forEach((name, i) => {
      colors.set(name, ramp[i % ramp.length]);
    });
    return colors;
  }

  /**
   * Division name for a taluk feature. The taluk record loaded from the API
   * carries the authoritative division (its `revenue_division_id` joined to the
   * same `revenue_divisions` table that feeds `divisions()` / the colour map),
   * so prefer it. The static tn-revenue-mapping.json is only a fallback for
   * features whose LGD code didn't resolve to a taluk record — and its taluk
   * spellings drift from the GeoJSON (e.g. "Ambasamuduram" vs "Ambasamudram"),
   * which is exactly why name-based matching left those taluks uncoloured.
   */
  private divisionForTaluk(taluk: Taluk | null, talukName: string, districtName: string): string | undefined {
    return taluk?.revenueDivision || this.divisionNameForTaluk(talukName, districtName);
  }

  private divisionNameForTaluk(talukName: string, districtName: string): string | undefined {
    return this.revenueMapping.find(
      (m) => normalizeDistrictKey(m.district) === normalizeDistrictKey(districtName) && normalizeDistrictKey(m.taluk) === normalizeDistrictKey(talukName)
    )?.division;
  }

  private districtTooltip(name: string, d: District | null): string {
    // Show the Tamil place name in Tamil mode (only when it's genuinely Tamil).
    const title = esc(this.i18n.pick(name, tamilName(d?.nameLocal))) || this.i18n.t('District');
    const sub = d
      ? `${d.revenueDivisions} ${this.i18n.t('divisions')} · ${d.taluks} ${this.i18n.t('taluks')} · ${d.villages.toLocaleString()} ${this.i18n.t('villages')}`
      : this.i18n.t('District');
    return `${title}<small>${esc(sub)}</small>`;
  }

  private talukTooltip(name: string, taluk: Taluk | null, divName?: string): string {
    const title = esc(this.i18n.pick(name, tamilName(taluk?.nameLocal))) || this.i18n.t('Taluk');
    const sub = [divName, taluk ? `${taluk.villages.toLocaleString()} ${this.i18n.t('villages')}` : ''].filter(Boolean).join(' · ');
    return `${title}${sub ? `<small>${esc(sub)}</small>` : ''}`;
  }

  private setLegend(rows: LegendDivision[]): void {
    this.zone.run(() => this.legendDivisions.set(rows));
  }

  /** Lazily fetch the taluk boundary GeoJSON — once, on the first drill. */
  private ensureTalukGeo(): void {
    if (this.talukGeo || this.talukGeoLoading) return;
    this.talukGeoLoading = true;
    this.loadGeo('/geo/tn-taluks.geojson', (d) => { this.talukGeo = d; this.talukGeoLoading = false; this.render(); });
  }

  /** Lazily fetch the revenue-division boundary GeoJSON — once, on the first drill. */
  private ensureDivisionGeo(): void {
    if (this.divisionGeo || this.divisionGeoLoading) return;
    this.divisionGeoLoading = true;
    this.loadGeo('/geo/tn-divisions.geojson', (d) => { this.divisionGeo = d; this.divisionGeoLoading = false; this.render(); });
  }

  private loadGeo(path: string, onSuccess: (data: GeoJSON.FeatureCollection) => void): void {
    // Single canonical path: boundaries ship once at /geo/ (the /assets/geo
    // duplicate was removed and now 404s).
    this.http.get<GeoJSON.FeatureCollection>(path).subscribe({
      next: onSuccess,
      error: () => { if (!this.districtGeo) this.zone.run(() => this.loadError.set(this.i18n.t('Could not load map boundaries.'))); }
    });
  }
}
