import { AfterViewInit, Component, ElementRef, OnDestroy, PLATFORM_ID, effect, inject, input, viewChild, ChangeDetectionStrategy } from '@angular/core';
import { isPlatformBrowser } from '@angular/common';
import { HttpClient } from '@angular/common/http';
import { Router } from '@angular/router';
import * as L from 'leaflet';
import { environment } from '../../../environments/environment';
import { tokenColor } from '../../core/theme/token-color';
import { I18nService } from '../../core/i18n/i18n.service';
import { IssueService } from '../../core/issues/issue.service';
import { LeaderboardRow } from '../../core/issues/issue.models';
import { HeritageService } from '../../core/heritage/heritage.service';
import { HeritagePoint, eraMeta } from '../../core/heritage/heritage.models';

/** Tamil Nadu's geographic extent (initial frame before the polygons load). */
const TN_BOUNDS = L.latLngBounds([7.9, 76.0], [13.7, 80.6]);

/** Per-constituency aggregate: name + issue count, keyed by assembly-constituency id. */
interface AcCount { name: string; count: number; }

/** Compact, India-friendly count label: 20 · 1.2k · 45k · 1.2L (lakh). */
function formatCount(n: number): string {
  if (n >= 100000) return trim(n / 100000) + 'L';
  if (n >= 1000) return trim(n / 1000) + 'k';
  return String(n);
}
function trim(v: number): string {
  return (Math.round(v * 10) / 10).toString().replace(/\.0$/, '');
}
/** Heritage dot — styled through the CSSOM, not an inline style attribute. */
function siteDot(color: string, flagship: boolean): HTMLElement {
  const el = document.createElement('span');
  el.className = flagship ? 'wmap-site flag' : 'wmap-site';
  el.style.background = color;
  return el;
}
/** Sized count bubble (diameter / font size are data-driven geometry). */
function bubble(label: string, d: number, fontPx: string, hot: boolean): HTMLElement {
  const el = document.createElement('span');
  el.className = hot ? 'wmap-bubble hotspot' : 'wmap-bubble';
  el.style.width = `${d}px`;
  el.style.height = `${d}px`;
  el.style.fontSize = `${fontPx}px`;
  el.textContent = label;
  return el;
}
function esc(s: string): string {
  return s.replace(/[&<>"]/g, (c) => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;' }[c] as string));
}

/**
 * A dedicated, frameless map for the public /welcome hero — NOT the shared issues
 * map. It shows ONLY Tamil Nadu (no basemap tiles → no neighbouring states),
 * drawn as its 234 assembly constituencies in the brand crimson, with pan/zoom
 * locked (a focused showcase, not a workspace).
 *
 * SCALE STRATEGY — the key design decision: we never plot one marker per report.
 * At a state-wide overview, hundreds of thousands of individual pins would be an
 * unreadable blob AND a crippling payload/DOM cost. Instead the backend
 * aggregates issues per constituency (the AC leaderboard — a bounded ~234 rows
 * no matter whether there are 50 or 5,00,000 reports), and we render ONE
 * proportional, labelled bubble per constituency ("1.2k", "45k", "1.2L"). So a
 * lakh of scattered reports renders as ≤234 sized bubbles — fast, and readable
 * as a density map of where Tamil Nadu's problems concentrate. Drilling into the
 * individual pins is the job of the full /issues board (which clusters + zooms).
 *
 * Hovering a constituency reveals its name + report count; clicking it (or its
 * bubble) opens that constituency's issues.
 */
@Component({
  selector: 'app-welcome-map',
  standalone: true,
  template: `<div #canvas class="wmap-canvas" role="img" [attr.aria-label]="ariaLabel"></div>`,
  changeDetection: ChangeDetectionStrategy.Eager,
  styles: [`
    :host { display: block; width: 100%; }
    .wmap-canvas {
      width: 100%;
      /* The landing sets --wmap-h per breakpoint (no ::ng-deep reach-in). */
      height: var(--wmap-h, clamp(420px, 46vw, 620px));
      background: transparent;
    }
    /* No tiles and no frame — Tamil Nadu floats directly on the hero. */
    :host ::ng-deep .leaflet-container { background: transparent; font: inherit; outline: none; }
    :host ::ng-deep .leaflet-interactive {
      cursor: pointer;
      stroke-width: 0.85px !important;
      stroke-opacity: 0.7 !important;
      fill-opacity: 0.1 !important;
    }
    :host ::ng-deep .wmap-tip {
      background: var(--surface-card); color: var(--text-primary);
      border: 1px solid var(--border-default); border-radius: var(--ds-radius-sm);
      box-shadow: var(--shadow-sm); font-size: var(--ds-text-meta); padding: 0.28rem 0.55rem; white-space: nowrap;
    }
    :host ::ng-deep .wmap-tip .tip-n { font-weight: 700; }
    :host ::ng-deep .wmap-tip .tip-c { color: var(--text-secondary); }
    :host ::ng-deep .wmap-tip::before { display: none; }
    /* Aggregated per-constituency count bubble. */
    :host ::ng-deep .wmap-bubble-icon { background: none; border: none; }
    :host ::ng-deep .wmap-bubble {
      display: grid; place-items: center; width: 100%; height: 100%;
      border-radius: var(--ds-radius-pill); color: var(--text-inverse); font-weight: 800; line-height: 1;
      background: var(--brand-fill);
      border: 1.5px solid color-mix(in srgb, var(--surface-card) 90%, transparent);
      box-shadow: var(--shadow-md), 0 0 0 3px color-mix(in srgb, var(--surface-card) 58%, transparent);
    }
    /* A merged multi-constituency hotspot gets a soft crimson halo so it reads
       as a density hotspot, not just a bigger single-AC bubble. */
    :host ::ng-deep .wmap-bubble.hotspot {
      box-shadow: 0 0 0 5px color-mix(in srgb, var(--brand) 22%, transparent), var(--shadow-sm);
    }
    /* Heritage layer: one era-coloured dot per site (flagships get a slate halo). */
    :host ::ng-deep .wmap-site-icon { background: none; border: none; }
    :host ::ng-deep .wmap-site {
      display: block; width: 100%; height: 100%; border-radius: var(--ds-radius-pill);
      border: 1.6px solid color-mix(in srgb, var(--surface-card) 92%, transparent);
      box-shadow: var(--shadow-sm);
    }
    :host ::ng-deep .wmap-site.flag {
      box-shadow: 0 0 0 4px color-mix(in srgb, var(--civic) 45%, transparent), var(--shadow-sm);
    }
    :host-context([data-theme='dark']) ::ng-deep .leaflet-interactive {
      stroke: var(--brand) !important;
      fill: var(--brand) !important;
      stroke-opacity: 0.86 !important;
      fill-opacity: 0.14 !important;
    }
    :host-context([data-theme='dark']) ::ng-deep .wmap-bubble {
      box-shadow: var(--shadow-md), 0 0 0 3px color-mix(in srgb, var(--surface-page) 66%, transparent);
    }
  `],
})
export class WelcomeMapComponent implements AfterViewInit, OnDestroy {
  private readonly i18n = inject(I18nService);
  get ariaLabel(): string {
    return this.i18n.t('Map of Tamil Nadu showing reported civic issues aggregated by assembly constituency');
  }

  /** Which data layer the showcase renders: live issue density (default) or the
   *  heritage-sites layer (era-coloured dots). Same boundary geometry either way. */
  readonly layer = input<'issues' | 'heritage'>('issues');

  private readonly canvasRef = viewChild.required<ElementRef<HTMLElement>>('canvas');
  private readonly http = inject(HttpClient);
  private readonly issues = inject(IssueService);
  private readonly heritage = inject(HeritageService);
  private readonly router = inject(Router);
  private readonly isBrowser = isPlatformBrowser(inject(PLATFORM_ID));

  private map?: L.Map;
  private boundaryLayer?: L.GeoJSON;
  private bubbleLayer?: L.LayerGroup;
  private readonly centroids = new Map<number, L.LatLng>();
  private readonly counts = new Map<number, AcCount>();
  private heritagePoints: HeritagePoint[] = [];
  private heritageRequested = false;
  private ro?: ResizeObserver;

  constructor() {
    // Swap the rendered layer when the toggle flips; heritage points are
    // fetched once, on first demand, so the default view pays nothing.
    effect(() => {
      const layer = this.layer();
      if (!this.map) return;
      if (layer === 'heritage' && !this.heritageRequested) this.loadHeritage();
      this.renderActiveLayer();
    });
  }

  ngAfterViewInit(): void {
    if (!this.isBrowser) return;
    const map = L.map(this.canvasRef().nativeElement, {
      zoomControl: false,
      attributionControl: false,
      dragging: false,
      scrollWheelZoom: false,
      doubleClickZoom: false,
      boxZoom: false,
      keyboard: false,
      touchZoom: false,
      zoomSnap: 0,
    });
    this.map = map;
    this.bubbleLayer = L.layerGroup().addTo(map);
    map.fitBounds(TN_BOUNDS, { padding: [10, 8], animate: false });

    this.loadBoundary();
    this.loadCounts();
    if (this.layer() === 'heritage') this.loadHeritage();

    this.ro = new ResizeObserver(() =>
      requestAnimationFrame(() => {
        if (!this.map) return;
        this.map.invalidateSize();
        this.fitState();
        this.renderActiveLayer(); // pixel positions changed → re-cluster
      })
    );
    this.ro.observe(this.canvasRef().nativeElement);
    setTimeout(() => map.invalidateSize(), 0);
  }

  ngOnDestroy(): void {
    this.ro?.disconnect();
    this.map?.remove();
    this.map = undefined;
  }

  private fitState(): void {
    if (!this.map) return;
    const b = this.boundaryLayer?.getBounds();
    this.map.fitBounds(b && b.isValid() ? b : TN_BOUNDS, { padding: [10, 8], animate: false });
  }

  /** Draw Tamil Nadu's constituencies (brand tint), interactive for hover + click. */
  private loadBoundary(): void {
    const brand = tokenColor('--brand');
    const base: L.PathOptions = { color: brand, weight: 0.6, opacity: 0.5, fillColor: brand, fillOpacity: 0.08 };
    const draw = (fc: GeoJSON.FeatureCollection) => {
      if (!this.map) return;
      for (const feat of fc.features ?? []) {
        const id = Number((feat.properties as Record<string, unknown> | null)?.['id']);
        if (id) this.centroids.set(id, L.geoJSON(feat).getBounds().getCenter());
      }
      this.boundaryLayer = L.geoJSON(fc, {
        style: () => base,
        onEachFeature: (feat, layer) => {
          const props = (feat.properties ?? {}) as Record<string, unknown>;
          // Tooltip is a live function so the count appears once the leaderboard resolves.
          (layer as L.Path).bindTooltip(() => this.tooltipHtml(props), {
            sticky: true, direction: 'top', className: 'wmap-tip', opacity: 1,
          });
          (layer as L.Path).on({
            mouseover: () => (layer as L.Path).setStyle({ weight: 1.1, fillOpacity: 0.18 }),
            mouseout: () => this.boundaryLayer?.resetStyle(layer as L.Path),
            click: () => this.openAc(Number(props['id'])),
          });
        },
      }).addTo(this.map);
      this.boundaryLayer.bringToBack();
      this.fitState();
      this.renderActiveLayer();
    };
    const fallback = () =>
      this.http.get<GeoJSON.FeatureCollection>('/geo/tn-districts.geojson').subscribe({ next: draw, error: () => {} });
    this.http.get<GeoJSON.FeatureCollection>(`${environment.apiUrl}/assembly-constituency-boundaries`).subscribe({
      // An environment without synced TNGIS boundaries returns an EMPTY
      // collection (not an error) — fall back to the bundled district outline.
      next: (fc) => (fc.features?.length ? draw(fc) : fallback()),
      error: fallback,
    });
  }

  /** Bounded per-constituency counts (≤234 rows) — the scale-proof data source. */
  private loadCounts(): void {
    this.issues.leaderboard('ac', 'total', 1).subscribe({
      next: (rows: LeaderboardRow[]) => {
        this.counts.clear();
        for (const r of rows) {
          if (r.acId != null) this.counts.set(r.acId, { name: r.acName ?? '', count: r.total });
        }
        this.renderActiveLayer();
      },
      error: () => {},
    });
  }

  /** Bounded heritage catalog (~100 curated sites) — fetched once, on demand. */
  private loadHeritage(): void {
    this.heritageRequested = true;
    this.heritage.points().subscribe({
      next: (pts) => {
        this.heritagePoints = pts;
        this.renderActiveLayer();
      },
      error: () => {},
    });
  }

  /** Redraw whichever layer the toggle currently selects. */
  private renderActiveLayer(): void {
    if (this.layer() === 'heritage') this.renderHeritage();
    else this.renderHotspots();
  }

  /** One era-coloured dot per heritage site; clicking opens the site page. */
  private renderHeritage(): void {
    if (!this.map || !this.bubbleLayer) return;
    this.bubbleLayer.clearLayers();
    for (const p of this.heritagePoints) {
      if (!p.latitude || !p.longitude) continue;
      const era = eraMeta(p.era);
      const d = p.flagship ? 15 : 11;
      const marker = L.marker([p.latitude, p.longitude], {
        icon: L.divIcon({
          className: 'wmap-site-icon',
          html: siteDot(era.color, !!p.flagship),
          iconSize: [d, d],
          iconAnchor: [d / 2, d / 2],
        }),
        keyboard: false,
      });
      marker.bindTooltip(
        `<span class="tip-n">${esc(p.name)}</span> · <span class="tip-c">${esc(era.label)}</span>`,
        { direction: 'top', className: 'wmap-tip', opacity: 1 }
      );
      marker.on('click', () => void this.router.navigate(['/heritage', p.slug]));
      this.bubbleLayer.addLayer(marker);
    }
  }

  private tooltipHtml(props: Record<string, unknown>): string {
    const name = String(props['name'] ?? this.i18n.t('Constituency'));
    const c = this.counts.get(Number(props['id']))?.count ?? 0;
    const line = c > 0 ? `<span class="tip-c">${formatCount(c)} ${c === 1 ? this.i18n.t('report') : this.i18n.t('reports')}</span>` : `<span class="tip-c">${this.i18n.t('No reports yet')}</span>`;
    return `<span class="tip-n">${esc(name)}</span> · ${line}`;
  }

  /**
   * Render one bubble per constituency, then GREEDILY MERGE any whose circles
   * overlap at the current (fixed) zoom into a single "hotspot" — so at high
   * volume a dense cluster of constituencies reads as one combined circle
   * ("1.2L") rather than a pile of colliding bubbles. Purely visual: no click
   * needed to reveal the aggregation. Re-runs on resize (pixel positions shift).
   */
  private renderHotspots(): void {
    if (!this.map || !this.bubbleLayer || this.counts.size === 0 || this.centroids.size === 0) return;
    const map = this.map;
    if (map.getSize().x === 0) return; // no layout yet — the resize hook will re-run
    this.bubbleLayer.clearLayers();

    interface Node { lat: number; lng: number; count: number; ids: number[]; name: string; x: number; y: number; }
    const nodes: Node[] = [];
    for (const [id, info] of this.counts) {
      if (info.count <= 0) continue;
      const c = this.centroids.get(id);
      if (!c) continue;
      const pt = map.latLngToContainerPoint(c);
      nodes.push({ lat: c.lat, lng: c.lng, count: info.count, ids: [id], name: info.name, x: pt.x, y: pt.y });
    }
    if (!nodes.length) return;

    // Greedy agglomerative merge: repeatedly fuse the closest pair whose centres
    // sit within a bubble-width of each other (i.e. their circles would overlap).
    const MERGE_DIST = 34; // px
    for (;;) {
      let bi = -1, bj = -1, best = MERGE_DIST;
      for (let i = 0; i < nodes.length; i++) {
        for (let j = i + 1; j < nodes.length; j++) {
          const d = Math.hypot(nodes[i].x - nodes[j].x, nodes[i].y - nodes[j].y);
          if (d < best) { best = d; bi = i; bj = j; }
        }
      }
      if (bi < 0) break;
      const a = nodes[bi], b = nodes[bj];
      const tot = a.count + b.count;
      const lat = (a.lat * a.count + b.lat * b.count) / tot;
      const lng = (a.lng * a.count + b.lng * b.count) / tot;
      const pt = map.latLngToContainerPoint(L.latLng(lat, lng));
      nodes[bi] = { lat, lng, count: tot, ids: [...a.ids, ...b.ids], name: a.count >= b.count ? a.name : b.name, x: pt.x, y: pt.y };
      nodes.splice(bj, 1);
    }

    const max = Math.max(...nodes.map((n) => n.count), 1);
    for (const n of nodes) {
      const t = Math.min(1, Math.sqrt(n.count / max));
      const d = Math.round(26 + t * 30);        // 26 → 56px
      const fs = (10.5 + t * 5).toFixed(1);
      const label = formatCount(n.count);
      const hot = n.ids.length > 1;
      const tip = hot
        ? `<span class="tip-n">${formatCount(n.count)} ${this.i18n.t('reports')}</span> · <span class="tip-c">${n.ids.length} ${this.i18n.t('constituencies')}</span>`
        : `<span class="tip-n">${esc(n.name)}</span> · <span class="tip-c">${formatCount(n.count)} ${n.count === 1 ? this.i18n.t('report') : this.i18n.t('reports')}</span>`;
      const marker = L.marker(L.latLng(n.lat, n.lng), {
        icon: L.divIcon({
          className: 'wmap-bubble-icon',
          html: bubble(label, d, fs, hot),
          iconSize: [d, d],
          iconAnchor: [d / 2, d / 2],
        }),
        keyboard: false,
      });
      marker.bindTooltip(tip, { direction: 'top', className: 'wmap-tip', opacity: 1 });
      marker.on('click', () => (hot ? void this.router.navigate(['/issues']) : this.openAc(n.ids[0])));
      this.bubbleLayer.addLayer(marker);
    }
  }

  private openAc(acId: number): void {
    if (!acId) return;
    void this.router.navigate(['/issues'], { queryParams: { acId } });
  }
}
