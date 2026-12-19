import { ChangeDetectionStrategy, Component, booleanAttribute, computed, inject, input, output, viewChild } from '@angular/core';
import { HERITAGE_ERAS, HeritagePoint, eraMeta } from '../../core/heritage/heritage.models';
import type { MapLegendGroup } from '../../ui/map/map-frame.component';
import { MapPoint, TnPointMapComponent } from '../../shared/maps/tn-point-map.component';
import { injectMapI18n } from '../../ui/map/map.i18n';

/**
 * The heritage map: era-coloured site markers on the shared TN point map
 * (bare district outline, standard frame controls, era legend). Site pages
 * use `focusFirst` to frame the site's own district.
 */
@Component({
  selector: 'app-heritage-map',
  imports: [TnPointMapComponent],
  changeDetection: ChangeDetectionStrategy.OnPush,
  template: `
    <app-tn-point-map [points]="mapPoints()" [legend]="legend()" [focusFirst]="focusFirst()" [size]="size()" [flush]="flush()"
      [countLabel]="i18n.t('sites on the map')" [note]="i18n.t('No sites match these filters.')" [maxZoom]="13"
      [ariaLabel]="i18n.t('Map of Tamil Nadu showing heritage sites coloured by historical era')"
      (pointClick)="siteClick.emit($any($event.data))" />
  `,
  styles: [`:host { display: block; width: 100%; height: 100%; }`],
})
export class HeritageMapComponent {
  readonly i18n = injectMapI18n();

  /** Sites to render (already filtered by the parent). */
  readonly points = input<HeritagePoint[]>([]);
  /** Locator mode: frame the first point's district (a site page's own pin). */
  readonly focusFirst = input(false);
  readonly size = input<'fill' | 'section' | 'compact'>('fill');
  readonly flush = input(false, { transform: booleanAttribute });
  /** Emits the clicked site. */
  readonly siteClick = output<HeritagePoint>();

  private readonly map = viewChild(TnPointMapComponent);

  readonly mapPoints = computed<MapPoint<HeritagePoint>[]>(() => {
    const ta = this.i18n.lang() === 'ta';
    return this.points()
      .filter((p) => p.latitude && p.longitude)
      .map((p) => {
        const era = eraMeta(p.era);
        return {
          id: p.id,
          lat: p.latitude,
          lng: p.longitude,
          color: era.token,
          radius: p.flagship ? 7 : 5.5,
          halo: p.flagship ? '--civic' : undefined,
          title: ta && p.nameLocal ? p.nameLocal : p.name,
          sub: [ta ? era.labelTa : era.label, p.district].filter(Boolean).join(' · '),
          district: p.district,
          data: p,
        };
      });
  });

  /** Era legend — only the eras present in the current set. */
  readonly legend = computed<MapLegendGroup[]>(() => {
    const present = new Set(this.points().map((p) => p.era));
    const ta = this.i18n.lang() === 'ta';
    const rows = HERITAGE_ERAS.filter((e) => present.has(e.id)).map((e) => ({ label: ta ? e.labelTa : e.label, color: e.color, mark: 'dot' as const }));
    if (!rows.length) return [];
    const groups: MapLegendGroup[] = [{ title: this.i18n.t('Era'), rows }];
    if (this.points().some((p) => p.flagship)) {
      groups.push({ title: this.i18n.t('Marker'), rows: [{ label: this.i18n.t('Flagship site'), color: 'var(--civic)', mark: 'ring' }] });
    }
    return groups;
  });

  /** Focus one site (a list card's "Show on map"). */
  focusSite(p: HeritagePoint): void {
    this.map()?.flyTo(p.id, 10);
  }
}
