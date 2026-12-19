import { ChangeDetectionStrategy, Component, booleanAttribute, computed, inject, input, model, output, viewChild } from '@angular/core';
import { HlmToggle } from '@spartan-ng/helm/toggle';
import { WaterAssetPoint } from '../../core/water-assets/water-asset.models';
import type { MapLegendGroup } from '../../ui/map/map-frame.component';
import { MapPoint, TnPointMapComponent } from '../../shared/maps/tn-point-map.component';
import { injectMapI18n } from '../../ui/map/map.i18n';

/**
 * The water-resources map on the shared TN point map: one marker per
 * waterbody (critical red = open citizen issues, teal = clear; reservoirs
 * larger), plus the chosen district's rivers as a Layers-menu overlay.
 * Client-only — the parent defers it behind `@defer (when isBrowser)`.
 */
@Component({
  selector: 'app-water-map',
  imports: [TnPointMapComponent, HlmToggle],
  changeDetection: ChangeDetectionStrategy.OnPush,
  template: `
    <app-tn-point-map layers [flush]="flush()" [points]="mapPoints()" [legend]="legend()" [fitTo]="fitTo()"
      [lines]="rivers()" [showLines]="showRivers()" [maxZoom]="14"
      [countLabel]="i18n.t('waterbodies on the map')" [note]="i18n.t('No waterbodies match these filters.')"
      [ariaLabel]="i18n.t('Map of Tamil Nadu showing waterbodies; markers with open citizen issues are highlighted')"
      (pointClick)="assetClick.emit($any($event.data))">
      <div mapLayers class="umap-switch" role="group" [attr.aria-label]="i18n.t('Overlays')">
        <button hlmToggle variant="segment" type="button" class="umap-btn" [state]="showRivers() ? 'on' : 'off'"
          (click)="showRivers.set(!showRivers())">{{ i18n.t('Rivers') }}</button>
      </div>
      @if (showRivers() && !rivers()?.features?.length) {
        <p mapLayers class="umap-hint">{{ hasDistrict() ? i18n.t('No river lines for this district yet.') : i18n.t('Choose a district to see its rivers') }}</p>
      }
    </app-tn-point-map>
  `,
  styles: [`:host { display: block; width: 100%; height: 100%; }`],
})
export class WaterMapComponent {
  readonly i18n = injectMapI18n();

  /** Waterbodies to render (already filtered by the parent). */
  readonly points = input<WaterAssetPoint[]>([]);
  /** River lines for the selected district (null = none loaded). */
  readonly rivers = input<GeoJSON.FeatureCollection | null>(null);
  readonly showRivers = model(true);
  /** A district is chosen (rivers are per-district). */
  readonly hasDistrict = input(false);
  /** Frame these waterbodies when they change (the chosen district's tanks). */
  readonly fitTo = input<WaterAssetPoint[] | null>(null);
  readonly flush = input(false, { transform: booleanAttribute });
  /** Emits the clicked waterbody. */
  readonly assetClick = output<WaterAssetPoint>();

  private readonly map = viewChild(TnPointMapComponent);

  readonly mapPoints = computed<MapPoint<WaterAssetPoint>[]>(() =>
    this.points().map((p) => {
      const hot = p.openIssues > 0;
      return {
        id: p.id,
        lat: p.latitude,
        lng: p.longitude,
        color: hot ? '--status-critical-fg' : '--earth-teal',
        radius: p.type === 'reservoir' ? 6 : 4,
        fillOpacity: hot ? 0.9 : 0.7,
        ringWeight: 1.2,
        title: this.i18n.pick(p.name, p.nameLocal),
        sub: p.type === 'reservoir' ? this.i18n.t('Reservoir') : this.i18n.t('Tank'),
        alert: hot ? `${p.openIssues} ${this.i18n.t('open')}` : undefined,
        data: p,
      };
    }),
  );

  readonly legend = computed<MapLegendGroup[]>(() => [
    {
      title: this.i18n.t('Waterbodies'),
      rows: [
        { label: this.i18n.t('With open issues'), color: 'var(--status-critical-fg)' },
        { label: this.i18n.t('No open issues'), color: 'var(--earth-teal)' },
      ],
    },
    ...(this.showRivers() && this.rivers()?.features?.length
      ? [{ title: this.i18n.t('Lines'), rows: [{ label: this.i18n.t('Rivers'), color: 'var(--water-2)', mark: 'line' as const }] }]
      : []),
  ]);

  /** List → map. */
  focus(p: WaterAssetPoint): void {
    this.map()?.flyTo(p.id, 12);
  }
}
