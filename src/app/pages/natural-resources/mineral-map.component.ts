import { ChangeDetectionStrategy, Component, booleanAttribute, computed, inject, input, output, viewChild } from '@angular/core';
import { MineralAssetKind, MineralAssetStatus, MineralType } from '../../core/mineral-assets/mineral-asset.models';
import { MineralAssetPoint } from '../../core/portal/portal-assets.service';
import type { MapLegendGroup } from '../../ui/map/map-frame.component';
import { MapPoint, TnPointMapComponent } from '../../shared/maps/tn-point-map.component';
import { injectMapI18n } from '../../ui/map/map.i18n';

/**
 * The mines & minerals map on the shared TN point map: one marker per quarry
 * / lease / DMF work, coloured by legal status (active · expired lease ·
 * suspended) with a critical ring when citizen complaints are open. Client-
 * only; the parent defers it behind `@defer (when isBrowser)`.
 *
 * The map frames the whole state on load and re-frames once its container
 * is laid out (MapFit) — it used to fit against a still-collapsed box and
 * open on an empty corner of the state.
 */
@Component({
  selector: 'app-mineral-map',
  imports: [TnPointMapComponent],
  changeDetection: ChangeDetectionStrategy.OnPush,
  template: `
    <app-tn-point-map [flush]="flush()" [points]="mapPoints()" [legend]="legend()" [fitTo]="near() ? [near()!] : null" [here]="near()" [maxZoom]="14"
      [countLabel]="i18n.t('quarries & leases on the map')" [note]="registerEmpty() ? i18n.t('No quarries or leases are listed here yet') : i18n.t('No mineral assets match these filters.')"
      [ariaLabel]="i18n.t('Map of Tamil Nadu showing quarries and mineral leases; markers are coloured by legal status and highlighted when citizen complaints are open')"
      (pointClick)="assetClick.emit($any($event.data))" />
  `,
  styles: [`:host { display: block; width: 100%; height: 100%; }`],
})
export class MineralMapComponent {
  readonly i18n = injectMapI18n();

  /** Assets to render (already filtered by the parent). */
  readonly points = input<MineralAssetPoint[]>([]);
  /** Near me: frame the citizen's surroundings (null = whole state). */
  readonly near = input<{ latitude: number; longitude: number } | null>(null);
  /** The register itself is empty: no status legend, and the note says so. */
  readonly registerEmpty = input(false);
  readonly flush = input(false, { transform: booleanAttribute });
  /** Emits the clicked asset. */
  readonly assetClick = output<MineralAssetPoint>();

  private readonly map = viewChild(TnPointMapComponent);

  readonly mapPoints = computed<MapPoint<MineralAssetPoint>[]>(() =>
    this.points().map((p) => {
      const hot = p.openIssues > 0;
      return {
        id: p.id,
        lat: p.latitude,
        lng: p.longitude,
        color: this.statusToken(p),
        radius: hot ? 7 : 5.5,
        ring: hot ? '--status-critical-fg' : undefined,
        ringWeight: hot ? 2.4 : 1.6,
        fillOpacity: hot ? 0.95 : 0.8,
        title: this.i18n.pick(p.name, p.nameLocal),
        sub: [this.kindLabel(p.kind), p.mineral ? this.mineralLabel(p.mineral) : '', this.statusLabel(p)].filter(Boolean).join(' · '),
        alert: hot ? `${p.openIssues} ${this.i18n.t('open')}` : undefined,
        data: p,
      };
    }),
  );

  readonly legend = computed<MapLegendGroup[]>(() => this.registerEmpty() ? [] : [
    {
      title: this.i18n.t('Legal status'),
      rows: [
        { label: this.i18n.t('Active'), color: 'var(--status-verified-fg)' },
        { label: this.i18n.t('Expired lease'), color: 'var(--status-pending-fg)' },
        { label: this.i18n.t('Suspended'), color: 'var(--status-critical-fg)' },
      ],
    },
    { title: this.i18n.t('Marker'), rows: [{ label: this.i18n.t('Open complaints'), color: 'var(--status-critical-fg)', mark: 'ring' }] },
  ]);

  /** List → map. */
  focus(p: MineralAssetPoint): void {
    this.map()?.flyTo(p.id, 12);
  }

  /** Marker fill by legal status; an expired-but-active lease reads amber like an expired one. */
  private statusToken(p: MineralAssetPoint): string {
    if (p.status === 'suspended') return '--status-critical-fg';
    if (p.status === 'expired' || p.leaseExpired) return '--status-pending-fg';
    return '--status-verified-fg';
  }

  private kindLabel(k: MineralAssetKind): string {
    return this.i18n.t(k === 'quarry' ? 'Quarry' : k === 'lease' ? 'Lease' : 'DMF work');
  }

  private mineralLabel(m: MineralType): string {
    const labels: Record<MineralType, string> = {
      river_sand: 'River sand', rough_stone: 'Rough stone', gravel: 'Gravel', limestone: 'Limestone', granite: 'Granite', other: 'Other',
    };
    return this.i18n.t(labels[m]);
  }

  private statusLabel(p: MineralAssetPoint): string {
    if (p.status === 'active' && p.leaseExpired) return this.i18n.t('Lease expired');
    const s: MineralAssetStatus = p.status;
    return this.i18n.t(s === 'active' ? 'Active' : s === 'expired' ? 'Expired' : 'Suspended');
  }
}
