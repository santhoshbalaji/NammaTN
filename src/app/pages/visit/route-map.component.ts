import { ChangeDetectionStrategy, Component, computed, input, output } from '@angular/core';
import { MapPoint, TnPointMapComponent } from '../../shared/maps/tn-point-map.component';

/** A numbered stop on the route map. */
export interface RouteStop {
  id: string;
  lat: number;
  lng: number;
  title: string;
  /** Its number in the list beside the map (default: its place in `stops`). */
  n?: number;
}

/** A small dot of another trip; picking it returns its `id`. */
export type RouteDot = RouteStop;

/**
 * The stops of one trip as numbered pins joined by a dashed line (their order,
 * not the road), over small dots for the other trips. Loads Leaflet, so hosts
 * put it behind `@defer`.
 */
@Component({
  selector: 'app-route-map',
  imports: [TnPointMapComponent],
  changeDetection: ChangeDetectionStrategy.OnPush,
  template: `
    <app-tn-point-map size="fill" [points]="points()" [lines]="lines()" linesColor="--brand" linesDashed [fitTo]="fitTo()"
      hideCount [note]="count()" [ariaLabel]="ariaLabel()" (pointClick)="picked.emit($any($event.data))" />
  `,
  styles: [`:host { display: block; height: 100%; }`],
})
export class RouteMapComponent {
  readonly stops = input<readonly RouteStop[]>([]);
  readonly dots = input<readonly RouteDot[]>([]);
  /** The stop to emphasise. */
  readonly activeId = input<string | null>(null);
  /** Zoom to the stops instead of showing the whole state. */
  readonly zoom = input(true);
  /** What the map shows, e.g. "6 stops". */
  readonly count = input('');
  readonly ariaLabel = input('');
  /** The id of the clicked stop or dot. */
  readonly picked = output<string>();

  protected readonly points = computed<MapPoint<string>[]>(() => [
    ...this.dots().map((d) => ({ id: `dot-${d.id}-${d.lat}`, lat: d.lat, lng: d.lng, title: d.title, color: '--civic', radius: 5, fillOpacity: 0.7, data: d.id })),
    ...this.stops().map((s, i) => ({ id: s.id, lat: s.lat, lng: s.lng, title: s.title, color: '--brand', label: String(s.n ?? i + 1), active: s.id === this.activeId(), data: s.id })),
  ]);
  protected readonly lines = computed<GeoJSON.FeatureCollection | null>(() => {
    const s = this.stops();
    return s.length < 2 ? null : {
      type: 'FeatureCollection',
      features: [{ type: 'Feature', properties: {}, geometry: { type: 'LineString', coordinates: s.map((p) => [p.lng, p.lat]) } }],
    };
  });
  protected readonly fitTo = computed(() => (this.zoom() ? this.stops().map((s) => ({ latitude: s.lat, longitude: s.lng })) : null));
}
