import { ChangeDetectionStrategy, Component, OnInit, computed, inject, signal } from '@angular/core';
import { PortalGeoComponent } from '../../shared/portal-geo/portal-geo.component';
import { MapOverlay } from '../../shared/portal-geo/portal-geo.models';
import { OfficialService } from '../../core/official/official.service';
import { EnergyPortalService } from './energy-portal.service';

/**
 * Thin wrapper — mounts the shared `<app-portal-geo>` against the energy
 * official's own scoped points/hotspots/geo endpoints, plus a substation overlay
 * (the grid infrastructure the department owns). The overlay loads independently
 * so a slow/failing asset source never blocks the core issue map.
 */
@Component({
  selector: 'app-energy-portal-map',
  standalone: true,
  changeDetection: ChangeDetectionStrategy.OnPush,
  imports: [PortalGeoComponent],
  template: `
    <app-portal-geo
      [pointsFetch]="pointsFetch"
      [hotspotsFetch]="hotspotsFetch"
      [geoFetch]="geoFetch"
      [overlaysFetch]="overlays()"
      queueLink="/energy-portal/issues" />
  `,
})
export class EnergyPortalMapComponent implements OnInit {
  private readonly official = inject(OfficialService);
  private readonly energy = inject(EnergyPortalService);

  readonly pointsFetch = this.official.points.bind(this.official);
  readonly hotspotsFetch = this.official.hotspots.bind(this.official);
  readonly geoFetch = this.official.geoStats.bind(this.official);

  private readonly substationsOverlay = signal<MapOverlay | null>(null);

  readonly overlays = computed<MapOverlay[] | null>(() => {
    const o = this.substationsOverlay();
    return o ? [o] : null;
  });

  ngOnInit(): void {
    // High-voltage substations statewide (the map narrows lower tiers by district
    // once a circle official drills in); a big statewide dump is avoided by the
    // minVoltage floor.
    this.energy.substationPoints({ minVoltage: 110 }).subscribe({
      next: (pts) => {
        const points = pts
          .filter((p) => p.latitude && p.longitude)
          .map((p) => ({ id: p.id, name: p.name, latitude: p.latitude, longitude: p.longitude }));
        if (points.length) {
          this.substationsOverlay.set({
            key: 'substations',
            label: 'Substations',
            colorVar: '--map-marker-department',
            points,
          });
        }
      },
      error: () => {},
    });
  }
}
